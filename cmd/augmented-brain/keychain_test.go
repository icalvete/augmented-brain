package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/keyring"
)

// keychain says the keychain's state in the person's language, with the line that opens
// it when it is locked, and its exit code tells the line that runs it whether the
// password was right.
func TestKeychainCommand(t *testing.T) {
	t.Setenv("AB_CONFIG_DIR", t.TempDir())
	t.Setenv("LANG", "es_ES.UTF-8")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	old := checkKeychain
	t.Cleanup(func() { checkKeychain = old })
	cases := []struct {
		state keyring.Keychain
		code  int
		want  string
	}{
		{keyring.KeychainOpen, 0, "está abierto"},
		{keyring.KeychainLocked, 1, "no era la buena"},
		{keyring.KeychainNone, 1, "aún no está creado"},
		{keyring.KeychainUnknown, 2, "no se puede saber"},
	}
	for _, c := range cases {
		checkKeychain = func() keyring.Keychain { return c.state }
		var out bytes.Buffer
		if code := cmdKeychain(&out, &bytes.Buffer{}); code != c.code {
			t.Errorf("state %v: exit %d, want %d", c.state, code, c.code)
		}
		if !strings.Contains(out.String(), c.want) {
			t.Errorf("state %v: %q lacks %q", c.state, out.String(), c.want)
		}
		if line := keyring.HowToUnlock("es"); c.state == keyring.KeychainLocked && line != "" && !strings.Contains(out.String(), line) {
			t.Errorf("locked, without the line that opens it: %q", out.String())
		}
	}
}
