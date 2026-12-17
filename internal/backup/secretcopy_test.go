package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/secretcopy"
)

// copyFrom makes refreshCopy, for one test, seal what each configuration folder's
// made-up keychain holds, as secretcopy.Refresh does with the real one.
func copyFrom(t *testing.T, keychains map[string]map[string][]byte) *secretcopy.Keys {
	t.Helper()
	k := secretcopy.NewKeys([]byte("made-up passphrase"))
	seen := map[string]map[string]int64{}
	old := refreshCopy
	t.Cleanup(func() { refreshCopy = old })
	refreshCopy = func(cfgDir string) {
		if seen[cfgDir] == nil {
			seen[cfgDir] = map[string]int64{}
		}
		if _, _, err := secretcopy.Update(filepath.Join(cfgDir, secretcopy.File), k, keychains[cfgDir], seen[cfgDir], false, time.Now()); err != nil {
			t.Error(err)
		}
	}
	return k
}

// opened is what the copy in cfgDir holds, opened with k.
func opened(t *testing.T, k *secretcopy.Keys, cfgDir string) map[string]string {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(cfgDir, secretcopy.File))
	open, _ := k.Newest(secretcopy.Parse(data))
	out := map[string]string{}
	for key, l := range open {
		out[key] = string(l.Value())
	}
	return out
}

// The encrypted copy travels with the names of the secrets: in the default space's
// backup only, made just before the backup, and back on a new computer with a restore.
func TestSecretCopyInTheDefaultSpace(t *testing.T) {
	needGit(t)
	root, _ := filepath.EvalSymlinks(t.TempDir())
	c, workRemote, personalRemote := twoSpaces(t, root)
	k := copyFrom(t, map[string]map[string][]byte{c.Dir: {"mail/smtp": []byte("made-up")}})
	for _, s := range []string{"work", "personal"} {
		if _, err := Run(c, c.Spaces[s], "one"); err != nil {
			t.Fatal(s, err)
		}
	}
	path := MetaDir + "/" + secretcopy.File
	if inBackup(t, workRemote, path) || !inBackup(t, personalRemote, path) {
		t.Fatal("the copy is not only in the default space's backup")
	}
	t.Setenv("HOME", filepath.Join(root, "new"))
	cfg2 := filepath.Join(root, "new", "cfg")
	if _, err := Restore(cfg2, RestoreOptions{URL: personalRemote}); err != nil {
		t.Fatal(err)
	}
	if got := opened(t, k, cfg2); got["mail/smtp"] != "made-up" {
		t.Errorf("the copy after a restore: %v", got)
	}
}

// Two computers that share their notes each copy the secrets their keychain holds:
// both end with every one of them.
func TestSecretCopySharedBetweenTwoMachines(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := bareRepo(t, root, "shared.git")
	one := newMachine(t, root, "one")
	two := newMachine(t, root, "two")
	k := copyFrom(t, map[string]map[string][]byte{
		one.c.Dir: {"mail/smtp": []byte("from one")},
		two.c.Dir: {"git/token": []byte("from two")},
	})
	if err := SetupShared(one.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := one.sync(); err != nil {
		t.Fatal(err)
	}
	two.use()
	if err := SetupShared(two.c, remote); err != nil {
		t.Fatal(err)
	}
	for _, m := range []*machine{two, one, two} {
		if err := m.sync(); err != nil {
			t.Fatal(filepath.Base(m.home), err)
		}
	}
	for _, m := range []*machine{one, two} {
		got := opened(t, k, m.c.Dir)
		if got["mail/smtp"] != "from one" || got["git/token"] != "from two" {
			t.Errorf("%s holds %v", filepath.Base(m.home), got)
		}
	}
}
