package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/secretcopy"
)

// fakeCopy stands in for the keychain behind secrets copy and secrets restore: held is
// the keychain, and the passphrase is kept apart.
func fakeCopy(t *testing.T, held map[string]string) *[]byte {
	t.Helper()
	var pass []byte
	oldP, oldOn, oldOff, oldR, oldRec := copyPassphrase, copyOn, copyOff, copyRefresh, copyRecover
	t.Cleanup(func() { copyPassphrase, copyOn, copyOff, copyRefresh, copyRecover = oldP, oldOn, oldOff, oldR, oldRec })
	copyPassphrase = func() ([]byte, error) {
		if pass == nil {
			return nil, secretcopy.ErrOff
		}
		return pass, nil
	}
	copyOn = func(p []byte) error { pass = p; return nil }
	copyOff = func() error { pass = nil; return nil }
	seen := map[string]int64{}
	copyRefresh = func(cfgDir string, mine bool, now time.Time) (secretcopy.State, error) {
		if pass == nil {
			return secretcopy.State{}, secretcopy.ErrOff
		}
		values := map[string][]byte{}
		for k, v := range held {
			values[k] = []byte(v)
		}
		_, differ, err := secretcopy.Update(filepath.Join(cfgDir, secretcopy.File), secretcopy.NewKeys(pass), values, seen, mine, now)
		return secretcopy.State{Done: now, Copied: len(values), Differ: differ}, err
	}
	copyRecover = func(cfgDir string, p []byte) (secretcopy.Recovered, error) {
		data, _ := os.ReadFile(filepath.Join(cfgDir, secretcopy.File))
		open, closed := secretcopy.NewKeys(p).Newest(secretcopy.Parse(data))
		r := secretcopy.Recovered{Closed: closed}
		if len(open) == 0 {
			return r, secretcopy.ErrPassphrase
		}
		for k, l := range open {
			if _, ok := held[k]; ok {
				r.Already = append(r.Already, k)
				continue
			}
			held[k] = string(l.Value())
			r.Stored = append(r.Stored, k)
		}
		return r, nil
	}
	return &pass
}

func secretsRun(t *testing.T, input string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := cmdSecrets(args, strings.NewReader(input), &out, &errOut)
	return code, out.String(), errOut.String()
}

// The story of a lost keychain, the right way: the copy is turned on, the keychain is
// lost, and secrets restore puts every secret back with the passphrase.
func TestSecretsCopyAndRestore(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the copy works on Linux and macOS")
	}
	_, cfg := home(t)
	if err := brain.SaveSecretList(cfg, []string{"mail/smtp: sending mail", "git/token: pushing"}); err != nil {
		t.Fatal(err)
	}
	held := map[string]string{"mail/smtp": "made-up-1"}
	fakeCopy(t, held)
	const phrase = "a made-up phrase of words"

	if code, out, _ := secretsRun(t, "", "copy"); code != 0 || !strings.Contains(out, "copy on") {
		t.Fatalf("status when off: %d %q", code, out)
	}
	if code, _, errOut := secretsRun(t, "short\nshort\n", "copy", "on"); code != 1 || !strings.Contains(errOut, "12") {
		t.Fatalf("a short passphrase: %d %q", code, errOut)
	}
	if code, _, errOut := secretsRun(t, phrase+"\nanother one entirely\n", "copy", "on"); code != 1 || errOut == "" {
		t.Fatalf("two different passphrases: %d %q", code, errOut)
	}
	code, out, errOut := secretsRun(t, phrase+"\n"+phrase+"\n", "copy", "on")
	if code != 0 || !strings.Contains(out, "1") {
		t.Fatalf("on: %d %q %q", code, out, errOut)
	}
	data, _ := os.ReadFile(filepath.Join(cfg, secretcopy.File))
	if bytes.Contains(data, []byte("made-up-1")) || !bytes.Contains(data, []byte("v1 mail/smtp ")) {
		t.Fatalf("the copy: %s", data)
	}
	if _, out, _ := secretsRun(t, "", "copy"); !strings.Contains(out, "git/token") {
		t.Errorf("status does not name the secret the copy lacks: %q", out)
	}

	// The keychain is lost: a new one, with nothing in it.
	for k := range held {
		delete(held, k)
	}
	if code, _, errOut := secretsRun(t, "a wrong phrase entirely\n", "restore"); code != 1 || errOut == "" {
		t.Fatalf("a wrong passphrase: %d %q", code, errOut)
	}
	held["mail/smtp"] = "kept-as-is"
	code, out, _ = secretsRun(t, phrase+"\n", "restore")
	if code != 0 || held["mail/smtp"] != "kept-as-is" {
		t.Fatalf("restore wrote over a secret the keychain held: %d %q", code, out)
	}

	// Another computer, with another passphrase, is refused.
	if code, _, _ := secretsRun(t, "", "copy", "off"); code != 0 {
		t.Fatal("off")
	}
	if code, _, errOut := secretsRun(t, "a different passphrase\na different passphrase\n", "copy", "on"); code != 1 || errOut == "" {
		t.Fatalf("a passphrase that does not open the copy there: %d %q", code, errOut)
	}
}

// restore names secrets restore when the backup brought an encrypted copy.
func TestRestorePointsToSecretsRestore(t *testing.T) {
	dir := t.TempDir()
	if err := brain.SaveSecretList(dir, []string{"mail/smtp: sending mail"}); err != nil {
		t.Fatal(err)
	}
	k := secretcopy.NewKeys([]byte("p"))
	if _, _, err := secretcopy.Update(filepath.Join(dir, secretcopy.File), k, map[string][]byte{"mail/smtp": []byte("v")}, map[string]int64{}, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	missingSecretsWith(t, dir, &out)
	if !strings.Contains(out.String(), "augmented-brain secrets restore") {
		t.Errorf("restore does not say how to bring the values back: %q", out.String())
	}
}

// missingSecretsWith runs missingSecrets as if the keychain lacked every secret.
func missingSecretsWith(t *testing.T, dir string, out *bytes.Buffer) {
	t.Helper()
	bin := t.TempDir()
	var name, body string
	switch runtime.GOOS {
	case "linux":
		name, body = "secret-tool", "exit 1"
	case "darwin":
		name, body = "security", "exit 44"
	default:
		t.Skip("a keychain command to fake: Linux and macOS")
	}
	if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "busctl"), []byte("#!/bin/sh\necho 'b false'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	missingSecrets("en", dir, out)
}
