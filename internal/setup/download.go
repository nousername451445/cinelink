// Package setup installs pinned tools into a private directory after consent.
package setup

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type Bundle struct {
	Name, Version, URL, Digest string
	Size                       int64
	Files                      []File
}
type File struct{ Name, Member, Digest string }

var Media = Bundle{
	Name: "FFmpeg and FFprobe", Version: "ffmpeg-9.1",
	URL:    "https://www.gyan.dev/ffmpeg/builds/packages/ffmpeg-9.1-essentials_build.zip",
	Digest: "b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd", Size: 119467219,
	Files: []File{
		{"ffmpeg.exe", "ffmpeg-9.1-essentials_build/bin/ffmpeg.exe", "ed8f66cb877087a96f5bbb40a2944f0e764f2ad8870d5cb647360d912e62bc07"},
		{"ffprobe.exe", "ffmpeg-9.1-essentials_build/bin/ffprobe.exe", "df0199f606faa88e9ad192732a7c3987acfb647663534c297772e17730611a08"},
	},
}

const cloudHash = "d0e5ea55d46d0d28e5b55029f5a960b08751594634eb75e43652aeeb0082bcba"

var Sharing = Bundle{
	Name: "Cloudflare Tunnel", Version: "cloudflared-2026.12.0",
	URL:    "https://github.com/cloudflare/cloudflared/releases/download/2026.12.0/cloudflared-windows-amd64.exe",
	Digest: cloudHash, Size: 55584112,
	Files: []File{{"cloudflared.exe", "", cloudHash}},
}

func (b Bundle) Dir(root string) string { return filepath.Join(root, b.Version) }
func (b Bundle) Valid(root string) bool {
	for _, f := range b.Files {
		file, err := os.Open(filepath.Join(b.Dir(root), f.Name))
		if err != nil {
			return false
		}
		h := sha256.New()
		_, err = io.Copy(h, io.LimitReader(file, 256<<20))
		file.Close()
		if err != nil || fmt.Sprintf("%x", h.Sum(nil)) != f.Digest {
			return false
		}
	}
	return true
}

type meter struct {
	total  int64
	report func(int64)
}

func (m *meter) Write(p []byte) (int, error) {
	m.total += int64(len(p))
	m.report(m.total)
	return len(p), nil
}

func (b Bundle) Install(ctx context.Context, root string, report func(int64)) error {
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(root, ".setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	payload := filepath.Join(tmp, "download")
	if err = b.download(ctx, payload, report); err != nil {
		return err
	}
	dest := b.Dir(tmp)
	if err = os.Mkdir(dest, 0700); err != nil {
		return err
	}
	if b.Files[0].Member == "" {
		err = os.Rename(payload, filepath.Join(dest, b.Files[0].Name))
	} else {
		err = b.unpack(payload, dest)
	}
	if err != nil {
		return err
	}
	if !b.Valid(tmp) {
		return errors.New("The extracted tools did not pass verification. Please try again.")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Publish only a complete, verified bundle. Preserve the previous copy on failure.
	old := filepath.Join(tmp, "old")
	target := b.Dir(root)
	err = os.Rename(target, old)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err = os.Rename(dest, target); err != nil {
		_ = os.Rename(old, target)
		return err
	}
	return nil
}

func (b Bundle) download(ctx context.Context, path string, report func(int64)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL, nil)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 20 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 8 {
			return errors.New("unexpected download redirect")
		}
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("Cannot reach the download site. Check your internet connection.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("The download site returned %s. Try again later.", res.Status)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(file, h, &meter{report: report}), io.LimitReader(res.Body, b.Size+1))
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n != b.Size || fmt.Sprintf("%x", h.Sum(nil)) != b.Digest {
		return errors.New("The download was incomplete or changed. Check for a newer FILM2GETHER release.")
	}
	return nil
}

func (b Bundle) unpack(path, dir string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, f := range b.Files {
		src, err := z.Open(f.Member)
		if err != nil {
			return err
		}
		out, err := os.OpenFile(filepath.Join(dir, f.Name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			src.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(src, 256<<20))
		src.Close()
		if e := out.Close(); err == nil {
			err = e
		}
		if err != nil {
			return err
		}
	}
	return nil
}
