package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// remote_devices is kept, written one a line with its comment, taken away when empty,
// and changes the fingerprint only when it has devices.
func TestGuardRemoteDevices(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, GuardFile), []byte("# mine\nuntouchable_repos = []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := &Config{}
	before := c.GuardFingerprint(Guard{})
	g := Guard{RemoteDevices: []string{"nPhone1CNTRL", "nPhone1CNTRL", "nTab2CNTRL"}}
	if err := SaveGuard(dir, g); err != nil {
		t.Fatal(err)
	}
	got, err := LoadGuard(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.RemoteDevices, []string{"nPhone1CNTRL", "nTab2CNTRL"}) {
		t.Errorf("read %v", got.RemoteDevices)
	}
	data, _ := os.ReadFile(filepath.Join(dir, GuardFile))
	if !strings.Contains(string(data), "# mine") || !strings.Contains(string(data), "# remote_devices:") {
		t.Errorf("comments: %s", data)
	}
	if c.GuardFingerprint(got) == before {
		t.Error("devices do not change the fingerprint")
	}
	if err := SaveGuard(dir, Guard{}); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(dir, GuardFile))
	if strings.Contains(string(data), "remote_devices") {
		t.Errorf("an empty list stayed: %s", data)
	}
	if got, _ := LoadGuard(dir); c.GuardFingerprint(got) != before {
		t.Error("no devices: not the fingerprint earlier programs compute")
	}
	for _, bad := range []string{`remote_devices = ["a b"]`, `remote_devices = ["x#y"]`} {
		if _, err := parseGuard(bad); err == nil {
			t.Errorf("%s: read", bad)
		}
	}
}
