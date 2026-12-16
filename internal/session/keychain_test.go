package session

import (
	"github.com/icalvete/augmented-brain/internal/testenv"
	"os"
	"runtime"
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
	want := []string{"this computer's keychain is locked", "Never say a secret is missing", "never make a new keychain while it is locked"}
	if line := keyring.HowToUnlock("es"); line != "" {
		want = append(want, line)
		if runtime.GOOS != "darwin" {
			want = append(want, "Contraseña del llavero")
		}
	}
	for name, got := range map[string]string{"Context": Context(c, s), "AllParts": strings.Join(AllParts(c, s, "", ""), "\n"), "task": strings.Join(AllParts(c, s, "", "task-x"), "\n")} {
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s lacks %q", name, w)
			}
		}
	}
}

// A session already running hears of a keychain found locked, with the line that opens
// it, to tell the user now; an open keychain, or one whose state cannot be known, says
// nothing.
func TestKeychainLockedNow(t *testing.T) {
	t.Cleanup(func() { keychainState = func() keyring.Keychain { return keyring.KeychainOpen } })
	for _, st := range []keyring.Keychain{keyring.KeychainOpen, keyring.KeychainUnknown, keyring.KeychainNone} {
		keychainState = func() keyring.Keychain { return st }
		if got := KeychainLockedNow("es"); got != "" {
			t.Errorf("state %v: want nothing, got %q", st, got)
		}
	}
	keychainState = func() keyring.Keychain { return keyring.KeychainLocked }
	got := KeychainLockedNow("es")
	want := []string{"keychain is locked now", "PushNotification", "never make a new keychain"}
	if line := keyring.HowToUnlock("es"); line != "" {
		want = append(want, line, "augmented-brain keychain")
	}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("lacks %q:\n%s", w, got)
		}
	}
}
