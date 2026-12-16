package config

import (
	"errors"
	"film2gether/internal/proc"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var movieExt = map[string]bool{".mkv": true, ".mp4": true, ".mov": true, ".m4v": true, ".avi": true, ".webm": true, ".ts": true, ".m2ts": true, ".mpg": true, ".mpeg": true}

func Movie(path string) bool { return movieExt[strings.ToLower(filepath.Ext(path))] }
func Canonical(path string) (string, error) {
	abs, e := filepath.Abs(path)
	if e != nil {
		return "", e
	}
	return filepath.EvalSymlinks(abs)
}
func Resolve(root, relative string) (string, error) {
	if relative != "." && !filepath.IsLocal(relative) {
		return "", errors.New("choose a file inside the library")
	}
	p, e := Canonical(filepath.Join(root, relative))
	if e != nil {
		return "", e
	}
	rel, e := filepath.Rel(root, p)
	if e != nil || !filepath.IsLocal(rel) {
		return "", errors.New("path leaves library")
	}
	return p, nil
}

var cacheName = regexp.MustCompile("^(film2gether|cinelink)-([1-9][0-9]*)-[0-9]+$")

func Cache(base string) (string, error) {
	if err := os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return "", err
	}
	for _, d := range entries {
		m := cacheName.FindStringSubmatch(d.Name())
		if !d.IsDir() || m == nil {
			continue
		}
		pid, e := strconv.Atoi(m[2])
		if e != nil || proc.Alive(pid) {
			continue
		}
		path := filepath.Join(base, d.Name())
		marker := filepath.Join(path, "owner")
		st, e := os.Lstat(marker)
		if e != nil || !st.Mode().IsRegular() || st.Size() > 128 {
			continue
		}
		b, e := os.ReadFile(marker)
		if e == nil && string(b) == m[1]+"-v1 "+d.Name() {
			_ = os.RemoveAll(path)
		}
	}
	path, e := os.MkdirTemp(base, fmt.Sprintf("film2gether-%d-", os.Getpid()))
	if e != nil {
		return "", e
	}
	if e = os.WriteFile(filepath.Join(path, "owner"), []byte("film2gether-v1 "+filepath.Base(path)), 0600); e != nil {
		os.RemoveAll(path)
		return "", e
	}
	return path, nil
}
