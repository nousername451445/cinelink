package server

import (
	"film2gether/internal/proc"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLocalPreparation never opens a listener. Use only a local movie the
// operator has permission to process. Both runs share a disposable cache.
func TestLocalPreparation(t *testing.T) {
	src := os.Getenv("FILM2GETHER_BENCH_FILE")
	if src == "" {
		t.Skip("opt-in local benchmark")
	}
	if !filepath.IsAbs(src) {
		t.Fatal("use an absolute path")
	}
	root := t.TempDir()
	for run := 1; run <= 2; run++ {
		a := New(t.Context(), Options{Cache: root, RetainedRoot: filepath.Join(root, "verified"), Tunnel: "none"})
		defer func() {
			if a != nil {
				a.Close()
			}
		}()
		start := time.Now()
		if a.Select(src, false) != nil {
			t.Fatal("probe failed")
		}
		m := a.movie
		t.Logf("run %d probe=%.3fs size=%d duration=%.3fs video=%dx%d copy=%t audio=%d subtitles=%d", run, time.Since(start).Seconds(), m.Size, m.Duration, m.Video.Width, m.Video.Height, m.CopyVideo, len(m.Audio), len(m.Subtitles))
		if err := a.prepare(false, Preparation{Keep: true, Progressive: os.Getenv("FILM2GETHER_BENCH_VOD") != "1"}); err != nil {
			t.Fatal("cannot start copy preparation")
		}
		last := ""
		first := true
		next := 10
		for {
			a.mu.RLock()
			stage, progress, early, dir, snap, problem := a.stage, a.progress, a.early, a.dir, a.snapshot, a.problem
			a.mu.RUnlock()
			if stage == "error" {
				for _, reason := range []string{"spacing", "track gap", "timeline mismatch", "space", "trial bandwidth", "caption extraction", "FFmpeg", "mismatch"} {
					if strings.Contains(problem, reason) {
						t.Fatalf("preparation failed (%s) after %v", reason, time.Since(start))
					}
				}
				t.Fatal("preparation failed, diagnostic suppressed for privacy")
			}
			if progress.Stage != last || progress.Percent >= next {
				last = progress.Stage
				if progress.Percent >= next {
					next = progress.Percent + 10
				}
				t.Logf("%.2fs stage=%s percent=%d contiguous=%.1fs", time.Since(start).Seconds(), last, progress.Percent, snap.Until)
			}
			if (early || stage == "ready") && first {
				first = false
				t.Logf("admitted %.3fs end=%.2fs rate=%.2fx", time.Since(start).Seconds(), snap.Until, snap.Speed)
				list := filepath.Join(dir, "video.m3u8")
				if early {
					text := strings.ReplaceAll(snap.Lists["video.m3u8"], "video", filepath.Base(dir)+"/video")
					list = filepath.Join(filepath.Dir(dir), "sample.m3u8")
					if os.WriteFile(list, []byte(text), 0600) != nil {
						t.Fatal("snapshot unavailable")
					}
				}
				if proc.Run(t.Context(), dir, "ffmpeg", []string{"-nostdin", "-v", "error", "-live_start_index", "0", "-i", list, "-frames:v", "1", "-f", "null", "-"}, true, nil, nil) != nil {
					t.Error("first frame decode failed")
				} else {
					t.Logf("first offline video frame at %.3fs", time.Since(start).Seconds())
				}
			}
			if stage == "ready" {
				t.Logf("run %d observed ready at %.3fs reused=%v", run, time.Since(start).Seconds(), a.entry.Reused)
				if (run == 2) != a.entry.Reused {
					t.Fatal("unexpected reuse result")
				}
				a.Close()
				a = nil
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}
