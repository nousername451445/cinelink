package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLibraryBoundary(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	if _, e := Resolve(root, "../outside"); e == nil {
		t.Fatal("accepted parent")
	}
	if e := os.Symlink(other, filepath.Join(root, "link")); e != nil {
		t.Skip("symlink creation unavailable")
	}
	if _, e := Resolve(root, "link"); e == nil {
		t.Fatal("accepted external target")
	}
}
