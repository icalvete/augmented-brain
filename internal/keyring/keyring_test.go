package keyring

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/i18n"
)

// TestMain doubles as a program that ends with the exit code in AB_TEST_EXIT, to make
// real exit errors on every system.
func TestMain(m *testing.M) {
	if code := os.Getenv("AB_TEST_EXIT"); code != "" {
		n, _ := strconv.Atoi(code)
		os.Exit(n)
	}
	os.Exit(m.Run())
}

func exitWith(t *testing.T, code int) error {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "AB_TEST_EXIT="+strconv.Itoa(code))
	err := cmd.Run()
	if err == nil {
		t.Fatal("no exit error")
	}
	return err
}

// Only a silent 1 from secret-tool, or 44 from security, is "missing": an error while
// asking (no D-Bus session, a locked keychain) is "unknown", never "store it again".
func TestClassify(t *testing.T) {
	one, two, nf := exitWith(t, 1), exitWith(t, 2), exitWith(t, notFoundMac)
	cases := []struct {
		name   string
		goos   string
		err    error
		stderr string
		want   State
	}{
		{"there", "linux", nil, "", Present},
		{"not there", "linux", one, "", Missing},
		{"no D-Bus", "linux", one, `secret-tool: Failed to execute child process "dbus-launch" (No such file or directory)`, Unknown},
		{"other failure", "linux", two, "", Unknown},
		{"could not start", "linux", errors.New("exec: not found"), "", Unknown},
		{"mac there", "darwin", nil, "", Present},
		{"mac not there", "darwin", nf, "security: SecKeychainSearchCopyNext: The specified item could not be found in the keychain.", Missing},
		{"mac locked", "darwin", exitWith(t, 36), "User interaction is not allowed.", Unknown},
		{"mac 1", "darwin", one, "", Unknown},
	}
	for _, c := range cases {
		if got := classify(c.goos, c.err, c.stderr); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// What busctl and gdbus answered when asked for Locked, measured with gnome-keyring 50
// on 5 and 8 December 2026: open, locked after a restart, and before any keychain was made.
func TestReadLocked(t *testing.T) {
	one := exitWith(t, 1)
	cases := []struct {
		name, out, errOut string
		err               error
		want              Keychain
	}{
		{"busctl open", "b false\n", "", nil, KeychainOpen},
		{"busctl locked", "b true\n", "", nil, KeychainLocked},
		{"gdbus open", "(<false>,)\n", "", nil, KeychainOpen},
		{"gdbus locked", "(<true>,)\n", "", nil, KeychainLocked},
		{"none yet", "", "Failed to get property Locked on interface org.freedesktop.Secret.Collection: Object does not exist at path “/org/freedesktop/secrets/collection/login”", one, KeychainNone},
		{"no service", "", "Failed to get property Locked: The name org.freedesktop.secrets was not provided by any .service files", one, KeychainUnknown},
		{"no bus", "", "", errors.New("exec: not found"), KeychainUnknown},
		{"odd answer", "s \"x\"", "", nil, KeychainUnknown},
	}
	for _, c := range cases {
		if got := readLocked(c.out, c.errOut, c.err); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// Without busctl, Check asks gdbus.
func TestCheckFallsBackToGdbus(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the Secret Service is Linux's")
	}
	old := ask
	t.Cleanup(func() { ask = old })
	var asked []string
	ask = func(name string, _ ...string) (string, string, error) {
		asked = append(asked, name)
		if name == "busctl" {
			return "", "", &exec.Error{Name: name, Err: exec.ErrNotFound}
		}
		return "(<true>,)\n", "", nil
	}
	if got := Check(); got != KeychainLocked {
		t.Errorf("Check() = %v, want locked", got)
	}
	if strings.Join(asked, ",") != "busctl,gdbus" {
		t.Errorf("asked %v", asked)
	}
}

// The line that opens the keychain never holds the password, and hands it to
// gnome-keyring-daemon on its standard input.
func TestHowToUnlock(t *testing.T) {
	line := HowToUnlock("en")
	if runtime.GOOS == "darwin" {
		// macOS's own command asks for the password; the line then says how it stands.
		if line != "security unlock-keychain; augmented-brain keychain" {
			t.Errorf("macOS: %q", line)
		}
		return
	}
	if line == "" {
		t.Skip("no gnome-keyring-daemon here")
	}
	for _, want := range []string{"stty -echo", "read -r p", `printf %s "$p" | gnome-keyring-daemon --unlock`, "unset p"} {
		if !strings.Contains(line, want) {
			t.Errorf("%q lacks %q", line, want)
		}
	}
}

// The error carries the same line, in each language.
func TestLockedError(t *testing.T) {
	err := LockedError()
	for _, l := range []string{"en", "es"} {
		msg := i18n.Message(l, err)
		if line := HowToUnlock(l); line != "" && !strings.HasSuffix(msg, line) {
			t.Errorf("%s: %q does not end with %q", l, msg, line)
		}
	}
}

// Right after the password, the keychain is looked at again for a while: gnome-keyring
// opens it a moment after --unlock --replace ends. A wrong password leaves it locked
// at the end of the wait, and an open one is not waited on.
func TestCheckSettled(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux has a Secret Service to wait on")
	}
	oldAsk, oldSleep := ask, sleep
	t.Cleanup(func() { ask, sleep = oldAsk, oldSleep })
	var slept time.Duration
	sleep = func(d time.Duration) { slept += d }
	answers := func(locked int) {
		calls := 0
		ask = func(string, ...string) (string, string, error) {
			calls++
			if calls <= locked {
				return "b true\n", "", nil
			}
			return "b false\n", "", nil
		}
	}
	answers(0)
	if st := CheckSettled(); st != KeychainOpen || slept != 0 {
		t.Errorf("open: %v after %v", st, slept)
	}
	answers(3)
	if st := CheckSettled(); st != KeychainOpen {
		t.Errorf("opening a moment later: %v", st)
	}
	slept = 0
	answers(1000)
	if st := CheckSettled(); st != KeychainLocked || slept < settle {
		t.Errorf("wrong password: %v after %v", st, slept)
	}
}

// How macOS's show-keychain-info ends, read as the keychain's state: it answers at once
// when the keychain is open, and waits for a password window when it is locked.
func TestReadMacInfo(t *testing.T) {
	cases := []struct {
		name   string
		errOut string
		err    error
		want   Keychain
	}{
		{"open", "", nil, KeychainOpen},
		{"waits for the password", "", context.DeadlineExceeded, KeychainLocked},
		{"no window can be shown", "security: SecKeychainCopySettings: User interaction is not allowed.", exitWith(t, 36), KeychainLocked},
		{"no keychain", "security: SecKeychainCopyDefault: A default keychain could not be found.", exitWith(t, 1), KeychainNone},
		{"anything else", "something odd", exitWith(t, 1), KeychainUnknown},
	}
	for _, c := range cases {
		if got := readMacInfo(c.errOut, c.err); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
