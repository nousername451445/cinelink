package pipeline

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type anchor struct {
	Time  string `json:"pts_time"`
	Flags string
	Hash  string `json:"data_hash"`
}

// Inspect the actual first video packet. A demuxer need not seek to the
// requested time, and a copied GOP cannot be trimmed like decoded audio.
func firstPacket(ctx context.Context, path string, index int, interval string, source bool) (anchor, error) {
	var out proc.Limit
	out.Max = 64 << 10
	args := []string{"-v", "error", "-protocol_whitelist", "file"}
	if source {
		args = append(args, "-format_whitelist", probe.Formats)
	}
	args = append(args, "-select_streams", strconv.Itoa(index), "-read_intervals", interval+"%+#1", "-show_entries", "packet=pts_time,flags,data_hash", "-show_data_hash", "sha256", "-of", "json", path)
	var info struct{ Packets []anchor }
	if proc.Run(ctx, "", "ffprobe", args, true, &out, nil) != nil || out.Overflow || json.Unmarshal(out.Data, &info) != nil || len(info.Packets) != 1 || info.Packets[0].Hash == "" || !strings.Contains(info.Packets[0].Flags, "K") {
		return anchor{}, errors.New("no verifiable random access point")
	}
	return info.Packets[0], nil
}

const maxPreroll = 16

func lookupTime(duration, target float64) float64 {
	return math.Min(duration-32, target-3)
}

// Keep the full source byte allowance for variable bitrate video, but
// reserve converted audio only from the earliest permitted keyframe.
func JumpEstimate(m probe.Movie, target float64) uint64 {
	m.Duration -= math.Max(0, lookupTime(m.Duration, target)-maxPreroll)
	return Estimate(m)
}

func Jump(ctx context.Context, m probe.Movie, base, dir string, target, pace float64, publish func(float64, Snapshot)) error {
	if !m.CopyVideo || target < 12 || target > m.Duration || m.Duration < 48 {
		return errors.New("unsupported seek")
	}
	point := lookupTime(m.Duration, target)
	key, err := firstPacket(ctx, m.Path, m.Video.Index, fmt.Sprintf("%.6f", point), true)
	if err != nil {
		return err
	}
	start, err := strconv.ParseFloat(key.Time, 64)
	if err != nil || !(start > 0 && start <= point+.12 && point-start <= maxPreroll) {
		return errors.New("unsafe seek origin")
	}
	for i, t := range m.Subtitles {
		if t.Supported {
			file := fmt.Sprintf("sub%d.vtt", i)
			if err := shiftCues(ctx, filepath.Join(base, file), filepath.Join(dir, file), int64(math.Round(start*1000))); err != nil {
				return err
			}
		}
	}
	m.Duration -= start
	job, cancel := context.WithCancel(ctx)
	defer cancel()
	checked := false
	var validation error
	send := func(s Snapshot) {
		if job.Err() != nil {
			return
		}
		if !checked {
			// A closed, private single-fragment playlist avoids probing a live edge.
			path := filepath.Join(dir, "check.m3u8")
			list := "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:16\n#EXT-X-MAP:URI=\"video.mp4\"\n#EXTINF:16,\nvideo-0.m4s\n#EXT-X-ENDLIST\n"
			if validation = os.WriteFile(path, []byte(list), 0600); validation != nil {
				cancel()
				return
			}
			got, e := firstPacket(job, path, 0, "", false)
			os.Remove(path)
			pts, parseErr := strconv.ParseFloat(got.Time, 64)
			if e != nil || parseErr != nil || got.Hash != key.Hash || math.Abs(pts) > .12 {
				validation = errors.New("priority packet or timestamp mismatch")
				cancel()
				return
			}
			checked = true
		}
		publish(start, s)
	}
	err = Run(job, m, dir, "", func(Progress) {}, Options{start: start, Pace: pace, Publish: send})
	if validation != nil {
		return validation
	}
	return err
}

// Only parse generated FFmpeg WebVTT. Clip a cue spanning the new origin,
// retain multiline text and settings, and skip earlier cues entirely.
var cueTime = regexp.MustCompile("^((?:[0-9]+:)?[0-9]{2}:[0-9]{2}[.][0-9]{3}) --> ((?:[0-9]+:)?[0-9]{2}:[0-9]{2}[.][0-9]{3})(.*)$")

func milliseconds(v string) int64 {
	var seconds int64
	for _, part := range strings.Split(v[:len(v)-4], ":") {
		n, _ := strconv.ParseInt(part, 10, 32)
		seconds = seconds*60 + n
	}
	ms, _ := strconv.ParseInt(v[len(v)-3:], 10, 32)
	return seconds*1000 + ms
}
func timestamp(ms int64) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
func shiftCues(ctx context.Context, from, to string, delta int64) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer dst.Close()
	w := bufio.NewWriter(dst)
	scanner := bufio.NewScanner(src)
	skip := false
	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line := scanner.Text()
		if fields := cueTime.FindStringSubmatch(line); fields != nil {
			begin, end := milliseconds(fields[1])-delta, milliseconds(fields[2])-delta
			skip = end <= 0
			line = timestamp(max(0, begin)) + " --> " + timestamp(end) + fields[3]
		} else if strings.Contains(line, " --> ") {
			return errors.New("unsupported cue timing")
		}
		if !skip {
			fmt.Fprintln(w, line)
		}
		if line == "" {
			skip = false
		}
	}
	if err = scanner.Err(); err != nil {
		return err
	}
	return w.Flush()
}
