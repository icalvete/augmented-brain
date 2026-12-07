package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/remote"
)

// cmdComputer answers `computer` (this computer's name for augmented brain) and
// `computer name NAME` (give it one, in machine.toml).
func cmdComputer(args []string, out, errOut io.Writer) int {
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
			return 0
		}
		host, _ := os.Hostname()
		fmt.Fprintln(out, i18n.T(l, "computer.system", strings.TrimSpace(host), config.SuggestMachineName(host)))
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
