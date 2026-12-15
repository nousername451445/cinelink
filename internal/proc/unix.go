//go:build !windows

package proc

import (
	"errors"
	"golang.org/x/sys/unix"
	"os/exec"
	"syscall"
)

func start(cmd *exec.Cmd, low bool) (func(), error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	pid := cmd.Process.Pid
	if low {
		_ = unix.Setpriority(unix.PRIO_PROCESS, pid, 10)
	}
	return func() { _ = unix.Kill(-pid, unix.SIGKILL) }, nil
}
func Alive(pid int) bool { return !errors.Is(unix.Kill(pid, 0), unix.ESRCH) }
func Free(dir string) (uint64, error) {
	var s unix.Statfs_t
	err := unix.Statfs(dir, &s)
	return uint64(s.Bavail) * uint64(s.Bsize), err
}
