package hook

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/remote"
	"github.com/icalvete/augmented-brain/internal/state"
)

// A session start of any space starts again the stop of a task session that a reboot
// cut short (22-nov: the parked task's session stayed until clean was run by hand).
func TestSessionStartResumesStops(t *testing.T) {
	cfgDir, work := setupSpace(t)
	c, err := config.Load(cfgDir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["work"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Ghost session"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Park(brain.ParkInput{ID: n.Header.ID, Next: "later"}); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(cfgDir, state.Dir, "sessions", n.Header.ID+".json")
	if err := os.MkdirAll(filepath.Dir(record), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, []byte(`{"id":"9b1817a2","task":"`+n.Header.ID+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := remote.MarkStop(cfgDir, n.Header.ID, true); err != nil {
		t.Fatal(err)
	}
	var started []string
	old := StartStop
	StartStop = func(_, task string, keep bool) error {
		started = append(started, task)
		if !keep {
			t.Error("a parked task's stop must keep its worktrees")
		}
		return nil
	}
	t.Cleanup(func() { StartStop = old })
	run(t, func(in *bytes.Reader, out *bytes.Buffer) error { return SessionStartPart(in, out, cfgDir, 1) },
		map[string]any{"cwd": work, "session_id": "s9"})
	if len(started) != 1 || started[0] != n.Header.ID {
		t.Errorf("stops started: %v", started)
	}
}

// The end of an answer of a task's own session starts again its stop when one is on
// record that no process waits on: the stop gave up because the session kept answering
// for half an hour (25-nov). Another session's end, or a stop still waited on, starts
// nothing.
func TestStopHookResumesOwnStop(t *testing.T) {
	cfgDir, work := setupSpace(t)
	c, err := config.Load(cfgDir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["work"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Closed from its session"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Close(n.Header.ID, "done"); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(cfgDir, state.Dir, "sessions", n.Header.ID+".json")
	if err := os.MkdirAll(filepath.Dir(record), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, []byte(`{"id":"9b1817a2","task":"`+n.Header.ID+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var started []string
	old := StartStop
	StartStop = func(_, task string, keep bool) error {
		started = append(started, task)
		if keep {
			t.Error("a closed task's stop removes its worktrees")
		}
		return nil
	}
	t.Cleanup(func() { StartStop = old })
	stop := func(in *bytes.Reader, out *bytes.Buffer) error { return Stop(in, out, cfgDir) }

	// No stop on record: nothing.
	run(t, stop, map[string]any{"cwd": work, "session_id": "9b1817a2-0000"})
	if len(started) != 0 {
		t.Fatalf("started with no stop on record: %v", started)
	}
	if err := remote.MarkStop(cfgDir, n.Header.ID, false); err != nil {
		t.Fatal(err)
	}
	// A stop still waited on is left to its process.
	release, ok := remote.HoldStop(cfgDir, n.Header.ID)
	if !ok {
		t.Fatal("hold")
	}
	run(t, stop, map[string]any{"cwd": work, "session_id": "9b1817a2-0000"})
	release()
	if len(started) != 0 {
		t.Fatalf("started while another process waits: %v", started)
	}
	// Another session ends an answer: not its task.
	run(t, stop, map[string]any{"cwd": work, "session_id": "77aa0000-0000"})
	if len(started) != 0 {
		t.Fatalf("another session started it: %v", started)
	}
	// The task's own session ends an answer: its stop starts again.
	run(t, stop, map[string]any{"cwd": work, "session_id": "9b1817a2-0000"})
	if len(started) != 1 || started[0] != n.Header.ID {
		t.Errorf("stops started: %v", started)
	}
}
