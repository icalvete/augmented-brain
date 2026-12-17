package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/dispatch"
	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/guard"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/remote"
	"github.com/icalvete/augmented-brain/internal/telegramprog"
)

// The dispatch's timer, the claude program and the model's run; variables, so tests
// never touch the real systemd or launchd, nor start a real Claude.
var (
	setDispatchTimer   = remote.SetDispatchTimer
	unsetDispatchTimer = remote.UnsetDispatchTimer
	dispatchTimerOn    = remote.DispatchTimerOn
	dispatchClaude     = func() (string, error) {
		s, err := remote.NewSystem()
		if err != nil {
			return "", err
		}
		return s.FindClaude()
	}
	dispatchClassify     = dispatch.Classify
	dispatchSubscription = dispatch.Subscription
	dispatchNow          = time.Now
)

// dispatchRunDir, in the state folder, is where the model runs: a folder with nothing
// in it, so no project's instructions are read.
const dispatchRunDir = "dispatch-run"

// cmdDispatch answers augmented-brain dispatch: on and off set and remove the timer,
// status tells how it stands, now makes a pass, and tick is the timer's pass, which
// keeps to the hours of dispatch.toml.
func cmdDispatch(args []string, out, errOut io.Writer) int {
	c, ok := loadConfig(errOut)
	if !ok {
		return 1
	}
	l := c.Language
	if len(args) != 1 {
		fmt.Fprintln(errOut, i18n.T(l, "usage.dispatch"))
		return 2
	}
	d, err := config.LoadDispatch(c.Dir)
	if err != nil && args[0] != "off" {
		fmt.Fprintln(errOut, err)
		return 1
	}
	switch args[0] {
	case "on":
		return dispatchOn(c, d, out, errOut)
	case "off":
		was, err := unsetDispatchTimer()
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		if !was {
			fmt.Fprintln(out, i18n.T(l, "dispatch.off.wasoff"))
			return 0
		}
		fmt.Fprintln(out, i18n.T(l, "dispatch.off"))
		return 0
	case "status":
		return dispatchStatus(c, d, out, errOut)
	case "now":
		return dispatchPass(c, d, out, errOut)
	case "tick":
		if !d.Open(dispatchNow().Hour()) {
			return 0
		}
		return dispatchPass(c, d, out, errOut)
	}
	fmt.Fprintln(errOut, i18n.T(l, "usage.dispatch"))
	return 2
}

// dispatchChannels names the channels as a person reads them: "mail and Jira".
func dispatchChannels(l string, channels []string) string {
	var names []string
	for _, ch := range channels {
		names = append(names, i18n.T(l, "dispatch.channel."+ch))
	}
	if n := len(names); n > 1 {
		return strings.Join(names[:n-1], ", ") + i18n.T(l, "dispatch.and") + names[n-1]
	}
	return strings.Join(names, "")
}

// dispatchOn sets the timer. The settings file is written the first time, so there is
// something to open and change.
func dispatchOn(c *config.Config, d config.Dispatch, out, errOut io.Writer) int {
	l := c.Language
	if len(d.Channels) == 0 {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.nochannels"))
		return 1
	}
	claude, err := dispatchClaude()
	if err != nil {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.noclaude"))
		return 1
	}
	// Never on an API key or a token: each pass would be paid for. The check runs in
	// the pass's own folder, which a first `on` has not made yet.
	call := dispatchCall(c, d, claude)
	if err := os.MkdirAll(call.Dir, 0o700); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if err := dispatchSubscription(context.Background(), call); errors.Is(err, dispatch.ErrNoRun) {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.norun", err))
		return 1
	} else if err != nil {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.notsubscription", err))
		return 1
	}
	file := filepath.Join(c.Dir, config.DispatchFile)
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		if err := config.SaveDispatch(c.Dir, d); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}
	if err := setDispatchTimer(c.Dir, d.Every); errors.Is(err, remote.ErrNoTimer) {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.notimer"))
		return 1
	} else if err != nil {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.timer.failed", err))
		return 1
	}
	if d.From == d.To {
		fmt.Fprintln(out, i18n.T(l, "dispatch.on.allday", d.Every, dispatchChannels(l, d.Channels), file))
	} else {
		fmt.Fprintln(out, i18n.T(l, "dispatch.on", d.Every, d.From, d.To, dispatchChannels(l, d.Channels), file))
	}
	return 0
}

// dispatchStatus tells whether the timer is set and what the last pass did.
func dispatchStatus(c *config.Config, d config.Dispatch, out, errOut io.Writer) int {
	l := c.Language
	if dispatchTimerOn() {
		if d.From == d.To {
			fmt.Fprintln(out, i18n.T(l, "dispatch.status.allday", d.Every, dispatchChannels(l, d.Channels), d.Model))
		} else {
			fmt.Fprintln(out, i18n.T(l, "dispatch.status.on", d.Every, d.From, d.To, dispatchChannels(l, d.Channels), d.Model))
		}
	} else {
		fmt.Fprintln(out, i18n.T(l, "dispatch.status.off"))
	}
	st, err := dispatch.Load(c.Dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if st.Last.At.IsZero() {
		fmt.Fprintln(out, i18n.T(l, "dispatch.status.never"))
		return 0
	}
	fmt.Fprintln(out, i18n.T(l, "dispatch.status.last", st.Last.At.Local().Format("2006-01-02 15:04"), st.Last.Tasks, st.Last.Inbox))
	if st.Last.Problem != "" {
		fmt.Fprintln(out, i18n.T(l, "dispatch.status.problem", st.Last.Problem))
	}
	return 0
}

// dispatchTasks are the live tasks of every space that can be read, and those spaces.
// A space that cannot be read (notes of a newer program) is left out: nothing is
// written there.
func dispatchTasks(c *config.Config, errOut io.Writer) (tasks []dispatch.Task, spaces []string) {
	for _, name := range c.SpaceNames() {
		b, err := brain.Open(c, c.Spaces[name])
		if err != nil {
			fmt.Fprintf(errOut, "%s: %v\n", name, i18n.Message(c.Language, err))
			continue
		}
		spaces = append(spaces, name)
		for _, n := range b.Mem.OfType("task") {
			if memory.Live(n) {
				h := n.Header
				tasks = append(tasks, dispatch.Task{Space: name, ID: h.ID, Title: h.Title, Summary: h.Summary, WaitingOn: h.WaitingOn})
			}
		}
	}
	return tasks, spaces
}

// dispatchDefault is the space whose inbox takes what names no space: the default
// space, or the first one.
func dispatchDefault(c *config.Config, spaces []string) string {
	if slices.Contains(spaces, c.DefaultSpace) {
		return c.DefaultSpace
	}
	return spaces[0]
}

// dispatchPass makes one pass: it asks the model what came in since the last one,
// checks its answer and writes each message in its task's journal or in an inbox. A
// pass that could not read a channel does not move on: the next one looks from the
// same date, and what was handed out is not handed out again.
func dispatchPass(c *config.Config, d config.Dispatch, out, errOut io.Writer) int {
	l := c.Language
	if len(d.Channels) == 0 {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.nochannels"))
		return 1
	}
	unlock, busy, err := dispatch.Lock(c.Dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if busy {
		fmt.Fprintln(out, i18n.T(l, "dispatch.busy"))
		return 0
	}
	defer unlock()
	st, err := dispatch.Load(c.Dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	tasks, spaces := dispatchTasks(c, errOut)
	if len(spaces) == 0 {
		return 1
	}
	def := dispatchDefault(c, spaces)
	now := dispatchNow()
	st.Last = dispatch.Pass{At: now}

	answer, err := dispatchAsk(c, d, st.From(now), now, tasks, spaces)
	if errors.Is(err, dispatch.ErrNoRun) {
		err = errors.New(i18n.T(l, "dispatch.norun", err))
	} else if errors.Is(err, dispatch.ErrNotSubscription) {
		err = errors.New(i18n.T(l, "dispatch.notsubscription", err))
	}
	if err != nil {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.failed", err))
		st.Last.Problem = err.Error()
		dispatchTell(c, def, &st, "run", st.Last.Problem, errOut)
		if err := dispatch.Save(c.Dir, st); err != nil {
			fmt.Fprintln(errOut, err)
		}
		return 1
	}

	items, keys := dispatch.Sort(answer, tasks, spaces, def, st.Seen)
	failed := false
	var brought []dispatch.Item
	for _, it := range items {
		line, err := dispatchWrite(c, it)
		if err != nil {
			// Not remembered: the next pass brings it again.
			fmt.Fprintf(errOut, "%s %s: %v\n", it.Channel, it.Ref, i18n.Message(l, err))
			keys = slices.DeleteFunc(keys, func(k string) bool { return strings.HasPrefix(k, it.Channel+":"+it.Ref+"@") })
			failed = true
			continue
		}
		if it.Route == dispatch.ToTask {
			st.Last.Tasks++
		} else {
			st.Last.Inbox++
		}
		brought = append(brought, it)
		fmt.Fprintln(out, line)
	}
	// A session waiting on a task that got something hears of it now, not when the
	// person next writes to it: one wake for each task, at most a few a pass.
	woken := 0
	for _, task := range dispatchTasksBrought(brought) {
		if woken == dispatchWakeMax {
			break
		}
		ok, err := dispatchWake(c, task, i18n.T(l, "dispatch.wake.message", task))
		if err != nil && !errors.Is(err, remote.ErrUnsupported) {
			fmt.Fprintln(errOut, i18n.T(l, "dispatch.wake.failed", task, err))
		}
		if ok {
			woken++
		}
	}
	// A note nobody reads is not news: the person hears of it, on Telegram.
	if len(brought) > 0 {
		if err := dispatchTellMe(dispatchNews(l, brought, tasks)); err != nil && !errors.Is(err, errNoTelegram) {
			fmt.Fprintln(errOut, i18n.T(l, "dispatch.tell.failed", i18n.Message(l, err)))
		}
	}
	st.Remember(keys, now)
	st.Last.Problem = dispatch.Problem(answer.Errors)
	if st.Last.Problem == "" {
		st.Told = ""
		if !failed {
			st.Since = now
		}
	} else {
		fmt.Fprintln(errOut, i18n.T(l, "dispatch.unread", st.Last.Problem))
		dispatchTell(c, def, &st, st.Last.Problem, st.Last.Problem, errOut)
	}
	if err := dispatch.Save(c.Dir, st); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	fmt.Fprintln(out, i18n.T(l, "dispatch.done", st.Last.Tasks, st.Last.Inbox))
	if failed || st.Last.Problem != "" {
		return 1
	}
	return 0
}

// dispatchWakeMax is how many sessions one pass wakes at most: each one costs a turn.
const dispatchWakeMax = 3

// dispatchWake wakes the session of a task, when one waits (remote.WakeTask). A
// variable, for tests.
var dispatchWake = func(c *config.Config, task, message string) (bool, error) {
	sys, err := remote.NewSystem()
	if err != nil {
		return false, err
	}
	return sys.WakeTask(c, task, message)
}

// dispatchTasksBrought gives each task that got something once, in order.
func dispatchTasksBrought(items []dispatch.Item) []string {
	var out []string
	for _, it := range items {
		if it.Route == dispatch.ToTask && !slices.Contains(out, it.Task) {
			out = append(out, it.Task)
		}
	}
	return out
}

// errNoTelegram: Telegram is not set up here, so the news stays in the notes.
var errNoTelegram = errors.New("telegram is not set up")

// dispatchTellMe sends text to the person's own Saved Messages on Telegram, from their
// account. A variable, for tests.
var dispatchTellMe = func(text string) error {
	path := telegramprog.Path()
	if path == "" || !telegramprog.SessionSaved() {
		return errNoTelegram
	}
	var r struct {
		Sent int `json:"sent"`
	}
	err := telegramprog.Call(context.Background(), path, []string{"send", "--chat", "me"}, text, &r)
	if errors.Is(err, telegramprog.ErrNotConnected) {
		return errNoTelegram
	}
	return err
}

// dispatchNews is the one message a pass sends: what came, from whom, and where it went.
func dispatchNews(l string, items []dispatch.Item, tasks []dispatch.Task) string {
	title := map[string]string{}
	for _, t := range tasks {
		title[t.Space+"/"+t.ID] = t.Title
	}
	var b strings.Builder
	b.WriteString(i18n.T(l, "dispatch.news.head", len(items)))
	for _, it := range items {
		where := i18n.T(l, "dispatch.news.inbox", it.Space)
		if it.Route == dispatch.ToTask {
			t := title[it.Space+"/"+it.Task]
			if t == "" {
				t = it.Task
			}
			where = i18n.T(l, "dispatch.news.task", t, it.Space)
		}
		summary := guard.RedactSecrets(it.Summary)
		fmt.Fprintf(&b, "\n\n• %s, %s: %s\n  → %s", dispatchChannels(l, []string{it.Channel}), guard.RedactSecrets(it.From), summary, where)
	}
	s := b.String()
	if r := []rune(s); len(r) > 4000 {
		s = string(r[:4000]) + "…"
	}
	return s
}

// dispatchAsk runs the model: outside any Claude session this command was typed in,
// in a folder of its own.
func dispatchAsk(c *config.Config, d config.Dispatch, from, now time.Time, tasks []dispatch.Task, spaces []string) (dispatch.Answer, error) {
	claude, err := dispatchClaude()
	if err != nil {
		return dispatch.Answer{}, errors.New(i18n.T(c.Language, "dispatch.noclaude"))
	}
	call := dispatchCall(c, d, claude)
	if err := os.MkdirAll(call.Dir, 0o700); err != nil {
		return dispatch.Answer{}, err
	}
	return dispatchClassify(context.Background(), call, dispatch.Prompt(d.Channels, from, now, tasks, spaces, c.Language))
}

// dispatchCall is how the model runs: in an empty folder of the configuration folder,
// outside any Claude session this command was typed in, and with no API key.
func dispatchCall(c *config.Config, d config.Dispatch, claude string) dispatch.Call {
	dir := filepath.Join(c.Dir, "state", dispatchRunDir)
	return dispatch.Call{Claude: claude, Model: d.Model, Channels: d.Channels, Dir: dir, Env: dispatch.Unpaid(remote.OutsideSession(os.Environ()))}
}

// dispatchTell notes a problem in the inbox of the default space, once: the same
// problem (what) at the next pass says nothing more, until a pass goes well.
func dispatchTell(c *config.Config, space string, st *dispatch.State, what, text string, errOut io.Writer) {
	if st.Told == what {
		return
	}
	err := dispatchNotes(c, space, func(b *brain.Brain) error {
		return b.Capture(i18n.T(c.Language, "dispatch.problem.capture", text), "")
	})
	if err != nil {
		fmt.Fprintln(errOut, i18n.Message(c.Language, err))
		return
	}
	st.Told = what
}

// dispatchNotes runs f on a space's notes under the notes lock.
func dispatchNotes(c *config.Config, space string, f func(*brain.Brain) error) error {
	unlock, err := filelock.Lock(filepath.Join(c.Dir, backup.NotesLock))
	if err != nil {
		return err
	}
	defer unlock()
	b, err := brain.Open(c, c.Spaces[space])
	if err != nil {
		return err
	}
	return f(b)
}

// dispatchWhen is a message's date as a person reads it, or as it came.
func dispatchWhen(when string) string {
	if t, err := time.Parse(time.RFC3339, strings.TrimSpace(when)); err == nil {
		return t.Local().Format("2006-01-02 15:04")
	}
	return memory.OneLine(when)
}

// dispatchWrite writes one message where it goes and gives the line that tells it. In
// a task: a journal line marked as a model's summary of someone else's text; and when
// the task waited on a person, it waits on the user again, with reading it as its next
// step. A task that waited on nobody keeps its next step: most of what comes in is for
// knowing, not for doing. Text the notes refuse (something that looks like a secret)
// is written without its summary rather than lost; a secret in it is taken out first.
func dispatchWrite(c *config.Config, it dispatch.Item) (string, error) {
	l := c.Language
	channel := i18n.T(l, "dispatch.channel."+it.Channel)
	from := it.From
	if from == "" {
		from = i18n.T(l, "dispatch.someone")
	}
	when := dispatchWhen(it.When)
	// Someone else's text may carry a secret: it never reaches the notes.
	from, it.Summary = guard.RedactSecrets(from), guard.RedactSecrets(it.Summary)
	write := func(b *brain.Brain, summary string) error {
		if it.Route == dispatch.ToInbox {
			return b.Capture(i18n.T(l, "dispatch.capture", channel, from, it.Ref, when, summary), "")
		}
		n, err := b.Journal(it.Task, i18n.T(l, "dispatch.journal", channel, from, it.Ref, when, summary))
		if err != nil {
			return err
		}
		if w := n.Header.WaitingOn; w != "" && w != "me" && w != "nobody" && !strings.HasPrefix(w, "task-") {
			_, err = b.Update(brain.UpdateInput{ID: it.Task, WaitingOn: "me", Next: i18n.T(l, "dispatch.next", channel, from)})
		}
		return err
	}
	err := dispatchNotes(c, it.Space, func(b *brain.Brain) error {
		err := write(b, it.Summary)
		if err != nil && it.Route == dispatch.ToTask {
			if _, gone := b.Task(it.Task); gone != nil {
				return err // the task went since the pass started: nothing to retry
			}
		}
		if err != nil {
			from = i18n.T(l, "dispatch.someone") // the name is someone else's text too
			return write(b, i18n.T(l, "dispatch.nosummary"))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if it.Route == dispatch.ToInbox {
		return i18n.T(l, "dispatch.brought.inbox", it.Space, channel, from), nil
	}
	return i18n.T(l, "dispatch.brought.task", it.Task, it.Space, channel, from), nil
}
