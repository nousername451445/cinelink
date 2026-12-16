package retained

import (
	"film2gether/internal/probe"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStore(t *testing.T) {
	root := t.TempDir()
	write := func(path, value string) {
		t.Helper()
		if e := os.WriteFile(path, []byte(value), 0600); e != nil {
			t.Fatal(e)
		}
	}
	m := probe.Movie{Path: filepath.Join(root, "clip"), Duration: 48, Subtitles: []probe.Track{{Sidecar: filepath.Join(root, "clip.srt")}}}
	write(m.Path, "first")
	write(m.Subtitles[0].Sidecar, "srt")
	open := func(reuse bool) *Entry {
		t.Helper()
		x, e := Open(t.Context(), root, m, "copy", 8, 2048)
		if e != nil || x.Reused != reuse {
			t.Fatal(reuse, e)
		}
		return x
	}
	complete := func(x *Entry) {
		for _, f := range []string{"video-0.m4s", "video.mp4", "video.m3u8", "master.m3u8"} {
			write(filepath.Join(x.Dir, f), "test")
		}
		if e := x.Commit(t.Context(), m); e != nil {
			t.Fatal(e)
		}
	}
	x := open(false)
	complete(x)
	if _, e := Open(t.Context(), root, m, "copy", 8, 2048); e == nil {
		t.Fatal("second writer admitted")
	}
	if e := x.Save(17); e != nil {
		t.Fatal(e)
	}
	x.Close()
	write(filepath.Join(x.Dir, ".writing-aborted"), "{")
	x = open(true)
	if x.Position() != 17 {
		t.Fatal("lost time")
	}
	x.Close()
	st, _ := os.Stat(m.Path)
	write(m.Path, "other")
	os.Chtimes(m.Path, time.Now(), st.ModTime())
	y := open(false)
	if y.Dir == x.Dir {
		t.Fatal("size and mtime collision")
	}
	y.Close()
	write(m.Path, "first")
	os.Chtimes(m.Path, time.Now(), st.ModTime())
	write(filepath.Join(x.Dir, "video-0.m4s"), "oops")
	x = open(false)
	complete(x)
	x.Close()
	write(m.Subtitles[0].Sidecar, "changed")
	y = open(false)
	if y.Dir == x.Dir {
		t.Fatal("stale captions")
	}
	y.Close()
	if _, e := Open(t.Context(), root, m, "copy", 10, 1); e == nil {
		t.Fatal("quota exceeded")
	}
	other := filepath.Join(root, "unrelated")
	write(other, "sentinel")
	y, e := Open(t.Context(), root, m, "copy", 2048, 2048)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(x.Dir); !os.IsNotExist(e) {
		t.Fatal("expected eviction")
	}
	if _, e = os.Stat(other); e != nil {
		t.Fatal(e)
	}
	y.Close()
}
