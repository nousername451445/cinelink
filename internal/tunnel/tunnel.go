package tunnel

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"film2gether/internal/proc"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

type TunnelProvider interface {
	Start(localAddr string) (publicURL string, err error)
	Stop()
}
type Provider struct {
	ctx          context.Context
	kind, public string
	change       func(string, string)
	mu           sync.Mutex
	cancel       context.CancelFunc
	done         chan struct{}
}

func New(ctx context.Context, kind, public string, change func(string, string)) *Provider {
	return &Provider{ctx: ctx, kind: kind, public: public, change: change}
}
func Origin(raw string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("enter a public http(s) origin without a path")
	}
	return u.Scheme + "://" + u.Host, nil
}

type result struct {
	url string
	err error
}

// cloudflared prints the origin on its own row in the startup table.
// A failed allocation also logs an HTTPS URL (the provider's API).
var quick = regexp.MustCompile(`(?:^|[|]\s*)(https://[a-z0-9-]+[.]trycloudflare[.]com)/?\s*[|]?$`)

func discover(kind, line string) string {
	if kind == "cloudflared" {
		match := quick.FindStringSubmatch(strings.TrimSpace(line))
		if match == nil || match[1] == "https://api.trycloudflare.com" {
			return ""
		}
		return match[1]
	}
	var v struct{ URL, Msg string }
	if json.Unmarshal([]byte(line), &v) == nil && v.Msg == "started tunnel" {
		s, _ := Origin(v.URL)
		return s
	}
	return ""
}

// Losing one edge connection must not withdraw a still-working origin.
// A printed URL alone does not prove registration or guest DNS resolution.
var connIndex = regexp.MustCompile("(?:^|\\s)connIndex=([0-9]+)(?:\\s|$)")

type quickRoute struct {
	url         string
	connections map[string]bool
}

func (q *quickRoute) observe(line string) string {
	if u := discover("cloudflared", line); u != "" {
		q.url = u
	}
	connected := strings.Contains(line, "Registered tunnel connection")
	lost := strings.Contains(line, "Connection terminated") ||
		strings.Contains(line, "Retrying connection in") ||
		strings.Contains(line, "Failed to serve tunnel connection")
	if connected || lost {
		index := ""
		if m := connIndex.FindStringSubmatch(line); m != nil {
			index = m[1]
		}
		if connected {
			if q.connections == nil {
				q.connections = make(map[string]bool)
			}
			if index != "" {
				delete(q.connections, "")
			}
			if index != "" || len(q.connections) == 0 {
				q.connections[index] = true
			}
		} else if index == "" || q.connections[""] {
			clear(q.connections)
		} else {
			delete(q.connections, index)
		}
	}
	if len(q.connections) == 0 {
		return ""
	}
	return q.url
}

func (p *Provider) Start(local string) (string, error) {
	p.mu.Lock()
	if p.cancel != nil {
		p.mu.Unlock()
		return "", errors.New("sharing is already active")
	}
	if p.kind == "none" {
		value := p.public
		if value == "" {
			value = local
		}
		s, e := Origin(value)
		if e == nil {
			p.cancel = func() {}
			p.change(s, "Sharing")
		}
		p.mu.Unlock()
		return s, e
	}
	if p.kind != "cloudflared" && p.kind != "ngrok" {
		p.mu.Unlock()
		return "", errors.New("unknown tunnel provider")
	}
	path, e := exec.LookPath(p.kind)
	if e != nil {
		p.mu.Unlock()
		return "", fmt.Errorf("install %s on PATH, or use --tunnel none", p.kind)
	}
	ctx, cancel := context.WithCancel(p.ctx)
	done := make(chan struct{})
	first := make(chan result, 1)
	p.cancel, p.done = cancel, done
	p.mu.Unlock()
	go func() {
		defer close(done)
		announced := false
		delay := time.Second
		failures := 0
		for ctx.Err() == nil {
			if !announced && failures == 0 {
				p.change("", "Connecting")
			} else {
				p.change("", "Reconnecting")
			}
			attempt, end := context.WithCancel(ctx)
			timer := time.AfterFunc(40*time.Second, end)
			rd, wr := io.Pipe()
			exit := make(chan error, 1)
			protocol := "http2"
			if failures%2 == 1 {
				protocol = "quic"
			}
			args := []string{"tunnel", "--no-autoupdate", "--protocol", protocol, "--url", local}
			if p.kind == "ngrok" {
				args = []string{"http", local, "--log", "stdout", "--log-format", "json"}
			}
			go func() { err := proc.Run(attempt, "", path, args, false, wr, wr); wr.Close(); exit <- err }()
			scanner := bufio.NewScanner(rd)
			var route quickRoute
			live := false
			var registered time.Time
			for scanner.Scan() {
				var s string
				if p.kind == "cloudflared" {
					s = route.observe(scanner.Text())
					if live {
						if s == "" {
							live = false
							p.change("", "Reconnecting")
							timer.Reset(45 * time.Second)
						}
						continue
					}
				} else {
					s = discover(p.kind, scanner.Text())
				}
				if s == "" {
					continue
				}
				timer.Stop()
				live = true
				registered = time.Now()
				failures = 0
				p.change(s, "Sharing")
				if !announced {
					first <- result{url: s}
					announced = true
				}
			}
			rd.Close()
			timer.Stop()
			end()
			runErr := <-exit
			if ctx.Err() != nil {
				return
			}
			if registered.IsZero() {
				failures++
			} else if time.Since(registered) > 30*time.Second {
				delay = time.Second
			}
			if !announced && (failures >= 3 || p.kind == "ngrok") {
				if route.url != "" {
					first <- result{err: errors.New("Cloudflare issued an address but could not connect. Retry Start sharing.")}
					return
				}
				if runErr != nil {
					var launchErr *exec.Error
					if errors.As(runErr, &launchErr) {
						first <- result{err: fmt.Errorf("cannot start %s: %w", p.kind, runErr)}
						return
					}
				}
				first <- result{err: fmt.Errorf("%s did not return a public URL; check its network access and configuration", p.kind)}
				return
			}
			p.change("", "Reconnecting")
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			delay = min(delay*2, 10*time.Second)
		}
	}()
	select {
	case r := <-first:
		if r.err != nil {
			p.mu.Lock()
			if p.done == done {
				p.stopLocked()
			}
			p.mu.Unlock()
		}
		return r.url, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
func (p *Provider) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopLocked()
}
func (p *Provider) stopLocked() {
	if p.cancel != nil {
		p.cancel()
		if p.done != nil {
			<-p.done
		}
		p.cancel = nil
		p.done = nil
	}
	p.change("", "Off")
}
func Secure(origin string) bool { return strings.HasPrefix(origin, "https://") }
