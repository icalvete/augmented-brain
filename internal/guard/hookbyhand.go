package guard

import (
	"regexp"
	"strings"

	"github.com/icalvete/augmented-brain/internal/i18n"
)

// The hook that runs after a tool is where the user's answer to an MCP server's
// question comes in: Claude Code hands it what the user chose in AskUserQuestion, and a
// yes there opens the call the server asked about (hook.ToolDone). An assistant that
// ran that hook itself could hand it a yes nobody gave. So a command that runs it is
// denied: it is Claude Code's to run.
//
// Like the panel's, it is a speed bump for a well-meaning assistant, not a wall: a
// script can still do what the user's account can.

// hookRun is augmented-brain run with that hook, after quotes and backslashes are gone.
var hookRun = regexp.MustCompile(`(?i)augmented-brain(\.exe)?\s+hook\s+post-tool-use`)

// hookByHand reports whether a command line runs the hook that takes the user's answers.
func hookByHand(line string) bool {
	if !strings.Contains(line, "post-tool-use") {
		return false
	}
	return hookRun.MatchString(strings.NewReplacer(`"`, "", "'", "", `\`, "").Replace(line))
}

// hookByHandDeny is the answer to such a command.
func (p Policy) hookByHandDeny() Decision {
	return Decision{Deny, i18n.T(p.Lang, "guard.hookbyhand")}
}
