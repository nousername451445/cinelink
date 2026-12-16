package room

import "math"

// CanStart requires half the film, a conservative rate and twelve seconds of reserve.
func CanStart(duration, end, start, rate float64) bool {
	if duration <= 0 || start < 0 || start >= duration {
		return false
	}
	if end >= duration {
		return true
	}
	return rate > 0 && end >= duration/2 && end-start >= 12+math.Max(0, 1-rate)*(duration-start)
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
	if r.available-pos <= 7 {
		r.wait(pos, true)
	}
}
func (r *Room) Holding() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.hold }
