package pipeline

import (
	"bytes"
	"context"
	"film2gether/internal/probe"
	"film2gether/internal/retained"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInterruptedReplay(t *testing.T) {
	if os.Getenv("FILM2GETHER_TEST_RECOVERY") != "1" {
		t.Skip("opt-in interrupted publication test")
	}
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	src := filepath.Join(t.TempDir(), "sample.mkv")
	if e := exec.Command(py, "../../testdata/generate.py", src, "--seconds", "48").Run(); e != nil {
		t.Fatal(e)
	}
	ctx := t.Context()
	m, e := probe.Inspect(ctx, src)
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	open := func() *retained.Entry {
		x, e := retained.Open(ctx, root, m, "trial", int64(Estimate(m)), retained.Quota)
		if e != nil {
			t.Fatal(e)
		}
		return x
	}
	for _, boundary := range []float64{7, 21} {
		x := open()
		job, stop := context.WithCancel(ctx)
		e = Run(job, m, x.Dir, "", func(Progress) {}, Options{Pace: 4, Replay: x, Publish: func(s Snapshot) {
			if s.Until >= boundary && !s.Complete {
				stop()
			}
		}})
		if job.Err() == nil || e == nil {
			stop()
			t.Fatal("did not interrupt")
		}
		stop()
		if e = x.Save(4); e != nil {
			t.Fatal(e)
		}
		x.Close()
	}
	x := open()
	defer x.Close()
	if x.Prior < 21 || x.Position() != 4 {
		t.Fatal("missing checkpoint", x.Prior, x.Position())
	}
	if e = Run(ctx, m, x.Dir, "", func(Progress) {}, Options{Replay: x, Publish: func(Snapshot) {}}); e != nil {
		t.Fatal(e)
	}
	t.Log("verified fragment sets reused", x.Replayed)
	if x.Replayed < 1 {
		t.Fatal("no verified fragments reused")
	}
	if e = x.Commit(ctx, m); e != nil {
		t.Fatal(e)
	}
	ref := t.TempDir()
	if e = Prepare(ctx, m, ref, "", func(Progress) {}); e != nil {
		t.Fatal(e)
	}
	hash := func(dir, name string) []byte {
		c := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-copyts", "-i", name+".m3u8", "-f", "framehash", "-")
		c.Dir = dir
		out, e := c.Output()
		if e != nil || len(out) == 0 {
			t.Fatal(e)
		}
		return out
	}
	for _, name := range []string{"video", "audio0", "audio1"} {
		for i := 0; i < 7; i++ {
			file := fmt.Sprintf("%s-%d.m4s", name, i)
			a, e := os.ReadFile(filepath.Join(ref, file))
			b, f := os.ReadFile(filepath.Join(x.Dir, file))
			if e != nil || f != nil || !bytes.Equal(a, b) {
				t.Errorf("fragment differs: %s", file)
			}
		}
		ah, bh := hash(ref, name), hash(x.Dir, name)
		if !bytes.Equal(ah, bh) {
			t.Logf("%s %d vs %d first %.420s vs %.420s", name, len(ah), len(bh), ah, bh)
			for idx := range min(len(ah), len(bh)) {
				if ah[idx] != bh[idx] {
					t.Logf("offset %d: %.140s vs %.140s", idx, ah[idx:], bh[idx:])
					break
				}
			}
			t.Fatal("decoded timestamps or content differ", name)
		}
	}
	a, e := os.ReadFile(filepath.Join(ref, "sub0.vtt"))
	b, err := os.ReadFile(filepath.Join(x.Dir, "sub0.vtt"))
	if e != nil || err != nil || !bytes.Equal(a, b) {
		t.Fatal("captions differ")
	}
}
