package mcpserver

import (
	"fmt"
	"strings"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
)

// proposalList is proposal_list's answer: each proposal, with what it changes next to
// what there is now.
func proposalList(b *brain.Brain) (string, error) {
	list, err := brain.Proposals(b.ConfigDir)
	if len(list) == 0 {
		if err != nil {
			return "", err
		}
		return "No proposals: nothing waits for this computer.", nil
	}
	var out strings.Builder
	if role, p, _ := (&config.Config{Dir: b.ConfigDir}).SharedRole(); role == config.IsSecondary {
		name := p.Name
		if name == "" {
			name = "another computer"
		}
		fmt.Fprintf(&out, "This computer is not the primary one (%s is): these are decided there; here they can only be read.\n\n", name)
	}
	var shared *brain.Brain
	if sb, err := b.Shared(); err == nil {
		shared = sb
	}
	profile, _ := brain.LoadProfile(b.ConfigDir)
	for _, p := range list {
		fmt.Fprintf(&out, "## %s\nFrom %s, %s.\n", p.ID, p.From, p.Created.Format("2006-01-02 15:04 UTC"))
		switch p.Kind {
		case brain.ProposeRuleNew:
			fmt.Fprintf(&out, "A new rule for every space: %q.\n", p.Rule.Title)
			if p.Rule.Summary != "" {
				fmt.Fprintf(&out, "Summary: %s\n", p.Rule.Summary)
			}
			fmt.Fprintf(&out, "Body:\n%s\n", quote(p.Rule.Body))
		case brain.ProposeRuleUpdate:
			fmt.Fprintf(&out, "A change of the rule %s.\n", p.Rule.ID)
			if shared != nil {
				if n, ok := shared.Mem.Notes[p.Rule.ID]; ok {
					fmt.Fprintf(&out, "Now (%s):\n%s\n", n.Header.Title, quote(n.Body))
				} else {
					out.WriteString("It is no longer among the rules: applying it fails.\n")
				}
			}
			if p.Rule.Title != "" {
				fmt.Fprintf(&out, "Proposed title: %s\n", p.Rule.Title)
			}
			if p.Rule.Summary != "" {
				fmt.Fprintf(&out, "Proposed summary: %s\n", p.Rule.Summary)
			}
			if strings.TrimSpace(p.Rule.Body) != "" {
				fmt.Fprintf(&out, "Proposed body:\n%s\n", quote(p.Rule.Body))
			}
		case brain.ProposeRuleRetire:
			fmt.Fprintf(&out, "Retire the rule %s: %s.\n", p.Rule.ID, p.Rule.Reason)
			if p.Rule.ReplacedBy != "" {
				fmt.Fprintf(&out, "Replaced by %s.\n", p.Rule.ReplacedBy)
			}
		case brain.ProposeProfile:
			out.WriteString("A change of the profile:\n")
			before, after := p.Profile.Before, p.Profile.After
			for _, f := range []struct{ name, was, will, now string }{
				{"name", before.Name, after.Name, profile.Name},
				{"about", before.About, after.About, profile.About},
				{"work_style", before.WorkStyle, after.WorkStyle, profile.WorkStyle},
				{"assistant_name", before.Assistant, after.Assistant, profile.Assistant},
				{"assistant_personality", before.Personality, after.Personality, profile.Personality},
			} {
				if f.was == f.will {
					continue
				}
				fmt.Fprintf(&out, "- %s, now:\n%s\n  proposed:\n%s\n", f.name, quote(f.now), quote(f.will))
			}
		}
		out.WriteString("\n")
	}
	if err != nil {
		fmt.Fprintf(&out, "Warning: %v\n", err)
	}
	return out.String(), nil
}

// quote indents text as a quotation, "(empty)" when there is none.
func quote(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return "  > (empty)"
	}
	return "  > " + strings.ReplaceAll(text, "\n", "\n  > ")
}
