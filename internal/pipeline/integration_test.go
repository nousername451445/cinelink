package pipeline

import (
	"film2gether/internal/probe"
	"context"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMultiTrackVOD(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("install ffmpeg for integration")
	}
	dir := t.TempDir()
	movie := filepath.Join(dir, "fixture.mkv")
	python := "python"
	if _, e := exec.LookPath(python); e != nil {
		python = "python3"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if b, e := exec.CommandContext(ctx, python, "../../testdata/generate.py", movie).CombinedOutput(); e != nil {
		t.Fatalf("fixture: %v %s", e, b)
	}
	m, e := probe.Inspect(ctx, movie)
	if e != nil {
		t.Fatal(e)
	}
	if !m.CopyVideo || len(m.Audio) != 2 {
		t.Fatal(m)
	}
	if e = Prepare(ctx, m, dir, "", func(Progress) {}); e != nil {
		t.Fatal(e)
	}
	read := func(name string) string {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	master := read("master.m3u8")
	if strings.Count(master, "TYPE=AUDIO,") != 2 || strings.Count(master, "TYPE=SUBTITLES,") != 1 || !strings.Contains(master, "LANGUAGE=\"hin\"") {
		t.Fatal(master)
	}
	durations := regexp.MustCompile("#EXTINF:[^\n]+")
	expected := durations.FindAllString(read("video.m3u8"), -1)
	if len(expected) != 3 {
		t.Fatal(expected)
	}
	// Decode every independent rendition and inspect real fragment timestamps as
	// well as EXTINF. AAC frames cannot be split at fractional sample positions.
	starts := map[string][]float64{}
	for _, name := range []string{"video", "audio0", "audio1"} {
		if !slices.Equal(expected, durations.FindAllString(read(name+".m3u8"), -1)) {
			t.Fatal(name)
		}
		for i := range expected {
			segment := filepath.Join(dir, "sample.mp4")
			if e = os.WriteFile(segment, []byte(read(name+".mp4")+read(name+"-"+strconv.Itoa(i)+".m4s")), 0600); e != nil {
				t.Fatal(e)
			}
			out, e := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "packet=dts_time", "-of", "json", segment).Output()
			if e != nil {
				t.Fatal(e)
			}
			var data struct {
				Packets []struct {
					DTS string `json:"dts_time"`
				}
			}
			if e = json.Unmarshal(out, &data); e != nil || len(data.Packets) == 0 {
				t.Fatal("empty fragment", e)
			}
			d, e := strconv.ParseFloat(data.Packets[0].DTS, 64)
			if e != nil {
				t.Fatal(e)
			}
			starts[name] = append(starts[name], d)
		}
		decoder := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-i", name+".m3u8", "-f", "null", "-")
		decoder.Dir = dir
		if b, e := decoder.CombinedOutput(); e != nil {
			t.Fatalf("decode %s: %s", name, b)
		}
	}
	for i := range expected {
		for _, name := range []string{"audio0", "audio1"} {
			if math.Abs(starts["video"][i]-starts[name][i]) > .12 {
				t.Fatalf("misaligned packet times: %v", starts)
			}
		}
	}
	if !strings.Contains(read("sub0.vtt"), "Screening room") {
		t.Fatal("missing cue")
	}
}
