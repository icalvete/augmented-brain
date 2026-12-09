package guard

import (
	"slices"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
)

// PowerShell is read here in a small part only: pipelines of the cmdlets that read,
// listed in pwshReaders, with words, quoted text and parameters as their arguments. The
// guard does not run PowerShell's own parser: that would start powershell on every
// command, which the hook has no time for, and it does not exist on Linux, macOS or in
// CI. So everything outside that small part is denied, not guessed: a subexpression
// $( ), a script block { }, a .NET call [IO.File]::Delete, a variable, a redirection,
// the call operators & and ., the escape character `, and any cmdlet not in the list.
// What is denied may be done in Bash, where every rule applies.

// pwshReaders are the cmdlets that only read, lower-cased; the list is closed on
// purpose, not every Get-*: Get-Secret, Get-Credential or Get-Clipboard are Get-* too.
// ForEach-Object is left out: with a member name (ForEach-Object Delete) it calls a
// method of each object.
var pwshReaders = []string{
	"get-childitem", "get-item", "get-itemproperty", "get-content", "get-location",
	"get-date", "get-command", "get-help", "get-process", "get-service", "get-ciminstance",
	"get-psdrive", "get-volume", "get-disk", "get-netipaddress", "get-netadapter",
	"get-hotfix", "get-computerinfo", "get-winevent", "get-acl", "get-filehash",
	"get-host", "get-culture", "get-uiculture", "get-timezone", "get-module", "get-alias",
	"get-member", "get-unique",
	"test-path", "resolve-path", "split-path", "join-path",
	"select-object", "where-object", "sort-object", "measure-object", "group-object",
	"select-string", "format-table", "format-list", "format-wide", "out-string",
	"convertto-json", "convertto-csv", "write-output", "write-host",
}

// pwshAliases are PowerShell's own aliases of those cmdlets (the ones it defines on
// Windows; ls, cat and ps are aliases there, programs elsewhere). Only those Windows
// PowerShell 5.1 defines as well: a word it does not define (gcim, measured on a
// Windows 11 in the rehearsal) names whatever program on the PATH is called so.
var pwshAliases = map[string]string{
	"ls": "get-childitem", "dir": "get-childitem", "gci": "get-childitem",
	"gi": "get-item", "gp": "get-itemproperty",
	"cat": "get-content", "type": "get-content", "gc": "get-content",
	"pwd": "get-location", "gl": "get-location",
	"gcm": "get-command", "help": "get-help",
	"ps": "get-process", "gps": "get-process", "gsv": "get-service",
	"gdr": "get-psdrive", "gmo": "get-module", "gal": "get-alias",
	"gm": "get-member", "gu": "get-unique",
	"rvpa":   "resolve-path",
	"select": "select-object", "where": "where-object", "?": "where-object",
	"sort": "sort-object", "measure": "measure-object", "group": "group-object",
	"sls": "select-string", "ft": "format-table", "fl": "format-list", "fw": "format-wide",
	"echo": "write-output", "write": "write-output",
}

// pwshRemote are the parameters that make a reader act on another machine or as
// another user. PowerShell takes any unique beginning of a parameter's name (-Comp),
// so a parameter that begins one of these is denied too; cn is an alias.
var pwshRemote = []string{"computername", "cimsession", "session", "pssession", "credential"}

// pwshProviders are the drives that are not files and hold what must not be read:
// the environment (where secrets often are), the session's variables and functions.
var pwshProviders = []string{"env:", "variable:", "function:"}

// pwshWord is one word of a command: its text with the quotes taken out, whether it
// began outside quotes, and whether it is a parameter (-Name, its dash not quoted).
type pwshWord struct {
	text        string
	bare, param bool
}

// PowerShellCommand checks a command for Claude Code's PowerShell tool.
func (p Policy) PowerShellCommand(line string) Decision {
	if p.Outside {
		return allow // a general rule: not outside the spaces
	}
	return p.pwsh(line)
}

// pwsh checks a line of PowerShell: allowed when every command in it is a reader
// written in the small part the guard reads, denied otherwise.
func (p Policy) pwsh(line string) Decision {
	if what := FindSecret(line); what != "" {
		return Decision{Deny, i18n.T(p.Lang, "guard.secret.command", p.secret(what))}
	}
	if p.panelAccess(line) {
		return p.panelDeny()
	}
	if len(line) > maxCommand {
		return Decision{Ask, i18n.T(p.Lang, "guard.toolong", len(line)>>10)}
	}
	cmds, bad := parsePwsh(line)
	if bad != "" {
		return Decision{Deny, i18n.T(p.Lang, "guard.powershell.syntax", bad)}
	}
	d := allow
	for _, c := range cmds {
		if d = worse(d, p.pwshCommand(c)); d.Verdict == Deny {
			return d
		}
	}
	return d
}

// pwshCommand checks one command of a pipeline: its name and its arguments.
func (p Policy) pwshCommand(words []pwshWord) Decision {
	name := strings.ToLower(words[0].text)
	if real, ok := pwshAliases[name]; ok {
		name = real
	}
	if words[0].bare && (name == "gsudo" || name == "sudo") {
		return p.pwshElevate(words)
	}
	if words[0].bare && (name == "start-process" || name == "start" || name == "saps") &&
		slices.ContainsFunc(words[1:], func(w pwshWord) bool { return strings.EqualFold(w.text, "runas") }) {
		return Decision{Deny, i18n.T(p.Lang, "guard.root.runas", "Start-Process -Verb RunAs")}
	}
	// A quoted first word is a value, not a command; one with a dash, a parameter.
	if !words[0].bare || words[0].param || !slices.Contains(pwshReaders, name) {
		return Decision{Deny, i18n.T(p.Lang, "guard.powershell.cmdlet", words[0].text)}
	}
	for _, w := range words[1:] {
		if w.param {
			param, _, _ := strings.Cut(strings.ToLower(strings.TrimLeft(w.text, "-")), ":")
			if param == "" {
				continue // -- ends the parameters
			}
			if param == "cn" || slices.ContainsFunc(pwshRemote, func(r string) bool { return strings.HasPrefix(r, param) }) {
				return Decision{Deny, i18n.T(p.Lang, "guard.powershell.remote", w.text)}
			}
			if _, value, ok := strings.Cut(w.text, ":"); ok {
				if d := p.pwshValue(value); d.Verdict != Allow {
					return d
				}
			}
			continue
		}
		if d := p.pwshValue(w.text); d.Verdict != Allow {
			return d
		}
	}
	return allow
}

// pwshValue checks a value a reader is given, which may be a path: not a drive that
// is not files, not a provider named in full (Environment::Path), and not the
// panel's token.
func (p Policy) pwshValue(v string) Decision {
	for _, part := range strings.Split(v, ",") { // -Path a,b is two paths
		low := strings.ToLower(strings.TrimSpace(part))
		if strings.Contains(low, "::") || slices.ContainsFunc(pwshProviders, func(pr string) bool { return strings.HasPrefix(low, pr) }) {
			return Decision{Deny, i18n.T(p.Lang, "guard.powershell.provider", part)}
		}
		if d := p.ReadFile(part); d.Verdict != Allow {
			return d
		}
	}
	return allow
}

// pwshQuotes are the characters PowerShell takes as quotes besides ' and ", and
// pwshDashes those it takes as the dash of a parameter: a word with any of them is not
// read as the guard would read it, so they are denied wherever they are.
const (
	pwshQuotes = "‘’‚‛“”„"
	pwshDashes = "–—―"
)

// parsePwsh splits a line of PowerShell into its commands (separated by |, ; or a new
// line), each a list of words. bad is what it found that it does not read, "" if
// nothing.
func parsePwsh(line string) (cmds [][]pwshWord, bad string) {
	var cur []pwshWord // the command being read
	var word strings.Builder
	inWord, bare := false, false // a word is being read; it began outside quotes
	afterPipe := false           // the last thing ended was a pipe: a new line continues it
	endWord := func() {
		if inWord {
			text := word.String()
			// -Path:'env:' is a parameter too: what decides is the bare dash.
			cur = append(cur, pwshWord{text: text, bare: bare, param: bare && strings.HasPrefix(text, "-") && len(text) > 1})
		}
		word.Reset()
		inWord, bare = false, false
	}
	endCommand := func(pipe bool) string {
		endWord()
		if len(cur) == 0 {
			if pipe || afterPipe {
				return "|"
			}
			return ""
		}
		cmds = append(cmds, cur)
		cur = nil
		afterPipe = pipe
		return ""
	}
	rs := []rune(line)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case strings.ContainsRune(pwshQuotes+pwshDashes, r):
			return nil, string(r)
		case r == '\'':
			// literal text; '' is one quote
			inWord = true
			for i++; ; i++ {
				if i >= len(rs) {
					return nil, "'"
				}
				if strings.ContainsRune(pwshQuotes, rs[i]) {
					return nil, string(rs[i])
				}
				if rs[i] == '\'' {
					if i+1 < len(rs) && rs[i+1] == '\'' {
						word.WriteRune('\'')
						i++
						continue
					}
					break
				}
				word.WriteRune(rs[i])
			}
		case r == '"':
			// text PowerShell expands: read only when it has nothing to expand
			inWord = true
			for i++; ; i++ {
				if i >= len(rs) {
					return nil, `"`
				}
				c := rs[i]
				if c == '$' || c == '`' || strings.ContainsRune(pwshQuotes, c) {
					return nil, string(c)
				}
				if c == '"' {
					if i+1 < len(rs) && rs[i+1] == '"' {
						word.WriteRune('"')
						i++
						continue
					}
					break
				}
				word.WriteRune(c)
			}
		case r == ' ' || r == '\t':
			endWord()
		case r == '\r':
			endWord()
		case r == '\n':
			if afterPipe && len(cur) == 0 && !inWord {
				continue // a pipeline goes on in the next line
			}
			endCommand(false) // never empty after a pipe: that went on above
		case r == ';':
			if b := endCommand(false); b != "" {
				return nil, b
			}
		case r == '|':
			if i+1 < len(rs) && rs[i+1] == '|' {
				return nil, "||"
			}
			if b := endCommand(true); b != "" {
				return nil, b
			}
		case r == '#' && !inWord:
			// a comment, to the end of the line
			for i+1 < len(rs) && rs[i+1] != '\n' {
				i++
			}
		case strings.ContainsRune("$@(){}[]&<>`", r):
			return nil, string(r)
		case r == subst:
			return nil, "$(" // what Bash made of a substitution in the line it ran
		case r > 0x7e || r < 0x20:
			return nil, string(r) // other spaces and signs PowerShell may read its own way
		default:
			if !inWord && r == '-' && i+2 < len(rs) && rs[i+1] == '-' && rs[i+2] == '%' {
				return nil, "--%"
			}
			if !inWord {
				bare = true
			}
			inWord = true
			word.WriteRune(r)
		}
	}
	if afterPipe && len(cur) == 0 && !inWord {
		return nil, "|"
	}
	endCommand(false)
	return cmds, ""
}
