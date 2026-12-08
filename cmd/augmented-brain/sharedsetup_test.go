package main

import (
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/config"
)

// backup setup --shared without an address takes the repository found or made on
// GitHub; with one, that one, as before.
func TestBackupSetupSharedWithoutAddress(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	_, cfg := home(t)
	t.Setenv("PATH", filepath.Dir(git)) // git, which the setup runs; still no claude
	useFakeAccount(t, &fakeAccount{loggedIn: true})
	old := sharedRepo
	t.Cleanup(func() { sharedRepo = old })
	sharedRepo = func(backup.Runner, backup.LoginStarter) (string, bool, error) {
		return "https://github.com/lucia/augmented-brain-shared.git", true, nil
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"backup", "setup", "--shared"}, nil, &out, &errOut); code != 0 {
		t.Fatalf("%d\n%s%s", code, out.String(), errOut.String())
	}
	if s, _ := config.LoadShared(cfg); s.Backup != "https://github.com/lucia/augmented-brain-shared.git" || !strings.Contains(out.String(), "augmented-brain-shared") {
		t.Errorf("shared.toml %+v\n%s", s, out.String())
	}
	// Found: another computer keeps them; this one does not become the primary.
	oldMake := makePrimary
	t.Cleanup(func() { makePrimary = oldMake })
	made := 0
	makePrimary = func(*config.Config, string) (config.Primary, bool, error) {
		made++
		return config.Primary{}, false, nil
	}
	out.Reset()
	if code := run([]string{"backup", "setup", "--shared"}, nil, &out, &errOut); code != 0 || made != 0 {
		t.Errorf("found: %d, made primary %d times", code, made)
	}
	// Made here: the first computer becomes the primary one, and a failure only says so.
	sharedRepo = func(backup.Runner, backup.LoginStarter) (string, bool, error) {
		return "https://github.com/lucia/augmented-brain-shared.git", false, nil
	}
	out.Reset()
	if code := run([]string{"backup", "setup", "--shared"}, nil, &out, &errOut); code != 0 || made != 1 || !strings.Contains(out.String(), "computer primary") || strings.Contains(out.String(), "offline") {
		t.Errorf("made: %d, made primary %d times\n%s", code, made, out.String())
	}
	makePrimary = func(*config.Config, string) (config.Primary, bool, error) {
		return config.Primary{}, false, errors.New("offline")
	}
	out.Reset()
	if code := run([]string{"backup", "setup", "--shared"}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "(offline)") {
		t.Errorf("made, offline: %d\n%s", code, out.String())
	}
	sharedRepo = func(backup.Runner, backup.LoginStarter) (string, bool, error) {
		return "", false, &backup.ErrNoGitHub{Steps: "sign in to GitHub first"}
	}
	errOut.Reset()
	if code := run([]string{"backup", "setup", "--shared"}, nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "gh") {
		t.Errorf("no GitHub: %d %q", code, errOut.String())
	}
	errOut.Reset()
	if code := run([]string{"backup", "setup"}, nil, &out, &errOut); code != 2 {
		t.Errorf("a space's setup without an address: %d", code)
	}
}
