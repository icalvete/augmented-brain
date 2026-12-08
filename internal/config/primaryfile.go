package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/format"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// PrimaryFile, in the program's folder of the shared notes (format.MetaDir), says which
// of the person's computers is the primary one: the only one that changes the profile
// and the rules for every space. It travels with the shared notes, so every computer
// reads the same; a computer's own configuration could not say it without two of them
// claiming it. A missing file means no primary: every computer changes everything, as
// before the file existed. An earlier program never reads it (the notes' loader skips
// hidden folders), and does not stop on it.
const PrimaryFile = "primary.toml"

// Primary is the content of PrimaryFile.
type Primary struct {
	// ID is the primary computer's id (Machine.ID).
	ID string `toml:"id"`
	// Name is its name when it became the primary, to tell the person which one it is.
	Name string `toml:"name"`
}

// Role is what this computer may change in the shared notes.
type Role int

const (
	// NoPrimary: no computer is the primary; this one changes everything.
	NoPrimary Role = iota
	// IsPrimary: this computer is the primary one.
	IsPrimary
	// IsSecondary: another computer is the primary; this one does not change the
	// profile or the rules for every space.
	IsSecondary
)

// primaryPath is PrimaryFile in the shared notes' folder sharedDir.
func primaryPath(sharedDir string) string {
	return filepath.Join(sharedDir, format.MetaDir, PrimaryFile)
}

// LoadPrimary reads PrimaryFile in the shared notes' folder sharedDir. A missing file is
// an empty Primary; a file that cannot be read, or an id that is not valid, is an error.
func LoadPrimary(sharedDir string) (Primary, error) {
	var p Primary
	path := primaryPath(sharedDir)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if _, err := toml.DecodeFile(path, &p); err != nil {
		return Primary{}, fmt.Errorf("%s: %w", path, err)
	}
	p.ID, p.Name = strings.TrimSpace(p.ID), strings.TrimSpace(p.Name)
	if !ValidMachineID(p.ID) {
		return Primary{}, fmt.Errorf("%s: the id %q is not a computer's id", path, p.ID)
	}
	return p, nil
}

// SavePrimary writes PrimaryFile in the shared notes' folder sharedDir (0600, replacing
// the file in one step). It does not commit it: the next sync of the shared notes does.
func SavePrimary(sharedDir string, p Primary) error {
	if !ValidMachineID(p.ID) {
		return fmt.Errorf("the id %q is not a computer's id", p.ID)
	}
	var b strings.Builder
	b.WriteString("# The primary computer: the only one that changes the profile and the rules for\n")
	b.WriteString("# every space. `augmented-brain computer primary`, run on a computer, writes this file.\n")
	b.WriteString("id = " + fmt.Sprintf("%q", p.ID) + "\n")
	if n := strings.TrimSpace(p.Name); n != "" {
		b.WriteString("name = " + fmt.Sprintf("%q", n) + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(primaryPath(sharedDir)), 0o700); err != nil {
		return err
	}
	return paths.WriteAtomic(primaryPath(sharedDir), []byte(b.String()), 0o600)
}

// SharedRole is what this computer may change in the shared notes, and the primary
// computer when there is one. Shared notes no longer kept in step with other computers
// (no shared.toml) have no primary: there is nobody to hold back. A PrimaryFile that
// cannot be read, or this computer's id that cannot be made, is an error, and the role
// is IsSecondary: when in doubt, the profile and the rules for every space are left
// alone.
func (c *Config) SharedRole() (Role, Primary, error) {
	if s, err := LoadShared(c.Dir); err == nil && s.Backup == "" {
		return NoPrimary, Primary{}, nil
	}
	p, err := LoadPrimary(c.SharedDir())
	if err != nil {
		return IsSecondary, Primary{}, err
	}
	if p.ID == "" {
		return NoPrimary, p, nil
	}
	id, err := MachineID(c.Dir)
	if err != nil {
		return IsSecondary, p, err
	}
	if id == p.ID {
		return IsPrimary, p, nil
	}
	return IsSecondary, p, nil
}
