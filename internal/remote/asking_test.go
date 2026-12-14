package remote

import (
	"testing"
)

// The watch hears of a task session stopped at a question only its terminal shows once
// per stop: again only after it went on and stopped again. A session that works, waits
// for the next message or has no process is not stopped at a question.
func TestNewlyAsking(t *testing.T) {
	q := newQuotaFake(t)
	q.sys.GOOS = "linux"
	q.session("task-hub", "aaaa1111")
	q.session("task-idle", "bbbb2222")
	waiting := map[string]string{}
	base := q.agentList
	q.agentList = func() []map[string]any {
		list := base()
		for _, a := range list {
			id, _ := a["id"].(string)
			if w := waiting[id]; w != "" && a["pid"] != nil {
				a["status"], a["state"], a["waitingFor"] = "waiting", "blocked", w
			}
		}
		return list
	}
	look := func() []Asking {
		t.Helper()
		got, err := q.sys.NewlyAsking(q.cfgDir)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := look(); len(got) != 0 {
		t.Fatalf("nothing waits, yet %+v", got)
	}
	waiting["aaaa1111"] = "input needed"
	got := look()
	if len(got) != 1 || got[0] != (Asking{Task: "task-hub", ID: "aaaa1111", WaitingFor: "input needed"}) {
		t.Fatalf("first look: %+v", got)
	}
	if got := look(); len(got) != 0 {
		t.Errorf("the same stop was told twice: %+v", got)
	}
	delete(waiting, "aaaa1111")
	_ = look()
	waiting["aaaa1111"] = "permission prompt"
	if got := look(); len(got) != 1 || got[0].WaitingFor != "permission prompt" {
		t.Errorf("a new stop was not told: %+v", got)
	}
	// Without a process it waits for nothing: Claude retired it.
	waiting["bbbb2222"] = "input needed"
	q.pid["bbbb2222"] = 0
	if got := look(); len(got) != 0 {
		t.Errorf("a session with no process: %+v", got)
	}
}

// session list sees what Claude says a session waits for.
func TestLaunchesSayWhatASessionWaitsFor(t *testing.T) {
	q := newQuotaFake(t)
	q.session("task-hub", "aaaa1111")
	base := q.agentList
	q.agentList = func() []map[string]any {
		list := base()
		for _, a := range list {
			if a["id"] == "aaaa1111" {
				a["waitingFor"] = "input needed"
			}
		}
		return list
	}
	list, err := q.sys.Launches(q.cfgDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Active != "active" || list[0].Waiting != "input needed" || list[0].Unit != "aaaa1111" {
		t.Errorf("Launches = %+v", list)
	}
}
