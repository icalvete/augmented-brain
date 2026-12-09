package backup

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
)

// A program from before the primary computer changes the profile and a rule on a
// secondary and pushes them as they are: the primary computer, after its next sync,
// lists that change once, by the computer that made it. Its own changes, and those made
// before it became the primary, are not listed.
func TestForeignChanges(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	if err := config.SaveMachine(one.c.Dir, config.Machine{Name: "one"}); err != nil {
		t.Fatal(err)
	}
	one.profile(filledProfile)
	one.rule("rule-short", "Short sentences.")
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	two := newMachine(t, root, "two")
	if err := config.SaveMachine(two.c.Dir, config.Machine{Name: "two"}); err != nil {
		t.Fatal(err)
	}
	if err := SetupShared(two.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	// Before there is a primary, two changes a rule: that is not foreign.
	two.rule("rule-short", "Shorter sentences.")
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	one.use()
	if list, err := ForeignChanges(one.c, time.Time{}); err != nil || len(list) != 0 {
		t.Fatalf("no primary yet: %v %v", list, err)
	}
	if _, _, err := MakePrimary(one.c, "one"); err != nil {
		t.Fatal(err)
	}

	// The primary changes a rule itself: not foreign.
	one.rule("rule-short", "Very short sentences.")
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	// An earlier program on two: it writes and pushes straight, as one commit.
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	dir := two.c.SharedDir()
	profile := filepath.Join(dir, MetaDir, "profile.md")
	if err := os.WriteFile(profile, []byte(filledProfile+"- Hours in 24 h.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rules", "rule-short.md"), []byte("Old program's words.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, append(slices.Clone(ident), "commit", "-q", "-m", "backup two 2026-12-09 14:58"), {"push", "-q", "origin", "HEAD:main"}} {
		if _, err := git(dir, args...); err != nil {
			t.Fatal(args, err)
		}
	}

	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	one.use()
	list, err := NewForeignChanges(one.c)
	if err != nil || len(list) != 1 {
		t.Fatalf("one foreign change: %+v %v", list, err)
	}
	if ch := list[0]; ch.Machine != "two" || !ch.Profile || !slices.Equal(ch.Rules, []string{"rule-short"}) {
		t.Errorf("the change: %+v", ch)
	}
	if err := MarkForeignTold(one.c, list[0].Rev); err != nil {
		t.Fatal(err)
	}
	if again, err := NewForeignChanges(one.c); err != nil || len(again) != 0 {
		t.Errorf("told twice: %+v %v", again, err)
	}
	if all, err := ForeignChanges(one.c, time.Now().Add(-time.Hour)); err != nil || len(all) != 1 {
		t.Errorf("still listed for doctor: %+v %v", all, err)
	}
	// Not on a secondary.
	two.use()
	if list, err := ForeignChanges(two.c, time.Time{}); err != nil || len(list) != 0 {
		t.Errorf("on a secondary: %+v %v", list, err)
	}
}
