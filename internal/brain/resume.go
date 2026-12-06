package brain

import (
	"regexp"
	"slices"

	"github.com/icalvete/augmented-brain/internal/memory"
)

// workPhases are the statuses of a task someone works on.
var workPhases = []string{"definition", "analysis", "plan", "execution", "validation"}

// statusLine finds the journal lines a change of status writes ("Status: plan →
// execution.", "Estado: execution → parked.", with or without the skipped phases) and
// a reopening ("Reopened (now plan): …"), in either language: a space may have changed
// its language since.
var statusLine = regexp.MustCompile(`(?:Status|Estado): ([a-z]+) → ([a-z]+)|(?:Reopened \(now|Reabierta \(ahora) ([a-z]+)\)`)

// PhaseBeforePark is the phase a parked (or someday) task had before it was parked: the
// last working phase its journal names, as the target of a change or as what it was
// parked from. A task parked with task_park writes no status line, so the phase may be
// older than the parking; with none in the journal, execution when its Plan has steps,
// definition otherwise.
func PhaseBeforePark(n *memory.Note) string {
	last := ""
	for _, m := range statusLine.FindAllStringSubmatch(n.Body, -1) {
		from, to := m[1], m[2]
		if m[3] != "" {
			to = m[3]
		}
		switch {
		case slices.Contains(workPhases, to):
			last = to
		case slices.Contains(workPhases, from):
			last = from
		}
	}
	if last != "" {
		return last
	}
	if planStep.MatchString(n.Body) {
		return "execution"
	}
	return "definition"
}

// planStep is a step of a task's Plan, ticked or not, anywhere in its body.
var planStep = regexp.MustCompile(`(?m)^\s*[-*] \[[ xX]\] `)

// Resume takes up again a parked (or someday) task: it goes back to the phase it had
// before (PhaseBeforePark), written in its journal as any change of status. Opening a
// session for a parked task without it left a session that parking again would close
// but nothing else would (6-dic: two on celaeno). It returns the phase, or "" when the
// task was not parked or someday and nothing changed.
func (b *Brain) Resume(id string) (string, error) {
	n, err := b.Task(id)
	if err != nil {
		return "", err
	}
	if n.Header.Status != "parked" && n.Header.Status != "someday" {
		return "", nil
	}
	phase := PhaseBeforePark(n)
	if _, err := b.Update(UpdateInput{ID: id, Status: phase}); err != nil {
		return "", err
	}
	return phase, nil
}
