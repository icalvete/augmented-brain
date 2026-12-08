package brain

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/format"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// When one of the person's computers is the primary one (config.PrimaryFile), the others
// do not change the profile or the rules for every space: a change asked for there is
// saved as a proposal, which travels with the shared notes, and the primary computer
// shows it at its next session to apply it or drop it. Lessons, knowledge and the names
// of secrets are not held back: each is a note or a line of its own, and the sync of
// the shared notes joins them.

// ProposalsDir is the folder of the proposals, in the program's folder of the shared
// notes. An earlier program never reads it.
const ProposalsDir = "proposals"

// The kinds of change a proposal holds.
const (
	ProposeRuleNew    = "rule-new"
	ProposeRuleUpdate = "rule-update"
	ProposeRuleRetire = "rule-retire"
	ProposeProfile    = "profile"
)

// Proposal is a change of the profile or of a rule for every space asked for on a
// computer that is not the primary one.
type Proposal struct {
	// ID is the proposal's name: its file without .json. Not in the file.
	ID      string    `json:"-"`
	Kind    string    `json:"kind"`
	From    string    `json:"from"`    // the computer's name
	FromID  string    `json:"from_id"` // the computer's id
	Created time.Time `json:"created"`
	// Rule is the change of a rule: its id (to change or retire one), and what was
	// asked.
	Rule *RuleChange `json:"rule,omitempty"`
	// Profile is the profile before and after the change, as that computer had them:
	// applied, only the parts that changed there change.
	Profile *ProfileChange `json:"profile,omitempty"`
}

// RuleChange is what a proposal asks of a rule for every space.
type RuleChange struct {
	ID         string `json:"id,omitempty"`
	Title      string `json:"title,omitempty"`
	Summary    string `json:"summary,omitempty"`
	Body       string `json:"body,omitempty"`
	Reason     string `json:"reason,omitempty"`
	ReplacedBy string `json:"replaced_by,omitempty"`
}

// ProfileChange is a profile before and after a change.
type ProfileChange struct {
	Before ProfileInput `json:"before"`
	After  ProfileInput `json:"after"`
}

// ProposedError is the answer of a change held back on a computer that is not the
// primary one: it was not made, and was saved as the proposal ID.
type ProposedError struct {
	ID  string
	err *i18n.Error
}

func (e *ProposedError) Error() string { return e.err.Error() }
func (e *ProposedError) Unwrap() error { return e.err }

// proposalsDir is the folder of the proposals for the configuration folder cfgDir.
func proposalsDir(cfgDir string) string {
	return filepath.Join(cfgDir, config.SharedFolder, format.MetaDir, ProposalsDir)
}

// isShared reports whether b writes the shared notes.
func (b *Brain) isShared() bool {
	return b.ConfigDir != "" && paths.Same(b.Space.Memory, filepath.Join(b.ConfigDir, config.SharedFolder))
}

// held reports whether this computer holds back the profile and the rules for every
// space, and the primary computer's name when it is known.
func (b *Brain) held() (bool, string) {
	if b.ConfigDir == "" {
		return false, ""
	}
	role, p, _ := (&config.Config{Dir: b.ConfigDir}).SharedRole()
	return role == config.IsSecondary, p.Name
}

// propose saves p as a proposal for the primary computer, primary, and answers the
// ProposedError that says so.
func (b *Brain) propose(p Proposal, primary string) error {
	return propose(b.ConfigDir, b.Now(), p, primary)
}

// ProposeRule saves a new rule for every space as a proposal for the primary computer,
// as NewRule does on a computer that is not the primary one, for what writes rules
// without a Brain (import). It answers the ProposedError that says so.
func ProposeRule(cfgDir string, now time.Time, title, summary, body, primary string) error {
	return propose(cfgDir, now, Proposal{Kind: ProposeRuleNew, Rule: &RuleChange{Title: title, Summary: summary, Body: body}}, primary)
}

func propose(cfgDir string, now time.Time, p Proposal, primary string) error {
	cfg := &config.Config{Dir: cfgDir}
	p.From = config.ComputerName(cfgDir)
	id, err := config.MachineID(cfgDir)
	if err != nil {
		return err
	}
	p.FromID, p.Created = id, now.UTC().Truncate(time.Second)
	var raw [3]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return err
	}
	from := config.SuggestMachineName(p.From)
	p.ID = p.Created.Format("20060102-150405") + "-" + from + "-" + hex.EncodeToString(raw[:])
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	dir := proposalsDir(cfg.Dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := paths.WriteAtomic(filepath.Join(dir, p.ID+".json"), append(data, '\n'), 0o600); err != nil {
		return err
	}
	var name any = primary
	if primary == "" {
		name = i18n.Word("err.proposed.unnamed")
	}
	key := "err.proposed.rule"
	if p.Kind == ProposeProfile {
		key = "err.proposed.profile"
	}
	return &ProposedError{ID: p.ID, err: i18n.Errorf(key, name, p.ID)}
}

// Proposals lists the proposals waiting in the shared notes of the configuration folder
// cfgDir, oldest first. A file that cannot be read is left out, and named in the error.
func Proposals(cfgDir string) ([]Proposal, error) {
	entries, err := os.ReadDir(proposalsDir(cfgDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Proposal
	var bad []string
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() {
			continue
		}
		p, err := readProposal(cfgDir, id)
		if err != nil {
			bad = append(bad, e.Name())
			continue
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Proposal) int { return strings.Compare(a.ID, b.ID) })
	if len(bad) > 0 {
		return out, fmt.Errorf("proposals that cannot be read, left out: %s", strings.Join(bad, ", "))
	}
	return out, nil
}

var proposalID = func(id string) bool {
	return id != "" && !strings.ContainsAny(id, `/\.`) && len(id) <= 80
}

func readProposal(cfgDir, id string) (Proposal, error) {
	if !proposalID(id) {
		return Proposal{}, i18n.Errorf("err.proposal.missing", id)
	}
	data, err := os.ReadFile(filepath.Join(proposalsDir(cfgDir), id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return Proposal{}, i18n.Errorf("err.proposal.missing", id)
	}
	if err != nil {
		return Proposal{}, err
	}
	var p Proposal
	if err := json.Unmarshal(data, &p); err != nil {
		return Proposal{}, err
	}
	switch p.Kind {
	case ProposeRuleNew, ProposeRuleUpdate, ProposeRuleRetire:
		if p.Rule == nil {
			return Proposal{}, fmt.Errorf("%s: a change of a rule without the rule", id)
		}
	case ProposeProfile:
		if p.Profile == nil {
			return Proposal{}, fmt.Errorf("%s: a change of the profile without the profile", id)
		}
	default:
		return Proposal{}, fmt.Errorf("%s: a kind of change this program does not know (%q): a newer version wrote it", id, p.Kind)
	}
	p.ID = id
	return p, nil
}

// ApplyProposal makes the change of the proposal id, on the primary computer (or with
// none), and takes the proposal out. It answers what was changed: the rule's id, or
// "profile".
func (b *Brain) ApplyProposal(id string) (string, error) {
	if held, primary := b.held(); held {
		return "", i18n.Errorf("err.proposal.notprimary", primary)
	}
	p, err := readProposal(b.ConfigDir, id)
	if err != nil {
		return "", err
	}
	sb, err := b.Shared()
	if err != nil {
		return "", err
	}
	var what string
	switch p.Kind {
	case ProposeRuleNew:
		n, err := sb.NewRule(p.Rule.Title, p.Rule.Summary, p.Rule.Body)
		if err != nil {
			return "", err
		}
		what = n.Header.ID
	case ProposeRuleUpdate:
		n, err := sb.UpdateNote(p.Rule.ID, "rule", p.Rule.Title, p.Rule.Summary, "", p.Rule.Body)
		if err != nil {
			return "", err
		}
		what = n.Header.ID
	case ProposeRuleRetire:
		if _, err := sb.RetireNote(p.Rule.ID, p.Rule.Reason, p.Rule.ReplacedBy); err != nil {
			return "", err
		}
		what = p.Rule.ID
	case ProposeProfile:
		now, err := LoadProfile(b.ConfigDir)
		if err != nil {
			return "", err
		}
		before, after := p.Profile.Before, p.Profile.After
		for _, f := range []struct{ was, will, to *string }{
			{&before.Name, &after.Name, &now.Name},
			{&before.About, &after.About, &now.About},
			{&before.WorkStyle, &after.WorkStyle, &now.WorkStyle},
			{&before.Assistant, &after.Assistant, &now.Assistant},
			{&before.Personality, &after.Personality, &now.Personality},
		} {
			if *f.was != *f.will {
				*f.to = *f.will
			}
		}
		if _, err := b.SaveProfile(now); err != nil {
			return "", err
		}
		what = "profile"
	}
	return what, DropProposal(b.ConfigDir, id)
}

// DropProposal takes the proposal id out without making its change. Its file stays in
// the history of the shared notes' repository.
func DropProposal(cfgDir, id string) error {
	if _, err := readProposal(cfgDir, id); err != nil {
		var e *i18n.Error
		if errors.As(err, &e) {
			return err // missing
		}
		// One that cannot be read can still be dropped.
	}
	err := os.Remove(filepath.Join(proposalsDir(cfgDir), id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return i18n.Errorf("err.proposal.missing", id)
	}
	return err
}
