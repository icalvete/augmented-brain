package state

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// QuestionsFile keeps the questions MCP servers asked in task sessions that run in the
// background (session start), and the user's answers to them.
//
// Measured on 14-dic with Claude Code 2.1.347: when an MCP server asks the user
// something in the middle of a tool call (an elicitation), Claude Code shows a dialog
// in the session's terminal, and Remote Control sends Claude Desktop and claude.ai only
// "waiting for you on your computer". A background session has nobody at its terminal,
// so it stays stopped until someone opens it there. The Elicitation hook declines the
// question at once instead and records it here; the assistant tells the user in the
// chat, which does reach Desktop and the phone; the user answers in the panel; and when
// the assistant calls the tool again, the hook finds the yes here and accepts.
//
// The answer must come from a person: the panel writes it (the guard keeps the
// assistant out of the panel), and the file is among the guard's protected files, so
// the assistant cannot write a yes itself without the user being asked.
const QuestionsFile = "questions.json"

// Answers to a question.
const (
	Accept  = "accept"
	Decline = "decline"
)

// questionKeep is how long a question is remembered after it was asked.
const questionKeep = 24 * time.Hour

// AnswerKeep is how long a yes waits to be used: the assistant calls the tool again as
// soon as the user answers, and a yes left unused must not open a later call.
const AnswerKeep = 2 * time.Hour

// Question is one question of an MCP server in a task session.
type Question struct {
	ID      string    `json:"id"`
	Space   string    `json:"space,omitempty"`
	Task    string    `json:"task"`
	Session string    `json:"session"` // Claude's session id
	Server  string    `json:"server"`  // the MCP server that asked
	Message string    `json:"message"` // its question, as it wrote it
	Asked   time.Time `json:"asked"`
	// Told is when the assistant was told of it (the PostToolUse hook): once per time
	// it was asked.
	Told bool `json:"told,omitempty"`
	// Again counts the times the server asked it again while it waited for the user's
	// answer: the assistant called the tool again before the user answered on the
	// panel (measured on 15-dic: the user said yes in the chat, which does not count).
	// Each time it is told again, so it knows why the call was declined once more.
	Again    int       `json:"again,omitempty"`
	Answer   string    `json:"answer,omitempty"` // "", Accept or Decline
	Answered time.Time `json:"answered,omitzero"`
	// Used: the yes opened a call already; it never opens another.
	Used bool `json:"used,omitempty"`
}

// Pending says the question still waits for the user.
func (q Question) Pending() bool { return q.Answer == "" }

func questionsFile(cfgDir string) string { return filepath.Join(cfgDir, Dir, QuestionsFile) }

func readQuestions(cfgDir string) []Question {
	var list []Question
	if data, err := os.ReadFile(questionsFile(cfgDir)); err == nil {
		_ = json.Unmarshal(data, &list)
	}
	return list
}

// changeQuestions changes the list under the state lock and drops the questions older
// than questionKeep.
func changeQuestions(cfgDir string, now time.Time, change func([]Question) []Question) error {
	if err := os.MkdirAll(filepath.Join(cfgDir, Dir), 0o700); err != nil {
		return err
	}
	unlock, err := filelock.Lock(filepath.Join(cfgDir, Dir, ".lock"))
	if err != nil {
		return err
	}
	defer unlock()
	list := change(readQuestions(cfgDir))
	kept := list[:0]
	for _, q := range list {
		if now.Sub(q.Asked) <= questionKeep {
			kept = append(kept, q)
		}
	}
	data, err := json.MarshalIndent(kept, "", " ")
	if err != nil {
		return err
	}
	return paths.WriteAtomicQuick(questionsFile(cfgDir), data, 0o600)
}

// Ask records a question and returns its id. The same question of the same server in
// the same session, still waiting, is not recorded twice: the assistant may call the
// tool again before the user answers. Then it counts in Again and is to be told again.
func Ask(cfgDir string, q Question, now time.Time) (string, error) {
	var id string
	err := changeQuestions(cfgDir, now, func(list []Question) []Question {
		for i, o := range list {
			if o.Pending() && o.Session == q.Session && o.Server == q.Server && o.Message == q.Message {
				id = o.ID
				list[i].Again++
				list[i].Told = false
				return list
			}
		}
		b := make([]byte, 4)
		_, _ = rand.Read(b)
		q.ID, q.Asked, q.Answer, q.Answered, q.Used, q.Told = hex.EncodeToString(b), now, "", time.Time{}, false, false
		id = q.ID
		return append(list, q)
	})
	return id, err
}

// TakeYes looks for the user's yes to this question of this server in this task, not
// used and not older than AnswerKeep. When there is one, it is used up and ok is true.
func TakeYes(cfgDir, task, server, message string, now time.Time) (ok bool) {
	if task == "" {
		return false
	}
	_ = changeQuestions(cfgDir, now, func(list []Question) []Question {
		for i, q := range list {
			if q.Answer == Accept && !q.Used && q.Task == task && q.Server == server && q.Message == message &&
				now.Sub(q.Answered) <= AnswerKeep {
				list[i].Used, ok = true, true
				return list
			}
		}
		return list
	})
	return ok
}

// TakeUntold returns the questions of this session the assistant was not told of yet,
// and marks them told.
func TakeUntold(cfgDir, session string, now time.Time) []Question {
	if session == "" {
		return nil
	}
	var out []Question
	_ = changeQuestions(cfgDir, now, func(list []Question) []Question {
		for i, q := range list {
			if q.Session == session && q.Pending() && !q.Told {
				list[i].Told = true
				out = append(out, list[i])
			}
		}
		return list
	})
	return out
}

// ErrNoQuestion is what Answer returns for a question that is not waiting.
var ErrNoQuestion = errors.New("no such question waits for an answer")

// Answer records the user's answer to a question still waiting: Accept or Decline.
func Answer(cfgDir, id, answer string, now time.Time) error {
	if answer != Accept && answer != Decline {
		return errors.New("an answer is accept or decline")
	}
	found := false
	err := changeQuestions(cfgDir, now, func(list []Question) []Question {
		for i, q := range list {
			if q.ID == id && q.Pending() {
				list[i].Answer, list[i].Answered, found = answer, now, true
			}
		}
		return list
	})
	if err == nil && !found {
		err = ErrNoQuestion
	}
	return err
}

// QuestionByID returns the question with this id, if it is still remembered. No lock:
// one small file read, as often as a watch looks.
func QuestionByID(cfgDir, id string) (Question, bool) {
	for _, q := range readQuestions(cfgDir) {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}

// PendingQuestions are the questions still waiting for the user, the oldest first.
func PendingQuestions(cfgDir string, now time.Time) []Question {
	var out []Question
	for _, q := range readQuestions(cfgDir) {
		if q.Pending() && now.Sub(q.Asked) <= questionKeep {
			out = append(out, q)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Asked.Before(out[j].Asked) })
	return out
}
