package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"film2gether/internal/config"
	"film2gether/internal/server"
	"film2gether/internal/tunnel"
	"film2gether/web"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed VERSION
var versionFile string

var version = strings.TrimSpace(versionFile)

type desktop struct {
	ready func(string, func())
	close func()
}

var startDesktop func(context.Context, context.CancelFunc, string) (*desktop, error)
var reportError func(error)

type roots []string

func (r *roots) String() string { return strings.Join(*r, ", ") }
func (r *roots) Set(v string) error {
	p, e := config.Canonical(v)
	if e != nil {
		return e
	}
	s, e := os.Stat(p)
	if e != nil || !s.IsDir() {
		return errors.New("library must be a directory")
	}
	*r = append(*r, p)
	return nil
}
func main() {
	if err := run(); err != nil {
		slog.Error("film2gether stopped", "reason", err)
		if reportError != nil {
			reportError(err)
		}
		os.Exit(1)
	}
}
func setting(key string) string {
	if value := os.Getenv("FILM2GETHER_" + key); value != "" {
		return value
	}
	return os.Getenv("CINELINK_" + key)
}

func run() error {
	var libraries roots
	launch := flag.Bool("open", startDesktop != nil, "open this screening in the default browser (Windows)")
	port := flag.Int("port", 7890, "local host screen port")
	guest := flag.Int("guest-port", 7891, "guest origin port")
	provider := flag.String("tunnel", "cloudflared", "cloudflared, ngrok or none")
	public := flag.String("public-url", "", "public origin for --tunnel none")
	pass := flag.String("passphrase", "", "optional guest passphrase (defaults to FILM2GETHER_PASSPHRASE, then CINELINK_PASSPHRASE)")
	cache := flag.String("cache-dir", os.TempDir(), "parent for temporary session packages")
	cert := flag.String("tls-cert", "", "guest TLS certificate")
	key := flag.String("tls-key", "", "guest TLS private key")
	grace := flag.Duration("disconnect-grace", 5*time.Second, "time before a partner disconnect pauses playback")
	flag.Var(&libraries, "library", "folder available in the host file browser (repeatable)")
	flag.Parse()
	if *pass == "" {
		*pass = setting("PASSPHRASE")
	}
	if *grace < 0 || (*cert == "") != (*key == "") || flag.NArg() > 1 {
		return errors.New("check arguments with film2gether --help")
	}
	if *provider != "none" && *provider != "cloudflared" && *provider != "ngrok" {
		return errors.New("unknown tunnel provider")
	}
	if *public != "" {
		u, e := tunnel.Origin(*public)
		if e != nil {
			return e
		}
		*public = u
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var ui *desktop
	if *launch && startDesktop != nil {
		var err error
		ui, err = startDesktop(ctx, stop, *provider)
		if err != nil || ui == nil {
			return err
		}
		defer ui.close()
		explicit := map[string]bool{}
		flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
		if !explicit["port"] {
			*port = 0
		}
		if !explicit["guest-port"] {
			*guest = 0
		}
	} else {
		reportError = nil
	}
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("install %s on PATH, then restart film2gether (see docs/SETUP.md)", tool)
		}
	}
	if len(libraries) == 0 {
		if e := libraries.Set("."); e != nil {
			return e
		}
	}
	var ice []map[string]any
	iceJSON := setting("ICE_SERVERS")
	if iceJSON == "" {
		iceJSON = "[]"
	}
	if err := json.Unmarshal([]byte(iceJSON), &ice); err != nil {
		return errors.New("FILM2GETHER_ICE_SERVERS must be a JSON array")
	}
	ice = append([]map[string]any{{"urls": []string{"stun:stun.l.google.com:19302", "stun:stun.cloudflare.com:3478"}}}, ice...)
	base, e := filepath.Abs(*cache)
	if e != nil {
		return e
	}
	// Sweep stale, marked packages even when no new movie is selected.
	scratch, e := config.Cache(base)
	if e != nil {
		return e
	}
	if e = os.RemoveAll(scratch); e != nil {
		return e
	}
	listen := func(port int) (net.Listener, error) { return net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port)) }
	admin, e := listen(*port)
	if e != nil {
		return e
	}
	defer admin.Close()
	guests, e := listen(*guest)
	if e != nil {
		return e
	}
	defer guests.Close()
	scheme := "http://"
	if *cert != "" {
		scheme = "https://"
	}
	hostOrigin := "http://" + admin.Addr().String()
	app := server.New(ctx, server.Options{Roots: libraries, Cache: base, Passphrase: *pass, Tunnel: *provider, Public: *public, AdminOrigin: hostOrigin, GuestOrigin: scheme + guests.Addr().String(), ICE: ice, Grace: *grace})
	defer app.Close()
	serve := func(host bool) *http.Server {
		return &http.Server{Handler: app.Handler(host, web.Files()), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	}
	local, remote := serve(true), serve(false)
	fail := make(chan error, 2)
	go func() { fail <- local.Serve(admin) }()
	go func() {
		if *cert != "" {
			fail <- remote.ServeTLS(guests, *cert, *key)
		} else {
			fail <- remote.Serve(guests)
		}
	}()
	defer func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		local.Shutdown(shutdown)
		remote.Shutdown(shutdown)
	}()
	slog.Info("FILM2GETHER Cinema "+version+" | Open the host screen", "url", hostOrigin)
	if ui != nil && ctx.Err() == nil {
		ui.ready(hostOrigin+"/", app.StopSharing)
	}
	if flag.NArg() == 1 {
		p, e := config.Canonical(flag.Arg(0))
		if e != nil {
			return e
		}
		if e = app.Select(p, true); e != nil {
			return e
		}
	}
	select {
	case <-ctx.Done():
		return nil
	case e := <-fail:
		return e
	}
}
