// Package brain is the method: what can be done with a space's memory. Open a task,
// move it through its phases, write in its journal, park it, close it, see what is
// pending, capture an idea, create areas and knowledge.
//
// Every change rewrites the session index. Nothing here knows about MCP or about any
// particular assistant: the MCP server and the CLI are thin layers on top.
package brain

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/format"
	"github.com/icalvete/augmented-brain/internal/guard"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/state"
	"github.com/icalvete/augmented-brain/internal/templates"
)

// Brain is one space, open for reading and writing.
type Brain struct {
	Space     *config.Space
	Language  string
	Mem       *memory.Memory
	ConfigDir string // where the configuration and the profile live
	// Now gives today's date; tests replace it.
	Now func() time.Time
	// Problems are the files of the memory that are not valid notes. The brain works with
	// the valid ones, and never writes over a file that could not be read.
	Problems []memory.Problem
	// Fresh is what changed outside this session since it last looked (package fresh),
	// set by the MCP server before a tool runs; the tool's answer ends with it.
	Fresh string
	// Session is the assistant session the brain works for, set by the MCP server: a
	// task it opens, reads or writes becomes that session's active one (Touched). Empty
	// for the panel and the commands, which have no session of their own.
	Session state.Who
	// read are the tasks read or written during this call (Touched), which the session
	// has now seen as they are.
	read []string
	// spaces are the names of the configuration's spaces, to tell a capture sent from
	// another space (its origin must be one of them).
	spaces []string
	// inbox is the inbox as Inbox last read it from inboxData, the file's contents then.
	inboxMu   sync.Mutex
	inboxRead bool
	inboxData string
	inbox     []InboxEntry
	// archived are the files of old journal entries written since it was last emptied
	// (archiveJournal).
	archived []string
	// origin is the space of the session that opened this brain through Other: its
	// journal lines say so. Empty for the session's own space.
	origin string
	// IndexProblem is why the index (MEMORY.md) could not be written after a note was
	// saved: the note stands, and the next write tries the index again. The MCP server
	// adds it to the tool's answer, so a retry does not write the note twice.
	IndexProblem error
}

// KnowSpaces tells a brain built by hand (not by Open) the spaces of the
// configuration, so it can tell captures sent from another space.
func (b *Brain) KnowSpaces(names []string) { b.spaces = names }

func (b *Brain) spaceSet() map[string]bool {
	set := map[string]bool{}
	for _, n := range b.spaces {
		set[n] = true
	}
	return set
}

// Read returns the tasks read or written through Touched since the brain was opened.
func (b *Brain) Read() []string { return b.read }

// Open loads the space's memory. A file that is not a valid note does not stop the
// rest: it is left out, listed in Problems, and never written over.
func Open(c *config.Config, s *config.Space) (*Brain, error) {
	if err := format.CheckNotes(s.Memory, c.Language); err != nil {
		return nil, err // written by a newer program: writing here could break them
	}
	m, problems, err := memory.LoadSpace(s.Memory, c.SharedDir())
	if err != nil {
		return nil, err
	}
	return &Brain{Space: s, Language: c.Language, Mem: m, ConfigDir: c.Dir, Now: time.Now, Problems: problems, spaces: c.SpaceNames()}, nil
}

// Shared opens the shared notes, the rules and knowledge that apply in every space, to
// write one there. The folder is made the first time.
func (b *Brain) Shared() (*Brain, error) {
	dir := filepath.Join(b.ConfigDir, config.SharedFolder)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		if err := format.Write(dir, format.Notes()); err != nil {
			return nil, err
		}
	}
	if err := format.CheckNotes(dir, b.Language); err != nil {
		return nil, err
	}
	m, problems, err := memory.LoadShared(dir)
	if err != nil {
		return nil, err
	}
	s := &config.Space{Name: config.SharedFolder, Memory: dir}
	return &Brain{Space: s, Language: b.Language, Mem: m, ConfigDir: b.ConfigDir, Now: b.Now, Problems: problems}, nil
}

// broken reports whether the file at path (relative to the memory folder) is one that
// could not be read as a note.
func (b *Brain) broken(path string) bool {
	for _, p := range b.Problems {
		if p.Path == path {
			if n, ok := b.Mem.Notes[strings.TrimSuffix(filepath.Base(path), ".md")]; !ok || n.Path != path {
				return true
			}
		}
	}
	return false
}

// ProblemsNote says, for the assistant, which files are not valid notes and how to fix
// them; empty when all are. At most max files are named.
func ProblemsNote(problems []memory.Problem, max int) string {
	if len(problems) == 0 {
		return ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%d files of this space are not valid notes; they are left out until fixed, and nothing writes over them:\n", len(problems))
	for i, p := range problems {
		if i == max {
			fmt.Fprintf(&out, "- and %d more\n", len(problems)-max)
			break
		}
		fmt.Fprintf(&out, "- %s\n", p.Error())
	}
	out.WriteString("Tell the user, in their language, and offer to fix each file (its header, between the --- lines at the top); `augmented-brain check` in the space's folder lists them all.\n")
	for _, p := range problems {
		if _, ok := p.Newer(); ok {
			out.WriteString("A field this version does not know most likely comes from a newer augmented brain (another computer, or a session started after an update): unless it is plainly a typo of a known field, do not remove it or rewrite the note; tell the user to update with `augmented-brain update`.\n")
			break
		}
	}
	return out.String()
}

// today is the date of b.Now (local time), as the notes write dates.
func (b *Brain) today() string { return b.Now().Format(memory.DateLayout) }

// save writes a note, keeps it in memory and rebuilds the index. A note it refuses
// leaves no file written.
func (b *Brain) save(n *memory.Note) error {
	if err := b.refuse(n); err != nil {
		return err
	}
	if _, err := b.archiveJournal(n); err != nil {
		return err
	}
	n.Header.Updated = b.today()
	if err := memory.Save(b.Mem.Dir, n); err != nil {
		return err
	}
	b.Mem.Notes[n.Header.ID] = n
	if b.origin != "" && b.ConfigDir != "" {
		_ = state.MarkOutside(b.ConfigDir, b.Space.Name, time.Now())
	}
	// The note is saved: an index that cannot be written is told, not an error, or the
	// assistant would write the same change again.
	if _, err := b.Mem.WriteIndex(b.Language); err != nil {
		b.IndexProblem = err
	}
	return nil
}

// refuse says why save would not write n, before anything is written for it: a file
// that is not a valid note, a field too long, a new secret, a header that is not right.
// Everything that can refuse the note is checked here, so a refused change leaves
// nothing behind, not even its journal's archive or a copy in archive/.
func (b *Brain) refuse(n *memory.Note) error {
	if b.broken(n.Path) {
		return i18n.Errorf("err.note.invalid", n.Path)
	}
	if err := checkHeader(n, b.Mem.Notes[n.Header.ID]); err != nil {
		return err
	}
	if err := noNewSecret(n, b.Mem.Notes[n.Header.ID]); err != nil {
		return err
	}
	return n.Validate()
}

// noNewSecret refuses a note that would hold more secrets than its old version (nil:
// none): the backup would refuse the whole space for it. A note that already held one,
// as an import may leave, can still be changed, so it can be fixed.
func noNewSecret(n, old *memory.Note) error {
	data, err := n.Render()
	if err != nil {
		return err
	}
	what := guard.FindSecret(string(data))
	if what == "" {
		return nil
	}
	if old != nil {
		if before, err := old.Render(); err == nil && guard.CountSecrets(string(data)) <= guard.CountSecrets(string(before)) {
			return nil // no new one: the note can be fixed
		}
	}
	return secretError(what)
}

// secretError is why a write with a secret in it is refused, worded as the guard's.
func secretError(what string) error {
	return i18n.Errorf("err.secret.in", what)
}

func (b *Brain) get(id, kind string) (*memory.Note, error) {
	n, ok := b.Mem.Notes[id]
	if !ok {
		return nil, i18n.Errorf("err.note.missing", kind, id)
	}
	if kind != "" && n.Header.Type != kind {
		return nil, i18n.Errorf("err.note.kind", id, n.Header.Type, kind)
	}
	return n, nil
}

// ---- tasks ----

// NewTaskInput describes a task to open.
type NewTaskInput struct {
	Title   string
	Summary string
	Area    string // area id; empty means the parent's area, or area-general when it exists
	Parent  string // optional: the id of the task this one is a part of (a subtask)
	// Goal and DoneWhen go into the Definition, when given.
	Goal, DoneWhen string
	// Importance is "high" or "normal" (the default); Due is the task's deadline, a
	// date (YYYY-MM-DD). Both optional.
	Importance, Due string
}

// NewTask opens a task in the definition phase, waiting on the user.
func (b *Brain) NewTask(in NewTaskInput) (*memory.Note, error) {
	if strings.TrimSpace(in.Title) == "" {
		return nil, i18n.Errorf("err.task.title")
	}
	var parent *memory.Note
	if in.Parent != "" {
		var err error
		if parent, err = b.parent(in.Parent); err != nil {
			return nil, err
		}
	}
	area := in.Area
	if area == "" && parent != nil {
		area = parent.Header.Area
	}
	if area == "" {
		if _, ok := b.Mem.Notes["area-general"]; ok {
			area = "area-general"
		}
	} else if _, err := b.get(area, "area"); err != nil {
		return nil, err
	}
	imp := ""
	if in.Importance != "" {
		var err error
		if imp, err = checkImportance(in.Importance); err != nil {
			return nil, err
		}
	}
	due := strings.TrimSpace(in.Due)
	if due != "" {
		if err := checkDate(due); err != nil {
			return nil, err
		}
	}
	id := b.newID("task", Slug(in.Title))
	tmpl, err := templates.FS.ReadFile(b.lang() + "/task.md")
	if err != nil {
		return nil, err
	}
	next := b.text("next")
	body := strings.NewReplacer("{{SUMMARY}}", memory.OneLine(in.Summary), "{{NEXT}}", next, "{{DATE}}", b.today()).Replace(string(tmpl))
	if g := oneLine(in.Goal); g != "" {
		body = setLine(body, "goal", g)
	}
	if d := oneLine(in.DoneWhen); d != "" {
		body = setLine(body, "done", d)
	}
	n := &memory.Note{
		Path: memory.PathFor("task", id),
		Header: memory.Header{
			ID: id, Type: "task", Title: in.Title, Summary: in.Summary, Area: area,
			Created: b.today(), Parent: in.Parent, Status: "definition", WaitingOn: "me", Next: next,
			Importance: imp, Due: due,
		},
		Body: body,
	}
	return n, b.save(n)
}

// parent checks that id can take a subtask: a task, not closed, and not a subtask
// itself (subtasks go one level deep only).
func (b *Brain) parent(id string) (*memory.Note, error) {
	p, err := b.Task(id)
	if err != nil {
		return nil, i18n.Errorf("err.task.parent", err)
	}
	if p.Header.Parent != "" {
		return nil, i18n.Errorf("err.task.deep", id, p.Header.Parent, p.Header.Parent, id)
	}
	if p.Header.Status == "closed" {
		return nil, i18n.Errorf("err.task.parentclosed", id)
	}
	return p, nil
}

// setParent gives the task of header h the parent id, or takes its parent away when
// id is NoParent, and returns the journal lines that say so. A parent is checked as
// in NewTask; the task must not be the parent itself nor have subtasks of its own, as
// subtasks go one level deep (so parents never loop). With followArea, a task that
// gets a parent moves to the parent's area.
func (b *Brain) setParent(h *memory.Header, id string, followArea bool) ([]string, error) {
	id = strings.TrimSpace(id)
	if id == NoParent {
		if h.Parent == "" {
			return nil, nil
		}
		old := h.Parent
		h.Parent = ""
		return []string{fmt.Sprintf(b.text("parent.removed"), old)}, nil
	}
	if id == h.Parent {
		return nil, nil
	}
	if id == h.ID {
		return nil, i18n.Errorf("err.task.parentself", id)
	}
	p, err := b.parent(id)
	if err != nil {
		return nil, err
	}
	if kids := b.Mem.Children(h.ID); len(kids) > 0 {
		ids := make([]string, len(kids))
		for i, k := range kids {
			ids[i] = k.Header.ID
		}
		return nil, i18n.Errorf("err.task.haschildren", h.ID, strings.Join(ids, ", "))
	}
	var lines []string
	if h.Parent == "" {
		lines = append(lines, fmt.Sprintf(b.text("parent.set"), id))
	} else {
		lines = append(lines, fmt.Sprintf(b.text("parent.moved"), h.Parent, id))
	}
	h.Parent = id
	if followArea && p.Header.Area != "" && p.Header.Area != h.Area {
		lines = append(lines, fmt.Sprintf(b.text("parent.area"), h.Area, p.Header.Area))
		h.Area = p.Header.Area
	}
	return lines, nil
}

// openChildren refuses to close a task while any of its subtasks is not closed.
func (b *Brain) openChildren(id string) error {
	var open []string
	for _, c := range b.Mem.Children(id) {
		if c.Header.Status != "closed" {
			open = append(open, fmt.Sprintf("%s (%s, %s)", c.Header.ID, c.Header.Title, c.Header.Status))
		}
	}
	if len(open) > 0 {
		return i18n.Errorf("err.task.openchildren", id, strings.Join(open, "; "))
	}
	return nil
}

// Task returns a task.
func (b *Brain) Task(id string) (*memory.Note, error) { return b.get(id, "task") }

// UpdateInput changes some fields of a task; empty fields stay as they are.
type UpdateInput struct {
	ID        string
	Status    string
	WaitingOn string
	Next      string
	Summary   string
	Area      string
	// Importance is "high", or "normal" to take the mark away; Due is a deadline
	// (YYYY-MM-DD), or NoDue to take it away. Each change goes into the journal.
	Importance, Due string
	// Clear empties fields by name: "waiting_on", "next", "summary", "area", "parent",
	// "importance", "due". The MCP
	// tool never sets it (a blank there keeps the field); the panel does, when the
	// user empties a field. A live task still needs waiting_on and next.
	Clear []string
	// Title is the task's new title; its id stays, so every link to it still works.
	Title string
	// WatchDate and WatchWhat add a watch date; WatchDone marks those of that day done.
	WatchDate, WatchWhat, WatchDone string
	// WatchDrop takes out the watch dates of that day, done or not; with WatchDropWhat,
	// only the one that says that. It runs before WatchDate, so both together move one:
	// the journal then says it moved.
	WatchDrop, WatchDropWhat string
	// Reopen says why a closed task opens again: a closed task changes status only with
	// it, so it never reopens by a slip.
	Reopen string
	// Result is what a task closed by Status "closed" achieved, as in Close. Without it
	// the task still closes (task_update always could), with a line saying no result
	// was given.
	Result string
	// Parent makes the task a subtask of that task, or moves it to it; NoParent (the
	// value "none" in the MCP tool, or Clear "parent") makes it a task of its own.
	// Without Area, a task given a parent takes the parent's area, as in NewTask.
	Parent string
}

// NoParent is the Parent that takes a task's parent away.
const NoParent = "none"

// phaseOrder are the phases a task goes through, in order; parked and someday pause it
// and are not in it.
var phaseOrder = []string{"definition", "analysis", "plan", "execution", "validation", "closed"}

// Update changes a task's header, all of it or nothing: the note is written once, after
// every change has been checked. A change of status is written in the journal.
func (b *Brain) Update(in UpdateInput) (*memory.Note, error) {
	n, err := b.Task(in.ID)
	if err != nil {
		return nil, err
	}
	cp := *n
	h := &cp.Header
	h.Watch = slices.Clone(h.Watch) // the note in the index stays as it was until saved
	old := h.Status
	var lines []string // journal lines for what the header does not show
	if t := strings.TrimSpace(in.Title); t != "" && t != h.Title {
		lines = append(lines, fmt.Sprintf(b.text("title"), h.Title, memory.OneLine(t)))
		h.Title = t
	}
	if in.Status != "" {
		h.Status = in.Status
	}
	if in.WaitingOn != "" {
		h.WaitingOn = in.WaitingOn
	}
	if in.Next != "" {
		h.Next = in.Next
	}
	if in.Summary != "" {
		h.Summary = in.Summary
	}
	if in.Area != "" {
		if _, err := b.get(in.Area, "area"); err != nil {
			return nil, err
		}
		h.Area = in.Area
	}
	for _, f := range in.Clear {
		switch f {
		case "waiting_on":
			h.WaitingOn = ""
		case "next":
			h.Next = ""
		case "summary":
			h.Summary = ""
		case "area":
			h.Area = ""
		case "parent":
			in.Parent = NoParent
		case "importance":
			in.Importance = NormalImportance
		case "due":
			in.Due = NoDue
		default:
			return nil, i18n.Errorf("err.task.clear", f)
		}
	}
	if in.Parent != "" {
		l, err := b.setParent(h, in.Parent, in.Area == "")
		if err != nil {
			return nil, err
		}
		lines = append(lines, l...)
	}
	l, err := b.setPriority(h, in.Importance, in.Due)
	if err != nil {
		return nil, err
	}
	lines = append(lines, l...)
	var dropped []memory.Watch
	if in.WatchDrop != "" {
		if err := checkDate(in.WatchDrop); err != nil {
			return nil, err
		}
		what := memory.OneLine(in.WatchDropWhat)
		kept := h.Watch[:0:0]
		for _, w := range h.Watch {
			if w.Date == in.WatchDrop && (what == "" || w.What == what) {
				dropped = append(dropped, w)
				continue
			}
			kept = append(kept, w)
		}
		if len(dropped) == 0 {
			return nil, i18n.Errorf("err.watch.drop", in.ID, in.WatchDrop)
		}
		h.Watch = kept
	}
	if in.WatchDate != "" {
		if err := checkDate(in.WatchDate); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.WatchWhat) == "" {
			return nil, i18n.Errorf("err.watch.what")
		}
		h.Watch = append(h.Watch, memory.Watch{Date: in.WatchDate, What: memory.OneLine(in.WatchWhat)})
		sort.SliceStable(h.Watch, func(i, j int) bool { return h.Watch[i].Date < h.Watch[j].Date })
	}
	if in.WatchDone != "" {
		hit := false
		for i := range h.Watch {
			if h.Watch[i].Date == in.WatchDone && !h.Watch[i].Done {
				h.Watch[i].Done = true
				hit = true
			}
		}
		if !hit {
			return nil, i18n.Errorf("err.watch.none", in.ID, in.WatchDone)
		}
	}
	for _, w := range dropped {
		if len(dropped) == 1 && in.WatchDate != "" && memory.OneLine(in.WatchWhat) == w.What {
			lines = append(lines, fmt.Sprintf(b.text("watch.moved"), w.Date, in.WatchDate, w.What))
			continue
		}
		lines = append(lines, fmt.Sprintf(b.text("watch.dropped"), w.Date, w.What))
	}
	for _, l := range lines {
		cp.Body = b.journalLine(cp.Body, l)
	}
	if h.Status == "closed" && old != "closed" {
		if err := b.openChildren(h.ID); err != nil {
			return nil, err
		}
	}
	reopen := strings.TrimSpace(in.Reopen)
	if old == "closed" && h.Status != "closed" && slices.Contains(memory.Statuses, h.Status) && reopen == "" {
		return nil, closedTask(n)
	}
	if h.Status == "closed" && old != "closed" {
		// Closing through a change of status is closing: the same note as Close.
		result := strings.TrimSpace(in.Result)
		if result == "" {
			result = b.text("closed.noresult")
		}
		b.closeNote(&cp, result)
		return &cp, b.save(&cp)
	}
	// The essentials' "where it is" and "next" lines follow the header: before, only
	// Park rewrote them, and a task that moved from phase to phase without being parked
	// kept "just opened" and its first next step for good (22-nov: 10 tasks so).
	if h.Next != n.Header.Next && h.Next != "" {
		cp.Body = setLine(cp.Body, "next", oneLine(h.Next))
	}
	if h.Status != old {
		where := fmt.Sprintf(b.text("where.status"), i18n.T(b.Language, "panel.status."+h.Status), b.today())
		if h.Status == "parked" || h.Status == "someday" {
			where = fmt.Sprintf(b.text("where.parked"), b.today())
		}
		cp.Body = setLine(cp.Body, "where", where)
	}
	if h.Status != old {
		// Skipping phases is allowed (a small task may go straight to execution), and
		// written down, so it is seen; reopening says why.
		line := fmt.Sprintf(b.text("status"), old, h.Status)
		from, to := slices.Index(phaseOrder, old), slices.Index(phaseOrder, h.Status)
		if from >= 0 && to > from+1 {
			line = fmt.Sprintf(b.text("status.skipped"), old, h.Status, strings.Join(phaseOrder[from+1:to], ", "))
		}
		if old == "closed" {
			line = fmt.Sprintf(b.text("status.reopened"), h.Status, oneLine(reopen))
		}
		cp.Body = b.journalLine(cp.Body, line)
	}
	return &cp, b.save(&cp)
}

// Journal adds a dated entry at the end of a task: the journal is its last section.
func (b *Brain) Journal(id, entry string) (*memory.Note, error) {
	n, err := b.Task(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(entry) == "" {
		return nil, i18n.Errorf("err.journal.empty")
	}
	if err := tooLong("err.what.journal", entry, maxJournal, longText); err != nil {
		return nil, err
	}
	cp := *n
	cp.Body = b.journalLine(cp.Body, entry)
	return &cp, b.save(&cp)
}

// text is one of the entries the program writes into notes itself, in the user's
// language (i18n, "note.<key>").
func (b *Brain) text(key string) string { return i18n.T(b.Language, "note."+key) }

// JournalText adds to a task's journal one of the entries the program writes itself,
// in the user's language.
func (b *Brain) JournalText(key, id string, args ...any) (*memory.Note, error) {
	return b.Journal(id, fmt.Sprintf(b.text(key), args...))
}

func (b *Brain) journalLine(body, entry string) string {
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	entry = multiline(entry)
	if b.origin != "" {
		entry += fromMark(b.origin)
	} else {
		entry = b.ownWords(entry, false)
	}
	return body + memory.DatedLine(b.today(), entry)
}

// ParkInput pauses a task without losing anything.
type ParkInput struct {
	ID         string
	Next       string // exactly how to resume it
	WaitingOn  string // who it waits on now; empty keeps it
	Essentials string // new text for the task's first section; empty keeps it
	Someday    bool   // not for weeks: leaves the session index
}

// Park pauses a task: status parked (or someday), the next step, a journal entry, and
// optionally a rewritten essentials section (the first section of the body).
func (b *Brain) Park(in ParkInput) (*memory.Note, error) {
	in.Next = memory.OneLine(in.Next)
	if in.Next == "" {
		return nil, i18n.Errorf("err.park.next")
	}
	n, err := b.Task(in.ID)
	if err != nil {
		return nil, err
	}
	if err := closedTask(n); err != nil {
		return nil, err
	}
	cp := *n
	cp.Header.Status = "parked"
	if in.Someday {
		cp.Header.Status = "someday"
	}
	cp.Header.Next = in.Next
	if in.WaitingOn != "" {
		cp.Header.WaitingOn = in.WaitingOn
	}
	entry := fmt.Sprintf(b.text("parked"), in.Next)
	if in.Essentials == "" {
		// Without new essentials, at least where it is and the next step are current.
		cp.Body = setLine(cp.Body, "where", fmt.Sprintf(b.text("where.parked"), b.today()))
		cp.Body = setLine(cp.Body, "next", oneLine(in.Next))
	} else {
		if body, ok := replaceFirstSection(cp.Body, in.Essentials); ok {
			cp.Body = body
		} else {
			// No safe place to put them: keep them in the journal, never lose text.
			entry += " " + strings.Join(strings.Fields(in.Essentials), " ")
		}
	}
	cp.Body = b.journalLine(cp.Body, entry)
	return &cp, b.save(&cp)
}

// closedTask refuses a change that would open a closed task again or change what it
// was closed with (Park, the steps): only Update with reopen opens it.
func closedTask(n *memory.Note) error {
	if n.Header.Status != "closed" {
		return nil
	}
	return i18n.Errorf("err.task.closed", n.Header.ID)
}

// Close marks a task closed with its result. It is never deleted.
func (b *Brain) Close(id, result string) (*memory.Note, error) {
	if strings.TrimSpace(result) == "" {
		return nil, i18n.Errorf("err.close.result")
	}
	n, err := b.Task(id)
	if err != nil {
		return nil, err
	}
	// Closing again would write over the result it was closed with.
	if n.Header.Status == "closed" {
		return nil, i18n.Errorf("err.close.already", id)
	}
	if err := b.openChildren(id); err != nil {
		return nil, err
	}
	cp := *n
	b.closeNote(&cp, result)
	return &cp, b.save(&cp)
}

// closeNote writes into a copy of a task what closing it says: the status, no next
// step and no one to wait on, "where it is" and "next" in its first sections, and the
// result in the journal. Close and Update (status "closed") both go through it.
func (b *Brain) closeNote(cp *memory.Note, result string) {
	cp.Header.Status = "closed"
	cp.Header.Next = ""
	cp.Header.WaitingOn = ""
	cp.Body = setLine(cp.Body, "where", fmt.Sprintf(b.text("where.closed"), b.today(), oneLine(result)))
	cp.Body = setLine(cp.Body, "next", b.text("next.closed"))
	cp.Body = b.journalLine(cp.Body, fmt.Sprintf(b.text("closed"), result))
}

// setLine writes value after the first "- <label>:" line of body, with the label in
// either language (Essentials and Definition); a body without one is left as it is.
func setLine(body, key, value string) string {
	lines := strings.SplitAfter(body, "\n")
	end := len(lines)
	if heads := memory.Headings(lines); len(heads) > 2 {
		end = heads[2] // the first two sections only
	}
	for i, l := range lines[:end] {
		for _, label := range i18n.All("note.label." + key) {
			if strings.HasPrefix(l, "- "+label+":") {
				end := ""
				if strings.HasSuffix(l, "\n") {
					end = "\n"
				}
				lines[i] = "- " + label + ": " + value + end
				return strings.Join(lines, "")
			}
		}
	}
	return body
}

// oneLine joins text into one line.
func oneLine(text string) string { return memory.OneLine(text) }

// replaceFirstSection swaps the text under the first level-2 heading ("## " at the start
// of a line, outside code blocks) for text. It only does so when another level-2
// heading follows, so the rest of the task, the journal above all, is never touched;
// otherwise it reports false and changes nothing.
func replaceFirstSection(body, text string) (string, bool) {
	lines := strings.SplitAfter(body, "\n")
	heads := memory.Headings(lines)
	if len(heads) < 2 {
		return body, false
	}
	first, next := heads[0], heads[1]
	head := strings.Join(lines[:first+1], "")
	if !strings.HasSuffix(head, "\n") {
		head += "\n"
	}
	return head + strings.TrimSpace(text) + "\n\n" + strings.Join(lines[next:], ""), true
}

// ---- pending ----

// Item is one line of the pending report.
type Item struct {
	ID, Title, Area, Status, WaitingOn, Next string
	// Parent is the id of the task this one is part of, and ParentTitle its title;
	// Sub is true when the item is listed right under its parent.
	Parent, ParentTitle   string
	Sub                   bool
	StepsDone, StepsTotal int
	// High is set for an important task; Due is its deadline, when it has one.
	High bool
	Due  string
}

// Due is a watch date, or a task's deadline, that has come or is near.
type Due struct {
	TaskID, Date, What string
	Days               int  // negative when overdue
	Deadline           bool // the task's deadline (What is its title), not a watch date
}

// Pending returns the live tasks, in the order of memory.CompareTasks (a deadline
// first, then the important ones, then those waiting on the user), and the watch dates
// and deadlines due within the next `within` days.
func (b *Brain) Pending(within int) ([]Item, []Due) {
	var items []Item
	var due []Due
	today := b.today()
	tasks := b.Mem.OfType("task")
	memory.SortTasks(tasks)
	for _, n := range tasks {
		h := n.Header
		// A closed task is no longer pending, but its watch dates still are: closing
		// is when the checks for later are written down.
		if h.Status != "someday" && h.Status != "closed" {
			it := Item{ID: h.ID, Title: h.Title, Area: h.Area, Status: h.Status, WaitingOn: h.WaitingOn, Next: h.Next,
				Parent: h.Parent, Sub: b.Mem.Nested(n)}
			if p := b.Mem.ParentOf(n); p != nil {
				it.ParentTitle = p.Header.Title
			}
			it.StepsDone, it.StepsTotal = memory.StepCount(n.Body)
			it.High = h.High()
			if d, ok := h.DueDate(); ok {
				it.Due = d
				if days, ok := memory.DaysBetween(today, d); ok && days <= within {
					due = append(due, Due{TaskID: h.ID, Date: d, What: h.Title, Days: days, Deadline: true})
				}
			}
			items = append(items, it)
		}
		for _, w := range h.Watch {
			days, ok := memory.DaysBetween(today, w.Date)
			if !ok || w.Done {
				continue
			}
			if days <= within {
				due = append(due, Due{TaskID: h.ID, Date: w.Date, What: w.What, Days: days})
			}
		}
	}
	items = nest(items)
	sort.SliceStable(due, func(i, j int) bool { return due[i].Date < due[j].Date })
	return items, due
}

// nest puts every subtask listed under its parent right after it, keeping the order of
// the rest.
func nest(items []Item) []Item {
	subs := map[string][]Item{}
	for _, i := range items {
		if i.Sub {
			subs[i.Parent] = append(subs[i.Parent], i)
		}
	}
	out := make([]Item, 0, len(items))
	for _, i := range items {
		if !i.Sub {
			out = append(out, i)
			out = append(out, subs[i.ID]...)
		}
	}
	return out
}

// ---- inbox, areas, knowledge ----

// Capture adds a dated line to the inbox, to be processed in the weekly review. With a
// remind date (YYYY-MM-DD), the session start brings it up again on that day.
func (b *Brain) Capture(text, remind string) error { return b.capture(text, remind, "") }

// CaptureTo notes something in the inbox of another space of the configuration, marked
// with the space it comes from; it comes up at the start of that space's next session
// until it is done there (InboxDoneEntry, capture_done). The target space is opened
// as any other: notes of a newer program are refused. Naming this same space is a
// plain capture.
func (b *Brain) CaptureTo(space, text, remind string) (string, error) {
	space = strings.TrimSpace(space)
	if space == "" || space == b.Space.Name {
		return b.Space.Name, b.Capture(text, remind)
	}
	if b.ConfigDir == "" {
		return "", i18n.Errorf("err.space.noconfig")
	}
	c, err := config.Load(b.ConfigDir)
	if err != nil {
		return "", err
	}
	target, ok := c.Spaces[space]
	if !ok {
		return "", i18n.Errorf("err.space.missing", space, strings.Join(c.SpaceNames(), ", "))
	}
	other, err := b.open(c, target)
	if err != nil {
		return "", err
	}
	return space, other.capture(text, remind, b.Space.Name)
}

// Other opens the brain of another space of the configuration, by name, for a task
// the user wants to read or write from this session (the tools' space parameter).
// Empty or this space's name gives b itself. Every journal line written through the
// other brain ends in this space's mark, "(from <space>)", so whoever reads it there
// knows where it was decided; the other space is marked as written from outside
// (package state), so the next session end backs it up.
func (b *Brain) Other(space string) (*Brain, error) {
	space = strings.TrimSpace(space)
	if space == "" || space == b.Space.Name {
		return b, nil
	}
	if b.ConfigDir == "" {
		return nil, i18n.Errorf("err.space.noconfig")
	}
	c, err := config.Load(b.ConfigDir)
	if err != nil {
		return nil, err
	}
	target, ok := c.Spaces[space]
	if !ok {
		return nil, i18n.Errorf("err.space.missing", space, strings.Join(c.SpaceNames(), ", "))
	}
	other, err := b.open(c, target)
	if err != nil {
		return nil, err
	}
	other.origin = b.Space.Name
	return other, nil
}

// Origin is the space whose session opened this brain through Other; empty for the
// session's own.
func (b *Brain) Origin() string { return b.origin }

// open opens another space with this brain's clock.
func (b *Brain) open(c *config.Config, s *config.Space) (*Brain, error) {
	other, err := Open(c, s)
	if err != nil {
		return nil, err
	}
	other.Now = b.Now
	return other, nil
}

func (b *Brain) capture(text, remind, from string) error {
	text, err := b.captureText(text, remind, from)
	if err != nil {
		return err
	}
	// The inbox is small: it is written whole, so a crash never leaves half a line, and
	// a last line with no newline (written by hand) keeps the capture on a line of its own.
	data, err := os.ReadFile(b.inboxPath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}
	data = append(data, memory.DatedLine(b.today(), text)...)
	return paths.WriteAtomicNoLink(b.inboxPath(), data, 0o600)
}

// captureText is what an inbox line holds after its date: the text, the origin of a
// capture sent from another space and the reminder, checked.
func (b *Brain) captureText(text, remind, from string) (string, error) {
	text = memory.OneLine(text)
	if text == "" {
		return "", i18n.Errorf("err.capture.empty")
	}
	if err := tooLong("err.what.capture", text, maxCapture, longText); err != nil {
		return "", err
	}
	if from != "" {
		text += fromMark(from)
	} else {
		text = b.ownWords(text, true)
	}
	if remind != "" {
		if err := checkDate(remind); err != nil {
			return "", err
		}
		text += " (remind: " + remind + ")"
	}
	if what := guard.FindSecret(text); what != "" {
		return "", secretError(what)
	}
	return text, nil
}

// NewArea creates an area: a responsibility with no end date.
func (b *Brain) NewArea(title, summary string) (*memory.Note, error) {
	if strings.TrimSpace(title) == "" {
		return nil, i18n.Errorf("err.area.title")
	}
	id, err := b.freshID("area", title)
	if err != nil {
		return nil, err
	}
	n := &memory.Note{
		Path:   memory.PathFor("area", id),
		Header: memory.Header{ID: id, Type: "area", Title: title, Summary: summary, Created: b.today()},
		Body:   "",
	}
	return n, b.save(n)
}

// UpdateArea changes an area's title (empty keeps it: an area always has one) and its
// summary (empty clears it). The id stays, so every task in the area stays in it.
func (b *Brain) UpdateArea(id, title, summary string) (*memory.Note, error) {
	old, err := b.get(id, "area")
	if err != nil {
		return nil, err
	}
	cp := *old
	if t := strings.TrimSpace(title); t != "" {
		cp.Header.Title = t
	}
	cp.Header.Summary = strings.TrimSpace(summary)
	return &cp, b.save(&cp)
}

// NewKnowledge saves a reference (how something works) or a lesson (what was learned).
func (b *Brain) NewKnowledge(kind, title, summary, area, body string) (*memory.Note, error) {
	if kind != "reference" && kind != "lesson" {
		return nil, i18n.Errorf("err.knowledge.kind", kind)
	}
	if strings.TrimSpace(title) == "" {
		return nil, i18n.Errorf("err.note.title")
	}
	if area != "" {
		if _, err := b.get(area, "area"); err != nil {
			return nil, err
		}
	}
	id, err := b.freshID(kind, title)
	if err != nil {
		return nil, err
	}
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	n := &memory.Note{
		Path:   memory.PathFor(kind, id),
		Header: memory.Header{ID: id, Type: kind, Title: title, Summary: summary, Area: area, Created: b.today()},
		Body:   body,
	}
	return n, b.save(n)
}

// NewRule saves a rule: how the assistant must work, loaded at the start of every
// session.
func (b *Brain) NewRule(title, summary, body string) (*memory.Note, error) {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(body) == "" {
		return nil, i18n.Errorf("err.rule.body")
	}
	if b.isShared() {
		if held, primary := b.held(); held {
			return nil, b.propose(Proposal{Kind: ProposeRuleNew, Rule: &RuleChange{Title: title, Summary: summary, Body: body}}, primary)
		}
	}
	id, err := b.freshID("rule", title)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	n := &memory.Note{
		Path:   memory.PathFor("rule", id),
		Header: memory.Header{ID: id, Type: "rule", Title: title, Summary: summary, Created: b.today()},
		Body:   body,
	}
	return n, b.save(n)
}

// ---- ids ----

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// accents maps the accented letters of the Latin alphabets to plain ASCII.
var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a", "ã", "a", "å", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o", "õ", "o", "ø", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ñ", "n", "ç", "c", "ß", "ss", "æ", "ae", "œ", "oe",
)

// Slug turns a title into the readable part of an id: lowercase ASCII, words joined by
// dashes, accents dropped, at most 40 characters.
func Slug(title string) string {
	s := strings.Trim(nonSlug.ReplaceAllString(accents.Replace(strings.ToLower(title)), "-"), "-")
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
	}
	if s == "" {
		s = "untitled"
	}
	return s
}

// freshID is the id for a new area, reference, lesson or rule with this title. When a
// note of the memory already has it, nothing is made up: the error says how to change
// that note instead, so a second copy is never created without anyone knowing (it was
// "-2" before). A file with that name that is not a valid note does not count.
func (b *Brain) freshID(typ, title string) (string, error) {
	base := memory.Types[typ].Prefix + Slug(title)
	if old, taken := b.Mem.Notes[base]; taken {
		how := i18n.Errorf("err.note.exists.call", base)
		if typ == "area" {
			how = i18n.Errorf("err.note.exists.area")
		}
		return "", i18n.Errorf("err.note.exists", base, old.Header.Title, how)
	}
	return b.uniqueID(base), nil
}

// newID returns a free id for a new note of that type: its prefix, then name.
func (b *Brain) newID(typ, name string) string {
	return b.uniqueID(memory.Types[typ].Prefix + name)
}

// uniqueID returns base, or base-2, base-3… when it is taken by a note or by a file
// that is not a valid one.
func (b *Brain) uniqueID(base string) string {
	id := base
	for i := 2; ; i++ {
		if _, taken := b.Mem.Notes[id]; !taken && !b.brokenID(id) {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
}

// brokenID reports whether a file named id.md, anywhere in the memory, is not valid.
func (b *Brain) brokenID(id string) bool {
	for _, p := range b.Problems {
		if strings.TrimSuffix(filepath.Base(p.Path), ".md") == id && b.broken(p.Path) {
			return true
		}
	}
	return false
}

func (b *Brain) lang() string { return i18n.Known(b.Language) }

// TaskStatuses finds a task in any space of c and says its status; found is false when
// no space has it. Spaces that cannot be read are left out.
func TaskStatuses(c *config.Config) func(id string) (status string, found bool) {
	var brains []*Brain
	for _, name := range c.SpaceNames() {
		if b, err := Open(c, c.Spaces[name]); err == nil {
			brains = append(brains, b)
		}
	}
	return func(id string) (string, bool) {
		for _, b := range brains {
			if n, err := b.Task(id); err == nil {
				return n.Header.Status, true
			}
		}
		return "", false
	}
}
