package doctor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/setup"
)

// On the primary computer, doctor warns of a recent change to the profile that came
// from another computer without a proposal, with the command that shows it.
func TestForeignChangesWarned(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := filepath.Join(home, "cfg")
	if _, err := setup.Init(cfg, setup.Options{Language: "en", Space: "work", WorkFolder: "~/work", Memory: "~/brain/work"}); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	dir := c.SharedDir()
	if err := config.SaveShared(cfg, config.Shared{Backup: "git@example.com:lucia/shared.git"}); err != nil {
		t.Fatal(err)
	}
	id, err := config.MachineID(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.SavePrimary(dir, config.Primary{ID: id, Name: "here"}); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(args, err, string(out))
		}
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "backup here "+time.Now().Format("2006-01-02 15:04"))
	if err := os.WriteFile(filepath.Join(dir, ".augmented-brain", "profile.md"), []byte("- Hours in 24 h.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "backup desk "+time.Now().Format("2006-01-02 15:04"))

	got := foreignChanges(c)
	if len(got) != 1 || got[0].Status != Warning || !strings.Contains(got[0].What, "desk changed your profile") || !strings.Contains(got[0].Fix, "git -C") {
		t.Errorf("doctor's warning: %+v", got)
	}
}
