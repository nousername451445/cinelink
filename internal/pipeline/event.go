package pipeline

import (
	"context"
	"errors"
	"film2gether/internal/probe"
	"film2gether/internal/retained"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A snapshot is immutable. Only names in Files are public. Media playlists are
// served from this same snapshot, never read out of a file being rewritten.
type Snapshot struct {
	Lists        map[string]string
	Files        map[string]bool
	Until, Speed float64
	Complete     bool
}
type publisher struct {
	replay                *retained.Entry
	dir                   string
	movie                 probe.Movie
	ids                   map[uint32]string
	lists                 map[string]*strings.Builder
	files                 map[string]bool
	seq                   int
	seconds, speed, prior float64
	last                  time.Time
	samples               int
	publish               func(Snapshot)
}

func grow(ctx context.Context, dir string, m probe.Movie, opt Options, run func(context.Context) error) error {
	job, cancel := context.WithCancel(ctx)
	defer cancel()
	exit := make(chan error, 1)
	p := publisher{dir: dir, movie: m, publish: opt.Publish, replay: opt.Replay, last: time.Now()}
	go func() { exit <- run(job) }()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-exit:
			if err != nil {
				return err
			}
			return p.consume(ctx, true)
		case <-tick.C:
			if err := p.consume(ctx, false); err != nil {
				cancel()
				<-exit
				return err
			}
		}
	}
}

// A six-second cut just after a random access point may have to wait
// another ten seconds for the next one. Keep the advertised bound fixed.
const eventTarget = 16
const eventRate = 50000000

func (p *publisher) init() error {
	ids, codec, e := initSegments(p.dir, len(p.movie.Audio)+1)
	if e != nil {
		return e
	}
	if e = writeMaster(p.dir, p.movie, codec, eventRate); e != nil {
		return e
	}
	p.ids = ids
	p.lists = map[string]*strings.Builder{}
	p.files = map[string]bool{"master.m3u8": true}
	for i, t := range p.movie.Subtitles {
		if t.Supported {
			p.files[fmt.Sprintf("sub%d.vtt", i)] = true
			p.files[fmt.Sprintf("sub%d.m3u8", i)] = true
		}
	}
	for _, name := range ids {
		l := new(strings.Builder)
		fmt.Fprintf(l, "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:0\n#EXT-X-PLAYLIST-TYPE:EVENT\n#EXT-X-MAP:URI=\"%s.mp4\"\n", eventTarget, name)
		p.files[name+".mp4"] = true
		p.files[name+".m3u8"] = true
		p.lists[name] = l
	}
	return nil
}
func (p *publisher) consume(ctx context.Context, final bool) error {
	// FFmpeg commits this private, full-history playlist by rename after the fragments.
	b, e := stagingList(filepath.Join(p.dir, "source.m3u8"))
	if !final && e != nil {
		return nil
	}
	if e != nil {
		return e
	}
	ended := strings.HasSuffix(strings.TrimSpace(string(b)), "#EXT-X-ENDLIST")
	if !final && ended {
		return nil
	}
	if final && !ended {
		return errors.New("incomplete HLS output")
	}
	seq := 0
	before := p.seq
	var duration float64
	lines := strings.Split(string(b), "\n")
	if final {
		if e = reconcileTail(ctx, p.dir, lines, p.movie.Duration); e != nil {
			return e
		}
	}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if ext, ok := strings.CutPrefix(line, "#EXTINF:"); ok {
			duration, e = strconv.ParseFloat(strings.TrimSuffix(ext, ","), 64)
			if e != nil || !(duration > 0) || math.Round(duration) > eventTarget {
				return errors.New("unsupported keyframe spacing, retry full VOD")
			}
		}
		if line == "" || line[0] == '#' {
			continue
		}
		if line != fmt.Sprintf("source%d.m4s", seq) || duration <= 0 {
			return errors.New("unexpected staging sequence")
		}
		seq++
		if seq <= before {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if p.seq == 0 {
			if e = p.init(); e != nil {
				return e
			}
		}
		var sizes map[string]int64
		var hash string
		if p.replay != nil && p.seq == 0 {
			if p.replay.Begin(ctx) != nil {
				p.replay = nil
			}
		}
		if p.replay != nil {
			hash, e = p.replay.Source(ctx, line)
			if e != nil {
				return e
			}
			sizes, e = p.replay.Restore(ctx, p.seq, p.seconds+duration, hash, p.ids)
			if e != nil {
				return e
			}
		}
		if sizes == nil {
			sizes, e = splitSegment(p.dir, line, p.seq, p.ids)
		}
		if e != nil {
			return e
		}
		var audio int64
		for name, l := range p.lists {
			if sizes[name] == 0 {
				return errors.New("track gap, retry full VOD")
			}
			if name != "video" {
				audio = max(audio, sizes[name])
			}
			file := fmt.Sprintf("%s-%d.m4s", name, p.seq)
			fmt.Fprintf(l, "#EXTINF:%.6f,\n%s\n", duration, file)
			p.files[file] = true
		}
		if float64(sizes["video"]+audio)*8 > duration*eventRate {
			return errors.New("video exceeds trial bandwidth, retry full VOD")
		}
		if p.replay != nil {
			if err := p.replay.Record(ctx, p.seq, p.seconds+duration, hash, p.ids); err != nil {
				p.replay = nil
			}
		}
		if e = os.Remove(filepath.Join(p.dir, line)); e != nil {
			return e
		}
		p.seq++
		p.seconds += duration
		duration = 0
	}
	if !final && before == p.seq {
		return nil
	}
	if final && (p.seq == 0 || math.Abs(p.seconds-p.movie.Duration) > 1) {
		return errors.New("timeline mismatch, retry full VOD")
	}
	now := time.Now()
	if elapsed := now.Sub(p.last).Seconds(); elapsed >= .5 && p.seconds > p.prior {
		sample := (p.seconds - p.prior) / elapsed
		if p.samples == 0 {
			p.speed = sample
		} else {
			p.speed = math.Min(sample, .8*p.speed+.2*sample)
		}
		p.samples++
		p.last = now
		p.prior = p.seconds
	}
	snap := Snapshot{Lists: map[string]string{}, Files: map[string]bool{}, Until: math.Min(p.movie.Duration, p.seconds), Complete: final}
	if p.samples >= 2 {
		snap.Speed = .8 * p.speed
	}
	for name := range p.files {
		snap.Files[name] = true
	}
	for name, l := range p.lists {
		if final {
			l.WriteString("#EXT-X-ENDLIST\n")
		}
		file := name + ".m3u8"
		snap.Lists[file] = l.String()
		if final {
			if e = os.WriteFile(filepath.Join(p.dir, file), []byte(l.String()), 0600); e != nil {
				return e
			}
		}
	}
	if final {
		snap.Until = p.movie.Duration
		for _, name := range []string{"source.m3u8", "init.mp4"} {
			if e = os.Remove(filepath.Join(p.dir, name)); e != nil {
				return e
			}
		}
	}
	p.publish(snap)
	return nil
}
