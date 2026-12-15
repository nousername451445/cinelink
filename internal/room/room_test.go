package room

import (
	"testing"
	"time"
)

func peer(role string) *Peer {
	return &Peer{Role: role, Name: role, Out: make(chan Event, 512), Stop: func() {}}
}
func TestBarrierVersionsDisconnectReconnect(t *testing.T) {
	r := New(time.Millisecond)
	now := time.UnixMilli(100000)
	r.now = func() time.Time { return now }
	h, g := peer("host"), peer("guest")
	r.Media(120)
	r.Connect(h)
	r.Connect(g)
	send := func(p *Peer, typ, action string, v uint64) {
		r.Handle(p, Message{V: 1, Type: typ, Action: action, Version: v, MediaTime: 30}, 0)
	}
	send(h, "command", "play", 0)
	old := r.state.Version
	send(h, "ready", "", old)
	send(g, "command", "seek", 0)
	v := r.state.Version
	send(g, "ready", "", old)
	send(h, "ready", "", v)
	if r.state.Status != "waiting" {
		t.Fatal("stale ack released barrier")
	}
	send(g, "ready", "", v)
	if r.state.Status != "playing" || r.state.ServerTime != 100500 || r.state.MediaTime != 30 {
		t.Fatal(r.state)
	}
	now = now.Add(time.Second)
	send(h, "stall", "", r.state.Version)
	if r.state.MediaTime != 30.5 || r.state.Status != "waiting" {
		t.Fatal(r.state)
	}
	r.Disconnect(g)
	deadline := time.After(time.Second)
	for {
		r.mu.Lock()
		paused := r.state.Status == "paused"
		r.mu.Unlock()
		if paused {
			break
		}
		select {
		case <-deadline:
			t.Fatal("disconnect did not pause")
		case <-time.After(time.Millisecond):
		}
	}
	r.Connect(g)
	v = r.state.Version
	send(h, "ready", "", v)
	send(g, "ready", "", v)
	if r.state.Status != "playing" {
		t.Fatal(r.state)
	}
	send(g, "command", "pause", 0)
	if r.state.Status != "paused" {
		t.Fatal(r.state)
	}
}
func TestChatWindowAndSenderEcho(t *testing.T) {
	r := New(time.Second)
	h := peer("host")
	r.Connect(h)
	for range 205 {
		r.Handle(h, Message{V: 1, Type: "chat", Text: "hi"}, 0)
	}
	if len(r.history) != 200 || len(h.Out) < 205 {
		t.Fatal("chat retention or echo")
	}
}

func TestGroupModerationAndBarrier(t *testing.T) {
	r := New(time.Second)
	r.Media(30)
	owner, co, other, guest := peer("host"), peer("guest1"), peer("guest2"), peer("guest3")
	for _, p := range []*Peer{owner, co, other, guest} {
		r.Connect(p)
	}
	removed := ""
	manage := func(actor *Peer, action string, target *Peer) bool {
		return r.Manage(actor.Role, action, target.Role, func(id string) { removed = id })
	}
	if manage(co, "promote", co) || manage(other, "remove", guest) {
		t.Fatal("guest has host controls")
	}
	if !manage(owner, "promote", co) || !manage(owner, "promote", other) {
		t.Fatal("promotion failed")
	}
	if manage(co, "remove", owner) || manage(co, "remove", other) || manage(co, "promote", guest) || removed != "" {
		t.Fatal("co-host exceeded permissions")
	}
	r.Handle(owner, Message{V: 1, Type: "command", Action: "play"}, 0)
	for _, p := range []*Peer{owner, co, other} {
		r.Handle(p, Message{V: 1, Type: "ready", Version: r.state.Version}, 0)
	}
	if r.state.Status != "waiting" {
		t.Fatal("started before everyone was ready")
	}
	if !manage(co, "remove", guest) || removed != guest.Role || r.state.Status != "playing" {
		t.Fatal("removal did not release playback")
	}
	r.Handle(guest, Message{V: 1, Type: "command", Action: "pause"}, 0)
	if r.state.Status != "playing" {
		t.Fatal("removed seat still controls playback")
	}
}
