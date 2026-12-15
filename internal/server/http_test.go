package server

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestListenerBoundaries(t *testing.T) {
	host, guest := "http://127.0.0.1:7890", "http://127.0.0.1:7891"
	a := New(context.Background(), Options{AdminOrigin: host, GuestOrigin: guest, Cache: t.TempDir(), Grace: time.Second})
	defer a.Close()
	var ui fs.FS = fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("player")}}
	request := func(admin bool, method, path, origin, body string) *httptest.ResponseRecorder {
		base := guest
		if admin {
			base = host
		}
		r := httptest.NewRequest(method, base+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		a.Handler(admin, ui).ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"/api/library", "/api/invite", "/api/prepare", "/api/select", "/api/tunnel"} {
		w := request(false, "GET", path, guest, "")
		if w.Code != 404 && w.Code != 405 {
			t.Fatal(path, w.Code)
		}
	}
	if w := request(false, "GET", "/hls/1/master.m3u8", "", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := request(true, "POST", "/api/join", "https://example.org", "{}"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := request(false, "GET", "/ws", "https://example.org", ""); w.Code != 403 {
		t.Fatal(w.Code)
	}
	token := a.auth.Token()
	join := "{\"name\":\"Guest\",\"token\":\"" + token + "\"}"
	w := request(false, "POST", "/api/join", guest, join)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || !a.auth.Valid(false, c.Value) {
		t.Fatal("guest cookie properties")
	}
	for range 3 {
		if request(false, "POST", "/api/join", guest, join).Code != 200 {
			t.Fatal("guest refused")
		}
	}
	if w = request(false, "POST", "/api/join", guest, join); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w = request(true, "POST", "/api/invite", host, "{}"); w.Code != 200 || a.auth.Valid(false, c.Value) {
		t.Fatal("revocation")
	}
	if w = request(false, "GET", "/api/session", guest, ""); strings.Contains(w.Body.String(), "invite") || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal(w.Body.String())
	}
	old := a.auth.Token()
	payload := strings.Replace(join, token, old, 1)
	w = request(false, "POST", "/api/join", guest, payload)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	session := w.Result().Cookies()[0].Value
	if w = request(true, "POST", "/api/tunnel", host, `{"start":false}`); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if a.auth.Valid(false, session) || len(a.seats) != 0 {
		t.Fatal("stop sharing retained guest access")
	}
	if w = request(false, "POST", "/api/join", guest, payload); w.Code != 403 {
		t.Fatal("old invite accepted after stop")
	}
}
