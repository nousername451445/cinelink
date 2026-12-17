package pipeline

import (
	"film2gether/internal/probe"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestJump(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("ffmpeg unavailable")
	}
	src := filepath.Join(t.TempDir(), "test.mkv")
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	if b, e := exec.Command(py, "../../testdata/generate.py", src, "--seconds", "77").CombinedOutput(); e != nil {
		t.Fatal(e, string(b))
	}
	m, e := probe.Inspect(t.Context(), src)
	if e != nil {
		t.Fatal(e)
	}
	base, dir := t.TempDir(), t.TempDir()
	subtitles := "WEBVTT\n\n00:02.000 --> 00:03.000\npast\n\n00:34.000 --> 00:36.000\ncrossing\n\n00:42.000 --> 00:44.000\nnext\n"
	if e = os.WriteFile(filepath.Join(base, "sub0.vtt"), []byte(subtitles), 0600); e != nil {
		t.Fatal(e)
	}
	var last Snapshot
	var offset float64
	if e = Jump(t.Context(), m, base, dir, 43, 0, func(at float64, s Snapshot) { last = s; offset = at }); e != nil {
		t.Fatal(e)
	}
	if !last.Complete || math.Abs(offset-35) > .01 || math.Abs(offset+last.Until-m.Duration) > .01 {
		t.Fatal(offset, last.Until)
	}
	cues, e := os.ReadFile(filepath.Join(dir, "sub0.vtt"))
	if e != nil || strings.Contains(string(cues), "past") || !strings.Contains(string(cues), "00:00:00.000 --> 00:00:01.000\ncrossing") || !strings.Contains(string(cues), "00:00:07.000 --> 00:00:09.000\nnext") {
		t.Fatal(string(cues), e)
	}
	for _, name := range []string{"video", "audio0", "audio1"} {
		if b, e := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-xerror", "-i", filepath.Join(dir, name+".m3u8"), "-f", "null", "-").CombinedOutput(); e != nil {
			t.Fatal(e, string(b))
		}
	}
}

// Exercise a long first GOP with B frames and two surround tracks, including
// audio conversion after seeking to an input keyframe.
func TestJumpLongGOP(t *testing.T) {
	if os.Getenv("FILM2GETHER_TEST_EDGES") != "1" {
		t.Skip("additional FFmpeg fixture")
	}
	src := filepath.Join(t.TempDir(), "long.mkv")
	cmd := exec.CommandContext(t.Context(), "ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=25", "-f", "lavfi", "-i", "anullsrc=cl=5.1:r=48000", "-map", "0:v", "-map", "1:a", "-map", "1:a", "-c:v", "libx264", "-preset", "veryfast", "-g", "392", "-sc_threshold", "0", "-c:a", "ac3", "-t", "99", src)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(e, string(b))
	}
	m, err := probe.Inspect(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	var start float64
	var last Snapshot
	if err = Jump(t.Context(), m, t.TempDir(), t.TempDir(), 55, 0, func(s float64, snap Snapshot) { start, last = s, snap }); err != nil {
		t.Fatal(err)
	}
	if math.Abs(start-47.04) > .12 || !last.Complete || len(last.Lists) != 3 || math.Abs(start+last.Until-m.Duration) > .12 {
		t.Fatal(start, last.Until)
	}
}
