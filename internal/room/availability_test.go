package room

import (
	"testing"
	"time"
)

func TestLeadPolicy(t *testing.T) {
	if CanStart(7200, 3600, 0, .4) || CanStart(7200, 4320, 0, .4) || !CanStart(7200, 4333, 0, .4) || CanStart(7200, 119, 0, 2) || CanStart(7200, 4900, 4800, .4) || CanStart(7200, 6000, 0, 0) || !CanStart(7200, 7200, 7199, 0) {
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

func TestEarlyStartThreshold(t *testing.T) {
	for _, tc := range []struct {
		duration, end, start, rate float64
		want                       bool
	}{
		{7200, 119.99, 0, 6, false}, {7200, 120, 0, 6, true},
		{7200, 120, 0, 0, false}, {7200, 120, 0, .9, false},
		{7200, 733, 0, .9, true}, {7200, 1800, 0, 1, true},
		{7200, 1800, 4500, 6, false}, {7200, 4512, 4500, 1, true},
		{7200, 4512, 4500, .8, false}, {7200, 7200, 7199, 0, true},
		{84, 41, 0, 2, false}, {84, 42, 0, 2, true},
	} {
		if CanStart(tc.duration, tc.end, tc.start, tc.rate) != tc.want {
			t.Errorf("unexpected start decision for %+v", tc)
		}
	}
}

func TestHostDecidesResume(t *testing.T) {
	r := New(time.Second)
	host, guest := peer("host"), peer("guest")
	r.Connect(host)
	r.Connect(guest)
	r.AwaitChoice(true)
	r.Media(90)
	command := func(p *Peer, action string) {
		r.Handle(p, Message{V: 1, Type: "command", Action: action, MediaTime: 55}, 0)
	}
	command(guest, "play")
	command(host, "seek")
	if r.state.Status != "paused" || r.state.MediaTime != 0 {
		t.Fatal("bypassed choice")
	}
	r.Restore(20)
	command(guest, "play")
	if r.state.Status != "paused" || r.state.MediaTime != 20 {
		t.Fatal("guest started restored room")
	}
	command(host, "play")
	if r.state.Status != "waiting" || r.OwnerStarts() {
		t.Fatal("host could not start")
	}
	command(guest, "seek")
	command(host, "pause")
	if pos, _ := r.Bookmark(); pos != 20 {
		t.Fatal("unacknowledged seek replaced position", pos)
	}
}
