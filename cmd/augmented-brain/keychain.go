package main

import (
	"fmt"
	"io"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/keyring"
)

// checkKeychain is how keychain reads the keychain's state. A variable, for tests.
var checkKeychain = keyring.CheckSettled

// cmdKeychain says whether this computer's keychain is open, and how to open it when it
// is not. The line that opens it ends with this command: gnome-keyring-daemon ends with
// 0 also when the password is wrong, so without it a person who typed a wrong password
// believes the keychain open (it happened on 16-dec-2026, and the secrets were lost).
// It never reads a secret, nor the password. Exit 0 when it is open, 1 when it is not,
// 2 when it cannot be known here.
func cmdKeychain(out, _ io.Writer) int {
	lang := userLanguage()
	line := keyring.HowToUnlock(lang)
	switch checkKeychain() {
	case keyring.KeychainOpen:
		fmt.Fprintln(out, i18n.T(lang, "keychain.open"))
		return 0
	case keyring.KeychainLocked:
		fmt.Fprintln(out, i18n.T(lang, "keychain.locked"))
		if line != "" {
			fmt.Fprintln(out, i18n.T(lang, "keychain.locked.how", line))
		} else {
			fmt.Fprintln(out, i18n.T(lang, "doctor.keychain.locked.other"))
		}
		return 1
	case keyring.KeychainNone:
		fmt.Fprintln(out, i18n.T(lang, "doctor.keychain.none"))
		if line != "" {
			fmt.Fprintln(out, i18n.T(lang, "doctor.keychain.none.fix", line))
		}
		return 1
	}
	fmt.Fprintln(out, i18n.T(lang, "keychain.unknown"))
	return 2
}
