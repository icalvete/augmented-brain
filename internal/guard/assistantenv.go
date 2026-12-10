package guard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
)

// CLAUDECODE is how augmented brain knows that the assistant runs it: `panel` and
// `panel remote` then never print the panel's address, which is for the user alone.
// A command that removes or changes the variable (env -u CLAUDECODE, unset, CLAUDECODE=,
// env -i before augmented-brain) would get the address printed where the assistant
// reads it, and with it the page that accepts the guard's lists. So it is denied,
// inside the spaces and outside them: it protects the guard's own files.
//
// Like the panel's rules, a speed bump, not a wall (a script written in line can still
// start a program without the variable). The program also looks for a claude process
// among its parents, and the wall is that the remote panel accepts the lists only from
// a device the user authorized.

// assistantVar is a change of the variable, read on the line without quotes or
// backslashes: an assignment (CLAUDECODE=, export, $env:CLAUDECODE=, environ[…]=),
// unset or env -u, or a script's call that removes or sets it (os.environ.pop,
// del os.environ[…], delete process.env…, os.unsetenv, Remove-Item Env:…). Reading it
// ($CLAUDECODE, grep CLAUDECODE) is fine.
var assistantVar = regexp.MustCompile(`(?i)` +
	`(^|[^${a-z0-9_])CLAUDECODE\]?\s*=($|[^=])` + // CLAUDECODE= x, environ[CLAUDECODE]=, $env:CLAUDECODE=
	`|\bunset\b[^;&|\n]*\bCLAUDECODE` +
	`|(^|\s)-[a-z]*u\s*CLAUDECODE|--unset[=\s]+CLAUDECODE` +
	`|\b(pop|del|delete|unsetenv|setenv|putenv|remove-item|clear)\b[^;\n]{0,40}CLAUDECODE`)

// assistantEnv reports whether a command line removes or changes CLAUDECODE, or runs
// augmented-brain with an emptied environment.
func assistantEnv(line string) bool {
	flat := strings.NewReplacer(`"`, "", "'", "", `\`, "").Replace(line) // CLAUDE""CODE is CLAUDECODE
	if assistantVar.MatchString(flat) {
		return true
	}
	if !strings.Contains(flat, "augmented-brain") {
		return false
	}
	for _, c := range parse(line) {
		if emptiesEnv(c.words) {
			return true
		}
	}
	return false
}

// emptiesEnv reports whether words run env with an empty environment: env -i, env -,
// env --ignore-environment, or -i among other short options (env -iu X).
func emptiesEnv(words []string) bool {
	i := slices.IndexFunc(words, func(w string) bool { return base(w) == "env" })
	if i < 0 {
		return false
	}
	for _, a := range words[i+1:] {
		switch {
		case a == "-" || a == "--ignore-environment":
			return true
		case strings.HasPrefix(a, "--"):
		case strings.HasPrefix(a, "-"):
			if strings.ContainsRune(a[1:], 'i') {
				return true
			}
		default:
			if !strings.Contains(a, "=") { // the program env runs: its options end here
				return false
			}
		}
	}
	return false
}

// assistantEnvDeny is the answer to such a command.
func (p Policy) assistantEnvDeny() Decision {
	return Decision{Deny, i18n.T(p.Lang, "guard.claudecode")}
}
