package hook

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/state"
)

func elicit(cfgDir string) func(*bytes.Reader, *bytes.Buffer) error {
	return func(in *bytes.Reader, out *bytes.Buffer) error { return Elicitation(in, out, cfgDir) }
}

func toolDone(cfgDir string) func(*bytes.Reader, *bytes.Buffer) error {
	return func(in *bytes.Reader, out *bytes.Buffer) error { return ToolDone(in, out, cfgDir, "PostToolUse") }
}

func question(work, session, message string) map[string]any {
	return map[string]any{
		"cwd": work, "session_id": session, "hook_event_name": "Elicitation",
		"mcp_server_name": "hub", "message": message, "mode": "form",
		"requested_schema": map[string]any{"type": "object", "properties": map[string]any{}, "required": []string{}},
	}
}

// Outside a task session, the question is left to its dialog: the hook says nothing.
func TestElicitationLeavesOtherSessions(t *testing.T) {
	cfgDir, work := setupSpace(t)
	if h := run(t, elicit(cfgDir), question(work, "abcd1234-0000", "Open this Work?")); h != nil {
		t.Errorf("a session nobody launched got an answer: %v", h)
	}
	if n := len(state.PendingQuestions(cfgDir, time.Now())); n != 0 {
		t.Errorf("%d questions recorded", n)
	}
}

// In a task session the question is declined at once and recorded; the assistant hears
// of it once, after the call; the user's yes in the panel opens the same call once.
func TestElicitationInTaskSession(t *testing.T) {
	cfgDir, work := setupSpace(t)
	launched(t, cfgDir, "abcd1234", "task-hub", work)
	sid := "abcd1234-0000-0000"
	h := run(t, elicit(cfgDir), question(work, sid, "Open this Work?"))
	if h["action"] != "decline" {
		t.Fatalf("answer = %v, want decline", h)
	}
	qs := state.PendingQuestions(cfgDir, time.Now())
	if len(qs) != 1 || qs[0].Task != "task-hub" || qs[0].Server != "hub" || qs[0].Message != "Open this Work?" || qs[0].Space != "work" {
		t.Fatalf("recorded %+v", qs)
	}

	after := map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__open_work"}
	text, _ := run(t, toolDone(cfgDir), after)["additionalContext"].(string)
	for _, want := range []string{"Open this Work?", "hub", "watch question " + qs[0].ID, "PushNotification"} {
		if !strings.Contains(text, want) {
			t.Errorf("the assistant's note lacks %q:\n%s", want, text)
		}
	}
	if again := run(t, toolDone(cfgDir), after); again != nil {
		t.Errorf("told twice: %v", again)
	}
	if other := run(t, toolDone(cfgDir), map[string]any{"cwd": work, "session_id": sid, "tool_name": "Bash"}); other != nil {
		t.Errorf("a tool that is not MCP got a note: %v", other)
	}

	// Asked again before the user answers: no again, no second question.
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work?")); h["action"] != "decline" {
		t.Errorf("before the answer: %v", h)
	}
	if n := len(state.PendingQuestions(cfgDir, time.Now())); n != 1 {
		t.Errorf("%d questions waiting, want 1", n)
	}
	// ...and the assistant is told why, so a yes in the chat does not leave it guessing.
	text, _ = run(t, toolDone(cfgDir), after)["additionalContext"].(string)
	for _, want := range []string{"again", "chat", "watch question " + qs[0].ID, "arguments"} {
		if !strings.Contains(text, want) {
			t.Errorf("the note when asked again lacks %q:\n%s", want, text)
		}
	}

	if err := state.Answer(cfgDir, qs[0].ID, state.Accept, time.Now()); err != nil {
		t.Fatal(err)
	}
	run(t, callStarts(cfgDir), after) // the assistant makes the same call again
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work?")); h["action"] != "accept" {
		t.Errorf("after the yes: %v, want accept", h)
	}
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work?")); h["action"] != "decline" {
		t.Errorf("a second call after one yes: %v, want decline", h)
	}
}

// A question that wants more than a yes is left to its dialog: the panel cannot answer
// it.
func TestElicitationLeavesFieldsAndPages(t *testing.T) {
	cfgDir, work := setupSpace(t)
	launched(t, cfgDir, "abcd1234", "task-hub", work)
	fields := question(work, "abcd1234-0000", "Your name?")
	fields["requested_schema"] = map[string]any{"type": "object", "properties": map[string]any{"name": map[string]any{"type": "string"}}, "required": []string{"name"}}
	page := question(work, "abcd1234-0000", "Sign in")
	page["mode"], page["url"] = "url", "https://example.com/login"
	delete(page, "requested_schema")
	for _, in := range []map[string]any{fields, page} {
		if h := run(t, elicit(cfgDir), in); h != nil {
			t.Errorf("%v got an answer: %v", in["message"], h)
		}
	}
	if n := len(state.PendingQuestions(cfgDir, time.Now())); n != 0 {
		t.Errorf("%d questions recorded", n)
	}
}

func callStarts(cfgDir string) func(*bytes.Reader, *bytes.Buffer) error {
	return func(in *bytes.Reader, _ *bytes.Buffer) error { return CallStarts(in, cfgDir) }
}

// Measured on 16-dic: Hub words its question anew on each call, with reviewer notes it
// writes each time, even when the call is the same. The user's yes opens the very call
// it was asked in, whatever the wording, and no other call.
func TestYesOpensItsCallWhateverTheWording(t *testing.T) {
	cfgDir, work := setupSpace(t)
	launched(t, cfgDir, "abcd1234", "task-hub", work)
	sid := "abcd1234-0000-0000"
	call := func(args map[string]any) map[string]any {
		return map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__open_work", "tool_input": args}
	}
	open := map[string]any{"title": "bakery oven", "audience": "internal"}

	run(t, callStarts(cfgDir), call(open))
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work? Reviewer: «oven password»")); h["action"] != "decline" {
		t.Fatalf("first time: %v", h)
	}
	run(t, toolDone(cfgDir), call(open))
	qs := state.PendingQuestions(cfgDir, time.Now())
	if len(qs) != 1 {
		t.Fatalf("questions: %+v", qs)
	}
	if err := state.Answer(cfgDir, qs[0].ID, state.Accept, time.Now()); err != nil {
		t.Fatal(err)
	}

	// The assistant changes the call: the yes is not for it.
	changed := map[string]any{"title": "bakery oven", "audience": "developers"}
	run(t, callStarts(cfgDir), call(changed))
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work? Reviewer: «oven password»")); h["action"] != "decline" {
		t.Errorf("a changed call got %v, want decline", h)
	}
	run(t, toolDone(cfgDir), call(changed))

	// The same call again, the same arguments in another order, Hub's notes worded anew.
	again := map[string]any{"audience": "internal", "title": "bakery oven"}
	run(t, callStarts(cfgDir), call(again))
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work? Reviewer: «oven password to the shop's safe»")); h["action"] != "accept" {
		t.Errorf("the same call got %v, want accept", h)
	}
	if h := run(t, elicit(cfgDir), question(work, sid, "And this one too?")); h["action"] != "decline" {
		t.Errorf("a second question in that call got %v, want decline", h)
	}
	run(t, toolDone(cfgDir), call(again))

	// Used once: the same call later is asked again.
	run(t, callStarts(cfgDir), call(open))
	if h := run(t, elicit(cfgDir), question(work, sid, "Open this Work? Reviewer: «oven password»")); h["action"] != "decline" {
		t.Errorf("a yes used twice: %v", h)
	}
}

// A yes armed for a call the server did not ask in does not open the next call.
func TestArmedYesEndsWithItsCall(t *testing.T) {
	cfgDir, work := setupSpace(t)
	launched(t, cfgDir, "abcd1234", "task-hub", work)
	sid := "abcd1234-0000-0000"
	open := map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__open_work", "tool_input": map[string]any{"title": "x"}}
	other := map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__add_milestone", "tool_input": map[string]any{"body": "y"}}

	run(t, elicit(cfgDir), question(work, sid, "Open this Work?"))
	run(t, toolDone(cfgDir), open)
	qs := state.PendingQuestions(cfgDir, time.Now())
	_ = state.Answer(cfgDir, qs[0].ID, state.Accept, time.Now())

	run(t, callStarts(cfgDir), open)
	run(t, toolDone(cfgDir), open) // Hub did not ask this time
	run(t, callStarts(cfgDir), other)
	if h := run(t, elicit(cfgDir), question(work, sid, "Write this milestone?")); h["action"] != "decline" {
		t.Errorf("another call got %v, want decline", h)
	}
}
