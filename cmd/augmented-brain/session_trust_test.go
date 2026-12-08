package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
)

// A worktree Claude does not trust yet: session start sends the user to its main
// repository, where one answer covers every worktree, the next ones too (6-dic: the
// worktree of a bare repository not yet trusted).
func TestSessionStartUntrustedWorktreeNamesItsRepository(t *testing.T) {
	h, cfg := home(t)
	useFakeSystem(t, h, "linux")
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
	folder := c.Spaces["trabajo"].WorkFolders[0]
	repo := filepath.Join(folder, "site")          // a bare repository
	wt := filepath.Join(folder, "site-new")        // a worktree of it
	rec := filepath.Join(repo, "worktrees", "new") // its record in the repository
	for _, d := range []string{rec, wt} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+rec+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(rec, "commondir"), []byte("../..\n"), 0o644)
	_ = os.WriteFile(filepath.Join(h, "claude.json"), []byte(`{"projects": {}}`), 0o600)
	var out, errOut bytes.Buffer
	if code := run([]string{"session", "start", n.Header.ID, "--folder", wt}, nil, &out, &errOut); code != 1 {
		t.Fatalf("start: %d\n%s%s", code, out.String(), errOut.String())
	}
	for _, want := range []string{"cd " + repo + " && claude", "todos sus worktrees"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("lacks %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "cd "+wt+" ") {
		t.Errorf("sends the user to the worktree:\n%s", out.String())
	}
}
