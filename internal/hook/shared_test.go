package hook

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/config"
)

// A rule another computer saved in the shared notes reaches the next session here,
// and a pull that failed is said at the start.
func TestSessionStartPullsShared(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	cfgDir, work := setupSpace(t)
	c, _ := config.Load(cfgDir)

	// Another computer put a rule in the shared notes' repository.
	root := t.TempDir()
	remote := filepath.Join(root, "shared.git")
	other := filepath.Join(root, "other")
	for _, args := range [][]string{
		{"init", "-q", "--bare", "-b", "main", remote},
		{"clone", "-q", remote, other},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	if err := os.MkdirAll(filepath.Join(other, "rules"), 0o700); err != nil {
		t.Fatal(err)
	}
	rule := "---\nid: rule-from-afar\ntype: rule\ntitle: From afar\n---\nSaved on another computer.\n"
	if err := os.WriteFile(filepath.Join(other, "rules", "rule-from-afar.md"), []byte(rule), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-C", other, "add", "-A"},
		{"-C", other, "-c", "user.name=x", "-c", "user.email=x@example.invalid", "commit", "-q", "-m", "rule"},
		{"-C", other, "push", "-q", "origin", "HEAD:main"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	if err := backup.SetupShared(c, remote); err != nil {
		t.Fatal(err)
	}

	ss := func(in *bytes.Reader, out *bytes.Buffer) error { return SessionStart(in, out, cfgDir) }
	o := run(t, ss, map[string]any{"cwd": filepath.Join(work, "repo")})
	if !strings.Contains(o["additionalContext"].(string), "Saved on another computer.") {
		t.Errorf("the rule from the other computer did not reach the session: %v", o["additionalContext"])
	}

	// A failure is said at the next start.
	backup.RecordStatusWarning(cfgDir, backup.SharedStatus, os.ErrPermission, "", Now())
	o = run(t, ss, map[string]any{"cwd": filepath.Join(work, "repo")})
	if !strings.Contains(o["additionalContext"].(string), "could not be kept in step") {
		t.Errorf("a failed pull was not said: %v", o["additionalContext"])
	}
}
