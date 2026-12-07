package doctor

import "golang.org/x/sys/windows"

// processElevated says whether this program runs as the administrator (UAC elevated).
func processElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}
