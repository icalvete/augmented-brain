// Package hook answers Claude Code's hooks: SessionStart loads the space of the folder
// the session starts in, and PreToolUse runs the guard before a command or a write.
//
// A hook must never break the assistant: when its input or the configuration cannot be
// read, it falls back to the general rules (and lets everything else through).
package hook

import (
	"encoding/json"
	"errors"
	"github.com/icalvete/augmented-brain/internal/confighistory"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/claudecode"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/guard"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/reach"
	"github.com/icalvete/augmented-brain/internal/remote"
	"github.com/icalvete/augmented-brain/internal/session"
	"github.com/icalvete/augmented-brain/internal/state"
	"github.com/icalvete/augmented-brain/internal/update"
	"github.com/icalvete/augmented-brain/internal/version"
)

// LatestVersion asks for the latest published version; tests replace it.
var LatestVersion = update.Fetch

// UpdateCheck asks for the latest published version and keeps the answer for the next
// session start (StartUpdateCheck runs it).
func UpdateCheck(cfgDir string) error {
	update.Check(cfgDir, time.Now(), LatestVersion)
	return nil
}

// updateNote says a newer version is out, from what the last check found, and starts
// a new check when it is due.
func updateNote(c *config.Config, cfgDir string) string {
	now := time.Now()
	if update.Due(cfgDir, now) {
		update.Mark(cfgDir, now) // before it starts: another session starting now waits for this one
		_ = StartUpdateCheck()
	}
	if latest := update.Cached(cfgDir, version.Version); latest != "" {
		return session.UpdateNote(c.Language, version.Version, latest)
	}
	return ""
}

type input struct {
	Cwd       string         `json:"cwd"`
	ToolName  string         `json:"tool_name"`
	ToolInput map[string]any `json:"tool_input"`
	// PostToolUse: what the tool returned; its shape is the tool's own.
	ToolResponse json.RawMessage `json:"tool_response"`
	// PreToolUse: the session's permission mode (default, plan, acceptEdits, auto,
	// dontAsk, bypassPermissions), when Claude Code sends it.
	PermissionMode string `json:"permission_mode"`
	// Common to every hook.
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	// SessionStart: startup, resume, clear, compact or fork.
	Source string `json:"source"`
	// SessionEnd: why it ended (clear, logout, prompt_input_exit, other...).
	Reason string `json:"reason"`
	// SessionStart: the model, when Claude Code sends it (it may not).
	Model string `json:"model"`
	// Stop: true while the assistant goes on because of a Stop hook.
	StopHookActive bool `json:"stop_hook_active"`
	// PostCompact: manual or auto, and the summary Claude Code wrote.
	Trigger        string `json:"trigger"`
	CompactSummary string `json:"compact_summary"`
	// Elicitation: the MCP server that asks the user, its question, form or url, and
	// the fields it wants filled in (a JSON schema).
	MCPServer       string          `json:"mcp_server_name"`
	Message         string          `json:"message"`
	Mode            string          `json:"mode"`
	RequestedSchema json.RawMessage `json:"requested_schema"`
}

type specific struct {
	HookEventName            string `json:"hookEventName"`
	AdditionalContext        string `json:"additionalContext,omitempty"`
	PermissionDecision       string `json:"permissionDecision,omitempty"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
}

type output struct {
	HookSpecificOutput specific `json:"hookSpecificOutput"`
	// SystemMessage is shown to the user by Claude Code itself, not by the assistant.
	SystemMessage string `json:"systemMessage,omitempty"`
}

// userNotice is what the user must hear about the guard's lists (state.TakeGuardNotice),
// about what a tool saved for every session (state.TakeToolNotice) and about the
// sessions the usage limit stopped (state.TakeQuotaNotice), as a message
// Claude Code shows them directly, or "". Taking it removes it.
func userNotice(lang, cfgDir string) string {
	var parts []string
	if n := state.TakeGuardNotice(cfgDir); n != "" {
		parts = append(parts, i18n.T(lang, "hook.guardnotice", n))
	}
	if n := state.TakeToolNotice(cfgDir); n != "" {
		parts = append(parts, i18n.T(lang, "hook.toolnotice", n))
	}
	if n := state.TakeQuotaNotice(cfgDir); n != "" {
		parts = append(parts, i18n.T(lang, "hook.quotanotice", n))
	}
	if n := state.TakeAskingNotice(cfgDir); n != "" {
		parts = append(parts, i18n.T(lang, "hook.askingnotice", n))
	}
	return strings.Join(parts, "\n\n")
}

func read(in io.Reader) input {
	i, _ := readChecked(in)
	return i
}

// readChecked is read, saying whether the input could be decoded: the guard refuses a
// tool call it cannot read rather than let it through.
func readChecked(in io.Reader) (input, bool) {
	var i input
	err := json.NewDecoder(in).Decode(&i)
	if i.Cwd == "" {
		i.Cwd, _ = os.Getwd()
	}
	return i, err == nil
}

func write(out io.Writer, o output) error {
	return json.NewEncoder(out).Encode(o)
}

// load reads the configuration and the space of dir. Both may be nil; err says why
// the configuration could not be read.
func load(cfgDir, dir string) (*config.Config, *config.Space, error) {
	c, err := config.Load(cfgDir)
	if err != nil {
		return nil, nil, err
	}
	s, _ := c.SpaceAt(dir)
	return c, s, nil
}

// quiet says a session in dir is outside every space while augmented brain keeps to
// them (reach = "spaces"): there it loads no memory and says nothing, and the guard
// keeps to its own files and what the lists name.
func quiet(cfgDir string, c *config.Config, dir string) bool {
	return c != nil && reach.Outside(cfgDir, c, dir)
}

// SessionStart adds the space's profile, rules and index to the session, in one text
// within session.Budget (plugins before 0.5.5 call it so).
func SessionStart(in io.Reader, out io.Writer, cfgDir string) error {
	return SessionStartPart(in, out, cfgDir, 0)
}

// SessionStartPart adds part n of the session text (1 to session.Parts; 0 for all of
// it in one). The plugin runs one hook per part, at the same time: only part 1 says
// what is wrong and does the work behind the notes (a migration, recording the session).
func SessionStartPart(in io.Reader, out io.Writer, cfgDir string, n int) error {
	i := read(in)
	c, s, err := load(cfgDir, i.Cwd)
	if quiet(cfgDir, c, i.Cwd) || n > 1 && (err != nil || s == nil) {
		return write(out, output{HookSpecificOutput: specific{HookEventName: "SessionStart"}})
	}
	var text string
	switch {
	case errors.Is(err, config.ErrNotFound):
		text = "augmented brain is installed but not set up yet: no memory is loaded. The user can run `augmented-brain init`."
	case err != nil:
		text = "augmented brain cannot read its configuration, so no memory is loaded, and until it is fixed the guard asks the user before every aws, ssh, scp, rsync, sftp and mosh command (it cannot tell production profiles and untouchable hosts). Tell the user: " + err.Error() + ". `augmented-brain doctor` shows the problem."
	case s == nil:
		text = session.NoSpace(c, i.Cwd)
	case n > 1:
		// Part 1 builds every part once it has done its work behind the notes (it may be
		// moving them to a new format, or bringing the shared notes): wait for it,
		// briefly, and take this part.
		wait := PartWait
		if backup.SharedBackup(cfgDir) != "" {
			wait += SharedPullLimit
		}
		var ok bool
		if text, ok = waitParts(cfgDir, i, s.Name, n, Now(), wait); !ok {
			text = session.Part(c, s, "", n)
		}
	case n == 1:
		pullShared(c, cfgDir)
		task := launchedTask(cfgDir, i)
		note := startNote(c, s, i, cfgDir, task)
		if all := session.AllParts(c, s, note, task); saveParts(cfgDir, i, s.Name, all) {
			text = all[0]
		} else {
			// The others build their own parts: part 1 must count them as they will.
			text = session.PartFor(c, s, note, task, 1)
		}
	default:
		pullShared(c, cfgDir)
		task := launchedTask(cfgDir, i)
		note := startNote(c, s, i, cfgDir, task)
		text = session.ContextFor(c, s, note, task)
	}
	o := output{HookSpecificOutput: specific{HookEventName: "SessionStart", AdditionalContext: text}}
	if n <= 1 && c != nil {
		o.SystemMessage = userNotice(c.Language, cfgDir)
	}
	return write(out, o)
}

// startNote is what this session must hear first, on top of the space's text: the
// default space was loaded, the backup failed, a new version is out, the notes moved
// to a new format, a session to recover, the guard's lists to ask for again. It also
// does the work behind some of them (the migration, recording the session). A session
// opened for a task (task not "") is not offered other sessions to recover, nor told
// of other sessions to restart: those are for the user's other sessions.
func startNote(c *config.Config, s *config.Space, i input, cfgDir, task string) string {
	var note string
	if _, isDefault := c.SpaceAt(i.Cwd); isDefault {
		note = session.DefaultNote(c, s, i.Cwd)
	}
	note += backupNote(c, s, cfgDir)
	note += sharedNote(c, cfgDir)
	note += updateNote(c, cfgDir)
	note += startWork(c, s, i, cfgDir)
	note += sessionStarted(c, s, i, cfgDir, task == "")
	note += modelStartNote(c.Language, cfgDir, i)
	note += askSafety(c, cfgDir)
	note += rootNote(c)
	note += oldServersNote(c, task == "")
	note += guardSealNote(c, cfgDir, i.Source, task != "" || Getenv("CLAUDE_JOB_DIR") != "")
	note += unknownSettingsNote(c, cfgDir)
	note += launcherNote(c)
	resumeStops(c, cfgDir)
	// A change made by hand since the last version becomes one: it can be undone too.
	_, _ = confighistory.Record(cfgDir, confighistory.ByOutside, "")
	return note
}

// StartStop starts the detached stop of a task's session; tests replace it.
var StartStop = remote.StartStop

// resumeStops starts again the stops of task sessions that the machine going down cut
// short (remote.ResumeStops), and takes off the state records that outlived what they
// named (remote.TidyRecords). It says nothing: the stop writes its own log.
func resumeStops(c *config.Config, cfgDir string) {
	remote.TidyRecords(cfgDir, Now())
	if len(remote.PendingStops(cfgDir)) == 0 {
		return
	}
	remote.ResumeStops(cfgDir, brain.TaskStatuses(c), StartStop)
}

// launchedTask is the task this session was opened for with session start, or "".
func launchedTask(cfgDir string, i input) string {
	return remote.LaunchedTask(cfgDir, i.SessionID, Getenv("CLAUDE_JOB_DIR"), i.Cwd)
}

// backupNote says when the space's last backup failed or left files out.
func backupNote(c *config.Config, s *config.Space, cfgDir string) string {
	if s.Backup == "" {
		return ""
	}
	now := time.Now()
	if began, cut := backup.CutShort(cfgDir, s.Name, now); cut {
		return session.BackupCutShortNote(c.Language, s.Name, began)
	}
	st, ok := backup.LastStatus(cfgDir, s.Name)
	switch {
	case !ok:
		return ""
	case !st.OK:
		return session.BackupFailedNote(c.Language, s.Name, st.Time, st.Error)
	case st.Warning != "":
		return session.BackupWarningNote(c.Language, s.Name, st.Time, st.Warning)
	case st.Behind(s.Memory, now):
		return session.BackupBehindNote(c.Language, s.Name, st.Time)
	}
	return ""
}

// sharedNote says when the shared notes could not be kept in step with their own
// repository the last time it was tried.
func sharedNote(c *config.Config, cfgDir string) string {
	if backup.SharedBackup(cfgDir) == "" {
		return ""
	}
	if st, ok := backup.LastStatus(cfgDir, backup.SharedStatus); ok && !st.OK {
		return session.SharedFailedNote(c.Language, st.Time, st.Error)
	}
	return ""
}

// SharedPullLimit is the longest the start of a session waits for the network to bring
// what the user's other computers saved in the shared notes.
var SharedPullLimit = 4 * time.Second

// SharedPullEvery is how often, at most, the start of a session looks for it: sessions
// opened together (the parts of one start, several windows) look once.
var SharedPullEvery = 5 * time.Minute

// sharedPullStamp, in the configuration folder, says when the start of a session last
// looked.
const sharedPullStamp = ".shared-pull"

// pullShared brings, before the session reads them, what the user's other computers
// saved in the shared notes: at most every SharedPullEvery, within SharedPullLimit.
// It never fails the start: what it could not do is recorded, and sharedNote says it.
func pullShared(c *config.Config, cfgDir string) {
	if backup.SharedBackup(cfgDir) == "" {
		return
	}
	stamp := filepath.Join(cfgDir, sharedPullStamp)
	if info, err := os.Stat(stamp); err == nil && Now().Sub(info.ModTime()) < SharedPullEvery {
		return
	}
	_ = os.WriteFile(stamp, nil, 0o600)
	_ = os.Chtimes(stamp, Now(), Now())
	host := config.ComputerName(cfgDir)
	backup.RecordStatusWarning(cfgDir, backup.SharedStatus, backup.PullShared(c, host, SharedPullLimit), "", Now())
}

// PreToolUse runs the guard on a shell command (Bash, or Monitor, which runs a command
// in the background and is checked the same way) or on the text of a file write, and
// blocks PowerShell commands, which the guard cannot read. A Monitor that opens a
// WebSocket has no command and runs no program, so it goes through. A tool that saves
// what every session answers to (memoryTools) asks first when the user wants that.
func PreToolUse(in io.Reader, out io.Writer, cfgDir string) error {
	return PreToolUseFor(in, out, cfgDir, ClaudeCode)
}

// Client is the program that runs the guard's hook.
type Client int

const (
	// ClaudeCode can show the user the question an "ask" opens.
	ClaudeCode Client = iota
	// Codex runs a command whose hook says "ask" without asking anyone (measured with
	// Codex CLI 0.170.0), so there everything the guard would ask about is refused.
	// Codex leaves no mark of itself in the hook's input or environment: whoever
	// registers the hook says it is Codex (`augmented-brain hook pre-tool-use codex`).
	Codex
)

// PreToolUseFor is PreToolUse for the given client. Codex's apply_patch, a tool or a
// shell command, is checked as a write of every file it names.
func PreToolUseFor(in io.Reader, out io.Writer, cfgDir string, client Client) error {
	i, ok := readChecked(in)
	noPrompt := client == Codex || i.PermissionMode == "bypassPermissions"
	if tool := memoryTool(i.ToolName); ok && tool != "" {
		decision, reason := trustDecision(cfgDir, language(cfgDir), i, tool, noPrompt)
		if decision == "" {
			return nil
		}
		return write(out, output{HookSpecificOutput: specific{HookEventName: "PreToolUse",
			PermissionDecision: decision, PermissionDecisionReason: "augmented brain: " + reason}})
	}
	p := policy(cfgDir, i.Cwd)
	// In bypassPermissions Claude Code may skip the dialog an "ask" opens, so whatever
	// the guard would ask about is refused there instead: none of it may go without the
	// user's yes.
	p.NoPrompt = noPrompt
	var d guard.Decision
	switch {
	case !ok:
		d = guard.Decision{Verdict: guard.Deny, Reason: i18n.T(p.Lang, "guard.unreadable")}
	default:
		d = toolDecision(p, i)
	}
	if p.NoPrompt && d.Verdict == guard.Ask {
		// The docs do not promise the dialog there, and Claude Code 2.1.325 was seen
		// running a command whose hook said "ask" without showing it.
		key := "guard.noprompt"
		if client == Codex {
			key = "guard.codex.noprompt"
		}
		d = guard.Decision{Verdict: guard.Deny, Reason: i18n.T(p.Lang, key, d.Reason)}
	}
	if ok && i.ToolName == "Bash" && d.Verdict != guard.Deny {
		if command, isText := i.ToolInput["command"].(string); isText {
			markOutward(cfgDir, i, command)
		}
	}
	decision := map[guard.Verdict]string{guard.Deny: "deny", guard.Ask: "ask"}[d.Verdict]
	if decision == "" {
		return nil
	}
	return write(out, output{HookSpecificOutput: specific{HookEventName: "PreToolUse",
		PermissionDecision: decision, PermissionDecisionReason: "augmented brain: " + d.Reason}})
}

// toolCases are the tools of Claude Code toolDecision checks; the plugin's PreToolUse
// matcher names the same ones (a test compares them). It also checks Codex's
// apply_patch, which Claude Code does not have.
var toolCases = []string{"Bash", "Monitor", "PowerShell", "Read", "Grep", "Write", "Edit", "MultiEdit", "NotebookEdit"}

// toolDecision is the guard's answer to one tool call. A call whose command or path is
// there but is not text, or a Bash call with no command, is refused: a new shape of
// call from Claude Code must not switch the guard off without anyone noticing.
func toolDecision(p guard.Policy, i input) guard.Decision {
	unreadable := guard.Decision{Verdict: guard.Deny, Reason: i18n.T(p.Lang, "guard.unreadable")}
	// text is the field key of the call: ok is false when it is there but not text.
	text := func(key string) (string, bool) {
		v, there := i.ToolInput[key]
		if !there {
			return "", true
		}
		s, isText := v.(string)
		return s, isText
	}
	switch i.ToolName {
	case "Bash", "Monitor":
		cmd, ok := text("command")
		if _, there := i.ToolInput["command"]; !ok || !there && i.ToolName == "Bash" {
			return unreadable // a Monitor with no command watches a WebSocket: nothing runs
		}
		d := p.Command(cmd)
		if strings.Contains(cmd, patchBegin) {
			// Codex runs apply_patch named in a shell command itself.
			pd, ok := patchDecision(p, shellPatchDir(i.Cwd, cmd), cmd)
			if !ok {
				return unreadable
			}
			if stricter(pd, d) {
				d = pd
			}
		}
		return d
	case "apply_patch":
		patch, ok := text("command")
		if !ok {
			return unreadable
		}
		d, ok := patchDecision(p, i.Cwd, patch)
		if !ok {
			return unreadable
		}
		return d
	case "PowerShell":
		cmd, ok := text("command")
		if _, there := i.ToolInput["command"]; !ok || !there {
			return unreadable
		}
		return p.PowerShellCommand(cmd)
	case "Read", "Grep":
		key := map[string]string{"Read": "file_path", "Grep": "path"}[i.ToolName]
		path, ok := text(key)
		if !ok {
			return unreadable
		}
		return p.ReadFile(path)
	case "Write", "Edit", "MultiEdit", "NotebookEdit":
		path, ok := text("file_path")
		notebook, ok2 := text("notebook_path")
		if !ok || !ok2 {
			return unreadable
		}
		if path == "" {
			path = notebook
		}
		return p.WriteFile(path, written(i.ToolInput))
	}
	return guard.Decision{}
}

// Getenv reads the hook's environment, which the assistant's commands inherit; tests
// replace it.
var Getenv = os.Getenv

// policy is what the guard applies to a command run in dir: the production profiles and
// untouchable hosts of the whole machine (every space's lists too), the repositories
// every space lets the assistant commit in, the AWS profile the command inherits, and
// what else it inherits that changes which repository gh or glab work on.
// When the configuration exists but cannot be read, the guard is told, so it asks
// before every command those lists would cover instead of letting them through unseen.
func policy(cfgDir, dir string) guard.Policy {
	// The configuration's language when it loads; the system's when it does not.
	p := guard.Policy{Cwd: dir, Env: map[string]string{}, Lang: i18n.FromEnv()}
	for _, k := range []string{"AWS_PROFILE", "AWS_DEFAULT_PROFILE",
		"GH_REPO", "GH_HOST", "GITLAB_REPO", "GITLAB_HOST", "GIT_DIR", "GIT_WORK_TREE"} {
		if v := Getenv(k); v != "" {
			p.Env[k] = v
		}
	}
	c, _, err := load(cfgDir, dir)
	switch {
	case errors.Is(err, config.ErrNotFound) && !leftovers(cfgDir):
		// Not set up yet: no lists to apply.
	case err != nil:
		p.ConfigProblem = err.Error()
	default:
		p.ProductionAWSProfiles, p.UntouchableHosts = c.GuardLists()
		p.GitAllowedRepos, p.GitAskRepos = c.GitLists()
		roots, _ := c.RootExceptions()
		for _, r := range roots {
			p.RootAsk = append(p.RootAsk, guard.RootException{Host: r.Host, Until: r.Until})
		}
		p.Hostname, _ = os.Hostname()
		p.Lang = c.Language
		if g, err := config.LoadGuard(cfgDir); err != nil {
			// The untouchable repositories are unknown, and so is whether the rest
			// was left as the user meant: everything the lists cover asks.
			p.ConfigProblem = err.Error()
			p.GuardProblem = err.Error()
		} else {
			p.UntouchableRepos = g.UntouchableRepos
			seal, err := state.ReadSeal(cfgDir)
			switch {
			case err != nil:
				p.ConfigChanged = true
				p.SealProblem = err.Error()
			case seal != "" && seal != c.GuardFingerprint(g):
				p.ConfigChanged = true
			case seal != "" && g.OnlySpaces() && !c.InSpace(dir):
				// Keeping to the spaces, as the user accepted (the seal holds reach).
				p.Outside, p.SpaceDirs = true, c.SpaceDirs()
			}
		}
	}
	// One resolver for the call: these files share a few folders, resolved once.
	var r paths.Resolver
	p.Protected = protectedFiles(&r, cfgDir, dir, p.Outside)
	p.ProtectedDirs = protectedDirs(&r)
	p.Hidden, p.ConfigDirs = hiddenFiles(&r, cfgDir)
	return p
}

// leftovers says whether cfgDir holds what only a set-up configuration writes (the
// guard's lists, its state, its history) though config.toml is gone: that is a broken
// configuration, not one never set up, and the guard asks instead of applying nothing.
func leftovers(cfgDir string) bool {
	for _, f := range []string{config.GuardFile, "state", "history"} {
		if _, err := os.Stat(filepath.Join(cfgDir, f)); err == nil {
			return true
		}
	}
	return false
}

// written collects the text a write would put in the file: every string in the tool's
// input except the path and the text being replaced.
func written(v any) string {
	var parts []string
	var walk func(key string, v any)
	walk = func(key string, v any) {
		switch x := v.(type) {
		case string:
			if key != "file_path" && key != "notebook_path" && key != "old_string" {
				parts = append(parts, x)
			}
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				walk(k, x[k])
			}
		case []any:
			for _, e := range x {
				walk(key, e)
			}
		}
	}
	walk("", v)
	out := ""
	for _, p := range parts {
		out += p + "\n"
	}
	return out
}

// protectedFiles are the files the assistant does not change on its own: the guard's
// configuration, and Claude Code's and Codex's settings (yours and the project's), where
// a line can switch the plugin or the hook, and so the guard, off.
func protectedFiles(r *paths.Resolver, cfgDir, dir string, outside bool) []string {
	var list []string
	if cfgDir != "" { // unknown: never a file of the current folder in its place
		list = []string{filepath.Join(cfgDir, config.FileName), filepath.Join(cfgDir, config.GuardFile),
			filepath.Join(cfgDir, config.SecretsFile), filepath.Join(cfgDir, "remote.toml"),
			filepath.Join(cfgDir, config.SessionFile)}
		// The record of the lists the user last saw: written by hand, it would
		// accept lists changed outside the panel.
		list = append(list, filepath.Join(cfgDir, state.Dir, state.SealFile))
		// The answers to the MCP servers' questions: written by hand, a yes would open a
		// call the user never accepted.
		list = append(list, filepath.Join(cfgDir, state.Dir, state.QuestionsFile))
		// The plugin's marketplace: Claude Code copies the plugin from it.
		for _, f := range claudecode.Files() {
			list = append(list, filepath.Join(claudecode.LocalDir(cfgDir), filepath.FromSlash(f)))
		}
	}
	if home, err := paths.Home(); err == nil {
		for _, f := range []string{"settings.json", "settings.local.json"} {
			list = append(list, filepath.Join(home, ".claude", f))
		}
		// Which plugins Claude Code loads, and from where.
		for _, f := range []string{"installed_plugins.json", "known_marketplaces.json"} {
			list = append(list, filepath.Join(home, ".claude", "plugins", f))
		}
		// Claude Code's own file, where the answers to its trust question are: written
		// by the assistant, it would trust a repository the user never accepted, and
		// its settings and hooks would run unasked.
		list = append(list, filepath.Join(home, ".claude.json"))
		// The program the hooks run: they put ~/.local/bin first in their PATH.
		list = append(list, filepath.Join(home, ".local", "bin", programName()))
	}
	// Codex's settings and hooks, where a line can switch the guard off there: in
	// ~/.codex, and in the folder CODEX_HOME moves them to (both, as the next Codex
	// started may not have the same CODEX_HOME).
	var codexHomes []string
	if home, err := paths.Home(); err == nil {
		codexHomes = append(codexHomes, filepath.Join(home, ".codex"))
	}
	if h := Getenv("CODEX_HOME"); h != "" {
		codexHomes = append(codexHomes, h)
	}
	for _, h := range codexHomes {
		list = append(list, filepath.Join(h, "config.toml"), filepath.Join(h, "hooks.json"))
	}
	if exe, err := os.Executable(); err == nil {
		list = append(list, exe) // the program running this hook, wherever it is
	}
	for _, f := range []string{".claude/settings.json", ".claude/settings.local.json", ".codex/config.toml", ".codex/hooks.json"} {
		if outside {
			break // the project's own settings are the user's business outside the spaces
		}
		list = append(list, filepath.Join(dir, filepath.FromSlash(f)))
	}
	for i, f := range list {
		if resolved, err := r.Resolve(f); err == nil {
			list[i] = resolved
		}
	}
	return list
}

// protectedDirs are the folders whose every file is protected: Claude Code's copy of
// the plugin, one folder per version, where it reads the hooks that are the guard.
func protectedDirs(r *paths.Resolver) []string {
	home, err := paths.Home()
	if err != nil {
		return nil
	}
	d := filepath.Join(home, ".claude", "plugins", "cache", claudecode.MarketplaceName)
	if resolved, err := r.Resolve(d); err == nil {
		d = resolved
	}
	return []string{d}
}

// programName is the program's file name on this system.
func programName() string {
	if runtime.GOOS == "windows" {
		return "augmented-brain.exe"
	}
	return "augmented-brain"
}

// hiddenFiles are the files the assistant never reads (the panel's token file) and the
// ways a command can write the configuration folder.
func hiddenFiles(r *paths.Resolver, cfgDir string) (hidden, dirs []string) {
	if cfgDir == "" {
		return nil, []string{".config/augmented-brain", "AB_CONFIG_DIR"}
	}
	f := filepath.Join(cfgDir, "panel.json")
	if resolved, err := r.Resolve(f); err == nil {
		f = resolved
	}
	dirs = []string{cfgDir, paths.Tilde(cfgDir), ".config/augmented-brain", "AB_CONFIG_DIR"}
	return []string{f}, dirs
}

// unknownSettingsNote, at the start of a session, has the assistant tell the user about
// settings of guard.toml or session.toml this program ignores: a misspelled one does
// nothing, and nothing else would say so. Every session, until the file is corrected.
func unknownSettingsNote(c *config.Config, cfgDir string) string {
	var note string
	for _, f := range config.UnknownByFile(c.Language, config.UnknownSettings(cfgDir)) {
		note += "\n" + i18n.T(c.Language, "hook.unknownsettings", f[0], f[1]) + " " + session.TellUserLine(c.Language) + ", " +
			i18n.T(c.Language, "hook.unknownsettings.fix", paths.Tilde(filepath.Join(cfgDir, f[0]))) + "\n"
	}
	return note
}

// guardSealNote compares the guard's lists with the ones the user last saw and says so
// when they differ. Only a session the user starts (source startup, or none from an
// earlier Claude Code) takes the current lists as the ones the user knows from now on,
// and then the user hears it directly, not through the assistant. A compaction, /clear,
// a resume or a fork is not the user looking: the lists stay unsealed and the guard
// keeps asking before a commit, push or merge until the user accepts them in the panel.
// Nor is a session a program started (launched: `augmented-brain session start`, or
// any `claude --bg`): it comes as startup too, and a session that changed the lists
// and then started another would have them taken (measured on 10-dic).
func guardSealNote(c *config.Config, cfgDir, source string, launched bool) string {
	g, err := config.LoadGuard(cfgDir)
	if err != nil {
		return ""
	}
	cur := c.GuardFingerprint(g)
	old, err := state.ReadSeal(cfgDir)
	if err != nil {
		return "\n" + i18n.T(c.Language, "hook.seal.unread", err) + " " + session.TellUserLine(c.Language) + ".\n"
	}
	if old == cur {
		return ""
	}
	if old == "" {
		_ = state.WriteSeal(cfgDir, cur) // the first time: nothing to compare
		return ""
	}
	if (source != "" && source != "startup") || launched {
		return "\n" + i18n.T(c.Language, "hook.seal.kept") + " " + session.TellUserLine(c.Language) + ".\n"
	}
	if err := state.WriteSeal(cfgDir, cur); err != nil {
		return "\n" + i18n.T(c.Language, "hook.seal.unwritten", err) + " " + session.TellUserLine(c.Language) + ".\n"
	}
	_ = state.AddGuardNotice(cfgDir, i18n.T(c.Language, "hook.seal.startnotice"), time.Now())
	return "\n" + i18n.T(c.Language, "hook.seal.taken") + " " + session.TellUserLine(c.Language) + ".\n"
}

// GOOS is the system the hook runs on; tests change it.
var GOOS = runtime.GOOS

// launcherNote tells every session that `augmented-brain session start` exists and how
// to use it, so it never tells the user there is no way to open a session for a task.
// Only where the launcher runs: Linux and Windows (remote.System.CanLaunch).
func launcherNote(c *config.Config) string {
	if GOOS != "linux" && GOOS != "windows" {
		return ""
	}
	return "\n" + i18n.T(c.Language, "hook.launcher") + "\n"
}
