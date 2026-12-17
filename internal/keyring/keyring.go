// Package keyring says whether a secret is in the system keychain of this computer,
// never what it holds, except for the encrypted copy of the values (values.go, and only
// there). It asks the keychain's own command: secret-tool on Linux (the
// Secret Service, attributes service and name), security on macOS (a generic password,
// service and account). Whatever the command prints is thrown away unread.
//
// On Linux it also says whether the keychain is locked. A computer without a desktop
// starts with it locked: nobody typed the password at a login screen. A locked
// keychain answers a lookup exactly as a secret that is not there (secret-tool ends
// with 1 and says nothing), so before calling a secret missing it reads the default
// collection's Locked property over D-Bus, which never asks for the password.
package keyring

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/runlimit"
)

// State is what can be said of one secret here.
type State int

const (
	Unknown State = iota // no keychain command here, or it did not answer
	Present
	Missing
	Locked // the keychain is locked: whether the secret is there cannot be known
)

// Has asks whether the keychain holds service/name.
func Has(service, name string) State {
	var cmd *exec.Cmd
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
		if _, err := exec.LookPath("secret-tool"); err != nil {
			return Unknown
		}
		cmd = runlimit.Command(ctx, "secret-tool", "lookup", "service", service, "name", name)
	case "darwin":
		// Without -w, security prints the item's attributes, not the password.
		cmd = runlimit.Command(ctx, "security", "find-generic-password", "-s", service, "-a", name)
	default:
		return Unknown
	}
	// The error output is read only to tell "not there" from "could not ask": it never
	// holds the secret (without -w, security prints no password; lookup's output, the
	// value, goes nowhere).
	var stderr strings.Builder
	cmd.Stdout, cmd.Stderr = io.Discard, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return Unknown
	}
	st := classify(runtime.GOOS, err, stderr.String())
	if st == Missing && runtime.GOOS != "darwin" && Check() == KeychainLocked {
		return Locked
	}
	return st
}

// notFoundMac is the exit code of `security` for an item that is not in the keychain
// (errSecItemNotFound). Others mean it could not look: a locked keychain, no access.
const notFoundMac = 44

// classify reads how the keychain's command ended. secret-tool ends with 1 both when
// the secret is not there (saying nothing) and when it cannot reach the keychain (no
// D-Bus session, no Secret Service: it says why), so only a silent 1 is "missing".
// Taking that error for "missing" told a person to store again a secret they had.
func classify(goos string, err error, stderr string) State {
	if err == nil {
		return Present
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return Unknown
	}
	switch goos {
	case "darwin":
		if exit.ExitCode() == notFoundMac {
			return Missing
		}
	default:
		if exit.ExitCode() == 1 && strings.TrimSpace(stderr) == "" {
			return Missing
		}
	}
	return Unknown
}

// HowToRead is how a command reads the secret service/name from this computer's
// keychain, to put inside $(…) so its value goes straight to the program that needs it,
// or "" where it is not known.
func HowToRead(service, name string) string {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
		return "secret-tool lookup service " + service + " name " + name
	case "darwin":
		return "security find-generic-password -s " + service + " -a " + name + " -w"
	}
	return ""
}

// HowToStore is the command that stores the secret service/name in this computer's
// keychain, asking for its value (never written in the command), or "" where it is not
// known.
func HowToStore(service, name string) string {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
		return "secret-tool store --label=" + service + "/" + name + " service " + service + " name " + name
	case "darwin":
		return "security add-generic-password -s " + service + " -a " + name + " -w"
	}
	return ""
}

// Keychain is what can be said of the keychain itself.
type Keychain int

const (
	KeychainUnknown Keychain = iota // not Linux, no D-Bus, no Secret Service, or no answer
	KeychainOpen
	KeychainLocked
	KeychainNone // a Secret Service without a default collection: no keychain made yet
)

// secretsPath is the default collection, whatever its name ("login" for gnome-keyring).
const secretsPath = "/org/freedesktop/secrets/aliases/default"

// ask runs a program with a limit and gives what it printed. A variable, for tests.
var ask = func(name string, arg ...string) (string, string, error) {
	if _, err := exec.LookPath(name); err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := runlimit.Command(ctx, name, arg...)
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", "", ctx.Err()
	}
	return out.String(), errOut.String(), err
}

// Check says whether this computer's keychain is open, locked or not made yet, by
// reading the Locked property of the Secret Service's default collection: with busctl,
// or gdbus where there is no busctl. Reading it never asks for the password. Only
// Linux and the BSDs have a Secret Service; elsewhere it is KeychainUnknown.
func Check() Keychain {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
	default:
		return KeychainUnknown
	}
	out, errOut, err := ask("busctl", "--user", "get-property", "org.freedesktop.secrets", secretsPath,
		"org.freedesktop.Secret.Collection", "Locked")
	if errors.Is(err, exec.ErrNotFound) {
		out, errOut, err = ask("gdbus", "call", "--session", "--dest", "org.freedesktop.secrets", "--object-path", secretsPath,
			"--method", "org.freedesktop.DBus.Properties.Get", "org.freedesktop.Secret.Collection", "Locked")
	}
	return readLocked(out, errOut, err)
}

// CheckAsked is Check for when the person asked (the keychain command, doctor, the
// panel's health check): on macOS it also tells an open login keychain from a locked
// one, by asking `security show-keychain-info` for the default keychain. Open, it
// answers at once; locked, it waits for the password in a window of macOS (measured on
// the macOS runners: no answer in 15 s), so it is called locked when it does not answer
// in its 2 s. That window is why hooks never call it: a locked Mac would show one on
// every message.
func CheckAsked() Keychain {
	if runtime.GOOS != "darwin" {
		return Check()
	}
	_, errOut, err := ask("security", "show-keychain-info")
	return readMacInfo(errOut, err)
}

// readMacInfo reads how `security show-keychain-info` ended.
func readMacInfo(errOut string, err error) Keychain {
	switch {
	case err == nil:
		return KeychainOpen
	case errors.Is(err, context.DeadlineExceeded),
		strings.Contains(errOut, "User interaction is not allowed"):
		return KeychainLocked
	case strings.Contains(errOut, "could not be found") || strings.Contains(errOut, "No default keychain"):
		return KeychainNone
	}
	return KeychainUnknown
}

// settle is how long CheckSettled gives a keychain that was just given its password,
// and how often it looks meanwhile. Variables, for tests.
var (
	settle      = 3 * time.Second
	settleEvery = 250 * time.Millisecond
	sleep       = time.Sleep
)

// CheckSettled is Check for right after the password was typed: gnome-keyring-daemon
// --unlock --replace ends before the new daemon has opened the keychain (measured on
// gnome-keyring 50: still locked right after, open a second later), so a locked
// keychain is looked at again for a few seconds before it is called locked.
func CheckSettled() Keychain {
	st := CheckAsked()
	if runtime.GOOS == "darwin" {
		return st // security unlock-keychain ends once the keychain is open: nothing to wait for
	}
	for waited := time.Duration(0); st == KeychainLocked && waited < settle; waited += settleEvery {
		sleep(settleEvery)
		st = Check()
	}
	return st
}

// readLocked reads busctl's answer ("b true") or gdbus's ("(<true>,)").
func readLocked(out, errOut string, err error) Keychain {
	if err != nil {
		// gnome-keyring says so when it has no default collection yet.
		if strings.Contains(errOut, "Object does not exist") || strings.Contains(errOut, "NoSuchObject") {
			return KeychainNone
		}
		return KeychainUnknown
	}
	switch strings.TrimSpace(out) {
	case "b true", "(<true>,)":
		return KeychainLocked
	case "b false", "(<false>,)":
		return KeychainOpen
	}
	return KeychainUnknown
}

// HowToUnlock is a line of shell that asks for the keychain's password without showing
// it and opens the keychain, for a computer without a desktop, in lang; or "" where it
// is not known: only gnome-keyring opens this way. The password goes to
// gnome-keyring-daemon's standard input, never to augmented brain nor to a command line.
// gnome-keyring-daemon ends with 0 also when the password is wrong, so the line ends
// with `augmented-brain keychain`, which says whether the keychain opened.
func HowToUnlock(lang string) string {
	switch runtime.GOOS {
	case "darwin":
	case "linux", "freebsd", "openbsd":
		if _, err := exec.LookPath("gnome-keyring-daemon"); err != nil {
			return ""
		}
	default:
		return ""
	}
	return i18n.T(lang, unlockKey())
}

// LockedError says the keychain is locked and how to open it, in the language of
// whoever reads it (i18n.Message).
func LockedError() error {
	if HowToUnlock("en") == "" {
		return i18n.Errorf("keyring.err.locked.other")
	}
	return i18n.Errorf("keyring.err.locked", i18n.Word(unlockKey()))
}

// unlockKey is the message that holds this system's unlock line (HowToUnlock).
func unlockKey() string {
	if runtime.GOOS == "darwin" {
		return "keyring.unlock.cmd.mac"
	}
	return "keyring.unlock.cmd"
}

// IsLocked says whether err is LockedError's.
func IsLocked(err error) bool {
	var e *i18n.Error
	return errors.As(err, &e) && (e.Key == "keyring.err.locked" || e.Key == "keyring.err.locked.other")
}
