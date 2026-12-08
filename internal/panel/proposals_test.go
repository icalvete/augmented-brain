package panel

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
)

// The Backup page says this computer's role in the shared notes and, on the primary,
// lets the person apply or drop what the other computers proposed.
func TestBackupProposals(t *testing.T) {
	s, cfg := fixture(t, "en")
	if err := config.SaveShared(cfg, config.Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
		t.Fatal(err)
	}
	c := &config.Config{Dir: cfg}
	if err := config.SavePrimary(c.SharedDir(), config.Primary{ID: strings.Repeat("ab", 16), Name: "desk"}); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Plain words", "Short sentences"} {
		_ = brain.Propose(cfg, time.Now(), brain.Proposal{Kind: brain.ProposeRuleNew, Rule: &brain.RuleChange{Title: title, Body: "Do it."}}, "desk")
	}
	list, _ := brain.Proposals(cfg)
	if len(list) != 2 {
		t.Fatalf("proposals: %d", len(list))
	}
	if list[0].Rule.Title != "Plain words" { // made in the same second: by their random part
		list[0], list[1] = list[1], list[0]
	}

	// On a secondary: the role, the proposals, and no buttons.
	body := s.get(t, "/backup").Body.String()
	if !strings.Contains(body, "Your primary computer is desk") || !strings.Contains(body, "Plain words") || strings.Contains(body, "/backup/proposal/apply") {
		t.Errorf("secondary page:\n%s", body)
	}
	if w := s.post(t, "/backup/proposal/drop", url.Values{"id": {list[0].ID}}); w.Code == http.StatusSeeOther {
		t.Error("dropped on a secondary")
	}

	// On the primary: apply one, drop the other.
	id, err := config.MachineID(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary(c.SharedDir(), config.Primary{ID: id, Name: "here"}); err != nil {
		t.Fatal(err)
	}
	body = s.get(t, "/backup").Body.String()
	if !strings.Contains(body, "This is your primary computer") || !strings.Contains(body, "/backup/proposal/apply") {
		t.Errorf("primary page:\n%s", body)
	}
	if w := s.post(t, "/backup/proposal/apply", url.Values{"id": {list[0].ID}}); w.Code != http.StatusSeeOther {
		t.Fatalf("apply: %d %s", w.Code, w.Body.String())
	}
	if w := s.post(t, "/backup/proposal/drop", url.Values{"id": {list[1].ID}}); w.Code != http.StatusSeeOther {
		t.Fatalf("drop: %d %s", w.Code, w.Body.String())
	}
	if left, _ := brain.Proposals(cfg); len(left) != 0 {
		t.Errorf("left: %+v", left)
	}
	if body := s.get(t, "/rules").Body.String(); !strings.Contains(body, "Plain words") || strings.Contains(body, "Short sentences") {
		t.Errorf("the applied rule is not there, or the dropped one is")
	}
}
