// Package room serializes timeline changes and outbound events under one lock.
package room

import (
	"encoding/json"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const Protocol = 1

type State struct {
	Window     uint64  `json:"window,omitempty"`
	Offset     float64 `json:"offset,omitempty"`
	Preparing  bool    `json:"preparing,omitempty"`
	Status     string  `json:"status"`
	MediaTime  float64 `json:"mediaTime"`
	ServerTime int64   `json:"serverTime"`
	Version    uint64  `json:"version"`
}
type Chat struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Role string `json:"role"`
	Time int64  `json:"time"`
}
type Event map[string]any
type Message struct {
	V                      int
	Type, Action, Text, To string
	Active                 bool
	MediaTime              float64
	Version                uint64
	T0                     float64
	Signal                 json.RawMessage
}
type Peer struct {
	Role, Name string
	Calling    bool
	Out        chan Event
	Stop       func()
}
type Room struct {
	seekPlan
	choosing, ownerStarts bool
	available, speed      float64
	growing, hold         bool
	mu                    sync.Mutex
	changes               chan struct{}
	settled               float64
	peers                 map[string]*Peer
	known                 map[string]bool
	members               map[string]string
	hosts                 map[string]bool
	epoch                 map[string]int
	state                 State
	duration              float64
	wantPlay, resume      bool
	ready                 map[string]bool
	history               []Chat
	grace                 time.Duration
	now                   func() time.Time
}

func New(grace time.Duration) *Room {
	return &Room{changes: make(chan struct{}, 1), members: map[string]string{}, hosts: map[string]bool{"host": true}, peers: map[string]*Peer{}, known: map[string]bool{}, epoch: map[string]int{}, grace: grace, now: time.Now, state: State{Status: "paused"}}
}
func (r *Room) send(p *Peer, e Event) {
	if _, ok := e["v"]; !ok {
		e["v"] = Protocol
	}
	select {
	case p.Out <- e:
	default:
		p.Stop()
	}
}
func (r *Room) broadcast(e Event) {
	for _, p := range r.peers {
		r.send(p, e)
	}
}
func (r *Room) stateEvent() { r.broadcast(Event{"type": "state", "state": r.state}) }
func (r *Room) presence() {
	names := map[string]string{}
	members := map[string]Event{}
	for id, name := range r.members {
		p := r.peers[id]
		if p != nil {
			names[id] = name
		}
		members[id] = Event{"name": name, "online": p != nil, "host": r.hosts[id], "calling": p != nil && p.Calling}
	}
	r.broadcast(Event{"type": "presence", "peers": names, "members": members})
}

// Reserve makes disconnected seats visible even if a browser never opens its socket.
func (r *Room) Reserve(id, name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.members[id] = name
	r.presence()
}

func (r *Room) Manage(actor, action, target string, revoke func(string)) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.hosts[actor] || target == "host" || r.members[target] == "" {
		return false
	}
	switch action {
	case "promote", "demote":
		if actor != "host" {
			return false
		}
		r.hosts[target] = action == "promote"
	case "remove":
		if r.hosts[target] && actor != "host" {
			return false
		}
		revoke(target)
		r.drop(target)
		if r.state.Status == "waiting" {
			r.release(r.now().UnixMilli())
		}
	default:
		return false
	}
	r.presence()
	return true
}
func (r *Room) drop(id string) {
	if p := r.peers[id]; p != nil {
		p.Stop()
	}
	delete(r.peers, id)
	delete(r.members, id)
	delete(r.hosts, id)
	delete(r.known, id)
	delete(r.ready, id)
	delete(r.epoch, id)
}
func (r *Room) set(status string, t float64, at int64) {
	if status != "waiting" {
		r.hold = false
	}
	if status != "waiting" && r.pending.ID != 0 {
		r.stopPending()
	}
	// A pause/disconnect can restore the last confirmed timestamp while
	// viewers are still loading a different window.
	if status == "paused" && r.active.ID != 0 && (t < r.active.Start || t > r.active.End) {
		r.active = Range{}
		r.frozen = false
		r.signal(Request{})
		r.broadcast(Event{"type": "media"})
	}
	r.state = State{Status: status, MediaTime: math.Max(0, math.Min(r.duration, t)), ServerTime: at, Version: r.state.Version + 1, Window: r.active.ID, Offset: r.active.Start, Preparing: r.pending.ID != 0}
	if status != "waiting" {
		r.settled = r.state.MediaTime
		select {
		case r.changes <- struct{}{}:
		default:
		}
	}
	r.stateEvent()
}
func (r *Room) Changes() <-chan struct{} { return r.changes }
func (r *Room) Bookmark() (float64, uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state.Status == "waiting" {
		return r.settled, r.state.Version
	}
	return r.position(r.now().UnixMilli()), r.state.Version
}

// Guard a saved screening before exposing its media to any connected peer.
func (r *Room) AwaitChoice(pending bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.choosing = pending
	if pending {
		r.ownerStarts = true
	}
}
func (r *Room) OwnerStarts() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ownerStarts
}
func (r *Room) Restore(pos float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resume = false
	r.wantPlay = false
	r.choosing = false
	r.set("paused", pos, r.now().UnixMilli())
}
func (r *Room) confirmed(now int64) float64 {
	if r.state.Status == "waiting" {
		return r.settled
	}
	return r.position(now)
}
func (r *Room) position(now int64) float64 {
	t := r.state.MediaTime
	if r.state.Status == "playing" {
		t += math.Max(0, float64(now-r.state.ServerTime)/1000)
	}
	return math.Min(r.duration, t)
}
func (r *Room) wait(t float64, play bool) {
	if r.state.Status == "playing" {
		r.settled = r.position(r.now().UnixMilli())
	}
	// The previous worker may have been cancelled by a newer seek.
	// Start another only if play actually needs more of the frozen tail.
	if r.pending.ID == 0 && r.growing && r.requests != nil && play {
		if r.active.ID != 0 && (t < r.active.Start || r.frozen && r.lowLead(t)) {
			if t <= r.available-6 {
				r.toPrimary(t, play)
			} else {
				r.waitForJump(t, play)
			}
			return
		}
		if r.active.ID == 0 && t > r.available && t >= 12 {
			r.waitForJump(t, play)
			return
		}
	}
	r.hold = r.pending.ID != 0 || play && r.lowLead(t)
	r.wantPlay = play
	r.resume = false
	r.ready = map[string]bool{}
	r.set("waiting", t, r.now().UnixMilli())
}
func (r *Room) Media(duration float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seekPlan = seekPlan{}
	if duration == 0 {
		r.choosing = false
		r.ownerStarts = false
	}
	r.duration = duration
	r.growing = false
	r.hold = false
	r.resume = false
	r.wantPlay = false
	r.set("paused", 0, r.now().UnixMilli())
	r.broadcast(Event{"type": "media"})
}
func (r *Room) Connect(p *Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if old := r.peers[p.Role]; old != nil {
		old.Stop()
	}
	r.epoch[p.Role]++
	r.peers[p.Role] = p
	r.members[p.Role] = p.Name
	r.known[p.Role] = true
	r.send(p, Event{"type": "hello", "role": p.Role, "history": append([]Chat{}, r.history...)})
	r.presence()
	if r.duration > 0 {
		r.wait(r.position(r.now().UnixMilli()), r.resume || r.state.Status == "playing" || r.state.Status == "waiting" && r.wantPlay)
	} else {
		r.stateEvent()
	}
}
func (r *Room) Disconnect(p *Peer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.peers[p.Role] != p {
		return
	}
	delete(r.peers, p.Role)
	delete(r.ready, p.Role)
	r.presence()
	epoch := r.epoch[p.Role]
	time.AfterFunc(r.grace, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.epoch[p.Role] != epoch || r.peers[p.Role] != nil {
			return
		}
		delete(r.known, p.Role)
		r.resume = r.resume || r.state.Status == "playing" || r.state.Status == "waiting" && r.wantPlay
		r.set("paused", r.confirmed(r.now().UnixMilli()), r.now().UnixMilli())
		r.broadcast(Event{"type": "disconnect", "role": p.Role})
	})
}
func (r *Room) Revoke() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id := range r.members {
		if id != "host" {
			r.drop(id)
		}
	}
	r.broadcast(Event{"type": "clear"})
	r.history = nil
	r.resume = false
	r.set("paused", r.confirmed(r.now().UnixMilli()), r.now().UnixMilli())
	r.presence()
}
func (r *Room) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.peers {
		p.Stop()
	}
}
func (r *Room) Handle(p *Peer, m Message, received int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.peers[p.Role] != p || m.V != Protocol {
		return
	}
	now := r.now().UnixMilli()
	switch m.Type {
	case "ping":
		r.send(p, Event{"type": "pong", "t0": m.T0, "t1": received, "t2": now})
	case "command":
		if r.duration <= 0 || r.choosing || (r.ownerStarts && p.Role != "host") {
			return
		}
		switch m.Action {
		case "play":
			r.ownerStarts = false
			r.wait(r.position(now), true)
		case "pause":
			r.resume = false
			r.wantPlay = false
			r.set("paused", r.confirmed(now), now)
		case "seek":
			if !math.IsNaN(m.MediaTime) && !math.IsInf(m.MediaTime, 0) {
				r.seek(p, math.Max(0, math.Min(m.MediaTime, r.duration)))
			}
		case "ended":
			if r.state.Status == "playing" && r.position(now) >= r.duration-.5 {
				r.set("paused", r.duration, now)
			}
		}
	case "stall":
		if m.Version == r.state.Version && r.state.Status == "playing" {
			r.wait(r.position(now), true)
		}
	case "ready":
		if r.state.Status != "waiting" || m.Version != r.state.Version {
			return
		}
		r.ready[p.Role] = true
		r.release(now)
	case "chat":
		if strings.TrimSpace(m.Text) == "" || utf8.RuneCountInString(m.Text) > 2000 {
			return
		}
		c := Chat{p.Name, m.Text, p.Role, now}
		r.history = append(r.history, c)
		if len(r.history) > 200 {
			r.history = r.history[1:]
		}
		r.broadcast(Event{"type": "chat", "message": c})
	case "call":
		if p.Calling != m.Active {
			p.Calling = m.Active
			r.presence()
		}
	case "signal":
		if other := r.peers[m.To]; p.Calling && other != nil && other != p && other.Calling && len(m.Signal) > 0 && len(m.Signal) <= 60<<10 {
			r.send(other, Event{"type": "signal", "from": p.Role, "signal": m.Signal})
		}
	}
}
func (r *Room) release(now int64) {
	if r.hold {
		return
	}
	if len(r.known) == 0 {
		r.set("paused", r.state.MediaTime, now)
		return
	}
	for role := range r.known {
		if !r.ready[role] || r.peers[role] == nil {
			return
		}
	}
	if r.wantPlay {
		r.set("playing", r.state.MediaTime, now+500)
	} else {
		r.set("paused", r.state.MediaTime, now)
	}
}
