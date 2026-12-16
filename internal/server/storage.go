package server

import (
	"context"
	"errors"
	"film2gether/internal/config"
	"film2gether/internal/pipeline"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"film2gether/internal/retained"
	"time"
)

type Preparation struct{ Keep, Transcode bool }

func (a *App) runPreparation(ctx context.Context, m probe.Movie, enc string, opt Preparation) error {
	var dir string
	var e error
	var entry *retained.Entry
	if opt.Keep {
		entry, e = retained.Open(ctx, a.opt.RetainedRoot, m, "fmp4-v1:"+enc, int64(pipeline.Estimate(m)), retained.Quota)
		if e != nil {
			return e
		}
		dir = entry.Dir
	} else {
		dir, e = config.Cache(a.opt.Cache)
		if e != nil {
			return e
		}
	}
	a.mu.Lock()
	a.dir = dir
	a.entry = entry
	if entry != nil {
		a.saved = entry.Position()
		if entry.Reused {
			a.storageNote = "Verified saved copy. No encoding needed."
		} else {
			a.storageNote = "Keeping a local copy after exit."
		}
	}
	a.mu.Unlock()
	update := func(p pipeline.Progress) { a.mu.Lock(); a.progress = p; a.mu.Unlock() }
	if entry == nil || !entry.Reused {
		job, cancel := context.WithCancelCause(ctx)
		defer cancel(nil)
		go func() {
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			for {
				select {
				case <-job.Done():
					return
				case <-tick.C:
					free, err := proc.Free(dir)
					if err != nil || free < 64<<20 {
						cancel(proc.ErrSpace)
						return
					}
				}
			}
		}()
		e = pipeline.Prepare(job, m, dir, enc, update)
		if job.Err() != nil {
			return context.Cause(job)
		}
		if e != nil {
			return e
		}
		if entry != nil {
			update(pipeline.Progress{Percent: 99, Stage: "Verifying prepared files"})
			if e = entry.Commit(job, m); e != nil {
				return e
			}
		}
		cancel(nil)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	a.mu.Lock()
	a.stage = "ready"
	a.progress = pipeline.Progress{Percent: 100, Stage: "Ready"}
	a.room.Media(m.Duration)
	a.mu.Unlock()
	if entry == nil {
		return nil
	}
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			a.checkpoint(entry, m.Duration)
			return nil
		case <-tick.C:
		case <-a.room.Changes():
		}
		a.checkpoint(entry, m.Duration)
	}
}
func (a *App) checkpoint(entry *retained.Entry, duration float64) {
	a.checkpointMu.Lock()
	defer a.checkpointMu.Unlock()
	pos, version := a.room.Bookmark()
	if pos <= 0 || version <= a.cleared {
		return
	}
	if pos >= duration-.25 {
		pos = 0
	}
	if e := entry.Save(pos); e != nil {
		a.mu.Lock()
		a.storageNote = "Could not save playback position."
		a.mu.Unlock()
	}
}
func (a *App) storage(action string, generation int) error {
	a.op.Lock()
	defer a.op.Unlock()
	a.mu.RLock()
	entry, stage, id, saved := a.entry, a.stage, a.generation, a.saved
	a.mu.RUnlock()
	if id != generation || entry == nil || stage != "ready" {
		return errors.New("saved screening is not available")
	}
	if action == "delete" {
		a.worker()
		<-a.done
		a.worker = nil
		a.mu.Lock()
		a.stage = "selected"
		a.generation++
		a.mu.Unlock()
		a.StopSharing()
		a.room.Media(0)
		a.readers.Wait()
		e := entry.Delete()
		a.stopWork()
		a.mu.Lock()
		a.stage = "selected"
		a.mu.Unlock()
		return e
	}
	a.checkpointMu.Lock()
	defer a.checkpointMu.Unlock()
	switch action {
	case "resume":
		if saved <= 0 {
			return errors.New("no saved position")
		}
		a.room.Restore(saved)
	case "restart", "clear":
		if e := entry.Save(0); e != nil {
			return e
		}
		if action == "restart" {
			a.room.Restore(0)
		}
		_, a.cleared = a.room.Bookmark()
	default:
		return errors.New("invalid storage action")
	}
	a.mu.Lock()
	a.saved = 0
	a.mu.Unlock()
	return nil
}
