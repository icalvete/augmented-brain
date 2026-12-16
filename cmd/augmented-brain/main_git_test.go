package main

import (
	"os"
	"testing"

	"github.com/icalvete/augmented-brain/internal/telegramprog"
	"github.com/icalvete/augmented-brain/internal/testenv"
)

// Some tests make throwaway git repositories: without this, run from git's pre-push
// hook they would make them inside the real one.
func TestMain(m *testing.M) {
	testenv.CleanGit()
	underClaude = func() bool { return false }           // the tests may run inside a Claude session
	setTelegramTimer = func(string) error { return nil } // never the real systemd or launchd
	unsetTelegramTimer = func() (bool, error) { return false, nil }
	setDispatchTimer = func(string, int) error { return nil }
	unsetDispatchTimer = func() (bool, error) { return false, nil }
	dispatchTimerOn = func() bool { return false }
	dispatchClaude = func() (string, error) { return "", os.ErrNotExist } // never a real Claude
	telegramprog.SessionSaved = func() bool { return false }              // never the real keychain
	os.Exit(m.Run())
}
