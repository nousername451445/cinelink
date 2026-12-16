package server

import (
	"context"
	"errors"
	"film2gether/internal/auth"
	"film2gether/internal/config"
	"film2gether/internal/pipeline"
	"film2gether/internal/probe"
	"film2gether/internal/room"
	"film2gether/internal/tunnel"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Options struct {
	Roots                                                       []string
	Cache, Passphrase, Tunnel, Public, AdminOrigin, GuestOrigin string
	ICE                                                         any
	Grace                                                       time.Duration
}

// Platforms with an interactive picker register it during initialization.
var nativePicker func() (string, error)

// A seat can be joined from several tabs sharing one browser cookie.
// Only the most recently submitted join may reconnect to that seat.
type seat struct {
	name string
	join uint64
}

type App struct {
	pickMovie                                         func() (string, error)
	pickerMu                                          sync.Mutex
	opt                                               Options
	ctx                                               context.Context
	cancel                                            context.CancelFunc
	auth                                              *auth.Auth
	room                                              *room.Room
	tunnel                                            tunnel.TunnelProvider
	accounts                                          sync.Mutex
	seats                                             map[string]seat
	nextJoin                                          uint64
	op                                                sync.Mutex
	worker                                            context.CancelFunc
	done                                              chan struct{}
	mu                                                sync.RWMutex
	movie                                             probe.Movie
	stage, problem, encoder, dir, public, tunnelState string
	progress                                          pipeline.Progress
	generation                                        int
}

func New(ctx context.Context, opt Options) *App {
	ctx, cancel := context.WithCancel(ctx)
	a := &App{pickMovie: nativePicker, ctx: ctx, cancel: cancel, opt: opt, auth: auth.New(opt.Passphrase), room: room.New(opt.Grace), seats: map[string]seat{}, stage: "empty", tunnelState: "Off"}
	a.tunnel = tunnel.New(ctx, opt.Tunnel, opt.Public, func(u, s string) { a.mu.Lock(); a.public, a.tunnelState = u, s; a.mu.Unlock() })
	return a
}
func (a *App) stopWork() {
	if a.worker != nil {
		a.worker()
		<-a.done
		a.worker = nil
	}
	a.mu.Lock()
	d := a.dir
	a.dir = ""
	a.mu.Unlock()
	if d != "" {
		os.RemoveAll(d)
	}
}
func (a *App) Close() {
	a.cancel()
	a.op.Lock()
	defer a.op.Unlock()
	a.room.Close()
	a.tunnel.Stop()
	a.stopWork()
}
func (a *App) setError(e error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stage = "error"
	a.problem = e.Error()
}
func (a *App) Select(path string, auto bool) error {
	a.op.Lock()
	defer a.op.Unlock()
	a.stopWork()
	a.mu.RLock()
	switching := a.generation > 0
	a.mu.RUnlock()
	if switching {
		a.StopSharing()
	}
	a.room.Media(0)
	a.mu.Lock()
	a.generation++
	a.stage = "inspecting"
	a.movie = probe.Movie{}
	a.problem = ""
	a.encoder = ""
	a.progress = pipeline.Progress{}
	a.mu.Unlock()
	m, e := probe.Inspect(a.ctx, path)
	if e != nil {
		a.setError(e)
		return e
	}
	enc := ""
	if !m.CopyVideo {
		enc, e = pipeline.Encoder(a.ctx)
		if e != nil {
			a.setError(e)
			return e
		}
	}
	a.mu.Lock()
	a.movie = m
	a.stage = "selected"
	a.encoder = enc
	a.mu.Unlock()
	if auto && m.CopyVideo {
		return a.prepare(false)
	}
	return nil
}
func (a *App) prepare(consent bool) error {
	a.mu.RLock()
	m, stage, enc := a.movie, a.stage, a.encoder
	a.mu.RUnlock()
	if m.Path == "" || (stage != "selected" && stage != "error") {
		return errors.New("select a movie first")
	}
	if !m.CopyVideo && !consent {
		return errors.New("video conversion needs host confirmation")
	}
	a.stopWork()
	dir, e := config.Cache(a.opt.Cache)
	if e != nil {
		return e
	}
	ctx, cancel := context.WithCancel(a.ctx)
	done := make(chan struct{})
	a.worker, a.done = cancel, done
	a.mu.Lock()
	a.dir = dir
	a.stage = "preparing"
	a.problem = ""
	a.mu.Unlock()
	go func() {
		defer close(done)
		e := pipeline.Prepare(ctx, m, dir, enc, func(p pipeline.Progress) { a.mu.Lock(); a.progress = p; a.mu.Unlock() })
		if ctx.Err() != nil {
			return
		}
		if e != nil {
			a.setError(e)
			return
		}
		a.mu.Lock()
		a.stage = "ready"
		a.progress = pipeline.Progress{Percent: 100, Stage: "Ready"}
		a.mu.Unlock()
		a.room.Media(m.Duration)
	}()
	return nil
}
func (a *App) Prepare(consent bool) error {
	a.op.Lock()
	defer a.op.Unlock()
	return a.prepare(consent)
}
func (a *App) cleanSelection(root int, rel string) (string, error) {
	if root < 0 || root >= len(a.opt.Roots) {
		return "", errors.New("unknown library")
	}
	p, e := config.Resolve(a.opt.Roots[root], rel)
	if e != nil {
		return "", e
	}
	if !config.Movie(filepath.Base(p)) {
		return "", errors.New("unsupported movie file extension")
	}
	return p, nil
}

// StopSharing also ends guest access on local and externally managed routes.
// Automatic tunnel recovery does not call this method, so guests can reconnect.
func (a *App) StopSharing() {
	a.tunnel.Stop()
	a.resetGuests()
}

func (a *App) resetGuests() {
	a.accounts.Lock()
	defer a.accounts.Unlock()
	a.auth.Rotate()
	a.room.Revoke()
	for id := range a.seats {
		if id != "host" {
			delete(a.seats, id)
		}
	}
}
