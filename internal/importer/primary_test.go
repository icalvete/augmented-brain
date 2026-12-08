package importer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
)

// On a computer that is not the primary one, a rule for every space is not written: it
// becomes a proposal. A lesson for every space is written as usual.
func TestImportOnSecondary(t *testing.T) {
	c, home := spaces(t)
	if err := config.SaveShared(c.Dir, config.Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary(c.SharedDir(), config.Primary{ID: strings.Repeat("cd", 16), Name: "desk"}); err != nil {
		t.Fatal(err)
	}
	src := sourceDir(t, map[string]string{
		"prefer-short.md": "---\nname: prefer-short\ndescription: Short answers\nmetadata:\n  type: feedback\n---\nKeep answers short.\n",
		"lesson-git.md":   "---\nname: lesson-git\ndescription: Small commits win\nmetadata:\n  type: feedback\n---\nBody.\n",
	})
	o := Options{Map: map[string]string{"*": "shared"}, ReposBase: filepath.Join(home, "work"),
		Language: "en", Today: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)}
	p, err := MakePlan(src, c, o)
	if err != nil {
		t.Fatal(err)
	}
	done, err := Apply(p, c, "en")
	if err != nil || done.Proposed != 1 || done.Notes["shared"] != 1 {
		t.Fatalf("applied: %+v %v", done, err)
	}
	if _, err := os.Stat(filepath.Join(c.SharedDir(), "rules")); err == nil {
		entries, _ := os.ReadDir(filepath.Join(c.SharedDir(), "rules"))
		if len(entries) > 0 {
			t.Errorf("a shared rule was written on a secondary: %v", entries)
		}
	}
	list, err := brain.Proposals(c.Dir)
	if err != nil || len(list) != 1 || list[0].Rule.Title != "Short answers" || !strings.Contains(list[0].Rule.Body, "Keep answers short.") {
		t.Errorf("proposals: %+v %v", list, err)
	}
}
