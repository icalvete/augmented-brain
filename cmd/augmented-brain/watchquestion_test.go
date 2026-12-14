package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/state"
)

// watchQuestion runs `watch question` against a configuration folder of its own, with a
// clock that moves only when it sleeps; answer, when not empty, is given at the first
// sleep, as the panel would.
func watchQuestion(t *testing.T, args []string, answer func(cfgDir string)) (string, int) {
	t.Helper()
	cfgDir := t.TempDir()
	t.Setenv("AB_CONFIG_DIR", cfgDir)
	clock := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	oldSleep, oldNow := watchSleep, watchNow
	t.Cleanup(func() { watchSleep, watchNow = oldSleep, oldNow })
	watchNow = func() time.Time { return clock }
	slept := false
	watchSleep = func(d time.Duration) {
		clock = clock.Add(d)
		if !slept && answer != nil {
			answer(cfgDir)
		}
		slept = true
	}
	if _, err := state.Ask(cfgDir, state.Question{Task: "task-hub", Session: "s1", Server: "hub", Message: "Open this Work?"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if len(args) > 0 && args[0] == "ID" {
		args[0] = state.PendingQuestions(cfgDir, time.Now())[0].ID
	}
	var out, errOut bytes.Buffer
	code := cmdWatch(append([]string{"question"}, args...), &out, &errOut)
	return out.String() + errOut.String(), code
}

func answerWith(a string) func(string) {
	return func(cfgDir string) {
		q := state.PendingQuestions(cfgDir, time.Now())[0]
		_ = state.Answer(cfgDir, q.ID, a, time.Now())
	}
}

func TestWatchQuestionYes(t *testing.T) {
	out, code := watchQuestion(t, []string{"ID"}, answerWith(state.Accept))
	if code != 0 || !strings.Contains(out, "accepted") || !strings.Contains(out, "same arguments") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestWatchQuestionNo(t *testing.T) {
	out, code := watchQuestion(t, []string{"ID"}, answerWith(state.Decline))
	if code != 1 || !strings.Contains(out, "declined") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestWatchQuestionMax(t *testing.T) {
	out, code := watchQuestion(t, []string{"ID", "--max", "1m"}, nil)
	if code != 1 || !strings.Contains(out, "nobody answered") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestWatchQuestionUnknown(t *testing.T) {
	out, code := watchQuestion(t, []string{"0000beef"}, nil)
	if code != 1 || !strings.Contains(out, "not on record") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestWatchQuestionUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"a", "b"}, {"ID", "--every", "10ms"}} {
		if out, code := watchQuestion(t, args, nil); code != 2 || !strings.Contains(out, "watch question ID") {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}
