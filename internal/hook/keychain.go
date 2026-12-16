package hook

import (
	"strings"

	"github.com/icalvete/augmented-brain/internal/session"
)

// KeychainLocked is what a running session must hear while the keychain is locked, or
// "" (session.KeychainLockedNow). A variable, for tests: the keychain of the computer
// running them is not theirs.
var KeychainLocked = session.KeychainLockedNow

// secretReaders are the commands that read a secret from the keychain. After one, a
// locked keychain is the likely reason it found nothing.
var secretReaders = []string{"secret-tool", "security find-generic-password", "security find-internet-password"}

// readsSecret says whether a shell command reads the keychain.
func readsSecret(command string) bool {
	for _, r := range secretReaders {
		if strings.Contains(command, r) {
			return true
		}
	}
	return false
}

// keychainAfterBash is what the assistant hears after a shell command that read the
// keychain, when the keychain is locked: the command found nothing because of it, not
// because the secret is missing. Only a Bash call that reads a secret looks, so other
// commands pay nothing.
func keychainAfterBash(i input, cfgDir string) string {
	command, _ := i.ToolInput["command"].(string)
	if i.ToolName != "Bash" || !readsSecret(command) {
		return ""
	}
	c, _, err := load(cfgDir, i.Cwd)
	if err != nil || quiet(cfgDir, c, i.Cwd) {
		return ""
	}
	return KeychainLocked(c.Language)
}

// joinNonEmpty joins the texts that are not empty with a blank line.
func joinNonEmpty(texts ...string) string {
	var out []string
	for _, t := range texts {
		if t != "" {
			out = append(out, t)
		}
	}
	return strings.Join(out, "\n\n")
}
