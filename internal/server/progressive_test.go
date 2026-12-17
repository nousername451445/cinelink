package server

import (
	"film2gether/web"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestReturnBrowser(t *testing.T)       { browserTrial(t, "return", "32", "320x180") }
func TestProgressiveBrowsers(t *testing.T) { browserTrial(t, "progressive", "84", "320x180") }
func TestEarlyStartBrowsers(t *testing.T)  { browserTrial(t, "progressive", "420", "320x180") }
func TestJumpBrowsers(t *testing.T)        { browserTrial(t, "jump", "420", "320x180") }
func browserTrial(t *testing.T, kind, duration, size string) {
	if os.Getenv("FILM2GETHER_BROWSER_TRIAL") != "1" {
		t.Skip("opt-in real-time browser trial")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "feature.mkv")
	py := "python"
	if _, e := exec.LookPath(py); e != nil {
		py = "python3"
	}
	if e := exec.Command(py, "../../testdata/generate.py", src, "--seconds", duration, "--size", size).Run(); e != nil {
		t.Fatal(e)
	}
	h, g := httptest.NewUnstartedServer(nil), httptest.NewUnstartedServer(nil)
	opts := Options{Roots: []string{dir}, RetainedRoot: filepath.Join(dir, "saved"), AdminOrigin: "http://" + h.Listener.Addr().String(), GuestOrigin: "http://" + g.Listener.Addr().String(), Cache: dir, Grace: 5 * time.Second, Tunnel: "none", testRate: 1.4}
	if duration == "420" {
		opts.testRate = 5.5
	}
	if kind == "jump" {
		opts.testRate = 4
	}
	a := New(t.Context(), opts)
	defer a.Close()
	h.Config.Handler = a.Handler(true, web.Files())
	g.Config.Handler = a.Handler(false, web.Files())
	h.Start()
	defer h.Close()
	g.Start()
	defer g.Close()
	if e := a.Select(src, false); e != nil {
		t.Fatal(e)
	}
	cmd := exec.CommandContext(t.Context(), "node", "../../web/tests/"+kind+".mjs", h.URL, g.URL)
	cmd.Env = append(os.Environ(), "TRIAL_KEY="+a.auth.Token(), "TRIAL_LENGTH="+duration)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
