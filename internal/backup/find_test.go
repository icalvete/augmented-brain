package backup

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

// copiesFake is an account with a space's backup, the shared notes, a backup named by
// hand, a repository that only looks like one, a public one and an empty one.
func copiesFake() *ghFake {
	cfg := func(text string) string {
		return `{"content":"` + base64.StdEncoding.EncodeToString([]byte(text)) + `"}`
	}
	return &ghFake{out: map[string]string{
		"gh repo list": `[
 {"nameWithOwner":"lucia/augmented-brain-personal","url":"https://github.com/lucia/augmented-brain-personal","isPrivate":true,"isEmpty":false,"description":""},
 {"nameWithOwner":"lucia/augmented-brain-shared","url":"https://github.com/lucia/augmented-brain-shared","isPrivate":true,"isEmpty":false,"description":""},
 {"nameWithOwner":"lucia/notes-work","url":"https://github.com/lucia/notes-work","isPrivate":true,"isEmpty":false,"description":"augmented brain backup of the work space (private)"},
 {"nameWithOwner":"lucia/augmented-brain-ideas","url":"https://github.com/lucia/augmented-brain-ideas","isPrivate":true,"isEmpty":false,"description":""},
 {"nameWithOwner":"lucia/augmented-brain-fork","url":"https://github.com/lucia/augmented-brain-fork","isPrivate":false,"isEmpty":false,"description":""},
 {"nameWithOwner":"lucia/augmented-brain-new","url":"https://github.com/lucia/augmented-brain-new","isPrivate":true,"isEmpty":true,"description":""},
 {"nameWithOwner":"lucia/holidays","url":"https://github.com/lucia/holidays","isPrivate":true,"isEmpty":false,"description":""}]`,
		"gh api repos/lucia/augmented-brain-personal/contents/.augmented-brain":             `[{"name":"config.toml"},{"name":"format"},{"name":"profile.md"}]`,
		"gh api repos/lucia/augmented-brain-personal/contents/.augmented-brain/config.toml": cfg("language = \"en\"\ndefault_space = \"personal\"\n[spaces.personal]\nmemory = \"~/n\"\n"),
		"gh api repos/lucia/augmented-brain-personal/commits":                               `[{"commit":{"message":"backup lucia-laptop 2026-12-01 10:00","committer":{"date":"2026-12-01T09:00:00Z"}}}]`,
		"gh api repos/lucia/augmented-brain-shared/contents/.augmented-brain":               `[{"name":"format"},{"name":"profile.md"}]`,
		"gh api repos/lucia/augmented-brain-shared/commits":                                 `[{"commit":{"message":"backup lucia-desktop 2026-12-03 10:00","committer":{"date":"2026-12-03T09:00:00Z"}}}]`,
		"gh api repos/lucia/notes-work/contents/.augmented-brain":                           `[{"name":"config.toml"},{"name":"format"}]`,
		"gh api repos/lucia/notes-work/contents/.augmented-brain/config.toml":               cfg("default_space = \"personal\"\n[spaces.work]\nmemory = \"~/w\"\n"),
		"gh api repos/lucia/notes-work/commits":                                             `[{"commit":{"message":"tidy","committer":{"date":"2026-11-01T09:00:00Z"}}}]`,
		"gh api repos/lucia/augmented-brain-ideas/contents/.augmented-brain":                `{"message":"Not Found"}`,
	}, fail: map[string]bool{"gh api repos/lucia/augmented-brain-ideas/contents/.augmented-brain": true}}
}

func TestFindCopies(t *testing.T) {
	fakeMachine(t)
	f := copiesFake()
	got, err := FindCopies(f.run, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("found %d: %+v", len(got), got)
	}
	shared, personal, work := got[0], got[1], got[2] // the newest first
	if !shared.Shared || shared.Space != "" || shared.Computer != "lucia-desktop" || shared.URL != "https://github.com/lucia/augmented-brain-shared.git" {
		t.Errorf("shared: %+v", shared)
	}
	if personal.Shared || personal.Space != "personal" || !personal.Default || personal.Computer != "lucia-laptop" || personal.Repo != "lucia/augmented-brain-personal" {
		t.Errorf("personal: %+v", personal)
	}
	// Named by hand, found by its description and what it holds; its last commit is
	// no backup's, so the computer is unknown.
	if work.Space != "work" || work.Default || work.Computer != "" || work.Last.IsZero() {
		t.Errorf("work: %+v", work)
	}
	for _, c := range f.calls {
		for _, never := range []string{"holidays", "augmented-brain-fork", "augmented-brain-new"} {
			if strings.Contains(c, "api repos/lucia/"+never) {
				t.Errorf("looked inside %s: %s", never, c)
			}
		}
	}
}

func TestFindCopiesNeedsGitHub(t *testing.T) {
	fakeMachine(t)
	f := &ghFake{out: map[string]string{"gh auth status": "not logged in"}, fail: map[string]bool{"gh auth status": true}}
	_, err := FindCopies(f.run, nil)
	var steps *ErrNoGitHub
	if !errors.As(err, &steps) {
		t.Errorf("not logged in: %v", err)
	}
	started := &Login{Code: "ABCD-1234", URL: "https://github.com/login/device"}
	if _, err := FindCopies(f.run, func() (*Login, error) { return started, nil }); !errors.As(err, &steps) || steps.Login != started {
		t.Errorf("login: %v", err)
	}
}

func TestSharedRepo(t *testing.T) {
	fakeMachine(t)
	// Another computer keeps them already: that one, never a new one.
	f := copiesFake()
	url, found, err := SharedRepo(f.run, nil)
	if err != nil || !found || url != "https://github.com/lucia/augmented-brain-shared.git" {
		t.Errorf("found: %q %v %v", url, found, err)
	}
	if got := strings.Join(f.calls, "\n"); strings.Contains(got, "repo create") || !strings.Contains(got, "auth setup-git") {
		t.Errorf("found, yet:\n%s", got)
	}
	// None: a new private one, with its mark.
	f = &ghFake{out: map[string]string{"gh repo list": "[]", "gh repo view": "not found",
		"gh repo create": "https://github.com/lucia/augmented-brain-shared\n"}, fail: map[string]bool{"gh repo view": true}}
	url, found, err = SharedRepo(f.run, nil)
	if err != nil || found || url != "https://github.com/lucia/augmented-brain-shared.git" {
		t.Errorf("created: %q %v %v", url, found, err)
	}
	if got := strings.Join(f.calls, "\n"); !strings.Contains(got, "repo create augmented-brain-shared --private") || !strings.Contains(got, "shared notes") {
		t.Errorf("created with:\n%s", got)
	}
	// The name holds something else: untouched.
	f = &ghFake{out: map[string]string{"gh repo list": "[]",
		"gh repo view": `{"url":"https://github.com/lucia/augmented-brain-shared","visibility":"PRIVATE","isEmpty":false}`}}
	var taken *ErrRepoTaken
	if _, _, err := SharedRepo(f.run, nil); !errors.As(err, &taken) {
		t.Errorf("taken: %v", err)
	}
	if strings.Contains(strings.Join(f.calls, "\n"), "repo create") {
		t.Error("created over a taken name")
	}
}
