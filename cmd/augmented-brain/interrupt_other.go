//go:build !windows

package main

import (
	"os"
	"syscall"
)

// interrupt asks p to end, so it puts the terminal back as it was.
func interrupt(p *os.Process) error { return p.Signal(syscall.SIGTERM) }
