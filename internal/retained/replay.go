package retained

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// Replay stores only complete aligned sets, never encoder state. Its input
// fingerprint includes the original moof timing and mdat for every track.
type boundary struct {
	Source string
	End    float64
	Parts  map[string]fileInfo
}
type journal struct {
	Schema    int
	Key, Init string
	Cuts      []boundary
}

func (x *Entry) replayDir() string {
	return filepath.Join(x.root, fmt.Sprintf("%x", sha256.Sum256([]byte("replay:"+x.data.Key))))
}
func (x *Entry) recover() {
	dir := x.replayDir()
	var j journal
	if owned(dir) && read(filepath.Join(dir, "cuts.json"), &j) && j.Schema == schema && j.Key == x.data.Key && len(j.Cuts) > 0 {
		x.log = j
		x.Prior = j.Cuts[len(j.Cuts)-1].End
	}
}
func (x *Entry) discard() {
	if owned(x.replayDir()) {
		_ = remove(x.replayDir())
	}
	x.log = journal{}
}
func (x *Entry) Begin(ctx context.Context) error {
	init, e := digest(ctx, filepath.Join(x.Dir, "init.mp4"))
	if e != nil {
		return e
	}
	if init.SHA256 != x.log.Init {
		x.discard()
	}
	dir := x.replayDir()
	if !owned(dir) {
		if e = os.Mkdir(dir, 0700); e != nil {
			return e
		}
		if e = atomic(filepath.Join(dir, "owner"), "film2gether-prepared-v1 "+filepath.Base(dir)); e != nil {
			return e
		}
	}
	x.log.Init = init.SHA256
	x.log.Key = x.data.Key
	x.log.Schema = schema
	return nil
}
func (x *Entry) Source(ctx context.Context, file string) (string, error) {
	d, e := digest(ctx, filepath.Join(x.Dir, file))
	return d.SHA256, e
}
func (x *Entry) Restore(ctx context.Context, seq int, end float64, source string, ids map[uint32]string) (map[string]int64, error) {
	if seq >= len(x.log.Cuts) {
		return nil, nil
	}
	cut := x.log.Cuts[seq]
	sizes := map[string]int64{}
	if cut.Source == source && cut.End == end {
		for _, name := range ids {
			file := fmt.Sprintf("%s-%d.m4s", name, seq)
			info, e := digest(ctx, filepath.Join(x.replayDir(), file))
			if e != nil || info != cut.Parts[file] {
				break
			}
			sizes[name] = info.Size
		}
	}
	if len(sizes) != len(ids) {
		x.log.Cuts = x.log.Cuts[:seq]
		return nil, nil
	}
	for _, name := range ids {
		file := fmt.Sprintf("%s-%d.m4s", name, seq)
		if e := os.Link(filepath.Join(x.replayDir(), file), filepath.Join(x.Dir, file)); e != nil {
			return nil, e
		}
	}
	x.Replayed++
	return sizes, nil
}
func (x *Entry) Record(ctx context.Context, seq int, end float64, source string, ids map[uint32]string) error {
	if seq < len(x.log.Cuts) {
		return nil
	}
	cut := boundary{Source: source, End: end, Parts: map[string]fileInfo{}}
	for _, name := range ids {
		file := fmt.Sprintf("%s-%d.m4s", name, seq)
		input := filepath.Join(x.Dir, file)
		info, e := digest(ctx, input)
		if e != nil {
			return e
		}
		cut.Parts[file] = info
		dest := filepath.Join(x.replayDir(), file)
		if e = os.Remove(dest); e != nil && !os.IsNotExist(e) {
			return e
		}
		if e = os.Link(input, dest); e != nil {
			return e
		}
	}
	x.log.Cuts = append(x.log.Cuts, cut)
	return atomic(filepath.Join(x.replayDir(), "cuts.json"), x.log)
}
