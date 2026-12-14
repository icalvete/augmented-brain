package state

import (
	"errors"
	"testing"
	"time"
)

func TestQuestionAskedOnce(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	q := Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Open this Work?"}
	id1, err := Ask(dir, q, now)
	if err != nil || id1 == "" {
		t.Fatalf("Ask: %q %v", id1, err)
	}
	id2, _ := Ask(dir, q, now.Add(time.Minute))
	if id2 != id1 {
		t.Errorf("the same question waiting got a second id: %s, %s", id1, id2)
	}
	other := q
	other.Message = "Write this record?"
	if id3, _ := Ask(dir, other, now); id3 == id1 {
		t.Error("another question got the same id")
	}
	if n := len(PendingQuestions(dir, now)); n != 2 {
		t.Errorf("%d questions waiting, want 2", n)
	}
}

func TestQuestionYesOpensOneCall(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	q := Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Open this Work?"}
	id, _ := Ask(dir, q, now)
	if TakeYes(dir, "task-a", "hub", q.Message, now) {
		t.Fatal("a question nobody answered opened the call")
	}
	if err := Answer(dir, id, Accept, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ task, server, message string }{
		{"task-b", "hub", q.Message},
		{"task-a", "other", q.Message},
		{"task-a", "hub", "Open another Work?"},
	} {
		if TakeYes(dir, c.task, c.server, c.message, now.Add(2*time.Minute)) {
			t.Errorf("the yes opened a call it was not for: %+v", c)
		}
	}
	if !TakeYes(dir, "task-a", "hub", q.Message, now.Add(2*time.Minute)) {
		t.Fatal("the yes did not open the call it was for")
	}
	if TakeYes(dir, "task-a", "hub", q.Message, now.Add(3*time.Minute)) {
		t.Error("one yes opened two calls")
	}
	if err := Answer(dir, id, Decline, now.Add(4*time.Minute)); !errors.Is(err, ErrNoQuestion) {
		t.Errorf("a question answered already took another answer: %v", err)
	}
}

func TestQuestionYesExpires(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	q := Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Open this Work?"}
	id, _ := Ask(dir, q, now)
	_ = Answer(dir, id, Accept, now)
	if TakeYes(dir, "task-a", "hub", q.Message, now.Add(AnswerKeep+time.Minute)) {
		t.Error("an old yes opened the call")
	}
}

func TestQuestionNoNeverOpens(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	q := Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Open this Work?"}
	id, _ := Ask(dir, q, now)
	if err := Answer(dir, id, Decline, now); err != nil {
		t.Fatal(err)
	}
	if TakeYes(dir, "task-a", "hub", q.Message, now) {
		t.Error("a no opened the call")
	}
	if got, ok := QuestionByID(dir, id); !ok || got.Answer != Decline {
		t.Errorf("QuestionByID = %+v, %v", got, ok)
	}
	if err := Answer(dir, id, "maybe", now); err == nil {
		t.Error("an answer other than accept or decline was taken")
	}
}

func TestQuestionToldOnce(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	_, _ = Ask(dir, Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Q1"}, now)
	_, _ = Ask(dir, Question{Task: "task-b", Session: "s2", Server: "hub", Message: "Q2"}, now)
	got := TakeUntold(dir, "s1", now)
	if len(got) != 1 || got[0].Message != "Q1" {
		t.Fatalf("TakeUntold = %+v", got)
	}
	if again := TakeUntold(dir, "s1", now); len(again) != 0 {
		t.Errorf("told twice: %+v", again)
	}
}

func TestQuestionsForgotten(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	id, _ := Ask(dir, Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Q1"}, now)
	_, _ = Ask(dir, Question{Task: "task-a", Session: "s1", Server: "hub", Message: "Q2"}, now.Add(questionKeep+time.Hour))
	if _, ok := QuestionByID(dir, id); ok {
		t.Error("a question older than a day was kept")
	}
	if n := len(PendingQuestions(dir, now.Add(questionKeep+time.Hour))); n != 1 {
		t.Errorf("%d waiting, want 1", n)
	}
}
