package secretcopy

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/keyring"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// The passphrase lives in the keychain, so the copy is made without asking; the user
// also keeps it somewhere else (a password manager): with the keychain lost, it is the
// only way into the copy. It is never in the copy itself.
const (
	PassService = "augmented-brain"
	PassName    = "secrets-copy-passphrase"
	passLabel   = "augmented brain: passphrase of the encrypted copy of your secrets"
)

// stateFile, in the configuration folder and never in the backup, remembers when this
// computer last brought the copy up to date, and what it could not copy.
const stateFile = "secrets-copy-state.json"

// The keychain, as variables for tests: the one of the computer running them is not
// theirs.
var (
	readSecret  = keyring.Read
	storeSecret = keyring.Store
	dropSecret  = keyring.Remove
	// keychainNow asks first whether the keychain is open: on a Mac, reading a value
	// from a locked one opens a password window, and the backup runs with nobody there.
	keychainNow = keyring.CheckAsked
)

// State is what this computer knows of the copy.
type State struct {
	Done     time.Time        `json:"done"`                // last time it was brought up to date
	Copied   int              `json:"copied"`              // secrets of the list in the copy then
	NotThere []string         `json:"not_there,omitempty"` // in the list, not in this keychain
	Differ   []string         `json:"differ,omitempty"`    // another computer copied another value
	Seen     map[string]int64 `json:"seen,omitempty"`      // Update's memory of this computer
}

// ErrOff is Refresh's answer when the copy is not on here: no passphrase in the keychain.
var ErrOff = errors.New("the encrypted copy of the secrets is not on")

// Passphrase reads the passphrase from the keychain: ErrOff when it is not there.
func Passphrase() ([]byte, error) {
	p, err := readSecret(PassService, PassName)
	if errors.Is(err, keyring.ErrNotThere) {
		return nil, ErrOff
	}
	return p, err
}

// On keeps passphrase in the keychain, which turns the copy on for this computer.
func On(passphrase []byte) error {
	return storeSecret(PassService, PassName, passLabel, passphrase)
}

// Off takes the passphrase out of the keychain: the copy stops being made here. The
// copy's file stays: it is the user's, and other computers may still use it.
func Off() error { return dropSecret(PassService, PassName) }

// Refresh brings the copy in cfgDir up to date with this keychain: every secret of the
// list it holds. It does nothing (ErrOff) when the copy is not on here, and stops
// without touching the file when the keychain is locked (keyring.IsLocked). A value
// another computer copied and this one has not seen is left as it is (State.Differ),
// unless mine. The backup calls it before each commit, and so does `secrets copy`.
func Refresh(cfgDir string, mine bool, now time.Time) (State, error) {
	if keychainNow() == keyring.KeychainLocked {
		return State{}, keyring.LockedError()
	}
	pass, err := Passphrase()
	if err != nil {
		return State{}, err
	}
	names, _ := brain.SecretNames(cfgDir)
	values := map[string][]byte{}
	last, _ := LastState(cfgDir)
	st := State{Seen: last.Seen}
	if st.Seen == nil {
		st.Seen = map[string]int64{}
	}
	for _, n := range names {
		v, err := readSecret(n.Service, n.Name)
		switch {
		case err == nil:
			values[n.Key()] = v
		case errors.Is(err, keyring.ErrNotThere):
			st.NotThere = append(st.NotThere, n.Key())
		default:
			return State{}, err // locked, or the keychain did not answer: leave the copy as it is
		}
	}
	if _, st.Differ, err = Update(filepath.Join(cfgDir, File), NewKeys(pass), values, st.Seen, mine, now); err != nil {
		return State{}, err
	}
	st.Done, st.Copied = now.UTC(), len(values)
	data, _ := json.Marshal(st)
	return st, paths.WriteAtomic(filepath.Join(cfgDir, stateFile), data, 0o600)
}

// LastState is what Refresh last recorded on this computer, and whether it ever did.
func LastState(cfgDir string) (State, bool) {
	var st State
	data, err := os.ReadFile(filepath.Join(cfgDir, stateFile))
	if err != nil || json.Unmarshal(data, &st) != nil {
		return State{}, false
	}
	return st, true
}

// Recovered is what Recover did.
type Recovered struct {
	Stored  []string // put into the keychain
	Already []string // the keychain had them: never written over
	Closed  []string // in the copy, but not with this passphrase
}

// Recover puts into this keychain every secret of the copy in cfgDir that the keychain
// does not hold, opened with passphrase. A secret the keychain holds is never written
// over, whatever the copy says.
func Recover(cfgDir string, passphrase []byte) (Recovered, error) {
	data, err := os.ReadFile(filepath.Join(cfgDir, File))
	if err != nil {
		return Recovered{}, err
	}
	open, closed := NewKeys(passphrase).Newest(Parse(data))
	r := Recovered{Closed: closed}
	if len(open) == 0 && len(closed) > 0 {
		return r, ErrPassphrase
	}
	labels := map[string]string{}
	names, _ := brain.SecretNames(cfgDir)
	for _, n := range names {
		labels[n.Key()] = n.What
	}
	for _, key := range sortedKeys(open) {
		service, name := splitKey(key)
		if _, err := readSecret(service, name); err == nil {
			r.Already = append(r.Already, key)
			continue
		} else if !errors.Is(err, keyring.ErrNotThere) {
			return r, err
		}
		label := key
		if labels[key] != "" {
			label = key + ": " + labels[key]
		}
		if err := storeSecret(service, name, label, open[key].Value()); err != nil {
			return r, err
		}
		r.Stored = append(r.Stored, key)
	}
	return r, nil
}
