package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMoviePicker(t *testing.T) {
	const local = "http://127.0.0.1:7890"
	const guest = "http://127.0.0.1:7891"
	a := New(context.Background(), Options{AdminOrigin: local, GuestOrigin: guest, Roots: []string{t.TempDir()}, Cache: t.TempDir()})
	defer a.Close()
	calls := 0
	path := ""
	a.pickMovie = func() (string, error) { calls++; return path, nil }
	run := func(admin bool, payload string) int {
		origin := guest
		if admin {
			origin = local
		}
		r := httptest.NewRequest("POST", origin+"/api/pick-movie", strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		a.Handler(admin, fstest.MapFS{}).ServeHTTP(w, r)
		return w.Code
	}
	if run(false, "{}") < 400 || run(true, `{"path":"other.mp4"}`) != http.StatusBadRequest || calls != 0 {
		t.Fatal("picker accepted a guest request or a browser path")
	}
	if run(true, "{}") != 204 || a.generation != 0 {
		t.Fatal("cancel changed selection")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("requires ffprobe")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("requires ffmpeg")
	}
	python, err := exec.LookPath("python")
	if err != nil {
		python, err = exec.LookPath("python3")
		if err != nil {
			t.Skip("requires Python 3")
		}
	}
	path = filepath.Join(t.TempDir(), "Movie night.mkv")
	if out, err := exec.Command(python, "../../testdata/generate.py", path, "--seconds", "2").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if run(true, "{}") != 200 || a.movie.Name != "Movie night.mkv" || a.stage != "selected" {
		t.Fatalf("selection failed: %s %s", a.stage, a.problem)
	}
	path = ""
	if run(true, "{}") != 204 || a.generation != 1 || a.movie.Name != "Movie night.mkv" {
		t.Fatal("lost movie on cancel")
	}
	old := a.auth.Token()
	session, err := a.auth.Join(false, old, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Select(a.movie.Path, false); err != nil {
		t.Fatal(err)
	}
	if a.auth.Valid(false, session) || old == a.auth.Token() {
		t.Fatal("switching movies retained guest access")
	}
}
