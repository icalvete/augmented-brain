package backup

import (
	"errors"
	"fmt"

	"github.com/icalvete/augmented-brain/internal/config"
)

// ErrNoSharedRepo is MakePrimary's answer when the shared notes have no repository of
// their own: with one computer alone there is nobody to hold back.
var ErrNoSharedRepo = errors.New("the shared notes have no repository of their own")

// PullError is MakePrimary's answer when what the other computers pushed could not be
// brought: making this one the primary then could undo a choice made on another.
type PullError struct{ Err error }

func (e *PullError) Error() string { return "bringing the shared notes: " + e.Err.Error() }
func (e *PullError) Unwrap() error { return e.Err }

// PushError is MakePrimary's answer when this computer was made the primary but it could
// not be pushed: the next backup of the shared notes sends it.
type PushError struct{ Err error }

func (e *PushError) Error() string { return "pushing the shared notes: " + e.Err.Error() }
func (e *PushError) Unwrap() error { return e.Err }

// MakePrimary makes this computer the primary one of the shared notes: it brings what
// the other computers pushed, so it sees the primary they know, writes
// config.PrimaryFile with this computer's id and name host, and pushes it. It answers
// the primary there was before (empty when none, or when it was already this one) and
// whether this one already was.
func MakePrimary(c *config.Config, host string) (before config.Primary, already bool, err error) {
	if SharedBackup(c.Dir) == "" {
		return config.Primary{}, false, ErrNoSharedRepo
	}
	// A sync goes on offline (the push says it later): here the connection is needed
	// first.
	if _, err := git(c.SharedDir(), "fetch", "-q", "origin"); err != nil {
		return config.Primary{}, false, &PullError{err}
	}
	if _, err := syncShared(c, host, 0, LockWait, false); err != nil {
		return config.Primary{}, false, &PullError{Localize(err, c.Language)}
	}
	role, before, err := c.SharedRole()
	if err == nil && role == config.IsPrimary {
		return config.Primary{}, true, nil
	}
	if role != config.IsSecondary || err != nil {
		before = config.Primary{} // none, or one that could not be read
	}
	id, err := config.MachineID(c.Dir)
	if err != nil {
		return before, false, err
	}
	if err := config.SavePrimary(c.SharedDir(), config.Primary{ID: id, Name: host}); err != nil {
		return before, false, fmt.Errorf("writing %s: %w", config.PrimaryFile, err)
	}
	if _, err := SyncShared(c, host); err != nil {
		return before, false, &PushError{err}
	}
	return before, false, nil
}
