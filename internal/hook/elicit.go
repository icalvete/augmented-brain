package hook

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/session"
	"github.com/icalvete/augmented-brain/internal/state"
)

// An MCP server may ask the user something in the middle of a tool call (an
// elicitation). Claude Code shows it as a dialog in the session's terminal only: over
// Remote Control, Claude Desktop and claude.ai say "waiting for you on your computer"
// and cannot answer it (measured on 14-dic, 2.1.347). A task session that runs in the
// background (session start) has nobody at its terminal, so it would stay stopped there.
//
// In those sessions, and only there, the Elicitation hook answers at once: yes when the
// user already said yes in the panel to this question of this server for this task, and
// the assistant made again the very call it was asked in (state.TakeYes; the PreToolUse
// hook, CallStarts, arms that yes), no otherwise, recording the question (state.Ask). The PostToolUse
// hook then tells the assistant what was asked and how the user answers it, and the
// assistant tells the user in the chat, which Desktop and the phone do show. A question
// that wants more than a yes (fields to fill in, a page to open) is left to its dialog,
// as before: the panel cannot answer it, and `session list` says the session waits.

type elicitAnswer struct {
	HookEventName string         `json:"hookEventName"`
	Action        string         `json:"action"`
	Content       map[string]any `json:"content,omitempty"`
}

// Elicitation answers the Elicitation hook, as the comment above says. Outside a task
// session it writes nothing, which leaves the question to its dialog.
func Elicitation(in io.Reader, out io.Writer, cfgDir string) error {
	i := read(in)
	c, s, err := load(cfgDir, i.Cwd)
	if err != nil || quiet(cfgDir, c, i.Cwd) || i.MCPServer == "" || !yesOrNo(i) {
		return nil
	}
	task := launchedTask(cfgDir, i)
	if task == "" {
		return nil
	}
	now := Now()
	if state.TakeYes(cfgDir, task, i.MCPServer, i.Message, now) {
		return json.NewEncoder(out).Encode(map[string]elicitAnswer{"hookSpecificOutput": {
			HookEventName: "Elicitation", Action: state.Accept, Content: map[string]any{}}})
	}
	q := state.Question{Task: task, Session: i.SessionID, Server: i.MCPServer, Message: i.Message}
	if s != nil {
		q.Space = s.Name
	}
	if _, err := state.Ask(cfgDir, q, now); err != nil {
		return nil // nowhere to keep it: the dialog, as before, rather than a no nobody can turn into a yes
	}
	return json.NewEncoder(out).Encode(map[string]elicitAnswer{"hookSpecificOutput": {
		HookEventName: "Elicitation", Action: state.Decline}})
}

// CallStarts answers PreToolUse before a call to an MCP tool in a task session: when
// the user said yes on the panel to a question asked in this very call (the same tool,
// the same arguments), it arms that yes, so the server's question during this call is
// answered yes even if the server words it differently this time. It never decides on
// the call itself: it writes nothing.
func CallStarts(in io.Reader, cfgDir string) error {
	i := read(in)
	if !strings.HasPrefix(i.ToolName, "mcp__") {
		return nil
	}
	c, _, err := load(cfgDir, i.Cwd)
	if err != nil || quiet(cfgDir, c, i.Cwd) {
		return nil
	}
	state.Arm(cfgDir, launchedTask(cfgDir, i), state.CallKey(i.ToolName, i.ToolInput), Now())
	return nil
}

// yesOrNo says the question can be answered with a plain yes: a form whose schema
// requires no field. A page to open (mode url) or fields to fill in cannot.
func yesOrNo(i input) bool {
	if i.Mode != "" && i.Mode != "form" {
		return false
	}
	if len(i.RequestedSchema) == 0 || string(i.RequestedSchema) == "null" {
		return true
	}
	var schema struct {
		Required []string `json:"required"`
	}
	if json.Unmarshal(i.RequestedSchema, &schema) != nil {
		return false
	}
	return len(schema.Required) == 0
}

// ToolDone answers PostToolUse (and PostToolUseFailure, event names which) after a call
// to an MCP tool: when the Elicitation hook declined a question of this session that
// the assistant has not heard of, it tells the assistant what was asked, and how the
// user answers it. It keeps the call the question was asked in, which the user's yes
// opens again, and takes back a yes armed for this call (CallStarts). After a shell
// command that read the keychain, it says when the keychain is locked (keychainAfterBash).
func ToolDone(in io.Reader, out io.Writer, cfgDir, event string) error {
	i := read(in)
	if i.ToolName == askTool {
		return askDone(i, out, cfgDir, event)
	}
	news := freshAfterTool(i, cfgDir)
	if i.ToolName == "Bash" {
		if text := joinNonEmpty(keychainAfterBash(i, cfgDir), news); text != "" {
			return write(out, output{HookSpecificOutput: specific{HookEventName: event, AdditionalContext: text}})
		}
		return nil
	}
	if !strings.HasPrefix(i.ToolName, "mcp__") {
		return nil
	}
	now := Now()
	qs := state.TakeUntold(cfgDir, i.SessionID, state.CallKey(i.ToolName, i.ToolInput), now)
	state.Disarm(cfgDir, launchedTask(cfgDir, i), now)
	if len(qs) == 0 {
		if news != "" {
			return write(out, output{HookSpecificOutput: specific{HookEventName: event, AdditionalContext: news}})
		}
		return nil
	}
	lang := ""
	if c, _, err := load(cfgDir, i.Cwd); err == nil {
		lang = c.Language
	}
	var notes []string
	for _, q := range qs {
		key := "hook.question"
		if q.Again > 0 {
			key = "hook.question.again"
		}
		if !collectsClicks() {
			key += ".panel"
		}
		notes = append(notes, i18n.T(lang, key, q.Server, q.Message, session.InTheirLanguage(lang), q.ID, askInput(lang, q)))
	}
	if news != "" {
		notes = append(notes, news)
	}
	return write(out, output{HookSpecificOutput: specific{HookEventName: event, AdditionalContext: strings.Join(notes, "\n\n")}})
}
