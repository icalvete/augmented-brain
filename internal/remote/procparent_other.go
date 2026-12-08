//go:build !windows

package remote

// windowsParent is only for Windows (procparent_windows.go).
func windowsParent(int) int { return 0 }
