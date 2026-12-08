package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// trust_roots goes in and out of guard.toml with the rest left as it was, and an
// empty list takes the setting out of the file.
func TestGuardTrustRootsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	me, work := filepath.Join(base, "me"), filepath.Join(base, "work")
	if err := SaveGuard(dir, Guard{TrustRoots: []string{me, work + string(filepath.Separator), me}}); err != nil {
		t.Fatal(err)
	}
	g, err := LoadGuard(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.TrustRoots) != 2 || g.TrustRoots[0] != me || g.TrustRoots[1] != work {
		t.Fatalf("got %v", g.TrustRoots)
	}
	data, _ := os.ReadFile(filepath.Join(dir, GuardFile))
	if !strings.Contains(string(data), "# trust_roots:") {
		t.Errorf("no comment with the setting:\n%s", data)
	}
	g.TrustRoots = nil
	if err := SaveGuard(dir, g); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(dir, GuardFile))
	if strings.Contains(string(data), "trust_roots") {
		t.Errorf("an empty list stays in the file:\n%s", data)
	}
}

// A file with no trust roots keeps the hash earlier programs compute; roots change it,
// whatever their order.
func TestFingerprintTrustRoots(t *testing.T) {
	c := &Config{Spaces: map[string]*Space{}}
	base := c.GuardFingerprint(Guard{})
	if got := c.GuardFingerprint(Guard{TrustRoots: []string{}}); got != base {
		t.Error("an empty list changes the hash")
	}
	ab := c.GuardFingerprint(Guard{TrustRoots: []string{"/a", "/b"}})
	if ab == base {
		t.Error("roots leave the hash as it was")
	}
	if c.GuardFingerprint(Guard{TrustRoots: []string{"/b", "/a"}}) != ab {
		t.Error("the order changes the hash")
	}
}
