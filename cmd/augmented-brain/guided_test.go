package main

import (
	"bytes"
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/setup"
)

// fakeAccount stands in for gh and the backups for one test: logged in or not, the
// backups found, and what restoring or joining one does (it makes the space, as a
// restore would). It records what was brought.
type fakeAccount struct {
	loggedIn bool
	login    *backup.Login
	copies   []backup.Found
	brought  []string
	shared   string
	fail     map[string]bool // backups whose restore fails
	gitSetUp bool
	primary  *config.Primary // the primary computer the shared notes already have
	lang     string          // the language of the backups' computer; en when empty
}

func useFakeAccount(t *testing.T, f *fakeAccount) {
	t.Helper()
	oldIn, oldGH, oldLogin, oldFind, oldRestore, oldShared, oldPoll, oldGit := ghLoggedIn, backupGH, ghLogin, findCopies, restoreSpace, joinShared, loginPoll, ghSetupGit
	t.Cleanup(func() {
		ghLoggedIn, backupGH, ghLogin, findCopies, restoreSpace, joinShared, loginPoll, ghSetupGit = oldIn, oldGH, oldLogin, oldFind, oldRestore, oldShared, oldPoll, oldGit
	})
	ghSetupGit = func() error { f.gitSetUp = true; return nil }
	ghLoggedIn = func() bool { return f.loggedIn }
	backupGH = func() string { return "gh" }
	loginPoll = time.Millisecond
	ghLogin = func(string) (*backup.Login, error) {
		if f.login == nil {
			return nil, errors.New("no network")
		}
		f.loggedIn = true // accepted in the browser right away
		return f.login, nil
	}
	findCopies = func() ([]backup.Found, error) {
		if !f.gitSetUp {
			return nil, errors.New("git cannot use the GitHub login yet")
		}
		return f.copies, nil
	}
	restoreSpace = func(cfgDir, url string) (*config.Space, error) {
		if f.fail[url] {
			return nil, errors.New("could not read Username")
		}
		f.brought = append(f.brought, url)
		var name string
		for _, c := range f.copies {
			if c.URL == url {
				name = c.Space
			}
		}
		o := setup.Options{Space: name, Language: cmp.Or(f.lang, "en"), WorkFolder: "~/augmented-brain/" + name, Memory: "~/augmented-brain/" + name + "/notes"}
		var err error
		if _, serr := os.Stat(filepath.Join(cfgDir, config.FileName)); serr != nil {
			_, err = setup.InitSpaces(cfgDir, []setup.Options{o}, name)
		} else {
			_, err = setup.AddSpace(cfgDir, o)
		}
		if err != nil {
			return nil, err
		}
		c, err := config.Load(cfgDir)
		if err != nil {
			return nil, err
		}
		return c.Spaces[name], nil
	}
	joinShared = func(c *config.Config, url, computer string) error {
		f.shared = url
		if err := config.SaveShared(c.Dir, config.Shared{Backup: url}); err != nil {
			return err
		}
		if f.primary != nil {
			return config.SavePrimary(c.SharedDir(), *f.primary)
		}
		return nil
	}
}

func runGuided(t *testing.T, answers string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run([]string{"init", "--guided", "--language", "en", "--no-plugin"}, strings.NewReader(answers), &out, &errOut)
	return code, out.String(), errOut.String()
}

func twoComputers() []backup.Found {
	now := time.Now()
	return []backup.Found{
		{Repo: "lucia/augmented-brain-shared", URL: "https://github.com/lucia/augmented-brain-shared.git", Shared: true, Computer: "lucia-laptop", Last: now.Add(-time.Hour)},
		{Repo: "lucia/augmented-brain-personal", URL: "https://github.com/lucia/augmented-brain-personal.git", Space: "personal", Default: true, Computer: "lucia-laptop", Last: now.Add(-time.Hour)},
		{Repo: "lucia/augmented-brain-personal-desk", URL: "https://github.com/lucia/augmented-brain-personal-desk.git", Space: "personal", Default: true, Computer: "desk", Last: now.Add(-50 * time.Hour)},
		{Repo: "lucia/augmented-brain-work", URL: "https://github.com/lucia/augmented-brain-work.git", Space: "work", Computer: "lucia-laptop", Last: now.Add(-2 * time.Hour)},
		{Repo: "lucia/augmented-brain-club", URL: "https://github.com/lucia/augmented-brain-club.git", Space: "club", Computer: "desk", Last: now.Add(-3 * time.Hour)},
	}
}

// The first computer: the usual spaces, and the computer's name asked and kept.
func TestGuidedFirstComputer(t *testing.T) {
	_, cfg := emptyHome(t)
	useFakeAccount(t, &fakeAccount{})
	code, out, errOut := runGuided(t, "1\nlucia-box\n")
	if code != 0 {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	c, err := config.Load(cfg)
	if err != nil || !slices.Equal(c.SpaceNames(), []string{"personal", "work"}) || config.MachineName(cfg) != "lucia-box" {
		t.Errorf("config %v %v, name %q\n%s", c.SpaceNames(), err, config.MachineName(cfg), out)
	}
	if !strings.Contains(out, "Is this your first computer") {
		t.Errorf("no first question:\n%s", out)
	}
}

// Another computer: GitHub's sign-in started and waited on, a backup brought, a space
// made new, one left out, the shared notes joined, and a name that no backup has.
func TestGuidedAnotherComputer(t *testing.T) {
	_, cfg := emptyHome(t)
	folderFile := filepath.Join(t.TempDir(), "folder")
	t.Setenv("AB_FOLDER_FILE", folderFile)
	f := &fakeAccount{login: &backup.Login{Code: "ABCD-1234", URL: "https://github.com/login/device"}, copies: twoComputers()}
	useFakeAccount(t, f)
	// 2: another computer; name: Enter (suggested); personal: 2, the desk's backup;
	// work: 2, a new one (it has one backup); club: 3, not here.
	code, out, errOut := runGuided(t, "2\n\n2\n2\n3\n")
	if code != 0 {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"ABCD-1234", "github.com/login/device", "Signed in to GitHub",
		"Bring it here: augmented-brain-personal, last saved from lucia-laptop 1 h ago",
		"augmented-brain-personal-desk, last saved from desk 2 days ago", "Shared notes and profile brought",
		"None of your computers is the primary yet"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if !slices.Equal(f.brought, []string{"https://github.com/lucia/augmented-brain-personal-desk.git"}) || f.shared != "https://github.com/lucia/augmented-brain-shared.git" {
		t.Errorf("brought %v, shared %q", f.brought, f.shared)
	}
	c, err := config.Load(cfg)
	if err != nil || !slices.Equal(c.SpaceNames(), []string{"personal", "work"}) {
		t.Fatalf("spaces %v %v", c.SpaceNames(), err)
	}
	if name := config.MachineName(cfg); name == "" || name == "lucia-laptop" || name == "desk" {
		t.Errorf("computer's name %q", name)
	}
	if data, _ := os.ReadFile(folderFile); !strings.HasSuffix(strings.TrimSpace(string(data)), filepath.Join("augmented-brain", "personal")) {
		t.Errorf("folder for the installer: %q", data)
	}
}

// Backups from a computer in another language: this one speaks the language chosen
// here.
func TestGuidedKeepsTheLanguageChosen(t *testing.T) {
	_, cfg := emptyHome(t)
	useFakeAccount(t, &fakeAccount{loggedIn: true, copies: twoComputers(), lang: "es"})
	code, out, errOut := runGuided(t, "2\n\n1\n3\n3\n")
	if code != 0 {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	c, err := config.Load(cfg)
	if err != nil || c.Language != "en" {
		t.Errorf("language %q %v", c.Language, err)
	}
}

// Shared notes that have a primary computer already: no word about choosing one.
func TestGuidedJoinsAPrimary(t *testing.T) {
	emptyHome(t)
	t.Setenv("AB_FOLDER_FILE", filepath.Join(t.TempDir(), "folder"))
	f := &fakeAccount{login: &backup.Login{Code: "ABCD-1234", URL: "https://github.com/login/device"}, copies: twoComputers(),
		primary: &config.Primary{ID: strings.Repeat("ab", 16), Name: "desk"}}
	useFakeAccount(t, f)
	code, out, errOut := runGuided(t, "2\n\n2\n2\n3\n")
	if code != 0 {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "Shared notes and profile brought") || strings.Contains(out, "computer primary") {
		t.Errorf("out:\n%s", out)
	}
}

// A backup that cannot be brought is said, with the command to bring it later, and the
// others are still brought; with none brought, nothing is set up and the person is told.
func TestGuidedBringFails(t *testing.T) {
	_, cfg := emptyHome(t)
	t.Setenv("AB_FOLDER_FILE", filepath.Join(t.TempDir(), "folder"))
	f := &fakeAccount{loggedIn: true, copies: twoComputers(),
		fail: map[string]bool{"https://github.com/lucia/augmented-brain-personal.git": true}}
	useFakeAccount(t, f)
	// personal: 1 (fails); work: 1 (brought); club: 3.
	code, out, errOut := runGuided(t, "2\n\n1\n1\n3\n")
	if code != 0 {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "personal could not be brought") || !strings.Contains(errOut, "augmented-brain restore https://github.com/lucia/augmented-brain-personal.git") {
		t.Errorf("no word of the failure:\n%s", errOut)
	}
	if c, err := config.Load(cfg); err != nil || !slices.Equal(c.SpaceNames(), []string{"work"}) {
		t.Fatalf("spaces %v %v", c.SpaceNames(), err)
	}

	_, cfg = emptyHome(t)
	f.fail["https://github.com/lucia/augmented-brain-work.git"] = true
	code, out, errOut = runGuided(t, "2\n\n1\n1\n3\n")
	if code == 0 || !strings.Contains(out+errOut, "No backup could be brought") {
		t.Errorf("%d\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(cfg, config.MachineFile)); err == nil {
		t.Error("a computer set up with nothing brought")
	}
}

// The suggested name is free of the names other computers' backups go by.
func TestFreeName(t *testing.T) {
	taken := map[string]bool{"desk": true, "desk-2": true}
	if got := freeName("desk", taken); got != "desk-3" {
		t.Errorf("freeName = %q", got)
	}
	if got := freeName("lucia", taken); got != "lucia" {
		t.Errorf("free: %q", got)
	}
	long := strings.Repeat("a", 30)
	if got := freeName(long, map[string]bool{long: true}); got != strings.Repeat("a", 28)+"-2" || !config.ValidMachineName(got) {
		t.Errorf("long: %q", got)
	}
}

// No backups in the account, or no way to sign in: it goes on as a first computer.
func TestGuidedNothingToJoin(t *testing.T) {
	_, cfg := emptyHome(t)
	useFakeAccount(t, &fakeAccount{loggedIn: true})
	code, out, errOut := runGuided(t, "2\n\n")
	if code != 0 || !strings.Contains(out, "no augmented brain backup") {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	if c, err := config.Load(cfg); err != nil || len(c.Spaces) != 2 {
		t.Errorf("no backups: %v", err)
	}
	_, cfg = emptyHome(t)
	useFakeAccount(t, &fakeAccount{copies: twoComputers()}) // not signed in, no login
	if code, out, _ := runGuided(t, "2\n\n"); code != 0 || !strings.Contains(out, "could not start") {
		t.Errorf("no sign-in: %d\n%s", code, out)
	}
	if c, err := config.Load(cfg); err != nil || len(c.Spaces) != 2 {
		t.Errorf("no sign-in: %v", err)
	}
}

// Guided, but already set up: it refuses, and touches nothing.
func TestGuidedSetUpAlready(t *testing.T) {
	emptyHome(t)
	useFakeAccount(t, &fakeAccount{})
	if code, out, errOut := runGuided(t, "1\n\n"); code != 0 {
		t.Fatalf("%d\n%s%s", code, out, errOut)
	}
	if code, _, errOut := runGuided(t, "2\n"); code != 1 || !strings.Contains(errOut, "already a configuration") {
		t.Errorf("again: %d %q", code, errOut)
	}
}
