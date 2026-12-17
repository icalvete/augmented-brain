package secretcopy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/keyring"
)

// fakeKeychain stands in for the system keychain in one test.
func fakeKeychain(t *testing.T, held map[string]string, locked *bool) {
	t.Helper()
	oldR, oldS, oldD, oldK := readSecret, storeSecret, dropSecret, keychainNow
	t.Cleanup(func() { readSecret, storeSecret, dropSecret, keychainNow = oldR, oldS, oldD, oldK })
	keychainNow = func() keyring.Keychain {
		if locked != nil && *locked {
			return keyring.KeychainLocked
		}
		return keyring.KeychainOpen
	}
	readSecret = func(service, name string) ([]byte, error) {
		if locked != nil && *locked {
			return nil, keyring.LockedError()
		}
		v, ok := held[service+"/"+name]
		if !ok {
			return nil, keyring.ErrNotThere
		}
		return []byte(v), nil
	}
	storeSecret = func(service, name, _ string, value []byte) error {
		held[service+"/"+name] = string(value)
		return nil
	}
	dropSecret = func(service, name string) error {
		delete(held, service+"/"+name)
		return nil
	}
}

func listOf(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString("secrets = [\n")
	for _, n := range names {
		b.WriteString("  \"" + n + ": made-up\",\n")
	}
	b.WriteString("]\n")
	if err := os.WriteFile(filepath.Join(dir, "secrets.toml"), []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The whole story of 16-dec-2026, the right way: the copy is on, the keychain is lost,
// a new one gets every secret back with the passphrase.
func TestRefreshThenRecover(t *testing.T) {
	cfg := listOf(t, "telegram/bot", "aws/key", "gone/one")
	held := map[string]string{"telegram/bot": "123:made-up", "aws/key": "made-up-key"}
	fakeKeychain(t, held, nil)
	if _, err := Refresh(cfg, false, t0); !errors.Is(err, ErrOff) {
		t.Fatalf("off: %v", err)
	}
	if err := On([]byte("made-up phrase")); err != nil {
		t.Fatal(err)
	}
	st, err := Refresh(cfg, false, t0)
	if err != nil || st.Copied != 2 || len(st.NotThere) != 1 || st.NotThere[0] != "gone/one" {
		t.Fatalf("state %+v, %v", st, err)
	}
	if last, ok := LastState(cfg); !ok || !last.Done.Equal(t0) {
		t.Errorf("last state %+v", last)
	}
	// The keychain is lost, passphrase included.
	for k := range held {
		delete(held, k)
	}
	held["aws/key"] = "a newer key, typed by hand"
	if _, err := Recover(cfg, []byte("wrong")); !errors.Is(err, ErrPassphrase) {
		t.Fatalf("wrong passphrase: %v", err)
	}
	r, err := Recover(cfg, []byte("made-up phrase"))
	if err != nil || len(r.Stored) != 1 || r.Stored[0] != "telegram/bot" || len(r.Already) != 1 {
		t.Fatalf("recovered %+v, %v", r, err)
	}
	if held["telegram/bot"] != "123:made-up" || held["aws/key"] != "a newer key, typed by hand" {
		t.Errorf("keychain now %v", held)
	}
}

// With the keychain locked the copy is left as it was.
func TestRefreshLockedLeavesCopy(t *testing.T) {
	cfg := listOf(t, "a/b")
	locked := false
	held := map[string]string{"a/b": "1"}
	fakeKeychain(t, held, &locked)
	_ = On([]byte("p"))
	if _, err := Refresh(cfg, false, t0); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(cfg, File))
	locked = true
	if _, err := Refresh(cfg, false, t0); !keyring.IsLocked(err) {
		t.Fatalf("locked: %v", err)
	}
	if after, _ := os.ReadFile(filepath.Join(cfg, File)); string(before) != string(after) {
		t.Error("the copy changed with the keychain locked")
	}
}

// Off takes the passphrase out; the copy's file stays.
func TestOff(t *testing.T) {
	cfg := listOf(t, "a/b")
	held := map[string]string{"a/b": "1"}
	fakeKeychain(t, held, nil)
	_ = On([]byte("p"))
	_, _ = Refresh(cfg, false, t0)
	if err := Off(); err != nil {
		t.Fatal(err)
	}
	if _, err := Passphrase(); !errors.Is(err, ErrOff) {
		t.Errorf("still on: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg, File)); err != nil {
		t.Errorf("the copy was removed: %v", err)
	}
}
