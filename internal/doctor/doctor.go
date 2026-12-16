// Package doctor checks that augmented brain is set up and says how to fix what is not.
package doctor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/confighistory"
	"github.com/icalvete/augmented-brain/internal/runlimit"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/claudecode"
	"github.com/icalvete/augmented-brain/internal/codex"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/hostmem"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/keyring"
	"github.com/icalvete/augmented-brain/internal/leftovers"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/reach"
	"github.com/icalvete/augmented-brain/internal/remote"
	"github.com/icalvete/augmented-brain/internal/replywait"
	"github.com/icalvete/augmented-brain/internal/session"
	"github.com/icalvete/augmented-brain/internal/state"
	"github.com/icalvete/augmented-brain/internal/tailnet"
	"github.com/icalvete/augmented-brain/internal/version"
)

// Status of one check.
type Status int

const (
	OK      Status = iota
	Info           // worth knowing, not a problem
	Warning        // works, but something is worth a look
	Failed         // must be fixed
)

// Check is one line of the report.
type Check struct {
	Status Status
	What   string // what was checked and what was found
	Fix    string // how to fix it; empty when OK
}

// Env is what the checks depend on, so tests can replace it.
type Env struct {
	ConfigDir string
	WorkDir   string
	LookPath  func(string) (string, error)
	// Plugin reports whether the Claude Code plugin is installed; nil means ask
	// Claude Code itself.
	Plugin func() (bool, error)
	// Lang is the language of the report when there is no configuration to say it.
	Lang string
	// Hook runs the PreToolUse hook as Claude Code does, with input on stdin, and returns
	// what it prints; nil means run the installed program.
	Hook func(input []byte) ([]byte, error)
	// ClaudeDir is Claude Code's folder (settings, projects); "" means its usual one.
	ClaudeDir string
	// Remote is the system remote access is read from; nil means the real one.
	Remote *remote.System
	// Tailnet is the Tailscale the remote panel uses; nil means the real one.
	Tailnet *tailnet.Tailnet
	// Leftovers is where to look for what Claude Code leaves behind; nil means this
	// computer's.
	Leftovers *leftovers.Env
	// ClaudeVersion returns what `claude --version` prints; nil means ask claude.
	ClaudeVersion func() (string, error)
	// Codex reports how augmented brain stands in Codex; nil means ask Codex itself, when
	// it is on the PATH.
	Codex func() codex.Status
	// Elevated says whether this program runs as the administrator; nil means ask
	// Windows (elsewhere, never).
	Elevated func() bool
	// GsudoCacheMode returns gsudo's CacheMode setting; nil means ask gsudo, on Windows.
	GsudoCacheMode func() (string, error)
	// Keychain says whether the system keychain is open; nil means ask it (Linux).
	Keychain func() keyring.Keychain
	// Budget is how long the checks that ask Claude Code or the system (the plugin,
	// remote access, worktrees, lingering sessions) may take in all; 0 means
	// DefaultBudget. Each call has its own limit too; this one keeps their sum short.
	Budget time.Duration

	until time.Time // when Budget runs out
}

// DefaultBudget is Env.Budget when it is not set.
const DefaultBudget = 60 * time.Second

// asking runs checks that ask Claude Code or the system, and stops waiting for them
// when the doctor's time is over: then it says what was left unchecked. A Claude Code
// stuck on a first-run screen used to leave doctor, update and the panel's Help page
// waiting for good (R-08 of the November 2026 review). What it stopped waiting for
// still ends within its own limit.
func asking(e Env, part string, checks func() []Check) []Check {
	left := time.Until(e.until)
	if e.until.IsZero() {
		left = DefaultBudget
	}
	done := make(chan []Check, 1)
	go func() { done <- checks() }()
	timer := time.NewTimer(max(left, 0))
	defer timer.Stop()
	select {
	case out := <-done:
		return out
	case <-timer.C:
		return []Check{{Warning, i18n.T(e.Lang, "doctor.noanswer", i18n.T(e.Lang, part)), i18n.T(e.Lang, "doctor.noanswer.fix")}}
	}
}

// Run returns every check, in the order they are shown. Later checks are skipped when
// an earlier one makes them meaningless (no configuration, no memory folder).
func Run(e Env) []Check {
	if e.LookPath == nil {
		e.LookPath = exec.LookPath
	}
	var out []Check
	add := func(s Status, what, fix string) { out = append(out, Check{s, what, fix}) }
	if e.Lang == "" {
		e.Lang = "en"
	}
	if e.Budget <= 0 {
		e.Budget = DefaultBudget
	}
	e.until = time.Now().Add(e.Budget)

	c, err := config.Load(e.ConfigDir)
	switch {
	case errors.Is(err, config.ErrNotFound):
		add(Failed, i18n.T(e.Lang, "doctor.noconfig", e.ConfigDir), i18n.T(e.Lang, "doctor.noconfig.fix"))
		return append(out, tools(e)...)
	case err != nil:
		add(Failed, err.Error(), i18n.T(e.Lang, "doctor.badconfig.fix"))
		return append(out, tools(e)...)
	}
	e.Lang = c.Language
	l := e.Lang
	add(OK, i18n.T(l, "doctor.config", filepath.Join(c.Dir, config.FileName)), "")

	profile := filepath.Join(c.Dir, "profile.md")
	if brain.ProfileEmpty(c.Dir) {
		add(Info, i18n.T(l, "doctor.blankprofile"), "")
	} else {
		add(OK, i18n.T(l, "doctor.profile", profile), "")
	}

	if s, isDefault := c.SpaceAt(e.WorkDir); s != nil && !isDefault {
		add(OK, i18n.T(l, "doctor.inspace", s.Name), "")
	} else if s != nil {
		add(Info, i18n.T(l, "doctor.default", s.Name), "")
	} else {
		var where []string
		for _, name := range c.SpaceNames() {
			if f := c.Spaces[name].WorkFolders; len(f) > 0 {
				where = append(where, name+" ("+paths.Tilde(f[0])+")")
			}
		}
		add(Info, i18n.T(l, "doctor.nospace", strings.Join(where, ", ")), "")
	}

	if names := c.SpaceNames(); len(names) > 1 && c.DefaultSpace == "" {
		add(Warning, i18n.T(l, "doctor.nodefault"), i18n.T(l, "doctor.nodefault.fix", names[0], filepath.Join(c.Dir, config.FileName)))
	}

	profiles, hosts := c.GuardLists()
	if _, err := os.Stat(filepath.Join(c.Dir, config.AskSafetyFile)); err == nil && len(profiles)+len(hosts) == 0 {
		// Restored from a backup, which never carries the lists: say so until they are asked.
		add(Warning, i18n.T(l, "doctor.nolists"), i18n.T(l, "doctor.nolists.fix", filepath.Join(c.Dir, config.FileName)))
	} else {
		add(Info, i18n.T(l, "doctor.lists", len(profiles), len(hosts)), "")
	}
	roots, bad := c.RootExceptions()
	for _, b := range bad {
		add(Warning, i18n.T(l, "doctor.rootask.bad", b), i18n.T(l, "doctor.rootask.fix", filepath.Join(c.Dir, config.FileName)))
	}
	for _, r := range roots {
		until := r.Until.Format("2006-01-02 15:04")
		if time.Now().Before(r.Until) {
			add(Info, i18n.T(l, "doctor.rootask", r.Host, until), "")
		} else {
			add(Info, i18n.T(l, "doctor.rootask.expired", r.Host, until), i18n.T(l, "doctor.rootask.expired.fix", filepath.Join(c.Dir, config.FileName)))
		}
	}

	out = append(out, guardLists(c, l)...)
	out = append(out, asking(e, "doctor.part.admin", func() []Check { return adminChecks(e) })...)
	for _, name := range c.SpaceNames() {
		out = append(out, space(c, c.Spaces[name])...)
	}
	out = append(out, brokenLinks(c)...)
	out = append(out, sharedSync(c)...)
	out = append(out, sharedRole(c)...)
	out = append(out, asking(e, "doctor.part.remote", func() []Check { return remoteChecks(e, c) })...)
	out = append(out, asking(e, "doctor.part.codex", func() []Check { return codexChecks(e, c) })...)
	out = append(out, asking(e, "doctor.part.worktrees", func() []Check { return worktreeChecks(e, c) })...)
	out = append(out, leftoverChecks(e, l)...)
	out = append(out, asking(e, "doctor.part.lingering", func() []Check { return lingeringChecks(e, c) })...)
	out = append(out, asking(e, "doctor.part.keychain", func() []Check { return keychainCheck(e, l) })...)
	out = append(out, telegramWaits(e, c)...)
	out = append(out, panelRemote(e, c)...)
	out = append(out, configHistory(c)...)
	out = append(out, autoMemory(e, c)...)
	if old := state.OldServers(c.Dir, version.Version); len(old) > 0 {
		add(Warning, i18n.T(l, "doctor.oldservers", len(old), version.Version), i18n.T(l, "doctor.oldservers.fix"))
	}
	out = append(out, memoryHogs(l)...)
	return append(out, tools(e)...)
}

func space(c *config.Config, s *config.Space) []Check {
	l := c.Language
	var private []Check
	if paths.Exposed(s.Memory) {
		private = append(private, Check{Warning, i18n.T(l, "doctor.exposed", s.Name, paths.Tilde(s.Memory)), i18n.T(l, "doctor.exposed.fix")})
	}
	m, problems, err := memory.LoadSpace(s.Memory, c.SharedDir())
	if err != nil {
		return []Check{{Failed, i18n.T(l, "doctor.nomemory", s.Name, s.Memory, err),
			i18n.T(l, "doctor.nomemory.fix", filepath.Join(c.Dir, config.FileName))}}
	}
	if len(problems) > 0 {
		fix := i18n.T(l, "doctor.invalid.fix")
		if newer := countNewer(problems); newer > 0 {
			fix = i18n.T(l, "doctor.invalid.newer", newer)
		}
		return []Check{{Failed, i18n.T(l, "doctor.invalid", s.Name, len(problems)), fix}}
	}
	checks := []Check{{OK, i18n.T(l, "doctor.valid", s.Name, i18n.Count(l, "notes", len(m.Notes))), ""}}
	current, _ := os.ReadFile(filepath.Join(s.Memory, memory.IndexFile))
	if string(current) != m.Index(c.Language) {
		checks = append(checks, Check{Warning, i18n.T(l, "doctor.stale", s.Name, memory.IndexFile), i18n.T(l, "doctor.stale.fix")})
	}
	if big := m.Oversized(); len(big) > 0 {
		checks = append(checks, Check{Warning, i18n.T(l, "doctor.journals", s.Name, len(big), memory.JournalArchiveAt/1024, strings.Join(big, ", ")),
			i18n.T(l, "doctor.journals.fix")})
	}
	if r := rulesSize(l, s.Name, m, c.SharedDir()); r != nil {
		checks = append(checks, *r)
	}
	// Not a failure (a new install has none yet), but said: without a backup, losing
	// this computer loses the space's notes.
	if s.Backup == "" {
		checks = append(checks, Check{Info, i18n.T(l, "doctor.nobackup", s.Name), i18n.T(l, "doctor.nobackup.fix")})
	} else if began, cut := backup.CutShort(c.Dir, s.Name, time.Now()); cut {
		checks = append(checks, Check{Warning, i18n.T(l, "doctor.backupcut", s.Name, began.Format("2006-01-02 15:04")), i18n.T(l, "doctor.backupcheck.fix")})
	} else if st, ok := backup.LastStatus(c.Dir, s.Name); ok && st.Behind(s.Memory, time.Now()) {
		checks = append(checks, Check{Warning, i18n.T(l, "doctor.backupbehind", s.Name, st.Time.Format("2006-01-02 15:04")), i18n.T(l, "doctor.backupcheck.fix")})
	}
	if s.Backup != "" && backup.HasPassword(s.Backup) {
		// Earlier versions kept such an address as it came, in config.toml and inside the
		// backup itself: the password is in the backup's history.
		checks = append(checks, Check{Warning, i18n.T(l, "doctor.backuppassword", s.Name),
			i18n.T(l, "doctor.backuppassword.fix", backup.WithoutPassword(s.Backup))})
	}
	return append(checks, private...)
}

func tools(e Env) []Check {
	var out []Check
	for _, t := range []struct{ bin, why, fix string }{
		{"claude", i18n.T(e.Lang, "doctor.claude"), i18n.T(e.Lang, "doctor.claude.fix")},
		{"git", i18n.T(e.Lang, "doctor.git"), i18n.T(e.Lang, "doctor.git.fix", GitInstall())},
	} {
		if p, err := e.LookPath(t.bin); err == nil {
			out = append(out, Check{OK, i18n.T(e.Lang, "doctor.tool", t.why, p), ""})
		} else {
			out = append(out, Check{Failed, i18n.T(e.Lang, "doctor.notool", t.why), t.fix})
		}
	}
	return append(out, asking(e, "doctor.part.plugin", func() []Check { return plugin(e) })...)
}

func plugin(e Env) []Check {
	if _, err := e.LookPath("claude"); err != nil {
		return nil // already reported: Claude Code not found
	}
	installed := e.Plugin
	if installed == nil {
		installed = func() (bool, error) { return claudecode.Installed(claudecode.Exec) }
	}
	ok, err := installed()
	switch {
	case err != nil:
		return []Check{{Warning, i18n.T(e.Lang, "doctor.plugin.unknown", err), ""}}
	case !ok:
		return []Check{{Failed, i18n.T(e.Lang, "doctor.plugin.missing", claudecode.Plugin),
			claudecode.Manual}}
	}
	out := []Check{{OK, i18n.T(e.Lang, "doctor.plugin.ok", claudecode.Plugin), ""}, guardWorks(e)}
	if c, ok := claudeVersion(e); ok {
		out = append(out, c)
	}
	return out
}

// minClaude is the first Claude Code that honours the hook's onFailure: block. With
// an earlier one, a guard that hangs, crashes or is missing lets every command through.
var minClaude = []int{2, 1, 295}

// claudeVersion warns when Claude Code is older than minClaude. ok is false when there
// is nothing to say: the version is recent, or it cannot be read.
func claudeVersion(e Env) (Check, bool) {
	get := e.ClaudeVersion
	if get == nil {
		if !askClaude {
			return Check{}, false
		}
		get = func() (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			out, err := runlimit.Command(ctx, "claude", "--version").Output()
			return string(out), err
		}
	}
	text, err := get()
	if err != nil {
		return Check{}, false
	}
	v, ok := parseVersion(text)
	if !ok || slices.Compare(v, minClaude) >= 0 {
		return Check{}, false
	}
	return Check{Warning, i18n.T(e.Lang, "doctor.claudeold", strings.Fields(text)[0], "2.1.295"),
		i18n.T(e.Lang, "doctor.claudeold.fix")}, true
}

// parseVersion reads the first word of text as numbers separated by dots (2.1.322).
func parseVersion(text string) ([]int, bool) {
	f := strings.Fields(text)
	if len(f) == 0 {
		return nil, false
	}
	var v []int
	for _, part := range strings.Split(f[0], ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, false
		}
		v = append(v, n)
	}
	return v, len(v) == 3
}

// guardWorks runs the PreToolUse hook end to end with a command it must block. If the
// program is not where the plugin looks for it, or answers wrong, every command would go
// through unchecked without anyone noticing.
func guardWorks(e Env) Check {
	run := e.Hook
	if run == nil {
		run = runHook
	}
	in, _ := json.Marshal(map[string]any{"cwd": e.WorkDir, "hook_event_name": "PreToolUse",
		"tool_name": "Bash", "tool_input": map[string]any{"command": "sudo id"}})
	out, err := run(in)
	var o struct {
		Specific struct {
			Decision string `json:"permissionDecision"`
		} `json:"hookSpecificOutput"`
	}
	// The plugin's hook blocks the tool call when the program cannot run or prints
	// something that is not an answer, so then the assistant can do nothing; when it
	// answers but does not block, risky commands go through.
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		err = json.Unmarshal(out, &o)
	}
	if err != nil {
		return Check{Failed, i18n.T(e.Lang, "doctor.guard.cannotrun", err.Error()), i18n.T(e.Lang, "doctor.guard.fix")}
	}
	if o.Specific.Decision != "deny" {
		why := strings.TrimSpace(string(out))
		if why == "" {
			why = "no answer"
		}
		return Check{Failed, i18n.T(e.Lang, "doctor.guard.fail", why), i18n.T(e.Lang, "doctor.guard.fix")}
	}
	return Check{OK, i18n.T(e.Lang, "doctor.guard.ok"), ""}
}

// runHook runs `augmented-brain hook pre-tool-use` found the way the plugin's hooks find
// it: on the PATH, or in ~/.local/bin.
func runHook(input []byte) ([]byte, error) {
	bin, err := exec.LookPath("augmented-brain")
	if err != nil {
		home, herr := paths.Home()
		if herr != nil {
			return nil, err
		}
		name := "augmented-brain"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		bin = filepath.Join(home, ".local", "bin", name)
		if _, serr := os.Stat(bin); serr != nil {
			return nil, err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := runlimit.Command(ctx, bin, "hook", "pre-tool-use")
	cmd.Stdin = bytes.NewReader(input)
	return cmd.Output()
}

// GitInstall is the command that installs git on this system.
func GitInstall() string {
	switch runtime.GOOS {
	case "darwin":
		return "xcode-select --install"
	case "windows":
		return "winget install --id Git.Git -e --source winget"
	}
	for _, pm := range []struct{ bin, cmd string }{
		{"apt-get", "sudo apt install git"},
		{"dnf", "sudo dnf install git"},
		{"pacman", "sudo pacman -S git"},
		{"zypper", "sudo zypper install git"},
	} {
		if _, err := exec.LookPath(pm.bin); err == nil {
			return pm.cmd
		}
	}
	return "your system's package manager"
}

// Worst returns the most serious status in the report.
func Worst(checks []Check) Status {
	w := OK
	for _, c := range checks {
		if c.Status > w {
			w = c.Status
		}
	}
	return w
}

// memoryHogs warns about every Claude window on this machine whose host process (VS
// Code's extension host, or claude in a terminal) is past the first step of the Stop
// hook's memory warning: the system may kill it, with every session in it.
func memoryHogs(lang string) []Check {
	if hostmem.Local == nil {
		return nil
	}
	first := hostmem.Steps(os.Getenv)[0] << 20
	var out []Check
	for _, h := range hostmem.Hosts(hostmem.Local) {
		if h.RSS >= first {
			out = append(out, Check{Warning, i18n.T(lang, "doctor.memory", hostmem.GB(h.RSS, lang), i18n.T(lang, "doctor.memory."+h.Kind), h.PID),
				i18n.T(lang, "doctor.memory.fix")})
		}
	}
	return out
}

// autoMemory warns when Claude Code keeps a memory of its own for a work folder: its
// auto memory, a second memory next to the space's, which loads at the start too and
// drifts from it. It is off with "autoMemoryEnabled": false in Claude Code's settings.
func autoMemory(e Env, c *config.Config) []Check {
	dir := e.ClaudeDir
	if dir == "" {
		dir = claudecode.ConfigDir()
	}
	if dir == "" {
		return nil
	}
	var settings map[string]any
	if data, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	if on, ok := settings["autoMemoryEnabled"].(bool); ok && !on {
		return nil
	}
	var found []string
	for _, name := range c.SpaceNames() {
		for _, w := range c.Spaces[name].WorkFolders {
			// Claude Code names the folder after the path it was opened with, which may
			// or may not have its links resolved (/var and /private/var on macOS).
			ways := []string{w}
			if real, err := filepath.EvalSymlinks(w); err == nil && real != w {
				ways = append(ways, real)
			}
			for _, p := range ways {
				mem := filepath.Join(dir, "projects", claudecode.ProjectSlug(p), "memory")
				if _, err := os.Stat(mem); err == nil && !slices.Contains(found, paths.Tilde(mem)) {
					found = append(found, paths.Tilde(mem))
				}
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	return []Check{{Warning, i18n.T(c.Language, "doctor.automemory", strings.Join(found, ", ")),
		i18n.T(c.Language, "doctor.automemory.fix", filepath.Join(dir, "settings.json"))}}
}

// guardLists reports on guard.toml (the untouchable repositories), on settings of
// guard.toml and session.toml this program does not know, and on whether the guard's
// lists are the ones the user last saw.
func guardLists(c *config.Config, l string) []Check {
	var out []Check
	// Settings of guard.toml and session.toml this program ignores: a misspelled one
	// does nothing, and the files are not refused for it (a newer program may add some).
	for _, f := range config.UnknownByFile(l, config.UnknownSettings(c.Dir)) {
		out = append(out, Check{Warning, i18n.T(l, "doctor.unknownsettings", f[0], f[1]),
			i18n.T(l, "doctor.unknownsettings.fix", paths.Tilde(filepath.Join(c.Dir, f[0])))})
	}
	g, err := config.LoadGuard(c.Dir)
	if err != nil {
		return append(out, Check{Warning, i18n.T(l, "doctor.guardfile.bad", err.Error()), i18n.T(l, "doctor.guardfile.fix", filepath.Join(c.Dir, config.GuardFile))})
	}
	if len(g.UntouchableRepos) > 0 {
		out = append(out, Check{Info, i18n.T(l, "doctor.untouchable", len(g.UntouchableRepos)), ""})
	}
	allowed, ask := c.GitLists()
	for _, r := range g.UntouchableRepos {
		if slices.Contains(allowed, r) || slices.Contains(ask, r) {
			out = append(out, Check{Warning, i18n.T(l, "doctor.untouchable.both", paths.Tilde(r)), i18n.T(l, "doctor.untouchable.both.fix")})
		}
	}
	if seal, err := state.ReadSeal(c.Dir); err != nil {
		out = append(out, Check{Warning, i18n.T(l, "doctor.sealunread", err), i18n.T(l, "doctor.sealunread.fix")})
	} else if seal != "" && seal != c.GuardFingerprint(g) {
		fix := "doctor.guardchanged.fix"
		if len(g.RemoteDevices) > 0 {
			fix = "doctor.guardchanged.fix.devices"
		}
		out = append(out, Check{Warning, i18n.T(l, "doctor.guardchanged"), i18n.T(l, fix)})
	}
	switch {
	case reach.OnlySpaces(c.Dir, c):
		out = append(out, Check{Info, i18n.T(l, "doctor.reach.spaces"), ""})
	case g.OnlySpaces():
		out = append(out, Check{Info, i18n.T(l, "doctor.reach.unsealed"), ""})
	default:
		out = append(out, Check{Info, i18n.T(l, "doctor.reach.machine"), ""})
	}
	return out
}

// worktreeChecks looks at the worktrees session start made for tasks whose session has
// ended (a reboot, a session closed from Claude Desktop): it counts those with nothing of
// their own, which the next session start removes, and warns about each one that stays,
// with work of its own. It removes nothing: doctor is a check, and the panel's Help page
// runs it (R-05). Nothing when there are none.
func worktreeChecks(e Env, c *config.Config) []Check {
	l := c.Language
	sys := e.Remote
	if sys == nil {
		s, err := remote.NewSystem()
		if err != nil {
			return nil
		}
		sys = &s
	}
	removed, kept := sys.SweepableWorktrees(c.Dir)
	var out []Check
	if len(removed) > 0 {
		out = append(out, Check{Info, i18n.T(l, "doctor.worktree.swept", len(removed)), ""})
	}
	for _, k := range kept {
		out = append(out, Check{Warning,
			i18n.T(l, "doctor.worktree.kept", paths.Tilde(k.Folder), k.Task, remote.WhyKept(l, k.Folder, k.Why)),
			i18n.T(l, "doctor.worktree.kept.fix")})
	}
	return out
}

// askClaude says whether doctor may ask this computer's claude about its sessions when
// Env gives no Remote; tests turn it off.
var askClaude = true

// lingeringChecks counts the background sessions left over (remote.SpareSessions), for
// augmented-brain clean, and names those no task opened that have sat idle for hours
// (remote.Lingering), each with the command that stops it.
func lingeringChecks(e Env, c *config.Config) []Check {
	sys := e.Remote
	if sys == nil {
		if !askClaude {
			return nil
		}
		s, err := remote.NewSystem()
		if err != nil {
			return nil
		}
		sys = &s
	}
	if sys.Run == nil || sys.LookPath == nil {
		return nil // a system that cannot run claude
	}
	l := c.Language
	var out []Check
	// Those left over, ended or of a task no longer going on: clean removes them.
	if spare, err := sys.SpareSessions(c.Dir, brain.TaskStatuses(c)); err == nil && len(spare) > 0 {
		tasks := 0
		for _, sp := range spare {
			if sp.OfTask() {
				tasks++
			}
		}
		out = append(out, Check{Info, i18n.T(l, "doctor.spare", len(spare), tasks), i18n.T(l, "doctor.spare.fix")})
	}
	list, err := sys.Lingering(c.Dir, time.Now())
	if err != nil {
		return out
	}
	for _, se := range list {
		if se.Ended() {
			continue // counted above, among those left over
		}
		out = append(out, Check{Info, i18n.T(l, "doctor.lingering.idle", se.Label(), se.ID, int(remote.LingerAge.Hours())),
			i18n.T(l, "doctor.lingering.fix", se.ID)})
	}
	return out
}

// localLeftovers is this computer's Env for leftovers; tests turn it off.
var localLeftovers = leftovers.LocalEnv

// leftoverChecks says what working with Claude Code left behind (package leftovers):
// one line for what `augmented-brain clean` would remove, one for the worktrees it
// leaves alone because they hold work of their own.
func leftoverChecks(e Env, l string) []Check {
	var env leftovers.Env
	if e.Leftovers != nil {
		env = *e.Leftovers
	} else if local, ok := localLeftovers(); ok {
		env = local
	} else {
		return nil
	}
	r := leftovers.Find(env)
	var out []Check
	if !r.Empty() {
		out = append(out, Check{Info, i18n.T(l, "doctor.leftovers", len(r.Removable()), len(r.Prunable),
			leftovers.HumanSize(r.ScratchSize())), i18n.T(l, "doctor.leftovers.fix")})
	}
	var kept []string
	for _, w := range r.Worktrees {
		if w.Work != "" {
			kept = append(kept, paths.Tilde(w.Folder))
		}
	}
	if len(kept) > 0 {
		out = append(out, Check{Info, i18n.T(l, "doctor.leftovers.kept", len(kept), strings.Join(kept, ", ")),
			i18n.T(l, "doctor.leftovers.kept.fix")})
	}
	return out
}

// remoteChecks is a line per space when remote access is set up (`remote install`): a
// warning when its service is not running, Claude does not trust its folder, or linger
// is off. Nothing when it is not set up, or on a system that has no remote access yet.
// askCodex is false in tests: the Codex of the machine that runs them is not theirs.
var askCodex = true

// codexChecks is how augmented brain stands in Codex, when Codex is on this computer:
// a line saying it can be installed there, or that it is, or what to fix.
func codexChecks(e Env, c *config.Config) []Check {
	l := c.Language
	status := e.Codex
	if status == nil {
		if _, err := e.LookPath("codex"); err != nil || !askCodex {
			return nil
		}
		status = func() codex.Status {
			env, err := codex.Default(c.Dir)
			if err != nil {
				return codex.Status{Err: err}
			}
			return codex.Check(env)
		}
	}
	st := status()
	switch {
	case st.Err != nil:
		return []Check{{Warning, i18n.T(l, "codex.status.error", st.Err), ""}}
	case st.OK():
		return []Check{{OK, i18n.T(l, "doctor.codex.ok", codex.Plugin, st.Trusted), ""}}
	case st.NotInstalled():
		return []Check{{Info, i18n.T(l, "doctor.codex.none"), ""}}
	}
	var out []Check
	for _, p := range codex.Problems(l, st) {
		out = append(out, Check{Failed, "Codex: " + p, codex.Fix})
	}
	return out
}

func remoteChecks(e Env, c *config.Config) []Check {
	l := c.Language
	sys := e.Remote
	if sys == nil {
		s, err := remote.NewSystem()
		if err != nil {
			return nil
		}
		sys = &s
	}
	host, _ := sys.Hostname()
	set, err := remote.LoadSettings(c, host)
	if err != nil {
		return []Check{{Warning, i18n.T(l, "remote.doctor.bad", err), i18n.T(l, "remote.doctor.bad.fix")}}
	}
	if !set.Enabled {
		return nil
	}
	st, err := sys.Status(c, set)
	if err != nil {
		return nil
	}
	var out []Check
	for _, x := range st.Spaces {
		what, fix, ok := sys.DoctorLine(l, x, st.Linger)
		status := OK
		if !ok {
			status = Warning
		}
		out = append(out, Check{status, what, fix})
	}
	if st.Watch != nil {
		if what, fix, ok := sys.WatchDoctorLine(l, *st.Watch); !ok {
			out = append(out, Check{Warning, what, fix})
		}
		what, fix := remote.WatchGaveUpLines(l, *st.Watch)
		for i := range what {
			out = append(out, Check{Warning, what[i], fix[i]})
		}
	}
	return out
}

// telegramWaits is one line when tasks wait for replies on Telegram: how many, and
// whether the timer that looks for them is there. Without waits, nothing: most people
// never use Telegram.
func telegramWaits(e Env, c *config.Config) []Check {
	l := c.Language
	waits, err := replywait.List(c.Dir)
	if err != nil {
		return []Check{{Warning, i18n.T(l, "doctor.telegram.waits.bad", err), ""}}
	}
	if len(waits) == 0 {
		return nil
	}
	sys := e.Remote
	if sys == nil {
		s, err := remote.NewSystem()
		if err != nil {
			return nil
		}
		sys = &s
	}
	if !sys.TelegramTimerSet() {
		return []Check{{Warning, i18n.T(l, "doctor.telegram.notimer", len(waits)), i18n.T(l, "doctor.telegram.notimer.fix")}}
	}
	return []Check{{OK, i18n.T(l, "doctor.telegram.waits", len(waits)), ""}}
}

// systemKeychain is this computer's keychain, when Env does not say; a variable, so
// tests never depend on it. CheckAsked: someone asked for the health check, so on a Mac
// it may show macOS's password window.
var systemKeychain = keyring.CheckAsked

// keychainCheck says whether the system keychain is open. A computer without a desktop
// starts with it locked, and then no secret can be read: lookups answer as if each
// were missing, Telegram reads as not connected. Said only where it can be known.
func keychainCheck(e Env, l string) []Check {
	state := e.Keychain
	if state == nil {
		state = systemKeychain
	}
	switch state() {
	case keyring.KeychainOpen:
		return []Check{{OK, i18n.T(l, "doctor.keychain.open"), ""}}
	case keyring.KeychainLocked:
		fix := i18n.T(l, "doctor.keychain.locked.other")
		if line := keyring.HowToUnlock(l); line != "" {
			fix = i18n.T(l, "doctor.keychain.locked.fix", line)
		}
		return []Check{{Warning, i18n.T(l, "doctor.keychain.locked"), fix}}
	case keyring.KeychainNone:
		fix := ""
		if line := keyring.HowToUnlock(l); line != "" {
			fix = i18n.T(l, "doctor.keychain.none.fix", line)
		}
		return []Check{{Info, i18n.T(l, "doctor.keychain.none"), fix}}
	}
	return nil
}

// panelRemote is one line about the remote panel, once `panel remote` has worked on this
// computer: whether Tailscale is still ready for it, and whether an address of the panel
// was left published with no remote panel running (a crash, a reboot), which would let
// whatever takes that local port next be reached from the network.
func panelRemote(e Env, c *config.Config) []Check {
	if !tailnet.Used(c.Dir) {
		return nil
	}
	l := c.Language
	tn := e.Tailnet
	if tn == nil {
		real := tailnet.New()
		tn = &real
	}
	st, err := tn.Status()
	switch {
	case errors.Is(err, tailnet.ErrMissing):
		return []Check{{Warning, i18n.T(l, "doctor.panelremote.missing"), i18n.T(l, "doctor.panelremote.missing.fix")}}
	case err != nil:
		return []Check{{Warning, i18n.T(l, "doctor.panelremote.stopped"), i18n.T(l, "doctor.panelremote.stopped.fix")}}
	case !st.HTTPS:
		return []Check{{Warning, i18n.T(l, "doctor.panelremote.nohttps"), i18n.T(l, "doctor.panelremote.nohttps.fix")}}
	}
	if cur, err := tn.Served(); err == nil && tailnet.Ours(cur, tailnet.Published(c.Dir)) && !remotePanelRunning(c.Dir) {
		return []Check{{Warning, i18n.T(l, "doctor.panelremote.leftover", tailnet.Port, cur),
			i18n.T(l, "doctor.panelremote.leftover.fix", tailnet.Port)}}
	}
	out := []Check{{OK, i18n.T(l, "doctor.panelremote.ok"), ""}}
	// Devices that may change the guard from the remote panel: without Tailnet Lock,
	// Tailscale's servers could add one to the network.
	if g, err := config.LoadGuard(c.Dir); err == nil && len(g.RemoteDevices) > 0 {
		if on, err := tn.LockEnabled(); err == nil && !on {
			out = append(out, Check{Info, i18n.T(l, "doctor.panelremote.nolock", len(g.RemoteDevices)), i18n.T(l, "doctor.panelremote.nolock.fix")})
		}
	}
	return out
}

// configHistory says how many versions of the configuration are kept, and whether it
// changed after the newest one in a way that kept none (by hand, an earlier program).
func configHistory(c *config.Config) []Check {
	l := c.Language
	vs, err := confighistory.List(c.Dir)
	if err != nil || len(vs) == 0 {
		return nil
	}
	if changed, _ := confighistory.Changed(c.Dir); changed {
		return []Check{{Info, i18n.T(l, "doctor.history.changed", vs[0].Time.Local().Format("2006-01-02 15:04")), i18n.T(l, "doctor.history.changed.fix")}}
	}
	return []Check{{OK, i18n.T(l, "doctor.history.ok", len(vs), vs[0].Time.Local().Format("2006-01-02 15:04")), ""}}
}

// remotePanelRunning reports whether the panel's info file says a remote panel runs.
// The panel's own package cannot be used here (it uses doctor), so the file is read
// as it is: a panel that died without removing it is cleared by the next panel start.
func remotePanelRunning(cfgDir string) bool {
	data, err := os.ReadFile(filepath.Join(cfgDir, "panel.json"))
	if err != nil {
		return false
	}
	var i struct {
		Remote *struct{ Host string } `json:"remote"`
	}
	return json.Unmarshal(data, &i) == nil && i.Remote != nil && i.Remote.Host != ""
}

// sharedSync says how the shared notes are kept in step with their own repository,
// when they have one: shared.toml unreadable, the folder not a repository of its own,
// the last sync failed or never ended.
func sharedSync(c *config.Config) []Check {
	l := c.Language
	sh, err := config.LoadShared(c.Dir)
	if err != nil {
		return []Check{{Failed, i18n.T(l, "doctor.shared.unreadable", err), i18n.T(l, "doctor.shared.unreadable.fix")}}
	}
	if sh.Backup == "" {
		return nil
	}
	fix := i18n.T(l, "doctor.shared.fix")
	if _, err := os.Stat(filepath.Join(c.SharedDir(), ".git")); err != nil {
		return []Check{{Failed, i18n.T(l, "doctor.shared.norepo", paths.Tilde(c.SharedDir())), i18n.T(l, "doctor.shared.norepo.fix")}}
	}
	if began, cut := backup.CutShort(c.Dir, backup.SharedStatus, time.Now()); cut {
		return []Check{{Warning, i18n.T(l, "doctor.shared.cut", began.Format("2006-01-02 15:04")), fix}}
	}
	st, ok := backup.LastStatus(c.Dir, backup.SharedStatus)
	switch {
	case !ok:
		return []Check{{Info, i18n.T(l, "doctor.shared.never", backup.WithoutPassword(sh.Backup)), fix}}
	case !st.OK:
		return []Check{{Warning, i18n.T(l, "doctor.shared.failed", st.Time.Format("2006-01-02 15:04"), st.Error), fix}}
	}
	return []Check{{OK, i18n.T(l, "doctor.shared.ok", backup.WithoutPassword(sh.Backup), st.Time.Format("2006-01-02 15:04")), ""}}
}

// sharedRole says which computer is the primary one, when the shared notes are kept in
// step with other computers: a file that cannot be read leaves the profile and the rules
// for every space alone on this computer, and is a warning.
func sharedRole(c *config.Config) []Check {
	l := c.Language
	if backup.SharedBackup(c.Dir) == "" {
		return nil
	}
	role, p, err := c.SharedRole()
	switch {
	case err != nil:
		return []Check{{Warning, i18n.T(l, "doctor.primary.unreadable", err), i18n.T(l, "doctor.primary.fix")}}
	case role == config.IsPrimary:
		return append([]Check{{OK, i18n.T(l, "doctor.primary.here"), ""}}, foreignChanges(c)...)
	case role == config.IsSecondary:
		name := p.Name
		if name == "" {
			name = "?"
		}
		return []Check{{OK, i18n.T(l, "doctor.primary.there", name), ""}}
	}
	return []Check{{Info, i18n.T(l, "doctor.primary.none"), i18n.T(l, "doctor.primary.fix")}}
}

// foreignDays is how far back doctor looks for changes that reached the primary
// computer without a proposal, and foreignShown the most it names.
const foreignDays, foreignShown = 30, 3

// foreignChanges warns, on the primary computer, of the changes to the profile and to
// the rules for every space that came from another computer without a proposal: an
// earlier program there, or a Claude session started before its update.
func foreignChanges(c *config.Config) []Check {
	l := c.Language
	list, err := backup.ForeignChanges(c, time.Now().AddDate(0, 0, -foreignDays))
	if err != nil || len(list) == 0 {
		return nil
	}
	var out []Check
	for i, ch := range list {
		if i == foreignShown {
			break
		}
		var what []string
		if ch.Profile {
			what = append(what, i18n.T(l, "doctor.primary.foreign.profile"))
		}
		for _, r := range ch.Rules {
			what = append(what, "rules/"+r)
		}
		from := ch.Machine
		if from == "" {
			from = i18n.T(l, "doctor.primary.foreign.byhand")
		}
		out = append(out, Check{Warning, i18n.T(l, "doctor.primary.foreign", from, strings.Join(what, ", "), ch.Time.Local().Format("2006-01-02 15:04")),
			i18n.T(l, "doctor.primary.foreign.fix", c.SharedDir(), ch.Rev[:min(7, len(ch.Rev))])})
	}
	return out
}

// brokenLinks names the [[id]] in the notes of each space, and in the shared notes,
// that no note answers to (memory.BrokenLinks): a link to a note of another space is
// not broken, since the note is there. One line per space, with the first few.
func brokenLinks(c *config.Config) []Check {
	l := c.Language
	shared, _, err := memory.LoadShared(c.SharedDir())
	if err != nil {
		shared = nil
	}
	mems := map[string]*memory.Memory{}
	var all []*memory.Memory
	for _, name := range c.SpaceNames() {
		if m, _, err := memory.Load(c.Spaces[name].Memory); err == nil {
			mems[name] = m
			all = append(all, m)
		}
	}
	report := func(where, dir string, broken []memory.BrokenLink) []Check {
		if len(broken) == 0 {
			return nil
		}
		var some []string
		for _, b := range broken[:min(5, len(broken))] {
			some = append(some, "[["+b.ID+"]] ("+b.Path+")")
		}
		return []Check{{Warning, i18n.T(l, "doctor.links", where, i18n.Count(l, "doctor.links", len(broken)), strings.Join(some, ", ")), i18n.T(l, "doctor.links.fix", paths.Tilde(dir))}}
	}
	var out []Check
	for _, name := range c.SpaceNames() {
		m := mems[name]
		if m == nil {
			continue
		}
		out = append(out, report(name, m.Dir, m.BrokenLinks(append([]*memory.Memory{shared}, all...)...))...)
	}
	if shared != nil {
		out = append(out, report(i18n.T(l, "doctor.links.shared"), shared.Dir, shared.BrokenLinks(all...))...)
	}
	return out
}

// rulesSize says how much of every session start the user's rules take (they go whole,
// and only the user decides how long they are), with the three longest: nothing when
// there are none.
func rulesSize(l, space string, m *memory.Memory, sharedDir string) *Check {
	shared, _, err := memory.LoadShared(sharedDir)
	if err != nil {
		shared = nil
	}
	sizes := session.RuleSizes(m, shared)
	if len(sizes) == 0 {
		return nil
	}
	total := 0
	for _, r := range sizes {
		total += r.Units
	}
	var longest []string
	for _, r := range sizes[:min(3, len(sizes))] {
		longest = append(longest, i18n.T(l, "doctor.rules.one", r.Title, r.Units))
	}
	return &Check{Info, i18n.T(l, "doctor.rules", space, len(sizes), total, (total+3)/4, strings.Join(longest, "; ")), i18n.T(l, "doctor.rules.fix")}
}

// countNewer is how many of the problems are a field only a newer version may know.
func countNewer(problems []memory.Problem) int {
	n := 0
	for _, p := range problems {
		if _, ok := p.Newer(); ok {
			n++
		}
	}
	return n
}
