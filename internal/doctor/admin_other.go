//go:build !windows

package doctor

// elevated is for Windows only: elsewhere root is the guard's, command by command.
func elevated() bool { return false }
