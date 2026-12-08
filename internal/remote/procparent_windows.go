//go:build windows

package remote

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// windowsParent is the parent of pid on Windows, from a snapshot of the processes: 0
// when it cannot tell, 1 when pid has no living parent. Windows keeps the id of a
// parent that has ended, and may give that id to a new process: a "parent" that started
// after pid is not its parent, and counts as none.
func windowsParent(pid int) int {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	parent := -1
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if int(e.ProcessID) == pid {
			parent = int(e.ParentProcessID)
			break
		}
	}
	if parent < 0 {
		return 0
	}
	if parent <= 4 { // the idle and System processes
		return 1
	}
	child, ok := startedAt(pid)
	if !ok {
		return 0
	}
	if born, ok := startedAt(parent); !ok || born > child {
		return 1 // ended, or its id now belongs to a later process
	}
	return parent
}

// startedAt is when process pid started, in 100 ns since 1601.
func startedAt(pid int) (int64, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return 0, false
	}
	return int64(created.HighDateTime)<<32 | int64(created.LowDateTime), true
}
