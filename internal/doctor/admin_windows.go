package doctor

import "golang.org/x/sys/windows"

// elevated says whether this program runs as the administrator (UAC elevated).
func elevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}
