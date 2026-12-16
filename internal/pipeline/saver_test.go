package pipeline

import (
	"context"
	"errors"
	"film2gether/internal/probe"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaver(t *testing.T) {
	if os.Getenv("FILM2GETHER_TEST_SAVER") != "1" {
		t.Skip("opt-in 1080p CPU test")
	}
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	dir := t.TempDir()
	src := filepath.Join(t.TempDir(), "sample.mkv")
	if e := exec.Command(py, "../../testdata/generate.py", src, "--seconds", "15", "--size", "1920x1080").Run(); e != nil {
		t.Fatal(e)
	}
	m, e := probe.Inspect(t.Context(), src)
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	s, e := PreparePair(t.Context(), m, dir, func(Progress) {})
	t.Log(s, time.Since(start))
	if e != nil || s.Reduced == 0 || s.Reduced >= s.Original {
		t.Fatal(e, s.Warning)
	}
	for _, name := range []string{"master", "lite"} {
		b, e := os.ReadFile(filepath.Join(dir, name+".m3u8"))
		if e != nil || strings.Count(string(b), "TYPE=AUDIO,") != 2 || !strings.Contains(string(b), "sub0.m3u8") {
			t.Fatal("shared tracks", e)
		}
	}
	fallback := t.TempDir()
	failed, err := preparePair(t.Context(), m, fallback, func(Progress) {}, func(context.Context, probe.Movie, string) (string, error) {
		return "", errors.New("simulated unavailable device")
	})
	if err != nil || failed.Warning == "" || failed.Reduced != 0 || failed.Original != s.Original {
		t.Fatal("primary not preserved", failed, err)
	}
	if _, err = os.Stat(filepath.Join(fallback, "lite.m3u8")); !os.IsNotExist(err) {
		t.Fatal("advertised failed stream")
	}
	for _, pos := range []string{"0", "6", "12"} {
		c := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-xerror", "-ss", pos, "-i", "saver.m3u8", "-frames:v", "1", "-f", "null", "-")
		c.Dir = dir
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatal(e, string(b))
		}
	}
}
func TestSaverSafety(t *testing.T) {
	m := probe.Movie{CopyVideo: true, VideoRate: 8000000, Video: probe.Track{Pixel: "yuv420p", Width: 1920, Height: 1080}}
	if SaverReason(m) != "" {
		t.Fatal("SDR")
	}
	m.Video.Transfer = "smpte2084"
	if SaverReason(m) == "" {
		t.Fatal("HDR")
	}
	m.Video.Transfer = ""
	m.VideoRate = 1800000
	if SaverReason(m) == "" {
		t.Fatal("low rate")
	}
}
