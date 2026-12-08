// Package mcpserver serves the method to any assistant that speaks MCP.
//
// Each tool is a thin layer over package brain. The space is resolved on every call
// from the folder the assistant runs in, and the memory is read again, so edits made
// by hand between calls are never lost.
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/confighistory"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/fresh"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/remote"
	"github.com/icalvete/augmented-brain/internal/state"
	"github.com/icalvete/augmented-brain/internal/version"
)

// Instructions tell the assistant how to use the tools. They are sent once, when it
// connects.
const Instructions = `augmented brain keeps the user's memory: tasks, areas, knowledge and an inbox,
as Markdown files. Use these tools instead of editing those files by hand.

- Every piece of work is a task. It moves through definition, analysis, plan, execution,
  validation and closed, and the user approves each change of phase. Write what a
  phase settles in its section of the task (task_section).
- Keep the task current as you work: write what was done, what came out and what was
  decided in its journal (task_journal) at the moment it happens, not only when parking:
  a session can end at any time, and what is not in the note is lost. Keep its next
  step and who it waits on up to date (task_update).
- A part of a task that waits on someone else or goes at its own pace is a subtask
  (task_new with parent; one level only). Any other part is a step: a checkbox in the
  task's Plan (task_step).
- Before switching to other work, park the task (task_park) with the exact next step
  and rewritten essentials, so another session can resume it without re-reading
  everything.
- To resume a task, read it first (task_get), then check the real state of what it
  touches before trusting the note.
- Ideas and loose ends that are not a task go to the inbox (capture). "Remind me on
  Thursday" is a capture with remind_on; a date to check on a task is a watch date
  (task_update with watch_date and watch_what). Both come up at the start of the
  session from a week before their day.
- The weekly review empties the inbox and looks at stalled tasks: weekly_review lists
  what to go through; go through it with the user one item at a time (each capture
  becomes a task, goes to an area or knowledge, or is dropped), then call review_done
  with what was decided and the captures processed.
- What is worth keeping beyond a task becomes a reference or a lesson (knowledge_new).
  A way of working the user asks for becomes a rule (rule_new). When it holds in every
  part of their life (a lesson about a tool, how they like answers), save it as shared:
  every space sees it.
- Nothing is ever deleted: tasks are closed, not removed.
- Who the user is and how they like to work is their profile (profile_save).
- A space without a backup can lose everything with the machine: offer backup_setup.
- When the user names someone, look for them under People in the index. If they are
  not there and seem to matter, offer to remember them (person_save).`

// Resolver opens the brain of the space the assistant is working in.
type Resolver func() (*brain.Brain, error)

// opener opens the brain and returns the function that releases it.
type opener func() (*brain.Brain, func(), error)

// LockWait is the most a tool waits for the notes: a backup, an import or another
// session may hold them for long (N-08), and a tool that hangs leaves the assistant
// with nothing to tell the user. Tests shorten it.
var LockWait = 20 * time.Second

// errBusy is what a tool answers when the notes stayed held all LockWait.
var errBusy = errors.New("the notes are busy (a backup, an import or another session is writing them); nothing was changed: try again in a moment")

// then is work a tool does after it releases the notes: git, which may take minutes
// with the network down, never runs with the notes locked (N-08). What it returns goes
// at the end of the tool's answer.
type then func() (string, error)

// Option changes how New builds the server.
type Option func(*options)

type options struct {
	freshDir, freshKey string
	tasksOnly          bool
	telegram           string
}

// WithFresh has every tool that holds the notes lock tell the session which tasks
// changed outside it (package fresh), and record what the tool itself read or wrote.
// key names the Claude process the server belongs to; "" turns it off. The key also
// names the session whose active task the tools change (brain.Touched).
func WithFresh(cfgDir, key string) Option {
	return func(o *options) { o.freshDir, o.freshKey = cfgDir, key }
}

// TasksOnlyTools are the tools WithTasksOnly keeps: enough to carry a task through
// its phases in the space of the folder, and nothing that changes the rules, the
// profile, the guard's lists, the backup or another space.
var TasksOnlyTools = []string{"where_am_i", "pending", "task_new", "task_get", "task_park",
	"task_journal", "task_update", "task_step", "task_section"}

// WithTasksOnly limits the server to TasksOnlyTools, in the space of the folder only:
// a call that names another space is refused. The Codex integration uses it.
func WithTasksOnly() Option {
	return func(o *options) { o.tasksOnly = true }
}

type toolServer struct {
	*mcp.Server
	tasksOnly bool
}

// New builds the server with every tool. lockFile, when not empty, is shared by every
// augmented brain process of the user, so two assistant sessions never write at once.
func New(open Resolver, lockFile string, opts ...Option) *mcp.Server {
	var o options
	for _, f := range opts {
		f(&o)
	}
	// The SDK serves requests concurrently. Tools read and write the same files, so they
	// run one at a time: each call sees every change made by the calls before it.
	w := filelock.NewWriter(lockFile)
	locked := func() (*brain.Brain, func(), error) {
		release, err := w.LockWithin(LockWait)
		if errors.Is(err, filelock.ErrBusy) {
			return nil, nil, errBusy
		}
		if err != nil {
			return nil, nil, err
		}
		b, err := open()
		if err != nil {
			release()
			return nil, nil, err
		}
		// The same key names the session whose active task the tool's reads and
		// writes change (package state).
		b.Session = state.Who{Key: o.freshKey}
		if o.freshKey == "" {
			return b, release, nil
		}
		// Under the notes lock no one else writes: what changed before the tool came
		// from outside, and what changes during it is the tool's own.
		sp := fresh.SpaceOf(b.Space.Name, b.Mem.Dir)
		if r, err := fresh.Check(o.freshDir, o.freshKey, sp, time.Now()); err == nil {
			b.Fresh = fresh.Text(b.Language, r)
		}
		return b, func() {
			_ = fresh.Absorb(o.freshDir, o.freshKey, sp, time.Now(), b.Read())
			release()
		}, nil
	}
	// backup_setup runs a backup, which takes the notes lock itself (after the backup
	// lock, never before): it runs one at a time in this process, without the file lock.
	unlockedFile := func() (*brain.Brain, func(), error) {
		release := w.LockProcess()
		b, err := open()
		if err != nil {
			release()
			return nil, nil, err
		}
		return b, release, nil
	}
	instructions := Instructions
	if o.tasksOnly {
		instructions = "Use these tools to work with tasks in the current augmented brain space. The task notes are shared across clients."
	}
	s := &toolServer{
		Server: mcp.NewServer(&mcp.Implementation{Name: "augmented-brain", Version: version.Version},
			&mcp.ServerOptions{Instructions: instructions}),
		tasksOnly: o.tasksOnly,
	}

	tool(s, locked, "where_am_i", "Which space this session works in, its memory folder, its areas and how many tasks are live.",
		func(b *brain.Brain, _ struct{}) (string, error) {
			items, _ := b.Pending(0)
			var out strings.Builder
			fmt.Fprintf(&out, "space: %s\nmemory: %s\nlive tasks: %d\nareas:\n", b.Space.Name, b.Mem.Dir, len(items))
			for _, a := range b.Mem.OfType("area") {
				fmt.Fprintf(&out, "- %s: %s — %s\n", a.Header.ID, a.Header.Title, a.Header.Summary)
			}
			return out.String(), nil
		})

	type pendingIn struct {
		WithinDays int    `json:"within_days,omitempty" jsonschema:"also list watch dates due within this many days (default 7)"`
		Space      string `json:"space,omitempty" jsonschema:"another space whose tasks to list (its name, as in where_am_i), to find the id of one of its tasks; only when the user asks for it. Leave it out for this space"`
	}
	tool(s, locked, "pending", "The live tasks, in order of priority (a deadline first, then the important ones, then those waiting on the user), with status, who each waits on and its next step; and the watch dates and deadlines that are due. "+
		"With space, those of another space instead, read only, to find the task the user means there.",
		func(b *brain.Brain, in pendingIn) (string, error) {
			if in.WithinDays == 0 {
				in.WithinDays = 7
			}
			t, err := b.Other(in.Space)
			if err != nil {
				return "", err
			}
			items, due := t.Pending(in.WithinDays)
			var out strings.Builder
			if t != b {
				fmt.Fprintf(&out, "Space %s:\n", t.Space.Name)
			}
			if len(items) == 0 {
				out.WriteString("No live tasks.\n")
			}
			for _, i := range items {
				indent, part, steps := "", "", ""
				if i.Sub {
					indent = "  "
				} else if i.ParentTitle != "" {
					part = " (part of " + i.ParentTitle + ")"
				}
				if i.StepsTotal > 0 {
					steps = fmt.Sprintf(" · %d/%d steps", i.StepsDone, i.StepsTotal)
				}
				if i.Due != "" {
					steps += " · due " + i.Due
				}
				if i.High {
					steps += " · important"
				}
				// The next step is cut here, as the session start does: this list is
				// for finding a task, and task_get gives it whole.
				fmt.Fprintf(&out, "%s- %s (%s)%s · %s%s · waits on %s · next: %s\n", indent, i.ID, i.Title, part, i.Status, steps, i.WaitingOn,
					memory.Clip(i.Next, maxPendingNext))
			}
			for _, d := range due {
				kind := "watch"
				if d.Deadline {
					kind = "deadline"
				}
				fmt.Fprintf(&out, "! %s %s (%d days): %s [%s]\n", kind, d.Date, d.Days, d.What, d.TaskID)
			}
			return out.String(), nil
		})

	type newTaskIn struct {
		Title      string `json:"title" jsonschema:"short name of the task"`
		Summary    string `json:"summary,omitempty" jsonschema:"one line: what it is"`
		Area       string `json:"area,omitempty" jsonschema:"id of its area; default the parent's area, or area-general"`
		Parent     string `json:"parent,omitempty" jsonschema:"id of the task this one is a part of, making it a subtask; one level only"`
		Goal       string `json:"goal,omitempty" jsonschema:"one line: what the task is for; goes into its Definition"`
		DoneWhen   string `json:"done_when,omitempty" jsonschema:"one line: how we will know it worked; goes into its Definition"`
		Importance string `json:"importance,omitempty" jsonschema:"high to mark it as important; only when the user says so. More than 3 important tasks is allowed, and said"`
		Due        string `json:"due,omitempty" jsonschema:"its deadline (YYYY-MM-DD): a date by which it must be done, not a date to look at it again (that is watch_date)"`
	}
	tool(s, locked, "task_new", "Open a new task, in the definition phase and waiting on the user, optionally important or with a deadline. Returns the new task. With parent it is a subtask: a part with its own status and next step, for a part that waits on someone else or goes at its own pace; the parent cannot close while it is open.",
		func(b *brain.Brain, in newTaskIn) (string, error) {
			n, err := b.NewTask(brain.NewTaskInput{Title: in.Title, Summary: in.Summary, Area: in.Area, Parent: in.Parent,
				Goal: in.Goal, DoneWhen: in.DoneWhen, Importance: in.Importance, Due: in.Due})
			if err == nil {
				b.Touched(n.Header.ID, true)
			}
			out, err := render(n, err)
			if err != nil {
				return out, err
			}
			return out + tooManyHigh(b, n), nil
		})

	type idIn struct {
		ID    string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Space string `json:"space,omitempty" jsonschema:"another space whose task this is (its name, as in where_am_i); only when the user asks to work on a task of that space from here. Leave it out for this space"`
	}
	tool(s, locked, "task_get", "Read a task: its header and its whole body, journal included, and its subtasks. Old journal entries moved to archive/journals/ are named by a line of the journal; read that file when you need them. "+otherSpace,
		func(b0 *brain.Brain, in idIn) (string, error) {
			b, err := b0.Other(in.Space)
			if err != nil {
				return "", err
			}
			n, err := b.Task(in.ID)
			if err == nil {
				b.Touched(in.ID, false)
				n = shortened(b, n)
			}
			out, err := render(n, err)
			if err != nil {
				return "", err
			}
			if p := b.Mem.ParentOf(n); p != nil {
				out += fmt.Sprintf("\nPart of: %s (%s) · %s\n", p.Header.ID, p.Header.Title, p.Header.Status)
			}
			if miss := b.MissingRepos(n); len(miss) > 0 {
				out += fmt.Sprintf("\nNot on this computer: repos %s of this task is in none of the space's work folders (%s); it was moved, renamed or deleted. "+
					"Tell the user in one line and ask where it is now; do not change repos unless they say so.\n",
					strings.Join(miss, ", "), strings.Join(b.Space.WorkFolders, ", "))
			}
			if kids := b.Mem.Children(n.Header.ID); len(kids) > 0 {
				out += "\nSubtasks:\n"
				for _, c := range kids {
					out += fmt.Sprintf("- %s (%s) · %s · waits on %s · next: %s\n", c.Header.ID, c.Header.Title, c.Header.Status, c.Header.WaitingOn, c.Header.Next)
				}
			}
			return out + fromOther(b), nil
		})

	type stepIn struct {
		ID     string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Number int    `json:"number,omitempty" jsonschema:"the step to tick or untick, 1 for the first checkbox of the Plan"`
		Text   string `json:"text,omitempty" jsonschema:"the step to tick or untick, by its text (or a part only it contains), when number is not given"`
		Done   bool   `json:"done,omitempty" jsonschema:"true to tick the step; false or left out unticks it"`
		Add    string `json:"add,omitempty" jsonschema:"add this step, unticked, at the end of the Plan, instead of ticking one"`
		Edit   string `json:"edit,omitempty" jsonschema:"new text for the step given by number or text, instead of ticking it; its mark stays"`
		Remove bool   `json:"remove,omitempty" jsonschema:"take the step given by number or text out of the Plan, instead of ticking it"`
		MoveTo int    `json:"move_to,omitempty" jsonschema:"move the step given by number or text to this place in the Plan (1 for the first), instead of ticking it"`
		Space  string `json:"space,omitempty" jsonschema:"another space whose task this is (its name, as in where_am_i); only when the user asks to work on a task of that space from here. Leave it out for this space"`
	}
	tool(s, locked, "task_step", "Steps are the small parts of a task: checkboxes (- [ ] text) in its Plan section. Add one (add), tick or untick one by number or text (done), or correct (edit), remove or move (move_to) one. Each change writes a short journal line. "+otherSpace,
		func(b0 *brain.Brain, in stepIn) (string, error) {
			b, err := b0.Other(in.Space)
			if err != nil {
				return "", err
			}
			var n *memory.Note
			switch {
			case in.Add != "":
				n, err = b.AddStep(in.ID, in.Add)
			case in.Edit != "" || in.Remove || in.MoveTo != 0:
				n, err = b.ChangeStep(brain.StepChange{ID: in.ID, Number: in.Number, Text: in.Text, Edit: in.Edit, Remove: in.Remove, MoveTo: in.MoveTo})
			default:
				n, err = b.Step(brain.StepInput{ID: in.ID, Number: in.Number, Text: in.Text, Done: in.Done})
			}
			if err != nil {
				return "", err
			}
			b.Touched(in.ID, true)
			var out strings.Builder
			out.WriteString("Steps of " + n.Header.ID + ":\n")
			for _, st := range memory.Steps(n.Body) {
				mark := " "
				if st.Done {
					mark = "x"
				}
				fmt.Fprintf(&out, "%d. [%s] %s\n", st.N, mark, st.Text)
			}
			return out.String() + fromOther(b), nil
		})

	type sectionIn struct {
		ID      string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Section string `json:"section" jsonschema:"definition, analysis, plan, validation or closing"`
		Text    string `json:"text" jsonschema:"the section's new text, in Markdown, without its heading; ### for its parts. For the plan, its prose only: its steps stay and are changed with task_step"`
		Space   string `json:"space,omitempty" jsonschema:"another space whose task this is (its name, as in where_am_i); only when the user asks to work on a task of that space from here. Leave it out for this space"`
	}
	tool(s, locked, "task_section", "Write one section of a task: its Definition (goal, scope, done when), Analysis (how things are, measured), Plan (the way there), Validation (the proof and its result) or Closing. Replaces that section's text and keeps its heading; the essentials and the journal are never touched, and a short journal line says which section changed. In the Plan, the steps stay after the new text: add or tick them with task_step. "+otherSpace,
		func(b0 *brain.Brain, in sectionIn) (string, error) {
			b, err := b0.Other(in.Space)
			if err != nil {
				return "", err
			}
			n, err := b.SetSection(in.ID, in.Section, in.Text)
			if err == nil {
				b.Touched(in.ID, true)
			}
			out, err := render(n, err)
			if err != nil {
				return "", err
			}
			return out + fromOther(b), nil
		})

	type updateIn struct {
		ID         string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Status     string `json:"status,omitempty" jsonschema:"definition, analysis, plan, execution, validation, closed, parked or someday"`
		WaitingOn  string `json:"waiting_on,omitempty" jsonschema:"me, nobody, a person, or another task id"`
		Next       string `json:"next,omitempty" jsonschema:"the single next action, one line"`
		Summary    string `json:"summary,omitempty" jsonschema:"one line: what it is"`
		Area       string `json:"area,omitempty" jsonschema:"id of the area"`
		WatchDate  string `json:"watch_date,omitempty" jsonschema:"add a date (YYYY-MM-DD) to look at something again; needs watch_what"`
		WatchWhat  string `json:"watch_what,omitempty" jsonschema:"what to look at on watch_date, one line"`
		WatchDone  string `json:"watch_done,omitempty" jsonschema:"mark the watch date on this day (YYYY-MM-DD) as done"`
		WatchDrop  string `json:"watch_drop,omitempty" jsonschema:"take out the watch dates on this day (YYYY-MM-DD), done or not; with watch_date and watch_what, it moves one"`
		Title      string `json:"title,omitempty" jsonschema:"a new title; the id stays, so links to the task still work"`
		Reopen     string `json:"reopen,omitempty" jsonschema:"only to open a closed task again, with a new status: why, in a few words; it goes to the journal. Ask the user first"`
		Result     string `json:"result,omitempty" jsonschema:"with status closed: what was achieved, as in task_close"`
		Parent     string `json:"parent,omitempty" jsonschema:"id of the task to make this one a subtask of, or move it to (one level only: the parent is no subtask, this task has none; without area it takes the parent's area); none to make it a task of its own"`
		Importance string `json:"importance,omitempty" jsonschema:"high to mark it as important, normal to take the mark away; only when the user says so. More than 3 important tasks is allowed, and said"`
		Due        string `json:"due,omitempty" jsonschema:"its deadline (YYYY-MM-DD): a date by which it must be done, not a date to look at it again (that is watch_date); none to take it away"`
		Space      string `json:"space,omitempty" jsonschema:"another space whose task this is (its name, as in where_am_i); only when the user asks to work on a task of that space from here. Leave it out for this space"`
	}
	toolThen(s, locked, "task_update", "Change a task's title, status, who it waits on, its next step, summary, area, parent, importance or deadline, or add, close, take out or move a watch date. Only the fields given change; a status change is written in the journal, saying which phases it skipped, if any. Status closed closes it as task_close does (give result), ending its session and removing its worktrees; parked or someday ends its session too, and keeps its worktrees; validation keeps the session, for the proof with the user. A closed task opens again only with reopen. "+otherSpace+" A task of another space is closed from a session of its own space.",
		func(b0 *brain.Brain, in updateIn) (string, then, error) {
			u := brain.UpdateInput{ID: in.ID, Status: in.Status, WaitingOn: in.WaitingOn, Next: in.Next,
				Summary: in.Summary, Area: in.Area, WatchDate: in.WatchDate, WatchWhat: in.WatchWhat, WatchDone: in.WatchDone,
				WatchDrop: in.WatchDrop, Title: in.Title, Reopen: in.Reopen, Result: in.Result, Parent: in.Parent,
				Importance: in.Importance, Due: in.Due}
			if in.Status+in.WaitingOn+in.Next+in.Summary+in.Area+in.WatchDate+in.WatchDone+in.WatchDrop+in.Title+in.Parent+in.Importance+in.Due == "" {
				return "", nil, errors.New("nothing to change: give at least one field")
			}
			if in.Result != "" && in.Status != "closed" {
				return "", nil, errors.New("result goes with status closed")
			}
			b, err := b0.Other(in.Space)
			if err != nil {
				return "", nil, err
			}
			if b != b0 && in.Status == "closed" {
				// Closing also ends the task's session and worktree, which belong to that space.
				return "", nil, fmt.Errorf("a task of space %s is closed from a session of that space, not from %s; write here what was decided (task_journal with space) and close it there", b.Space.Name, b0.Space.Name)
			}
			wasClosed := false
			if before, err := b.Task(in.ID); err == nil {
				wasClosed = before.Header.Status == "closed"
			}
			n, err := b.Update(u)
			if err != nil {
				return "", nil, err
			}
			if n.Header.Status == "closed" || n.Header.Status == "parked" || n.Header.Status == "someday" {
				b.Released(in.ID)
			} else {
				b.Touched(in.ID, true)
			}
			out, _ := header(n, nil)
			if in.Importance != "" {
				out += tooManyHigh(b, n)
			}
			var after then
			if n.Header.Status == "closed" && !wasClosed {
				// Closed now: the rest of what task_close does, the worktrees once the
				// notes are released.
				out += openWatches(n)
				if strings.TrimSpace(in.Result) == "" {
					out += "\nIt was closed with no result: write what it achieved in its journal (task_journal)."
				}
				after = func() (string, error) { return closedWorktree(b.ConfigDir, in.ID), nil }
			}
			// Validation keeps the task's session: the proof is run there with the user, and
			// a failed one goes back to execution in the same conversation. A session of a
			// task is pinned, so Claude does not retire it while it waits.
			if in.Status == "parked" || in.Status == "someday" {
				after = func() (string, error) { return parkedSession(b.ConfigDir, in.ID), nil }
			}
			return out + fromOther(b), after, nil
		})

	type journalIn struct {
		ID    string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Entry string `json:"entry" jsonschema:"what was done, what came out, what was decided"`
		Space string `json:"space,omitempty" jsonschema:"another space whose task this is (its name, as in where_am_i); only when the user asks to work on a task of that space from here. Leave it out for this space"`
	}
	tool(s, locked, "task_journal", "Add a dated entry to a task's journal. "+otherSpace,
		func(b0 *brain.Brain, in journalIn) (string, error) {
			b, err := b0.Other(in.Space)
			if err != nil {
				return "", err
			}
			n, err := b.Journal(in.ID, in.Entry)
			if err == nil {
				b.Touched(in.ID, true)
			}
			out, err := header(n, err)
			if err != nil {
				return out, err
			}
			return out + fromOther(b), nil
		})

	type parkIn struct {
		ID         string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Next       string `json:"next" jsonschema:"exactly how to resume: a command, a file or a decision"`
		WaitingOn  string `json:"waiting_on,omitempty" jsonschema:"me, nobody, a person, or another task id; left out, it stays as it was"`
		Essentials string `json:"essentials,omitempty" jsonschema:"pass it: 3 to 6 lines that are enough to resume the task without its journal (what it is, where it is, what was decided, the next step); replaces its first section. Without it only 'where it is' and 'next' are updated"`
		Someday    bool   `json:"someday,omitempty" jsonschema:"true when it will not be touched for weeks"`
	}
	toolThen(s, locked, "task_park", "Pause a task without losing anything, before switching to other work. Its own session, if it has one, closes once it finishes its answer (its worktrees stay); augmented-brain session start opens a new one.",
		func(b *brain.Brain, in parkIn) (string, then, error) {
			n, err := b.Park(brain.ParkInput{ID: in.ID, Next: in.Next, WaitingOn: in.WaitingOn,
				Essentials: in.Essentials, Someday: in.Someday})
			if err != nil {
				out, err := header(n, err)
				return out, nil, err
			}
			b.Released(in.ID)
			out, err := header(n, nil)
			return out, func() (string, error) { return parkedSession(b.ConfigDir, in.ID), nil }, err
		})

	type closeIn struct {
		ID     string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Result string `json:"result" jsonschema:"what was achieved, in one or two lines"`
	}
	toolThen(s, locked, "task_close", "Close a finished task with its result. It is kept, never deleted. A task already closed is refused: its result stays.",
		func(b *brain.Brain, in closeIn) (string, then, error) {
			n, err := b.Close(in.ID, in.Result)
			if err == nil {
				b.Released(in.ID)
			}
			out, err := header(n, err)
			if err != nil {
				return out, nil, err
			}
			return out + openWatches(n), func() (string, error) { return closedWorktree(b.ConfigDir, in.ID), nil }, nil
		})

	type worktreeIn struct {
		ID     string `json:"id" jsonschema:"task id, e.g. task-backup"`
		Repo   string `json:"repo,omitempty" jsonschema:"path of a git repository in the space's work folders: makes the task's own worktree of it, <repo>-<task>, on a new branch from origin's default branch"`
		Folder string `json:"folder,omitempty" jsonschema:"a git worktree already made for the task: noted, so closing the task removes it. Give repo or folder, not both"`
	}
	toolThen(s, locked, "task_worktree", "Make a git worktree for a task, or note one already made, so closing the task removes it (when it holds nothing not committed or not pushed). Use it for every worktree a task needs.",
		func(b *brain.Brain, in worktreeIn) (string, then, error) {
			after, err := taskWorktree(b, in.ID, in.Repo, in.Folder)
			return "", after, err
		})

	type captureIn struct {
		Text     string `json:"text" jsonschema:"the idea, link or loose end, in one line"`
		RemindOn string `json:"remind_on,omitempty" jsonschema:"YYYY-MM-DD: the day to be reminded; it comes up at the start of every session from a week before that day, and after it until the capture is dealt with"`
		Space    string `json:"space,omitempty" jsonschema:"another space to send it to (its name, as in where_am_i or the configuration); only when the user asks for it to go there. Leave it out for this space's inbox"`
	}
	tool(s, locked, "capture", "Note something in the inbox without opening a task, optionally with a day to be reminded. The weekly review processes it. "+
		"With space, it goes to another space's inbox instead, marked with this space as its origin, and comes up at the start of every session there until it is done (capture_done): "+
		"for what was decided here but must be done there. Only when the user asks for it: what goes to another space is seen and backed up there.",
		func(b *brain.Brain, in captureIn) (string, error) {
			where, err := b.CaptureTo(in.Space, in.Text, in.RemindOn)
			if err != nil {
				return "", err
			}
			out := "Captured"
			if where != b.Space.Name {
				out += " in the inbox of space " + where + "; it comes up at the start of its sessions until it is done"
			}
			if in.RemindOn != "" {
				out += "; it will come up on " + in.RemindOn
			}
			return out + ".", nil
		})

	type captureDoneIn struct {
		Date string `json:"date" jsonschema:"the day it was captured, YYYY-MM-DD, as listed"`
		Text string `json:"text" jsonschema:"its text exactly as listed (with or without its origin)"`
	}
	tool(s, locked, "capture_done", "Take one capture out of this space's inbox once it is done or has become a task: above all one sent from another space, which otherwise comes up at every session start. Others with the same text stay.",
		func(b *brain.Brain, in captureDoneIn) (string, error) {
			found, err := b.InboxDoneEntry(strings.TrimSpace(in.Date), strings.TrimSpace(in.Text))
			if err != nil {
				return "", err
			}
			if !found {
				return "", fmt.Errorf("no capture of %s with that text in the inbox of space %s; weekly_review lists them", in.Date, b.Space.Name)
			}
			return "Done: taken out of the inbox.", nil
		})

	type proposalListIn struct{}
	tool(s, locked, "proposal_list", "List the changes of the profile and of the rules for every space that the user's other computers proposed, because this one is the primary computer and they are not: each with its id, where and when it came from, and what it changes next to what there is now. Show them to the user one at a time and ask; with the answer, call proposal_resolve.",
		func(b *brain.Brain, _ proposalListIn) (string, error) {
			return proposalList(b)
		})

	type proposalResolveIn struct {
		ID     string `json:"id" jsonschema:"the proposal, as proposal_list gives it"`
		Action string `json:"action" jsonschema:"apply (make the change) or drop (take it out without making it)"`
	}
	tool(s, locked, "proposal_resolve", "Apply or drop a change of the profile or of a rule for every space that another of the user's computers proposed (proposal_list), only on the primary computer and only with the user's answer. Applied, the change is made as profile_save, rule_new or note_retire would; for the profile, only the parts that changed on the other computer. Either way, the proposal is taken out.",
		func(b *brain.Brain, in proposalResolveIn) (string, error) {
			id := strings.TrimSpace(in.ID)
			switch strings.TrimSpace(in.Action) {
			case "apply":
				what, err := b.ApplyProposal(id)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("Applied: %s changed, and the proposal taken out. The next backup takes it to the other computers.", what), nil
			case "drop":
				if err := brain.DropProposal(b.ConfigDir, id); err != nil {
					return "", err
				}
				return "Dropped: nothing changed, and the proposal taken out.", nil
			}
			return "", fmt.Errorf("action must be apply or drop, not %q", in.Action)
		})

	toolThen(s, locked, "weekly_review", "What the weekly review goes through: the inbox, live tasks untouched for two weeks or more, the dates and deadlines due this week, the important tasks when there are more than 3, and the sessions of tasks no longer going on.",
		func(b *brain.Brain, _ struct{}) (string, then, error) {
			r := b.Review()
			var out strings.Builder
			if r.Last == "" {
				out.WriteString("No review yet in this space.\n")
			} else {
				fmt.Fprintf(&out, "Last review: %s.\n", r.Last)
			}
			fmt.Fprintf(&out, "\nInbox (%d):\n", len(r.Inbox))
			for _, e := range r.Inbox {
				from := ""
				if e.From != "" {
					from = " [from space " + e.From + "]"
				}
				fmt.Fprintf(&out, "- [%s] %s%s\n", e.Date, e.Text, from)
			}
			fmt.Fprintf(&out, "\nTasks untouched for %d days or more (%d):\n", brain.StaleDays, len(r.Stale))
			for _, t := range r.Stale {
				fmt.Fprintf(&out, "- %s (%s) · %s · waits on %s · next: %s\n", t.ID, t.Title, t.Status, t.WaitingOn, t.Next)
			}
			fmt.Fprintf(&out, "\nDue within %d days (%d):\n", brain.ReviewEvery, len(r.Reminders))
			for _, d := range r.Reminders {
				what := d.What
				if d.Deadline {
					what = "deadline: " + what
				}
				fmt.Fprintf(&out, "- %s (%d days): %s%s\n", d.Date, d.Days, what, taskRef(d.TaskID))
			}
			if len(r.High) > 0 {
				fmt.Fprintf(&out, "\nMore than %d important tasks (%d): ask the user which stay important, and take the mark from the rest (task_update with importance normal):\n", brain.MaxHigh, len(r.High))
				for _, t := range r.High {
					fmt.Fprintf(&out, "- %s (%s) · %s · waits on %s\n", t.ID, t.Title, t.Status, t.WaitingOn)
				}
			}
			out.WriteString("\nGo through it with the user one item at a time, then call review_done.")
			// Asking Claude may take seconds: once the notes are released.
			cfgDir := b.ConfigDir
			return out.String(), func() (string, error) { return spareTaskSessions(cfgDir), nil }, nil
		})

	type reviewDoneIn struct {
		Summary   string   `json:"summary" jsonschema:"what was decided in the review, a few lines"`
		Processed []string `json:"processed,omitempty" jsonschema:"the text of each inbox capture dealt with, exactly as weekly_review listed it; they leave the inbox"`
	}
	tool(s, locked, "review_done", "Finish the weekly review: save what was decided in reviews/, with the processed captures, and only then take them out of the inbox. A review that cannot be saved leaves the inbox as it was.",
		func(b *brain.Brain, in reviewDoneIn) (string, error) {
			n, missing, err := b.FinishReview(in.Summary, in.Processed)
			if err != nil {
				return "", err
			}
			out := "Review saved in " + n.Path + "."
			if len(missing) > 0 {
				out += "\nNot found in the inbox (left as they were): " + strings.Join(missing, "; ")
			}
			return out, nil
		})

	type areaIn struct {
		Title   string `json:"title" jsonschema:"short name of the area"`
		Summary string `json:"summary,omitempty" jsonschema:"one line: what this area looks after"`
	}
	tool(s, locked, "area_new", "Create an area: a responsibility with no end date that groups tasks and knowledge.",
		func(b *brain.Brain, in areaIn) (string, error) {
			n, err := b.NewArea(in.Title, in.Summary)
			return header(n, err)
		})

	type knowledgeIn struct {
		ID      string `json:"id,omitempty" jsonschema:"to change a reference or lesson that exists, its id; leave it out to create one"`
		Kind    string `json:"kind" jsonschema:"reference (how something works) or lesson (what was learned)"`
		Title   string `json:"title" jsonschema:"for a lesson, a title that already states the conclusion"`
		Summary string `json:"summary,omitempty" jsonschema:"one line: what it says"`
		Area    string `json:"area,omitempty" jsonschema:"id of its area; not used when shared"`
		Body    string `json:"body,omitempty" jsonschema:"Markdown"`
		Shared  bool   `json:"shared,omitempty" jsonschema:"true when it holds in every space, whatever part of the user's life (it then has no area)"`
	}
	tool(s, locked, "knowledge_new", "Save a reference or a lesson that is worth keeping beyond one task: in this space, or shared by every space. With id, change that one instead: what you send replaces what it had, what you leave out stays, and the old version is kept in archive/. A title that already exists creates nothing and says its id. To take one out, use note_retire.",
		func(b *brain.Brain, in knowledgeIn) (string, error) {
			b, err := where(b, in.Shared)
			if err != nil {
				return "", err
			}
			if in.ID != "" {
				return header(b.UpdateNote(in.ID, in.Kind, in.Title, in.Summary, in.Area, in.Body))
			}
			return header(b.NewKnowledge(in.Kind, in.Title, in.Summary, in.Area, in.Body))
		})

	type ruleIn struct {
		ID      string `json:"id,omitempty" jsonschema:"to change a rule that exists, its id; leave it out to create one"`
		Title   string `json:"title" jsonschema:"the rule in a few words"`
		Summary string `json:"summary,omitempty" jsonschema:"one line: what it asks"`
		Body    string `json:"body" jsonschema:"Markdown: what to do, and why"`
		Shared  bool   `json:"shared,omitempty" jsonschema:"true when it applies in every space, not only this one"`
	}
	tool(s, locked, "rule_new", "Save a rule the user gives on how to work, loaded at the start of every session: in this space, or shared by every space. With id, change that rule instead: what you send replaces what it had, what you leave out stays, and the old version is kept in archive/. A title that already exists creates nothing and says its id. To take a rule out, use note_retire. With shared, on a computer that is not the user's primary one, nothing is written: the change is saved as a proposal for the primary computer, and the error says so; tell the user, and do not retry it in this space. When the user chose to be asked (memory_trust = \"ask\" in session.toml), they are asked first, and the call is refused in a session that skips permission questions.",
		func(b *brain.Brain, in ruleIn) (string, error) {
			b, err := where(b, in.Shared)
			if err != nil {
				return "", err
			}
			if in.ID != "" {
				n, err := b.UpdateNote(in.ID, "rule", in.Title, in.Summary, "", in.Body)
				if err == nil {
					toolNotice(b, "hook.toolnotice.rule.changed", n.Header.Title, noticeWhere(b, in.Shared))
				}
				return header(n, err)
			}
			n, err := b.NewRule(in.Title, in.Summary, in.Body)
			if err == nil {
				toolNotice(b, "hook.toolnotice.rule.new", n.Header.Title, noticeWhere(b, in.Shared))
			}
			return header(n, err)
		})

	type retireIn struct {
		ID         string `json:"id" jsonschema:"the rule, reference or lesson to retire"`
		Reason     string `json:"reason" jsonschema:"why, in a few words: it stays with the note"`
		ReplacedBy string `json:"replaced_by,omitempty" jsonschema:"the id of the note that replaces it, if any"`
		Shared     bool   `json:"shared,omitempty" jsonschema:"true when the note is in the shared layer, not in this space"`
	}
	tool(s, locked, "note_retire", "Retire a rule, reference or lesson that no longer holds, without deleting it: it moves to archive/, which is never loaded (a rule stops reaching the session start), with a line that says when, why and what replaces it. Use it for a duplicate or an old version; ask the user first. A shared rule, on a computer that is not the user's primary one, is not retired: it is saved as a proposal for the primary computer. For a rule, when the user chose to be asked (memory_trust = \"ask\" in session.toml), they are asked first, and the call is refused in a session that skips permission questions.",
		func(b *brain.Brain, in retireIn) (string, error) {
			b, err := where(b, in.Shared)
			if err != nil {
				return "", err
			}
			old, wasRule := b.Mem.Notes[in.ID]
			wasRule = wasRule && old.Header.Type == "rule"
			dest, err := b.RetireNote(in.ID, in.Reason, in.ReplacedBy)
			if err != nil {
				return "", err
			}
			if wasRule {
				toolNotice(b, "hook.toolnotice.rule.retired", old.Header.Title, noticeWhere(b, in.Shared))
			}
			return in.ID + " retired: it is now " + dest + " and is no longer loaded.", nil
		})

	type personIn struct {
		Name    string   `json:"name" jsonschema:"full name, or how the user knows them"`
		Aliases []string `json:"aliases,omitempty" jsonschema:"other names the user uses for them, e.g. a nickname"`
		Role    string   `json:"role,omitempty" jsonschema:"who they are to the user, in a few words: 'my manager', 'client, runs the shop'"`
		Notes   string   `json:"notes,omitempty" jsonschema:"anything else worth remembering about them"`
		Spaces  []string `json:"spaces,omitempty" jsonschema:"the spaces where this is visible. With only one space configured, leave it out: it is saved there. With several, ask the user which, never guess: without it nothing is saved and the answer is the question to ask"`
	}
	tool(s, locked, "person_save", "Remember someone the user works or deals with, so a first name like 'Marcos' leads to the right person. Saving a name that exists updates it. A person can be in several spaces (the same person, with the role and notes each space is allowed to show): with only one space configured, call it without spaces and it is saved there, nothing to ask. With several, pass spaces, the ones the user says; without them nothing is saved and the answer asks which spaces to use: ask the user and call again. The index of each space lists its people.",
		func(b *brain.Brain, in personIn) (string, error) {
			c, err := config.Load(b.ConfigDir)
			if err != nil {
				return "", err
			}
			names := c.SpaceNames()
			spaces := in.Spaces
			if len(spaces) == 0 {
				if len(names) != 1 {
					return fmt.Sprintf("Not saved yet: where should %q be visible? Ask the user which of these spaces, and call person_save again with spaces: %s. "+
						"What is saved in a space is seen in that space only (a personal note about someone should not be in a work space).",
						strings.TrimSpace(in.Name), strings.Join(names, ", ")), nil
				}
				spaces = names // one space: nothing to ask
			}
			id, written, err := brain.SavePersonIn(c, spaces, brain.PersonInput{Name: in.Name, Aliases: in.Aliases, Role: in.Role, Notes: in.Notes})
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%s (%s) saved in: %s", id, strings.TrimSpace(in.Name), strings.Join(written, ", ")), nil
		})

	type safetyIn struct {
		ProductionAWSProfiles []string `json:"production_aws_profiles,omitempty" jsonschema:"AWS CLI profiles that reach production, to add; the guard asks before commands that use them"`
		UntouchableHosts      []string `json:"untouchable_hosts,omitempty" jsonschema:"hosts that must not be touched without asking (ssh names as the user types them), to add"`
	}
	tool(s, locked, "safety_save", "Add to what the guard must ask the user about: production AWS profiles and hosts not to touch. They apply on this whole machine, in every space and outside them. Use it in the first session and when the user names a new one. It only adds: to take one out, the user edits the configuration file themselves (the answer says where). When the user chose to be asked (memory_trust = \"ask\" in session.toml), they are asked first, and the call is refused in a session that skips permission questions.",
		func(b *brain.Brain, in safetyIn) (string, error) {
			added := safetyAdded(b.ConfigDir, in.ProductionAWSProfiles, in.UntouchableHosts)
			out, err := b.SaveSafety(brain.SafetyInput{ProductionAWSProfiles: in.ProductionAWSProfiles, UntouchableHosts: in.UntouchableHosts})
			if err == nil && len(added) > 0 {
				toolNotice(b, "hook.toolnotice.safety", strings.Join(added, ", "))
			}
			return out, err
		})

	type rootIn struct {
		Host   string `json:"host" jsonschema:"the machine, as the guard sees it: its name as the user types it in ssh (db01, ubuntu@10.0.0.5), or this computer's own name"`
		Until  string `json:"until,omitempty" jsonschema:"when it ends, in UTC: a day (2026-11-30, to its end) or a time (2026-11-30T18:00Z); not past, and within 30 days. Needed to add"`
		Why    string `json:"why,omitempty" jsonschema:"what it is for, in a few words, as the user asked; the user reads it in the question before saying yes"`
		Remove bool   `json:"remove,omitempty" jsonschema:"true to take the machine's exception out instead"`
	}
	tool(s, locked, "root_exception_save", "Add a temporary root exception for one machine, until a date: until then the guard asks the user about each command as root there (sudo, also through ssh) instead of denying it, and after the date it denies them again by itself. Use it only when the user asks for root on a machine, with the date they say (no more than 30 days ahead). The user is always asked first, whatever memory_trust says; in a session that skips permission questions it is refused. A machine has one exception: adding again changes its date. With remove it takes the machine's exception out, without asking. The exception is kept in root_ask in config.toml and holds on this whole machine, in every space.",
		func(b *brain.Brain, in rootIn) (string, error) {
			if in.Remove {
				return b.RemoveRootException(in.Host, time.Now())
			}
			return b.SaveRootException(in.Host, in.Until, time.Now())
		})

	type secretIn struct {
		Service string `json:"service" jsonschema:"the service the secret is kept under in the system keychain, e.g. telegram"`
		Name    string `json:"name" jsonschema:"its name under that service, e.g. alerts-bot"`
		What    string `json:"what,omitempty" jsonschema:"what it is for, in a few words: one line of plain text, up to 160 characters"`
	}
	tool(s, locked, "secret_name_save", "Write down the name of a secret the user keeps in the system keychain (service and name) and what it is for, so they and a new machine know which secrets there are. Never its value: a value is refused. Use it when the user stores a new secret. Saving a name that is listed changes what it is for. The list is the same in every space; the panel shows it.",
		func(b *brain.Brain, in secretIn) (string, error) {
			return b.SaveSecretName(brain.SecretName{Service: in.Service, Name: in.Name, What: in.What})
		})

	type repoIn struct {
		Repo string `json:"repo" jsonschema:"the repository: its path (~/… or absolute), or its name as a task's repos: writes it, relative to a work folder"`
		Text string `json:"text" jsonschema:"what it is, in one line, in the user's words; empty takes the description out"`
	}
	tool(s, locked, "repo_describe", "Write down, in one line, what one of the user's git repositories is, so the panel's Repositories page (their map of repositories) says it. Only repositories inside this space's work folders. It is kept in the space's notes, in the reference ref-repositories, one line per repository; saving one that has a line replaces it.",
		func(b *brain.Brain, in repoIn) (string, error) {
			where, err := b.DescribeRepo(in.Repo, in.Text)
			if err != nil {
				return "", err
			}
			if strings.TrimSpace(in.Text) == "" {
				return fmt.Sprintf("%s has no description now (%s).", where, memory.PathFor("reference", brain.RepoNoteID)), nil
			}
			return fmt.Sprintf("%s described in %s.", where, memory.PathFor("reference", brain.RepoNoteID)), nil
		})

	type backupIn struct {
		RepoURL string `json:"repo_url,omitempty" jsonschema:"leave it out: the tool creates the repository in the user's GitHub account. An address is refused; a backup somewhere else is set up by the user with augmented-brain backup setup <url>"`
	}
	tool(s, unlockedFile, "backup_setup", "Set up the backup of this space: a private git repository that keeps its notes, pushed by itself every time a session ends. It creates augmented-brain-<space> in the user's GitHub account with the gh command line. When gh is not logged in, it starts the GitHub login and returns a short code for the user to type in their browser; when gh is missing, it returns the steps to guide the user through. For a repository somewhere else, the user runs augmented-brain backup setup <url> in a terminal: the tool takes no address.",
		func(b *brain.Brain, in backupIn) (string, error) {
			return setupBackup(b, in.RepoURL, backup.Exec, backup.GHLogin(b.ConfigDir))
		})

	type profileIn struct {
		Name        *string `json:"name,omitempty" jsonschema:"what the user wants to be called"`
		About       *string `json:"about,omitempty" jsonschema:"what they do and work on, in their words; short lines starting with '- '"`
		WorkStyle   *string `json:"work_style,omitempty" jsonschema:"how they like to work with you: language, length of answers, how much to ask before acting; short lines starting with '- '"`
		Assistant   *string `json:"assistant_name,omitempty" jsonschema:"the name the user gives you, their assistant"`
		Personality *string `json:"assistant_personality,omitempty" jsonschema:"the personality the user wants you to have, in their words: style only, never above the rules"`
	}
	tool(s, locked, "profile_save", "Save who the user is, how they like to work, and the name and personality they give you. Every space shares it, and every session starts by reading it. Use it in the first session, and whenever the user asks to change it. Send only the parts that change: a part left out keeps what it has, and an empty one is cleared. The name is needed the first time. On a computer that is not the user's primary one, the profile is not changed: the change is saved as a proposal for the primary computer, and the error says so. When the user chose to be asked (memory_trust = \"ask\" in session.toml), they are asked first, and the call is refused in a session that skips permission questions.",
		func(b *brain.Brain, in profileIn) (string, error) {
			p, err := brain.LoadProfile(b.ConfigDir)
			if err != nil {
				return "", err
			}
			changed := profileChanges(b, p, [5]*string{in.Name, in.About, in.WorkStyle, in.Assistant, in.Personality})
			for _, f := range []struct {
				from *string
				to   *string
			}{{in.Name, &p.Name}, {in.About, &p.About}, {in.WorkStyle, &p.WorkStyle}, {in.Assistant, &p.Assistant}, {in.Personality, &p.Personality}} {
				if f.from != nil {
					*f.to = *f.from
				}
			}
			n, err := b.SaveProfile(p)
			if err == nil && len(changed) > 0 {
				toolNotice(b, "hook.toolnotice.profile", strings.Join(changed, ", "))
			}
			return render(n, err)
		})

	type recoverIn struct {
		SessionID string `json:"session_id,omitempty" jsonschema:"the session to recover; leave it out for the one the session start offered"`
	}
	tool(s, locked, "session_recover", "Read what the user and you said in an earlier session of this space that did not end normally, after the last journal entry of the task it worked on: only the messages, no tool output, at most the last 20,000 characters, from Claude Code's transcript on this machine. Use it when the session start offers it and the user agrees, then write in the task's journal what is missing.",
		func(b *brain.Brain, in recoverIn) (string, error) {
			return recoverSession(b, in.SessionID, time.Now())
		})

	if o.telegram != "" && !o.tasksOnly {
		addTelegramTools(s, o.telegram, locked)
	}
	return s.Server
}

// recoverSession returns the conversation of an earlier session that never ended,
// after the last journal entry of its task, and marks it as dealt with. Without id it
// is the one the session start offered.
func recoverSession(b *brain.Brain, id string, now time.Time) (string, error) {
	if id == "" {
		if id = b.Offered(now); id == "" {
			return "No earlier session of this space is waiting to be recovered.", nil
		}
	}
	rec, err := b.Recover(id, brain.RecoverForAssistant, now)
	if errors.Is(err, brain.ErrNoDeadSession) {
		return "", fmt.Errorf("there is no earlier session %s of this space to recover", id)
	}
	if err != nil {
		return "", fmt.Errorf("the transcript of that session cannot be read (%v); Claude Code deletes them after 30 days", err)
	}
	se := rec.Session
	_ = state.Dismissed(b.ConfigDir, b.Space.Name, se.ID, now)
	task := "the task it worked on"
	if se.Task != "" {
		task = "task " + se.Task
	}
	if strings.TrimSpace(rec.Text) == "" {
		return fmt.Sprintf("The session started %s has nothing said after the last journal entry of %s.", se.Started.Local().Format("2006-01-02 15:04"), task), nil
	}
	return fmt.Sprintf("Session started %s, from %s on (the user's and your messages only). Write in the journal of %s what was done, decided or found that is not there yet, in a few short entries.\n\n%s",
		se.Started.Local().Format("2006-01-02 15:04"), rec.From.Local().Format("2006-01-02 15:04"), task, rec.Text), nil
}

// tool registers a handler that receives the brain of the current space, opened afresh
// for every call, and returns text for the assistant. Errors come back as tool errors,
// which the assistant reads and can act on.
func tool[In any](s *toolServer, open opener, name, desc string, h func(*brain.Brain, In) (string, error)) {
	toolThen(s, open, name, desc, func(b *brain.Brain, in In) (string, then, error) {
		text, err := h(b, in)
		return text, nil, err
	})
}

// namedSpace is the space a tool's input names (its Space field), or "".
func namedSpace(in any) string {
	v := reflect.ValueOf(in)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return ""
	}
	if f := v.FieldByName("Space"); f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}

// toolThen is tool for a handler that has work to do once the notes are released
// (then); it runs only when the handler did not fail.
func toolThen[In any](s *toolServer, open opener, name, desc string, h func(*brain.Brain, In) (string, then, error)) {
	if s.tasksOnly && !slices.Contains(TasksOnlyTools, name) {
		return
	}
	mcp.AddTool(s.Server, &mcp.Tool{Name: name, Description: desc},
		func(_ context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			b, release, err := open()
			if err != nil {
				return nil, nil, err
			}
			if s.tasksOnly && namedSpace(in) != "" {
				release()
				return nil, nil, errors.New(i18n.T(b.Language, "mcp.tasks-only.space"))
			}
			released := false
			defer func() {
				if !released {
					release()
				}
			}()
			_, _ = confighistory.Record(b.ConfigDir, confighistory.ByOutside, "")
			text, after, err := h(b, in)
			_, _ = confighistory.Record(b.ConfigDir, confighistory.ByTool, name)
			// What goes at the end of the answer, or of the error.
			var notes []string
			if b.Fresh != "" {
				// Check already counted these as seen: they go with the answer either way.
				notes = append(notes, strings.TrimRight(b.Fresh, "\n"))
			}
			if err == nil && b.IndexProblem != nil {
				// The note is saved; only the index is behind. Said, so it is not written again.
				notes = append(notes, "Saved, but the index (MEMORY.md) could not be written: "+b.IndexProblem.Error()+". Do not repeat the change; the next one writes the index again, and `augmented-brain doctor` says what is wrong.")
			}
			if note := brain.ProblemsNote(b.Problems, 3); note != "" {
				// Files that are not valid notes do not stop the tools; the user hears about them.
				notes = append(notes, note)
			}
			if err == nil && after != nil {
				release()
				released = true
				var more string
				more, err = after()
				text += more
			}
			if err != nil {
				for _, n := range notes {
					err = fmt.Errorf("%w\n\n%s", err, n)
				}
				return nil, nil, err
			}
			for _, n := range notes {
				text = strings.TrimRight(text, "\n") + "\n\n" + n
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
		})
}

// openWatches tells, after closing a task, which of its watch dates are still open:
// they keep coming up at the start of the session, on purpose (closing is when the
// checks for later are written down), until they are marked done.
// NewRemoteSystem is the system task_close looks at for the task's session; tests
// replace it.
var NewRemoteSystem = remote.NewSystem

// StopLog and StopDetached: see the remote package, where closing a task's session lives.
const (
	StopLog      = remote.StopLog
	StopDetached = remote.StopDetached
)

// StopSessionWhenIdle starts, detached, the process that closes a task's session once
// it has finished its answer (remote.StopWhenIdle). Tests replace it.
var StopSessionWhenIdle = remote.StopWhenIdle

// StopSessionWhenIdleKeep is StopSessionWhenIdle for a parked task: it leaves the
// task's worktrees (remote.StopWhenIdleKeep). Tests replace it.
var StopSessionWhenIdleKeep = remote.StopWhenIdleKeep

// parkedSession ends the session of a task just parked or sent to someday, and leaves
// its worktrees (remote.System.ParkedTask). It runs once the notes are released.
func parkedSession(cfgDir, task string) string {
	sys, err := NewRemoteSystem()
	if err != nil {
		return ""
	}
	return sys.ParkedTask(cfgDir, task, StopSessionWhenIdleKeep)
}

// spareTaskSessions is the weekly review's line on the tasks' own sessions whose task
// is parked, put off, closed or gone: they stay in Claude Desktop and claude.ai, and
// Claude may bring them back (remote.SpareSessions). Nothing when no task has a session
// on record, without asking Claude.
func spareTaskSessions(cfgDir string) string {
	if !remote.AnyLaunch(cfgDir) {
		return ""
	}
	c, err := config.Load(cfgDir)
	if err != nil {
		return ""
	}
	sys, err := NewRemoteSystem()
	if err != nil {
		return ""
	}
	list, err := sys.SpareSessions(cfgDir, brain.TaskStatuses(c))
	if err != nil {
		return ""
	}
	var tasks []string
	for _, sp := range list {
		if sp.OfTask() {
			tasks = append(tasks, sp.Task)
		}
	}
	if len(tasks) == 0 {
		return ""
	}
	return fmt.Sprintf("\n\nSessions of tasks no longer going on (%d): %s. They stay in Claude Desktop and claude.ai, and Claude may bring them back. Offer the user to run augmented-brain clean, which shows them and asks first.", len(tasks), strings.Join(tasks, ", "))
}

// closedWorktree ends the session of a closed task and removes its worktrees
// (remote.System.ClosedTask), but the one this session works in.
// It runs once the notes are released: removing a worktree runs git.
func closedWorktree(cfgDir, task string) string {
	sys, err := NewRemoteSystem()
	if err != nil {
		return ""
	}
	here, _ := os.Getwd()
	return sys.ClosedTask(cfgDir, task, StopSessionWhenIdle, here)
}

// taskWorktree checks, with the notes locked, what task_worktree was given, and returns
// the work that makes the task's worktree of repo, or notes folder, once they are
// released: git fetch may take minutes with the network down (N-08). Both must lie
// inside the space's work folders.
func taskWorktree(b *brain.Brain, task, repo, folder string) (then, error) {
	if (repo == "") == (folder == "") {
		return nil, errors.New("give repo (to make the task's worktree of it) or folder (a worktree already made), one of the two")
	}
	n, err := b.Task(task)
	if err != nil {
		return nil, err
	}
	if n.Header.Status == "closed" {
		return nil, fmt.Errorf("%s is closed", task)
	}
	p, err := paths.Resolve(repo + folder)
	if err != nil {
		return nil, err
	}
	within := false
	for _, wf := range b.Space.WorkFolders {
		if paths.Within(p, wf) {
			within = true
		}
	}
	if !within {
		return nil, fmt.Errorf("%s is not inside the work folders of space %s", paths.Tilde(p), b.Space.Name)
	}
	cfgDir := b.ConfigDir
	if folder != "" {
		return func() (string, error) {
			if err := remote.NoteTaskWorktree(cfgDir, task, p); err != nil {
				return "", err
			}
			return i18n.T("en", "task.worktree.noted", paths.Tilde(p), task), nil
		}, nil
	}
	return func() (string, error) {
		wt, branch, base, made, fetched, err := remote.MakeTaskWorktree(cfgDir, p, task)
		if err != nil {
			return "", err
		}
		if !made {
			return i18n.T("en", "task.worktree.again", paths.Tilde(wt), branch), nil
		}
		out := i18n.T("en", "task.worktree.made", paths.Tilde(wt), branch, base)
		if !fetched {
			out += " " + i18n.T("en", "session.worktree.offline", base)
		}
		return out, nil
	}, nil
}

func openWatches(n *memory.Note) string {
	var open []memory.Watch
	for _, w := range n.Header.Watch {
		if !w.Done {
			open = append(open, w)
		}
	}
	if len(open) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\nIt keeps %d open watch date(s). They still come up at the start of the session from a week before their day, until marked done (task_update with watch_done); tell the user:\n", len(open))
	for _, w := range open {
		fmt.Fprintf(&b, "- %s: %s\n", w.Date, w.What)
	}
	return b.String()
}

func taskRef(id string) string {
	if id == "" {
		return " [inbox]"
	}
	return " [" + id + "]"
}

// TaskGetMax is about how long, in bytes, a task read in one go may be: what Claude Code
// takes from a tool is about 25,000 tokens. Notes are kept under it by moving old journal
// entries out when they are written (brain.archiveJournal); a note written by hand or by
// an earlier program may still be longer, and is then shortened for reading only.
var TaskGetMax = 60000

// maxPendingNext is the most of a task's next step that pending lists, in characters.
const maxPendingNext = 300

// shortened is n with the oldest entries of its journal left out when it is longer than
// TaskGetMax, and a line saying where to read them; the note itself is not changed.
func shortened(b *brain.Brain, n *memory.Note) *memory.Note {
	data, err := n.Render()
	if err != nil || len(data) <= TaskGetMax {
		return n
	}
	body, left := memory.ShortenJournal(n.Body, TaskGetMax-(len(data)-len(n.Body)), filepath.Join(b.Mem.Dir, filepath.FromSlash(n.Path)))
	if left == 0 {
		return n
	}
	cp := *n
	cp.Body = body
	return &cp
}

func render(n *memory.Note, err error) (string, error) {
	if err != nil {
		return "", err
	}
	data, err := n.Render()
	return string(data), err
}

// where is the brain a new note goes to: this space's, or the shared notes'.
func where(b *brain.Brain, shared bool) (*brain.Brain, error) {
	if !shared {
		return b, nil
	}
	return b.Shared()
}

func header(n *memory.Note, err error) (string, error) {
	if err != nil {
		return "", err
	}
	h := n.Header
	out := fmt.Sprintf("%s (%s) saved in %s", h.ID, h.Title, n.Path)
	if h.Type == "task" {
		out += fmt.Sprintf("\nstatus: %s · waits on: %s · next: %s", h.Status, h.WaitingOn, h.Next)
		if h.High() {
			out += " · importance: high"
		}
		if d, ok := h.DueDate(); ok {
			out += " · due: " + d
		}
	}
	return out, nil
}

// otherSpace is what the task tools that take space say of it.
const otherSpace = "With space, a task of another space: for what is decided here about work that lives there, " +
	"only when the user asks for it. What is read stays in this conversation, never in this space's notes; " +
	"what is written there ends in \"(from <this space>)\" and is backed up with that space."

// fromOther ends the answer of a task tool that worked on another space's task.
func fromOther(b *brain.Brain) string {
	if b.Origin() == "" {
		return ""
	}
	return "\n(This task is in space " + b.Space.Name + ", not in " + b.Origin() + ": do not copy it into " + b.Origin() + "'s notes.)\n"
}

// tooManyHigh is what a task's tool adds when the task is important and the space has
// more than brain.MaxHigh important tasks: it is saved, and the user chooses.
func tooManyHigh(b *brain.Brain, n *memory.Note) string {
	if n == nil || !n.Header.High() {
		return ""
	}
	high := b.HighTasks()
	if len(high) <= brain.MaxHigh {
		return ""
	}
	ids := make([]string, len(high))
	for i, t := range high {
		ids[i] = t.ID
	}
	return fmt.Sprintf("\nSaved, but there are now %d important tasks (%s), more than %d: a mark every task has says nothing. Tell the user, and ask which stay important (task_update with importance normal for the rest).", len(high), strings.Join(ids, ", "), brain.MaxHigh)
}
