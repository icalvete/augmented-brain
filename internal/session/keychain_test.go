package session

import (
	"github.com/icalvete/augmented-brain/internal/testenv"
	"os"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/keyring"
)

// TestMain keeps the tests away from this computer's keychain: it is open unless a test
// says otherwise.
func TestMain(m *testing.M) {
	testenv.CleanGit()
	keychainState = func() keyring.Keychain { return keyring.KeychainOpen }
	os.Exit(m.Run())
}

// A locked keychain is said at the head of every session, task sessions too, with the
// line that opens it in the person's language; an open one says nothing.
func TestContextKeychainLocked(t *testing.T) {
	c, s := space(t, "es")
	if strings.Contains(Context(c, s), "keychain is locked") {
		t.Error("an open keychain should say nothing")
	}
	keychainState = func() keyring.Keychain { return keyring.KeychainLocked }
	t.Cleanup(func() { keychainState = func() keyring.Keychain { return keyring.KeychainOpen } })
	want := []string{"this computer's keychain is locked", "Never say a secret is missing while it is locked"}
	if line := keyring.HowToUnlock("es"); line != "" {
		want = append(want, line, "Contraseña del llavero")
	}
	for name, got := range map[string]string{"Context": Context(c, s), "AllParts": strings.Join(AllParts(c, s, "", ""), "\n"), "task": strings.Join(AllParts(c, s, "", "task-x"), "\n")} {
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s lacks %q", name, w)
			}
		}
	}
}
