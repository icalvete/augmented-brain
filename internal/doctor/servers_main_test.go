package doctor

import (
	"github.com/icalvete/augmented-brain/internal/testenv"
	"os"
	"testing"

	"github.com/icalvete/augmented-brain/internal/hostmem"
	"github.com/icalvete/augmented-brain/internal/keyring"
	"github.com/icalvete/augmented-brain/internal/leftovers"
	"github.com/icalvete/augmented-brain/internal/state"
)

// The Claude sessions open on the machine that runs the tests (and their memory) are not theirs.
func TestMain(m *testing.M) {
	testenv.CleanGit()
	state.ScanProc = false
	hostmem.Local = nil
	askClaude = false
	askCodex = false
	elevated = func() bool { return false }
	gsudoMode = func() (string, error) { return "", os.ErrNotExist }
	localLeftovers = func() (leftovers.Env, bool) { return leftovers.Env{}, false }
	systemKeychain = func() keyring.Keychain { return keyring.KeychainOpen } // not this computer's
	os.Exit(m.Run())
}
