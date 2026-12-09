package backup

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// Foreign is a change to the profile or to the rules for every space that reached the
// primary computer from another one: a program from before the primary computer (or a
// Claude session started before the update) does not know it should only propose.
// Nothing undoes it: the primary computer says so, and the person keeps it or undoes it.
type Foreign struct {
	Rev     string    // the commit
	Machine string    // the computer its message names, "" for a commit made by hand
	Time    time.Time // when it was made
	Profile bool      // it changed the profile
	Rules   []string  // the rules it changed, as their ids
}

// foreignSeenFile, in the shared repository's .git, holds the last commit the session
// start has told about, so each change is told once.
const foreignSeenFile = "augmented-brain-foreign-seen"

// ForeignChanges lists, newest first, the changes to the profile and to the rules for
// every space made on another computer since this one became the primary. Only on the
// primary computer; elsewhere, or with no shared notes, nothing. since, when not zero,
// leaves out older ones.
func ForeignChanges(c *config.Config, since time.Time) ([]Foreign, error) {
	role, p, err := c.SharedRole()
	if err != nil || role != config.IsPrimary {
		return nil, err
	}
	dir := c.SharedDir()
	meta := MetaDir + "/"
	start, err := git(dir, "log", "-1", "--format=%H", "--", meta+config.PrimaryFile)
	if err != nil || strings.TrimSpace(start) == "" {
		return nil, err
	}
	out, err := git(dir, "log", "--no-merges", "--name-only", "--format=%x1e%H%x09%ct%x09%s",
		strings.TrimSpace(start)+"..HEAD", "--", meta+"profile.md", "rules")
	if err != nil {
		return nil, err
	}
	// Made here: under the name the primary has now, or had when it became the primary.
	here := map[string]bool{p.Name: true, config.ComputerName(c.Dir): true}
	var list []Foreign
	for _, rec := range strings.Split(out, "\x1e") {
		lines := strings.Split(strings.TrimSpace(rec), "\n")
		f := strings.SplitN(lines[0], "\t", 3)
		if len(f) != 3 {
			continue
		}
		sec, _ := strconv.ParseInt(f[1], 10, 64)
		ch := Foreign{Rev: f[0], Time: time.Unix(sec, 0)}
		if rest, ok := strings.CutPrefix(f[2], "backup "); ok {
			if w := strings.Fields(rest); len(w) > 0 {
				ch.Machine = w[0]
			}
		}
		if ch.Machine != "" && here[ch.Machine] {
			continue
		}
		if !since.IsZero() && ch.Time.Before(since) {
			continue
		}
		for _, name := range lines[1:] {
			name = strings.TrimSpace(name)
			switch {
			case name == meta+"profile.md":
				ch.Profile = true
			case strings.HasPrefix(name, "rules/") && strings.HasSuffix(name, ".md"):
				ch.Rules = append(ch.Rules, strings.TrimSuffix(filepath.Base(name), ".md"))
			}
		}
		if ch.Profile || len(ch.Rules) > 0 {
			list = append(list, ch)
		}
	}
	return list, nil
}

// NewForeignChanges are the ForeignChanges not told yet: those after the last one
// MarkForeignTold was given.
func NewForeignChanges(c *config.Config) ([]Foreign, error) {
	list, err := ForeignChanges(c, time.Time{})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	seen, _ := os.ReadFile(filepath.Join(c.SharedDir(), ".git", foreignSeenFile))
	last := strings.TrimSpace(string(seen))
	for i, ch := range list {
		if ch.Rev == last {
			return list[:i], nil
		}
	}
	return list, nil
}

// MarkForeignTold remembers that the changes up to rev have been told.
func MarkForeignTold(c *config.Config, rev string) error {
	return paths.WriteAtomic(filepath.Join(c.SharedDir(), ".git", foreignSeenFile), []byte(rev+"\n"), 0o600)
}
