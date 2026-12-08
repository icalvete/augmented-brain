package backup

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/memory"
)

// On a computer that is not the primary one, the tools never change the profile or a
// rule for every space: they leave a proposal. A change made by hand (or by an earlier
// program) is caught here, before the commit of the shared notes: it becomes a proposal
// too, and what the repository holds comes back. Nothing is lost: the change is in the
// proposal, which the primary computer shows.

// holdBack turns, on a secondary computer, what changed here in the profile and in the
// rules for every space into proposals, and puts back what the repository holds. It
// answers whether the profile must stay out of the repository. The caller holds the
// notes lock.
func holdBack(c *config.Config, dir string, now time.Time) (keepProfile bool, err error) {
	role, primary, rerr := c.SharedRole()
	if rerr == nil && role != config.IsSecondary {
		return false, nil
	}
	var held *brain.ProposedError
	propose := func(p brain.Proposal) error {
		if err := brain.Propose(c.Dir, now, p, primary.Name); !errors.As(err, &held) {
			return err
		}
		return nil
	}
	if err := holdBackProfile(c.Dir, dir, propose); err != nil {
		return true, err
	}
	return true, holdBackRules(c, dir, propose)
}

// holdBackProfile proposes the profile of this computer when it changed here since it
// was last copied either way; the sync then writes the repository's back over it.
func holdBackProfile(cfgDir, dir string, propose func(brain.Proposal) error) error {
	data, err := os.ReadFile(filepath.Join(cfgDir, brain.ProfileFile))
	if err != nil || blank(cfgDir, brain.ProfileFile) {
		return nil
	}
	sums := readSums(dir)
	if sums[brain.ProfileFile] == sum(data) {
		return nil
	}
	after, err := brain.ParseProfile(data)
	if err != nil {
		// Not a profile the program can read: the sync is about to write the
		// repository's over it, so its whole text goes in the proposal, to lose nothing.
		after = brain.ProfileInput{About: string(data)}
	}
	var before brain.ProfileInput
	if old, err := os.ReadFile(filepath.Join(dir, MetaDir, brain.ProfileFile)); err == nil {
		before, _ = brain.ParseProfile(old)
	}
	if before != after {
		if err := propose(brain.Proposal{Kind: brain.ProposeProfile, Profile: &brain.ProfileChange{Before: before, After: after}}); err != nil {
			return err
		}
	}
	// Proposed once: with nothing in the repository to write back, it must not be
	// proposed again at every sync.
	sums[brain.ProfileFile] = sum(data)
	return writeSums(dir, sums)
}

// holdBackRules proposes each rule for every space added, changed or deleted here since
// the last commit, and puts back what the last commit holds.
func holdBackRules(c *config.Config, dir string, propose func(brain.Proposal) error) error {
	folder := memory.Types["rule"].Folder
	out, err := git(dir, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--", folder)
	if err != nil {
		return err
	}
	host := config.ComputerName(c.Dir)
	entries := strings.Split(out, "\x00")
	for i := 0; i < len(entries); i++ {
		entry := entries[i]
		if len(entry) < 4 {
			continue
		}
		code, rel := entry[:2], entry[3:]
		if strings.ContainsAny(code, "RC") {
			i++ // the path it came from follows: a staged rename, never made by the program
			continue
		}
		if path.Ext(rel) != ".md" {
			continue
		}
		file := filepath.Join(dir, filepath.FromSlash(rel))
		id := strings.TrimSuffix(path.Base(rel), ".md")
		switch {
		case strings.Contains(code, "D"):
			if err := propose(brain.Proposal{Kind: brain.ProposeRuleRetire, Rule: &brain.RuleChange{ID: id,
				Reason: i18n.T(c.Language, "holdback.deleted", host)}}); err != nil {
				return err
			}
		default:
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			n, err := memory.Parse(rel, data)
			if err != nil || n.Header.Type != "rule" {
				continue // not a rule the program can read: left to the scan
			}
			p := brain.Proposal{Kind: brain.ProposeRuleUpdate, Rule: &brain.RuleChange{ID: n.Header.ID, Title: n.Header.Title, Summary: n.Header.Summary, Body: n.Body}}
			if code == "??" || strings.Contains(code, "A") {
				p.Kind, p.Rule.ID = brain.ProposeRuleNew, ""
			}
			if err := propose(p); err != nil {
				return err
			}
		}
		if code == "??" || strings.Contains(code, "A") {
			if _, err := git(dir, "rm", "-q", "--cached", "--ignore-unmatch", "--", rel); err != nil {
				return err
			}
			if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			continue
		}
		if _, err := git(dir, "checkout", "-q", "HEAD", "--", rel); err != nil {
			return err
		}
	}
	return nil
}
