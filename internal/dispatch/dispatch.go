// Package dispatch brings what comes in by mail and Jira to the task it is about.
//
// The program hands out; a model only reads and sorts. A short Claude with nothing but
// the reading tools of the user's connectors looks at what came in since the last pass
// and answers in a fixed shape: each message goes to a task, to the inbox or nowhere
// (package classify.go). This package checks that answer and decides what is written:
// a task it names must exist and be alive, a message handed out once is never handed
// out again, and a Jira issue and the mail that tells of it are one thing. Whoever
// reads someone else's text can therefore write nothing and send nothing: the worst a
// hostile message does is end up noted in the wrong task.
//
// What was already seen lives in the configuration folder, never in the notes, as the
// waits of package replywait do: losing this machine loses the place, never a task.
package dispatch

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// File is the state's file, in the state folder of the configuration folder.
const File = "dispatch.json"

// The channels a pass can look at.
const (
	Gmail = "gmail"
	Jira  = "jira"
)

// Channels are every channel, in the order they are told.
var Channels = []string{Gmail, Jira}

// Where a message goes.
const (
	ToTask  = "task"
	ToInbox = "inbox"
	ToNone  = "none"
)

// MaxSummary bounds what is written of a message: it is someone else's text, retold
// by a model, and a journal is not an archive of a mailbox.
const MaxSummary = 300

// MaxItems bounds how many messages one pass hands out: a first pass, or one after a
// long silence, must not bury the tasks.
const MaxItems = 40

// keep is how long a message handed out is remembered. The pass asks only for what
// came after the last one, so an old message comes back only by mistake.
const keep = 30 * 24 * time.Hour

// overlap is how far before the last pass the next one looks: a message can reach the
// mailbox a little after its own date.
const overlap = 10 * time.Minute

// Item is one message, as the model answers it.
type Item struct {
	Channel string `json:"channel"`
	// Ref is what the channel calls it: a thread of Gmail, the key of a Jira issue.
	Ref  string `json:"ref"`
	From string `json:"from"`
	// When is its date, RFC 3339.
	When  string `json:"when"`
	Route string `json:"route"`
	// Space and Task say where: the task for ToTask, the space of the inbox for ToInbox.
	Space string `json:"space,omitempty"`
	Task  string `json:"task,omitempty"`
	// Issue is the Jira issue a message is about, also when it came by mail.
	Issue   string `json:"issue,omitempty"`
	Summary string `json:"summary"`
}

// Answer is what the model answers for one pass.
type Answer struct {
	Items []Item `json:"items"`
	// Errors are the channels it could not read, and why, in its words.
	Errors []string `json:"errors"`
}

// Task is a live task, as the model is told of it and as an answer is checked.
type Task struct {
	Space, ID, Title, Summary, WaitingOn string
}

// State is what a computer remembers between passes.
type State struct {
	// Since is when the last pass that read every channel started.
	Since time.Time `json:"since"`
	// Seen are the messages handed out, by key, with when.
	Seen map[string]time.Time `json:"seen,omitempty"`
	// Last tells the last pass, for `dispatch status`.
	Last Pass `json:"last"`
	// Told is the problem the user was last told of, so each is told once.
	Told string `json:"told,omitempty"`
}

// Pass is what one pass did.
type Pass struct {
	At      time.Time `json:"at"`
	Tasks   int       `json:"tasks"`
	Inbox   int       `json:"inbox"`
	Problem string    `json:"problem,omitempty"`
}

// Key names a message once and for all: the channel, what it calls it and its date to
// the minute, so a new message in a thread already seen is a new one. A date that
// cannot be read is kept as written.
func (i Item) Key() string {
	when := strings.TrimSpace(i.When)
	if t, err := time.Parse(time.RFC3339, when); err == nil {
		when = t.UTC().Format("2006-01-02T15:04")
	}
	return i.Channel + ":" + strings.TrimSpace(i.Ref) + "@" + when
}

// From is the date a pass asks from: a little before the last one, or a day back the
// first time.
func (s State) From(now time.Time) time.Time {
	if s.Since.IsZero() {
		return now.Add(-24 * time.Hour)
	}
	return s.Since.Add(-overlap)
}

// Sort checks an answer against the live tasks and what was seen, and gives what is to
// be written: nothing seen before, nothing for nowhere, one entry for a Jira issue told
// twice, and never more than MaxItems. A task that does not exist sends its message to
// the inbox; a space that does not exist, to the inbox of def. A Jira issue that one
// live task names in its title or summary goes to that task, whatever the model said
// (unless it said nowhere): the model sometimes misses it. keys are the messages
// to remember, written or not.
func Sort(a Answer, tasks []Task, spaces []string, def string, seen map[string]time.Time) (out []Item, keys []string) {
	live := map[string]bool{}
	for _, t := range tasks {
		live[t.Space+"\x00"+t.ID] = true
	}
	byIssue := map[string]int{} // the place in out of the entry of an issue
	for _, it := range a.Items {
		it.Channel = strings.ToLower(strings.TrimSpace(it.Channel))
		if !slices.Contains(Channels, it.Channel) || strings.TrimSpace(it.Ref) == "" {
			continue // not something a pass asks for
		}
		key := it.Key()
		if _, ok := seen[key]; ok || slices.Contains(keys, key) {
			continue
		}
		keys = append(keys, key)
		it.Issue = strings.ToUpper(strings.TrimSpace(it.Issue))
		if it.Issue == "" && it.Channel == Jira {
			it.Issue = strings.ToUpper(strings.TrimSpace(it.Ref))
		}
		if t, ok := named(it.Issue, tasks); ok && it.Route != ToNone {
			// A task that names the issue is its task: the model's guess does not count.
			it.Route, it.Space, it.Task = ToTask, t.Space, t.ID
		}
		switch it.Route {
		case ToTask:
			if !live[it.Space+"\x00"+it.Task] {
				it.Route, it.Task = ToInbox, ""
			}
		case ToInbox:
			it.Task = ""
		default:
			continue
		}
		if !slices.Contains(spaces, it.Space) {
			it.Space = def
		}
		it.From, it.Summary = oneLine(it.From, 80), oneLine(it.Summary, MaxSummary)
		if it.Issue != "" {
			where := it.Issue + "\x00" + it.Route + "\x00" + it.Space + "\x00" + it.Task
			if at, ok := byIssue[where]; ok {
				// The mail tells what changed; the issue only that it did.
				if it.Channel == Gmail && out[at].Channel == Jira {
					out[at].From, out[at].Summary, out[at].When = it.From, it.Summary, it.When
				}
				continue
			}
			byIssue[where] = len(out)
			it.Channel, it.Ref = Jira, it.Issue
		}
		if len(out) < MaxItems {
			out = append(out, it)
		}
	}
	return out, keys
}

// issueKey is what a Jira key looks like: SUP-22, ABC2-7.
var issueKey = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,9}-[0-9]{1,7}$`)

// named is the one live task whose title or summary names the Jira issue key as a word;
// ok is false when none does, or more than one.
func named(key string, tasks []Task) (Task, bool) {
	if !issueKey.MatchString(key) {
		return Task{}, false
	}
	word := regexp.MustCompile(`(?i)(^|[^A-Za-z0-9-])` + regexp.QuoteMeta(key) + `($|[^A-Za-z0-9-]|-[^0-9])`)
	var found []Task
	for _, t := range tasks {
		if word.MatchString(t.Title + " \x00 " + t.Summary) {
			found = append(found, t)
		}
	}
	if len(found) != 1 {
		return Task{}, false
	}
	return found[0], true
}

// oneLine is text in one line, cut to max runes.
func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max]) + "…"
	}
	return s
}

// Remember adds keys to what was seen, at now, and forgets what is older than keep.
func (s *State) Remember(keys []string, now time.Time) {
	if s.Seen == nil {
		s.Seen = map[string]time.Time{}
	}
	for k, at := range s.Seen {
		if now.Sub(at) > keep {
			delete(s.Seen, k)
		}
	}
	for _, k := range keys {
		s.Seen[k] = now
	}
}

// Problem is the errors of an answer in one line, the same for the same errors, so a
// problem that lasts is told once.
func Problem(errs []string) string {
	var out []string
	for _, e := range errs {
		if e = oneLine(e, 200); e != "" && !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	sort.Strings(out)
	return strings.Join(out, "; ")
}

func path(dir string) string { return filepath.Join(dir, "state", File) }

// Load reads the state; a missing file is an empty one.
func Load(dir string) (State, error) {
	var s State
	b, err := os.ReadFile(path(dir))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return State{}, err
	}
	return s, nil
}

// Save writes the state (0600, replacing the file in one step).
func Save(dir string, s State) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path(dir)), 0o700); err != nil {
		return err
	}
	return paths.WriteAtomic(path(dir), append(b, '\n'), 0o600)
}

// Forget removes the state; a missing file is no error.
func Forget(dir string) error {
	err := os.Remove(path(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Lock holds the passes of this computer apart: a pass that takes longer than the
// timer's turn must not be joined by a second one. busy is true when another holds it.
func Lock(dir string) (unlock func(), busy bool, err error) {
	unlock, err = filelock.LockWithin(path(dir)+".lock", 0)
	if errors.Is(err, filelock.ErrBusy) {
		return nil, true, nil
	}
	return unlock, false, err
}
