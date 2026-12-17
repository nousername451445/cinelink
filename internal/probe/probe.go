package probe

import (
	"context"
	"encoding/json"
	"errors"
	"film2gether/internal/config"
	"film2gether/internal/proc"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const Formats = "matroska,webm,mov,mp4,m4a,3gp,3g2,mj2,avi,mpegts,mpeg"

type Track struct {
	Transfer                string `json:"color_transfer"`
	Primaries               string `json:"color_primaries"`
	Index                   int
	Codec                   string `json:"codec_name"`
	Type                    string `json:"codec_type"`
	Profile                 string
	Pixel                   string `json:"pix_fmt"`
	Width, Height, Channels int
	FPS                     string `json:"avg_frame_rate"`
	Bitrate                 string `json:"bit_rate"`
	Tags                    map[string]string
	Disposition             struct {
		Attached int `json:"attached_pic"`
	}
	Language, Title string
	Supported       bool
	Sidecar         string `json:"-"`
}
type Movie struct {
	Name             string
	Duration         float64
	Size, VideoRate  int64
	EstimatedRate    bool
	Video            Track
	Audio, Subtitles []Track
	CopyVideo        bool
	Reason           string
	Path             string `json:"-"`
}

func (t Track) CopyAudio() bool {
	rate, _ := strconv.Atoi(t.Bitrate)
	return t.Codec == "aac" && t.Profile == "LC" && t.Channels == 2 && rate > 0 && rate <= 192000
}
func (t Track) compatible() bool {
	return t.Codec == "h264" && (t.Pixel == "yuv420p" || t.Pixel == "yuvj420p") && (t.Profile == "Baseline" || t.Profile == "Constrained Baseline" || t.Profile == "Main" || t.Profile == "High")
}
func Inspect(ctx context.Context, path string) (Movie, error) {
	var m Movie
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() {
		return m, errors.New("choose a regular movie file")
	}
	var out = proc.Limit{Max: 4 << 20}
	if err := proc.Run(ctx, "", "ffprobe", []string{"-v", "error", "-protocol_whitelist", "file", "-format_whitelist", Formats, "-of", "json", "-show_format", "-show_streams", path}, true, &out, nil); err != nil {
		return m, fmt.Errorf("ffprobe could not inspect this movie: %w", err)
	}
	var raw struct {
		Streams []Track
		Format  struct {
			Duration string
			Rate     string `json:"bit_rate"`
		}
	}
	if e = json.Unmarshal(out.Data, &raw); e != nil {
		return m, e
	}
	m.Duration, e = strconv.ParseFloat(raw.Format.Duration, 64)
	if e != nil || math.IsNaN(m.Duration) || math.IsInf(m.Duration, 0) || m.Duration <= 0 {
		return m, errors.New("movie needs a finite duration")
	}
	m.Name, m.Size, m.Path = filepath.Base(path), st.Size(), path
	for _, t := range raw.Streams {
		t.Language = t.Tags["language"]
		if t.Language == "" {
			t.Language = "und"
		}
		t.Title = t.Tags["title"]
		if t.Title == "" {
			t.Title = t.Language
		}
		// The browser only needs the selected display fields.
		t.Tags = nil
		switch t.Type {
		case "video":
			if m.Video.Codec == "" && t.Disposition.Attached == 0 {
				m.Video = t
			}
		case "audio":
			m.Audio = append(m.Audio, t)
		case "subtitle":
			switch t.Codec {
			case "subrip", "ass", "ssa", "mov_text", "webvtt":
				t.Supported = true
			}
			m.Subtitles = append(m.Subtitles, t)
		}
	}
	if m.Video.Codec == "" {
		return m, errors.New("no video track found")
	}
	m.CopyVideo = m.Video.compatible()
	if !m.CopyVideo {
		m.Reason = fmt.Sprintf("%s / %s / %s needs conversion to 8-bit 4:2:0 H.264", m.Video.Codec, m.Video.Profile, m.Video.Pixel)
	}
	m.VideoRate, _ = strconv.ParseInt(m.Video.Bitrate, 10, 64)
	if m.VideoRate <= 0 {
		m.VideoRate = int64(float64(m.Size) * 8 / m.Duration)
		m.EstimatedRate = true
	}
	stem := strings.TrimSuffix(m.Name, filepath.Ext(m.Name))
	entries, e := os.ReadDir(filepath.Dir(path))
	if e != nil {
		return m, e
	}
	for _, item := range entries {
		if !item.Type().IsRegular() {
			continue
		}
		name := item.Name()
		ext := strings.ToLower(filepath.Ext(name))
		base := strings.TrimSuffix(name, filepath.Ext(name))
		if (ext != ".srt" && ext != ".ass" && ext != ".vtt") || (base != stem && !strings.HasPrefix(base, stem+".")) {
			continue
		}
		lang := strings.TrimPrefix(strings.TrimPrefix(base, stem), ".")
		if lang == "" {
			lang = "und"
		}
		side, e := config.Resolve(filepath.Dir(path), name)
		if e != nil {
			return m, e
		}
		m.Subtitles = append(m.Subtitles, Track{Index: -1, Type: "subtitle", Codec: ext[1:], Language: lang, Title: name, Supported: true, Sidecar: side})
	}
	return m, nil
}
