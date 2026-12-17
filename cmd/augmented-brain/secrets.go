package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/icalvete/augmented-brain/internal/brain"
	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/keyring"
	"github.com/icalvete/augmented-brain/internal/runlimit"
	"github.com/icalvete/augmented-brain/internal/secretcopy"
)

// The encrypted copy and the keychain, as variables: tests never touch the keychain of
// the computer running them.
var (
	copyPassphrase = secretcopy.Passphrase
	copyOn         = secretcopy.On
	copyOff        = secretcopy.Off
	copyRefresh    = secretcopy.Refresh
	copyRecover    = secretcopy.Recover
	copyNow        = time.Now
)

// minPassphrase is the shortest passphrase secrets copy on takes.
const minPassphrase = 12

// secretsMine is the flag of secrets copy now: this keychain's values win.
const secretsMine = "mine"

// cmdSecrets answers augmented-brain secrets copy [on | off | now] and secrets restore.
func cmdSecrets(args []string, in io.Reader, out, errOut io.Writer) int {
	c, ok := loadConfig(errOut)
	if !ok {
		return 1
	}
	l := c.Language
	usage := func() int {
		fmt.Fprintln(errOut, i18n.T(l, "usage.secrets"))
		return 2
	}
	if len(args) == 0 {
		return usage()
	}
	switch runtime.GOOS {
	case "linux", "darwin", "freebsd", "openbsd":
	default:
		fmt.Fprintln(errOut, i18n.T(l, "secrets.unsupported"))
		return 1
	}
	ask := newAsker(in, errOut)
	switch {
	case args[0] == "restore" && len(args) == 1:
		return secretsRestore(c, ask, out, errOut)
	case args[0] != "copy":
		return usage()
	case len(args) == 1:
		return secretsStatus(c, out, errOut)
	case args[1] == "on" && len(args) == 2:
		return secretsCopyOn(c, ask, out, errOut)
	case args[1] == "off" && len(args) == 2:
		if _, err := copyPassphrase(); errors.Is(err, secretcopy.ErrOff) {
			fmt.Fprintln(out, i18n.T(l, "secrets.copy.wasoff"))
			return 0
		}
		if err := copyOff(); err != nil {
			fmt.Fprintln(errOut, i18n.Message(l, err))
			return 1
		}
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.off", filepath.Join(c.Dir, secretcopy.File)))
		return 0
	case args[1] == "now":
		fs := flag.NewFlagSet("secrets copy now", flag.ContinueOnError)
		fs.SetOutput(errOut)
		mine := fs.Bool(secretsMine, false, "this computer's values win over those another computer copied")
		if _, ok := parseArgs(fs, args[2:], 0, errOut); !ok {
			return 2
		}
		return secretsRefresh(c, *mine, out, errOut)
	}
	return usage()
}

// secretsCopyOn asks for a passphrase twice, keeps it in the keychain and makes the
// first copy.
func secretsCopyOn(c *config.Config, ask *passAsker, out, errOut io.Writer) int {
	l := c.Language
	if _, err := copyPassphrase(); err == nil {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.wason"))
		return secretsRefresh(c, false, out, errOut)
	} else if !errors.Is(err, secretcopy.ErrOff) {
		fmt.Fprintln(errOut, i18n.Message(l, err))
		return 1
	}
	fmt.Fprintln(out, i18n.T(l, "secrets.copy.intro"))
	pass, err := ask.ask(i18n.T(l, "secrets.ask"))
	if err != nil || len(pass) == 0 {
		fmt.Fprintln(errOut, i18n.T(l, "secrets.ask.none"))
		return 1
	}
	if len([]rune(string(pass))) < minPassphrase {
		fmt.Fprintln(errOut, i18n.T(l, "secrets.ask.short", minPassphrase))
		return 1
	}
	again, _ := ask.ask(i18n.T(l, "secrets.ask.again"))
	if !bytes.Equal(pass, again) {
		fmt.Fprintln(errOut, i18n.T(l, "secrets.ask.different"))
		return 1
	}
	// One passphrase for every computer: the one that opens what is there already.
	if data, err := os.ReadFile(filepath.Join(c.Dir, secretcopy.File)); err == nil {
		if open, closed := secretcopy.NewKeys(pass).Newest(secretcopy.Parse(data)); len(open) == 0 && len(closed) > 0 {
			fmt.Fprintln(errOut, i18n.T(l, "secrets.copy.otherphrase"))
			return 1
		}
	}
	if err := copyOn(pass); err != nil {
		fmt.Fprintln(errOut, i18n.Message(l, err))
		return 1
	}
	fmt.Fprintln(out, i18n.T(l, "secrets.copy.on"))
	return secretsRefresh(c, false, out, errOut)
}

// secretsRefresh brings the copy up to date now and says what it holds.
func secretsRefresh(c *config.Config, mine bool, out, errOut io.Writer) int {
	l := c.Language
	st, err := copyRefresh(c.Dir, mine, copyNow())
	switch {
	case errors.Is(err, secretcopy.ErrOff):
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.status.off"))
		return 1
	case keyring.IsLocked(err):
		fmt.Fprintln(errOut, i18n.T(l, "secrets.copy.locked", i18n.Message(l, err)))
		return 1
	case err != nil:
		fmt.Fprintln(errOut, i18n.T(l, "secrets.copy.failed", i18n.Message(l, err)))
		return 1
	}
	fmt.Fprintln(out, i18n.T(l, "secrets.copy.done", st.Copied, filepath.Join(c.Dir, secretcopy.File)))
	copyWarnings(l, st, out)
	return 0
}

// copyWarnings names what the last refresh could not copy.
func copyWarnings(l string, st secretcopy.State, out io.Writer) {
	if len(st.NotThere) > 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.notthere", strings.Join(st.NotThere, ", ")))
	}
	if len(st.Differ) > 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.differ", strings.Join(st.Differ, ", ")))
	}
}

// secretsStatus says whether the copy is on here, when it was last brought up to date
// and which secrets of the list it lacks. It changes nothing.
func secretsStatus(c *config.Config, out, errOut io.Writer) int {
	l := c.Language
	if _, err := copyPassphrase(); errors.Is(err, secretcopy.ErrOff) {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.status.off"))
	} else if err != nil {
		fmt.Fprintln(errOut, i18n.Message(l, err))
	} else {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.status.on"))
	}
	if st, ok := secretcopy.LastState(c.Dir); ok {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.last", st.Done.Local().Format("2006-01-02 15:04"), st.Copied))
		copyWarnings(l, st, out)
	} else {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.never"))
	}
	if lacks := notInCopy(c.Dir); len(lacks) > 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.copy.missing", strings.Join(lacks, ", ")))
	}
	return 0
}

// notInCopy is the secrets of the list that have no line in the copy. The names are in
// clear in it, so no passphrase is needed.
func notInCopy(cfgDir string) []string {
	data, _ := os.ReadFile(filepath.Join(cfgDir, secretcopy.File))
	in := map[string]bool{}
	for _, line := range secretcopy.Parse(data) {
		in[line.Key] = true
	}
	names, _ := brain.SecretNames(cfgDir)
	var out []string
	for _, n := range names {
		if !in[n.Key()] {
			out = append(out, n.Key())
		}
	}
	return out
}

// secretsRestore asks for the passphrase and puts back in the keychain every secret of
// the copy it lacks.
func secretsRestore(c *config.Config, ask *passAsker, out, errOut io.Writer) int {
	l := c.Language
	path := filepath.Join(c.Dir, secretcopy.File)
	if data, err := os.ReadFile(path); err != nil || len(secretcopy.Parse(data)) == 0 {
		fmt.Fprintln(errOut, i18n.T(l, "secrets.restore.none", path))
		return 1
	}
	pass, err := ask.ask(i18n.T(l, "secrets.ask"))
	if err != nil || len(pass) == 0 {
		fmt.Fprintln(errOut, i18n.T(l, "secrets.ask.none"))
		return 1
	}
	r, err := copyRecover(c.Dir, pass)
	if errors.Is(err, secretcopy.ErrPassphrase) {
		fmt.Fprintln(errOut, i18n.T(l, "secrets.restore.wrong"))
		return 1
	}
	if len(r.Stored) > 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.restore.stored", strings.Join(r.Stored, ", ")))
	}
	if len(r.Already) > 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.restore.already", strings.Join(r.Already, ", ")))
	}
	if len(r.Closed) > 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.restore.closed", strings.Join(r.Closed, ", ")))
	}
	if err != nil {
		fmt.Fprintln(errOut, i18n.Message(l, err))
		return 1
	}
	if len(r.Stored)+len(r.Already)+len(r.Closed) == 0 {
		fmt.Fprintln(out, i18n.T(l, "secrets.restore.nothing"))
		return 0
	}
	if _, err := copyPassphrase(); errors.Is(err, secretcopy.ErrOff) {
		fmt.Fprintln(out, i18n.T(l, "secrets.restore.after"))
	}
	return 0
}

// passAsker reads a passphrase a line at a time. In a terminal, what is typed is not
// shown (stty -echo); from a pipe, it is read as it comes.
type passAsker struct {
	in       *bufio.Reader
	terminal *os.File // the terminal, or nil
	prompt   io.Writer
}

func newAsker(in io.Reader, prompt io.Writer) *passAsker {
	a := &passAsker{in: bufio.NewReader(in), prompt: prompt}
	if f, ok := in.(*os.File); ok {
		if fi, err := f.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
			a.terminal = f
		}
	}
	return a
}

// ask shows prompt and gives the line typed, without its line end.
func (a *passAsker) ask(prompt string) ([]byte, error) {
	fmt.Fprint(a.prompt, prompt)
	if a.terminal != nil && a.stty("-echo") == nil {
		// Echo comes back also when the person gives up with Ctrl-C.
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt)
		done := make(chan struct{})
		go func() {
			select {
			case <-stop:
				_ = a.stty("echo")
				fmt.Fprintln(a.prompt)
				os.Exit(130)
			case <-done:
			}
		}()
		defer func() {
			close(done)
			signal.Stop(stop)
			_ = a.stty("echo")
			fmt.Fprintln(a.prompt)
		}()
	}
	line, err := a.in.ReadBytes('\n')
	if err != nil && !(errors.Is(err, io.EOF) && len(line) > 0) {
		return nil, err
	}
	line = bytes.TrimSuffix(line, []byte("\n"))
	return bytes.TrimSuffix(line, []byte("\r")), nil
}

func (a *passAsker) stty(arg string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := runlimit.Command(ctx, "stty", arg)
	cmd.Stdin = a.terminal
	return cmd.Run()
}
