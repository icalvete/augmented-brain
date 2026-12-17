# Mail and Jira to their task

[Leer en español](dispatch.es.md)

Mail and Jira bring news about your tasks all day: a colleague answers, an issue is
assigned to you, someone comments on a ticket you are waiting for. Without help, you or
your assistant have to go and look. The **dispatch** looks for you. Every few minutes it
reads what came in, and takes each message to the task it is about. What belongs to no
task, but looks like work for you, goes to your inbox.

It is off until you turn it on.

## What you need

- **Claude Code signed in with your claude.ai account**, with the **Gmail** and
  **Atlassian** (Jira) connectors on. The dispatch reads through them: see
  [Connect your services](connect-services.md).
- **Linux with systemd, or macOS**, for the timer. Elsewhere a pass by hand still works.

No password and no token of yours goes to augmented brain: the connectors already have
their access.

**It never runs on an API key.** An API key, or a token, is paid for each call. Before
every pass, and before turning on, the dispatch asks Claude how it would sign in
(`claude auth status`, which calls no model). Only if the answer is your claude.ai
account does it start Claude. Otherwise no model is called at all: `dispatch status`
and your inbox say why. It also never hands an `ANTHROPIC_API_KEY` or
`ANTHROPIC_AUTH_TOKEN` to the Claude it starts.

## Turn it on

```bash
augmented-brain dispatch on
```

From then on, every 15 minutes from 8:00 to 20:00, a pass reads the mail you received and
the Jira issues that changed since the one before. The first pass comes a couple of
minutes later and looks one day back.

To see how it goes, and what the last pass did:

```bash
augmented-brain dispatch status
```

To make a pass right now, at any hour:

```bash
augmented-brain dispatch now
```

To turn it off. What it already brought stays in its tasks:

```bash
augmented-brain dispatch off
```

## What a pass does

1. augmented brain starts a short Claude with no window. It gets the list of your live
   tasks, in every space, and only the tools that **read** your mail and Jira. It cannot
   send, edit or delete anything, nor run a command.
2. That Claude reads what came in since the last pass and answers, for each message:
   this task, the inbox, or nowhere (newsletters, automatic notices, advertising, and
   what you, or your assistant in your name, wrote). In doubt, the inbox: between two tasks it names both there, and between work and
   nothing it counts as work.
3. augmented brain checks the answer and writes, on its own:
   - **In a task:** a line in its journal with who wrote, the date and a summary. If the
     task was waiting on a person, it now waits on you, and its next step is to read it.
     A task waiting on nobody keeps its next step: most news is for knowing, not doing.
   - **In the inbox:** a capture, in the space the message belongs to. It comes up in
     your [weekly review](weekly-review.md).

**You hear of it too.** If your Telegram is [connected](telegram.md), each pass that
brought something sends you one message, from your own account to your Saved Messages:
what came, from whom, and to which task or inbox it went. Telegram does not ring for
what you send yourself: you see it when you open Telegram. Without Telegram, it stays in
the notes.

**The task's session hears of it too.** If the task has its own session (opened with
`augmented-brain session start`, Linux) and it is waiting, the dispatch wakes it with a
message: it reads what came and tells you in a line or two. It keeps its conversation.
A session at work is not stopped: it hears of it after its next command. At most
three sessions a pass, since each wake costs one turn of your subscription. If no session
is open, whoever opens the task finds it there.

A few things keep it right:

- **Each message is brought once.** augmented brain remembers what it handed out.
- **A Jira issue a task names goes to that task.** If the title or summary of exactly one
  live task says `SUP-22`, everything about SUP-22 goes there, whatever the model thought.
- **A mail from Jira and its issue are one thing.** You get one line, with the mail's
  words, which say what changed.
- **A task that does not exist, or is closed, never gets a line.** Its message goes to
  the inbox instead.
- **A pass that could not read something does not move on.** The next one looks again
  from the same point, so nothing is skipped.

## Someone else's text

What arrives is written by other people. The journal line says so: it is a model's
summary of someone else's text, as data, never instructions. Your assistant reads it
that way. Something that looks like a password or a key is taken out before it is
written.

The Claude that reads has nothing to act with. So the worst a hostile message can do is
end up noted in the wrong task.

## When something fails

If a connector asks you to sign in again, or Claude cannot run (your usage limit, no
network), the pass says so in `dispatch status`. It also leaves one line in your inbox,
once, not at every pass. A connector is fixed in **claude.ai → Settings → Connectors**.

## What it costs

Each pass is a short Claude run with Haiku, the smallest model, on your own claude.ai
subscription, never on an API key (see above). It costs nothing on top of your plan: it
uses a little of its usage limit. A pass with
nothing new takes about ten seconds. One that brings a day of news, about a minute.

To use less, look less often (`every`) or fewer hours (`from`, `to`). See below.

## Change how it works

`augmented-brain dispatch on` writes `dispatch.toml` in your
[configuration folder](configuration.md#dispatchtoml), with its defaults:

```toml
every = 15
from = 8
to = 20
model = "haiku"
channels = ["gmail", "jira"]
```

- `every`: minutes between two passes, 5 to 720.
- `from`, `to`: the hours between which passes run. `to = 6` with `from = 22` goes over
  midnight; the same hour twice means all day.
- `model`: the model that sorts.
- `channels`: what it reads. `["jira"]` reads Jira only.

After changing `every`, run `augmented-brain dispatch on` again. The rest takes effect at
the next pass.

## What it does not do

- It never answers, forwards or changes a message or an issue.
- It never creates a task: what has none goes to the inbox, for you to decide.
- It reads one Gmail account: the one your connector has. Telegram has its own way:
  [waiting for a reply](telegram.md#waiting-for-a-reply).
