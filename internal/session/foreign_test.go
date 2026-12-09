package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/config"
)

// The primary computer's session start tells, once, a change to the profile that came
// from another computer without a proposal; its own changes are not told.
func TestForeignAtStart(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	c, _ := space(t, "en")
	dir := c.SharedDir()
	if err := config.SaveShared(c.Dir, config.Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
		t.Fatal(err)
	}
	id, err := config.MachineID(c.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary(dir, config.Primary{ID: id, Name: "here"}); err != nil {
		t.Fatal(err)
	}
	commit := func(file, text, msg string) {
		t.Helper()
		if file != "" {
			path := filepath.Join(dir, file)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", msg}} {
			if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
				t.Fatal(args, err, string(out))
			}
		}
	}
	if out, err := exec.Command("git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	commit("", "", "backup here 2026-12-09 14:56")
	commit("rules/rule-plain.md", "Plain words.\n", "backup here 2026-12-09 14:57")
	commit(".augmented-brain/profile.md", "- Hours in 24 h.\n", "backup desk 2026-12-09 14:58")

	text := foreignNote(c)
	if !strings.Contains(text, "## Changes not made on the primary computer") || !strings.Contains(text, "desk") || !strings.Contains(text, "the profile") {
		t.Errorf("the change from desk is not told:\n%s", text)
	}
	if strings.Contains(text, "rule-plain") {
		t.Errorf("the primary's own change is told:\n%s", text)
	}
	if again := foreignNote(c); again != "" {
		t.Errorf("told twice:\n%s", again)
	}
}
