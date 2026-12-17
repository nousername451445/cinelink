package server

import (
	"context"
	"film2gether/internal/config"
	"film2gether/internal/pipeline"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"film2gether/internal/room"
	"os"
	"sync"
	"time"
)

type jumpPackage struct {
	id      uint64
	dir     string
	snap    pipeline.Snapshot
	readers sync.WaitGroup
}

func (j *jumpPackage) remove() {
	if j != nil {
		j.readers.Wait()
		_ = os.RemoveAll(j.dir)
	}
}

// The opt-in worker is shared across viewers. It never modifies the
// sequential package or its journal. Cancel and reap before starting another.
func (a *App) manageJumps(ctx context.Context, requests <-chan room.Request, m probe.Movie, base string) {
	drain := func() {}

	start := func(req room.Request) func() {
		worker, cancel := context.WithCancel(ctx)
		exited := make(chan struct{})
		go func() {
			defer close(exited)
			a.prepareJump(worker, m, base, req)
		}()
		return func() {
			cancel()
			<-exited
		}
	}
	discard := func() {
		a.mu.Lock()
		old := a.jump
		a.jump = nil
		a.mu.Unlock()
		old.remove()
	}
	defer discard()
	defer func() { drain() }()
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-requests:
			drain()
			drain = func() {}
			if req.ID == 0 {
				_, active, _ := a.room.JumpStatus()
				if active.ID == 0 {
					discard()
				}
				continue
			}
			drain = start(req)
		}
	}
}

func (a *App) prepareJump(ctx context.Context, m probe.Movie, base string, req room.Request) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(350 * time.Millisecond):
	}
	_, _, pending := a.room.JumpStatus()
	if pending.ID != req.ID {
		return
	}
	dir, err := config.Cache(a.opt.Cache)
	if err != nil {
		a.room.JumpFailed(req.ID)
		return
	}
	j := &jumpPackage{id: req.ID, dir: dir}
	installed := false
	defer func() {
		if !installed {
			j.remove()
		}
	}()
	// Account for both ongoing writes before starting the second muxer.
	free, err := proc.Free(dir)
	if err != nil || free < pipeline.Estimate(m)+pipeline.JumpEstimate(m, req.Target) {
		a.room.JumpFailed(req.ID)
		return
	}
	job, cancel := context.WithCancel(ctx)
	defer cancel()
	published := make(chan struct{})
	go func() {
		// Bound the time everyone can be held waiting for a new section.
		// Once published the worker can run for the remainder of the film.
		timer := time.NewTimer(60 * time.Second)
		defer timer.Stop()

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-job.Done():
				return
			case <-timer.C:
				select {
				case <-published:
					continue
				default:
					cancel()
					return
				}
			case <-ticker.C:
				if space, e := proc.Free(dir); e != nil || space < 128<<20 {
					cancel()
					return
				}
			}
		}
	}()
	publish := func(offset float64, s pipeline.Snapshot) {
		if job.Err() != nil {
			return
		}
		var old *jumpPackage
		a.mu.Lock()
		if a.room.PublishJump(req.ID, offset, offset+s.Until, s.Complete) {
			if a.jump != j {
				old = a.jump
			}
			j.snap = s
			a.jump = j
			if !installed {
				close(published)
				installed = true
			}
		}
		a.mu.Unlock()
		old.remove()
	}
	if err := pipeline.Jump(job, m, base, dir, req.Target, a.opt.testRate, publish); ctx.Err() == nil && (err != nil || !installed) {
		a.room.JumpFailed(req.ID)
	}
}
