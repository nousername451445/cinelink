package setup

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallVerifiedFilesOnly(t *testing.T) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, name := range []string{"release/bin/tool.exe", "release/bin/unrelated.exe"} {
		f, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte("verified")); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(buf.Bytes()) }))
	defer srv.Close()
	root := t.TempDir()
	b := Bundle{Version: "tool", URL: srv.URL, Size: int64(buf.Len()), Digest: fmt.Sprintf("%x", sha256.Sum256(buf.Bytes())), Files: []File{{"tool.exe", "release/bin/tool.exe", fmt.Sprintf("%x", sha256.Sum256([]byte("verified")))}}}
	install := func() error { return b.Install(context.Background(), root, func(int64) {}) }
	if err := install(); err != nil {
		t.Fatal(err)
	}
	if !b.Valid(root) {
		t.Fatal("missing verified tool")
	}
	if _, err := os.Stat(filepath.Join(b.Dir(root), "unrelated.exe")); !os.IsNotExist(err) {
		t.Fatal("unexpected archive member installed")
	}
	b.Digest = "bad digest"
	if install() == nil || !b.Valid(root) {
		t.Fatal("corrupt download replaced working tool")
	}
	if err := os.WriteFile(filepath.Join(b.Dir(root), "tool.exe"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if b.Valid(root) {
		t.Fatal("modified local tool accepted")
	}
}
