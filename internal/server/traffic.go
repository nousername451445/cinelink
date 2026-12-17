package server

import (
	"film2gether/internal/probe"
	"net/http"
	"strings"
	"time"
)

type counted struct {
	http.ResponseWriter
	n int64
}

func (c *counted) Write(b []byte) (int, error) {
	n, e := c.ResponseWriter.Write(b)
	c.n += int64(n)
	return n, e
}

type deliveryStats struct {
	bytes   int64
	viewers map[string]time.Time
}

func (s *deliveryStats) record(id, file string, n int64) {
	s.bytes += n
	if s.viewers == nil {
		s.viewers = map[string]time.Time{}
	}
	now := time.Now()
	for k, v := range s.viewers {
		if now.Sub(v) > time.Minute {
			delete(s.viewers, k)
		}
	}
	if strings.HasPrefix(file, "video-") {
		s.viewers[id] = now
	}
}
func (s *deliveryStats) report(m probe.Movie) map[string]any {
	var original int
	for _, v := range s.viewers {
		if time.Since(v) > time.Minute {
			continue
		}
		original++
	}
	rate := float64(m.VideoRate)
	if !m.CopyVideo {
		rate = 6e6
	}
	audio := 0.
	if len(m.Audio) > 0 {
		audio = 160000
	}
	bps := float64(original) * (rate + audio)
	return map[string]any{"original": original, "mbps": bps / 1e6, "bytes": s.bytes}
}
