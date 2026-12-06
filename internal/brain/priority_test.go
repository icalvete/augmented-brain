package brain

import (
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/memory"
)

func TestNewTaskWithPriority(t *testing.T) {
	b := open(t, "en")
	n, err := b.NewTask(NewTaskInput{Title: "Exam", Importance: "High", Due: "2026-10-27"})
	if err != nil {
		t.Fatal(err)
	}
	if n.Header.Importance != "high" || n.Header.Due != "2026-10-27" {
		t.Fatalf("header: %+v", n.Header)
	}
	// What is written reads back the same.
	disk := read(t, b, n.Path)
	if !strings.Contains(disk, "importance: high\n") || !strings.Contains(disk, "due: \"2026-10-27\"") && !strings.Contains(disk, "due: 2026-10-27") {
		t.Fatalf("note on disk:\n%s", disk)
	}
	// normal is no field at all.
	n2, err := b.NewTask(NewTaskInput{Title: "Plain", Importance: "normal"})
	if err != nil || n2.Header.Importance != "" {
		t.Fatalf("normal: %+v, %v", n2, err)
	}
	if _, err := b.NewTask(NewTaskInput{Title: "Bad", Importance: "urgent"}); err == nil {
		t.Fatal("an unknown importance was accepted")
	}
	if _, err := b.NewTask(NewTaskInput{Title: "Bad date", Due: "27-10-2026"}); err == nil {
		t.Fatal("a due that is not a date was accepted")
	}
	if _, ok := b.Mem.Notes["task-bad"]; ok {
		t.Fatal("a refused task was saved")
	}
}

func TestUpdatePriorityJournal(t *testing.T) {
	b := open(t, "en")
	n, err := b.NewTask(NewTaskInput{Title: "Move the blog"})
	if err != nil {
		t.Fatal(err)
	}
	id := n.Header.ID
	steps := []struct {
		in        UpdateInput
		imp, due  string
		journal   string
		wantError bool
	}{
		{UpdateInput{Importance: "high"}, "high", "", "Marked as important", false},
		{UpdateInput{Importance: "high"}, "high", "", "", false}, // no change, no line
		{UpdateInput{Due: "2026-10-27"}, "high", "2026-10-27", "Deadline: 2026-10-27", false},
		{UpdateInput{Due: "2026-11-02"}, "high", "2026-11-02", "Deadline moved: 2026-10-27 → 2026-11-02", false},
		{UpdateInput{Due: "soon"}, "high", "2026-11-02", "", true},
		{UpdateInput{Importance: "urgent"}, "high", "2026-11-02", "", true},
		{UpdateInput{Importance: "normal"}, "", "2026-11-02", "No longer marked as important", false},
		{UpdateInput{Due: NoDue}, "", "", "Deadline taken out: 2026-11-02", false},
		{UpdateInput{Clear: []string{"importance", "due"}}, "", "", "", false},
	}
	for i, s := range steps {
		s.in.ID = id
		before := b.Mem.Notes[id].Body
		n, err := b.Update(s.in)
		if s.wantError {
			if err == nil {
				t.Fatalf("step %d: no error", i)
			}
			n = b.Mem.Notes[id]
		} else if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if n.Header.Importance != s.imp || n.Header.Due != s.due {
			t.Fatalf("step %d: importance %q due %q, want %q %q", i, n.Header.Importance, n.Header.Due, s.imp, s.due)
		}
		added := strings.TrimPrefix(n.Body, before)
		if s.journal == "" && strings.Contains(added, "— ") {
			t.Fatalf("step %d: journal line where none was due: %q", i, added)
		}
		if s.journal != "" && !strings.Contains(added, s.journal) {
			t.Fatalf("step %d: journal %q lacks %q", i, added, s.journal)
		}
	}
}

func TestHighTasksAndReview(t *testing.T) {
	b := open(t, "en")
	for _, title := range []string{"One", "Two", "Three"} {
		if _, err := b.NewTask(NewTaskInput{Title: title, Importance: "high"}); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(b.HighTasks()); got != MaxHigh {
		t.Fatalf("HighTasks: %d", got)
	}
	if r := b.Review(); len(r.High) != 0 {
		t.Fatalf("review lists %d important tasks with only %d", len(r.High), MaxHigh)
	}
	if _, err := b.NewTask(NewTaskInput{Title: "Four", Importance: "high"}); err != nil {
		t.Fatal(err)
	}
	// One put off for some day no longer counts.
	if _, err := b.NewTask(NewTaskInput{Title: "Later", Importance: "high"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Update(UpdateInput{ID: "task-later", Status: "someday"}); err != nil {
		t.Fatal(err)
	}
	r := b.Review()
	if len(r.High) != 4 {
		t.Fatalf("review: %d important tasks, want 4: %+v", len(r.High), r.High)
	}
	for _, it := range r.High {
		if it.ID == "task-later" {
			t.Fatal("a someday task counted as important")
		}
	}
	if _, err := b.Update(UpdateInput{ID: "task-four", Importance: NormalImportance}); err != nil {
		t.Fatal(err)
	}
	if r := b.Review(); len(r.High) != 0 {
		t.Fatalf("review still lists important tasks: %+v", r.High)
	}
}

// The importance and deadline written come back first in the order the index uses.
func TestPriorityWrittenOrdersTasks(t *testing.T) {
	b := open(t, "en")
	for _, title := range []string{"Alpha", "Beta", "Gamma"} {
		if _, err := b.NewTask(NewTaskInput{Title: title}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.Update(UpdateInput{ID: "task-gamma", Due: "2026-12-01"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Update(UpdateInput{ID: "task-beta", Importance: memory.HighImportance}); err != nil {
		t.Fatal(err)
	}
	items, _ := b.Pending(0)
	var ids []string
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	got := strings.Join(ids, ",")
	if !strings.HasPrefix(got, "task-gamma,task-beta,") {
		t.Fatalf("order: %s", got)
	}
}
