package room

import (
	"testing"
	"time"
)

func TestLeadPolicy(t *testing.T) {
	if CanStart(7200, 3600, 0, .4) || CanStart(7200, 4320, 0, .4) || !CanStart(7200, 4333, 0, .4) || CanStart(7200, 3599, 0, 2) || CanStart(7200, 4900, 4800, .4) || CanStart(7200, 6000, 0, 0) || !CanStart(7200, 7200, 7199, 0) {
		t.Fatal("lead rule")
	}
	r := New(time.Second)
	now := time.Unix(100, 0)
	r.now = func() time.Time { return now }
	p := peer("host")
	r.Connect(p)
	r.Window(100, 50, 2, false)
	send := func(kind, action string, target float64) {
		r.Handle(p, Message{V: 1, Type: kind, Action: action, MediaTime: target, Version: r.state.Version}, 0)
	}
	v := r.state.Version
	send("command", "seek", 60)
	if r.state.Version != v {
		t.Fatal("unavailable seek changed state")
	}
	send("command", "play", 0)
	send("ready", "", 0)
	now = now.Add(44 * time.Second)
	r.Monitor()
	if !r.Holding() || r.state.Status != "waiting" {
		t.Fatal("missing lead hold")
	}
	v = r.state.Version
	send("ready", "", 0)
	r.Monitor()
	r.Window(100, 51, 2, false)
	if r.state.Version != v {
		t.Fatal("repeated waits")
	}
	r.Window(100, 70, 2, false)
	send("ready", "", 0)
	if r.Holding() || r.state.Status != "playing" {
		t.Fatal("did not release")
	}
	v = r.state.Version
	r.Window(100, 100, 2, true)
	if r.state.Version != v {
		t.Fatal("completion restarted room")
	}
}
