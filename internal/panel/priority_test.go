package panel

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Importance and deadline are set from the task forms, taken away by emptying them, and
// the weekly review takes the mark from a task when there are more than 3.
func TestPriorityForms(t *testing.T) {
	s, cfg := fixture(t, "en")
	if w := s.post(t, "/task/new", url.Values{"s": {"work"}, "title": {"Exam"}, "importance": {"high"}, "due": {"2026-11-27"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("new: %d %s", w.Code, w.Body)
	}
	id := "task-exam"
	if n, _ := openBrain(t, cfg).Task(id); n.Header.Importance != "high" || n.Header.Due != "2026-11-27" {
		t.Fatalf("new: %+v", n.Header)
	}
	page := s.get(t, "/task?s=work&id="+id).Body.String()
	for _, want := range []string{`name="importance"`, `<option value="high" selected>`, `name="due" value="2026-11-27"`,
		`name="orig_importance" value="high"`, `name="orig_due" value="2026-11-27"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the task page lacks %s", want)
		}
	}
	// Emptied, both go; the journal says so.
	form := url.Values{"s": {"work"}, "id": {id}, "orig_importance": {"high"}, "importance": {""},
		"orig_due": {"2026-11-27"}, "due": {""}}
	if w := s.post(t, "/task/update", form); w.Code != http.StatusSeeOther {
		t.Fatalf("update: %d %s", w.Code, w.Body)
	}
	n, _ := openBrain(t, cfg).Task(id)
	if n.Header.Importance != "" || n.Header.Due != "" ||
		!strings.Contains(n.Body, "No longer marked as important") || !strings.Contains(n.Body, "Deadline taken out: 2026-11-27") {
		t.Fatalf("update: %+v\n%s", n.Header, n.Body)
	}
	// A form shown before leaves alone what it did not change.
	form = url.Values{"s": {"work"}, "id": {id}, "orig_importance": {""}, "importance": {""}, "orig_due": {""}, "due": {"2026-12-01"}}
	if w := s.post(t, "/task/update", form); w.Code != http.StatusSeeOther {
		t.Fatalf("due only: %d %s", w.Code, w.Body)
	}
	if w := s.post(t, "/task/update", url.Values{"s": {"work"}, "id": {id}, "orig_due": {"2026-12-01"}, "due": {"tomorrow"}}); w.Code != http.StatusBadRequest {
		t.Errorf("a deadline that is not a date: %d", w.Code)
	}

	for _, title := range []string{"One", "Two", "Three", "Four"} {
		s.post(t, "/task/new", url.Values{"s": {"work"}, "title": {title}, "importance": {"high"}})
	}
	review := s.get(t, "/review?s=work").Body.String()
	if !strings.Contains(review, "More than 3 important tasks") || !strings.Contains(review, `name="as" value="normal"`) {
		t.Fatalf("the review lacks the important tasks:\n%s", review)
	}
	if w := s.post(t, "/review/task", url.Values{"s": {"work"}, "id": {"task-four"}, "as": {"normal"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("review normal: %d %s", w.Code, w.Body)
	}
	if n, _ := openBrain(t, cfg).Task("task-four"); n.Header.Importance != "" {
		t.Errorf("task-four still important")
	}
	if review := s.get(t, "/review?s=work").Body.String(); strings.Contains(review, "More than 3 important tasks") {
		t.Errorf("the review still lists the important tasks")
	}
}
