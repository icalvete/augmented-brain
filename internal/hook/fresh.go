package hook

import (
	"io"
	"path/filepath"
	"time"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/fresh"
	"github.com/icalvete/augmented-brain/internal/i18n"
)

// FreshWait is the most UserPromptSubmit waits for the notes lock before telling the
// session what changed: the user is waiting for the answer. When a tool or a backup
// holds it for longer, the check is left for the next message.
var FreshWait = 500 * time.Millisecond

// freshBaseline records every task of the space as seen by this Claude process, right
// before the session is given the index (package fresh). A resumed or compacted
// session keeps the tasks it had touched; a new, cleared or forked one starts afresh.
// The caller holds the notes lock (startWork).
func freshBaseline(s *config.Space, i input, cfgDir string) {
	key := fresh.HookKey(Getenv)
	if key == "" || s == nil {
		return
	}
	now := Now()
	fresh.Prune(cfgDir, now)
	keep := i.Source == "resume" || i.Source == "compact"
	_ = fresh.Baseline(cfgDir, key, i.SessionID, fresh.SpaceOf(s.Name, s.Memory), now, keep)
}

// UserPromptSubmit runs before the assistant answers a message (the user's, another
// session's, a background task's): it tells the assistant which tasks changed outside
// this session since it last looked, so it does not act on an index read hours ago.
// It also says, to both, when the keychain is locked (KeychainLocked): a session that
// started with it open would not know. It never blocks the message: any problem means
// nothing is said.
func UserPromptSubmit(in io.Reader, out io.Writer, cfgDir string) error {
	i := read(in)
	c, s, err := load(cfgDir, i.Cwd)
	if err != nil || quiet(cfgDir, c, i.Cwd) {
		return nil
	}
	notice := userNotice(c.Language, cfgDir)
	locked := KeychainLocked(c.Language)
	if locked != "" {
		notice = joinNonEmpty(i18n.T(c.Language, "hook.keychain.locked"), notice)
	}
	say := func(text string) error {
		text = joinNonEmpty(locked, text)
		if text == "" && notice == "" {
			return nil
		}
		o := output{SystemMessage: notice}
		if text != "" {
			o.HookSpecificOutput = specific{HookEventName: "UserPromptSubmit", AdditionalContext: text}
		}
		return write(out, o)
	}
	return say(freshNews(cfgDir, c.Language, s, launchedTask(cfgDir, i), FreshWait))
}

// FreshToolWait is the most a tool's end waits for the notes lock: it runs after every
// command, so it gives up sooner than a prompt does.
var FreshToolWait = 100 * time.Millisecond

// freshNews says which tasks changed outside this session since it last looked, and
// marks them seen: "" when none did, or when it cannot tell within wait.
func freshNews(cfgDir, lang string, s *config.Space, own string, wait time.Duration) string {
	key := fresh.HookKey(Getenv)
	if key == "" || s == nil {
		return ""
	}
	unlock, err := filelock.LockWithin(filepath.Join(cfgDir, backup.NotesLock), wait)
	if err != nil {
		return ""
	}
	r, err := fresh.CheckOwn(cfgDir, key, fresh.SpaceOf(s.Name, s.Memory), Now(), own)
	unlock()
	if err != nil {
		return ""
	}
	return fresh.Text(lang, r)
}

// freshAfterTool is freshNews for a session at work: it hears that its tasks changed
// (what the dispatch brought, another session's note) within the turn, not only at the
// person's next message.
func freshAfterTool(i input, cfgDir string) string {
	c, s, err := load(cfgDir, i.Cwd)
	if err != nil || quiet(cfgDir, c, i.Cwd) {
		return ""
	}
	return freshNews(cfgDir, c.Language, s, launchedTask(cfgDir, i), FreshToolWait)
}
