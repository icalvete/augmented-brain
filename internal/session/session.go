// Package session builds what the assistant reads at the start of every session: who
// the user is, the rules, and the index of the space it works in.
package session

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/keyring"
	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/rules"
)

// Budget is the most a hook may add to the context: Claude Code cuts anything longer
// than 10,000 characters to a short preview, so stay well under it.
const Budget = 9500

// CodexBudget is Budget for Codex, in bytes of UTF-8: Codex cuts a hook's text at
// about 10,000 bytes, keeping its start and end, so a part in Spanish that fits
// Budget's units could still lose its middle there.
const CodexBudget = 9500

// meter is how the parts of the session text are measured: the most a part may take,
// and in what (UTF-16 units for Claude Code, UTF-8 bytes for Codex).
type meter struct {
	budget int
	bytes  bool
}

var (
	claudeMeter = meter{budget: Budget}
	codexMeter  = meter{budget: CodexBudget, bytes: true}
)

// size is s measured as mt counts.
func (mt meter) size(s string) int {
	if mt.bytes {
		return len(s)
	}
	return size(s)
}

// cut keeps the start of s that fits in max of mt's measure, without splitting a
// character.
func (mt meter) cut(s string, max int) string {
	if !mt.bytes {
		return cut(s, max)
	}
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	i := max
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return s[:i]
}

// Context returns the text for a session started in a folder of space s. When the full
// text does not fit, the user's rules (shared and of the space) are listed by title and
// path for the assistant to read when needed, and if that is still too long the index is
// cut.
func Context(c *config.Config, s *config.Space) string { return ContextWith(c, s, "") }

// ContextWith is Context with a note for the assistant right after the heading, kept
// whole when the rest is cut to fit.
func ContextWith(c *config.Config, s *config.Space, note string) string {
	return ContextFor(c, s, note, "")
}

// ContextFor is ContextWith for a session opened for task (session start; "" for any
// other session): what comes up today is only that task's.
func ContextFor(c *config.Config, s *config.Space, note, task string) string {
	m, shared, problems, failed := loadSpace(c, s)
	if failed != "" {
		return failed
	}
	return fit(parts{
		head:    heading(c, s, m, problems, note, task) + assistantText(c),
		profile: section("Who the user is", profileText(c, s)),
		common:  section("Rules", rules.Common(c.Language)),
		index:   "\n" + m.SessionIndex(c.Language) + spaceKnowledge(m) + sharedKnowledge(shared) + secretNames(c.Dir),
	}, c, s, m, shared)
}

// Parts is how many SessionStart hooks share the session text. Claude Code cuts each
// hook's text at 10,000 characters, so one hook cannot carry the index of a big space;
// each part has a Budget of its own.
const Parts = 9

// indexParts is the most parts the index takes. The rest, after part 1, carry the
// rules: the common rules first, in a part of their own, then the user's rules, whole:
// in real sessions the assistant does not open a rule's file before acting.
const indexParts = 3

// Part returns part n (1 to Parts) of the session text: 1 is the heading with note and
// the profile; then the index; then the common rules; then the user's rules. Each part
// is built on its own, so the hooks can run at the same time, in any order: every part
// works out the same layout, which depends on the notes and never on the note or the
// task, and takes its own slot of it. A part with nothing to say is "", and the others
// count only those with something, so the assistant never waits for a part that is
// not coming.
func Part(c *config.Config, s *config.Space, note string, n int) string {
	return PartFor(c, s, note, "", n)
}

// PartFor is Part for a session opened for task (session start; "" for any other
// session): what comes up today is only that task's.
func PartFor(c *config.Config, s *config.Space, note, task string, n int) string {
	return partFor(claudeMeter, c, s, note, task, n)
}

// CodexPart is PartFor for Codex, which measures a hook's text in bytes.
func CodexPart(c *config.Config, s *config.Space, note, task string, n int) string {
	return partFor(codexMeter, c, s, note, task, n)
}

func partFor(mt meter, c *config.Config, s *config.Space, note, task string, n int) string {
	m, shared, problems, failed := loadSpace(c, s)
	if failed != "" {
		if n == 1 {
			return failed
		}
		return ""
	}
	slots := layout(mt, c, s, m, shared)
	total := 1 + len(slots)
	if n == 1 {
		return firstPart(mt, c, s, m, problems, note, task, total)
	}
	if n < 2 || n > total {
		return ""
	}
	return partTag(s.Name, n, total) + slots[n-2]
}

// AllParts returns every part of the session text at once (index 0 is part 1), from
// one reading of the space: what PartFor gives for each n, built once. With all the
// parts in hand it can also do what a part built on its own cannot: when part 1 does
// not fit and a part is free, the profile goes whole to that part instead of being cut.
func AllParts(c *config.Config, s *config.Space, note, task string) []string {
	return allParts(claudeMeter, c, s, note, task)
}

// CodexParts is AllParts for Codex, which measures a hook's text in bytes.
func CodexParts(c *config.Config, s *config.Space, note, task string) []string {
	return allParts(codexMeter, c, s, note, task)
}

func allParts(mt meter, c *config.Config, s *config.Space, note, task string) []string {
	out := make([]string, Parts)
	m, shared, problems, failed := loadSpace(c, s)
	if failed != "" {
		out[0] = failed
		return out
	}
	slots := layout(mt, c, s, m, shared)
	total := 1 + len(slots)
	head := heading(c, s, m, problems, note, task) + assistantText(c)
	first := firstFrom(mt, c, s, head, total)
	if total < Parts {
		if head, profile, ok := splitFirst(mt, c, s, head, total, total+1); ok {
			first = head
			slots = append(slots, profile)
			total++
		}
	}
	out[0] = first
	for i, text := range slots {
		out[i+1] = partTag(s.Name, i+2, total) + text
	}
	return out
}

// splitFirst is part 1 with the profile moved to a part of its own, for when the
// heading (head) and the whole profile do not fit in one part of total: ok is false
// when they do, or when the profile alone would not fit in a part either. newTotal
// counts the profile's part.
func splitFirst(mt meter, c *config.Config, s *config.Space, head string, total, newTotal int) (first, profile string, ok bool) {
	profile = section("Who the user is", profileText(c, s))
	room := mt.budget - mt.size(partTag(s.Name, Parts, Parts))
	whole := head + fmt.Sprintf(partsNote, total) + profile
	first = head + fmt.Sprintf("\n(This is part 1 of %d. The profile, the rules and the index of the space come in the other parts, which may arrive in any order: read them together.)\n", newTotal)
	if mt.size(whole) <= mt.budget || mt.size(profile) > room || mt.size(first) > mt.budget {
		return "", "", false
	}
	return first, profile, true
}

// layout is the text of parts 2 onwards, in order and without their tags: the index
// (in up to indexParts parts), the common rules, and the user's rules in what is left.
func layout(mt meter, c *config.Config, s *config.Space, m, shared *memory.Memory) []string {
	where := filepath.Join(s.Memory, memory.IndexFile)
	if len(shared.Notes) > 0 {
		where += "; the shared notes are in " + shared.Dir
	}
	cutNote := fmt.Sprintf("\n\n(The index was cut to fit. Read it whole in %s.)\n", where)
	rulesEnd := "\n(Cut to fit. Read the rules in " + s.Memory + " and the shared notes in " + shared.Dir + ".)\n"
	// Parts has one digit, so the tag measured with it is as long as any.
	room := mt.budget - mt.size(partTag(s.Name, Parts, Parts))
	chunks := mt.lines("\n"+m.SessionIndex(c.Language)+spaceKnowledge(m)+sharedKnowledge(shared)+secretNames(c.Dir), room-mt.size(cutNote))
	if len(chunks) > indexParts {
		chunks = chunks[:indexParts]
		chunks[len(chunks)-1] += cutNote
	}
	common := section("Rules", rules.Common(c.Language))
	if mt.size(common) > room { // never with the rules shipped; a guard all the same
		common = mt.cut(common, room-mt.size(rulesEnd)) + rulesEnd
	}
	out := append(chunks, common)
	for _, p := range rulePieces(mt, m, shared, room-mt.size(rulesEnd), Parts-1-len(out)) {
		out = append(out, mt.within(p, room, rulesEnd))
	}
	return out
}

// firstPart is part 1: the heading with the note and what comes up today, the
// assistant's name and personality, and the profile. When they do not fit, the profile
// is cut to profileBudget, and then the end of the part, saying what was left out.
func firstPart(mt meter, c *config.Config, s *config.Space, m *memory.Memory, problems []memory.Problem, note, task string, total int) string {
	return firstFrom(mt, c, s, heading(c, s, m, problems, note, task)+assistantText(c), total)
}

// partsNote is what part 1 says of the others, when there are others.
const partsNote = "\n(This is part 1 of %d. The rules and the index of the space come in the other parts, which may arrive in any order: read them together.)\n"

// firstFrom is firstPart from its heading (heading and assistantText) already built.
func firstFrom(mt meter, c *config.Config, s *config.Space, head string, total int) string {
	if total > 1 {
		head += fmt.Sprintf(partsNote, total)
	}
	profilePath := filepath.Join(c.Dir, "profile.md")
	profile := section("Who the user is", profileText(c, s))
	if mt.size(head+profile) > mt.budget && mt.size(profile) > profileBudget {
		profile = mt.cut(profile, profileBudget) + fmt.Sprintf("\n(The profile was cut to fit. Read it whole in %s.)\n", profilePath)
	}
	end := "\n(Cut to fit: the rest of the profile is in " + profilePath + ".)\n"
	if mt.size(head) > mt.budget-mt.size(end) {
		// Only a very long note gets here: what comes up today is in the pending tool.
		end = "\n(Cut to fit: the pending tool lists what comes up, and the profile is in " + profilePath + ".)\n"
	}
	return mt.within(head+profile, mt.budget, end)
}

// partTag heads part n of total. Part 1 says once that the parts go together.
func partTag(space string, n, total int) string {
	return fmt.Sprintf("# augmented brain · space %s · part %d of %d\n", space, n, total)
}

// rulePieces packs the user's rules, shared and of the space, into at most parts
// pieces of max units: each whole, without its History section, in the first piece
// with room, and one longer than a piece across pieces of its own. A rule that cannot
// go whole goes in one line, with the path of its file.
func rulePieces(mt meter, m, shared *memory.Memory, max, parts int) []string {
	type item struct {
		group       int
		whole, line string
		listed      bool
	}
	titles := []string{"Rules for every space", "Rules of this space"}
	var items []*item
	for g, mem := range []*memory.Memory{shared, m} {
		for _, r := range mem.OfType("rule") {
			path := filepath.Join(mem.Dir, filepath.FromSlash(r.Path))
			body, cutHistory := withoutHistory(strings.TrimSpace(r.Body))
			it := &item{group: g, whole: "### " + r.Header.Title + "\n" + body + "\n"}
			if cutHistory {
				it.whole += "(Its History is in " + path + ".)\n"
			}
			it.whole += "\n"
			it.line = "- " + r.Header.Title
			if r.Header.Summary != "" {
				it.line += " — " + r.Header.Summary // the gist, so the rule applies without opening it
			}
			it.line += " (" + path + ")\n"
			items = append(items, it)
		}
	}
	render := func(p []*item) string {
		var out strings.Builder
		for _, listed := range []bool{false, true} {
			group := -1
			for _, it := range p {
				if it.listed != listed {
					continue
				}
				if listed && group == -1 {
					out.WriteString(listedNote)
				}
				if it.group != group {
					group = it.group
					out.WriteString("\n## " + titles[group] + "\n\n")
				}
				if listed {
					out.WriteString(it.line)
				} else {
					out.WriteString(it.whole)
				}
			}
		}
		return out.String()
	}
	var pieces [][]*item
	var raw []string // a rule longer than a piece, cut in pieces of its own
	slots := func() int { return parts - len(pieces) - len(raw) }
	place := func(it *item) bool {
		for i, p := range pieces {
			if mt.size(render(append(p[:len(p):len(p)], it))) <= max {
				pieces[i] = append(p, it)
				return true
			}
		}
		if slots() > 0 && mt.size(render([]*item{it})) <= max {
			pieces = append(pieces, []*item{it})
			return true
		}
		return false
	}
	for _, it := range items {
		if place(it) {
			continue
		}
		head := "\n## " + titles[it.group] + "\n\n"
		if chunks := mt.lines(head+it.whole, max); mt.size(head+it.whole) > max && len(chunks) <= slots()-1 {
			raw = append(raw, chunks...) // one slot stays for the rules that go in a line
			continue
		}
		it.listed = true
	}
	// The rules that go in a line: when some find no room, the last whole rule makes
	// room for them, going in a line itself, until all fit or none is whole.
	var dropped []string
	for {
		for i, p := range pieces {
			pieces[i] = slices.DeleteFunc(p, func(it *item) bool { return it.listed })
		}
		dropped = nil
		for _, it := range items {
			if it.listed && !place(it) {
				dropped = append(dropped, it.line)
			}
		}
		k := len(pieces) - 1
		for k >= 0 && !slices.ContainsFunc(pieces[k], func(it *item) bool { return !it.listed }) {
			k--
		}
		if len(dropped) == 0 || k < 0 {
			break
		}
		for j := len(pieces[k]) - 1; j >= 0; j-- {
			if !pieces[k][j].listed {
				pieces[k][j].listed = true
				break
			}
		}
	}
	var out []string
	for _, p := range pieces {
		out = append(out, render(p))
	}
	out = append(out, raw...)
	if len(dropped) > 0 && len(out) > 0 {
		out[len(out)-1] += fmt.Sprintf("\n(%d more rules did not fit; their files are in the rules folders of the space and the shared notes.)\n", len(dropped))
	}
	return out
}

// listedNote heads the rules that go in one line each.
const listedNote = "\n(The rules below did not fit whole, so each goes in one line: follow it, and read its file before acting on its subject.)\n"

// withoutHistory drops a rule's History section (## History or ## Historia, to the next
// heading of its level), which tells how the rule came to be, not what to do.
func withoutHistory(body string) (string, bool) {
	var out []string
	skip, level, cut := false, 0, false
	for _, l := range strings.Split(body, "\n") {
		if h := strings.TrimLeft(l, "#"); h != l && strings.HasPrefix(h, " ") {
			lv := len(l) - len(h)
			title := strings.ToLower(strings.TrimSpace(h))
			switch {
			case title == "history" || title == "historia":
				skip, level, cut = true, lv, true
				continue
			case skip && lv <= level:
				skip = false
			}
		}
		if !skip {
			out = append(out, l)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n")), cut
}

// loadSpace reads space s with the shared notes; failed is the text for the assistant
// when they cannot be read.
func loadSpace(c *config.Config, s *config.Space) (m, shared *memory.Memory, problems []memory.Problem, failed string) {
	shared, sharedProblems, err := memory.LoadShared(c.SharedDir())
	if err != nil {
		return nil, nil, nil, fmt.Sprintf("augmented brain: the shared notes (%s) cannot be read: %v. Run `augmented-brain doctor`.", c.SharedDir(), err)
	}
	m, problems, err = memory.Load(s.Memory, shared)
	if err != nil {
		return nil, nil, nil, fmt.Sprintf("augmented brain: the memory folder of space %q (%s) cannot be read: %v. Run `augmented-brain doctor`.", s.Name, s.Memory, err)
	}
	for _, p := range sharedProblems {
		problems = append(problems, memory.Problem{Path: filepath.Join(c.SharedDir(), filepath.FromSlash(p.Path)), Err: p.Err})
	}
	return m, shared, problems, ""
}

// within returns text, or its start and end when it is over max units.
func (mt meter) within(text string, max int, end string) string {
	if mt.size(text) <= max {
		return text
	}
	return mt.cut(text, max-mt.size(end)) + end
}

// lines splits text into pieces of at most max units, at line ends when it can.
func (mt meter) lines(text string, max int) []string {
	var out []string
	cur := ""
	for _, l := range strings.SplitAfter(text, "\n") {
		for mt.size(l) > max { // a line longer than a piece: cut it
			if cur != "" {
				out, cur = append(out, cur), ""
			}
			head := mt.cut(l, max)
			out, l = append(out, head), l[len(head):]
		}
		if mt.size(cur+l) > max {
			out, cur = append(out, cur), ""
		}
		cur += l
	}
	if strings.TrimSpace(cur) != "" {
		out = append(out, cur)
	}
	return out
}

// parts are the pieces of the session text, in the order they are joined.
type parts struct{ head, profile, common, userRules, index string }

func (p parts) join() string { return p.head + p.profile + p.common + p.userRules + p.index }

// sharedKnowledge lists the shared references and lessons, one line each with its title
// and id, for the assistant to open when one bears on the work: their folder is said
// once, and a note elsewhere goes by its path. The summaries stay in the files: the
// titles say enough to know which one to open, and the list loads at every start.
func sharedKnowledge(shared *memory.Memory) string {
	return knowledgeList(shared, "Knowledge for every space (open the file when it bears on the work)")
}

// spaceKnowledge lists the space's own references and lessons the same way. The index
// (MEMORY.md) leaves them out, so before this a session knew only those an area page
// linked to, and only once it opened that page: a lesson saved after a repeated
// mistake did not stop the next one (22-nov: a token the keychain held, said twice
// not to exist).
func spaceKnowledge(m *memory.Memory) string {
	return knowledgeList(m, "Knowledge of this space (open the file when it bears on the work)")
}

func knowledgeList(m *memory.Memory, title string) string {
	var lines []string
	for _, typ := range []string{"reference", "lesson"} {
		for _, n := range m.OfType(typ) {
			name := filepath.FromSlash(n.Path)
			if n.Path == "knowledge/"+n.Header.ID+".md" {
				name = n.Header.ID
			}
			lines = append(lines, fmt.Sprintf("- %s (%s)", memory.OneLine(n.Header.Title), name))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return section(title, "In "+filepath.Join(m.Dir, "knowledge")+", each in <id>.md:\n"+strings.Join(lines, "\n"))
}

// secretNames lists the secrets the user keeps in the keychain, by name and what each
// is for (the configuration's secrets list, never a value), with how to read one in a
// command. Before this a session had no list at hand and looked wherever a rule said:
// on 12 and 22-nov it said a token the keychain held did not exist.
func secretNames(cfgDir string) string {
	list, _ := brain.SecretNames(cfgDir)
	if len(list) == 0 {
		return ""
	}
	lines := make([]string, 0, len(list))
	for _, sn := range list {
		line := "- " + sn.Key()
		if sn.What != "" {
			line += ": " + memory.OneLine(sn.What)
		}
		lines = append(lines, line)
	}
	how := "Before saying a secret is missing, look in this list, then in the keychain itself."
	if read := keyring.HowToRead("<service>", "<name>"); read != "" {
		how += " Read one inside the command that needs it, as $(" + read + "); never print its value."
	}
	return section("Secrets in the keychain (names only)", how+"\n"+strings.Join(lines, "\n"))
}

// keychainState says whether this computer's keychain is open. A variable, for tests.
var keychainState = keyring.Check

// keychainNote warns, while the keychain is locked (a computer without a desktop, after
// a restart), that no secret can be read, and gives the line that opens it, in the
// person's language. A locked keychain answers a lookup as a missing secret: without
// this, the assistant tells the person to store again a secret they have.
func keychainNote(lang string) string {
	if keychainState() != keyring.KeychainLocked {
		return ""
	}
	return "\nWarning: this computer's keychain is locked, so no secret can be read from it: secret-tool lookup answers as if the secret were not there. " +
		lockedAdvice(lang, "in your first answer")
}

// KeychainLockedNow is what a session already running hears when the keychain is found
// locked (its program stopped and came back locked, as on 16-dec-2026, when nobody
// heard for two hours and the secrets were lost), or "" while it is open or its state
// cannot be known. Hooks call it before each answer and after a command that reads a
// secret.
func KeychainLockedNow(lang string) string {
	if keychainState() != keyring.KeychainLocked {
		return ""
	}
	return "Warning from augmented brain: this computer's keychain is locked now, though it may have been open when this session started (its program may have stopped and come back locked). " +
		"No secret can be read from it, and secret-tool lookup answers as if the secret were not there. " +
		lockedAdvice(lang, "now, in this answer, and with PushNotification too if this session runs in the background,")
}

// lockedAdvice is what the assistant must do while the keychain is locked; when says
// when it tells the user.
func lockedAdvice(lang, when string) string {
	note := "Never say a secret is missing, never store one again and never make a new keychain while it is locked: a new keychain loses every secret the old one holds. " +
		"Tell the user " + when
	if line := keyring.HowToUnlock(lang); line != "" {
		return note + " and give them this line to run in a terminal of this computer, in a block of its own; it asks for the password without showing it, then says whether the keychain opened:\n\n    " + line + "\n"
	}
	return note + ": they open it in the program that keeps it.\n"
}

// heading is what always goes whole: where the memory is, the caller's note, broken
// files, and either the first-session interview or what comes up today. A session
// opened for a task hears only what is due on that task: the rest of the space (other
// dates, the weekly review, captures from other spaces) is for the user's other sessions.
func heading(c *config.Config, s *config.Space, m *memory.Memory, problems []memory.Problem, note, task string) string {
	head := fmt.Sprintf("# augmented brain · space %s\n\nThis session works in space %q. Its memory is in %s; use the augmented-brain tools to work with it.\n",
		s.Name, s.Name, s.Memory)
	head += note + keychainNote(c.Language)
	if len(problems) > 0 {
		head += "\nWarning: " + brain.ProblemsNote(problems, 3)
	}
	if brain.ProfileEmpty(c.Dir) {
		return head + firstSession(c.Language)
	}
	b := &brain.Brain{Space: s, Language: c.Language, Mem: m, ConfigDir: c.Dir, Now: Now}
	b.KnowSpaces(c.SpaceNames())
	if task != "" {
		return head + fmt.Sprintf("\nThis session was opened for task %s. What else comes up in the space (other dates, the weekly review, captures from other spaces) is left to the user's other sessions: do not bring it up here.\n", task) +
			dueNote(b, task)
	}
	return head + arrivedNote(b) + proposalsNote(c) + foreignNote(c) + dueNote(b, "") + reviewNote(b)
}

// maxProposals is the most proposals the session start names.
const maxProposals = 5

// proposalsNote names, on the primary computer, the changes of the profile and of the
// rules for every space that the person's other computers proposed: they wait for this
// one, and nobody else will decide them.
func proposalsNote(c *config.Config) string {
	if role, _, _ := c.SharedRole(); role == config.IsSecondary {
		return ""
	}
	list, _ := brain.Proposals(c.Dir)
	if len(list) == 0 {
		return ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "\n## Proposals from the user's other computers\n\nThis is the user's primary computer: the only one that changes the profile and the rules for every space. "+
		"The others proposed %d changes. Mention them in your first answer, briefly, after what is due; when the user wants to go through them, "+
		"see what each changes with proposal_list, ask one at a time, and apply or drop it with proposal_resolve:\n", len(list))
	for i, p := range list {
		if i == maxProposals {
			fmt.Fprintf(&out, "- and %d more: see proposal_list\n", len(list)-i)
			break
		}
		what := p.Kind
		if p.Rule != nil {
			what += " " + memory.OneLine(p.Rule.ID+" "+p.Rule.Title)
		}
		fmt.Fprintf(&out, "- %s — %s [from %s]\n", p.ID, shorten(strings.TrimSpace(what), lineBudget), memory.OneLine(p.From))
	}
	return out.String()
}

// maxForeign is the most changes from other computers foreignNote lists.
const maxForeign = 5

// foreignNote tells, once, the changes to the profile and to the rules for every space
// that reached the primary computer from another one without going through a proposal:
// a program from before the primary computer, or a Claude session started before the
// update. They are in the notes already; the person keeps them or undoes them by hand.
func foreignNote(c *config.Config) string {
	list, err := backup.NewForeignChanges(c)
	if err != nil || len(list) == 0 {
		return ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "\n## Changes not made on the primary computer\n\nThis is the user's primary computer, but %d changes to the profile or the rules for every space came from another computer without a proposal "+
		"(an earlier program there, or a Claude session started before its update), and are in the notes already. Tell the user in your first answer, briefly: "+
		"they keep each one, or undo it by hand (`git -C %s show <commit>` shows what it changed). Suggest updating that computer and restarting its Claude sessions:\n",
		len(list), c.SharedDir())
	for i, ch := range list {
		if i == maxForeign {
			fmt.Fprintf(&out, "- and %d more\n", len(list)-i)
			break
		}
		var what []string
		if ch.Profile {
			what = append(what, "the profile")
		}
		what = append(what, ch.Rules...)
		from := ch.Machine
		if from == "" {
			from = "a commit made by hand"
		}
		short := ch.Rev
		if len(short) > 7 {
			short = short[:7]
		}
		fmt.Fprintf(&out, "- %s, %s, commit %s: %s\n", memory.OneLine(from), ch.Time.Local().Format("2006-01-02 15:04"), short, shorten(strings.Join(what, ", "), lineBudget))
	}
	_ = backup.MarkForeignTold(c, list[0].Rev)
	return out.String()
}

// maxArrived is the most captures from other spaces the session start lists, and
// arrivedBudget the most units they take together.
const maxArrived, arrivedBudget = 10, 2000

// lineBudget is the most units of one capture or due item the session start gives: a
// longer one is shortened, ending in "…".
const lineBudget = 200

// arrivedNote lists what other spaces sent to this one (capture with space): work
// approved elsewhere for this space, which must not wait for the weekly review to be
// seen. It comes up at every start until it is done (capture_done) or processed.
func arrivedNote(b *brain.Brain) string {
	got := b.Arrived()
	if len(got) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("\n## Sent from other spaces\n\nOther spaces sent these to this one. Mention them in your first answer, briefly, after what is due. " +
		"When one is done (or becomes a task), take it out with capture_done, giving its date and text as listed (a shortened one, ending in …, as it is):\n")
	used := 0
	for i, e := range got {
		line := fmt.Sprintf("- %s — %s [from %s]\n", e.Date, shorten(memory.OneLine(e.Text), lineBudget), memory.OneLine(e.From))
		if i == maxArrived || used+size(line) > arrivedBudget {
			fmt.Fprintf(&out, "- and %d more: see weekly_review\n", len(got)-i)
			break
		}
		used += size(line)
		out.WriteString(line)
	}
	return out.String()
}

// fit adds the user's rules, shared and of the space, and returns the text within
// Budget, giving up detail in steps when it does not fit; the heading is never cut
// before the last step.
func fit(p parts, c *config.Config, s *config.Space, m, shared *memory.Memory) string {
	full, short := userRules(m, shared)
	p.userRules = full
	if text := p.join(); size(text) <= Budget {
		return text
	}
	// 1. The user's rules by title and path, to be read when needed.
	p.userRules = short
	// 2. A long profile, cut, saying where the whole one is.
	if size(p.profile) > profileBudget {
		p.profile = cut(p.profile, profileBudget) + fmt.Sprintf("\n(The profile was cut to fit. Read it whole in %s.)\n", filepath.Join(c.Dir, "profile.md"))
	}
	if text := p.join(); size(text) <= Budget {
		return text
	}
	// 3. The index, cut, saying where the whole one is.
	where := filepath.Join(s.Memory, memory.IndexFile)
	if len(shared.Notes) > 0 {
		where += "; the shared notes are in " + shared.Dir
	}
	cutNote := fmt.Sprintf("\n\n(The index was cut to fit. Read it whole in %s.)\n", where)
	rest := p.head + p.profile + p.common + p.userRules
	text := rest + cut(p.index, Budget-size(rest+cutNote)) + cutNote
	// 4. Whatever is left (hundreds of rules), never over the budget.
	if size(text) > Budget {
		end := "\n(Cut to fit. Read the rules and index in " + s.Memory + " and the shared notes in " + shared.Dir + ".)\n"
		text = cut(text, Budget-size(end)) + end
	}
	return text
}

// userRules is the user's rules, shared and of the space: full, with their text, and
// short, one line each with its summary and path.
func userRules(m, shared *memory.Memory) (full, short string) {
	for _, g := range []struct {
		title string
		mem   *memory.Memory
	}{{"Rules for every space", shared}, {"Rules of this space", m}} {
		var whole, listed []string
		for _, r := range g.mem.OfType("rule") {
			whole = append(whole, "### "+r.Header.Title+"\n"+strings.TrimSpace(r.Body)+"\n")
			line := "- " + r.Header.Title
			if r.Header.Summary != "" {
				line += " — " + r.Header.Summary // the gist, so the rule applies without opening it
			}
			listed = append(listed, line+" ("+filepath.Join(g.mem.Dir, filepath.FromSlash(r.Path))+")")
		}
		full += section(g.title, strings.Join(whole, "\n"))
		short += section(g.title+" (each in one line: follow it, and read its file before acting on its subject)", strings.Join(listed, "\n"))
	}
	return full, short
}

// Now gives today's date; tests replace it.
var Now = time.Now

// maxDue is how many due items the session start lists; the rest are counted.
const maxDue = 15

// pickDue chooses at most max of due (in date order, overdue first) to list, keeping
// room for today and the coming days, which a long overdue list would push out: about
// a third of the places, more when there are fewer overdue. It returns them in date
// order, and how many are left out.
func pickDue(due []brain.Reminder, max int) ([]brain.Reminder, int) {
	if len(due) <= max {
		return due, 0
	}
	var late, soon []brain.Reminder
	for _, d := range due {
		if d.Days < 0 {
			late = append(late, d)
		} else {
			soon = append(soon, d)
		}
	}
	keepSoon := min(len(soon), max/3)
	keepLate := min(len(late), max-keepSoon)
	keepSoon = min(len(soon), max-keepLate)
	return append(late[:keepLate:keepLate], soon[:keepSoon]...), len(due) - keepLate - keepSoon
}

// soonDays is how far ahead the session start looks: what is due in the next week is
// mentioned too, so it can be prepared.
const soonDays = 7

// dueNote lists what comes up: watch dates and inbox reminders due in the next
// soonDays days, and those already past; only task's when task is not "".
func dueNote(b *brain.Brain, task string) string {
	due := b.Reminders(soonDays)
	if task != "" {
		due = slices.DeleteFunc(due, func(d brain.Reminder) bool { return d.TaskID != task })
	}
	if len(due) == 0 {
		return ""
	}
	shown, more := pickDue(due, maxDue)
	var out strings.Builder
	out.WriteString("\n## Due\n\nMention these in your first answer, briefly, before anything else (overdue first, then what comes in the next days):\n")
	for _, d := range shown {
		when := "today"
		switch {
		case d.Days == 1:
			when = "tomorrow"
		case d.Days > 1:
			when = fmt.Sprintf("in %d days", d.Days)
		case d.Days < 0:
			when = fmt.Sprintf("%d days overdue", -d.Days)
			if d.Days == -1 {
				when = "1 day overdue"
			}
		}
		where := "inbox"
		if d.TaskID != "" {
			where = d.TaskID
		}
		what := shorten(memory.OneLine(d.What), lineBudget)
		if d.Deadline {
			what = "deadline of the task: " + what
		}
		fmt.Fprintf(&out, "- %s (%s): %s [%s]\n", d.Date, when, what, where)
	}
	if more > 0 {
		fmt.Fprintf(&out, "- and %d more: see the pending tool\n", more)
	}
	out.WriteString("When one is dealt with, mark it: task_update with watch_done for a task, or take the capture out in the weekly review.\n")
	return out.String()
}

// reviewNote asks the assistant to offer the weekly review when it is due.
func reviewNote(b *brain.Brain) string {
	due, days := b.ReviewDue()
	if !due {
		return ""
	}
	r := b.Review()
	return fmt.Sprintf("\nThe weekly review is due: %d days since the last one, with %d captures in the inbox and %d tasks untouched for %d days or more. "+
		"Offer it once, in one short line, when it does not interrupt other work (about ten minutes); if the user agrees, start with weekly_review.\n",
		days, len(r.Inbox), len(r.Stale), brain.StaleDays)
}

// profileBudget is the most of the profile loaded when everything does not fit.
const profileBudget = 2500

// size counts like Claude Code may: in UTF-16 units, so a character outside the basic
// plane (an emoji) counts twice. It is never less than the number of characters.
func size(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r > 0xFFFF {
			n++
		}
	}
	return n
}

// cut keeps the start of s that fits in max units, without splitting a character.
func cut(s string, max int) string {
	if max <= 0 {
		return ""
	}
	n := 0
	for i, r := range s {
		w := 1
		if r > 0xFFFF {
			w = 2
		}
		if n+w > max {
			return s[:i]
		}
		n += w
	}
	return s
}

// firstSession is the interview the assistant runs while the user's profile is blank:
// a few guided questions, each with its reason, whose answers set everything up.
func firstSession(lang string) string {
	return "\n## First session: get to know the user\n\n" +
		"The user's profile is blank, so this is their first session. Before anything else, run this short interview, in the language the user writes in (" + Language(lang) + " if you cannot tell yet), and keep to it.\n\n" +
		"Start by saying, in two sentences, what augmented brain does for them (you remember their tasks, decisions and people from one session to the next, " +
		"and you check risky commands with them first), and that six quick questions will set it up for them: about five minutes, any question can be skipped, " +
		"and everything can be changed later by asking. Greet them without assuming their gender, which you do not know yet, and use plain words: " +
		"no technical term the user has not used. Then ask one question at a time. Before each, say in one short sentence why you ask it. " +
		"Wait for the answer, repeat back what you understood, and go on.\n\n" +
		"1. Their name and what they do. Why: to talk to them in their own context.\n" +
		"2. What they look after, the responsibilities that never end (a website, some servers, a team, the home). " +
		"Why: each one becomes an area that groups its tasks and what they learn. Create the ones that belong in this space with area_new.\n" +
		"3. How they want your answers: language, short or detailed, a recommendation first or the options. Why: so they never have to repeat it.\n" +
		"4. How much you may do without asking (for example: edit freely, but ask before deleting or publishing), and what must never be touched lightly. " +
		"Fit the examples to what they told you in 1: to someone technical, AWS profiles that reach production and servers by name; to anyone else, " +
		"things like a live website or a client's files. Why: the guard will stop and ask them before anything that touches those. " +
		"Save any AWS profiles and hosts with safety_save: they apply on this whole machine, in every space.\n" +
		"   If they write code, also ask in which of their git repositories you may commit and push on your own, and in which they want to be asked each time. " +
		"Why: until they say so, the guard stops every commit and push in a repository not on its lists. You cannot add repositories yourself, and safety_save does not take them: " +
		"note their answer and, at the end, offer to open the panel (run `augmented-brain panel`, or they type /brain:panel), where they add them on its Guard page.\n" +
		"5. The tools they use (calendar, mail, documents, Jira…). Why: some can be connected to you; if they want, point them to the guide " +
		"https://icalvete.github.io/augmented-brain/guide/connect-services.html. Now save the profile once with profile_save: name, what they do and their tools in about, " +
		"answers and autonomy in work_style.\n" +
		"6. The people they deal with most, and what they call them. Why: so a first name like \"Marcos\" leads to the right person. " +
		"Save each one with person_save, with their nicknames as aliases.\n\n" +
		"At the end, show a short summary of what you saved and where, tell them they can change any of it just by asking, " +
		"and offer two things (three if they named repositories in 4: the panel's Guard page to add them): to set up the backup of their notes (backup_setup: a private repository, so losing the machine loses nothing), " +
		"and to open their first task.\n"
}

// DefaultNote tells the assistant that the session runs outside every space's folder,
// so the default space was loaded, and how to work in another one.
func DefaultNote(c *config.Config, s *config.Space, dir string) string {
	var others []string
	for _, name := range c.SpaceNames() {
		if name != s.Name && len(c.Spaces[name].WorkFolders) > 0 {
			others = append(others, fmt.Sprintf("%s: %s", name, c.Spaces[name].WorkFolders[0]))
		}
	}
	note := fmt.Sprintf("\nThis session runs in %s, outside every space's folder, so the default space, %s, is loaded. "+
		"Say so in one short line of your first answer, %s.", dir, s.Name, InUserLanguage(c.Language))
	if len(others) > 0 {
		note += fmt.Sprintf(" To work in another space, the user opens a session in its folder (%s): in the Claude desktop app, "+
			"\"+ New\" then \"Choose…\" under the message box; in a terminal, `cd <folder> && claude`.", strings.Join(others, "; "))
	}
	return note + "\n"
}

// BackupFailedNote tells the assistant that the last backup of the space failed.
func BackupFailedNote(lang, space string, when time.Time, reason string) string {
	// git's first line says what happened; the rest is advice for people at a terminal.
	if i := strings.IndexAny(reason, "\r\n"); i >= 0 {
		reason = reason[:i]
	}
	reason = shorten(reason, 240)
	return fmt.Sprintf("\nThe last backup of space %s, at %s, failed: %s. %stell them their notes are not backed up, and offer to look into it "+
		"(running `augmented-brain backup` in the space's folder shows the problem).\n", space, when.Format("2006-01-02 15:04"), reason, FirstAnswerLine(lang))
}

// BackupCutShortNote tells the assistant that a backup of the space began and never
// ended: the computer went off, or the process was stopped, half way.
func BackupCutShortNote(lang, space string, when time.Time) string {
	return fmt.Sprintf("\nA backup of space %s began at %s and never ended (the computer went off or it was stopped half way). %stell them the notes may not be backed up, and offer to run `augmented-brain backup` in the space's folder to check.\n",
		space, when.Format("2006-01-02 15:04"), FirstAnswerLine(lang))
}

// SharedFailedNote tells the assistant that the shared notes could not be kept in step
// with their repository the last time it was tried.
func SharedFailedNote(lang string, when time.Time, reason string) string {
	if i := strings.IndexAny(reason, "\r\n"); i >= 0 {
		reason = reason[:i]
	}
	reason = shorten(reason, 240)
	return fmt.Sprintf("\nThe shared notes (shared rules and knowledge, the profile and the names of the secrets) could not be kept in step with their repository at %s: %s. This session loaded the ones on this computer, which may lack what the user's other computers saved. %stell them, and offer to look into it (running `augmented-brain backup` shows the problem).\n",
		when.Format("2006-01-02 15:04"), reason, FirstAnswerLine(lang))
}

// BackupBehindNote tells the assistant that the space's last good backup is days old
// and the notes changed since: the automatic backup is not running.
func BackupBehindNote(lang, space string, when time.Time) string {
	return fmt.Sprintf("\nThe last backup of space %s that went through was at %s, and its notes changed since: the automatic backup at the end of each session has not run. %stell them the latest notes are not backed up, and offer to run `augmented-brain backup` in the space's folder (if AB_NO_AUTO_BACKUP is set in their environment, that is why).\n",
		space, when.Format("2006-01-02 15:04"), FirstAnswerLine(lang))
}

// BackupWarningNote tells the assistant that the last backup of the space went through
// but left something out (files too big for it).
func BackupWarningNote(lang, space string, when time.Time, warning string) string {
	warning = shorten(warning, 400)
	return fmt.Sprintf("\nThe last backup of space %s, at %s, went through, but %s. %stell them which files are not backed up and why.\n",
		space, when.Format("2006-01-02 15:04"), warning, FirstAnswerLine(lang))
}

// shorten keeps the start of s that fits in max units, counted as the budget is, and
// marks the cut with "…".
func shorten(s string, max int) string {
	if size(s) <= max {
		return s
	}
	return cut(s, max) + "…"
}

// UpdateNote tells the assistant that a newer augmented brain is out.
func UpdateNote(lang, current, latest string) string {
	return fmt.Sprintf("\naugmented brain %s is available (this machine has %s). %stell them and offer to update it: you can run "+
		"`augmented-brain update` yourself if they say yes. Afterwards they restart Claude to use it.\n", latest, current, FirstAnswerLine(lang))
}

// NoSpace is the text for a session that starts outside every space. The assistant
// tells the user at once, with the folders to open instead: in the desktop app a new
// session starts in a scratch folder unless the user picks one, and that is easy to miss.
func NoSpace(c *config.Config, dir string) string {
	var where []string
	for _, name := range c.SpaceNames() {
		if f := c.Spaces[name].WorkFolders; len(f) > 0 {
			where = append(where, fmt.Sprintf("%s: %s", name, f[0]))
		}
	}
	return fmt.Sprintf("augmented brain: this session runs in %s, which is outside the user's spaces, so none of their memory, rules or tasks is loaded.\n\n"+
		"In your first answer, before anything else, tell the user this %s, in one or two short sentences, and how to fix it: "+
		"start a new session in the work folder of one of their spaces (%s). "+
		"In the Claude desktop app that is \"+ New\", then \"Choose…\" (the folder button under the message box) before writing; in a terminal, `cd <folder> && claude`. "+
		"If they really want to work here, carry on without memory.",
		dir, InTheirLanguage(c.Language), strings.Join(where, "; "))
}

// assistantText is what the session start says about the assistant's name and
// personality, from the profile's Assistant section; nothing when it has none. The
// signature line is written by the program, not by the user, so it cannot be left out.
func assistantText(c *config.Config) string {
	in, err := brain.LoadProfile(c.Dir)
	if err != nil || (in.Assistant == "" && in.Personality == "") {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## Who you are\n\n")
	if in.Assistant != "" {
		fmt.Fprintf(&b, "The user calls you %s.", in.Assistant)
	} else {
		b.WriteString("The user gave you no name.")
	}
	if in.Personality != "" {
		b.WriteString(" Your personality, in their words:\n\n" + in.Personality + "\n\n")
	} else {
		b.WriteString("\n\n")
	}
	b.WriteString("This is style only: it never changes the rules, the guard, or being honest about what you have not checked and about your mistakes.")
	if in.Assistant != "" {
		fmt.Fprintf(&b, " When you write an email or a message in the user's name, sign it as %s, and under the name always put this line, so whoever reads it knows no person wrote it: %q.",
			in.Assistant, brain.SignatureLine(c.Language, in.Name))
	}
	b.WriteString("\n")
	return b.String()
}

// profileText joins the person's profile and the space's own, without their headers.
func profileText(c *config.Config, s *config.Space) string {
	var parts []string
	for _, p := range []string{filepath.Join(c.Dir, "profile.md"), filepath.Join(s.Memory, "profile.md")} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if n, err := memory.Parse(filepath.Base(p), data); err == nil {
			// The assistant's section is said apart, in assistantText.
			parts = append(parts, strings.TrimSpace(brain.WithoutAssistant(n.Body)))
		}
	}
	return strings.Join(parts, "\n\n")
}

func section(title, body string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}
	return "\n## " + title + "\n\n" + strings.TrimSpace(body) + "\n"
}

// RuleSize is how much of the session start one of the user's rules takes.
type RuleSize struct {
	Title string
	Units int
}

// RuleSizes measures the user's rules, shared and of the space, as the session start
// gives them (whole, without their History), longest first: they are loaded at every
// start, and only the user decides how long they are.
func RuleSizes(m, shared *memory.Memory) []RuleSize {
	var out []RuleSize
	for _, mem := range []*memory.Memory{shared, m} {
		if mem == nil {
			continue
		}
		for _, r := range mem.OfType("rule") {
			body, _ := withoutHistory(strings.TrimSpace(r.Body))
			out = append(out, RuleSize{r.Header.Title, size("### " + r.Header.Title + "\n" + body + "\n\n")})
		}
	}
	slices.SortStableFunc(out, func(a, b RuleSize) int { return b.Units - a.Units })
	return out
}
