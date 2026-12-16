package pipeline

import (
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEvent(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("requires ffmpeg")
	}
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	dir := t.TempDir()
	src := filepath.Join(t.TempDir(), "sample.mkv")
	if e := exec.Command(py, "../../testdata/generate.py", src, "--seconds", "48").Run(); e != nil {
		t.Fatal(e)
	}
	m, e := probe.Inspect(t.Context(), src)
	if e != nil {
		t.Fatal(e)
	}
	var prev Snapshot
	var decoded bool
	check := func(s Snapshot) {
		for name, list := range s.Lists {
			if !strings.HasPrefix(list, prev.Lists[name]) || strings.Contains(list, "#EXT-X-ENDLIST") != s.Complete {
				t.Error("non-append playlist", name)
			}
			for _, line := range strings.Split(list, "\n") {
				if strings.HasSuffix(line, ".m4s") && !s.Files[line] {
					t.Error("missing reference", line)
				}
			}
		}
		for file := range s.Files {
			if _, ok := s.Lists[file]; !ok {
				if st, e := os.Stat(filepath.Join(dir, file)); e != nil || st.Size() == 0 {
					t.Error("missing", file)
				}
			}
		}
		if !decoded && !s.Complete {
			list := filepath.Join(dir, "check.m3u8")
			if e := os.WriteFile(list, []byte(s.Lists["video.m3u8"]), 0600); e != nil {
				t.Error(e)
			}
			if e := proc.Run(t.Context(), dir, "ffmpeg", []string{"-nostdin", "-v", "error", "-live_start_index", "0", "-i", list, "-frames:v", "1", "-f", "null", "-"}, true, nil, nil); e != nil {
				t.Error(e)
			}
			current, _ := os.ReadFile(filepath.Join(dir, "source.m3u8"))
			decoded = len(current) > 0 && !strings.Contains(string(current), "ENDLIST")
		}
		prev = s
	}
	then := time.Now()
	e = Run(t.Context(), m, dir, "", func(Progress) {}, Options{Publish: check, Pace: 4})
	if e != nil || !decoded || !prev.Complete || prev.Until != m.Duration {
		t.Fatal(e, decoded, prev.Until)
	}
	t.Log("early decode and completion", time.Since(then))
	for _, track := range []string{"video", "audio0", "audio1"} {
		if e := proc.Run(t.Context(), dir, "ffmpeg", []string{"-nostdin", "-v", "error", "-xerror", "-i", filepath.Join(dir, track+".m3u8"), "-f", "null", "-"}, true, nil, nil); e != nil {
			t.Fatal(e)
		}
	}
}
