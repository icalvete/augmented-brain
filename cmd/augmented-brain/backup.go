package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/backup"
	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/claudecode"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/keyring"
	"github.com/icalvete/augmented-brain/internal/paths"
	"github.com/icalvete/augmented-brain/internal/secretcopy"
)

// backupFlags are backup's flags: --all, --space and --auto (the automatic backup the
// session's end starts).
func backupFlags(errOut io.Writer) (fs *flag.FlagSet, all *bool, only *string, auto *bool) {
	fs = flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(errOut)
	all = fs.Bool("all", false, "back up every space, not only this folder's")
	only = fs.String("space", "", "back up this space, wherever you are")
	auto = fs.Bool("auto", false, "started by the assistant when a session ends: quiet, never asks for a password")
	return fs, all, only, auto
}

// sharedRepo finds or makes the repository of the shared notes. Tests replace it.
var sharedRepo = backup.SharedRepo

// makePrimary is backup.MakePrimary, which tests replace.
var makePrimary = backup.MakePrimary

// cmdBackup: `backup` saves the current space (or every space with --all);
// `backup setup <url>` connects the current space to a private repository.
func cmdBackup(args []string, out, errOut io.Writer) int {
	if len(args) > 0 && args[0] == "setup" {
		rest, shared := args[1:], false
		if i := slices.Index(rest, "--shared"); i >= 0 {
			rest, shared = append(append([]string{}, rest[:i]...), rest[i+1:]...), true
		}
		if len(rest) > 1 || (len(rest) == 0 && !shared) || (len(rest) == 1 && strings.HasPrefix(rest[0], "-")) {
			fmt.Fprintln(errOut, i18n.T(userLanguage(), "usage.backup.setup"))
			return 2
		}
		if shared {
			c, ok := loadConfig(errOut)
			if !ok {
				return 1
			}
			made := false // the repository was made here: this is the first computer
			if len(rest) == 0 {
				// No address: the repository the other computers keep them in, or a
				// new one, found or made with gh.
				if !githubReady(c.Dir, c.Language, out) {
					return 1
				}
				url, found, err := sharedRepo(backup.Exec, nil)
				made = !found
				var steps *backup.ErrNoGitHub
				if errors.As(err, &steps) {
					fmt.Fprintln(errOut, i18n.T(c.Language, "backup.shared.nogh"))
					return 1
				}
				if err != nil {
					fmt.Fprintln(errOut, err)
					return 1
				}
				if found {
					fmt.Fprintln(out, i18n.T(c.Language, "backup.shared.found", backup.WithoutPassword(url)))
				}
				rest = []string{url}
			}
			if err := backup.SetupShared(c, rest[0]); err != nil {
				fmt.Fprintln(errOut, err)
				return 1
			}
			fmt.Fprintln(out, i18n.T(c.Language, "backup.shared.setup", backup.WithoutPassword(rest[0])))
			if made {
				// The first computer of the shared notes is their primary one: it has the
				// profile and the rules the others join.
				host := config.ComputerName(c.Dir)
				if _, _, err := makePrimary(c, host); err != nil {
					fmt.Fprintln(out, i18n.T(c.Language, "backup.shared.primary.later", i18n.Message(c.Language, err)))
				} else {
					fmt.Fprintln(out, i18n.T(c.Language, "backup.shared.primary", host))
				}
			}
			return 0
		}
		c, s, ok := currentSpace(errOut)
		if !ok {
			return 1
		}
		if err := backup.Setup(c, s, rest[0]); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		fmt.Fprintln(out, i18n.T(c.Language, "backup.setup", s.Name, rest[0]))
		return 0
	}

	fs, all, only, auto := backupFlags(errOut)
	if _, ok := parseArgs(fs, args, 0, errOut); !ok {
		return 2
	}
	if *auto {
		// Nobody is there to type a password: git must fail instead of waiting.
		os.Setenv("GIT_TERMINAL_PROMPT", "0")
		if os.Getenv("GIT_SSH_COMMAND") == "" {
			os.Setenv("GIT_SSH_COMMAND", "ssh -o BatchMode=yes")
		}
		out, errOut = io.Discard, io.Discard
	}
	var c *config.Config
	var spaces []*config.Space
	if *all || *only != "" {
		var ok bool
		if c, ok = loadConfig(errOut); !ok {
			return 1
		}
		for _, n := range c.SpaceNames() {
			if *only == "" || n == *only {
				spaces = append(spaces, c.Spaces[n])
			}
		}
		if len(spaces) == 0 {
			fmt.Fprintln(errOut, i18n.T(c.Language, "space.unknown", *only))
			return 1
		}
	} else {
		cc, s, ok := currentSpace(errOut)
		if !ok {
			return 1
		}
		c, spaces = cc, []*config.Space{s}
	}
	return backupSpaces(c, spaces, out, errOut)
}

// backupSpaces backs up each space and says how it went; 1 when any failed. backup.Run
// takes the locks: backups run one at a time, and never during a write of the assistant.
// What every space shares goes first, when it has a repository of its own: it belongs
// to no space, so any backup keeps it in step.
func backupSpaces(c *config.Config, spaces []*config.Space, out, errOut io.Writer) int {
	host := config.ComputerName(c.Dir)
	code := 0
	if url := backup.SharedBackup(c.Dir); url != "" {
		backup.RecordStarted(c.Dir, backup.SharedStatus, time.Now())
		res, err := backup.SyncShared(c, host)
		backup.RecordStatusWarning(c.Dir, backup.SharedStatus, err, res.Warning(c.Language), time.Now())
		if !reportBackup(c, i18n.T(c.Language, "backup.shared.name"), url, res, err, out, errOut) {
			code = 1
		}
	}
	for _, s := range spaces {
		// Written first: a backup cut short (the computer went off) leaves it behind,
		// and the next session says so.
		backup.RecordStarted(c.Dir, s.Name, time.Now())
		res, err := backup.Run(c, s, host)
		backup.RecordStatusWarning(c.Dir, s.Name, err, res.Warning(c.Language), time.Now())
		if !reportBackup(c, s.Name, s.Backup, res, err, out, errOut) {
			code = 1
		}
	}
	return code
}

// reportBackup says how the backup of name to url went, and reports whether it went
// through.
func reportBackup(c *config.Config, name, url string, res *backup.Result, err error, out, errOut io.Writer) bool {
	if w := res.Warning(c.Language); w != "" && err == nil {
		fmt.Fprintln(errOut, i18n.T(c.Language, "backup.leftout", name, strings.Join(res.LeftOut, ", "), backup.MaxFileSize>>20))
	}
	var se *backup.SecretsError
	var ce *backup.ConflictError
	switch {
	case errors.As(err, &ce):
		fmt.Fprintln(errOut, i18n.T(c.Language, "backup.conflict", name, strings.Join(ce.Notes, ", "), ce.Dir))
	case errors.As(err, &se):
		var l []string
		for _, f := range se.Found {
			l = append(l, f.Path+" ("+i18n.T(c.Language, "secret."+f.Kind)+")")
		}
		fmt.Fprintln(errOut, i18n.T(c.Language, "backup.secrets", name, strings.Join(l, ", ")))
	case err != nil:
		fmt.Fprintln(errOut, i18n.T(c.Language, "backup.failed", name, err))
	case res != nil && res.Committed:
		fmt.Fprintln(out, i18n.T(c.Language, "backup.saved", name, backup.WithoutPassword(url)))
	default:
		fmt.Fprintln(out, i18n.T(c.Language, "backup.same", name, backup.WithoutPassword(url)))
	}
	return err == nil
}

// restoreFlags are restore's flags: --memory and --work.
func restoreFlags(errOut io.Writer) (*flag.FlagSet, *backup.RestoreOptions) {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	fs.SetOutput(errOut)
	o := &backup.RestoreOptions{}
	fs.StringVar(&o.Memory, "memory", "", "where to put the space's notes (default: where they were, inside the work folder)")
	fs.StringVar(&o.WorkFolder, "work", "", "work folder that selects the space (default: the one saved in the backup)")
	return fs, o
}

// cmdRestore brings a space back from its backup on a new machine.
func cmdRestore(args []string, out, errOut io.Writer) int {
	fs, o := restoreFlags(errOut)
	rest, ok := parseArgs(fs, args, 1, errOut)
	if !ok {
		return 2
	}
	if len(rest) > 0 {
		o.URL = rest[0]
	}
	if o.URL == "" {
		fmt.Fprintln(errOut, i18n.T(userLanguage(), "usage.restore"))
		return 2
	}
	dir, err := config.Dir()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	lang := i18n.FromEnv()
	if c, err := config.Load(dir); err == nil {
		lang = c.Language
	}
	s, err := backup.Restore(dir, *o)
	if err != nil {
		fmt.Fprintln(errOut, backup.Localize(err, lang))
		return 1
	}
	if c, err := config.Load(dir); err == nil {
		lang = c.Language
	}
	fmt.Fprintln(out, i18n.T(lang, "restore.done", s.Name, paths.Tilde(s.Memory)))
	if len(s.Unsafe) > 0 {
		fmt.Fprintln(out, i18n.T(lang, "restore.unsafe", strings.Join(s.Unsafe, ", ")))
		work := "-"
		if len(s.WorkFolders) > 0 {
			work = strings.Join(tildes(s.WorkFolders), ", ")
		}
		fmt.Fprintln(out, i18n.T(lang, "restore.where", paths.Tilde(s.Memory), work))
	}
	if _, err := os.Stat(filepath.Join(dir, config.AskSafetyFile)); err == nil {
		fmt.Fprintln(out, i18n.T(lang, "restore.nolists"))
	}
	if len(s.NotRestored) > 0 {
		fmt.Fprintln(out, i18n.T(lang, "restore.norepos", strings.Join(tildes(s.NotRestored), ", "), filepath.Join(dir, config.FileName)))
	}
	missingSecrets(lang, dir, out)
	// A new machine has no plugin yet: install it, as init does.
	if ok, err := claudecode.Installed(claudecode.Exec); err == nil && !ok {
		installPlugin(&asker{out: out}, lang, out, errOut)
	}
	if len(s.WorkFolders) > 0 {
		fmt.Fprintln(out, i18n.T(lang, "restore.next", paths.Tilde(s.WorkFolders[0])))
	}
	return 0
}

// missingSecrets names the secrets of the list that this machine's keychain does not
// have, and how to store each: the backup brings their names, never their values.
func missingSecrets(lang, dir string, out io.Writer) {
	names, _ := brain.SecretNames(dir)
	var missing, unknown, locked []brain.SecretName
	for _, n := range names {
		switch keyring.Has(n.Service, n.Name) {
		case keyring.Missing:
			missing = append(missing, n)
		case keyring.Unknown:
			unknown = append(unknown, n)
		case keyring.Locked:
			locked = append(locked, n)
		}
	}
	// A locked keychain cannot say which it has: name them, say how to open it, and
	// never tell to store again what may be there.
	if len(locked) > 0 {
		fmt.Fprintln(out, i18n.T(lang, "restore.secrets.locked", len(locked), i18n.Message(lang, keyring.LockedError())))
		for _, n := range locked {
			line := "  " + n.Key()
			if n.What != "" {
				line += " · " + n.What
			}
			fmt.Fprintln(out, line)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintln(out, i18n.T(lang, "restore.secrets", len(missing)))
		listSecrets(missing, out)
	}
	// No keychain to ask (Windows, a server without one) or it would not answer: say
	// which secrets the backup names, rather than nothing.
	if len(unknown) > 0 {
		fmt.Fprintln(out, i18n.T(lang, "restore.secrets.unknown", len(unknown)))
		listSecrets(unknown, out)
	}
	// The backup brought their values too, encrypted: say how to put them back.
	if len(missing)+len(locked)+len(unknown) > 0 {
		if data, err := os.ReadFile(filepath.Join(dir, secretcopy.File)); err == nil && len(secretcopy.Parse(data)) > 0 {
			fmt.Fprintln(out, i18n.T(lang, "restore.secretcopy"))
		}
	}
}

// listSecrets names each secret, what it is for and, where known, how to store it.
func listSecrets(list []brain.SecretName, out io.Writer) {
	for _, n := range list {
		line := "  " + n.Key()
		if n.What != "" {
			line += " · " + n.What
		}
		fmt.Fprintln(out, line)
		if how := keyring.HowToStore(n.Service, n.Name); how != "" {
			fmt.Fprintln(out, "    "+how)
		}
	}
}
