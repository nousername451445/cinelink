package room

import "math"

// CanStart caps the initial preparation threshold at two media minutes.
// Short clips keep the half-duration trial. A slow producer must also cover
// its predicted deficit over the remaining film plus a 12-second reserve.
// Rebuffering inside the published window uses that same reserve without
// demanding another two minutes of newly generated media.
func CanStart(duration, end, start, rate float64) bool {
	if duration <= 0 || start < 0 || start >= duration {
		return false
	}
	if end >= duration {
		return true
	}
	minimum := math.Min(120, duration/2)
	return rate > 0 && end >= minimum && end-start >= 12+math.Max(0, 1-rate)*(duration-start)
}
func (r *Room) Window(duration, end, speed float64, complete bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	first := r.duration == 0
	r.duration = duration
	r.available = end
	r.growing = !complete
	r.speed = speed
	if complete && !first {
		r.broadcast(Event{"type": "media"})
	}
	if first {
		r.set("paused", 0, r.now().UnixMilli())
		r.broadcast(Event{"type": "media"})
	}
	if r.pending.ID != 0 {
		if complete || end >= r.pending.Target+15 {
			target := r.pending.Target
			r.toPrimary(target, r.wantPlay)
		}
		return
	}
	if r.active.ID != 0 {
		if complete || (r.hold && CanStart(duration, end, r.state.MediaTime, speed)) {
			r.toPrimary(r.position(r.now().UnixMilli()), r.state.Status == "playing" || r.state.Status == "waiting" && r.wantPlay)
		}
		return
	}
	if r.hold && (complete || CanStart(duration, end, r.state.MediaTime, speed)) {
		r.hold = false
		if r.state.Status == "waiting" {
			r.wait(r.state.MediaTime, r.wantPlay)
		}
	}
}
func (r *Room) Monitor() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.growing || r.hold || r.state.Status != "playing" {
		return
	}
	pos := r.position(r.now().UnixMilli())
	end := r.available
	if r.active.ID != 0 {
		if r.active.Done {
			return
		}
		end = r.active.End
	}
	if end-pos <= 7 {
		r.wait(pos, true)
	}
}
func (r *Room) Holding() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.hold }
