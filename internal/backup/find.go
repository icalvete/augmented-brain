package backup

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/config"
)

// Found is a backup of augmented brain found in the person's GitHub account: a space's,
// or the shared notes' (Shared). It is found by what is inside, not by its name: a
// repository someone named by hand is found too, and one that only looks like a backup
// is not.
type Found struct {
	Repo   string // owner/name
	URL    string // the address to clone, ending in .git
	Shared bool   // the shared notes, the profile and the names of the secrets
	// Space is the space a space's backup holds (empty for the shared notes), and
	// Default whether it was the default space there: then it carries the profile and
	// the shared notes too, when they have no repository of their own.
	Space   string
	Default bool
	// Computer is the computer that made its last backup, as its commit says, and Last
	// when. Both empty when the history does not say.
	Computer string
	Last     time.Time
}

// copyLimit is how many repositories of the account are looked at: far more than
// anyone has, and a bound for gh's answer.
const copyLimit = 1000

// FindCopies looks in the GitHub account gh is logged in to for backups of augmented
// brain: private repositories, not empty, whose name starts with augmented-brain or
// whose description says augmented brain, and that hold a backup inside (MetaDir).
// The newest first. It needs gh logged in (ErrNoGitHub otherwise, as GitHubRepo).
func FindCopies(run Runner, login LoginStarter) ([]Found, error) {
	gh := ghCommand()
	if gh == "" {
		return nil, &ErrNoGitHub{Steps: GitHubSteps(false)}
	}
	if _, err := run(gh, "auth", "status"); err != nil {
		if login != nil {
			if l, lerr := login(); lerr == nil {
				return nil, &ErrNoGitHub{Steps: LoginSteps(l), Login: l}
			} else {
				return nil, &ErrNoGitHub{Steps: "The GitHub login could not be started (" + lerr.Error() + "). " + GitHubSteps(true), Reason: lerr.Error()}
			}
		}
		return nil, &ErrNoGitHub{Steps: GitHubSteps(true)}
	}
	out, err := run(gh, "repo", "list", "--json", "nameWithOwner,url,isPrivate,isEmpty,description", "--limit", fmt.Sprint(copyLimit))
	if err != nil {
		return nil, fmt.Errorf("listing your GitHub repositories: %v: %s", err, strings.TrimSpace(out))
	}
	var repos []struct {
		NameWithOwner, URL, Description string
		IsPrivate, IsEmpty              bool
	}
	if err := json.Unmarshal([]byte(out), &repos); err != nil {
		return nil, fmt.Errorf("reading the list of your GitHub repositories: %v", err)
	}
	var copies []Found
	for _, r := range repos {
		_, name, _ := strings.Cut(r.NameWithOwner, "/")
		if !r.IsPrivate || r.IsEmpty || !(strings.HasPrefix(name, "augmented-brain") ||
			strings.HasPrefix(strings.ToLower(r.Description), "augmented brain")) {
			continue
		}
		c, ok := inspectCopy(gh, r.NameWithOwner, run)
		if !ok {
			continue
		}
		c.URL = strings.TrimSuffix(r.URL, "/") + ".git"
		copies = append(copies, c)
	}
	sort.SliceStable(copies, func(i, j int) bool { return copies[i].Last.After(copies[j].Last) })
	return copies, nil
}

// inspectCopy says what the repository holds: a space's backup (MetaDir has the
// configuration), the shared notes (MetaDir has format and no configuration), or
// neither (ok false).
func inspectCopy(gh, repo string, run Runner) (Found, bool) {
	c := Found{Repo: repo}
	out, err := run(gh, "api", "repos/"+repo+"/contents/"+MetaDir)
	if err != nil {
		return c, false
	}
	var files []struct{ Name string }
	if json.Unmarshal([]byte(out), &files) != nil {
		return c, false
	}
	has := map[string]bool{}
	for _, f := range files {
		has[f.Name] = true
	}
	switch {
	case has[config.FileName]:
		space, def, err := copySpace(gh, repo, run)
		if err != nil {
			return c, false
		}
		c.Space, c.Default = space, def
	case has["format"]:
		c.Shared = true
	default:
		return c, false
	}
	c.Computer, c.Last = lastBackup(gh, repo, run)
	return c, true
}

// copySpace reads the space a backup holds from its copy of the configuration: the one
// space it names, and whether it was the default one.
func copySpace(gh, repo string, run Runner) (string, bool, error) {
	out, err := run(gh, "api", "repos/"+repo+"/contents/"+MetaDir+"/"+config.FileName)
	if err != nil {
		return "", false, err
	}
	var file struct{ Content string }
	if err := json.Unmarshal([]byte(out), &file); err != nil {
		return "", false, err
	}
	data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(file.Content, "\n", ""))
	if err != nil {
		return "", false, err
	}
	var saved struct {
		DefaultSpace string                    `toml:"default_space"`
		Spaces       map[string]toml.Primitive `toml:"spaces"`
	}
	if _, err := toml.Decode(string(data), &saved); err != nil {
		return "", false, err
	}
	if len(saved.Spaces) != 1 {
		return "", false, errors.New("not one space")
	}
	for name := range saved.Spaces {
		return name, name == saved.DefaultSpace, nil
	}
	return "", false, nil
}

// lastBackup is the computer and the time of the last commit, when its message is a
// backup's ("backup <computer> <date> <time>").
func lastBackup(gh, repo string, run Runner) (string, time.Time) {
	out, err := run(gh, "api", "repos/"+repo+"/commits?per_page=1")
	if err != nil {
		return "", time.Time{}
	}
	var commits []struct {
		Commit struct {
			Message   string
			Committer struct{ Date time.Time }
		}
	}
	if json.Unmarshal([]byte(out), &commits) != nil || len(commits) == 0 {
		return "", time.Time{}
	}
	c := commits[0].Commit
	computer := ""
	if f := strings.Fields(c.Message); len(f) >= 2 && f[0] == "backup" {
		computer = f[1]
	}
	return computer, c.Committer.Date
}

// SharedName is the repository the program makes for the shared notes.
const SharedName = "augmented-brain-shared"

// sharedDescription marks the repository of the shared notes, as GitHubRepo's marks a
// space's.
const sharedDescription = "augmented brain: shared notes, profile and secret names, kept in step across computers (private)"

// SharedRepo is the repository of the shared notes in the account gh is logged in to:
// the one already there (the newest, when there are several), or a new private
// SharedName. Found says it was there: another computer keeps them in it. A
// repository named SharedName that holds something else is never used (ErrRepoTaken).
func SharedRepo(run Runner, login LoginStarter) (url string, found bool, err error) {
	copies, err := FindCopies(run, login)
	if err != nil {
		return "", false, err
	}
	for _, c := range copies {
		if c.Shared {
			return c.URL, true, setupGit(run)
		}
	}
	gh := ghCommand()
	repo, err := viewRepo(gh, SharedName, run)
	if err != nil {
		return "", false, err
	}
	switch {
	case repo == nil:
		out, err := run(gh, "repo", "create", SharedName, "--private", "--disable-issues", "--disable-wiki", "--description", sharedDescription)
		if err != nil {
			return "", false, fmt.Errorf("creating %s on GitHub: %v: %s", SharedName, err, strings.TrimSpace(out))
		}
		for _, f := range strings.Fields(out) {
			if strings.HasPrefix(f, "https://") {
				url = f
			}
		}
		if url == "" {
			return "", false, errors.New("GitHub did not say where the new repository is")
		}
	case repo.private && repo.empty:
		url = repo.url // made for this and never used
	default:
		return "", false, &ErrRepoTaken{Taken: []string{repo.url}}
	}
	return strings.TrimSuffix(url, "/") + ".git", false, setupGit(run)
}

// SetupGit lets git use gh's login, for the clones and the pushes that follow: a person
// signed in to GitHub with gh has nothing else for git to clone a private repository.
func SetupGit() error { return setupGit(Exec) }

// setupGit lets git use gh's login, for the clone and the pushes that follow.
func setupGit(run Runner) error {
	if out, err := run(ghCommand(), "auth", "setup-git"); err != nil {
		return fmt.Errorf("letting git use your GitHub login: %v: %s", err, strings.TrimSpace(out))
	}
	return nil
}
