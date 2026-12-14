package main

import (
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/icalvete/augmented-brain/internal/config"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/state"
)

// minQuestionEvery keeps a watch from reading the questions file too often.
const minQuestionEvery = time.Second

func watchQuestionFlags(errOut io.Writer) (*flag.FlagSet, *watchOpts) {
	o := &watchOpts{}
	fs := flag.NewFlagSet("watch question", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.DurationVar(&o.max, "max", 12*time.Hour, "the longest it waits")
	fs.DurationVar(&o.every, "every", 5*time.Second, "how often it looks")
	return fs, o
}

// questionWatch is `watch question ID`: it waits until the user answers, in the
// panel, the question an MCP server asked in a task session (hook.Elicitation), and
// says the answer. It only waits: nothing here can answer the question, so the
// assistant that runs it can never say yes in the user's place.
func questionWatch(args []string, out, errOut io.Writer) int {
	l := userLanguage()
	fs, o := watchQuestionFlags(errOut)
	rest, ok := parseArgs(fs, args, 1, errOut)
	if !ok || len(rest) != 1 || rest[0] == "" || o.max <= 0 || o.every < minQuestionEvery {
		fmt.Fprintln(errOut, i18n.T(l, "usage.watch.question"))
		return 2
	}
	id := rest[0]
	cfgDir, err := config.Dir()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if c, err := config.Load(cfgDir); err == nil {
		l = c.Language
	}
	deadline := watchNow().Add(o.max)
	for {
		q, found := state.QuestionByID(cfgDir, id)
		switch {
		case !found:
			fmt.Fprintln(out, i18n.T(l, "watch.question.gone", id))
			return 1
		case q.Answer == state.Accept:
			fmt.Fprintln(out, i18n.T(l, "watch.question.yes", id, q.Server))
			return 0
		case q.Answer == state.Decline:
			fmt.Fprintln(out, i18n.T(l, "watch.question.no", id, q.Server))
			return 1
		case !watchNow().Before(deadline):
			fmt.Fprintln(out, i18n.T(l, "watch.question.max", id, o.max))
			return 1
		}
		watchSleep(o.every)
	}
}
