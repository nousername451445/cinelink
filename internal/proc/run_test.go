package proc

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestChildHelper(t *testing.T) {
	if os.Getenv("FILM2GETHER_PROC_HELPER") != "1" {
		return
	}
	cmd := exec.Command("ffmpeg", "-nostdin", "-loglevel", "error", "-re", "-f", "lavfi", "-i", "anullsrc", "-f", "null", "-")
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(os.Getenv("FILM2GETHER_PID_FILE"), []byte(strconv.Itoa(cmd.Process.Pid)), 0600); e != nil {
		t.Fatal(e)
	}
	cmd.Wait()
}
func TestCancellationReapsFFmpegDescendant(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("install FFmpeg")
	}
	reap := prepareReaper(t)
	path := filepath.Join(t.TempDir(), "pid")
	t.Setenv("FILM2GETHER_PROC_HELPER", "1")
	t.Setenv("FILM2GETHER_PID_FILE", path)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, "", os.Args[0], []string{"-test.run=^TestChildHelper$"}, false, nil, nil) }()
	var pid int
	for pid == 0 {
		select {
		case err := <-done:
			t.Fatalf("helper exited: %v", err)
		case <-time.After(20 * time.Millisecond):
			b, _ := os.ReadFile(path)
			pid, _ = strconv.Atoi(string(b))
		}
	}
	cancel()
	if e := <-done; e == nil {
		t.Fatal("expected cancellation")
	}
	for range 100 {
		reap(pid)
		if !Alive(pid) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("ffmpeg survived cancellation")
}
