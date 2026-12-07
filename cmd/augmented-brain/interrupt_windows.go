package main

import "os"

// interrupt ends p: Windows has no signal to ask a console program to end.
func interrupt(p *os.Process) error { return p.Kill() }
