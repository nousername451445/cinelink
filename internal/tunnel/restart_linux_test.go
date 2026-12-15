package tunnel

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReplacementInvite(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("MARKER", filepath.Join(dir, "started"))
	script := `#!/bin/sh
case "$*" in *"--protocol http2 --url http://127.0.0.1:7891") ;; *) exit 2;; esac
if test -e "$MARKER"; then name=second; else name=first; fi
echo "INF |  https://$name.trycloudflare.com   |"
echo "INF Registered tunnel connection connIndex=0"
if test "$name" = first; then touch "$MARKER"; exit 1; fi
exec sleep 30
`
	if err := os.WriteFile(filepath.Join(dir, "cloudflared"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	changes := make(chan string, 20)
	p := New(ctx, "cloudflared", "", func(url, state string) { changes <- url })
	defer p.Stop()
	url, err := p.Start("http://127.0.0.1:7891")
	if err != nil || url != "https://first.trycloudflare.com" {
		t.Fatal(url, err)
	}
	for _, want := range []string{"", "https://first.trycloudflare.com", "", "", "https://second.trycloudflare.com"} {
		select {
		case got := <-changes:
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestRetryStartupAndRecoverSameURL(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	script := `#!/bin/sh
case "$*" in *"--protocol http2"*) exit 1;; esac
echo "INF |  https://kept.trycloudflare.com   |"
echo "INF Registered tunnel connection connIndex=0"
echo "ERR Connection terminated"
echo "INF Registered tunnel connection connIndex=0"
exec sleep 30
`
	if err := os.WriteFile(filepath.Join(dir, "cloudflared"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	changes := make(chan string, 20)
	p := New(ctx, "cloudflared", "", func(url, state string) { changes <- state + url })
	defer p.Stop()
	u, err := p.Start("http://127.0.0.1:7891")
	if err != nil || u != "https://kept.trycloudflare.com" {
		t.Fatal(u, err)
	}
	for _, want := range []string{"Connecting", "Reconnecting", "Reconnecting", "Sharing" + u, "Reconnecting", "Sharing" + u} {
		select {
		case got := <-changes:
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
