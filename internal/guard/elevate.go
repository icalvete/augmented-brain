package guard

import (
	"slices"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
)

// Becoming the administrator on Windows. There is one way the guard reads, gsudo (and
// Windows' own sudo, read as sudo is): like sudo, it is root, denied unless the
// machine has a root exception in force, and then the user is asked; and the command
// it runs is checked too. Every other way is denied, with a reason that points to
// gsudo: runas, Start-Process -Verb RunAs. So are gsudo's ways to stay elevated after
// the command (its credentials cache, an elevated shell left open) and to go further
// than the administrator (SYSTEM, TrustedInstaller): with them, what runs later
// would be elevated without the guard seeing it.
//
// Each elevation shows Windows' UAC prompt on the machine's own screen: it cannot be
// accepted from a remote session, so the administrator is for when the user is there.

// gsudoReading are gsudo's words that only read or forget: its state, help and
// version, and emptying its cache.
var gsudoReading = []string{"status", "-h", "--help", "-?", "/?", "-v", "--version", "-k", "--reset-timestamp"}

// gsudoStays are gsudo's options and commands that leave something elevated after the
// command, or go past the administrator, or run what the guard does not read.
var gsudoStays = []string{
	"cache", "config", "!!", // the cache, its settings, the last command again
	"-s", "--system", "--ti", "-i", "--integrity", // SYSTEM, TrustedInstaller, an integrity level
	"-d", "--direct", // run through cmd
	"--keepshell", "--keepwindow", // an elevated shell left open
}

// gsudoTakesValue are gsudo's options followed by a value.
var gsudoTakesValue = []string{"-u", "--user", "--chdir"}

// gsudo checks a gsudo command line from Bash: args are its arguments.
func (p Policy) gsudo(c call) Decision {
	if p.outside {
		return allow // a general rule
	}
	rest, d, done := p.gsudoOptions(c.args)
	if done {
		return d
	}
	d = p.root(i18n.T(p.Lang, "guard.root.admin", c.name, p.rootReason()))
	if d.Verdict == Deny {
		return d
	}
	// gsudo runs it in the shell it was called from: in Bash, as a line of its own.
	d = worse(d, p.nested(rest, c.stdin, c.env, c.depth))
	return worse(d, p.inner(strings.Join(rest, " "), c.env, c.depth))
}

// gsudoOptions reads gsudo's options. done says the answer is d; otherwise rest is
// the command it runs as the administrator.
func (p Policy) gsudoOptions(args []string) (rest []string, d Decision, done bool) {
	if len(args) == 0 {
		return nil, Decision{Deny, i18n.T(p.Lang, "guard.root.gsudo", "gsudo")}, true // an elevated shell
	}
	first := strings.ToLower(args[0])
	if slices.Contains(gsudoReading, first) || first == "cache" && len(args) > 1 && strings.EqualFold(args[1], "off") {
		return nil, allow, true
	}
	i := 0
	for ; i < len(args); i++ {
		a := strings.ToLower(args[i])
		opt, _, _ := strings.Cut(a, "=")
		if slices.Contains(gsudoStays, opt) {
			return nil, Decision{Deny, i18n.T(p.Lang, "guard.root.gsudo", args[i])}, true
		}
		if !strings.HasPrefix(a, "-") {
			break
		}
		if a == "--" {
			i++
			break
		}
		if slices.Contains(gsudoTakesValue, a) {
			i++
		}
	}
	if i >= len(args) {
		return nil, Decision{Deny, i18n.T(p.Lang, "guard.root.gsudo", "gsudo")}, true
	}
	return args[i:], Decision{}, false
}

// runas is denied whatever it runs: its command is one line for cmd, which the guard
// does not read, and whether its user is an administrator cannot be told.
func (p Policy) runas(c call) Decision {
	if p.outside {
		return allow // a general rule
	}
	return Decision{Deny, i18n.T(p.Lang, "guard.root.runas", c.name)}
}

// windowsAdmin are Windows programs that, given some words, change the machine as the
// administrator does: those words make them root. A task that runs with the highest
// privileges (schtasks /RL HIGHEST), a service (sc create, config, delete), a key of
// the machine's registry (reg add HKLM…).
func (p Policy) windowsAdmin(c call) Decision {
	lower := make([]string, len(c.args))
	for i, a := range c.args {
		lower[i] = strings.ToLower(a)
	}
	admin := false
	switch c.name {
	case "schtasks":
		for i, a := range lower {
			if (a == "/rl" || a == "-rl") && i+1 < len(lower) && lower[i+1] == "highest" || a == "/ru" && i+1 < len(lower) && slices.Contains([]string{"system", "nt authority\\system"}, lower[i+1]) {
				admin = true
			}
		}
	case "sc":
		admin = len(lower) > 0 && slices.Contains([]string{"create", "config", "delete", "failure", "sdset", "privs"}, lower[0])
		if len(lower) > 1 && strings.HasPrefix(lower[0], `\`) { // sc \\server config … (\server once Bash has read it)
			admin = slices.Contains([]string{"create", "config", "delete", "failure", "sdset", "privs"}, lower[1])
		}
	case "reg":
		if len(lower) > 1 && slices.Contains([]string{"add", "delete", "import", "restore", "load", "unload", "copy"}, lower[0]) {
			// Anywhere in the key: \\host\HKLM\… is another machine's, and Bash takes the
			// backslashes out of a key not quoted.
			key := lower[1]
			admin = slices.ContainsFunc([]string{"hklm", "hkey_local_machine", "hku", "hkey_users", "hkcr", "hkey_classes_root"},
				func(root string) bool { return strings.Contains(key, root) })
		}
		if len(lower) > 0 && slices.Contains([]string{"import", "restore", "load"}, lower[0]) {
			admin = true // what it writes is in the file, or a hive of its own
		}
	}
	if !admin {
		return allow
	}
	return p.root(i18n.T(p.Lang, "guard.root.windows", c.name+" "+strings.Join(c.args[:min(len(c.args), 2)], " "), p.rootReason()))
}

// pwshElevate checks gsudo or sudo in a line of PowerShell: as from Bash, and the
// command it runs is read as PowerShell, since gsudo runs it in the shell it was
// called from.
func (p Policy) pwshElevate(words []pwshWord) Decision {
	args := make([]string, len(words)-1)
	for i, w := range words[1:] {
		args[i] = w.text
	}
	rest, d, done := p.gsudoOptions(args)
	if done {
		return d
	}
	d = p.root(i18n.T(p.Lang, "guard.root.admin", words[0].text, p.rootReason()))
	if d.Verdict == Deny {
		return d
	}
	inner := words[len(words)-len(rest):]
	return worse(d, p.pwshCommand(inner))
}
