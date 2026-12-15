// Package proc owns external process lifetimes. Cancellation waits for tree cleanup.
package proc

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"sync"
	"time"
)

func Run(ctx context.Context, dir, executable string, args []string, low bool, stdout, stderr io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cmd := exec.Command(executable, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, stdout, stderr
	cmd.WaitDelay = 2 * time.Second
	stop, err := start(cmd, low)
	if err != nil {
		return err
	}
	var once sync.Once
	cleanup := func() { once.Do(stop) }
	defer cleanup()
	done := make(chan struct{})
	finished := context.AfterFunc(ctx, func() { defer close(done); cleanup() })
	err = cmd.Wait()
	if !finished() {
		<-done
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// Limit keeps diagnostics and probe metadata bounded while draining the pipe.
type Limit struct {
	Data     []byte
	Max      int
	Overflow bool
}

func (b *Limit) Write(p []byte) (int, error) {
	n := len(p)
	if len(b.Data)+n > b.Max {
		p = p[:b.Max-len(b.Data)]
		b.Overflow = true
	}
	b.Data = append(b.Data, p...)
	return n, nil
}

var ErrSpace = errors.New("insufficient free space for the prepared movie")
