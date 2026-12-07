//go:build !windows

package doctor

// processElevated is for Windows only: elsewhere root is the guard's, command by command.
func processElevated() bool { return false }
