package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// SharedFile, in the configuration folder, holds where what every space shares (the
// shared notes, the profile and the names of the secrets) is kept in step with the
// person's other computers: a private git repository of its own. A file of its own, not
// a setting of config.toml, for the same reason as GuardFile: earlier programs refuse
// an unknown setting of config.toml. A missing file means they stay on this computer,
// and travel only inside the default space's backup.
const SharedFile = "shared.toml"

// Shared is the content of shared.toml.
type Shared struct {
	// Backup is the address of the private git repository of the shared notes. Empty:
	// they are not kept in step with any other computer.
	Backup string `toml:"backup"`
}

// LoadShared reads shared.toml in the configuration folder. A missing file is an empty
// Shared; a file that cannot be read is an error.
func LoadShared(cfgDir string) (Shared, error) {
	var s Shared
	path := filepath.Join(cfgDir, SharedFile)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if _, err := toml.DecodeFile(path, &s); err != nil {
		return Shared{}, fmt.Errorf("%s: %w", path, err)
	}
	s.Backup = strings.TrimSpace(s.Backup)
	return s, nil
}

// SaveShared writes shared.toml (0600, replacing the file in one step).
func SaveShared(cfgDir string, s Shared) error {
	var b strings.Builder
	b.WriteString("# Where your shared notes, your profile and the names of your secrets are kept in step\n")
	b.WriteString("# with your other computers: a private git repository of their own.\n")
	b.WriteString("# `augmented-brain backup setup --shared <address>` writes this file.\n")
	b.WriteString("backup = " + fmt.Sprintf("%q", strings.TrimSpace(s.Backup)) + "\n")
	return paths.WriteAtomic(filepath.Join(cfgDir, SharedFile), []byte(b.String()), 0o600)
}
