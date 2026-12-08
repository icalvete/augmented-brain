package doctor

import (
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/keyring"
)

// The keychain's line: open is fine, locked is a warning with how to open it, not made
// yet is news, and where it cannot be known nothing is said.
func TestKeychainCheck(t *testing.T) {
	state := func(k keyring.Keychain) Env { return Env{Keychain: func() keyring.Keychain { return k }} }
	if c := keychainCheck(state(keyring.KeychainOpen), "en"); len(c) != 1 || c[0].Status != OK {
		t.Errorf("open: %+v", c)
	}
	c := keychainCheck(state(keyring.KeychainLocked), "es")
	if len(c) != 1 || c[0].Status != Warning || !strings.Contains(c[0].What, "cerrado") || !strings.Contains(c[0].Fix, "Ábrelo") {
		t.Errorf("locked: %+v", c)
	}
	if line := keyring.HowToUnlock("es"); line != "" && !strings.Contains(c[0].Fix, line) {
		t.Errorf("locked lacks the line that opens it: %+v", c)
	}
	if c := keychainCheck(state(keyring.KeychainNone), "en"); len(c) != 1 || c[0].Status != Info {
		t.Errorf("none: %+v", c)
	}
	if c := keychainCheck(state(keyring.KeychainUnknown), "en"); c != nil {
		t.Errorf("unknown: %+v", c)
	}
}
