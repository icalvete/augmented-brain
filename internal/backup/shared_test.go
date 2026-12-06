package backup

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/setup"
)

// machine is one computer of the same person: its own home, configuration and space.
type machine struct {
	t    *testing.T
	home string
	c    *config.Config
}

// newMachine makes a computer with one space called name. Its profile is blank and it
// has no shared notes, as after `init`.
func newMachine(t *testing.T, root, name string) *machine {
	t.Helper()
	home := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(home, "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := &machine{t: t, home: home}
	m.use()
	cfg := filepath.Join(home, "cfg")
	if _, err := setup.Init(cfg, setup.Options{Language: "en", Space: "personal", WorkFolder: "~/work", Memory: "~/brain"}); err != nil {
		t.Fatal(err)
	}
	m.reload()
	return m
}

// use makes this machine the one the program runs on.
func (m *machine) use() { m.t.Setenv("HOME", m.home) }

func (m *machine) reload() {
	m.t.Helper()
	c, err := config.Load(filepath.Join(m.home, "cfg"))
	if err != nil {
		m.t.Fatal(err)
	}
	m.c = c
}

func (m *machine) rule(id, body string) {
	m.t.Helper()
	dir := filepath.Join(m.c.SharedDir(), "rules")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		m.t.Fatal(err)
	}
	note := "---\nid: " + id + "\ntype: rule\ntitle: " + id + "\n---\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, id+".md"), []byte(note), 0o600); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) read(rel string) string {
	data, err := os.ReadFile(filepath.Join(m.c.Dir, filepath.FromSlash(rel)))
	if err != nil {
		return ""
	}
	return string(data)
}

func (m *machine) profile(text string) {
	m.t.Helper()
	if err := os.WriteFile(filepath.Join(m.c.Dir, brain.ProfileFile), []byte(text), 0o600); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) sync() error {
	m.use()
	_, err := SyncShared(m.c, filepath.Base(m.home))
	return err
}

func bareRepo(t *testing.T, root, name string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	remote := filepath.Join(root, name)
	if out, err := exec.Command("git", "init", "-q", "--bare", "-b", "main", remote).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	return remote
}

const filledProfile = "# Profile\n\n## About me\n- Name: Lucia\n- Works on boats.\n"

// Two computers of the same person, each with its own space, share the shared notes,
// the profile and the names of the secrets through a repository of their own.
func TestSharedBetweenTwoMachines(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")

	// The first computer has everything, and puts it in the repository.
	one := newMachine(t, root, "one")
	one.profile(filledProfile)
	if err := brain.SaveSecretList(one.c.Dir, []string{"mail/smtp: to send mail"}); err != nil {
		t.Fatal(err)
	}
	one.rule("rule-short", "Short sentences.")
	if res, err := SyncShared(one.c, "one"); res != nil || err != nil {
		t.Fatalf("with no repository set, nothing happens: %+v %v", res, err)
	}
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if got := SharedBackup(one.c.Dir); got != remote {
		t.Fatalf("shared.toml holds %q", got)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}

	// The second one is new: blank profile, no secrets, no shared notes. It joins.
	two := newMachine(t, root, "two")
	if err := SetupShared(two.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	if got := two.read("shared/rules/rule-short.md"); !strings.Contains(got, "Short sentences.") {
		t.Errorf("the rule did not reach the second computer: %q", got)
	}
	if got := two.read(brain.ProfileFile); got != filledProfile {
		t.Errorf("the profile did not reach the second computer: %q", got)
	}
	if got := brain.SecretList(two.c.Dir); len(got) != 1 || !strings.HasPrefix(got[0], "mail/smtp") {
		t.Errorf("the names of the secrets did not reach the second computer: %v", got)
	}
	if got := two.read("shared/MEMORY.md"); !strings.Contains(got, "rule-short") {
		t.Errorf("the index of the shared notes was not rebuilt: %q", got)
	}
	// Joining with a blank profile did not blank the first one's.
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if got := one.read(brain.ProfileFile); got != filledProfile {
		t.Errorf("a new computer blanked the profile: %q", got)
	}

	// Each adds a rule and a secret, and one changes the profile: everything joins.
	one.rule("rule-one", "From one.")
	two.use()
	two.rule("rule-two", "From two.")
	two.profile(filledProfile + "- Lives by the sea.\n")
	if err := brain.SaveSecretList(two.c.Dir, append(brain.SecretList(two.c.Dir), "git/token: to push")); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if err := two.sync(); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	for _, m := range []*machine{one, two} {
		for _, id := range []string{"rule-short", "rule-one", "rule-two"} {
			if m.read("shared/rules/"+id+".md") == "" {
				t.Errorf("%s lacks %s", filepath.Base(m.home), id)
			}
			if !strings.Contains(m.read("shared/MEMORY.md"), id) {
				t.Errorf("the index of %s lacks %s", filepath.Base(m.home), id)
			}
		}
		if got := m.read(brain.ProfileFile); !strings.Contains(got, "Lives by the sea.") {
			t.Errorf("%s lacks the change of the profile: %q", filepath.Base(m.home), got)
		}
		if got := brain.SecretList(m.c.Dir); len(got) != 2 {
			t.Errorf("%s has these names of secrets: %v", filepath.Base(m.home), got)
		}
	}

	// Both change the same rule: the backup stops and names it, and nothing is lost.
	one.rule("rule-short", "Short sentences, one idea each.")
	two.rule("rule-short", "Long sentences.")
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	err := two.sync()
	var ce *ConflictError
	if !errors.As(err, &ce) || len(ce.Notes) != 1 || ce.Notes[0] != "rules/rule-short.md" || ce.Dir != two.c.SharedDir() {
		t.Fatalf("a collision must stop and name the note: %v", err)
	}
	if got := two.read("shared/rules/rule-short.md"); !strings.Contains(got, "Long sentences.") {
		t.Errorf("the collision changed the note of this computer: %q", got)
	}
	if got := one.read("shared/rules/rule-short.md"); !strings.Contains(got, "one idea each") {
		t.Errorf("the collision changed the note of the other computer: %q", got)
	}
}

// A computer that already has the same shared notes (copied by hand) joins without a
// collision, and keeps what only it has.
func TestSharedJoinWithNotesOfItsOwn(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	one.profile(filledProfile)
	one.rule("rule-short", "Short sentences.")
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}

	two := newMachine(t, root, "two")
	two.profile(filledProfile)
	two.rule("rule-short", "Short sentences.")
	two.rule("rule-mine", "Only here.")
	if err := SetupShared(two.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := two.sync(); err != nil {
		t.Fatalf("the same notes on both sides must join: %v", err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	if one.read("shared/rules/rule-mine.md") == "" {
		t.Error("what only the second computer had did not reach the first")
	}
}

// The start of a session brings what is new without pushing, and a repository that
// cannot be reached changes nothing and is said.
func TestPullShared(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	one.rule("rule-short", "Short sentences.")
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	two := newMachine(t, root, "two")
	if err := SetupShared(two.c, remote); err != nil {
		t.Fatal(err)
	}
	two.rule("rule-two", "From two.")
	if err := PullShared(two.c, "two", 30*time.Second); err != nil {
		t.Fatal(err)
	}
	if two.read("shared/rules/rule-short.md") == "" {
		t.Error("the start of a session did not bring the rule")
	}
	one.use()
	if err := PullShared(one.c, "one", 30*time.Second); err != nil {
		t.Fatal(err)
	}
	if one.read("shared/rules/rule-two.md") != "" {
		t.Error("the start of a session pushed")
	}

	// The repository is gone: the notes stay as they are.
	if err := os.RemoveAll(remote); err != nil {
		t.Fatal(err)
	}
	two.use()
	if err := PullShared(two.c, "two", 30*time.Second); err != nil {
		t.Errorf("a repository that cannot be reached must not fail the start of a session: %v", err)
	}
	if two.read("shared/rules/rule-short.md") == "" || two.read("shared/rules/rule-two.md") == "" {
		t.Error("the notes changed with the repository gone")
	}
}

// With a repository of their own, the shared notes and the profile leave the backup of
// the default space; without one, they stay in it as before.
func TestSharedLeavesTheSpaceBackup(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	space := bareRepo(t, root, "space.git")
	shared := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	one.profile(filledProfile)
	one.rule("rule-short", "Short sentences.")
	s := one.c.Spaces["personal"]
	if err := Setup(one.c, s, space); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(one.c, s, "one"); err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(s.Memory, MetaDir)
	if _, err := os.Stat(filepath.Join(meta, "shared", "rules", "rule-short.md")); err != nil {
		t.Fatalf("with no repository of their own, the shared notes travel with the space: %v", err)
	}
	if err := SetupShared(one.c, shared); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(one.c, s, "one"); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"shared", brain.ProfileFile, config.SecretsFile} {
		if _, err := os.Stat(filepath.Join(meta, f)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s still travels with the space: %v", f, err)
		}
	}
}
