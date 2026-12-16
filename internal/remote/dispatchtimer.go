package remote

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The dispatch timer runs `augmented-brain dispatch tick` every few minutes while the
// dispatch is on: a pass over mail and Jira (package dispatch). It is here for the same
// reason as the Telegram timer: this package already writes the user's services. Linux
// with systemd and macOS; elsewhere `dispatch now` still works by hand.

// DispatchTimerName is the name of the systemd service and timer.
const DispatchTimerName = "augmented-brain-dispatch"

// DispatchTimerLabel is the LaunchAgent's label on macOS.
const DispatchTimerLabel = "com.augmented-brain.dispatch"

// DispatchServiceText is the systemd service: one pass. The pass limits itself; the
// service's own limit is the net under it.
func DispatchServiceText(self, cfgDir string) string {
	var b strings.Builder
	b.WriteString(Marker + "\n")
	b.WriteString("[Unit]\n")
	b.WriteString("Description=augmented brain: bring what came in by mail and Jira to its task\n\n")
	b.WriteString("[Service]\nType=oneshot\nTimeoutStartSec=10min\n")
	fmt.Fprintf(&b, "Environment=%s\n", unitEnv("AB_CONFIG_DIR="+cfgDir))
	fmt.Fprintf(&b, "ExecStart=%s dispatch tick\n", unitArg(self, true))
	return b.String()
}

// DispatchTimerText is the systemd timer: a pass every `every` minutes.
func DispatchTimerText(every int) string {
	var b strings.Builder
	b.WriteString(Marker + "\n")
	b.WriteString("[Unit]\n")
	fmt.Fprintf(&b, "Description=augmented brain: a dispatch pass every %dmin\n\n", every)
	fmt.Fprintf(&b, "[Timer]\nOnActiveSec=2min\nOnBootSec=5min\nOnUnitActiveSec=%dmin\nAccuracySec=1min\n\n", every)
	b.WriteString("[Install]\nWantedBy=timers.target\n")
	return b.String()
}

// DispatchPlistText is the LaunchAgent on macOS: a pass every `every` minutes.
func DispatchPlistText(self, cfgDir, log string, every int) string {
	var b strings.Builder
	str := func(v string) string { return "<string>" + xmlEscape(v) + "</string>" }
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(markerComment + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n<dict>\n")
	fmt.Fprintf(&b, "\t<key>Label</key>\n\t%s\n", str(DispatchTimerLabel))
	b.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, a := range []string{self, "dispatch", "tick"} {
		fmt.Fprintf(&b, "\t\t%s\n", str(a))
	}
	b.WriteString("\t</array>\n")
	fmt.Fprintf(&b, "\t<key>EnvironmentVariables</key>\n\t<dict>\n\t\t<key>AB_CONFIG_DIR</key>\n\t\t%s\n\t</dict>\n", str(cfgDir))
	fmt.Fprintf(&b, "\t<key>StartInterval</key>\n\t<integer>%d</integer>\n", every*60)
	fmt.Fprintf(&b, "\t<key>StandardOutPath</key>\n\t%s\n", str("/dev/null"))
	fmt.Fprintf(&b, "\t<key>StandardErrorPath</key>\n\t%s\n", str(log))
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func (s System) dispatchFiles() []string {
	if s.GOOS == "darwin" {
		return []string{filepath.Join(s.UnitDir, DispatchTimerLabel+".plist")}
	}
	return []string{filepath.Join(s.UnitDir, DispatchTimerName+".timer"), filepath.Join(s.UnitDir, DispatchTimerName+".service")}
}

// InstallDispatchTimer sets the timer that runs a pass every `every` minutes, from the
// configuration folder cfgDir. Setting it again changes only what changed, and a new
// rhythm takes hold at once.
func (s System) InstallDispatchTimer(cfgDir string, every int) error {
	switch s.GOOS {
	case "linux":
		if _, err := s.LookPath("systemctl"); err != nil {
			return ErrNoTimer
		}
		if _, err := writeIfChanged(filepath.Join(s.UnitDir, DispatchTimerName+".service"), DispatchServiceText(s.Self, cfgDir)); err != nil {
			return err
		}
		changed, err := writeIfChanged(filepath.Join(s.UnitDir, DispatchTimerName+".timer"), DispatchTimerText(every))
		if err != nil {
			return err
		}
		if _, err := s.Run("systemctl", "--user", "daemon-reload"); err != nil {
			return err
		}
		if _, err := s.Run("systemctl", "--user", "enable", "--now", DispatchTimerName+".timer"); err != nil {
			return err
		}
		if changed {
			// A timer already running keeps its old rhythm until it starts again.
			_, err = s.Run("systemctl", "--user", "restart", DispatchTimerName+".timer")
		}
		return err
	case "darwin":
		if _, err := s.LookPath("launchctl"); err != nil {
			return ErrNoTimer
		}
		if err := os.MkdirAll(s.LogDir, 0o755); err != nil {
			return err
		}
		path := s.dispatchFiles()[0]
		changed, err := writeIfChanged(path, DispatchPlistText(s.Self, cfgDir, filepath.Join(s.LogDir, "dispatch.log"), every))
		if err != nil {
			return err
		}
		_, isLoaded := s.loaded(DispatchTimerLabel)
		if isLoaded && !changed {
			return nil
		}
		if isLoaded {
			if _, err := s.Run("launchctl", "bootout", s.domain()+"/"+DispatchTimerLabel); err != nil {
				return err
			}
		}
		_, _ = s.Run("launchctl", "enable", s.domain()+"/"+DispatchTimerLabel)
		_, err = s.Run("launchctl", "bootstrap", s.domain(), path)
		return err
	}
	return ErrNoTimer
}

// RemoveDispatchTimer stops the timer and removes its files; it says whether there was
// any. Files without augmented brain's mark are not its own, and stay.
func (s System) RemoveDispatchTimer() (bool, error) {
	found := false
	for _, path := range s.dispatchFiles() {
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), markerWords) {
			continue
		}
		found = true
		switch {
		case s.GOOS == "darwin":
			if _, isLoaded := s.loaded(DispatchTimerLabel); isLoaded {
				_, _ = s.Run("launchctl", "bootout", s.domain()+"/"+DispatchTimerLabel)
			}
		case strings.HasSuffix(path, ".timer"):
			_, _ = s.Run("systemctl", "--user", "disable", "--now", filepath.Base(path))
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return found, err
		}
	}
	return found, nil
}

// DispatchTimerSet says whether the timer's files are there, written by augmented brain.
func (s System) DispatchTimerSet() bool {
	data, err := os.ReadFile(s.dispatchFiles()[0])
	return err == nil && strings.Contains(string(data), markerWords)
}

// SetDispatchTimer sets the timer on this computer, every `every` minutes.
func SetDispatchTimer(cfgDir string, every int) error {
	s, err := NewSystem()
	if err != nil {
		return err
	}
	return s.InstallDispatchTimer(cfgDir, every)
}

// UnsetDispatchTimer removes the timer from this computer: `dispatch off`, or augmented
// brain uninstalled.
func UnsetDispatchTimer() (bool, error) {
	s, err := NewSystem()
	if err != nil {
		return false, err
	}
	return s.RemoveDispatchTimer()
}

// DispatchTimerOn says whether this computer has the timer.
func DispatchTimerOn() bool {
	s, err := NewSystem()
	return err == nil && s.DispatchTimerSet()
}
