package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSharedRole(t *testing.T) {
	here, there := &Config{Dir: t.TempDir()}, &Config{Dir: t.TempDir()}
	// Both computers see the same shared notes: one folder, as git would leave it.
	shared := here.SharedDir()
	if err := os.Symlink(shared, there.SharedDir()); err != nil {
		t.Skip("no symlinks here:", err)
	}
	for _, c := range []*Config{here, there} {
		if err := SaveShared(c.Dir, Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
			t.Fatal(err)
		}
	}
	if role, _, err := here.SharedRole(); err != nil || role != NoPrimary {
		t.Fatalf("no file: %v %v", role, err)
	}
	if _, err := os.Stat(filepath.Join(here.Dir, MachineFile)); err == nil {
		t.Error("asking the role with no primary made an id")
	}
	id, err := MachineID(here.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := SavePrimary(shared, Primary{ID: id, Name: "home"}); err != nil {
		t.Fatal(err)
	}
	if role, p, err := here.SharedRole(); err != nil || role != IsPrimary || p.Name != "home" {
		t.Errorf("the primary: %v %+v %v", role, p, err)
	}
	if role, p, err := there.SharedRole(); err != nil || role != IsSecondary || p.ID != id {
		t.Errorf("another computer: %v %+v %v", role, p, err)
	}
	// The same name does not make another computer the primary: only the id does.
	if err := SaveMachine(there.Dir, Machine{Name: "home"}); err != nil {
		t.Fatal(err)
	}
	if role, _, _ := there.SharedRole(); role != IsSecondary {
		t.Errorf("same name, another id: %v", role)
	}
	// A file that cannot be read leaves the profile and the rules alone.
	if err := os.WriteFile(filepath.Join(shared, ".augmented-brain", PrimaryFile), []byte("id = \"nope\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if role, _, err := here.SharedRole(); err == nil || role != IsSecondary {
		t.Errorf("bad file: %v %v", role, err)
	}
	if err := SavePrimary(shared, Primary{ID: "nope"}); err == nil {
		t.Error("an invalid id was saved")
	}
	// Shared notes no longer kept with other computers: nobody to hold back.
	if err := os.Remove(filepath.Join(there.Dir, SharedFile)); err != nil {
		t.Fatal(err)
	}
	if role, _, err := there.SharedRole(); err != nil || role != NoPrimary {
		t.Errorf("no shared.toml: %v %v", role, err)
	}
}
