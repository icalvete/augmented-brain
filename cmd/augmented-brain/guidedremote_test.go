package main

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeClaude writes a claude that, after a moment, writes body to the file json (as the
// real one keeps an answer), then waits to be closed. Unix only: a shell script.
func fakeClaude(t *testing.T, json, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("a fake claude is a shell script")
	}
	p := filepath.Join(t.TempDir(), "claude")
	script := "#!/bin/sh\nsleep 0.2\nprintf '%s' '" + body + "' > '" + json + "'\nexec sleep 30\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func shortAccept(t *testing.T) {
	oldPoll, oldLimit, oldGrace := acceptPoll, acceptLimit, acceptGrace
	acceptPoll, acceptLimit, acceptGrace = 20*time.Millisecond, 5*time.Second, 10*time.Millisecond
	t.Cleanup(func() { acceptPoll, acceptLimit, acceptGrace = oldPoll, oldLimit, oldGrace })
}

// Claude is closed as soon as the answer is in its file, not when it ends by itself.
func TestAcceptOnceClosesClaude(t *testing.T) {
	shortAccept(t)
	json := filepath.Join(t.TempDir(), ".claude.json")
	claude := fakeClaude(t, json, `{"remoteDialogSeen":true}`)
	start := time.Now()
	if !acceptOnce(claude, t.TempDir(), []string{"remote-control"}, func() bool { return remoteDialogSeen(json) }) {
		t.Fatal("not answered")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("waited %v: claude was not closed", d)
	}
}

// Claude ends without the answer: not answered, and no wait for the limit.
func TestAcceptOnceNoAnswer(t *testing.T) {
	shortAccept(t)
	json := filepath.Join(t.TempDir(), ".claude.json")
	claude := fakeClaude(t, json, `{"remoteDialogSeen":false}`)
	acceptLimit = 500 * time.Millisecond
	if acceptOnce(claude, t.TempDir(), nil, func() bool { return remoteDialogSeen(json) }) {
		t.Error("answered without the answer")
	}
	if remoteDialogSeen(filepath.Join(t.TempDir(), "none.json")) {
		t.Error("no file, yet seen")
	}
}

// Said no: nothing is set up, and it says how to do it later.
func TestGuidedRemoteDeclined(t *testing.T) {
	emptyHome(t)
	var out, errOut strings.Builder
	a := &asker{in: bufio.NewReader(strings.NewReader("no\n")), out: &out, interactive: true}
	guidedRemote(a, t.TempDir(), "en", &out, &errOut)
	if !strings.Contains(out.String(), "augmented-brain remote install") || errOut.Len() != 0 {
		t.Errorf("declined:\n%s%s", out.String(), errOut.String())
	}
}

// Claude opened before has finished its first-run questions; a missing or new
// ~/.claude.json has not, and the guided setup warns of them.
func TestClaudeOnboarded(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, ".claude.json")
	if claudeOnboarded(f) {
		t.Error("no file: onboarded")
	}
	for data, want := range map[string]bool{`{"hasCompletedOnboarding":true}`: true, `{"numStartups":1}`: false, `not json`: false} {
		if err := os.WriteFile(f, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := claudeOnboarded(f); got != want {
			t.Errorf("%s: %v", data, got)
		}
	}
}
