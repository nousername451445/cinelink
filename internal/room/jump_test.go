package room

import (
	"testing"
	"time"
)

func TestJumpReplacementAndCancellation(t *testing.T) {
	r := New(time.Second)
	now := time.Unix(500, 0)
	r.now = func() time.Time { return now }
	host, guest := peer("host"), peer("guest")
	r.Connect(host)
	r.Connect(guest)
	requests := r.EnableJumps()
	r.Window(900, 130, 3, false)
	cmd := func(action string, pos float64) {
		r.Handle(host, Message{V: 1, Type: "command", Action: action, MediaTime: pos}, 0)
	}
	ack := func(v uint64) {
		for _, p := range []*Peer{host, guest} {
			r.Handle(p, Message{V: 1, Type: "ready", Version: v}, 0)
		}
	}
	cmd("play", 0)
	ack(r.state.Version)
	cmd("seek", 300)
	stale := r.state.Version
	cmd("seek", 500)
	req := <-requests
	if req.Target != 500 || r.PublishJump(req.ID-1, 290, 340, false) || r.PublishJump(req.ID, 490, 512, false) {
		t.Fatal("stale or short window was accepted")
	}
	ack(r.state.Version)
	if !r.state.Preparing || r.state.Status != "waiting" {
		t.Fatal(r.state)
	}
	if !r.PublishJump(req.ID, 490, 530, false) {
		t.Fatal("window never opened")
	}
	ack(stale)
	if r.state.Status != "waiting" {
		t.Fatal("stale ready released playback")
	}
	ack(r.state.Version)
	if r.state.Status != "playing" || r.state.Offset != 490 {
		t.Fatal(r.state)
	}
	cmd("seek", 700)
	next := <-requests
	r.JumpFailed(req.ID)
	if !r.state.Preparing {
		t.Fatal("obsolete error cancelled replacement")
	}
	cmd("pause", 0)
	if r.PublishJump(next.ID, 690, 730, false) || r.state.MediaTime != 500 {
		t.Fatal(r.state)
	}
	cmd("play", 0)
	ack(r.state.Version)
	now = now.Add(25 * time.Second)
	r.Monitor()
	select {
	case retry := <-requests:
		if retry.Target < 524 || retry.ID <= next.ID {
			t.Fatal(retry)
		}
	default:
		t.Fatal("discarded worker left an indefinite wait")
	}
	r.Window(900, 900, 3, true)
	ack(r.state.Version)
	if r.state.Window != 0 || r.state.Status != "playing" || r.state.MediaTime < 524 {
		t.Fatal(r.state)
	}
}

func TestPauseDuringJumpLoad(t *testing.T) {
	r := New(time.Second)
	p := peer("host")
	r.Connect(p)
	requests := r.EnableJumps()
	r.Window(600, 120, 3, false)
	r.Restore(20)
	r.Handle(p, Message{V: 1, Type: "command", Action: "seek", MediaTime: 400}, 0)
	req := <-requests
	if !r.PublishJump(req.ID, 395, 430, false) {
		t.Fatal("window not installed")
	}
	r.Handle(p, Message{V: 1, Type: "command", Action: "pause"}, 0)
	if r.state.Window != 0 || r.state.MediaTime != 20 || r.state.Status != "paused" {
		t.Fatal(r.state)
	}
}
