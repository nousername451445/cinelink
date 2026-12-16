package server

import (
	"film2gether/internal/pipeline"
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

type selection struct {
	lite bool
	seen time.Time
}
type deliveryStats struct {
	bytes   int64
	viewers map[string]selection
}

func (s *deliveryStats) record(id, file string, n int64) {
	s.bytes += n
	if s.viewers == nil {
		s.viewers = map[string]selection{}
	}
	now := time.Now()
	for k, v := range s.viewers {
		if now.Sub(v.seen) > time.Minute {
			delete(s.viewers, k)
		}
	}
	if strings.HasPrefix(file, "video-") || strings.HasPrefix(file, "saver-") {
		s.viewers[id] = selection{strings.HasPrefix(file, "saver-"), now}
	}
}
func (s *deliveryStats) report(m probe.Movie, q pipeline.Saver) map[string]any {
	var original, lite int
	for _, v := range s.viewers {
		if time.Since(v.seen) > time.Minute {
			continue
		}
		if v.lite {
			lite++
		} else {
			original++
		}
	}
	rate := float64(m.VideoRate)
	if !m.CopyVideo {
		rate = 6e6
	}
	if q.Original > 0 {
		rate = float64(q.Original) * 8 / m.Duration
	}
	audio := 0.
	if len(m.Audio) > 0 {
		audio = 160000
	}
	bps := float64(original)*(rate+audio) + float64(lite)*(float64(q.Reduced)*8/max(m.Duration, 1)+audio)
	return map[string]any{"original": original, "lite": lite, "mbps": bps / 1e6, "bytes": s.bytes}
}
