package room

import "math"

// Requests carry absolute movie time. The channel is a single latest-value
// mailbox so a slow process shutdown never blocks the WebSocket reader.
type Request struct {
	ID     uint64
	Target float64
}
type Range struct {
	ID         uint64
	Start, End float64
	Done       bool
}
type seekPlan struct {
	requests chan Request
	serial   uint64
	pending  Request
	active   Range
	// A replacement request stops the previous worker. Its published
	// fragments remain readable until the new window is installed.
	frozen bool
}

func (r *Room) EnableJumps() <-chan Request {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = make(chan Request, 1)
	return r.requests
}
func (r *Room) JumpStatus() (bool, Range, Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.requests != nil && r.growing, r.active, r.pending
}
func (r *Room) signal(req Request) {
	if r.requests == nil {
		return
	}
	select {
	case <-r.requests:
	default:
	}
	r.requests <- req
}
func (r *Room) stopPending() {
	r.pending = Request{}
	r.signal(Request{})
}
func (r *Room) toPrimary(target float64, play bool) {
	r.active = Range{}
	r.frozen = false
	r.stopPending()
	r.wait(target, play)
	r.broadcast(Event{"type": "media"})
}
func (r *Room) lowLead(pos float64) bool {
	if r.active.ID != 0 {
		return !r.active.Done && r.active.End-pos < 12
	}
	return r.growing && !CanStart(r.duration, r.available, pos, r.speed)
}
func (r *Room) seek(p *Peer, target float64) {
	play := r.state.Status == "playing" || r.state.Status == "waiting" && r.wantPlay
	if !r.growing || target <= r.available-6 {
		if r.active.ID != 0 || r.pending.ID != 0 {
			r.toPrimary(target, play)
		} else {
			r.wait(target, play)
		}
		return
	}
	if r.active.ID != 0 && target >= r.active.Start && (r.active.Done || target <= r.active.End-6) {
		if r.pending.ID != 0 {
			r.stopPending()
		}
		r.wait(target, play)
		return
	}
	if r.requests == nil || target < 12 {
		r.send(p, Event{"type": "unavailable", "preparedUntil": r.available})
		return
	}
	r.waitForJump(target, play)
}

func (r *Room) waitForJump(target float64, play bool) {
	r.frozen = r.active.ID != 0 && !r.active.Done
	r.serial++
	r.pending = Request{r.serial, target}
	r.wait(target, play)
	r.signal(r.pending)
	r.broadcast(Event{"type": "media"})
}

// PublishJump is called after all files are installed in the private window.
// Ready messages for the previous source cannot release this new barrier.
func (r *Room) PublishJump(id uint64, start, end float64, done bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.growing {
		return false
	}
	if r.pending.ID == id && id != 0 {
		t := r.pending.Target
		if start > t || (!done && end-t < 15) {
			return false
		}
		r.pending = Request{}
		r.frozen = false
		r.active = Range{id, start, math.Min(end, r.duration), done}
		r.wait(t, r.wantPlay)
		r.broadcast(Event{"type": "media"})
		return true
	}
	if id != 0 && r.active.ID == id && r.pending.ID == 0 && !r.frozen {
		r.active.End = math.Min(end, r.duration)
		r.active.Done = done
		if r.hold && !r.lowLead(r.state.MediaTime) {
			r.wait(r.state.MediaTime, r.wantPlay)
		}
		return true
	}
	return false
}
func (r *Room) JumpFailed(id uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == 0 || (r.pending.ID != id && (r.active.ID != id || r.frozen || r.pending.ID != 0)) {
		return
	}
	if r.active.ID == id {
		r.frozen = true
	}
	now := r.now().UnixMilli()
	r.pending = Request{}
	r.resume = false
	r.wantPlay = false
	r.set("paused", r.confirmed(now), now)
	r.broadcast(Event{"type": "unavailable", "preparedUntil": r.available})
	r.broadcast(Event{"type": "media"})
}
