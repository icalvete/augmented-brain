package panel

import (
	"errors"
	"net/http"
	"time"

	"github.com/icalvete/augmented-brain/internal/memory"
	"github.com/icalvete/augmented-brain/internal/state"
)

// questionRow is a question an MCP server asked in a task session running in the
// background, which waits for the user's yes or no (state.QuestionsFile says how it
// got here and what the answer does).
type questionRow struct {
	ID, Space, TaskID, TaskTitle, Server, Message, Asked string
}

// questionRowOf is the row of a question of the space whose notes are mem.
func questionRowOf(q state.Question, mem *memory.Memory) questionRow {
	r := questionRow{ID: q.ID, Space: q.Space, TaskID: q.Task, TaskTitle: q.Task, Server: q.Server,
		Message: q.Message, Asked: q.Asked.Local().Format(stamp)}
	if n, ok := mem.Notes[q.Task]; ok {
		r.TaskTitle = n.Header.Title
	}
	return r
}

// questionAnswer records the user's yes or no to a question. It works through the
// network too: answering from the phone is the point. The assistant cannot reach the
// panel (the guard keeps it out), so the answer is the user's.
func (s *Server) questionAnswer(v *view, r *http.Request) (string, error) {
	answer := field(r, "answer")
	if answer != state.Accept && answer != state.Decline {
		return "", errors.New(v.t("err.question"))
	}
	if err := state.Answer(v.c.Dir, field(r, "id"), answer, time.Now()); err != nil {
		if errors.Is(err, state.ErrNoQuestion) {
			return "", errors.New(v.t("err.question"))
		}
		return "", err
	}
	return "/today", nil
}
