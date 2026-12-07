package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// MachineFile, in the configuration folder, holds this computer's name for augmented
// brain: the one its backups and its remote sessions are known by. The system's name is
// not enough: two computers may share it (the same machine with Linux and Windows, two
// laptops both called "laptop"), and then their backups and their sessions would take
// the same names. A file of its own, not a setting of config.toml, for the same reason
// as GuardFile, and never in a backup: it belongs to this computer. A missing file means
// the system's name, as before the file existed.
const MachineFile = "machine.toml"

// Machine is the content of machine.toml.
type Machine struct {
	// Name is this computer's name: lowercase letters, digits and dashes (ValidMachineName).
	// Empty: the system's name.
	Name string `toml:"name"`
}

var machineName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,28}[a-z0-9])?$`)

// ValidMachineName reports whether name may be a computer's name: 1 to 30 lowercase
// letters, digits and dashes, not starting or ending with a dash. It goes into the
// name of a GitHub repository and of a remote session as it is.
func ValidMachineName(name string) bool { return machineName.MatchString(name) }

// LoadMachine reads machine.toml in the configuration folder. A missing file is an empty
// Machine; a file that cannot be read, or a name that is not valid, is an error.
func LoadMachine(cfgDir string) (Machine, error) {
	var m Machine
	path := filepath.Join(cfgDir, MachineFile)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if _, err := toml.DecodeFile(path, &m); err != nil {
		return Machine{}, fmt.Errorf("%s: %w", path, err)
	}
	m.Name = strings.TrimSpace(m.Name)
	if m.Name != "" && !ValidMachineName(m.Name) {
		return Machine{}, fmt.Errorf("%s: the name %q holds more than lowercase letters, digits and dashes (30 at most)", path, m.Name)
	}
	return m, nil
}

// SaveMachine writes machine.toml (0600, replacing the file in one step). The name must
// be valid.
func SaveMachine(cfgDir string, m Machine) error {
	name := strings.TrimSpace(m.Name)
	if !ValidMachineName(name) {
		return fmt.Errorf("the name %q holds more than lowercase letters, digits and dashes (30 at most)", name)
	}
	var b strings.Builder
	b.WriteString("# This computer's name for augmented brain: its backups and its remote sessions\n")
	b.WriteString("# are known by it. `augmented-brain computer name <name>` writes this file.\n")
	b.WriteString("name = " + fmt.Sprintf("%q", name) + "\n")
	return paths.WriteAtomic(filepath.Join(cfgDir, MachineFile), []byte(b.String()), 0o600)
}

// MachineName is the name machine.toml gives this computer, or "" when it gives none or
// cannot be read.
func MachineName(cfgDir string) string {
	if cfgDir == "" {
		return ""
	}
	m, err := LoadMachine(cfgDir)
	if err != nil {
		return ""
	}
	return m.Name
}

// ComputerName is this computer's name for augmented brain: machine.toml's, or else the
// system's (os.Hostname, as it is), or "" when neither says.
func ComputerName(cfgDir string) string {
	if n := MachineName(cfgDir); n != "" {
		return n
	}
	h, _ := os.Hostname()
	return strings.TrimSpace(h)
}

// SuggestMachineName turns the system's name into a valid computer's name: lowercase,
// without its domain ("Lucia-PC.local" is "lucia-pc"), any other character a dash.
// "computer" when nothing is left.
func SuggestMachineName(host string) string {
	host, _, _ = strings.Cut(strings.TrimSpace(host), ".")
	var b strings.Builder
	for _, r := range strings.ToLower(host) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	if len(out) > 30 {
		out = strings.Trim(out[:30], "-")
	}
	if out == "" {
		return "computer"
	}
	return out
}
