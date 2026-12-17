package server

import (
	"film2gether/internal/room"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRetainedScreening(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("requires ffmpeg")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "feature.mkv")
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	if e := exec.Command(py, "../../testdata/generate.py", src).Run(); e != nil {
		t.Fatal(e)
	}
	opt := Options{Cache: dir, RetainedRoot: filepath.Join(dir, "kept"), Tunnel: "none"}
	open := func(keep bool) *App {
		a := New(t.Context(), opt)
		if e := a.Select(src, false); e != nil {
			t.Fatal(e)
		}
		start := time.Now()
		if e := a.prepare(false, Preparation{Keep: keep}); e != nil {
			t.Fatal(e)
		}
		for time.Since(start) < 2*time.Minute {
			a.mu.RLock()
			s, p := a.stage, a.problem
			a.mu.RUnlock()
			if s == "ready" {
				t.Log("prepared or validated", time.Since(start))
				return a
			}
			if s == "error" {
				t.Fatal(p)
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("timeout")
		return nil
	}
	a := open(true)
	old := a.auth.Token()
	a.room.Restore(9)
	p := &room.Peer{Role: "host", Out: make(chan room.Event, 20), Stop: func() {}}
	a.room.Connect(p)
	a.room.Handle(p, room.Message{V: 1, Type: "command", Action: "seek", MediaTime: 19}, 0)
	a.Close()
	b := open(true)
	defer b.Close()
	if !b.entry.Reused || b.saved != 9 {
		t.Fatal("incorrect checkpoint", b.saved, b.storageNote)
	}
	if _, e := b.auth.Join(false, old, "", ""); e == nil {
		t.Fatal("stale invite")
	}
	if e := b.storage("resume", b.generation); e != nil {
		t.Fatal(e)
	}
	if pos, _ := b.room.Bookmark(); pos != 9 {
		t.Fatal(pos)
	}
	if e := b.storage("clear", b.generation); e != nil {
		t.Fatal(e)
	}
	path := b.dir
	if e := b.storage("delete", b.generation); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("copy retained")
	}
	if _, e := os.Stat(src); e != nil {
		t.Fatal(e)
	}
	c := open(false)
	path = c.dir
	c.Close()
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("temporary copy retained")
	}
}
