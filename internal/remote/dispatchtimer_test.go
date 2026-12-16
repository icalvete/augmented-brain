package remote

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDispatchTimerLinux(t *testing.T) {
	s, calls := telegramSystem(t, "linux")
	if err := s.InstallDispatchTimer("/home/x/.config/augmented-brain", 15); err != nil {
		t.Fatal(err)
	}
	svc, err := os.ReadFile(filepath.Join(s.UnitDir, DispatchTimerName+".service"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svc), "ExecStart=/opt/ab/augmented-brain dispatch tick") ||
		!strings.Contains(string(svc), "Environment=AB_CONFIG_DIR=/home/x/.config/augmented-brain") {
		t.Errorf("service:\n%s", svc)
	}
	timer, _ := os.ReadFile(filepath.Join(s.UnitDir, DispatchTimerName+".timer"))
	if !strings.Contains(string(timer), "OnUnitActiveSec=15min") {
		t.Errorf("timer:\n%s", timer)
	}
	if got := strings.Join(*calls, "; "); !strings.Contains(got, "systemctl --user enable --now "+DispatchTimerName+".timer") {
		t.Errorf("calls: %s", got)
	}
	if !s.DispatchTimerSet() {
		t.Error("set")
	}

	// The same rhythm again restarts nothing; a new one takes hold at once.
	*calls = nil
	if err := s.InstallDispatchTimer("/home/x/.config/augmented-brain", 15); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(*calls, "; "); strings.Contains(got, "restart") {
		t.Errorf("nothing changed, yet: %s", got)
	}
	if err := s.InstallDispatchTimer("/home/x/.config/augmented-brain", 30); err != nil {
		t.Fatal(err)
	}
	timer, _ = os.ReadFile(filepath.Join(s.UnitDir, DispatchTimerName+".timer"))
	if got := strings.Join(*calls, "; "); !strings.Contains(got, "systemctl --user restart "+DispatchTimerName+".timer") || !strings.Contains(string(timer), "OnUnitActiveSec=30min") {
		t.Errorf("a new rhythm: %s\n%s", got, timer)
	}

	found, err := s.RemoveDispatchTimer()
	if err != nil || !found || s.DispatchTimerSet() {
		t.Fatalf("remove: %v %v", found, err)
	}
	if got := strings.Join(*calls, "; "); !strings.Contains(got, "systemctl --user disable --now "+DispatchTimerName+".timer") {
		t.Errorf("calls: %s", got)
	}
	if found, _ := s.RemoveDispatchTimer(); found {
		t.Error("removed twice")
	}
}

func TestDispatchTimerKeepsForeignFilesAndTelegrams(t *testing.T) {
	s, _ := telegramSystem(t, "linux")
	if err := s.InstallTelegramTimer("/home/x/cfg"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.UnitDir, DispatchTimerName+".timer")
	if err := os.WriteFile(path, []byte("[Timer]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if found, err := s.RemoveDispatchTimer(); found || err != nil {
		t.Fatalf("a file not ours: %v %v", found, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("a file not ours was removed")
	}
	if !s.TelegramTimerSet() {
		t.Fatal("removing the dispatch timer took Telegram's")
	}
}

func TestDispatchTimerMacOS(t *testing.T) {
	s, calls := telegramSystem(t, "darwin")
	if err := s.InstallDispatchTimer("/Users/x/.config/augmented-brain", 20); err != nil {
		t.Fatal(err)
	}
	plist, err := os.ReadFile(filepath.Join(s.UnitDir, DispatchTimerLabel+".plist"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<string>dispatch</string>", "<string>tick</string>", "<integer>1200</integer>", "<string>/Users/x/.config/augmented-brain</string>"} {
		if !strings.Contains(string(plist), want) {
			t.Errorf("plist lacks %s:\n%s", want, plist)
		}
	}
	if got := strings.Join(*calls, "; "); !strings.Contains(got, "launchctl bootstrap gui/501") {
		t.Errorf("calls: %s", got)
	}
	if found, err := s.RemoveDispatchTimer(); !found || err != nil {
		t.Fatalf("remove: %v %v", found, err)
	}
}

func TestDispatchTimerWindows(t *testing.T) {
	s, _ := telegramSystem(t, "windows")
	if err := s.InstallDispatchTimer(`C:\x`, 15); err != ErrNoTimer {
		t.Fatalf("windows: %v", err)
	}
}
