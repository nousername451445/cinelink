package pipeline

import (
	"context"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMeasureVOD(t *testing.T) {
	if os.Getenv("FILM2GETHER_MEASURE") != "1" {
		t.Skip("opt-in synthetic timing")
	}
	root := t.TempDir()
	src := filepath.Join(root, "sample.mkv")
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if e := exec.CommandContext(ctx, py, "../../testdata/generate.py", src, "--seconds", "48").Run(); e != nil {
		t.Fatal(e)
	}
	for run := 1; run <= 2; run++ {
		dir := t.TempDir()
		start := time.Now()
		m, e := probe.Inspect(ctx, src)
		if e != nil {
			t.Fatal(e)
		}
		probed := time.Now()
		size := func() int64 {
			var n int64
			files, _ := os.ReadDir(dir)
			for _, f := range files {
				if st, e := f.Info(); e == nil {
					n += st.Size()
				}
			}
			return n
		}
		var peak int64
		var split time.Time
		end := make(chan struct{})
		done := make(chan int64)
		go func() {
			tick := time.NewTicker(50 * time.Millisecond)
			defer tick.Stop()
			var high int64
			for {
				select {
				case <-tick.C:
					high = max(high, size())
				case <-end:
					done <- max(high, size())
					return
				}
			}
		}()
		e = Prepare(ctx, m, dir, "", func(p Progress) {
			if p.Stage == "Writing playlists" {
				split = time.Now()
			}
		})
		ready := time.Now()
		close(end)
		peak = <-done
		if e != nil {
			t.Fatal(e)
		}
		if e = proc.Run(ctx, dir, "ffmpeg", []string{"-nostdin", "-v", "error", "-i", filepath.Join(dir, "video.m3u8"), "-frames:v", "1", "-f", "null", "-"}, true, nil, nil); e != nil {
			t.Fatal(e)
		}
		t.Logf("run=%d input=%d duration=%.2f codec=%s fps=%s copy=%t audio=%d subs=%d probe=%v ffmpeg=%v publish=%v firstDecode=%v output=%d peak=%d speed=%.2fx", run, m.Size, m.Duration, m.Video.Codec, m.Video.FPS, m.CopyVideo, len(m.Audio), len(m.Subtitles), probed.Sub(start), split.Sub(probed), ready.Sub(split), time.Since(ready), size(), peak, m.Duration/ready.Sub(probed).Seconds())
	}
}
