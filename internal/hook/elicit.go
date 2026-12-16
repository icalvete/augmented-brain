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
// user already said yes in the panel to this very question of this server for this task
// (state.TakeYes), no otherwise, recording the question (state.Ask). The PostToolUse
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
// user answers it.
func ToolDone(in io.Reader, out io.Writer, cfgDir, event string) error {
	i := read(in)
	if !strings.HasPrefix(i.ToolName, "mcp__") {
		return nil
	}
	qs := state.TakeUntold(cfgDir, i.SessionID, Now())
	if len(qs) == 0 {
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
		notes = append(notes, i18n.T(lang, key, q.Server, q.Message, session.InTheirLanguage(lang), q.ID))
	}
	return write(out, output{HookSpecificOutput: specific{HookEventName: event, AdditionalContext: strings.Join(notes, "\n\n")}})
}
