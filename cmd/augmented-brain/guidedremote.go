package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/remote"
)

// The two answers Claude asks for once, and keeps in its own file, before a remote
// session can start by itself: trust in the folder, and "Enable Remote Control?". A
// service has no one at the keyboard to give them (on Windows the question does not even
// show), so the guided setup has Claude ask them once, with the person there, and
// closes it as soon as they are answered. augmented brain reads Claude's file, never
// writes it.

// acceptPoll is how often Claude's file is read while it waits for an answer, and
// acceptLimit how long it waits in all. Tests shorten them.
var (
	acceptPoll  = 500 * time.Millisecond
	acceptLimit = 10 * time.Minute
	// acceptGrace is how long Claude keeps running once the answer is in its file, to
	// finish writing it before it is closed.
	acceptGrace = 2 * time.Second
)

// remoteDialogSeen reads whether Claude was told yes to "Enable Remote Control?" on this
// computer.
func remoteDialogSeen(claudeJSON string) bool {
	var f struct {
		Seen bool `json:"remoteDialogSeen"`
	}
	data, err := os.ReadFile(claudeJSON)
	return err == nil && json.Unmarshal(data, &f) == nil && f.Seen
}

// claudeOnboarded is whether Claude has been opened on this computer already: the first
// time, it asks for a text style and a sign-in before anything else.
func claudeOnboarded(claudeJSON string) bool {
	var f struct {
		Done bool `json:"hasCompletedOnboarding"`
	}
	data, err := os.ReadFile(claudeJSON)
	return err == nil && json.Unmarshal(data, &f) == nil && f.Done
}

// guidedRemote offers remote access at the end of the guided setup, for the default
// space, under this computer's name, and does what it needs with the person there.
func guidedRemote(a *asker, cfgDir, lang string, out, errOut io.Writer) {
	fmt.Fprintf(out, "\n%s\n", gmsg(lang, "remote.q"))
	answer := strings.ToLower(a.ask(gmsg(lang, "remote.ask"), msg(lang, "yes")))
	if !strings.HasPrefix(answer, "y") && !strings.HasPrefix(answer, "s") {
		fmt.Fprintf(out, "%s\n", gmsg(lang, "remote.later"))
		return
	}
	c, err := config.Load(cfgDir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	sys, err := remoteSystem()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	set, err := remote.LoadSettings(c, config.ComputerName(cfgDir))
	if err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	claude, err := sys.FindClaude()
	if err != nil {
		fmt.Fprintf(errOut, "%s\n", gmsg(lang, "remote.noclaude"))
		return
	}
	services := remote.Services(c, set)
	if len(services) == 0 {
		fmt.Fprintf(errOut, "%s\n", gmsg(lang, "remote.later"))
		return
	}
	first := services[0]
	if err := os.MkdirAll(first.Folder, 0o700); err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	for _, svc := range services {
		if sys.FolderTrusted(svc.Folder) {
			continue
		}
		fmt.Fprintf(out, "\n%s\n", gmsg(lang, "remote.trust", svc.Folder))
		if !claudeOnboarded(sys.ClaudeJSON) {
			fmt.Fprintf(out, "%s\n", gmsg(lang, "remote.firstrun"))
		}
		if !acceptOnce(claude, svc.Folder, nil, func() bool { return sys.FolderTrusted(svc.Folder) }) {
			fmt.Fprintf(errOut, "%s\n", gmsg(lang, "remote.notanswered"))
			return
		}
		fmt.Fprintf(out, "%s\n", gmsg(lang, "remote.trusted"))
	}
	if !remoteDialogSeen(sys.ClaudeJSON) {
		fmt.Fprintf(out, "\n%s\n", gmsg(lang, "remote.enable"))
		args := []string{"remote-control", "--name", first.Name, "--permission-mode", set.PermissionMode}
		if !acceptOnce(claude, first.Folder, args, func() bool { return remoteDialogSeen(sys.ClaudeJSON) }) {
			fmt.Fprintf(errOut, "%s\n", gmsg(lang, "remote.notanswered"))
			return
		}
		fmt.Fprintf(out, "%s\n", gmsg(lang, "remote.enabled"))
	}
	fmt.Fprintln(out)
	if err := remoteInstall(c, set, sys, out); err != nil {
		fmt.Fprintln(errOut, err)
	}
}

// acceptOnce runs claude with args in folder, on this terminal, until answered says
// the person answered what it asks (then closes it), they close it, or acceptLimit
// passes. Ctrl+C reaches claude, not this program. It reports whether answered.
func acceptOnce(claude, folder string, args []string, answered func() bool) bool {
	cmd := exec.Command(claude, args...)
	cmd.Dir = folder
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)
	if err := cmd.Start(); err != nil {
		return false
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	deadline := time.After(acceptLimit)
	tick := time.NewTicker(acceptPoll)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return answered()
		case <-deadline:
			stop(cmd, done)
			return answered()
		case <-tick.C:
			if answered() {
				time.Sleep(acceptGrace)
				stop(cmd, done)
				return true
			}
		}
	}
}

// stop closes claude: asked first (it puts the terminal back as it was), killed if it
// does not go within a few seconds.
func stop(cmd *exec.Cmd, done chan struct{}) {
	_ = interrupt(cmd.Process)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}
