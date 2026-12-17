package server

import (
	"context"
	"errors"
	"film2gether/internal/config"
	"film2gether/internal/pipeline"
	"film2gether/internal/probe"
	"film2gether/internal/proc"
	"film2gether/internal/retained"
	"film2gether/internal/room"
	"fmt"
	"time"
)

type Preparation struct{ Keep, Transcode, Progressive, Saver bool }

func (a *App) runPreparation(ctx context.Context, m probe.Movie, enc string, opt Preparation) error {
	var dir string
	var e error
	var entry *retained.Entry
	if opt.Keep {
		profile := "fmp4-v1:" + enc
		estimate := pipeline.Estimate(m)
		if opt.Saver {
			profile += ":saver-v1"
			estimate += pipeline.SaverEstimate(m)
		}
		entry, e = retained.Open(ctx, a.opt.RetainedRoot, m, profile, int64(estimate), retained.Quota)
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
		a.room.AwaitChoice(a.saved > 0)
		if entry.Reused {
			a.storageNote = "Verified saved copy. No encoding needed."
		} else {
			a.storageNote = "Keeping a local copy after exit."
			if entry.Prior > 0 {
				a.storageNote = fmt.Sprintf("Watched %.1f min, previously prepared %.1f min. Rebuilding from the beginning and checking saved segments.", a.saved/60, entry.Prior/60)
			}
		}
	}
	a.mu.Unlock()
	if entry != nil {
		watcher, stop := context.WithCancel(ctx)
		exited := make(chan struct{})
		go func() { defer close(exited); a.watchPosition(watcher, entry, m.Duration) }()
		defer func() { stop(); <-exited }()
	}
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
					a.room.Monitor()
					free, err := proc.Free(dir)
					if err != nil || free < 64<<20 {
						cancel(proc.ErrSpace)
						return
					}
				}
			}
		}()
		flags := pipeline.Options{Pace: a.opt.testRate}
		if opt.Progressive && m.CopyVideo && m.Duration >= 30 {
			flags.Replay = entry
			flags.Publish = func(s pipeline.Snapshot) {
				if job.Err() != nil {
					return
				}
				a.mu.Lock()
				a.snapshot = s
				// Never advertise the tail before FFmpeg exits successfully.
				if a.early || (!s.Complete && s.Until < m.Duration && room.CanStart(m.Duration, s.Until, a.saved, s.Speed)) {
					a.early = true
					a.room.Window(m.Duration, s.Until, s.Speed, s.Complete)
				}
				a.mu.Unlock()
			}
		}
		if opt.Saver {
			var s pipeline.Saver
			s, e = pipeline.PreparePair(job, m, dir, update)
			a.mu.Lock()
			a.saver = s
			a.mu.Unlock()
		} else {
			e = pipeline.Run(job, m, dir, enc, update, flags)
		}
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
	if entry != nil && entry.Reused && opt.Saver {
		a.saver = pipeline.MeasureSaver(dir)
		if a.saver.Reduced == 0 {
			a.saver.Warning = "Saved copy only contains Original. Delete the copy and prepare again to retry Data Saver."
		}
	}
	if entry != nil && entry.Prior > 0 {
		a.storageNote = fmt.Sprintf("Rebuilt from the start. Reused %d verified segment sets.", entry.Replayed)
	}
	a.stage = "ready"
	a.progress = pipeline.Progress{Percent: 100, Stage: "Ready"}
	if !a.early {
		a.room.Media(m.Duration)
	}
	a.snapshot = pipeline.Snapshot{}
	a.early = false
	a.trial = false
	a.mu.Unlock()
	if entry == nil {
		return nil
	}
	<-ctx.Done()
	return nil
}
func (a *App) watchPosition(ctx context.Context, entry *retained.Entry, duration float64) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			a.checkpoint(entry, duration)
			return
		case <-tick.C:
		case <-a.room.Changes():
		}
		a.checkpoint(entry, duration)
	}
}
func (a *App) checkpoint(entry *retained.Entry, duration float64) {
	a.checkpointMu.Lock()
	defer a.checkpointMu.Unlock()
	pos, version := a.room.Bookmark()
	if pos <= 0 || version <= a.cleared {
		return
	}
	a.mu.Lock()
	a.saved = 0
	a.mu.Unlock()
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
	entry, stage, id, saved, early := a.entry, a.stage, a.generation, a.saved, a.early
	a.mu.RUnlock()
	if id != generation || entry == nil || (stage != "ready" && stage != "preparing" && stage != "error") {
		return errors.New("saved screening is not available")
	}
	if action == "finish" && stage == "preparing" {
		a.StopSharing()
		a.mu.Lock()
		a.storageNote = "Finishing locally. Leave the app running. You may close the browser."
		a.mu.Unlock()
		return nil
	}
	if action == "delete" || action == "save" {
		a.worker()
		<-a.done
		a.worker = nil
		a.mu.Lock()
		a.stage = "stopping"
		a.early = false
		a.generation++
		a.mu.Unlock()
		a.StopSharing()
		a.room.Media(0)
		a.readers.Wait()
		var e error
		if action == "delete" {
			e = entry.Delete()
		}
		a.stopWork()
		a.mu.Lock()
		a.stage = "selected"
		a.problem = ""
		if action == "save" {
			a.storageNote = "Stopped. You can exit the app. Choose Keep again next time. Unfinished encoding restarts from the beginning."
		}
		a.mu.Unlock()
		return e
	}
	a.checkpointMu.Lock()
	defer a.checkpointMu.Unlock()
	if !early && stage != "ready" && action != "clear" {
		return errors.New("still preparing")
	}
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
		a.room.AwaitChoice(false)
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
