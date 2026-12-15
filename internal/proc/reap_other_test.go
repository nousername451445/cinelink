//go:build !linux

package proc

import "testing"

func prepareReaper(*testing.T) func(int) { return func(int) {} }
