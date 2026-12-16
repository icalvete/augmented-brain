package hook

import (
	"bytes"
	"strings"
	"testing"
)

// lockedKeychain makes the keychain read as locked for one test.
func lockedKeychain(t *testing.T) {
	t.Helper()
	old := KeychainLocked
	KeychainLocked = func(lang string) string { return "KEYCHAIN LOCKED (" + lang + ")" }
	t.Cleanup(func() { KeychainLocked = old })
}

// A keychain found locked while a session runs is told before every answer: to the
// assistant, and to the user in Claude Code's own message, in their language. Open, it
// says nothing.
func TestUserPromptSubmitKeychainLocked(t *testing.T) {
	cfgDir, work := setupSpace(t)
	in := map[string]any{"cwd": work, "session_id": "s1", "prompt": "hello"}
	submit := func(in *bytes.Reader, out *bytes.Buffer) error { return UserPromptSubmit(in, out, cfgDir) }
	if o := runAll(t, submit, in); o != nil {
		t.Fatalf("an open keychain said something: %v", o)
	}
	lockedKeychain(t)
	for i := range 2 {
		o := runAll(t, submit, in)
		if o == nil {
			t.Fatalf("answer %d: nothing said of a locked keychain", i+1)
		}
		ctx, _ := o["hookSpecificOutput"].(map[string]any)["additionalContext"].(string)
		if !strings.Contains(ctx, "KEYCHAIN LOCKED") {
			t.Errorf("answer %d: the assistant did not hear it: %q", i+1, ctx)
		}
		if msg, _ := o["systemMessage"].(string); !strings.Contains(msg, "augmented-brain keychain") {
			t.Errorf("answer %d: the user did not hear it: %q", i+1, msg)
		}
	}
}

// After a shell command that reads the keychain, a locked keychain is told; after any
// other command, or with it open, nothing is said.
func TestToolDoneKeychainAfterSecretRead(t *testing.T) {
	cfgDir, work := setupSpace(t)
	bash := func(command string) map[string]any {
		return map[string]any{"cwd": work, "session_id": "s1", "tool_name": "Bash", "tool_input": map[string]any{"command": command}}
	}
	read := `gh auth status --hostname x $(secret-tool lookup service gh name x)`
	if h := run(t, toolDone(cfgDir), bash(read)); h != nil {
		t.Fatalf("an open keychain said something: %v", h)
	}
	lockedKeychain(t)
	h := run(t, toolDone(cfgDir), bash(read))
	if h == nil || !strings.Contains(h["additionalContext"].(string), "KEYCHAIN LOCKED") || h["hookEventName"] != "PostToolUse" {
		t.Fatalf("got %v", h)
	}
	if h := run(t, toolDone(cfgDir), bash("ls -la")); h != nil {
		t.Errorf("a command that reads no secret got %v", h)
	}
	mac := bash("security find-generic-password -s svc -a name -w")
	if h := run(t, toolDone(cfgDir), mac); h == nil {
		t.Error("macOS's security read nothing")
	}
}
