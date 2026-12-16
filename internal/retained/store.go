// Package retained manages host-only prepared media. The store lease deliberately
// serializes retained sessions across processes, including all reads and eviction.
package retained

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"film2gether/internal/probe"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

const Quota int64 = 20 << 30
const schema = 1

var ownedName = regexp.MustCompile("^[a-f0-9]{64}$")
var mediaName = regexp.MustCompile("^(master[.]m3u8|(video|saver|audio[0-9]+)([.](mp4|m3u8)|-[0-9]+[.]m4s)|sub[0-9]+[.](m3u8|vtt)|lite[.]m3u8)$")

type fileInfo struct {
	Size, Modified int64
	SHA256         string
}
type manifest struct {
	Schema       int
	Key, Profile string
	Inputs       []fileInfo
	Tracks       []int
	Duration     float64
	Through      map[string]float64
	Files        map[string]fileInfo
	LastUsed     int64
	Bytes        int64
	Complete     bool
}
type Entry struct {
	bookmark string
	log      journal
	Prior    float64
	Replayed int
	Dir      string
	root     string
	lease    *os.File
	data     manifest
	Reused   bool
	quota    int64
}

func DefaultRoot() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "FILM2GETHER", "prepared-v1")
}
func digest(ctx context.Context, path string) (fileInfo, error) {
	var out fileInfo
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() {
		return out, errors.New("expected a regular file")
	}
	f, e := os.Open(path)
	if e != nil {
		return out, e
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 256<<10)
	for {
		if e = ctx.Err(); e != nil {
			return out, e
		}
		n, err := f.Read(buf)
		h.Write(buf[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			return out, err
		}
	}
	after, e := f.Stat()
	if e != nil || !os.SameFile(st, after) || st.Size() != after.Size() || st.ModTime() != after.ModTime() {
		return out, errors.New("file changed while reading")
	}
	return fileInfo{st.Size(), st.ModTime().UnixNano(), hex.EncodeToString(h.Sum(nil))}, nil
}
func identity(ctx context.Context, m probe.Movie, profile string) (manifest, error) {
	v := manifest{Schema: schema, Duration: m.Duration, Profile: profile, Tracks: []int{m.Video.Index}}
	paths := []string{m.Path}
	for _, list := range [][]probe.Track{m.Audio, m.Subtitles} {
		for _, t := range list {
			v.Tracks = append(v.Tracks, t.Index)
			if t.Sidecar != "" {
				paths = append(paths, t.Sidecar)
			}
		}
	}
	for _, path := range paths {
		info, e := digest(ctx, path)
		if e != nil {
			return v, e
		}
		v.Inputs = append(v.Inputs, info)
	}
	// Include sidecar order, languages and stream metadata without persisting paths.
	b, e := json.Marshal([]any{v, m.Video, m.Audio, m.Subtitles})
	if e != nil {
		return v, e
	}
	v.Key = fmt.Sprintf("%x", sha256.Sum256(b))
	return v, nil
}
func atomic(path string, v any) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".writing-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	if e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func read(path string, v any) bool {
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 32<<20 {
		return false
	}
	b, e := os.ReadFile(path)
	return e == nil && json.Unmarshal(b, v) == nil
}
func owned(dir string) bool {
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() || !ownedName.MatchString(filepath.Base(dir)) {
		return false
	}
	var marker string
	return read(filepath.Join(dir, "owner"), &marker) && marker == "film2gether-prepared-v1 "+filepath.Base(dir)
}
func remove(dir string) error {
	if !owned(dir) {
		return errors.New("refusing to remove an unowned cache")
	}
	parent, e := os.OpenRoot(filepath.Dir(dir))
	if e != nil {
		return e
	}
	defer parent.Close()
	return parent.RemoveAll(filepath.Base(dir))
}
func (x *Entry) reserve(need int64) error {
	var candidates []manifest
	files, e := os.ReadDir(x.root)
	if e != nil {
		return e
	}
	for _, f := range files {
		if !f.IsDir() || !ownedName.MatchString(f.Name()) || f.Name() == x.data.Key || f.Name() == filepath.Base(x.replayDir()) {
			continue
		}
		dir := filepath.Join(x.root, f.Name())
		if !owned(dir) {
			continue
		}
		var item manifest
		if !read(filepath.Join(dir, "manifest.json"), &item) || !item.Complete || item.Key != f.Name() {
			// Keep interrupted journals eligible for least-recently-used eviction.
			st, e := os.Lstat(filepath.Join(dir, "cuts.json"))
			if e != nil || !st.Mode().IsRegular() {
				if e = remove(dir); e != nil {
					return e
				}
				continue
			}
			item.Key = f.Name()
			item.LastUsed = st.ModTime().UnixNano()
		}
		var bytes int64
		children, e := os.ReadDir(dir)
		if e != nil {
			return e
		}
		for _, c := range children {
			st, e := c.Info()
			if e != nil {
				return e
			}
			bytes += st.Size()
		}
		item.Bytes = bytes
		candidates = append(candidates, item)
		need += bytes
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].LastUsed < candidates[j].LastUsed })
	for _, v := range candidates {
		if need <= x.quota {
			break
		}
		if e = remove(filepath.Join(x.root, v.Key)); e != nil {
			return e
		}
		need -= v.Bytes
	}
	if need > x.quota {
		return errors.New("prepared copy exceeds retention limit")
	}
	return nil
}
func Open(ctx context.Context, root string, m probe.Movie, profile string, estimate, quota int64) (*Entry, error) {
	if root == "" || !filepath.IsAbs(root) {
		return nil, errors.New("user cache unavailable")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	if st, e := os.Lstat(root); e != nil || !st.IsDir() {
		return nil, errors.New("invalid cache directory")
	}
	lock, e := os.OpenFile(filepath.Join(root, "store.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			lock.Close()
		}
	}()
	if e = acquire(lock); e != nil {
		return nil, errors.New("retained storage is busy in another screening")
	}
	v, e := identity(ctx, m, profile)
	if e != nil {
		return nil, e
	}
	x := &Entry{bookmark: filepath.Join(root, v.Key+".time"), root: root, Dir: filepath.Join(root, v.Key), lease: lock, data: v, quota: quota}
	if _, e = os.Lstat(x.Dir); e == nil {
		if !owned(x.Dir) {
			return nil, errors.New("unexpected folder in prepared storage")
		}
		var saved manifest
		if read(x.path(), &saved) && saved.Key == v.Key && saved.Schema == schema && saved.Profile == profile && saved.Duration == m.Duration && saved.Complete && x.valid(ctx, saved) {
			x.data = saved
			x.Reused = true
			if e = x.touch(); e != nil {
				return nil, e
			}
			ok = true
			return x, nil
		}
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		if e = remove(x.Dir); e != nil {
			return nil, e
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	x.recover()
	if estimate > quota {
		return nil, errors.New("estimated size exceeds retention limit")
	}
	if e = x.reserve(estimate); e != nil {
		return nil, e
	}
	if e = os.Mkdir(x.Dir, 0700); e != nil {
		return nil, e
	}
	if e = atomic(filepath.Join(x.Dir, "owner"), "film2gether-prepared-v1 "+v.Key); e != nil {
		return nil, e
	}
	ok = true
	return x, nil
}
func (x *Entry) path() string { return filepath.Join(x.Dir, "manifest.json") }
func (x *Entry) touch() error {
	x.data.LastUsed = time.Now().UnixNano()
	return atomic(x.path(), x.data)
}
func (x *Entry) valid(ctx context.Context, v manifest) bool {
	if v.Files["master.m3u8"].Size == 0 || v.Files["video.m3u8"].Size == 0 || v.Files["video.mp4"].Size == 0 || v.Files["video-0.m4s"].Size == 0 {
		return false
	}
	files, e := os.ReadDir(x.Dir)
	if e != nil {
		return false
	}
	for _, f := range files {
		if mediaName.MatchString(f.Name()) {
			if _, ok := v.Files[f.Name()]; !ok {
				return false
			}
		}
	}
	for name, info := range v.Files {
		if !mediaName.MatchString(name) {
			return false
		}
		got, e := digest(ctx, filepath.Join(x.Dir, name))
		if e != nil || got != info {
			return false
		}
	}
	return true
}
func (x *Entry) Commit(ctx context.Context, m probe.Movie) error {
	v, e := identity(ctx, m, x.data.Profile)
	if e != nil {
		return e
	}
	if v.Key != x.data.Key {
		return errors.New("movie or subtitles changed during preparation")
	}
	v.Files = map[string]fileInfo{}
	v.Through = map[string]float64{}
	files, e := os.ReadDir(x.Dir)
	if e != nil {
		return e
	}
	for _, f := range files {
		if f.Name() == "owner" {
			continue
		}
		if !mediaName.MatchString(f.Name()) {
			return errors.New("unexpected prepared artifact")
		}
		info, e := digest(ctx, filepath.Join(x.Dir, f.Name()))
		if e != nil {
			return e
		}
		v.Files[f.Name()] = info
		v.Bytes += info.Size
		if filepath.Ext(f.Name()) == ".m3u8" {
			v.Through[f.Name()] = m.Duration
		}
	}
	if v.Files["master.m3u8"].Size == 0 || v.Files["video-0.m4s"].Size == 0 {
		return errors.New("incomplete package")
	}
	if e = x.reserve(v.Bytes); e != nil {
		return e
	}
	x.data = v
	x.data.Complete = true
	if e = x.touch(); e != nil {
		x.data.Complete = false
		return e
	}
	return nil
}
func (x *Entry) Position() float64 {
	var pos float64
	if read(x.bookmark, &pos) && pos > 0 && pos < x.data.Duration {
		return pos
	}
	return 0
}
func (x *Entry) Save(t float64) error { return atomic(x.bookmark, t) }
func (x *Entry) Delete() error {
	if e := remove(x.Dir); e != nil {
		return e
	}
	x.discard()
	x.data.Complete = false
	return nil
}
func (x *Entry) Close() {
	if x.data.Complete {
		x.discard()
	}
	if !x.data.Complete && owned(x.Dir) {
		_ = remove(x.Dir)
	}
	x.lease.Close()
}
