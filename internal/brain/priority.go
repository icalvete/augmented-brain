package brain

import (
	"fmt"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/memory"
)

// What makes a task go first: its importance and its deadline. memory.CompareTasks
// decides the order; here they are written.

// MaxHigh is how many live tasks may be marked important before augmented brain says
// there are too many: a mark everything gets says nothing. Going over it is allowed
// and said, never refused; the weekly review asks to choose.
const MaxHigh = 3

// NormalImportance is the Importance that takes the mark away; "none" says the same.
const NormalImportance = "normal"

// NoDue is the Due that takes a task's deadline away.
const NoDue = "none"

// importance reads the importance asked for: "high", or "normal" (or "none") for no
// mark, which is written as no field at all. ok is false for anything else.
func importance(s string) (value string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case memory.HighImportance:
		return memory.HighImportance, true
	case NormalImportance, "none":
		return "", true
	}
	return "", false
}

// checkImportance refuses an importance that is not high or normal.
func checkImportance(s string) (string, error) {
	v, ok := importance(s)
	if !ok {
		return "", i18n.Errorf("err.task.importance", s)
	}
	return v, nil
}

// HighTasks returns the live tasks marked important (not closed, not some day), in
// the order of the index.
func (b *Brain) HighTasks() []Item {
	items, _ := b.Pending(0)
	var out []Item
	for _, it := range items {
		if it.High {
			out = append(out, it)
		}
	}
	return out
}

// setPriority applies an importance and a deadline asked for to header h ("" keeps
// each as it is) and returns the journal lines that say what changed.
func (b *Brain) setPriority(h *memory.Header, imp, due string) ([]string, error) {
	var lines []string
	if imp != "" {
		v, err := checkImportance(imp)
		if err != nil {
			return nil, err
		}
		if v != "" && !h.High() {
			lines = append(lines, b.text("importance.high"))
		} else if v == "" && h.High() {
			lines = append(lines, b.text("importance.normal"))
		}
		if v != "" || h.Importance != "" {
			h.Importance = v
		}
	}
	due = strings.TrimSpace(due)
	switch {
	case due == "":
	case strings.EqualFold(due, NoDue):
		if h.Due != "" {
			lines = append(lines, fmt.Sprintf(b.text("due.removed"), h.Due))
			h.Due = ""
		}
	default:
		if err := checkDate(due); err != nil {
			return nil, err
		}
		switch h.Due {
		case due:
		case "":
			lines = append(lines, fmt.Sprintf(b.text("due.set"), due))
		default:
			lines = append(lines, fmt.Sprintf(b.text("due.moved"), h.Due, due))
		}
		h.Due = due
	}
	return lines, nil
}
