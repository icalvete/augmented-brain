package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/filelock"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// MachineFile, in the configuration folder, holds this computer's name for augmented
// brain: the one its backups and its remote sessions are known by. The system's name is
// not enough: two computers may share it (the same machine with Linux and Windows, two
// laptops both called "laptop"), and then their backups and their sessions would take
// the same names. A file of its own, not a setting of config.toml, for the same reason
// as GuardFile, and never in a backup: it belongs to this computer. A missing file means
// the system's name, as before the file existed.
//
// It also holds this computer's id: a random value made the first time it is asked for
// (MachineID). A name is chosen by a person and may repeat; the id tells two computers
// apart when it matters which one is which, as for the one that keeps the shared notes'
// profile and rules.
const MachineFile = "machine.toml"

// machineLock, in the configuration folder, is held while machine.toml is read and
// written again, so two processes that make the id at once end with the same one.
const machineLock = "machine.lock"

// Machine is the content of machine.toml.
type Machine struct {
	// Name is this computer's name: lowercase letters, digits and dashes (ValidMachineName).
	// Empty: the system's name.
	Name string `toml:"name"`
	// ID is this computer's id: 32 lowercase hexadecimal digits (ValidMachineID). Empty:
	// none made yet; MachineID makes it.
	ID string `toml:"id"`
}

var machineID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ValidMachineID reports whether id may be a computer's id: 32 lowercase hexadecimal
// digits.
func ValidMachineID(id string) bool { return machineID.MatchString(id) }

var machineName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,28}[a-z0-9])?$`)

// ValidMachineName reports whether name may be a computer's name: 1 to 30 lowercase
// letters, digits and dashes, not starting or ending with a dash. It goes into the
// name of a GitHub repository and of a remote session as it is.
func ValidMachineName(name string) bool { return machineName.MatchString(name) }

// LoadMachine reads machine.toml in the configuration folder. A missing file is an empty
// Machine; a file that cannot be read, or a name or an id that is not valid, is an error.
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
	m.ID = strings.TrimSpace(m.ID)
	if m.ID != "" && !ValidMachineID(m.ID) {
		return Machine{}, fmt.Errorf("%s: the id %q is not 32 lowercase hexadecimal digits; remove the line and a new one is made", path, m.ID)
	}
	return m, nil
}

// SaveMachine writes machine.toml (0600, replacing the file in one step). The name must
// be valid. An empty ID keeps the id the file already holds: a computer's id never
// changes once made.
func SaveMachine(cfgDir string, m Machine) error {
	name := strings.TrimSpace(m.Name)
	if !ValidMachineName(name) {
		return fmt.Errorf("the name %q holds more than lowercase letters, digits and dashes (30 at most)", name)
	}
	unlock, err := filelock.Lock(filepath.Join(cfgDir, machineLock))
	if err != nil {
		return err
	}
	defer unlock()
	m.Name = name
	if m.ID == "" {
		old, err := LoadMachine(cfgDir)
		if err != nil {
			return err
		}
		m.ID = old.ID
	}
	return writeMachine(cfgDir, m)
}

// writeMachine writes m to machine.toml as it is; the caller holds machineLock.
func writeMachine(cfgDir string, m Machine) error {
	var b strings.Builder
	b.WriteString("# This computer's name for augmented brain: its backups and its remote sessions\n")
	b.WriteString("# are known by it. `augmented-brain computer name <name>` writes this file.\n")
	if m.Name != "" {
		b.WriteString("name = " + fmt.Sprintf("%q", m.Name) + "\n")
	}
	if m.ID != "" {
		b.WriteString("# This computer's id, made by augmented brain the first time it was needed.\n")
		b.WriteString("# It tells this computer from the others, whatever their names: do not change it.\n")
		b.WriteString("id = " + fmt.Sprintf("%q", m.ID) + "\n")
	}
	return paths.WriteAtomic(filepath.Join(cfgDir, MachineFile), []byte(b.String()), 0o600)
}

// MachineID is this computer's id, made and saved in machine.toml the first time it is
// asked for. It fails only when machine.toml cannot be read (a name or an id written by
// hand that is not valid) or written.
func MachineID(cfgDir string) (string, error) {
	if m, err := LoadMachine(cfgDir); err != nil || m.ID != "" {
		return m.ID, err
	}
	unlock, err := filelock.Lock(filepath.Join(cfgDir, machineLock))
	if err != nil {
		return "", err
	}
	defer unlock()
	m, err := LoadMachine(cfgDir) // another process may have made it meanwhile
	if err != nil || m.ID != "" {
		return m.ID, err
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	m.ID = hex.EncodeToString(raw[:])
	if err := writeMachine(cfgDir, m); err != nil {
		return "", err
	}
	return m.ID, nil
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
