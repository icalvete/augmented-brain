package panel

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/state"
)

// A question an MCP server asked in a task session shows on Today, in its space, with
// its text; Accept records a yes the session's next call takes; a question answered
// already takes no second answer.
func TestQuestionsOnToday(t *testing.T) {
	s, cfg := fixture(t, "en")
	if w := s.post(t, "/task/new", url.Values{"s": {"work"}, "title": {"Open the work in Hub"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("new task: %d", w.Code)
	}
	task := "task-open-the-work-in-hub"
	id, err := state.Ask(cfg, state.Question{Space: "work", Task: task, Session: "s1", Server: "hub",
		Message: "Open this Work in Hub?\nWho reads it: <the whole team>"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	body := s.get(t, "/today?s=home").Body.String()
	for _, want := range []string{"Questions waiting for your answer", "Open the work in Hub", "Open this Work in Hub?",
		"&lt;the whole team&gt;", "hub asks", `value="` + id + `"`, "Accept", "Decline"} {
		if !strings.Contains(body, want) {
			t.Errorf("Today lacks %q", want)
		}
	}
	if strings.Contains(body, "<the whole team>") {
		t.Error("the server's text reached the page unescaped")
	}

	w := s.post(t, "/question", url.Values{"s": {"work"}, "id": {id}, "answer": {"accept"}})
	if w.Code != http.StatusSeeOther || !strings.Contains(w.Header().Get("Location"), "/today") {
		t.Fatalf("accept: %d %q", w.Code, w.Header().Get("Location"))
	}
	if !state.TakeYes(cfg, task, "hub", "Open this Work in Hub?\nWho reads it: <the whole team>", time.Now()) {
		t.Error("the yes given in the panel did not open the call")
	}
	if strings.Contains(s.get(t, "/today").Body.String(), "Questions waiting for your answer") {
		t.Error("an answered question is still on Today")
	}
	if w := s.post(t, "/question", url.Values{"s": {"work"}, "id": {id}, "answer": {"decline"}}); w.Code == http.StatusSeeOther {
		t.Error("a question answered already took a second answer")
	}
	if w := s.post(t, "/question", url.Values{"s": {"work"}, "id": {id}, "answer": {"maybe"}}); w.Code == http.StatusSeeOther {
		t.Error("an answer other than accept or decline was taken")
	}
}

// A form from anywhere but the panel's own page, without its code, answers nothing.
func TestQuestionNeedsThePanelsForm(t *testing.T) {
	s, cfg := fixture(t, "en")
	id, _ := state.Ask(cfg, state.Question{Space: "work", Task: "task-x", Session: "s1", Server: "hub", Message: "Q?"}, time.Now())
	form := url.Values{"s": {"work"}, "id": {id}, "answer": {"accept"}}
	if w := s.do(t, req{method: http.MethodPost, path: s.localBase() + "/question", origin: "http://" + host, form: form}); w.Code == http.StatusSeeOther {
		t.Error("a form without the panel's code answered the question")
	}
	if q, _ := state.QuestionByID(cfg, id); !q.Pending() {
		t.Errorf("answered: %+v", q)
	}
}
