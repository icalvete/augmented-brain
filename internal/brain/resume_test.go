package brain

import (
	"strings"
	"testing"
)

// A parked task taken up again goes back to the phase it had: the last working phase
// its journal names, whichever way it was parked, in either language.
func TestResumeParkedTask(t *testing.T) {
	b := open(t, "en")
	n, err := b.NewTask(NewTaskInput{Title: "Bake bread"})
	if err != nil {
		t.Fatal(err)
	}
	id := n.Header.ID
	// Not parked: nothing changes.
	if phase, err := b.Resume(id); phase != "" || err != nil {
		t.Fatalf("a task in definition: %q %v", phase, err)
	}
	if _, err := b.Update(UpdateInput{ID: id, Status: "plan"}); err != nil {
		t.Fatal(err)
	}
	// Parked with task_park, which writes no status line: the phase before it.
	if _, err := b.Park(ParkInput{ID: id, Next: "later"}); err != nil {
		t.Fatal(err)
	}
	phase, err := b.Resume(id)
	if phase != "plan" || err != nil {
		t.Fatalf("after task_park: %q %v", phase, err)
	}
	n, _ = b.Task(id)
	if n.Header.Status != "plan" || !strings.Contains(n.Body, "Status: parked → plan.") {
		t.Errorf("status %s, journal:\n%s", n.Header.Status, n.Body)
	}
	// Parked through a change of status, from execution.
	if _, err := b.Update(UpdateInput{ID: id, Status: "execution"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Update(UpdateInput{ID: id, Status: "someday"}); err != nil {
		t.Fatal(err)
	}
	if phase, _ := b.Resume(id); phase != "execution" {
		t.Errorf("after someday: %q", phase)
	}
	// A closed task is not taken up.
	if _, err := b.Close(id, "two loaves"); err != nil {
		t.Fatal(err)
	}
	if phase, err := b.Resume(id); phase != "" || err != nil {
		t.Errorf("a closed task: %q %v", phase, err)
	}
}

// With no status line in the journal (a task parked as soon as it was opened, or
// written by hand), the Plan decides: steps say execution, none definition. A journal
// in Spanish counts the same.
func TestPhaseBeforeParkFallbacks(t *testing.T) {
	for body, want := range map[string]string{
		"## Diario\n- 2026-12-06 — Tarea abierta.\n":                                     "definition",
		"## 3. Plan\n- [x] one\n- [ ] two\n## Diario\n":                                  "execution",
		"## Diario\n- 2026-12-05 — Estado: analysis → plan.\n- 2026-12-06 — Aparcada.\n": "plan",
		"## Diario\n- 2026-12-05 — Estado: validation → parked.\n":                       "validation",
		"## Diario\n- 2026-12-05 — Reabierta (ahora execution): falta algo\n":            "execution",
	} {
		n, _ := open(t, "es").NewTask(NewTaskInput{Title: "x"})
		n.Body = body
		if got := PhaseBeforePark(n); got != want {
			t.Errorf("%q: %s, want %s", body, got, want)
		}
	}
}
