package pipeline

import (
	"context"
	"film2gether/internal/probe"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

func label(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || unicode.IsControl(r) {
			return '_'
		}
		return r
	}, s)
}
func mediaLine(kind, group string, t probe.Track, i int, uri string, def bool) string {
	flag := "NO"
	if def {
		flag = "YES"
	}
	return fmt.Sprintf("#EXT-X-MEDIA:TYPE=%s,GROUP-ID=\"%s\",NAME=\"%d · %s\",LANGUAGE=\"%s\",DEFAULT=%s,AUTOSELECT=YES,URI=\"%s\"\n", kind, group, i+1, label(t.Title), label(t.Language), flag, uri)
}
func publish(ctx context.Context, dir string, m probe.Movie) error {
	ids, codec, e := initSegments(dir, len(m.Audio)+1)
	if e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(dir, "source.m3u8"))
	if e != nil {
		return e
	}
	source := strings.Split(strings.TrimSpace(string(b)), "\n")
	// VOD remains the compatibility path when the container duration also
	// includes a longer audio or subtitle track. Keep the muxer's value if unsure.
	_ = reconcileTail(ctx, dir, source, m.Duration)
	lists := map[string]*strings.Builder{}
	for _, name := range ids {
		lists[name] = new(strings.Builder)
	}
	peak := 0.
	seconds := 0.
	seq := 0
	gaps := map[string]bool{}
	for _, line := range source {
		if err := ctx.Err(); err != nil {
			return err
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#EXTINF:") {
			seconds, e = strconv.ParseFloat(strings.TrimSuffix(strings.TrimPrefix(line, "#EXTINF:"), ","), 64)
			if e != nil || seconds <= 0 {
				return fmt.Errorf("invalid segment duration")
			}
		}
		if strings.HasPrefix(line, "#") || line == "" {
			for name, list := range lists {
				fmt.Fprintln(list, strings.ReplaceAll(line, "\"init.mp4\"", "\""+name+".mp4\""))
			}
			continue
		}
		sizes, e := splitSegment(dir, line, seq, ids)
		if e != nil {
			return e
		}
		var audioMax int64
		for name, list := range lists {
			if sizes[name] == 0 {
				if name == "video" {
					return fmt.Errorf("empty video segment %d", seq)
				}
				fmt.Fprintln(list, "#EXT-X-GAP")
				gaps[name] = true
			}
			if name != "video" && sizes[name] > audioMax {
				audioMax = sizes[name]
			}
			fmt.Fprintf(list, "%s-%d.m4s\n", name, seq)
		}
		peak = math.Max(peak, float64((sizes["video"]+audioMax)*8)/seconds)
		if e = os.Remove(filepath.Join(dir, line)); e != nil {
			return e
		}
		seq++
	}
	for name, list := range lists {
		playlist := list.String()
		if gaps[name] {
			playlist = strings.Replace(playlist, "#EXT-X-VERSION:7", "#EXT-X-VERSION:8", 1)
		}
		if e = os.WriteFile(filepath.Join(dir, name+".m3u8"), []byte(playlist), 0600); e != nil {
			return e
		}
	}
	if e = writeMaster(dir, m, codec, peak); e != nil {
		return e
	}
	for _, f := range []string{"source.m3u8", "init.mp4"} {
		if e = os.Remove(filepath.Join(dir, f)); e != nil {
			return e
		}
	}
	return nil
}
func writeMaster(dir string, m probe.Movie, codec string, peak float64) error {
	var e error
	var master strings.Builder
	master.WriteString("#EXTM3U\n#EXT-X-VERSION:7\n")
	attrs := ""
	if len(m.Audio) > 0 {
		attrs += ",AUDIO=\"audio\""
		codec += ",mp4a.40.2"
	}
	for i, t := range m.Audio {
		master.WriteString(mediaLine("AUDIO", "audio", t, i, fmt.Sprintf("audio%d.m3u8", i), i == 0))
	}
	subs := 0
	for i, t := range m.Subtitles {
		if !t.Supported {
			continue
		}
		file := fmt.Sprintf("sub%d.m3u8", i)
		master.WriteString(mediaLine("SUBTITLES", "subs", t, i, file, false))
		subs++
		playlist := fmt.Sprintf("#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:%d\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXTINF:%.6f,\nsub%d.vtt\n#EXT-X-ENDLIST\n", int(math.Ceil(m.Duration)), m.Duration, i)
		if e = os.WriteFile(filepath.Join(dir, file), []byte(playlist), 0600); e != nil {
			return e
		}
	}
	if subs > 0 {
		attrs += ",SUBTITLES=\"subs\""
	}
	fmt.Fprintf(&master, "#EXT-X-STREAM-INF:BANDWIDTH=%d,CODECS=\"%s\",RESOLUTION=%dx%d%s\nvideo.m3u8\n", int64(peak*1.05), codec, m.Video.Width, m.Video.Height, attrs)
	return os.WriteFile(filepath.Join(dir, "master.m3u8"), []byte(master.String()), 0600)
}
