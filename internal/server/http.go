package server

import (
	"encoding/json"
	"errors"
	"film2gether/internal/auth"
	"film2gether/internal/config"
	"film2gether/internal/pipeline"
	"film2gether/internal/retained"
	"film2gether/internal/room"
	"film2gether/internal/tunnel"
	"film2gether/internal/ws"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func body(w http.ResponseWriter, r *http.Request, v any) bool {
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		http.Error(w, "JSON required", 415)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid JSON", 400)
		return false
	}
	return true
}
func cookieName(admin bool) string {
	if admin {
		return "film2gether_host"
	}
	return "film2gether_guest"
}
func cookie(r *http.Request, admin bool) string {
	c, e := r.Cookie(cookieName(admin))
	if e != nil {
		return ""
	}
	return c.Value
}
func (a *App) Handler(admin bool, ui fs.FS) http.Handler {
	mux := http.NewServeMux()
	role := "guest"
	if admin {
		role = "host"
	}
	mux.HandleFunc("GET /api/session", func(w http.ResponseWriter, r *http.Request) {
		joined := a.auth.Valid(admin, cookie(r, admin))
		a.mu.RLock()
		defer a.mu.RUnlock()
		v := map[string]any{"role": role, "joined": joined, "passphrase": !admin && a.auth.Protected(), "stage": a.stage, "progress": a.progress, "generation": a.generation}
		if admin || joined {
			v["movie"] = a.movie
			end := a.snapshot.Until
			if a.stage == "ready" {
				end = a.movie.Duration
			}
			priority, window, pending := a.room.JumpStatus()
			v["delivery"] = map[string]any{"priority": priority, "window": window, "pending": pending.Target, "playable": a.stage == "ready" || a.early, "complete": a.stage == "ready", "preparedUntil": end, "speed": a.snapshot.Speed, "holding": a.room.Holding(), "trial": a.trial, "ownerStarts": a.room.OwnerStarts()}
			v["ice"] = a.opt.ICE
		}
		if admin {
			v["traffic"] = a.traffic.report(a.movie)
			v["storage"] = map[string]any{"location": a.opt.RetainedRoot, "quota": retained.Quota, "estimate": pipeline.Estimate(a.movie), "keep": a.keep, "active": a.entry != nil, "bookmark": a.saved, "note": a.storageNote}
			v["error"] = a.problem
			v["encoder"] = a.encoder
			v["roots"] = a.opt.Roots
			v["canPickMovie"] = a.pickMovie != nil
			v["sharing"] = a.tunnelState
			if a.public != "" {
				v["invite"] = a.public + "/#t=" + a.auth.Token()
			}
		}
		jsonOut(w, v)
	})
	mux.HandleFunc("POST /api/join", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name, Token, Passphrase string
			Native                  bool
		}
		if !body(w, r, &req) {
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" || utf8.RuneCountInString(req.Name) > 48 {
			http.Error(w, "enter a name of 1 to 48 characters", 400)
			return
		}
		a.accounts.Lock()
		defer a.accounts.Unlock()
		a.mu.RLock()
		trial := a.trial
		a.mu.RUnlock()
		if req.Native && trial {
			http.Error(w, "Native HLS needs the completed movie. Join again after preparation.", 409)
			return
		}
		session, e := a.auth.Join(admin, req.Token, req.Passphrase, cookie(r, admin))
		if e != nil {
			status := 403
			if errors.Is(e, auth.ErrBusy) {
				status = 409
			}
			if errors.Is(e, auth.ErrRate) {
				status = 429
			}
			http.Error(w, e.Error(), status)
			return
		}
		id := a.auth.ID(admin, session)
		a.nextJoin++
		a.seats[id] = seat{name: req.Name, join: a.nextJoin, native: req.Native}
		a.room.Reserve(id, req.Name)
		http.SetCookie(w, &http.Cookie{Name: cookieName(admin), Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: tunnel.Secure(r.Header.Get("Origin"))})
		jsonOut(w, map[string]any{"ok": true, "join": a.nextJoin})
	})
	mux.HandleFunc("POST /api/participants", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Action, Target string }
		if !body(w, r, &req) {
			return
		}
		a.accounts.Lock()
		defer a.accounts.Unlock()
		actor := a.auth.ID(admin, cookie(r, admin))
		if !a.room.Manage(actor, req.Action, req.Target, func(id string) {
			a.auth.Remove(id)
			delete(a.seats, id)
		}) {
			http.Error(w, "This action is unavailable. Check the participant list.", 403)
			return
		}
		reply(w, nil)
	})
	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		session := cookie(r, admin)
		if !a.auth.Valid(admin, session) {
			http.Error(w, "join first", 401)
			return
		}
		join, _ := strconv.ParseUint(r.URL.Query().Get("join"), 10, 64)
		ws.Serve(a.ctx, w, r, a.room, func(p *room.Peer) bool {
			a.accounts.Lock()
			defer a.accounts.Unlock()
			id := a.auth.ID(admin, session)
			current, ok := a.seats[id]
			if !ok || current.join != join {
				return false
			}
			p.Role, p.Name = id, current.name
			a.room.Connect(p)
			return true
		})
	})
	mux.HandleFunc("GET /hls/{id}/{file}", func(w http.ResponseWriter, r *http.Request) {
		if !a.auth.Valid(admin, cookie(r, admin)) {
			http.Error(w, "join first", 401)
			return
		}
		file := r.PathValue("file")
		a.mu.RLock()
		dir, reader, snapshot := a.dir, &a.readers, a.snapshot
		id := r.PathValue("id")
		primary := strconv.Itoa(a.generation)
		allowed := id == primary && (a.stage == "ready" || a.early && snapshot.Files[file])
		if j := a.jump; j != nil && a.early && id == primary+"-"+strconv.FormatUint(j.id, 10) {
			_, active, _ := a.room.JumpStatus()
			dir, reader, snapshot = j.dir, &j.readers, j.snap
			allowed = active.ID == j.id && snapshot.Files[file]
		}
		if !allowed || !asset.MatchString(file) {
			a.mu.RUnlock()
			http.NotFound(w, r)
			return
		}
		if list, ok := snapshot.Lists[file]; ok {
			a.mu.RUnlock()
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			http.ServeContent(w, r, file, time.Time{}, strings.NewReader(list))
			return
		}
		root, e := os.OpenRoot(dir)
		if e != nil {
			a.mu.RUnlock()
			http.NotFound(w, r)
			return
		}
		gen := a.generation
		f, e := root.Open(file)
		root.Close()
		if e == nil {
			reader.Add(1)
			defer reader.Done()
		}
		a.mu.RUnlock()
		if e != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, e := f.Stat()
		if e != nil || !st.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", map[string]string{".m3u8": "application/vnd.apple.mpegurl", ".mp4": "video/mp4", ".m4s": "video/iso.segment", ".vtt": "text/vtt"}[filepath.Ext(file)])
		if !admin && r.Method == "GET" {
			id := a.auth.ID(false, cookie(r, false))
			counter := &counted{ResponseWriter: w}
			http.ServeContent(counter, r, file, st.ModTime(), f)
			a.mu.Lock()
			if gen == a.generation && id != "" {
				a.traffic.record(id, file, counter.n)
			}
			a.mu.Unlock()
			return
		}
		http.ServeContent(w, r, file, st.ModTime(), f)
	})
	if admin {
		a.adminRoutes(mux)
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		} else if !strings.HasPrefix(name, "assets/") || !fs.ValidPath(name) {
			http.NotFound(w, r)
			return
		}
		b, e := fs.ReadFile(ui, name)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(name)))
		w.Write(b)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; media-src 'self' blob:; worker-src 'self' blob:; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		local := a.opt.GuestOrigin
		if admin {
			local = a.opt.AdminOrigin
		}
		u, _ := url.Parse(local)
		a.mu.RLock()
		public := a.public
		a.mu.RUnlock()
		ext, _ := url.Parse(public)
		if r.Host != u.Host && (admin || ext == nil || r.Host != ext.Host) {
			http.Error(w, "unexpected host", 403)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" || r.URL.Path == "/ws" {
			origin := r.Header.Get("Origin")
			if origin == "" || (origin != local && (admin || origin != public)) {
				http.Error(w, "unexpected origin", 403)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

var asset = regexp.MustCompile("^(master[.]m3u8|(video|audio[0-9]+)([.](mp4|m3u8)|-[0-9]+[.]m4s)|sub[0-9]+[.](m3u8|vtt))$")

func (a *App) adminRoutes(mux *http.ServeMux) {
	if a.pickMovie != nil {
		mux.HandleFunc("POST /api/pick-movie", a.chooseMovie)
	}
	mux.HandleFunc("GET /api/library", func(w http.ResponseWriter, r *http.Request) {
		n, e := strconv.Atoi(r.URL.Query().Get("root"))
		if e != nil || n < 0 || n >= len(a.opt.Roots) {
			http.Error(w, "unknown library", 400)
			return
		}
		rel := r.URL.Query().Get("path")
		if rel == "" {
			rel = "."
		}
		dir, e := config.Resolve(a.opt.Roots[n], rel)
		if e != nil {
			http.Error(w, "outside library or unavailable", 400)
			return
		}
		entries, e := os.ReadDir(dir)
		if e != nil {
			http.Error(w, "cannot open folder", 400)
			return
		}
		type entry struct {
			Name string
			Dir  bool
		}
		files := []entry{}
		for _, d := range entries {
			if strings.HasPrefix(d.Name(), ".") {
				continue
			}
			p, e := config.Resolve(a.opt.Roots[n], filepath.Join(rel, d.Name()))
			if e != nil {
				continue
			}
			s, e := os.Stat(p)
			if e == nil && (s.IsDir() || s.Mode().IsRegular() && config.Movie(p)) {
				files = append(files, entry{d.Name(), s.IsDir()})
			}
		}
		jsonOut(w, files)
	})
	mux.HandleFunc("POST /api/select", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Root int
			Path string
		}
		if !body(w, r, &b) {
			return
		}
		p, e := a.cleanSelection(b.Root, b.Path)
		if e == nil {
			e = a.Select(p, false)
		}
		reply(w, e)
	})
	mux.HandleFunc("POST /api/prepare", func(w http.ResponseWriter, r *http.Request) {
		var b Preparation
		if body(w, r, &b) {
			a.op.Lock()
			defer a.op.Unlock()
			reply(w, a.prepare(b.Transcode, b))
		}
	})
	mux.HandleFunc("POST /api/storage", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Action     string
			Generation int
		}
		if body(w, r, &req) {
			reply(w, a.storage(req.Action, req.Generation))
		}
	})
	mux.HandleFunc("POST /api/invite", func(w http.ResponseWriter, r *http.Request) {
		var b struct{}
		if !body(w, r, &b) {
			return
		}
		a.resetGuests()
		reply(w, nil)
	})
	mux.HandleFunc("POST /api/tunnel", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Start bool }
		if !body(w, r, &b) {
			return
		}
		if !b.Start {
			a.StopSharing()
			reply(w, nil)
			return
		}
		_, e := a.tunnel.Start(a.opt.GuestOrigin)
		reply(w, e)
	})
}
func reply(w http.ResponseWriter, e error) {
	if e != nil {
		http.Error(w, fmt.Sprint(e), 400)
		return
	}
	jsonOut(w, map[string]bool{"ok": true})
}

// Only the native dialog supplies a path outside the configured library.
func (a *App) chooseMovie(w http.ResponseWriter, r *http.Request) {
	if !body(w, r, &struct{}{}) {
		return
	}
	if !a.pickerMu.TryLock() {
		http.Error(w, "A file picker is already open on this computer.", 409)
		return
	}
	defer a.pickerMu.Unlock()
	path, err := a.pickMovie()
	if err != nil {
		reply(w, err)
		return
	}
	if path == "" || r.Context().Err() != nil || a.ctx.Err() != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	path, err = config.Canonical(path)
	if err == nil {
		var info os.FileInfo
		info, err = os.Stat(path)
		if err == nil && (!info.Mode().IsRegular() || !config.Movie(path)) {
			err = errors.New("Choose a supported movie file.")
		}
	}
	if err == nil {
		err = a.Select(path, false)
	}
	reply(w, err)
}
