package backup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/secretcopy"
)

// What every space shares (the shared notes, the profile and the names of the secrets)
// can have a private git repository of its own, so a person's computers keep it in
// step while each keeps its own spaces. The folder of the shared notes becomes that
// repository: every note is merged as a space's notes are, and two computers that
// changed the same one stop the backup instead of one writing over the other.
//
// The profile and the names of the secrets live beside that folder, not in it. A copy
// of each travels in MetaDir: written from this computer's file before a commit, when
// the file changed here, and written back to the file after a merge.

// SharedStatus is the name the shared notes go by in the status of the backups. It can
// never be the name of a space.
const SharedStatus = "(shared)"

// sharedFiles are the files beside the shared notes that travel with them.
var sharedFiles = []string{brain.ProfileFile, config.SecretsFile, secretcopy.File}

// sumsFile, in the repository's .git folder, remembers what each of sharedFiles held
// on this computer the last time it was copied to the repository or back.
const sumsFile = "augmented-brain-sums.json"

// sharedRepoFiles are the lines the shared notes' repository needs besides repoFiles:
// two computers that each added a secret's name, or copied a secret's value, keep both
// lines (secretcopy reads the newest line of each name).
var sharedRepoFiles = map[string][]string{
	".gitattributes": {
		MetaDir + "/" + config.SecretsFile + " merge=union",
		MetaDir + "/" + secretcopy.File + " merge=union",
	},
}

// SharedBackup is the address of the shared notes' own repository, or "" when they have
// none (or shared.toml cannot be read: doctor says so).
func SharedBackup(cfgDir string) string {
	s, err := config.LoadShared(cfgDir)
	if err != nil {
		return ""
	}
	return s.Backup
}

// SetupShared makes the folder of the shared notes a git repository kept in url, and
// saves url in shared.toml. It copies nothing yet: SyncShared does.
func SetupShared(c *config.Config, url string) error {
	return Localize(setupShared(c, url), c.Language)
}

func setupShared(c *config.Config, url string) error {
	if err := checkURL(url); err != nil {
		return err
	}
	dir := c.SharedDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); errors.Is(err, os.ErrNotExist) {
		if _, err := git(dir, "init", "-q", "-b", "main"); err != nil {
			return err
		}
	}
	if out, err := git(dir, "remote", "get-url", "origin"); err == nil {
		// Only replace an origin augmented brain set itself.
		if cur := strings.TrimSpace(out); cur != url && cur != SharedBackup(c.Dir) {
			return fmt.Errorf("%s is already a git repository whose origin is %s; augmented brain does not change it. Remove that remote first", dir, cur)
		}
		if _, err := git(dir, "remote", "set-url", "origin", url); err != nil {
			return err
		}
	} else if _, err := git(dir, "remote", "add", "origin", url); err != nil {
		return err
	}
	if err := ensureSharedFiles(dir); err != nil {
		return err
	}
	return config.SaveShared(c.Dir, config.Shared{Backup: url})
}

func ensureSharedFiles(dir string) error {
	if err := ensureRepoFiles(dir); err != nil {
		return err
	}
	return ensureLines(dir, sharedRepoFiles)
}

// sharedTree is the tree of the shared notes.
func sharedTree(c *config.Config, url string) *tree {
	dir := c.SharedDir()
	return &tree{
		cfgDir: c.Dir, dir: dir, url: url, lang: c.Language, join: true,
		writeMeta: func() error {
			keepProfile, err := holdBack(c, dir, time.Now())
			if err != nil {
				return err
			}
			return copyToShared(c.Dir, dir, keepProfile)
		},
		load:      func() (*memory.Memory, []memory.Problem, error) { return memory.LoadShared(dir) },
		generated: func(rel string) bool { return rel == memory.IndexFile },
	}
}

// SyncShared keeps the shared notes in step with their repository: it commits what
// changed here, merges what another computer pushed, writes the profile and the names
// of the secrets that came with it, and pushes. With no repository set, it does nothing
// and returns nil, nil.
func SyncShared(c *config.Config, host string) (*Result, error) {
	res, err := syncShared(c, host, 0, LockWait, true)
	return res, Localize(err, c.Language)
}

// PullShared is SyncShared without the push, for the start of a session: within limit
// for the network, and without waiting for a backup in course (then it does nothing).
func PullShared(c *config.Config, host string, limit time.Duration) error {
	_, err := syncShared(c, host, limit, 0, false)
	if errors.Is(err, filelock.ErrBusy) {
		return nil
	}
	return Localize(err, c.Language)
}

func syncShared(c *config.Config, host string, fetchLimit, lockWait time.Duration, push bool) (*Result, error) {
	url := SharedBackup(c.Dir)
	if url == "" {
		return nil, nil
	}
	unlock, err := filelock.LockWithin(filepath.Join(c.Dir, backupLock), lockWait)
	if errors.Is(err, filelock.ErrBusy) {
		if !push {
			return nil, err
		}
		return nil, errors.New(i18n.T(c.Language, "backup.busy", LockWait))
	}
	if err != nil {
		return nil, err
	}
	defer unlock()
	dir := c.SharedDir()
	if err := ownRepo(&config.Space{Name: SharedStatus, Memory: dir}); err != nil {
		return nil, fmt.Errorf("the shared notes (%s) are not a git repository of their own, so they were not kept in step: run `augmented-brain backup setup --shared <url of a private repository>` again", dir)
	}
	if err := ensureLines(dir, sharedRepoFiles); err != nil {
		return nil, err
	}
	if push {
		refreshCopy(c.Dir)
	}
	t := sharedTree(c, url)
	t.fetchLimit = fetchLimit
	res := &Result{}
	if err := t.commit(host, res); err != nil {
		return nil, err
	}
	if err := t.catchUp(); err != nil {
		return res, err
	}
	if err := t.settleShared(host); err != nil {
		return res, err
	}
	if !push {
		return res, nil
	}
	if _, err := git(dir, "push", "-q", "-u", "origin", "HEAD:main"); err != nil {
		return res, err
	}
	return res, nil
}

// settleShared finishes a merge of the shared notes: the profile and the names of the
// secrets go back to their files, and the index, which is generated, is rebuilt and
// committed when the merge left it out of date.
func (t *tree) settleShared(host string) error {
	unlock, err := lockNotes(t.cfgDir)
	if err != nil {
		return err
	}
	defer unlock()
	if err := copyFromShared(t.cfgDir, t.dir); err != nil {
		return err
	}
	m, _, err := t.load()
	if err != nil {
		return nil // no shared notes to index
	}
	if _, err := m.WriteIndex(t.lang); err != nil {
		return err
	}
	if _, err := git(t.dir, "add", "-A"); err != nil {
		return err
	}
	if !staged(t.dir) {
		return nil
	}
	msg := fmt.Sprintf("backup %s %s", host, time.Now().Format("2006-01-02 15:04"))
	_, err = git(t.dir, append(ident, "commit", "-q", "-m", msg)...)
	return err
}

// copyToShared copies to the repository's MetaDir each of sharedFiles that changed on
// this computer since it was last copied either way. One that did not change is left
// as the repository has it: it may hold what another computer wrote, or what the person
// chose by hand after a collision. A profile nobody filled in and an empty list of
// secrets are never copied: a new computer that joins must not blank the others'.
//
// With keepProfile (a computer that is not the primary one), the profile is not copied:
// holdBack made a proposal of it.
func copyToShared(cfgDir, dir string, keepProfile bool) error {
	meta := filepath.Join(dir, MetaDir)
	if err := os.MkdirAll(meta, 0o700); err != nil {
		return err
	}
	sums := readSums(dir)
	for _, name := range sharedFiles {
		if keepProfile && name == brain.ProfileFile {
			continue
		}
		data, err := os.ReadFile(filepath.Join(cfgDir, name))
		if err != nil || blank(cfgDir, name) {
			continue
		}
		if sums[name] == sum(data) {
			continue
		}
		if err := paths.WriteAtomic(filepath.Join(meta, name), data, 0o600); err != nil {
			return err
		}
		sums[name] = sum(data)
	}
	return writeSums(dir, sums)
}

// copyFromShared writes each of sharedFiles the repository holds to its file on this
// computer, when they differ.
func copyFromShared(cfgDir, dir string) error {
	sums := readSums(dir)
	for _, name := range sharedFiles {
		data, err := os.ReadFile(filepath.Join(dir, MetaDir, name))
		if err != nil {
			continue
		}
		// git on Windows may check the file out with CRLF.
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		here, err := os.ReadFile(filepath.Join(cfgDir, name))
		if err != nil || !bytes.Equal(here, data) {
			if err := paths.WriteAtomic(filepath.Join(cfgDir, name), data, 0o600); err != nil {
				return err
			}
		}
		sums[name] = sum(data)
	}
	return writeSums(dir, sums)
}

// blank reports whether the file name of the configuration folder holds nothing of the
// person's yet.
func blank(cfgDir, name string) bool {
	switch name {
	case brain.ProfileFile:
		return brain.ProfileEmpty(cfgDir)
	case config.SecretsFile:
		return len(brain.SecretList(cfgDir)) == 0
	case secretcopy.File:
		data, _ := os.ReadFile(filepath.Join(cfgDir, name))
		return len(secretcopy.Parse(data)) == 0
	}
	return false
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func readSums(dir string) map[string]string {
	sums := map[string]string{}
	if data, err := os.ReadFile(filepath.Join(dir, ".git", sumsFile)); err == nil {
		_ = json.Unmarshal(data, &sums)
	}
	return sums
}

func writeSums(dir string, sums map[string]string) error {
	data, err := json.Marshal(sums)
	if err != nil {
		return err
	}
	return paths.WriteAtomic(filepath.Join(dir, ".git", sumsFile), data, 0o600)
}
