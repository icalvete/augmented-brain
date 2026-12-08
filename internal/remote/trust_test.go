package remote

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// claudeFile is a ~/.claude.json as Claude writes it: two spaces, keys in its own
// order, characters JSON need not escape left as they are, no newline at the end.
const claudeFile = `{
  "numStartups": 61,
  "tipsHistory": {
    "zeta": 7,
    "alpha": 9
  },
  "note": "<a> & ñ",
  "projects": {
    "/x/other": {
      "allowedTools": [],
      "hasTrustDialogAccepted": false,
      "lastCost": 1.50
    }
  },
  "userID": "abc"
}`

// Trusting a repository under a root sets its answer and leaves everything else as
// Claude wrote it.
func TestTrustUnderKeepsTheRest(t *testing.T) {
	f := newFake(t)
	repo := filepath.Join(f.root, "p", "site")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.sys.ClaudeJSON, []byte(claudeFile), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := f.sys.TrustUnder(filepath.Join(repo, "web"), []string{filepath.Join(f.root, "p")})
	if err != nil || got != repo {
		t.Fatalf("TrustUnder = %q, %v; want %q", got, err, repo)
	}
	if !f.sys.FolderTrusted(repo) {
		t.Fatal("the repository is not trusted")
	}
	data, _ := os.ReadFile(f.sys.ClaudeJSON)
	added := strings.Join([]string{",", `    "` + repo + `": {`, `      "hasTrustDialogAccepted": true`, "    }"}, "\n")
	want := strings.Replace(claudeFile, "      \"lastCost\": 1.50\n    }", "      \"lastCost\": 1.50\n    }"+added, 1)
	if string(data) != want {
		t.Fatalf("the file changed beyond the answer:\n%s\nwant:\n%s", data, want)
	}
	if fi, _ := os.Stat(f.sys.ClaudeJSON); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 { // Windows has no such modes
		t.Errorf("mode %v", fi.Mode())
	}
}

// An answer already there, false, becomes true in its place, with the project's other
// keys kept.
func TestTrustUnderTurnsAnAnswer(t *testing.T) {
	f := newFake(t)
	other := filepath.Join(f.root, "x", "other")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.sys.ClaudeJSON, []byte(strings.ReplaceAll(claudeFile, "/x/other", other)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.sys.TrustUnder(other, []string{filepath.Join(f.root, "x")}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(f.sys.ClaudeJSON)
	want := strings.ReplaceAll(strings.Replace(claudeFile, `"hasTrustDialogAccepted": false`, `"hasTrustDialogAccepted": true`, 1), "/x/other", other)
	if string(data) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", data, want)
	}
}

// Outside every root, or with no file of Claude's, nothing is written.
func TestTrustUnderRefuses(t *testing.T) {
	f := newFake(t)
	repo := filepath.Join(f.root, "elsewhere", "site")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := f.sys.TrustUnder(repo, []string{filepath.Join(f.root, "p")}); !errors.Is(err, ErrNotUnderRoot) {
		t.Fatalf("outside the roots: %v", err)
	}
	// A root that is only a prefix of the name is not a folder above it.
	if _, err := f.sys.TrustUnder(repo, []string{filepath.Join(f.root, "else")}); !errors.Is(err, ErrNotUnderRoot) {
		t.Fatalf("a prefix of the name: %v", err)
	}
	if _, err := f.sys.TrustUnder(repo, nil); !errors.Is(err, ErrNotUnderRoot) {
		t.Fatalf("no roots: %v", err)
	}
	if _, err := os.Stat(f.sys.ClaudeJSON); err == nil {
		t.Fatal("a file was made")
	}
	if _, err := f.sys.TrustUnder(repo, []string{filepath.Join(f.root, "elsewhere")}); err == nil {
		t.Fatal("no file of Claude's, and no error")
	}
	if _, err := os.Stat(f.sys.ClaudeJSON); err == nil {
		t.Fatal("a file was made")
	}
}

// A worktree's answer goes to its main repository, which must be under a root too.
func TestTrustUnderWorktree(t *testing.T) {
	f := newFake(t)
	repo := filepath.Join(f.root, "p", "site")
	rec := filepath.Join(repo, ".git", "worktrees", "site-x")
	wt := filepath.Join(f.root, "p", "site-x")
	for _, d := range []string{rec, wt} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+rec+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(rec, "commondir"), []byte("../..\n"), 0o644)
	_ = os.WriteFile(f.sys.ClaudeJSON, []byte("{}"), 0o600)
	got, err := f.sys.TrustUnder(wt, []string{filepath.Join(f.root, "p")})
	if err != nil || got != repo {
		t.Fatalf("TrustUnder = %q, %v; want %q", got, err, repo)
	}
	if !f.sys.FolderTrusted(wt) {
		t.Fatal("the worktree is not trusted")
	}
	// The worktree alone under a root, its repository elsewhere: refused.
	if _, err := f.sys.TrustUnder(wt, []string{wt}); !errors.Is(err, ErrNotUnderRoot) {
		t.Fatalf("main repository outside the roots: %v", err)
	}
}
