package remote

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/state"
)

// askingFile, in the state folder, keeps the task sessions the watch found stopped at a
// question only their terminal shows (claudeAgent.WaitingFor), so the user hears of
// each stop once, not every two minutes.
const askingFile = "asking.json"

// Asking is a task session stopped at a question only its terminal shows.
type Asking struct {
	Task, ID, WaitingFor string
}

// NewlyAsking looks once at the tasks' sessions on record and returns those that are
// now stopped at a question only their terminal shows and were not the last time it
// looked. A session that stops again after it went on counts again.
//
// It is the net under hook.Elicitation, which answers in the moment the questions it
// can: a question with fields to fill in, a page to open, a permission, or a session of
// a program older than this one stops the session, and over Remote Control the user is
// only told "waiting for you on your computer".
func (s System) NewlyAsking(cfgDir string) ([]Asking, error) {
	if !s.CanLaunch() {
		return nil, ErrUnsupported
	}
	statePath := filepath.Join(cfgDir, state.Dir, askingFile)
	seen := map[string]string{} // task: the session's id, while it waits
	if data, err := os.ReadFile(statePath); err == nil {
		_ = json.Unmarshal(data, &seen)
	}
	entries, _ := os.ReadDir(launchRecords(cfgDir))
	if len(entries) == 0 && len(seen) == 0 {
		return nil, nil
	}
	var list []claudeAgent
	if len(entries) > 0 {
		claude, err := s.FindClaude()
		if err != nil {
			return nil, err
		}
		if list, err = s.agents(claude); err != nil {
			return nil, err
		}
	}
	next := map[string]string{}
	var out []Asking
	for _, e := range entries {
		task, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		r, ok := readLaunch(cfgDir, task)
		if !ok {
			continue
		}
		a, listed := findAgent(list, r.ID)
		if !listed || a.Pid <= 0 || a.WaitingFor == "" {
			continue
		}
		next[r.Task] = r.ID
		if seen[r.Task] != r.ID {
			out = append(out, Asking{Task: r.Task, ID: r.ID, WaitingFor: a.WaitingFor})
		}
	}
	data, err := json.Marshal(next)
	if err != nil {
		return out, err
	}
	if err := os.MkdirAll(filepath.Dir(statePath), 0o700); err != nil {
		return out, err
	}
	return out, paths.WriteAtomicQuick(statePath, data, 0o600)
}
