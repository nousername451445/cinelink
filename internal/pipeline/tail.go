package pipeline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"film2gether/internal/proc"
)

// With copied VFR video, the muxer can undercount the last EXTINF. Only
// reconcile the final, unpublished fragment, never rewrite committed cuts.
func reconcileTail(ctx context.Context, dir string, lines []string, total float64) error {
	const tolerance = .12
	var sum, last float64
	index, target, count := -1, -1, 0
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#EXT-X-TARGETDURATION:") {
			target = i
		}
		if value, ok := strings.CutPrefix(line, "#EXTINF:"); ok {
			v, e := strconv.ParseFloat(strings.TrimSuffix(value, ","), 64)
			if e != nil || !(v > 0) || math.IsInf(v, 0) {
				return errors.New("invalid HLS duration")
			}
			index = i
			last = v
			sum += v
			count++
		}
	}
	if index < 0 || index+1 >= len(lines) || target < 0 {
		return errors.New("incomplete playlist")
	}
	if math.Abs(total-sum) <= tolerance {
		return nil
	}
	expected := total - (sum - last)
	filename := fmt.Sprintf("source%d.m4s", count-1)
	if strings.TrimSpace(lines[index+1]) != filename || expected <= 0 {
		return errors.New("unexpected final segment")
	}
	// Probe a private one-segment playlist. Earlier staged files may be gone.
	path := filepath.Join(dir, "tail.m3u8")
	text := fmt.Sprintf("#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MAP:URI=\"init.mp4\"\n#EXTINF:%.6f,\n%s\n#EXT-X-ENDLIST\n", int(math.Ceil(last)), last, filename)
	if e := os.WriteFile(path, []byte(text), 0600); e != nil {
		return e
	}
	defer os.Remove(path)
	out := proc.Limit{Max: 2 << 20}
	err := proc.Run(ctx, dir, "ffprobe", []string{"-v", "error", "-protocol_whitelist", "file,crypto,data", "-select_streams", "v:0", "-show_entries", "packet=pts_time,duration_time", "-of", "csv=p=0", path}, true, &out, nil)
	if err != nil || out.Overflow {
		return errors.New("cannot verify final video fragment")
	}
	first, end := math.Inf(1), math.Inf(-1)
	for _, row := range strings.Split(string(out.Data), "\n") {
		fields := strings.Split(strings.TrimSpace(row), ",")
		if len(fields) < 2 {
			continue
		}
		pts, e := strconv.ParseFloat(fields[0], 64)
		dur, f := strconv.ParseFloat(fields[1], 64)
		if e != nil || f != nil || dur <= 0 {
			continue
		}
		first = min(first, pts)
		end = max(end, pts+dur)
	}
	if !(math.Abs((end-first)-expected) <= tolerance && math.Abs(first-(sum-last)) <= tolerance) {
		return errors.New("timeline mismatch, retry full VOD")
	}
	lines[index] = fmt.Sprintf("#EXTINF:%.6f,", expected)
	const prefix = "#EXT-X-TARGETDURATION:"
	old, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(lines[target], prefix)))
	if needed := int(math.Round(expected)); needed > old {
		lines[target] = prefix + strconv.Itoa(needed)
	}
	return nil
}
