package brain

import (
	"errors"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
)

// makeSecondary makes the computer of b a secondary one: its shared notes are kept with
// other computers, and another one is the primary.
func makeSecondary(t *testing.T, b *Brain) {
	t.Helper()
	if err := config.SaveShared(b.ConfigDir, config.Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary((&config.Config{Dir: b.ConfigDir}).SharedDir(), config.Primary{ID: strings.Repeat("ab", 16), Name: "desk"}); err != nil {
		t.Fatal(err)
	}
}

// makePrimary makes the computer of b the primary one.
func makePrimary(t *testing.T, b *Brain) {
	t.Helper()
	id, err := config.MachineID(b.ConfigDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary((&config.Config{Dir: b.ConfigDir}).SharedDir(), config.Primary{ID: id, Name: "here"}); err != nil {
		t.Fatal(err)
	}
}

func proposed(t *testing.T, err error) string {
	t.Helper()
	var p *ProposedError
	if !errors.As(err, &p) {
		t.Fatalf("not held back: %v", err)
	}
	return p.ID
}

// On a secondary computer, the profile and the rules for every space are held back as
// proposals; the primary applies them. The space's own rules and the shared knowledge
// are not held back.
func TestProposals(t *testing.T) {
	b := open(t, "en")
	if _, err := b.SaveProfile(ProfileInput{Name: "Lucia", About: "Sails.", WorkStyle: "Short answers."}); err != nil {
		t.Fatal(err)
	}
	sb, err := b.Shared()
	if err != nil {
		t.Fatal(err)
	}
	kept, err := sb.NewRule("Kept rule", "", "Always kept.")
	if err != nil {
		t.Fatal(err)
	}
	makeSecondary(t, b)

	// Held back: a new shared rule, a change, a retirement, the profile.
	newID := proposed(t, func() error { _, err := sb.NewRule("Plain words", "", "Use plain words."); return err }())
	if msg := i18n.Message("es", &ProposedError{err: i18n.Errorf("err.proposed.rule", "desk", newID)}); !strings.Contains(msg, "desk") {
		t.Errorf("message: %q", msg)
	}
	updID := proposed(t, func() error {
		_, err := sb.UpdateNote(kept.Header.ID, "rule", "", "", "", "Kept, and short.")
		return err
	}())
	retID := proposed(t, func() error { _, err := sb.RetireNote(kept.Header.ID, "old", ""); return err }())
	profID := proposed(t, func() error {
		_, err := b.SaveProfile(ProfileInput{Name: "Lucia", About: "Sails boats.", WorkStyle: "Short answers."})
		return err
	}())
	if p, _ := LoadProfile(b.ConfigDir); p.About != "Sails." {
		t.Errorf("the profile changed on a secondary: %+v", p)
	}
	for _, n := range sb.Mem.Notes {
		if n.Header.Title == "Plain words" {
			t.Error("a shared rule was written on a secondary")
		}
	}

	// Not held back: this space's rules and the shared knowledge.
	if _, err := b.NewRule("Space rule", "", "Only here."); err != nil {
		t.Errorf("a space's rule: %v", err)
	}
	if _, err := sb.NewKnowledge("lesson", "Knots hold better wet", "", "", "Wet them."); err != nil {
		t.Errorf("shared knowledge: %v", err)
	}

	list, err := Proposals(b.ConfigDir)
	if err != nil || len(list) != 4 {
		t.Fatalf("proposals: %d %v", len(list), err)
	}
	if list[0].From == "" || list[0].FromID == "" || list[0].Created.IsZero() {
		t.Errorf("who and when: %+v", list[0])
	}
	if _, err := b.ApplyProposal(newID); err == nil {
		t.Error("applied on a secondary")
	}

	// On the primary: the profile meanwhile changed there keeps what the proposal did
	// not touch.
	makePrimary(t, b)
	if _, err := b.SaveProfile(ProfileInput{Name: "Lucia", About: "Sails.", WorkStyle: "Very short answers."}); err != nil {
		t.Fatal(err)
	}
	if what, err := b.ApplyProposal(profID); err != nil || what != "profile" {
		t.Fatalf("apply profile: %q %v", what, err)
	}
	if p, _ := LoadProfile(b.ConfigDir); p.About != "Sails boats." || p.WorkStyle != "Very short answers." {
		t.Errorf("profile after applying: %+v", p)
	}
	if what, err := b.ApplyProposal(newID); err != nil || what == "" {
		t.Fatalf("apply new rule: %q %v", what, err)
	}
	if what, err := b.ApplyProposal(updID); err != nil || what != kept.Header.ID {
		t.Fatalf("apply change: %q %v", what, err)
	}
	if err := DropProposal(b.ConfigDir, retID); err != nil {
		t.Fatal(err)
	}
	if list, err := Proposals(b.ConfigDir); err != nil || len(list) != 0 {
		t.Errorf("left: %+v %v", list, err)
	}
	if _, err := b.ApplyProposal(retID); err == nil {
		t.Error("a dropped proposal was applied")
	}
	if err := DropProposal(b.ConfigDir, "../x"); err == nil {
		t.Error("a path was taken as a proposal")
	}
	sb, _ = b.Shared()
	if !strings.Contains(sb.Mem.Notes[kept.Header.ID].Body, "Kept, and short.") {
		t.Errorf("the change was not applied: %q", sb.Mem.Notes[kept.Header.ID].Body)
	}
}
