package remote

import (
	"os"
	"path/filepath"
	"testing"
)

// The answer to Claude's trust question counts at a repository's root, and for a
// worktree at its main repository: that is the folder session start names.
func TestTrustTarget(t *testing.T) {
	f := newFake(t)
	repo := filepath.Join(f.root, "p", "site")
	sub := filepath.Join(repo, "web")
	rec := filepath.Join(repo, ".git", "worktrees", "site-x")
	wt := filepath.Join(f.root, "p", "site-x")
	plain := filepath.Join(f.root, "p", "notes")
	for _, d := range []string{sub, rec, wt, plain} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+rec+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(rec, "commondir"), []byte("../..\n"), 0o644)
	for in, want := range map[string]string{sub: repo, repo: repo, wt: repo, plain: plain} {
		if got := TrustTarget(in); got != want {
			t.Errorf("TrustTarget(%s) = %s, want %s", in, got, want)
		}
	}
}
