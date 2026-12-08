package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/remote"
)

// cmdComputer answers `computer` (this computer's name for augmented brain, and its role
// in the shared notes), `computer name NAME` (give it one, in machine.toml) and
// `computer primary` (make it the primary computer of the shared notes).
func cmdComputer(args []string, out, errOut io.Writer) int {
	if len(args) == 1 && args[0] == "primary" {
		return computerPrimary(out, errOut)
	}
	if len(args) != 0 && (len(args) != 2 || args[0] != "name") {
		fmt.Fprintln(errOut, i18n.T(userLanguage(), "usage.computer"))
		return 2
	}
	c, ok := loadConfig(errOut)
	if !ok {
		return 1
	}
	l := c.Language
	m, err := config.LoadMachine(c.Dir)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if len(args) == 0 {
		if m.Name != "" {
			fmt.Fprintln(out, i18n.T(l, "computer.show", m.Name))
		} else {
			host, _ := os.Hostname()
			fmt.Fprintln(out, i18n.T(l, "computer.system", strings.TrimSpace(host), config.SuggestMachineName(host)))
		}
		if backup.SharedBackup(c.Dir) != "" {
			fmt.Fprintln(out, roleLine(c))
		}
		return 0
	}
	name := strings.TrimSpace(args[1])
	if !config.ValidMachineName(name) {
		fmt.Fprintln(errOut, i18n.T(l, "computer.bad", name, config.SuggestMachineName(name)))
		return 1
	}
	if name == m.Name {
		fmt.Fprintln(out, i18n.T(l, "computer.show", name))
		return 0
	}
	if err := config.SaveMachine(c.Dir, config.Machine{Name: name}); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	fmt.Fprintln(out, i18n.T(l, "computer.saved", name))
	// Remote access already set up keeps its services under the old name until it is
	// installed again; a name_prefix of remote.toml still wins over this name.
	if set, err := remote.LoadSettings(c, name); err == nil && set.Enabled {
		fmt.Fprintln(out, i18n.T(l, "computer.remote"))
	}
	return 0
}

// roleLine says what this computer may change in the shared notes.
func roleLine(c *config.Config) string {
	l := c.Language
	role, p, err := c.SharedRole()
	switch {
	case err != nil:
		return i18n.T(l, "computer.role.unreadable", err)
	case role == config.IsPrimary:
		return i18n.T(l, "computer.role.primary")
	case role == config.IsSecondary:
		return i18n.T(l, "computer.role.secondary", primaryName(l, p))
	}
	return i18n.T(l, "computer.role.none")
}

// primaryName is the primary computer's name as the person knows it.
func primaryName(l string, p config.Primary) string {
	if p.Name != "" {
		return p.Name
	}
	return i18n.T(l, "computer.role.unnamed")
}

// computerPrimary makes this computer the primary one of the shared notes
// (backup.MakePrimary).
func computerPrimary(out, errOut io.Writer) int {
	c, ok := loadConfig(errOut)
	if !ok {
		return 1
	}
	l := c.Language
	host := config.ComputerName(c.Dir)
	before, already, err := backup.MakePrimary(c, host)
	var pull *backup.PullError
	var push *backup.PushError
	switch {
	case errors.Is(err, backup.ErrNoSharedRepo):
		fmt.Fprintln(errOut, i18n.T(l, "computer.primary.noshared"))
		return 1
	case errors.As(err, &pull):
		fmt.Fprintln(errOut, i18n.T(l, "computer.primary.nopull", pull.Err))
		return 1
	case errors.As(err, &push):
		fmt.Fprintln(errOut, i18n.T(l, "computer.primary.nopush", push.Err))
		return 1
	case err != nil:
		fmt.Fprintln(errOut, err)
		return 1
	case already:
		fmt.Fprintln(out, i18n.T(l, "computer.primary.already"))
	case before.ID != "":
		fmt.Fprintln(out, i18n.T(l, "computer.primary.taken", host, primaryName(l, before)))
	default:
		fmt.Fprintln(out, i18n.T(l, "computer.primary.saved", host))
	}
	return 0
}
