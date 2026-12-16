package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// DispatchFile, in the configuration folder, holds how the dispatch works on this
// computer: how often it looks at mail and Jira, between which hours, with which model
// and in which channels (`augmented-brain dispatch`). A file of its own, not a setting
// of config.toml, for the same reason as GuardFile: earlier programs refuse an unknown
// setting of config.toml. A missing file means the defaults.
const DispatchFile = "dispatch.toml"

// The defaults of dispatch.toml.
const (
	DispatchEvery = 15      // minutes
	DispatchFrom  = 8       // the hour the passes start
	DispatchTo    = 20      // the hour they end
	DispatchModel = "haiku" // the cheapest: a pass reads and sorts, nothing more
)

// DispatchChannels are the channels a pass can read, all of them by default.
var DispatchChannels = []string{"gmail", "jira"}

// Dispatch is the content of dispatch.toml. Read it with LoadDispatch, which fills in
// the defaults.
type Dispatch struct {
	// Every is how many minutes pass between two passes: 5 at least, 720 at most.
	Every int `toml:"every"`
	// From and To are the hours, 0 to 24, between which the timer's passes run; the
	// same hour twice means all day.
	From int `toml:"from"`
	To   int `toml:"to"`
	// Model is the model that sorts: "haiku", "sonnet", "opus" or a full name.
	Model string `toml:"model"`
	// Channels are the channels read: "gmail", "jira".
	Channels []string `toml:"channels"`
}

// LoadDispatch reads dispatch.toml in the configuration folder, with the defaults for
// what it leaves out. A missing file is the defaults; a file that cannot be read, or a
// value out of range, is an error: a timer must not run on a setting misread.
func LoadDispatch(cfgDir string) (Dispatch, error) {
	d := Dispatch{Every: DispatchEvery, From: DispatchFrom, To: DispatchTo, Model: DispatchModel, Channels: slices.Clone(DispatchChannels)}
	path := filepath.Join(cfgDir, DispatchFile)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return d, nil
	}
	if _, err := toml.DecodeFile(path, &d); err != nil {
		return Dispatch{}, fmt.Errorf("%s: %w", path, err)
	}
	d.Model = strings.TrimSpace(d.Model)
	if d.Model == "" {
		d.Model = DispatchModel
	}
	bad := func(what string, v any) (Dispatch, error) {
		return Dispatch{}, fmt.Errorf("%s: %s = %v", path, what, v)
	}
	switch {
	case d.Every < 5 || d.Every > 720:
		return bad("every", d.Every)
	case d.From < 0 || d.From > 24:
		return bad("from", d.From)
	case d.To < 0 || d.To > 24:
		return bad("to", d.To)
	case strings.ContainsAny(d.Model, " \t\n\"'"):
		return bad("model", d.Model)
	}
	var channels []string
	for _, ch := range d.Channels {
		ch = strings.ToLower(strings.TrimSpace(ch))
		if !slices.Contains(DispatchChannels, ch) {
			return bad("channels", ch)
		}
		if !slices.Contains(channels, ch) {
			channels = append(channels, ch)
		}
	}
	d.Channels = channels
	return d, nil
}

// Open says whether hour (0 to 23) is one in which the timer's passes run. From 22 to
// 6 goes over midnight.
func (d Dispatch) Open(hour int) bool {
	switch {
	case d.From == d.To:
		return true
	case d.From < d.To:
		return hour >= d.From && hour < d.To
	}
	return hour >= d.From || hour < d.To
}

// SaveDispatch writes dispatch.toml (0600, replacing the file in one step).
func SaveDispatch(cfgDir string, d Dispatch) error {
	var b strings.Builder
	b.WriteString("# How the dispatch works on this computer (augmented-brain dispatch).\n")
	b.WriteString("# After changing every, run `augmented-brain dispatch on` again.\n")
	b.WriteString("# every: minutes between two passes (5 to 720).\n")
	fmt.Fprintf(&b, "every = %d\n", d.Every)
	b.WriteString("# from, to: the hours (0 to 24) between which the passes run; the same hour twice, all day.\n")
	fmt.Fprintf(&b, "from = %d\nto = %d\n", d.From, d.To)
	b.WriteString("# model: the model that sorts what came in (haiku, sonnet, opus or a full name).\n")
	fmt.Fprintf(&b, "model = %q\n", d.Model)
	b.WriteString("# channels: what it reads, through your claude.ai connectors: \"gmail\", \"jira\".\n")
	quoted := make([]string, len(d.Channels))
	for i, ch := range d.Channels {
		quoted[i] = fmt.Sprintf("%q", ch)
	}
	fmt.Fprintf(&b, "channels = [%s]\n", strings.Join(quoted, ", "))
	return paths.WriteAtomic(filepath.Join(cfgDir, DispatchFile), []byte(b.String()), 0o600)
}
