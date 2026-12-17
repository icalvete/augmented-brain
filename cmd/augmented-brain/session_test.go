package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/remote"
)

// `session stop` never says nothing: with no session it says so and fails (on 10-nov
// --when-idle exited 0, silent, and closed nothing); a session Claude retired is listed
// as retired, and stop closes it.
func TestSessionStopSaysWhatHappened(t *testing.T) {
	h, cfg := home(t)
	calls := useFakeSystem(t, h, "linux")
	var out, errOut bytes.Buffer
	for _, args := range [][]string{{"session", "stop", "task-site"}, {"session", "stop", "task-site", "--when-idle"}} {
		out.Reset()
		errOut.Reset()
		if code := run(args, nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "no tiene ninguna sesión abierta") {
			t.Errorf("%v: %d\n%s%s", args, code, out.String(), errOut.String())
		}
	}
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task-site.json"), []byte(`{"id":"abc12345","task":"task-site","folder":"/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// Claude lists it with no pid, as it does a session it retired (11-nov).
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				*calls = append(*calls, name+" "+strings.Join(args, " "))
				return `[{"id":"abc12345","kind":"background","state":"blocked"}]`, nil
			}
			return run(name, args...)
		}
		return s, err
	}
	out.Reset()
	if code := run([]string{"session", "list"}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "task-site · retirada") {
		t.Errorf("list: %d\n%s%s", code, out.String(), errOut.String())
	}
	*calls = nil
	out.Reset()
	if code := run([]string{"session", "stop", "task-site"}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Cerrada la sesión de task-site") {
		t.Errorf("stop: %d\n%s%s", code, out.String(), errOut.String())
	}
	if !strings.Contains(strings.Join(*calls, "\n"), "rm abc12345") {
		t.Errorf("calls: %v", *calls)
	}
}

// A record left by a stop that did not finish, of a closed task, is listed as that, with
// session stop to finish it: never with session start (9-dic).
func TestSessionListLeftoverOfClosedTask(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
	c, err := config.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["trabajo"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Site"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Close(n.Header.ID, "done"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	rec := `{"id":"abc12345","task":"` + n.Header.ID + `","folder":"/x"}`
	if err := os.WriteFile(filepath.Join(dir, n.Header.ID+".json"), []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				return `[{"id":"abc12345","kind":"background","state":"done"}]`, nil
			}
			return run(name, args...)
		}
		return s, err
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "list"}, nil, &out, &errOut); code != 0 ||
		!strings.Contains(out.String(), "su tarea está cerrada") ||
		!strings.Contains(out.String(), "session stop "+n.Header.ID) ||
		strings.Contains(out.String(), "session start") {
		t.Errorf("list: %d\n%s%s", code, out.String(), errOut.String())
	}
}

// A session whose first turn failed on an expired login (11-nov) is listed as failed,
// with Claude's words and what to do, not as active.
func TestSessionListFailed(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task-site.json"), []byte(`{"id":"abc12345","task":"task-site","folder":"/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	claudeDir := filepath.Join(h, ".claude")
	project := filepath.Join(claudeDir, "projects", "-x")
	if err := os.MkdirAll(project, 0o700); err != nil {
		t.Fatal(err)
	}
	transcript := `{"type":"user","message":{"role":"user","content":"go"}}` + "\n" +
		`{"type":"assistant","message":{"model":"<synthetic>","content":[{"type":"text","text":"Login reached its time limit · Please run /login"}]},"error":"authentication_failed","isApiErrorMessage":true}` + "\n"
	if err := os.WriteFile(filepath.Join(project, "abc12345-0000.jsonl"), []byte(transcript), 0o600); err != nil {
		t.Fatal(err)
	}
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		s.ClaudeDir = claudeDir
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				return `[{"pid":42,"id":"abc12345","sessionId":"abc12345-0000","kind":"background","status":"idle","state":"blocked"}]`, nil
			}
			return run(name, args...)
		}
		return s, err
	}
	var out, errOut bytes.Buffer
	code := run([]string{"session", "list"}, nil, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "task-site · fallida: caducó el login de Claude Code (Login reached its time limit · Please run /login)") ||
		!strings.Contains(out.String(), "claude auth login") || strings.Contains(out.String(), "active") {
		t.Errorf("list: %d\n%s%s", code, out.String(), errOut.String())
	}
}

// `session stop --when-idle` run from the session it closes cannot wait there: that
// session answers until the command returns, so it would never be idle (#99). With a
// session on record it starts the detached copy and returns at once; the copy
// (StopDetached set) does the waiting.
func TestSessionStopWhenIdleDetaches(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task-site.json"), []byte(`{"id":"abc12345","task":"task-site","folder":"/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var started []string
	old := stopDetached
	t.Cleanup(func() { stopDetached = old })
	stopDetached = func(cfgDir, task string) error { started = append(started, task); return nil }
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "stop", "task-site", "--when-idle"}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "se cerrará cuando acabe su respuesta") || !strings.Contains(out.String(), "session-stop.log") {
		t.Errorf("stop --when-idle: %d\n%s%s", code, out.String(), errOut.String())
	}
	if len(started) != 1 || started[0] != "task-site" {
		t.Errorf("detached: %v", started)
	}
	// The detached copy waits in place, never starting another: here Claude no longer
	// lists the session, so it counts as idle and is closed.
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				return `[]`, nil
			}
			return run(name, args...)
		}
		s.Sleep = func(time.Duration) {}
		return s, err
	}
	t.Setenv("AB_STOP_DETACHED", "1")
	started = nil
	// One copy waits per task: a second leaves it to the first (22-nov: two stops of
	// one task were waiting at once).
	if err := remote.MarkStop(cfg, "task-site", false); err != nil {
		t.Fatal(err)
	}
	release, ok := remote.HoldStop(cfg, "task-site")
	if !ok {
		t.Fatal("hold")
	}
	run([]string{"session", "stop", "task-site", "--when-idle"}, nil, &out, &errOut)
	if !strings.Contains(out.String(), "Ya hay otro proceso esperando") || strings.Contains(out.String(), "Cerrada") {
		t.Errorf("second copy: %s%s", out.String(), errOut.String())
	}
	release()
	out.Reset()
	errOut.Reset()
	run([]string{"session", "stop", "task-site", "--when-idle"}, nil, &out, &errOut)
	if len(started) != 0 || !strings.Contains(out.String(), "Cerrada la sesión de task-site") {
		t.Errorf("copy detached again: %v\n%s%s", started, out.String(), errOut.String())
	}
	// Done, the stop leaves the record: nothing for the next session start to resume.
	if p := remote.PendingStops(cfg); len(p) != 0 {
		t.Errorf("still pending after the stop: %v", p)
	}
}

// A detached stop that gives up because the session kept answering for the whole wait
// leaves the stop on record, so the session's own Stop hook starts it again once that
// answer ends (25-nov: a task closed from its own session kept it, and nothing tried
// again).
func TestSessionStopStillBusyStaysPending(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task-site.json"), []byte(`{"id":"abc12345","task":"task-site","folder":"/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	fake := remoteSystem
	t.Cleanup(func() { remoteSystem = fake })
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				return `[{"id":"abc12345","pid":4242,"status":"busy"}]`, nil
			}
			return run(name, args...)
		}
		s.Sleep = func(time.Duration) {}
		return s, err
	}
	t.Setenv("AB_STOP_DETACHED", "1")
	if err := remote.MarkStop(cfg, "task-site", false); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	run([]string{"session", "stop", "task-site", "--when-idle"}, nil, &out, &errOut)
	if !strings.Contains(errOut.String(), "se cierra cuando acabe una respuesta") {
		t.Errorf("busy: %s%s", out.String(), errOut.String())
	}
	if p := remote.PendingStops(cfg); len(p) != 1 || p[0].Task != "task-site" {
		t.Errorf("the stop left the record though the session still runs: %v", p)
	}
}

// `session stop --when-idle --keep-worktrees`, what parking a task starts, detaches the
// copy that keeps the worktrees, not the one closing a task uses.
func TestSessionStopKeepWorktreesDetaches(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "task-site.json"), []byte(`{"id":"abc12345","task":"task-site","folder":"/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var plain, keep []string
	oldPlain, oldKeep := stopDetached, stopDetachedKeep
	t.Cleanup(func() { stopDetached, stopDetachedKeep = oldPlain, oldKeep })
	stopDetached = func(cfgDir, task string) error { plain = append(plain, task); return nil }
	stopDetachedKeep = func(cfgDir, task string) error { keep = append(keep, task); return nil }
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "stop", "task-site", "--when-idle", "--keep-worktrees"}, nil, &out, &errOut); code != 0 {
		t.Errorf("stop: %d\n%s%s", code, out.String(), errOut.String())
	}
	if len(plain) != 0 || len(keep) != 1 || keep[0] != "task-site" {
		t.Errorf("plain %v keep %v", plain, keep)
	}
}

// Started again without --folder, a task's session Claude retired comes back where it
// worked, with its conversation (claude respawn), not as a second session in the
// space's folder: on 22-nov a session opened with --folder and started again without
// it opened a new one, and the first stayed in claude.ai, disconnected.
func TestSessionStartWakesInItsOwnFolder(t *testing.T) {
	h, cfg := home(t)
	calls := useFakeSystem(t, h, "linux")
	work := filepath.Join(h, "augmented-brain", "trabajo")
	t.Chdir(work)
	c, err := config.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["trabajo"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Site"})
	if err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(work, "sesiones", "site")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(cfg, "state", "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	rec, _ := json.Marshal(map[string]string{"id": "abc12345", "task": n.Header.ID, "folder": own})
	if err := os.WriteFile(filepath.Join(dir, n.Header.ID+".json"), rec, 0o600); err != nil {
		t.Fatal(err)
	}
	// Retired: listed with no pid until respawn, then running.
	respawned := false
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				if respawned {
					return `[{"id":"abc12345","pid":7,"kind":"background","status":"idle"}]`, nil
				}
				return `[{"id":"abc12345","kind":"background","state":"done"}]`, nil
			}
			if len(args) > 0 && args[0] == "respawn" {
				respawned = true
			}
			return run(name, args...)
		}
		return s, err
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "start", n.Header.ID}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Recuperada") {
		t.Fatalf("start: %d\n%s%s", code, out.String(), errOut.String())
	}
	all := strings.Join(*calls, "\n")
	if !strings.Contains(all, "respawn abc12345") || strings.Contains(all, "--bg") {
		t.Errorf("calls:\n%s", all)
	}
}

// A session of the task started outside augmented brain (by hand, or brought from
// another computer), under the name session start gives it and in its folder, becomes
// the task's own: no second session opens beside it (6-dic, celaeno).
func TestSessionStartAdoptsSessionStartedByHand(t *testing.T) {
	h, cfg := home(t)
	calls := useFakeSystem(t, h, "linux")
	work := filepath.Join(h, "augmented-brain", "trabajo")
	t.Chdir(work)
	c, err := config.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["trabajo"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Site"})
	if err != nil {
		t.Fatal(err)
	}
	folder := c.Spaces["trabajo"].WorkFolders[0]
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				data, _ := json.Marshal([]map[string]any{{"id": "hand1234", "pid": 7, "kind": "background", "status": "idle", "name": "box · Site", "cwd": folder}})
				return string(data), nil
			}
			return run(name, args...)
		}
		return s, err
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "start", n.Header.ID}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "ya estaba abierta") {
		t.Fatalf("start: %d\n%s%s", code, out.String(), errOut.String())
	}
	if all := strings.Join(*calls, "\n"); strings.Contains(all, "--bg") {
		t.Errorf("a second session was opened:\n%s", all)
	}
	if !remote.HasLaunch(cfg, n.Header.ID) {
		t.Error("the adopted session is not on record")
	}
}

// A parked task whose session is opened again goes back to the phase it had, so
// parking it again closes the session; left parked, nothing closed it (6-dic: two
// such sessions on celaeno).
func TestSessionStartResumesParkedTask(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
	work := filepath.Join(h, "augmented-brain", "trabajo")
	t.Chdir(work)
	c, err := config.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["trabajo"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Site"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Update(brain.UpdateInput{ID: n.Header.ID, Status: "plan"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Park(brain.ParkInput{ID: n.Header.ID, Next: "later"}); err != nil {
		t.Fatal(err)
	}
	folder := c.Spaces["trabajo"].WorkFolders[0]
	fake := remoteSystem
	remoteSystem = func() (remote.System, error) {
		s, err := fake()
		run := s.Run
		s.Run = func(name string, args ...string) (string, error) {
			if len(args) > 0 && args[0] == "agents" {
				data, _ := json.Marshal([]map[string]any{{"id": "hand1234", "pid": 7, "kind": "background", "status": "idle", "name": "box · Site", "cwd": folder}})
				return string(data), nil
			}
			return run(name, args...)
		}
		return s, err
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "start", n.Header.ID}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "estaba aparcada: vuelve a plan") {
		t.Fatalf("start: %d\n%s%s", code, out.String(), errOut.String())
	}
	b, _ = brain.Open(c, c.Spaces["trabajo"])
	if got, _ := b.Task(n.Header.ID); got.Header.Status != "plan" {
		t.Errorf("status after session start: %s", got.Header.Status)
	}
}

// A closed task gets no session: nothing would close it.
func TestSessionStartRefusesClosedTask(t *testing.T) {
	h, cfg := home(t)
	calls := useFakeSystem(t, h, "linux")
	t.Chdir(filepath.Join(h, "augmented-brain", "trabajo"))
	c, err := config.Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := brain.Open(c, c.Spaces["trabajo"])
	if err != nil {
		t.Fatal(err)
	}
	n, err := b.NewTask(brain.NewTaskInput{Title: "Site"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Close(n.Header.ID, "done"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "start", n.Header.ID}, nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "está cerrada") {
		t.Fatalf("start: %d\n%s%s", code, out.String(), errOut.String())
	}
	if all := strings.Join(*calls, "\n"); strings.Contains(all, "claude") {
		t.Errorf("claude was asked:\n%s", all)
	}
}

// A title with an "@" must not leave the session out of SendMessage's reach.
func TestSessionNameHasNoAt(t *testing.T) {
	if got := sessionName("box", "DKIM of @example.com"); got != "box · DKIM of (at)example.com" {
		t.Fatalf("got %q", got)
	}
}
