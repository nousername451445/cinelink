package pipeline

import (
	"bufio"
	"context"
	"errors"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

type Progress struct {
	Percent int
	ETA     int
	Stage   string
}

func profile(encoder string) []string {
	filter := "scale=trunc(iw/2)*2:trunc(ih/2)*2,format=yuv420p"
	if encoder == "h264_vaapi" {
		filter = "scale=trunc(iw/2)*2:trunc(ih/2)*2,format=nv12,hwupload"
	}
	if encoder == "h264_qsv" {
		filter = "scale=trunc(iw/2)*2:trunc(ih/2)*2,format=nv12"
	}
	args := []string{"-vf", filter, "-c:v", encoder, "-b:v", "6M", "-maxrate", "9M", "-bufsize", "12M", "-force_key_frames", "expr:gte(t,n_forced*6)"}
	if encoder == "libx264" {
		args = append(args, "-preset", "veryfast")
	}
	return args
}
func device(encoder string) []string {
	if encoder == "h264_vaapi" {
		return []string{"-init_hw_device", "vaapi=va:/dev/dri/renderD128", "-filter_hw_device", "va"}
	}
	return nil
}

// Trial encodes distinguish an installed encoder from working hardware.
func Encoder(ctx context.Context) (string, error) {
	for _, enc := range []string{"h264_nvenc", "h264_qsv", "h264_videotoolbox", "h264_amf", "h264_vaapi", "libx264"} {
		args := append([]string{"-nostdin", "-v", "error"}, device(enc)...)
		args = append(args, "-f", "lavfi", "-i", "color=s=640x360:r=24", "-frames:v", "2")
		args = append(args, profile(enc)...)
		args = append(args, "-f", "null", "-")
		trial, cancel := context.WithTimeout(ctx, 8*time.Second)
		e := proc.Run(trial, "", "ffmpeg", args, true, nil, nil)
		cancel()
		if e == nil {
			return enc, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", errors.New("no working H.264 encoder in this FFmpeg build")
}
func Estimate(m probe.Movie) uint64 {
	video := float64(m.Size)
	if !m.CopyVideo {
		video = m.Duration * 9000000 / 8
	}
	// Reserve space for staging and publication, including a long final GOP.
	return uint64(math.Ceil(2.2*(video+m.Duration*float64(len(m.Audio))*192000/8))) + 64<<20
}
func Prepare(ctx context.Context, m probe.Movie, dir, encoder string, update func(Progress)) error {
	if !m.CopyVideo && encoder == "" {
		return errors.New("confirm video conversion first")
	}
	estimate := Estimate(m)
	free, e := proc.Free(dir)
	if e != nil {
		return e
	}
	if free < estimate {
		return fmt.Errorf("%w: need %.2f GB, have %.2f GB", proc.ErrSpace, float64(estimate)/1e9, float64(free)/1e9)
	}
	args := append([]string{"-nostdin", "-hide_banner", "-v", "error", "-y", "-progress", "pipe:1", "-nostats"}, device(encoder)...)
	args = append(args, "-protocol_whitelist", "file", "-format_whitelist", probe.Formats, "-i", m.Path)
	inputs := map[int]int{}
	next := 1
	for i, t := range m.Subtitles {
		if t.Sidecar != "" {
			format := map[string]string{"vtt": "webvtt", "srt": "srt", "ass": "ass"}[t.Codec]
			args = append(args, "-protocol_whitelist", "file", "-f", format, "-i", t.Sidecar)
			inputs[i] = next
			next++
		}
	}
	args = append(args, "-map", fmt.Sprintf("0:%d", m.Video.Index))
	if m.CopyVideo {
		args = append(args, "-c:v", "copy")
	} else {
		args = append(args, profile(encoder)...)
	}
	for i, t := range m.Audio {
		spec := fmt.Sprintf(":a:%d", i)
		args = append(args, "-map", fmt.Sprintf("0:%d", t.Index), "-metadata:s"+spec, "language="+t.Language)
		if t.CopyAudio() {
			args = append(args, "-c"+spec, "copy")
		} else {
			args = append(args, "-c"+spec, "aac", "-profile"+spec, "aac_low", "-b"+spec, "160k", "-ac"+spec, "2", "-ar"+spec, "48000")
		}
	}
	args = append(args, "-f", "hls", "-hls_time", "6", "-hls_playlist_type", "vod", "-hls_segment_type", "fmp4", "-hls_segment_options", "movflags=+separate_moof+default_base_moof", "-hls_segment_filename", "source%d.m4s", "source.m3u8")
	for i, t := range m.Subtitles {
		if !t.Supported {
			continue
		}
		sel := fmt.Sprintf("0:%d", t.Index)
		if n, ok := inputs[i]; ok {
			sel = fmt.Sprintf("%d:0", n)
		}
		args = append(args, "-map", sel, "-c:s", "webvtt", fmt.Sprintf("sub%d.vtt", i))
	}
	reader, writer := io.Pipe()
	done := make(chan struct{})
	start := time.Now()
	go func() {
		defer close(done)
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			s, ok := strings.CutPrefix(scanner.Text(), "out_time_us=")
			if !ok {
				continue
			}
			n, _ := strconv.ParseFloat(s, 64)
			f := math.Max(0, math.Min(.99, n/1e6/m.Duration))
			eta := 0
			if f > 0 {
				eta = int(time.Since(start).Seconds() * (1 - f) / f)
			}
			update(Progress{int(f * 100), eta, "Preparing"})
		}
	}()
	var diagnostic = proc.Limit{Max: 4096}
	e = proc.Run(ctx, dir, "ffmpeg", args, true, writer, &diagnostic)
	writer.Close()
	<-done
	reader.Close()
	if e != nil {
		return fmt.Errorf("FFmpeg: %w: %s", e, strings.TrimSpace(string(diagnostic.Data)))
	}
	update(Progress{99, 0, "Writing playlists"})
	return publish(ctx, dir, m)
}
