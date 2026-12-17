package hook

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/state"
)

func askStarts(cfgDir string) func(*bytes.Reader, *bytes.Buffer) error {
	return func(in *bytes.Reader, out *bytes.Buffer) error { return AskStarts(in, out, cfgDir) }
}

// declinedQuestion is a task session whose MCP server asked, was answered no for now,
// and whose assistant was told: it returns the question and the input the note gave.
func declinedQuestion(t *testing.T) (cfgDir, work, sid string, q state.Question, input map[string]any) {
	t.Helper()
	pluginAsks(t)
	cfgDir, work = setupSpace(t)
	launched(t, cfgDir, "abcd1234", "task-hub", work)
	sid = "abcd1234-0000-0000"
	run(t, elicit(cfgDir), question(work, sid, "Light the bakery oven?"))
	call := map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__light", "tool_input": map[string]any{"oven": 2}}
	text, _ := run(t, toolDone(cfgDir), call)["additionalContext"].(string)
	q = state.PendingQuestions(cfgDir, time.Now())[0]
	from := strings.Index(text, `{"questions"`)
	if from < 0 {
		t.Fatalf("the note gives no input for AskUserQuestion:\n%s", text)
	}
	if err := json.NewDecoder(strings.NewReader(text[from:])).Decode(&input); err != nil {
		t.Fatalf("the input in the note is not JSON: %v\n%s", err, text[from:])
	}
	return cfgDir, work, sid, q, input
}

// pluginAsks makes the session's plugin one that says it takes the user's click.
func pluginAsks(t *testing.T) {
	t.Helper()
	old := Getenv
	t.Cleanup(func() { Getenv = old })
	Getenv = func(k string) string {
		if k == "AB_PLUGIN_ASKS" {
			return "1"
		}
		return old(k)
	}
}

// A session that started with a plugin older than the buttons is told the panel's way:
// nothing in it would take the click.
func TestOldPluginIsToldThePanel(t *testing.T) {
	cfgDir, work := setupSpace(t)
	launched(t, cfgDir, "abcd1234", "task-hub", work)
	sid := "abcd1234-0000-0000"
	call := map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__light", "tool_input": map[string]any{"oven": 2}}
	run(t, elicit(cfgDir), question(work, sid, "Light the bakery oven?"))
	text, _ := run(t, toolDone(cfgDir), call)["additionalContext"].(string)
	if strings.Contains(text, "AskUserQuestion") || !strings.Contains(text, "Today page") || !strings.Contains(text, "watch question") || !strings.Contains(text, "session restart") {
		t.Errorf("the note is not the panel's:\n%s", text)
	}
}

func ask(work, sid string, input map[string]any, answers map[string]any) map[string]any {
	m := map[string]any{"cwd": work, "session_id": sid, "tool_name": "AskUserQuestion", "tool_input": input}
	if answers != nil { // as Claude Code sends it after the dialog: the choice in the input too
		m["tool_response"] = map[string]any{"questions": input["questions"], "answers": answers, "annotations": map[string]any{}}
		m["tool_input"] = map[string]any{"questions": input["questions"], "answers": answers, "annotations": map[string]any{}}
	}
	return m
}

func askedText(input map[string]any) string {
	return input["questions"].([]any)[0].(map[string]any)["question"].(string)
}

func TestApprovedInTheChatsQuestion(t *testing.T) {
	cfgDir, work, sid, q, input := declinedQuestion(t)
	text := askedText(input)
	for _, want := range []string{"Light the bakery oven?", "hub", q.ID} {
		if !strings.Contains(text, want) {
			t.Errorf("the question put to the user lacks %q: %s", want, text)
		}
	}
	if h := run(t, askStarts(cfgDir), ask(work, sid, input, nil)); h != nil {
		t.Fatalf("the question as the note gave it was not let through: %v", h)
	}
	note, _ := run(t, toolDone(cfgDir), ask(work, sid, input, map[string]any{text: "Approve"}))["additionalContext"].(string)
	if !strings.Contains(note, "approved") || !strings.Contains(note, "same arguments") {
		t.Errorf("after the click the assistant is told: %q", note)
	}
	if got, _ := state.QuestionByID(cfgDir, q.ID); got.Answer != state.Accept {
		t.Fatalf("the click was not kept as a yes: %+v", got)
	}
	// The yes opens the call it was asked in, as one given on the panel does.
	call := map[string]any{"cwd": work, "session_id": sid, "tool_name": "mcp__hub__light", "tool_input": map[string]any{"oven": 2}}
	run(t, callStarts(cfgDir), call)
	if h := run(t, elicit(cfgDir), question(work, sid, "Light the bakery oven, then?")); h["action"] != "accept" {
		t.Errorf("the same call after the click: %v, want accept", h)
	}
}

func TestDeclinedInTheChatsQuestion(t *testing.T) {
	cfgDir, work, sid, q, input := declinedQuestion(t)
	note, _ := run(t, toolDone(cfgDir), ask(work, sid, input, map[string]any{askedText(input): "Decline"}))["additionalContext"].(string)
	if !strings.Contains(note, "declined") {
		t.Errorf("after the no the assistant is told: %q", note)
	}
	if got, _ := state.QuestionByID(cfgDir, q.ID); got.Answer != state.Decline {
		t.Errorf("the click was not kept as a no: %+v", got)
	}
}

// What is not the user's click on the yes of the server's own words answers nothing.
func TestOnlyTheUsersClickCounts(t *testing.T) {
	cfgDir, work, sid, q, input := declinedQuestion(t)
	text := askedText(input)
	reworded := func(change func(q map[string]any)) map[string]any {
		data, _ := json.Marshal(input)
		var copy map[string]any
		_ = json.Unmarshal(data, &copy)
		change(copy["questions"].([]any)[0].(map[string]any))
		return copy
	}
	other := reworded(func(a map[string]any) { a["question"] = "Shall I go on? (question " + q.ID + ")" })
	swapped := reworded(func(a map[string]any) {
		o := a["options"].([]any) // the yes under the no's name
		o[0].(map[string]any)["label"], o[1].(map[string]any)["label"] = "Decline", "Approve"
	})
	chosen := reworded(func(map[string]any) {})
	chosen["answers"] = map[string]any{text: "Approve"}

	for name, in := range map[string]map[string]any{"other words": other, "options changed": swapped, "chosen beforehand": chosen} {
		h := run(t, askStarts(cfgDir), ask(work, sid, in, nil))
		reason, _ := h["permissionDecisionReason"].(string)
		if h["permissionDecision"] != "deny" || !strings.Contains(reason, "Light the bakery oven?") {
			t.Errorf("%s: let through before the user saw it: %v", name, h)
		}
		if name != "chosen beforehand" {
			run(t, toolDone(cfgDir), ask(work, sid, in, map[string]any{askedText(in): "Approve"}))
		}
	}
	for name, answers := range map[string]map[string]any{
		"skipped":     {text: "[No preference]"},
		"other text":  {text: "do as you like"},
		"no answer":   {},
		"another key": {"Light it?": "Approve"},
	} {
		note, _ := run(t, toolDone(cfgDir), ask(work, sid, input, answers))["additionalContext"].(string)
		if !strings.Contains(note, "still waits") {
			t.Errorf("%s: the assistant is told %q", name, note)
		}
	}
	// Another session's click, and a question of its own, are not this one's business.
	run(t, toolDone(cfgDir), ask(work, "ffff0000-0000-0000", input, map[string]any{text: "Approve"}))
	mine := map[string]any{"questions": []any{map[string]any{"question": "Tea or coffee?", "header": "Drink",
		"options": []any{map[string]any{"label": "Approve"}, map[string]any{"label": "Decline"}}}}}
	if h := run(t, askStarts(cfgDir), ask(work, sid, mine, nil)); h != nil {
		t.Errorf("a question of the assistant's own was touched: %v", h)
	}
	if h := run(t, toolDone(cfgDir), ask(work, sid, mine, map[string]any{"Tea or coffee?": "Approve"})); h != nil {
		t.Errorf("a question of the assistant's own got a note: %v", h)
	}
	if got, _ := state.QuestionByID(cfgDir, q.ID); !got.Pending() {
		t.Fatalf("answered without the user's click: %+v", got)
	}
}
