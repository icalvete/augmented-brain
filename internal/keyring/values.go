package keyring

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/runlimit"
)

// The rest of this package never reads what a secret holds. These two functions do,
// for one purpose only: the encrypted copy of the secrets' values (package secretcopy),
// so that a keychain lost or made again does not lose them (it happened on
// 16-dec-2026). A value passes through the program's memory and the standard input or
// output of the keychain's own command: never a command line (ps shows it), a file in
// clear, a log, or the assistant.

// ErrNotThere is Read's answer for a secret the keychain does not hold.
var ErrNotThere = errors.New("the keychain does not hold this secret")

// valueLimit is how long reading or storing one value may take: a locked macOS keychain
// waits for a password window that nobody may answer.
const valueLimit = 5 * time.Second

// run runs the keychain's command with stdin, giving its standard output and error. A
// variable, for tests.
var run = func(stdin []byte, name string, arg ...string) ([]byte, string, error) {
	if _, err := exec.LookPath(name); err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), valueLimit)
	defer cancel()
	cmd := runlimit.Command(ctx, name, arg...)
	var out bytes.Buffer
	var errOut strings.Builder
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(stdin), &out, &errOut
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, errOut.String(), ctx.Err()
	}
	return out.Bytes(), errOut.String(), err
}

// Read gives the value of service/name. ErrNotThere when the keychain does not hold it;
// LockedError when the keychain is locked; another error when it cannot be asked.
func Read(service, name string) ([]byte, error) {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
		out, errOut, err := run(nil, "secret-tool", "lookup", "service", service, "name", name)
		if err == nil {
			return out, nil // secret-tool writes the value as stored, nothing added
		}
		if classify(runtime.GOOS, err, errOut) == Missing {
			if Check() == KeychainLocked {
				return nil, LockedError()
			}
			return nil, ErrNotThere
		}
		return nil, fmt.Errorf("secret-tool lookup %s/%s: %w", service, name, err)
	case "darwin":
		out, errOut, err := run(nil, "security", "find-generic-password", "-s", service, "-a", name, "-w")
		if err == nil {
			return bytes.TrimSuffix(out, []byte("\n")), nil // security adds a line end
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, LockedError()
		}
		if classify(runtime.GOOS, err, errOut) == Missing {
			return nil, ErrNotThere
		}
		return nil, fmt.Errorf("security find-generic-password %s/%s: %w", service, name, err)
	}
	return nil, errors.ErrUnsupported
}

// Store puts value in the keychain as service/name, replacing what it held. On Linux
// secret-tool reads it from its standard input; on macOS it goes, in hexadecimal, in a
// command written to the standard input of `security -i`, so no command line holds it.
func Store(service, name, label string, value []byte) error {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
		_, errOut, err := run(value, "secret-tool", "store", "--label="+label, "service", service, "name", name)
		if err != nil {
			return fmt.Errorf("secret-tool store %s/%s: %w %s", service, name, err, strings.TrimSpace(errOut))
		}
		return nil
	case "darwin":
		// Service and name are plain words (brain.ParseSecretName): no quoting needed.
		line := fmt.Sprintf("add-generic-password -U -s %s -a %s -X %s\n", service, name, hex.EncodeToString(value))
		_, errOut, err := run([]byte(line), "security", "-i")
		if err != nil || strings.Contains(errOut, "security:") {
			return fmt.Errorf("security add-generic-password %s/%s: %v %s", service, name, err, strings.TrimSpace(errOut))
		}
		return nil
	}
	return errors.ErrUnsupported
}

// Remove takes service/name out of the keychain. Taking out one that is not there is
// not an error.
func Remove(service, name string) error {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd":
		_, _, err := run(nil, "secret-tool", "clear", "service", service, "name", name)
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return err
		}
		return nil
	case "darwin":
		_, errOut, err := run(nil, "security", "delete-generic-password", "-s", service, "-a", name)
		if err != nil && classify(runtime.GOOS, err, errOut) != Missing {
			return fmt.Errorf("security delete-generic-password %s/%s: %w", service, name, err)
		}
		return nil
	}
	return errors.ErrUnsupported
}
