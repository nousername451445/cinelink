package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"sync"
	"time"
)

type Auth struct {
	mu                sync.Mutex
	token, host, pass string
	guests            map[string]string
	next              uint64
	failures          int
	window            time.Time
}

func secret() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func New(pass string) *Auth {
	return &Auth{guests: map[string]string{}, token: secret(), host: secret(), pass: pass}
}
func same(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}
func (a *Auth) Token() string   { a.mu.Lock(); defer a.mu.Unlock(); return a.token }
func (a *Auth) Protected() bool { return a.pass != "" }
func (a *Auth) Valid(host bool, cookie string) bool {
	return a.ID(host, cookie) != ""
}

// Public seat IDs are independent of the private session cookies.
func (a *Auth) ID(host bool, cookie string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if host {
		if same(cookie, a.host) {
			return "host"
		}
		return ""
	}
	return a.guestID(cookie)
}
func (a *Auth) guestID(cookie string) string {
	for id, key := range a.guests {
		if same(cookie, key) {
			return id
		}
	}
	return ""
}
func (a *Auth) Remove(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.guests, id)
	a.token = secret()
	a.failures = 0
}

const MaxGuests = 4

var ErrBusy = errors.New("all four guest seats are taken. Ask the host to free a seat")
var ErrRate = errors.New("too many attempts; try again in a minute")
var ErrInvite = errors.New("check the invite and passphrase")

func (a *Auth) Join(host bool, token, pass, existing string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if host {
		return a.host, nil
	}
	if a.guestID(existing) != "" {
		return existing, nil
	}
	if time.Since(a.window) >= time.Minute {
		a.window = time.Now()
		a.failures = 0
	}
	if a.failures >= 12 {
		return "", ErrRate
	}
	tokenOK, passOK := same(token, a.token), same(pass, a.pass)
	if !tokenOK || !passOK {
		a.failures++
		return "", ErrInvite
	}
	if len(a.guests) >= MaxGuests {
		return "", ErrBusy
	}
	a.next++
	session := secret()
	a.guests["guest"+strconv.FormatUint(a.next, 10)] = session
	return session, nil
}
func (a *Auth) Rotate() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.token = secret()
	clear(a.guests)
	a.failures = 0
}
