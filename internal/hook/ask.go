package hook

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/state"
)

// The user answers an MCP server's question where they already are: the assistant puts
// it to them with AskUserQuestion, which Claude Desktop and claude.ai do show for a
// background session, with its buttons (measured on 17-dic, 2.1.350; the server's own
// dialog they do not). The panel's Today page stays as the other way.
//
// What makes the click count is that the user saw the server's own words and chose the
// yes: PostToolUse (askDone) takes the answer only when the question put is, word for
// word, the one augmented brain wrote for a question of this session still waiting
// (askText), with its two options, and reads the answer from what the tool returned. An assistant that
// rewords it gets no answer recorded; PreToolUse (AskStarts) refuses such a call before
// the user sees it, and says how it must read. Claude Code ignores the answers an
// assistant fills in itself (measured the same day: the user can only skip, and the
// answer comes back "[No preference]"), and the guard keeps the assistant from running
// this hook by hand.

// collectsClicks says the plugin this session loaded has the hook that takes the user's
// click. A session keeps the hooks it started with: one that started before 1.7.0 and
// goes on after an update runs this program without that hook, so a question put with
// buttons would get a click nobody takes (measured on 17-dic: the user approved, and
// the call was declined again). Such a session is told the panel's way instead. The
// plugin that has the hook says so in the command of this one (AB_PLUGIN_ASKS=1).
func collectsClicks() bool { return Getenv("AB_PLUGIN_ASKS") == "1" }

// askTool is Claude Code's tool that asks the user a question with options.
const askTool = "AskUserQuestion"

type askOption struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

type askQuestion struct {
	Question    string      `json:"question"`
	Header      string      `json:"header"`
	Options     []askOption `json:"options"`
	MultiSelect bool        `json:"multiSelect"`
}

// askText is the question as the user must read it: who asks, its own words, and the
// id that ties the answer to it.
func askText(lang string, q state.Question) string {
	return i18n.T(lang, "hook.ask.text", q.Server, q.Message, q.ID)
}

// askFor is the one AskUserQuestion question that answers q.
func askFor(lang string, q state.Question) askQuestion {
	return askQuestion{
		Question: askText(lang, q),
		Header:   i18n.T(lang, "hook.ask.header"),
		Options: []askOption{
			{i18n.T(lang, "hook.ask.yes"), i18n.T(lang, "hook.ask.yes.what")},
			{i18n.T(lang, "hook.ask.no"), i18n.T(lang, "hook.ask.no.what")},
		},
	}
}

// askInput is the input of AskUserQuestion that answers q, as JSON, for the assistant
// to pass as it is.
func askInput(lang string, q state.Question) string {
	data, _ := json.Marshal(map[string]any{"questions": []askQuestion{askFor(lang, q)}})
	return string(data)
}

// sameWords compares two texts whatever their spaces and line ends.
func sameWords(a, b string) bool {
	return strings.Join(strings.Fields(a), " ") == strings.Join(strings.Fields(b), " ")
}

// rightAsk says a is the question that answers q, as the user must read it.
func rightAsk(lang string, a askQuestion, q state.Question) bool {
	want := askFor(lang, q)
	if !sameWords(a.Question, want.Question) || a.MultiSelect || len(a.Options) != len(want.Options) {
		return false
	}
	for n, o := range want.Options {
		if a.Options[n].Label != o.Label {
			return false
		}
	}
	return true
}

// asked reads the questions of a call to AskUserQuestion, and whether it came with
// answers already chosen.
func asked(i input) (qs []askQuestion, answered bool) {
	data, _ := json.Marshal(i.ToolInput["questions"])
	_ = json.Unmarshal(data, &qs)
	switch a := i.ToolInput["answers"].(type) {
	case nil:
	case map[string]any:
		answered = len(a) > 0
	default:
		answered = true
	}
	return qs, answered
}

// waiting are the questions of this session still waiting for the user.
func waiting(cfgDir string, i input) []state.Question {
	if i.SessionID == "" {
		return nil
	}
	var out []state.Question
	for _, q := range state.PendingQuestions(cfgDir, Now()) {
		if q.Session == i.SessionID {
			out = append(out, q)
		}
	}
	return out
}

// about returns the waiting question a names by its id.
func about(a askQuestion, qs []state.Question) (state.Question, bool) {
	for _, q := range qs {
		if strings.Contains(a.Question, q.ID) {
			return q, true
		}
	}
	return state.Question{}, false
}

// askLang is the language ToolDone words its notes in: the question it wrote must
// read the same here.
func askLang(cfgDir, dir string) string {
	if c, _, err := load(cfgDir, dir); err == nil {
		return c.Language
	}
	return ""
}

// AskStarts answers PreToolUse before AskUserQuestion: a question that names an MCP
// server's question still waiting in this session must read as augmented brain wrote
// it, so the user decides on the server's own words. Otherwise it refuses the call and
// says how it must read. Any other question is not its business: it writes nothing.
func AskStarts(in io.Reader, out io.Writer, cfgDir string) error {
	i := read(in)
	if i.ToolName != askTool {
		return nil
	}
	qs := waiting(cfgDir, i)
	if len(qs) == 0 {
		return nil
	}
	lang := askLang(cfgDir, i.Cwd)
	put, answered := asked(i)
	for _, a := range put {
		q, ok := about(a, qs)
		if !ok || !answered && rightAsk(lang, a, q) {
			continue
		}
		return write(out, output{HookSpecificOutput: specific{HookEventName: "PreToolUse",
			PermissionDecision: "deny", PermissionDecisionReason: i18n.T(lang, "hook.ask.fix", q.ID, askInput(lang, q))}})
	}
	return nil
}

// askDone answers PostToolUse after AskUserQuestion: the user's click on the yes or the
// no of a question put as augmented brain wrote it is their answer to the server's
// question (state.Answer), and the assistant is told what to do with it. Anything else
// (skipped, other words typed, a question worded otherwise) answers nothing.
func askDone(i input, out io.Writer, cfgDir, event string) error {
	// The answer is read from what the tool returned. Its input says nothing here: after
	// the click Claude Code writes the user's choice into it too (measured on 17-dic,
	// 2.1.350), and answers an assistant filled in come back as "[No preference]".
	qs := waiting(cfgDir, i)
	put, _ := asked(i)
	if len(qs) == 0 {
		return nil
	}
	var res struct {
		Answers map[string]any `json:"answers"`
	}
	_ = json.Unmarshal(i.ToolResponse, &res)
	lang := askLang(cfgDir, i.Cwd)
	want := askFor(lang, state.Question{})
	var notes []string
	for _, a := range put {
		q, ok := about(a, qs)
		if !ok || !rightAsk(lang, a, q) {
			continue
		}
		key := "hook.ask.none"
		switch chosen, _ := res.Answers[a.Question].(string); chosen {
		case want.Options[0].Label:
			if state.Answer(cfgDir, q.ID, state.Accept, Now()) == nil {
				key = "hook.ask.accepted"
			}
		case want.Options[1].Label:
			if state.Answer(cfgDir, q.ID, state.Decline, Now()) == nil {
				key = "hook.ask.declined"
			}
		}
		notes = append(notes, i18n.T(lang, key, q.Server, q.ID))
	}
	if len(notes) == 0 {
		return nil
	}
	return write(out, output{HookSpecificOutput: specific{HookEventName: event, AdditionalContext: strings.Join(notes, "\n\n")}})
}
