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

func TestCacheUpgrade(t *testing.T) {
	root := t.TempDir()
	for name, mark := range map[string]string{"cinelink-99999999-1": "cinelink", "film2gether-99999999-2": "film2gether", "cinelink-99999999-3": "film2gether", "film2gether-99999999-4": "cinelink"} {
		dir := filepath.Join(root, name)
		if e := os.Mkdir(dir, 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(dir, "owner"), []byte(mark+"-v1 "+name), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if _, err := Cache(root); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"cinelink-99999999-1", "film2gether-99999999-2", "cinelink-99999999-3", "film2gether-99999999-4"} {
		_, e := os.Stat(filepath.Join(root, name))
		if os.IsNotExist(e) != (i < 2) {
			t.Fatalf("%s: %v", name, e)
		}
	}
}
