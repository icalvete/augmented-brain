package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMachineFile(t *testing.T) {
	dir := t.TempDir()
	if m, err := LoadMachine(dir); err != nil || m.Name != "" || MachineName(dir) != "" {
		t.Fatalf("no file: %+v %v", m, err)
	}
	if h, _ := os.Hostname(); ComputerName(dir) != strings.TrimSpace(h) {
		t.Errorf("no file: ComputerName = %q, want the system's %q", ComputerName(dir), h)
	}
	if err := SaveMachine(dir, Machine{Name: "Home PC"}); err == nil {
		t.Error("an invalid name was saved")
	}
	if err := SaveMachine(dir, Machine{Name: "home-windows"}); err != nil {
		t.Fatal(err)
	}
	if MachineName(dir) != "home-windows" || ComputerName(dir) != "home-windows" {
		t.Errorf("saved: %q %q", MachineName(dir), ComputerName(dir))
	}
	if fi, err := os.Stat(filepath.Join(dir, MachineFile)); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0) {
		t.Errorf("mode: %v %v", fi, err)
	}
	// A name written by hand that cannot be used is an error, and counts as none.
	if err := os.WriteFile(filepath.Join(dir, MachineFile), []byte(`name = "Bad Name"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMachine(dir); err == nil || MachineName(dir) != "" {
		t.Errorf("bad name: %v %q", err, MachineName(dir))
	}
	// A setting it does not know is named, not refused.
	if err := os.WriteFile(filepath.Join(dir, MachineFile), []byte("name = \"box\"\nnmae = \"x\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if MachineName(dir) != "box" {
		t.Errorf("unknown setting: %q", MachineName(dir))
	}
	found := false
	for _, u := range UnknownSettings(dir) {
		found = found || (u.File == MachineFile && u.Key == "nmae")
	}
	if !found {
		t.Errorf("unknown setting not named: %+v", UnknownSettings(dir))
	}
}

func TestMachineNames(t *testing.T) {
	for name, ok := range map[string]bool{
		"box": true, "box-win": true, "a": true, "pc2": true, strings.Repeat("a", 30): true,
		"": false, "-a": false, "a-": false, "Hastur": false, "a b": false, "ñu": false, strings.Repeat("a", 31): false, "a.b": false,
	} {
		if ValidMachineName(name) != ok {
			t.Errorf("ValidMachineName(%q) = %v", name, !ok)
		}
	}
	for host, want := range map[string]string{
		"Lucia-PC.local":         "lucia-pc",
		"lucia-vps01.example":    "lucia-vps01",
		"DESKTOP_AB12":           "desktop-ab12",
		"ÑAndú 42":               "and-42",
		"---":                    "computer",
		strings.Repeat("ab", 20): strings.Repeat("ab", 15),
	} {
		got := SuggestMachineName(host)
		if got != want || !ValidMachineName(got) {
			t.Errorf("SuggestMachineName(%q) = %q, want %q", host, got, want)
		}
	}
}
