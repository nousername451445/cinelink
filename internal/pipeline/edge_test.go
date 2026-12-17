package pipeline

import (
	"film2gether/internal/probe"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEventEdges(t *testing.T) {
	if os.Getenv("FILM2GETHER_TEST_EDGES") != "1" {
		t.Skip("additional FFmpeg edge fixtures")
	}
	for _, tc := range []struct{ name, length, gop, reason string }{
		{"silent-vfr", "36", "6", ""}, {"short", "4", "6", ""}, {"long-gop", "36", "18", "spacing"}, {"audio-gap", "36", "6", "gap"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "edge.mkv")
			args := []string{"-nostdin", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=160x90:rate=25"}
			if tc.name == "audio-gap" {
				args = append(args, "-f", "lavfi", "-t", "7", "-i", "anullsrc=r=48000:cl=stereo", "-c:a", "pcm_s16le")
			}
			if tc.name == "silent-vfr" {
				args = append(args, "-vf", "select='lt(mod(n,50),25)+not(mod(n,2))'", "-fps_mode", "vfr")
			}
			args = append(args, "-t", tc.length, "-c:v", "libx264", "-preset", "veryfast", "-g", "600", "-sc_threshold", "0", "-force_key_frames", "expr:gte(t,n_forced*"+tc.gop+")", src)
			if b, e := exec.CommandContext(t.Context(), "ffmpeg", args...).CombinedOutput(); e != nil {
				t.Fatal(e, string(b))
			}
			m, e := probe.Inspect(t.Context(), src)
			if e != nil {
				t.Fatal(e)
			}
			var last Snapshot
			out := t.TempDir()
			e = Run(t.Context(), m, out, "", func(Progress) {}, Options{Publish: func(s Snapshot) { last = s }})
			if tc.reason != "" {
				if e == nil || !strings.Contains(e.Error(), tc.reason) {
					t.Fatal("expected unsafe trial rejection", e)
				}
				if e = Prepare(t.Context(), m, t.TempDir(), "", func(Progress) {}); e != nil {
					t.Fatal("VOD fallback", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if tc.name == "short" && last.Complete {
				t.Fatal("short movie must use VOD")
			}
			if tc.name == "silent-vfr" && (!last.Complete || len(last.Lists) != 1) {
				t.Fatal("silent movie")
			}
			if tc.name == "silent-vfr" {
				for _, vod := range []bool{false, true} {
					path := out
					if vod {
						path = t.TempDir()
						if e := Prepare(t.Context(), m, path, "", func(Progress) {}); e != nil {
							t.Fatal(e)
						}
					}
					data, e := os.ReadFile(filepath.Join(path, "video.m3u8"))
					if e != nil {
						t.Fatal(e)
					}
					var duration float64
					for _, line := range strings.Split(string(data), "\n") {
						if tail, ok := strings.CutPrefix(line, "#EXTINF:"); ok {
							n, _ := strconv.ParseFloat(strings.TrimSuffix(tail, ","), 64)
							duration += n
						}
					}
					if math.Abs(duration-m.Duration) > .12 {
						t.Fatalf("vod=%t total=%f expected=%f", vod, duration, m.Duration)
					}
				}
			}
			if b, e := exec.CommandContext(t.Context(), "ffmpeg", "-nostdin", "-v", "error", "-xerror", "-i", filepath.Join(out, "video.m3u8"), "-f", "null", "-").CombinedOutput(); e != nil {
				t.Fatal(e, string(b))
			}
		})
	}
}
