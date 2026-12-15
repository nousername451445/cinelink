package proc

import (
	"testing"

	"golang.org/x/sys/unix"
)

// A container's PID 1 may never reap orphaned children. Adopt the test
// grandchild so the original PID check can distinguish a leak from a zombie.
func prepareReaper(t *testing.T) func(int) {
	t.Helper()
	if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
		t.Logf("relying on init to reap descendants: %v", err)
		return func(int) {}
	}
	t.Cleanup(func() { _ = unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 0, 0, 0, 0) })
	return func(pid int) { _, _ = unix.Wait4(pid, nil, unix.WNOHANG, nil) }
}
