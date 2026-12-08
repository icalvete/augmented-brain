package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
)

// On a secondary computer, what was changed by hand in the profile and in the rules for
// every space does not reach the others: it becomes proposals, which do, and the
// secondary gets back what the repository holds.
func TestHoldBackByHand(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	one.profile(filledProfile)
	one.rule("rule-short", "Short sentences.")
	one.rule("rule-plain", "Plain words.")
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := MakePrimary(one.c, "one"); err != nil {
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

	// By hand on two: the profile, a new rule, a changed one, a deleted one.
	two.profile(strings.Replace(filledProfile, "Works on boats.", "Works on ships.", 1))
	two.rule("rule-new", "A new one.")
	two.rule("rule-short", "Very short sentences.")
	if err := os.Remove(filepath.Join(two.c.SharedDir(), "rules", "rule-plain.md")); err != nil {
		t.Fatal(err)
	}
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	if got := two.read("profile.md"); !strings.Contains(got, "Works on boats.") {
		t.Errorf("two keeps its profile:\n%s", got)
	}
	if got := two.read("shared/rules/rule-short.md"); !strings.Contains(got, "Short sentences.") || strings.Contains(got, "Very") {
		t.Errorf("two keeps its change:\n%s", got)
	}
	if two.read("shared/rules/rule-plain.md") == "" || two.read("shared/rules/rule-new.md") != "" {
		t.Error("two keeps its deletion or its new rule")
	}

	// one sees the repository as it was, and the four proposals.
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if got := one.read("profile.md"); !strings.Contains(got, "Works on boats.") {
		t.Errorf("one's profile changed:\n%s", got)
	}
	if got := one.read("shared/rules/rule-short.md"); strings.Contains(got, "Very") {
		t.Errorf("one's rule changed:\n%s", got)
	}
	list, err := brain.Proposals(one.c.Dir)
	if err != nil || len(list) != 4 {
		t.Fatalf("proposals on one: %d %v", len(list), err)
	}
	kinds := map[string]int{}
	for _, p := range list {
		kinds[p.Kind]++
		if p.From != "two" {
			t.Errorf("from %q", p.From)
		}
		if p.Kind == brain.ProposeProfile && !strings.Contains(p.Profile.After.About+p.Profile.After.WorkStyle, "Works on ships.") {
			t.Errorf("the profile changed by hand is lost: %+v", p.Profile.After)
		}
	}
	if kinds[brain.ProposeProfile] != 1 || kinds[brain.ProposeRuleNew] != 1 || kinds[brain.ProposeRuleUpdate] != 1 || kinds[brain.ProposeRuleRetire] != 1 {
		t.Errorf("kinds: %v", kinds)
	}

	// Nothing more is proposed at the next sync.
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	if list, _ := brain.Proposals(two.c.Dir); len(list) != 4 {
		t.Errorf("proposed again: %d", len(list))
	}
}
