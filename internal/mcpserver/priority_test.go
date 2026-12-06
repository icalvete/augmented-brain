package mcpserver

import (
	"strings"
	"testing"
)

func TestTaskPriorityTools(t *testing.T) {
	cs := connect(t, space(t))
	for _, title := range []string{"One", "Two", "Three"} {
		out, isErr := call(t, cs, "task_new", map[string]any{"title": title, "importance": "high"})
		if isErr || !strings.Contains(out, "importance: high") || strings.Contains(out, "more than 3") {
			t.Fatalf("task_new %s: %s", title, out)
		}
	}
	// A fourth is saved, and said.
	out, isErr := call(t, cs, "task_new", map[string]any{"title": "Four", "due": "2026-10-20"})
	if isErr || !strings.Contains(out, "2026-10-20") || strings.Contains(out, "important tasks") {
		t.Fatalf("task_new with due: %s", out)
	}
	out, isErr = call(t, cs, "task_update", map[string]any{"id": "task-four", "importance": "high"})
	if isErr || !strings.Contains(out, "importance: high") || !strings.Contains(out, "4 important tasks") || !strings.Contains(out, "task-four") {
		t.Fatalf("fourth important: %s", out)
	}
	out, _ = call(t, cs, "weekly_review", map[string]any{})
	if !strings.Contains(out, "More than 3 important tasks (4)") || !strings.Contains(out, "deadline: Four") {
		t.Fatalf("weekly_review: %s", out)
	}
	// Only importance or due is a change.
	if out, isErr := call(t, cs, "task_update", map[string]any{"id": "task-four", "importance": "normal", "due": "none"}); isErr ||
		strings.Contains(out, "importance:") || strings.Contains(out, "due:") {
		t.Fatalf("taking both away: %s", out)
	}
	if out, isErr := call(t, cs, "task_update", map[string]any{"id": "task-four", "importance": "urgent"}); !isErr || !strings.Contains(out, "high or normal") {
		t.Fatalf("unknown importance: %s", out)
	}
}
