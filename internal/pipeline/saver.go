package pipeline

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Separate masters keep the player out of automatic bitrate switching. Only video
// is encoded here. Both masters refer to the primary package's audio and captions.
func SaverReason(m probe.Movie) string {
	switch {
	case !m.CopyVideo || m.Video.Pixel != "yuv420p" || m.Video.Primaries == "bt2020" || m.Video.Transfer == "smpte2084" || m.Video.Transfer == "arib-std-b67":
		return "Data Saver needs compatible 8-bit SDR H.264."
	case m.VideoRate < 2500000:
		return "Source bitrate is already low."
	case m.Video.Width < 2 || m.Video.Height < 2:
		return "Unknown resolution."
	}
	return ""
}
func saverArgs(m probe.Movie, enc string) []string {
	args := append([]string{"-nostdin", "-v", "error", "-y"}, device(enc)...)
	args = append(args, "-protocol_whitelist", "file", "-format_whitelist", probe.Formats, "-i", m.Path, "-map", fmt.Sprintf("0:%d", m.Video.Index))
	format := "yuv420p"
	if enc == "h264_qsv" {
		format = "nv12"
	} else if enc == "h264_vaapi" {
		format = "nv12,hwupload"
	}
	scale := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,format=%s", min(m.Video.Width, 1280), min(m.Video.Height, 720), format)
	args = append(args, "-vf", scale, "-c:v", enc, "-b:v", "1650k", "-maxrate", "2200k", "-bufsize", "3300k", "-force_key_frames", "expr:gte(t,n_forced*6)")
	if enc == "libx264" {
		args = append(args, "-preset", "veryfast")
	}
	return args
}
func saverEncoder(ctx context.Context, m probe.Movie) string {
	for _, enc := range []string{"h264_nvenc", "h264_qsv", "h264_videotoolbox", "h264_amf", "h264_vaapi", "libx264"} {
		trial, cancel := context.WithTimeout(ctx, 10*time.Second)
		args := append(saverArgs(m, enc), "-frames:v", "3", "-f", "null", "-")
		err := proc.Run(trial, "", "ffmpeg", args, true, nil, nil)
		cancel()
		if err == nil {
			return enc
		}
		if ctx.Err() != nil {
			break
		}
	}
	return ""
}
func SaverEstimate(m probe.Movie) uint64 { return uint64(math.Ceil(m.Duration*2200000/8*1.1)) + 4<<20 }

type Saver struct {
	Encoder           string
	Original, Reduced int64
	Warning           string
}

func MeasureSaver(dir string) Saver {
	var s Saver
	for _, kind := range []string{"video", "saver"} {
		b, e := os.ReadFile(filepath.Join(dir, kind+".m3u8"))
		if e != nil {
			continue
		}
		var size int64
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, kind+"-") && strings.HasSuffix(line, ".m4s") && filepath.IsLocal(line) {
				st, e := os.Stat(filepath.Join(dir, line))
				if e != nil {
					return Saver{}
				}
				size += st.Size()
			}
		}
		if kind == "video" {
			s.Original = size
		} else {
			s.Reduced = size
		}
	}
	return s
}
func EncodeSaver(ctx context.Context, m probe.Movie, dir string) (string, error) {
	enc := saverEncoder(ctx, m)
	if enc == "" {
		return "", errors.New("no working scaled encoder")
	}
	args := append(saverArgs(m, enc), "-f", "hls", "-hls_time", "6", "-hls_playlist_type", "vod", "-hls_segment_type", "fmp4", "-hls_fmp4_init_filename", "saver.mp4", "-hls_segment_filename", "saver-%d.m4s", "saver.m3u8")
	return enc, proc.Run(ctx, dir, "ffmpeg", args, true, nil, nil)
}

// Compare actual presentation timestamps against the primary video, including
// B-frame reorder, without retaining a movie's worth of packets in memory.
func bounds(ctx context.Context, dir, kind string) (float64, float64, error) {
	r, w := io.Pipe()
	done := make(chan error, 1)
	go func() {
		e := proc.Run(ctx, dir, "ffprobe", []string{"-v", "error", "-protocol_whitelist", "file,crypto,data", "-select_streams", "v:0", "-show_entries", "packet=pts_time", "-of", "csv=p=0", filepath.Join(dir, kind+".m3u8")}, true, w, nil)
		w.Close()
		done <- e
	}()
	first, last := math.Inf(1), math.Inf(-1)
	scan := bufio.NewScanner(r)
	for scan.Scan() {
		v, _, _ := strings.Cut(scan.Text(), ",")
		f, e := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if e == nil {
			first = min(first, f)
			last = max(last, f)
		}
	}
	r.Close()
	if e := <-done; e != nil || scan.Err() != nil || !(last > first) {
		return 0, 0, errors.New("no timestamp range")
	}
	return first, last, nil
}
func validateSaver(ctx context.Context, m probe.Movie, dir, worker string) (Saver, error) {
	var empty Saver
	var output proc.Limit
	output.Max = 128 << 10
	var meta struct{ Streams []probe.Track }
	if err := proc.Run(ctx, worker, "ffprobe", []string{"-v", "error", "-protocol_whitelist", "file,crypto,data", "-select_streams", "v:0", "-show_entries", "stream=codec_name,width,height,pix_fmt", "-of", "json", filepath.Join(worker, "saver.m3u8")}, true, &output, nil); err != nil || json.Unmarshal(output.Data, &meta) != nil || len(meta.Streams) != 1 {
		return empty, errors.New("invalid scaled media")
	}
	track := meta.Streams[0]
	if track.Codec != "h264" || track.Pixel != "yuv420p" || track.Width < 2 || track.Height < 2 || track.Width > min(1280, m.Video.Width) || track.Height > min(720, m.Video.Height) {
		return empty, errors.New("unsupported scaled output")
	}
	input, e := os.ReadFile(filepath.Join(worker, "saver.mp4"))
	if e != nil {
		return empty, e
	}
	off := bytes.Index(input, []byte("avcC"))
	if off < 0 || off+8 > len(input) {
		return empty, errors.New("missing codec")
	}
	codec := fmt.Sprintf("avc1.%02x%02x%02x", input[off+5], input[off+6], input[off+7])
	b, e := os.ReadFile(filepath.Join(dir, "master.m3u8"))
	if e != nil {
		return empty, e
	}
	a, z, e := bounds(ctx, dir, "video")
	if e != nil {
		return empty, e
	}
	c, d, e := bounds(ctx, worker, "saver")
	if e != nil || math.Abs(a-c) > .12 || math.Abs(z-d) > .12 {
		return empty, errors.New("timeline mismatch")
	}
	master, _, _ := strings.Cut(string(b), "#EXT-X-STREAM-INF")
	attrs := ""
	if len(m.Audio) > 0 {
		attrs += ",AUDIO=\"audio\""
		codec += ",mp4a.40.2"
	}
	if strings.Contains(master, "TYPE=SUBTITLES,") {
		attrs += ",SUBTITLES=\"subs\""
	}
	master += fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=3000000,CODECS=\"%s\"%s\nsaver.m3u8\n", codec, attrs)
	files, e := os.ReadDir(worker)
	if e != nil {
		return empty, e
	}
	orig, small := MeasureSaver(dir).Original, MeasureSaver(worker).Reduced
	if small == 0 || small*10 > orig*9 {
		return empty, errors.New("insufficient savings")
	}
	for _, f := range files {
		if !strings.HasPrefix(f.Name(), "saver") || !f.Type().IsRegular() {
			return empty, errors.New("unexpected rendition file")
		}
		if e = os.Rename(filepath.Join(worker, f.Name()), filepath.Join(dir, f.Name())); e != nil {
			return empty, e
		}
	}
	if e = os.WriteFile(filepath.Join(dir, "lite.m3u8"), []byte(master), 0600); e != nil {
		return empty, e
	}
	return Saver{Original: orig, Reduced: small}, nil
}
func PreparePair(ctx context.Context, m probe.Movie, dir string, update func(Progress)) (Saver, error) {
	return preparePair(ctx, m, dir, update, EncodeSaver)
}
func preparePair(ctx context.Context, m probe.Movie, dir string, update func(Progress), encode func(context.Context, probe.Movie, string) (string, error)) (Saver, error) {
	if reason := SaverReason(m); reason != "" {
		return Saver{}, errors.New(reason)
	}
	free, e := proc.Free(dir)
	if e != nil {
		return Saver{}, e
	}
	if free < Estimate(m)+SaverEstimate(m) {
		return Saver{}, proc.ErrSpace
	}
	job, cancel := context.WithCancel(ctx)
	defer cancel()
	worker, e := os.MkdirTemp(dir, ".quality-")
	if e != nil {
		return Saver{}, e
	}
	defer os.RemoveAll(worker)
	var enc string
	var secondary error
	done := make(chan struct{})
	go func() { defer close(done); enc, secondary = encode(job, m, worker) }()
	if e = Prepare(job, m, dir, "", update); e != nil {
		cancel()
		<-done
		return Saver{}, e
	}
	update(Progress{Stage: "Finishing Data Saver", Percent: 99})
	<-done
	if ctx.Err() != nil {
		return Saver{}, ctx.Err()
	}
	var s Saver
	if secondary == nil {
		s, secondary = validateSaver(ctx, m, dir, worker)
	}
	if ctx.Err() != nil {
		return Saver{}, ctx.Err()
	}
	if secondary != nil {
		files, e := os.ReadDir(dir)
		if e != nil {
			return Saver{}, e
		}
		for _, f := range files {
			if strings.HasPrefix(f.Name(), "saver") || f.Name() == "lite.m3u8" {
				if e = os.Remove(filepath.Join(dir, f.Name())); e != nil {
					return Saver{}, e
				}
			}
		}
		s = MeasureSaver(dir)
		s.Warning = "Data Saver was unavailable or saved too little. Original uses more data. Choose the movie again to retry."
	}
	s.Encoder = enc
	return s, nil
}
