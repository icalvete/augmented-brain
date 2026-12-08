package backup

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/icalvete/augmented-brain/internal/config"
)

// The primary computer is chosen on one computer, travels with the shared notes, and
// another one can take the role over; each sees the same.
func TestMakePrimary(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	if _, _, err := MakePrimary(one.c, "one"); !errors.Is(err, ErrNoSharedRepo) {
		t.Fatalf("no shared repository: %v", err)
	}
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	two := newMachine(t, root, "two")
	if err := SetupShared(two.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	role := func(m *machine) config.Role {
		t.Helper()
		m.use()
		r, _, err := m.c.SharedRole()
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if role(one) != config.NoPrimary || role(two) != config.NoPrimary {
		t.Fatal("a primary before anyone chose one")
	}

	one.use()
	before, already, err := MakePrimary(one.c, "one")
	if err != nil || already || before.ID != "" {
		t.Fatalf("one becomes the primary: %+v %v %v", before, already, err)
	}
	if role(one) != config.IsPrimary {
		t.Error("one is not the primary on itself")
	}
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	if r, p, _ := two.c.SharedRole(); r != config.IsSecondary || p.Name != "one" {
		t.Errorf("two sees: %v %+v", r, p)
	}
	one.use()
	if _, already, err := MakePrimary(one.c, "one"); err != nil || !already {
		t.Errorf("again on one: %v %v", already, err)
	}

	// two takes the role over: it says which one had it, and one sees the change.
	two.use()
	before, already, err = MakePrimary(two.c, "two")
	if err != nil || already || before.Name != "one" {
		t.Fatalf("two takes over: %+v %v %v", before, already, err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if role(one) != config.IsSecondary || role(two) != config.IsPrimary {
		t.Errorf("after the change: one %v, two %v", role(one), role(two))
	}
}

// Without a connection to the shared notes' repository, no computer is made the primary:
// it could undo a choice made on another.
func TestMakePrimaryOffline(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if err := SetupShared(one.c, filepath.Join(root, "gone.git")); err != nil {
		t.Fatal(err)
	}
	var pull *PullError
	if _, _, err := MakePrimary(one.c, "one"); !errors.As(err, &pull) {
		t.Fatalf("offline: %v", err)
	}
	if r, _, _ := one.c.SharedRole(); r != config.NoPrimary {
		t.Errorf("offline, yet: %v", r)
	}
}
