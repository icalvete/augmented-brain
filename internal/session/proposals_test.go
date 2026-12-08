package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
)

// The primary computer's session start names the proposals of the other computers; a
// secondary's does not, and neither does a task's session.
func TestProposalsAtStart(t *testing.T) {
	c, s := space(t, "en")
	profile := "---\nid: profile\ntype: profile\ntitle: Profile\n---\n## About me\n- Name: Lucia\n"
	if err := os.WriteFile(filepath.Join(c.Dir, "profile.md"), []byte(profile), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.SaveShared(c.Dir, config.Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
		t.Fatal(err)
	}
	other := strings.Repeat("ef", 16)
	if err := config.SavePrimary(c.SharedDir(), config.Primary{ID: other, Name: "desk"}); err != nil {
		t.Fatal(err)
	}
	if err := brain.Propose(c.Dir, time.Now(), brain.Proposal{Kind: brain.ProposeRuleNew, Rule: &brain.RuleChange{Title: "Plain words", Body: "Use them."}}, "desk"); err == nil {
		t.Fatal("not held back")
	}
	const heading = "## Proposals from the user's other computers"
	if strings.Contains(Context(c, s), heading) {
		t.Error("a secondary is asked to decide proposals")
	}
	id, err := config.MachineID(c.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary(c.SharedDir(), config.Primary{ID: id, Name: "here"}); err != nil {
		t.Fatal(err)
	}
	text := Context(c, s)
	if !strings.Contains(text, heading) || !strings.Contains(text, "Plain words") || !strings.Contains(text, "proposal_resolve") {
		t.Errorf("the primary does not see the proposal:\n%s", text)
	}
	if strings.Contains(ContextFor(c, s, "", "task-x"), heading) {
		t.Error("a task's session is asked to decide proposals")
	}
}
