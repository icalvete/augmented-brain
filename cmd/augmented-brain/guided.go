package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/setup"
)

// gmsg is one of the guided setup's messages, formatted.
func gmsg(lang, key string, args ...any) string { return i18n.T(lang, "guided."+key, args...) }

// What the guided setup does outside: GitHub, the backups. Tests replace them.
var (
	ghLoggedIn = func() bool {
		gh := backupGH()
		if gh == "" {
			return false
		}
		_, err := backup.Exec(gh, "auth", "status")
		return err == nil
	}
	backupGH     = backup.GHCommand
	ghLogin      = func(cfgDir string) (*backup.Login, error) { return backup.GHLogin(cfgDir)() }
	ghSetupGit   = backup.SetupGit
	findCopies   = func() ([]backup.Found, error) { return backup.FindCopies(backup.Exec, nil) }
	restoreSpace = func(cfgDir, url string) (*config.Space, error) {
		return backup.Restore(cfgDir, backup.RestoreOptions{URL: url})
	}
	joinShared = func(c *config.Config, url, computer string) error {
		if err := backup.SetupShared(c, url); err != nil {
			return err
		}
		_, err := backup.SyncShared(c, computer)
		return err
	}
	loginPoll  = 3 * time.Second
	loginLimit = 15 * time.Minute
)

// guidedResult is what the guided setup made: the spaces and their work folders, in
// order, the first being the one to open.
type guidedResult struct {
	spaces []setup.Options
	known  bool // the profile came with the shared notes: no interview to announce
}

// guidedInit is init with questions, as the installer runs it with a terminal: is this
// the first computer, or does the person use augmented brain on another one already?
// On another one, it brings what they choose from their backups on GitHub, so nothing is
// typed by hand: the shared notes and the profile, and each space brought, made anew or
// left out. Either way the computer gets a name of its own (machine.toml).
func guidedInit(a *asker, cfgDir, lang string, out, errOut io.Writer) (*guidedResult, error) {
	host, _ := os.Hostname()
	suggested := config.SuggestMachineName(host)
	fmt.Fprintf(out, "\n%s\n", gmsg(lang, "first.q"))
	if choose(a, lang, 2, 1) == 2 {
		if r, err := joinOthers(a, cfgDir, lang, suggested, out, errOut); r != nil || err != nil {
			return r, err
		}
		// Nothing to join: this computer starts as the first one.
	}
	name := askName(a, lang, suggested, nil, out)
	spaces := initSpaces(a, &setup.Options{}, lang, false)
	if err := createSpaces(spaces, lang, false, out); err != nil {
		return nil, err
	}
	if err := config.SaveMachine(cfgDir, config.Machine{Name: name}); err != nil {
		return nil, err
	}
	return &guidedResult{spaces: spaces}, nil
}

// joinOthers is the way for a computer that is not the first: GitHub, the backups found
// there, one question per space. nil, nil when there is nothing to join (no gh, or no
// backups): the caller goes on as for a first computer.
func joinOthers(a *asker, cfgDir, lang, suggested string, out, errOut io.Writer) (*guidedResult, error) {
	if !githubReady(cfgDir, lang, out) {
		fmt.Fprintf(out, "%s\n", gmsg(lang, "asfirst"))
		return nil, nil
	}
	// Signed in to gh is not yet signed in for git: without this, cloning a backup
	// fails asking a username nobody can type.
	if err := ghSetupGit(); err != nil {
		fmt.Fprintf(errOut, "%v\n", err)
		fmt.Fprintf(out, "%s\n", gmsg(lang, "asfirst"))
		return nil, nil
	}
	fmt.Fprintf(out, "%s\n", gmsg(lang, "looking"))
	copies, err := findCopies()
	if err != nil {
		fmt.Fprintf(errOut, "%v\n", err)
		fmt.Fprintf(out, "%s\n", gmsg(lang, "asfirst"))
		return nil, nil
	}
	var shared *backup.Found
	var order []string
	bySpace := map[string][]backup.Found{}
	seen := map[string]bool{}
	for _, c := range copies {
		if c.Computer != "" {
			seen[config.SuggestMachineName(c.Computer)] = true
		}
		if c.Shared {
			if shared == nil {
				c := c
				shared = &c
			}
			continue
		}
		if _, ok := bySpace[c.Space]; !ok {
			order = append(order, c.Space)
		}
		bySpace[c.Space] = append(bySpace[c.Space], c)
	}
	if len(order) == 0 && shared == nil {
		fmt.Fprintf(out, "%s\n%s\n", gmsg(lang, "nocopies"), gmsg(lang, "asfirst"))
		return nil, nil
	}
	if shared != nil {
		fmt.Fprintf(out, "%s\n", gmsg(lang, "shared.found", when(lang, *shared)))
	}
	name := askName(a, lang, freeName(suggested, seen), seen, out)
	type pick struct {
		space string
		url   string // empty: a new space of this computer
	}
	var picks []pick
	for _, space := range order {
		list := bySpace[space]
		fmt.Fprintf(out, "\n%s\n", gmsg(lang, "space.q", space))
		for i, c := range list {
			fmt.Fprintf(out, "  %d) %s\n", i+1, gmsg(lang, "space.bring", when(lang, c)))
		}
		fmt.Fprintf(out, "  %d) %s\n", len(list)+1, gmsg(lang, "space.new"))
		fmt.Fprintf(out, "  %d) %s\n", len(list)+2, gmsg(lang, "space.none"))
		switch n := choose(a, lang, len(list)+2, 1); {
		case n <= len(list):
			picks = append(picks, pick{space: space, url: list[n-1].URL})
		case n == len(list)+1:
			picks = append(picks, pick{space: space})
		}
	}
	if len(picks) == 0 {
		// A computer with no space has nowhere to work: one of its own.
		fmt.Fprintf(out, "%s\n", gmsg(lang, "nospace"))
		picks = append(picks, pick{space: "personal"})
	}
	// The backups first: the first one creates the configuration, as restore does.
	var spaces []setup.Options
	var fresh []setup.Options
	for _, p := range picks {
		if p.url == "" {
			sp := setup.Options{Space: p.space, Language: lang}
			defaults(&sp, lang)
			fresh = append(fresh, sp)
			continue
		}
		fmt.Fprintf(out, "%s\n", gmsg(lang, "bringing", p.space))
		s, err := restoreSpace(cfgDir, p.url)
		if err != nil {
			// One backup that cannot be brought does not stop the others: said, with
			// the command that brings it later.
			fmt.Fprintf(errOut, "%s\n", gmsg(lang, "bring.failed", p.space, err, "augmented-brain restore "+p.url))
			continue
		}
		work := s.Memory
		if len(s.WorkFolders) > 0 {
			work = s.WorkFolders[0]
		}
		spaces = append(spaces, setup.Options{Space: s.Name, WorkFolder: paths.Tilde(work), Memory: paths.Tilde(s.Memory)})
	}
	if len(spaces) == 0 && len(fresh) == 0 {
		return nil, errors.New(gmsg(lang, "bring.none"))
	}
	if len(spaces) > 0 {
		// The first backup brought its computer's language: this one speaks the one
		// the person chose here.
		if err := config.SetLanguage(cfgDir, lang); err != nil {
			return nil, err
		}
	}
	if len(fresh) > 0 {
		if len(spaces) == 0 {
			if err := createSpaces(fresh, lang, false, out); err != nil {
				return nil, err
			}
		} else {
			for _, sp := range fresh {
				if _, err := setup.AddSpace(cfgDir, sp); err != nil {
					return nil, err
				}
			}
		}
		spaces = append(spaces, fresh...)
	}
	if err := config.SaveMachine(cfgDir, config.Machine{Name: name}); err != nil {
		return nil, err
	}
	if shared != nil {
		c, err := config.Load(cfgDir)
		if err == nil {
			err = joinShared(c, shared.URL, name)
		}
		if err != nil {
			// The spaces are here: the shared notes can be joined later, by hand.
			fmt.Fprintf(errOut, "%s\n", gmsg(lang, "shared.failed", err, "augmented-brain backup setup --shared && augmented-brain backup"))
		} else {
			fmt.Fprintf(out, "%s\n", gmsg(lang, "shared.joined"))
			// Without a primary, any computer changes the profile and the shared rules:
			// say so, and how to choose the one that decides.
			if role, _, rerr := c.SharedRole(); rerr == nil && role == config.NoPrimary {
				fmt.Fprintf(out, "%s\n", gmsg(lang, "shared.noprimary", "augmented-brain computer primary"))
			}
			return &guidedResult{spaces: spaces, known: true}, nil
		}
	}
	return &guidedResult{spaces: spaces}, nil
}

// githubReady makes sure gh can reach the person's GitHub account: logged in already,
// or a login started for them, waiting while they accept it in the browser.
func githubReady(cfgDir, lang string, out io.Writer) bool {
	if backupGH() == "" {
		fmt.Fprintf(out, "%s\n", gmsg(lang, "nogh"))
		return false
	}
	if ghLoggedIn() {
		return true
	}
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		fmt.Fprintf(out, "%v\n", err)
		return false
	}
	l, err := ghLogin(cfgDir)
	if err != nil {
		fmt.Fprintf(out, "%s\n", gmsg(lang, "login.failed", err))
		return false
	}
	fmt.Fprintf(out, "\n%s\n", gmsg(lang, "login", l.URL, l.Code))
	for deadline := time.Now().Add(loginLimit); time.Now().Before(deadline); time.Sleep(loginPoll) {
		if ghLoggedIn() {
			fmt.Fprintf(out, "%s\n", gmsg(lang, "login.done"))
			return true
		}
	}
	fmt.Fprintf(out, "%s\n", gmsg(lang, "login.late"))
	return false
}

// askName asks for this computer's name, suggesting def, until it is a valid one; a
// name that already made backups (taken) is said, since another computer has it.
func askName(a *asker, lang, def string, taken map[string]bool, out io.Writer) string {
	for {
		name := strings.ToLower(strings.TrimSpace(a.ask(gmsg(lang, "name.q"), def)))
		if !config.ValidMachineName(name) {
			fmt.Fprintf(out, "%s\n", gmsg(lang, "name.bad", config.SuggestMachineName(name)))
			def = config.SuggestMachineName(name)
			if !a.interactive {
				return def
			}
			continue
		}
		if taken[name] && a.interactive && name != def {
			// Chosen against the suggestion: said once, and taken as given.
			fmt.Fprintf(out, "%s\n", gmsg(lang, "name.taken", name))
		}
		return name
	}
}

// freeName is name, or name-2, name-3… when another computer's backups already go by it.
func freeName(name string, taken map[string]bool) string {
	if !taken[name] {
		return name
	}
	for i := 2; ; i++ {
		suffix := "-" + strconv.Itoa(i)
		base := name
		if len(base)+len(suffix) > 30 {
			base = strings.TrimRight(base[:30-len(suffix)], "-")
		}
		if n := base + suffix; !taken[n] {
			return n
		}
	}
}

// choose reads a number from 1 to n, def when the answer is empty; asks again
// otherwise.
func choose(a *asker, lang string, n, def int) int {
	for {
		answer := a.ask(gmsg(lang, "choose", n), strconv.Itoa(def))
		if k, err := strconv.Atoi(strings.TrimSpace(answer)); err == nil && k >= 1 && k <= n {
			return k
		}
		if !a.interactive {
			return def
		}
		fmt.Fprintf(a.out, "%s\n", gmsg(lang, "choose.again", n))
	}
}

// when says where a backup comes from: its computer and how long ago, as known.
func when(lang string, c backup.Found) string {
	ago := ""
	if !c.Last.IsZero() {
		d := time.Since(c.Last)
		switch {
		case d < time.Hour:
			ago = gmsg(lang, "ago.min", max(1, int(d.Minutes())))
		case d < 48*time.Hour:
			ago = gmsg(lang, "ago.hours", int(d.Hours()))
		default:
			ago = gmsg(lang, "ago.days", int(d.Hours()/24))
		}
	}
	repo := c.Repo
	if _, name, ok := strings.Cut(repo, "/"); ok {
		repo = name
	}
	switch {
	case c.Computer != "" && ago != "":
		return gmsg(lang, "from.both", repo, c.Computer, ago)
	case c.Computer != "":
		return gmsg(lang, "from.computer", repo, c.Computer)
	case ago != "":
		return gmsg(lang, "from.ago", repo, ago)
	}
	return repo
}
