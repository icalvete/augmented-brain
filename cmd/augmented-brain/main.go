// Command augmented-brain sets up and runs augmented brain: memory, method and
// a guard for AI coding assistants.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/icalvete/augmented-brain/internal/confighistory"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/doctor"
	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/format"
	"github.com/icalvete/augmented-brain/internal/fresh"
	"github.com/icalvete/augmented-brain/internal/hook"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/mcpserver"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/reach"
	"github.com/icalvete/augmented-brain/internal/session"
	"github.com/icalvete/augmented-brain/internal/state"
	"github.com/icalvete/augmented-brain/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errOut, i18n.T(userLanguage(), "usage"))
		return 2
	}
	c, rest, ok := find(args)
	if !ok {
		l := userLanguage()
		fmt.Fprintf(errOut, "%s\n\n%s", i18n.T(l, "usage.unknown", args[0]), i18n.T(l, "usage"))
		return 2
	}
	// `panel stop --help` prints the command's help: nothing runs, and no configuration
	// is needed.
	if wantsHelp(rest) {
		name, _ := helpName(append(strings.Fields(c.name), rest...))
		fmt.Fprint(out, commandHelp(userLanguage(), name))
		return 0
	}
	if !keepsHistory(c.name) {
		return c.run(rest, in, out, errOut)
	}
	dir, err := config.Dir()
	if err != nil {
		return c.run(rest, in, out, errOut)
	}
	// What changed before (by hand) and what the command changes are two versions.
	_, _ = confighistory.Record(dir, confighistory.ByOutside, "")
	code := c.run(rest, in, out, errOut)
	_, _ = confighistory.Record(dir, confighistory.ByCommand, c.name)
	return code
}

// keepsHistory says whether a command may change the configuration, so its change is
// kept as a version. The panel, the MCP server and the hooks keep their own; the rest
// only read it.
func keepsHistory(name string) bool {
	switch name {
	case "mcp", "hook", "panel serve", "version", "help", "doctor", "config history", "config restore":
		return false
	}
	return true
}

// userLanguage is the language of the configuration, or the system's when there is
// none yet.
func userLanguage() string {
	if dir, err := config.Dir(); err == nil {
		if c, err := config.Load(dir); err == nil {
			return c.Language
		}
	}
	return i18n.FromEnv()
}

// parseArgs reads fs's flags wherever they are among args (Go's flag package stops at
// the first argument that is not a flag, and would leave the rest unread without a
// word) and returns the other arguments, up to max of them. More than max is an error,
// said in errOut: an argument is never ignored in silence.
func parseArgs(fs *flag.FlagSet, args []string, max int, errOut io.Writer) ([]string, bool) {
	var rest []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, false
		}
		if fs.NArg() == 0 {
			break
		}
		rest, args = append(rest, fs.Arg(0)), fs.Args()[1:]
	}
	if len(rest) > max {
		fmt.Fprintln(errOut, i18n.T(userLanguage(), "args.extra", strings.Join(rest[max:], " ")))
		return nil, false
	}
	return rest, true
}

// loadConfig loads the configuration, or says why it cannot (with what to run when
// there is none yet).
func loadConfig(errOut io.Writer) (*config.Config, bool) {
	dir, err := config.Dir()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return nil, false
	}
	c, err := config.Load(dir)
	if errors.Is(err, config.ErrNotFound) {
		fmt.Fprintln(errOut, i18n.T(i18n.FromEnv(), "config.missing", err))
		return nil, false
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		return nil, false
	}
	return c, true
}

// currentSpace loads the configuration and finds the space of the working folder, or
// the default space when the folder is outside every space.
func currentSpace(errOut io.Writer) (*config.Config, *config.Space, bool) {
	c, ok := loadConfig(errOut)
	if !ok {
		return nil, nil, false
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return nil, nil, false
	}
	// The same space the hooks and the MCP server use: the default space outside every
	// work folder.
	s, _ := c.SpaceAt(wd)
	if s == nil {
		fmt.Fprintln(errOut, i18n.T(c.Language, "space.none", wd, strings.Join(c.SpaceNames(), ", ")))
		return c, nil, false
	}
	return c, s, true
}

func cmdSpace(out, errOut io.Writer) int {
	c, s, ok := currentSpace(errOut)
	if !ok {
		return 1
	}
	fmt.Fprintln(out, i18n.T(c.Language, "space.show", s.Name, s.Memory))
	return 0
}

func cmdCheck(out, errOut io.Writer) int {
	c, s, ok := currentSpace(errOut)
	if !ok {
		return 1
	}
	// It may move notes to a new format and rebuild indexes: not while a session writes.
	unlock, err := filelock.Lock(filepath.Join(c.Dir, backup.NotesLock))
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	defer unlock()
	if err := brain.MoveSecrets(c.Dir); err != nil {
		fmt.Fprintln(errOut, err)
	}
	if paths.Exposed(s.Memory) {
		if err := paths.Private(s.Memory); err != nil {
			fmt.Fprintln(errOut, err)
		} else {
			fmt.Fprintln(out, i18n.T(c.Language, "check.private", paths.Tilde(s.Memory)))
		}
	}
	if r, err := format.EnsureNotes(s.Memory, c.Dir, s.Name, c.Language, time.Now()); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	} else if r.Migrated() {
		fmt.Fprintln(out, i18n.T(c.Language, "check.format", r.From, r.To, strings.Join(r.Done, "; "), paths.Tilde(r.Copy)))
	}
	shared, fine := checkShared(c, out, errOut)
	if shared == nil {
		return 1
	}
	m, problems, err := memory.Load(s.Memory, shared)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	for _, p := range problems {
		fmt.Fprintln(out, "  ✗", p.Text(c.Language))
	}
	// Every file the backup takes, docs/ and the archive too, not only the notes.
	if found, err := backup.Secrets(s.Memory); err == nil {
		for _, f := range found {
			fmt.Fprintln(out, "  !", i18n.T(c.Language, "check.secret", f.Path, i18n.T(c.Language, "secret."+f.Kind)))
		}
	}
	if b, err := brain.Open(c, s); err == nil {
		// Tasks grown past the limit (by hand, or by an earlier program): their old
		// journal entries move to archive/journals/, as the tools do when they write.
		files, err := b.ArchiveJournals()
		for _, f := range files {
			fmt.Fprintln(out, i18n.T(c.Language, "check.journal", f))
		}
		if err != nil {
			fmt.Fprintln(errOut, err)
		}
		for _, x := range b.Mismatches() {
			fmt.Fprintln(out, "  !", i18n.T(c.Language, "check.repo", x.Note, x.Repo, strings.Join(tildes(s.WorkFolders), ", ")))
		}
	}
	fmt.Fprintln(out, i18n.T(c.Language, "check.summary", s.Name,
		i18n.Count(c.Language, "notes", len(m.Notes)), i18n.Count(c.Language, "problems", len(problems))))
	if len(problems) > 0 || !fine {
		return 1
	}
	// All notes are valid: bring the index up to date.
	if changed, err := m.WriteIndex(c.Language); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	} else if changed {
		fmt.Fprintln(out, i18n.T(c.Language, "check.rebuilt", memory.IndexFile))
	}
	return 0
}

// checkShared checks the shared notes, when there are any, as check does a space's, and
// returns them (nil when they cannot be read); fine is false when one is not valid.
func checkShared(c *config.Config, out, errOut io.Writer) (*memory.Memory, bool) {
	dir := c.SharedDir()
	if _, err := os.Stat(dir); err != nil {
		return &memory.Memory{Dir: dir, Notes: map[string]*memory.Note{}}, true
	}
	if r, err := format.EnsureNotes(dir, c.Dir, config.SharedFolder, c.Language, time.Now()); err != nil {
		fmt.Fprintln(errOut, err)
		return nil, false
	} else if r.Migrated() {
		fmt.Fprintln(out, i18n.T(c.Language, "check.format", r.From, r.To, strings.Join(r.Done, "; "), paths.Tilde(r.Copy)))
	}
	m, problems, err := memory.LoadShared(dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return nil, false
	}
	for _, p := range problems {
		fmt.Fprintln(out, "  ✗", p.Text(c.Language))
	}
	fmt.Fprintln(out, i18n.T(c.Language, "check.shared", paths.Tilde(dir),
		i18n.Count(c.Language, "notes", len(m.Notes)), i18n.Count(c.Language, "problems", len(problems))))
	if len(problems) > 0 {
		return m, false
	}
	if changed, err := m.WriteIndex(c.Language); err != nil {
		fmt.Fprintln(errOut, err)
		return nil, false
	} else if changed {
		fmt.Fprintln(out, i18n.T(c.Language, "check.rebuilt", paths.Tilde(filepath.Join(dir, memory.IndexFile))))
	}
	return m, true
}

func cmdDoctor(out, errOut io.Writer) int {
	dir, err := config.Dir()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	wd, _ := os.Getwd()
	checks := doctor.Run(doctor.Env{ConfigDir: dir, WorkDir: wd, Lang: i18n.FromEnv()})
	marks := map[doctor.Status]string{doctor.OK: "✓", doctor.Info: "·", doctor.Warning: "!", doctor.Failed: "✗"}
	for _, c := range checks {
		fmt.Fprintf(out, "%s %s\n", marks[c.Status], c.What)
		if c.Fix != "" {
			fmt.Fprintf(out, "    → %s\n", c.Fix)
		}
	}
	if doctor.Worst(checks) == doctor.Failed {
		return 1
	}
	return 0
}

// cmdMCP serves the tools over stdin and stdout. The assistant starts it in the folder
// it works in, which selects the space; the space is resolved again on every call.
func cmdMCP(errOut io.Writer) int {
	tasksOnly := os.Getenv("AB_MCP_TASKS_ONLY") == "1"
	open := func() (*brain.Brain, error) {
		dir, err := config.Dir()
		if err != nil {
			return nil, err
		}
		c, err := config.Load(dir)
		var newer *format.NewerError
		if errors.As(err, &newer) {
			return nil, err // it says to update; init would not help
		}
		if err != nil {
			// It did not load, so its language is unknown: the system's.
			return nil, fmt.Errorf("%w; %s", err, i18n.T(i18n.FromEnv(), "mcp.init"))
		}
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		if reach.Outside(dir, c, wd) {
			return nil, errors.New(i18n.T(c.Language, "mcp.outside", wd, strings.Join(c.SpaceNames(), ", ")))
		}
		s, _ := c.SpaceAt(wd)
		if tasksOnly {
			s = c.SpaceOf(wd) // no default space; its notes folder counts
		}
		if s == nil {
			return nil, errors.New(i18n.T(c.Language, "mcp.nospace", wd, strings.Join(c.SpaceNames(), ", ")))
		}
		return brain.Open(c, s)
	}
	lockFile := ""
	var opts []mcpserver.Option
	if dir, err := config.Dir(); err == nil {
		lockFile = filepath.Join(dir, backup.NotesLock)
		// Noted, so a newer program can tell which sessions still run this one.
		defer state.RegisterServer(dir, version.Version)()
		if !tasksOnly {
			opts = append(opts, mcpserver.WithFresh(dir, fresh.ServerKey(os.Getenv, os.Getppid())))
		}
	}
	if tasksOnly {
		opts = append(opts, mcpserver.WithTasksOnly())
	} else if p := telegramPath(); p != "" {
		// Telegram's tools exist only where its program is installed: whoever never
		// turned it on sees none.
		opts = append(opts, mcpserver.WithTelegram(p))
	}
	if err := mcpserver.New(open, lockFile, opts...).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

// hookEvent is a hook the plugin calls (`augmented-brain hook <name>`); part is the
// part of the session text session-start asks for, 0 for the others.
type hookEvent struct {
	name string
	run  func(in io.Reader, out io.Writer, dir string, part int) error
}

// hookEvents are every hook the command answers, in the order its usage names them.
var hookEvents = []hookEvent{
	{"session-start", func(in io.Reader, out io.Writer, dir string, part int) error {
		if os.Getenv("AB_CODEX_START_HOOK") == "1" {
			return hook.CodexStartPart(in, out, dir, part)
		}
		return hook.SessionStartPart(in, out, dir, part)
	}},
	{"pre-tool-use", func(in io.Reader, out io.Writer, dir string, _ int) error { return hook.PreToolUse(in, out, dir) }},
	{"user-prompt-submit", func(in io.Reader, out io.Writer, dir string, _ int) error { return hook.UserPromptSubmit(in, out, dir) }},
	{"stop", func(in io.Reader, out io.Writer, dir string, _ int) error { return hook.Stop(in, out, dir) }},
	{"post-compact", func(in io.Reader, _ io.Writer, dir string, _ int) error { return hook.PostCompact(in, dir) }},
	{"pre-mcp-call", func(in io.Reader, _ io.Writer, dir string, _ int) error { return hook.CallStarts(in, dir) }},
	{"pre-ask", func(in io.Reader, out io.Writer, dir string, _ int) error { return hook.AskStarts(in, out, dir) }},
	{"elicitation", func(in io.Reader, out io.Writer, dir string, _ int) error { return hook.Elicitation(in, out, dir) }},
	{"post-tool-use", func(in io.Reader, out io.Writer, dir string, _ int) error {
		return hook.ToolDone(in, out, dir, "PostToolUse")
	}},
	{"post-tool-use-failure", func(in io.Reader, out io.Writer, dir string, _ int) error {
		return hook.ToolDone(in, out, dir, "PostToolUseFailure")
	}},
	{"session-end", func(in io.Reader, _ io.Writer, dir string, _ int) error { return hook.SessionEnd(in, dir) }},
	// Not a hook of Claude Code: the session start runs it apart, to ask for the latest
	// version without making the session wait.
	{"update-check", func(_ io.Reader, _ io.Writer, dir string, _ int) error { return hook.UpdateCheck(dir) }},
}

// cmdHook answers a Claude Code hook. A hook must never break the assistant, so it
// exits 0 and reports problems on stderr, even when it fails inside (a panic). Two
// exceptions, both in pre-tool-use, where exit code 2 blocks the tool call: a deny or
// a question it could not write, and a call it cannot run at all.
func cmdHook(args []string, in io.Reader, out, errOut io.Writer) (code int) {
	defer func() {
		if r := recover(); r != nil {
			code = hookPanic(args, r, out, errOut)
		}
	}()
	part := 0 // session-start N: part N of the session text
	// session-start N codex: the start registered in Codex (AB_CODEX_START_HOOK=1 says
	// the same, for hooks written by hand before the word existed).
	codexStart := len(args) == 3 && args[0] == "session-start" && args[2] == "codex"
	if codexStart {
		args = args[:2]
	}
	if len(args) == 2 && args[0] == "session-start" {
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 1 {
			fmt.Fprintln(errOut, i18n.T(userLanguage(), "usage.hook.part", session.Parts))
			return 2
		}
		if n > session.Parts {
			// A plugin newer than this program asks for a part it does not have: an
			// empty one, so the session still starts with the others.
			fmt.Fprintln(out, `{"hookSpecificOutput":{"hookEventName":"SessionStart"}}`)
			return 0
		}
		part, args = n, args[:1]
	}
	// pre-tool-use codex: the guard registered in Codex, which cannot ask the user.
	codex := len(args) == 2 && args[0] == "pre-tool-use" && args[1] == "codex"
	if codex {
		args = args[:1]
	}
	if len(args) != 1 {
		names := make([]string, len(hookEvents))
		for i, e := range hookEvents {
			names[i] = e.name
		}
		fmt.Fprintln(errOut, i18n.T(userLanguage(), "usage.hook", strings.Join(names, "|")))
		return 2
	}
	i := slices.IndexFunc(hookEvents, func(e hookEvent) bool { return e.name == args[0] })
	if i < 0 {
		fmt.Fprintln(errOut, i18n.T(userLanguage(), "usage.hook.unknown", args[0]))
		return 2
	}
	guard := args[0] == "pre-tool-use"
	dir, err := config.Dir()
	if err != nil && !guard {
		// Nowhere to read or write: never a folder relative to where Claude runs.
		fmt.Fprintln(errOut, "augmented-brain hook:", err)
		return 0
	}
	// The guard runs with dir "": it then asks about everything its lists cover.
	run := hookEvents[i].run
	if codex {
		run = func(in io.Reader, out io.Writer, dir string, _ int) error {
			return hook.PreToolUseFor(in, out, dir, hook.Codex)
		}
	}
	if codexStart {
		run = func(in io.Reader, out io.Writer, dir string, part int) error {
			return hook.CodexStartPart(in, out, dir, part)
		}
	}
	if err := run(in, out, dir, part); err != nil {
		fmt.Fprintln(errOut, "augmented-brain hook:", err)
		if guard {
			return 2 // its answer did not reach Claude Code: block, never "no opinion"
		}
	}
	return 0
}

// hookPanic answers for a hook that failed inside: the trace goes to a file in the
// configuration's state folder, never to the assistant. pre-tool-use refuses the call
// in plain words; the other hooks say one line on stderr. Both exit 0, which Stop needs:
// its exit code 2 would make the assistant go on, again and again.
func hookPanic(args []string, r any, out, errOut io.Writer) int {
	trace := fmt.Sprintf("%s augmented-brain %s hook %s: %v\n\n%s", time.Now().Format(time.RFC3339), version.Version,
		strings.Join(args, " "), r, debug.Stack())
	logged := ""
	if dir, err := config.Dir(); err == nil {
		f := filepath.Join(dir, "state", "hook-panic.log")
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err == nil && paths.WriteAtomic(f, []byte(trace), 0o600) == nil {
			logged = f
		}
	}
	lang := i18n.FromEnv()
	func() {
		defer func() { _ = recover() }() // the configuration may be what fails
		lang = userLanguage()
	}()
	if len(args) > 0 && args[0] == "pre-tool-use" {
		reason := "augmented brain: " + i18n.T(lang, "hook.panic")
		if logged != "" {
			reason += " " + i18n.T(lang, "hook.panic.log", paths.Tilde(logged))
		}
		b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "PreToolUse",
			"permissionDecision": "deny", "permissionDecisionReason": reason}})
		if _, err := fmt.Fprintln(out, string(b)); err != nil {
			fmt.Fprintln(errOut, reason)
			return 2
		}
		return 0
	}
	fmt.Fprintf(errOut, "augmented-brain hook: %v %s\n", r, paths.Tilde(logged))
	return 0
}

// tildes writes each path under the home folder with ~, as a person reads it.
func tildes(ps []string) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = paths.Tilde(p)
	}
	return out
}
