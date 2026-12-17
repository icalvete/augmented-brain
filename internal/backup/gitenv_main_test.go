package backup

import (
	"os"
	"testing"

	"github.com/icalvete/augmented-brain/internal/testenv"
)

// The tests here run git: see testenv.CleanGit.
func TestMain(m *testing.M) {
	testenv.CleanGit()
	refreshCopy = func(string) {} // never this computer's keychain
	os.Exit(m.Run())
}
