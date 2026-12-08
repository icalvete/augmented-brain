package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/remote"
	"github.com/icalvete/augmented-brain/internal/state"
)

// A repository Claude does not trust, under a trust root the user set and saw, gets
// Claude's question accepted by session start; the same root not yet seen by the user
// (the seal) is not acted on, and the user hears why (6-dic: twice the user had to open
// Claude by hand in a new repository).
func TestSessionStartTrustRoots(t *testing.T) {
	for _, sealed := range []bool{true, false} {
		h, cfg := home(t)
		useFakeSystem(t, h, "linux")
		// Logged out: the start stops right after the trust, before launching anything.
		fake := remoteSystem
		remoteSystem = func() (remote.System, error) {
			s, err := fake()
			run := s.Run
			s.Run = func(name string, args ...string) (string, error) {
				if len(args) > 1 && args[0] == "auth" {
					return `{"loggedIn": false}`, nil
				}
				return run(name, args...)
			}
			return s, err
		}
		work := filepath.Join(h, "augmented-brain", "trabajo")
		t.Chdir(work)
		c, err := config.Load(cfg)
		if err != nil {
			t.Fatal(err)
		}
		b, err := brain.Open(c, c.Spaces["trabajo"])
		if err != nil {
			t.Fatal(err)
		}
		n, err := b.NewTask(brain.NewTaskInput{Title: "Site"})
		if err != nil {
			t.Fatal(err)
		}
		root := c.Spaces["trabajo"].WorkFolders[0]
		repo := filepath.Join(root, "site")
		if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(h, "claude.json"), []byte("{\n  \"projects\": {}\n}"), 0o600); err != nil {
			t.Fatal(err)
		}
		g := config.Guard{TrustRoots: []string{root}}
		if err := config.SaveGuard(cfg, g); err != nil {
			t.Fatal(err)
		}
		seal := "an older list"
		if sealed {
			seal = c.GuardFingerprint(g)
		}
		if err := state.WriteSeal(cfg, seal); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		run([]string{"session", "start", n.Header.ID, "--folder", repo}, nil, &out, &errOut)
		data, _ := os.ReadFile(filepath.Join(h, "claude.json"))
		trusted := strings.Contains(string(data), `"hasTrustDialogAccepted": true`)
		if sealed {
			if !trusted || !strings.Contains(out.String(), "Claude ya confía en") {
				t.Errorf("sealed: trusted %v\n%s\n%s%s", trusted, data, out.String(), errOut.String())
			}
			continue
		}
		if trusted || !strings.Contains(out.String(), "No se han usado tus raíces de confianza") {
			t.Errorf("not sealed: trusted %v\n%s\n%s%s", trusted, data, out.String(), errOut.String())
		}
	}
}
