//go:build !windows

package pipeline

import "os"

func stagingList(path string) ([]byte, error) { return os.ReadFile(path) }
