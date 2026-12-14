# The panel

[Leer en español](panel.es.md)

The **panel** is a page in your browser to see and change your spaces without going
through Claude. Open it with `/brain:panel` in Claude, or from a terminal:

```bash
augmented-brain panel
```

It opens your browser on **Today**, with the space of the folder you ran it in. From a
terminal it also prints an address, in case the browser did not open (on a computer with
no screen, say). That address opens the panel **once**, within 2 minutes; run the command
again for another. When Claude runs it for you, it only opens the browser: Claude never
sees an address that opens the panel. If the browser cannot open (Claude working in the
background, a computer with no screen), it prints no address either and asks you to run
the command in a terminal of your own.

If you are connected to that computer by SSH and the browser does not open there, it also
prints the `ssh -N -L …` command that brings the panel to your own computer, with the
computer's public address when it has one. Run it on your computer, leave it running,
and then open the address.

The panel changes your notes the same way Claude does, with the same program, and they
wait for each other: you can have both open at once.

Every page starts with a few words on what it is and what it is for, and a link to its
part of this guide. Once you know your way around, **Hide this help** hides it on that
page, and **Hide it on every page** on all of them. The panel remembers it on this
computer; **What is this page?** brings it back.

## Spaces and pages

Every page says which computer it is from: **Machine** and its name, under the logo (on
a phone, in a strip under the top bar), and the same name at the start of the tab's
title. A panel opened through an SSH tunnel or from your phone looks the same as the
one of this computer; the name tells them apart.

At the side, under **Profile**, the **Space** list picks the space you are looking at.
Some pages show only that space; others show all of them, or this computer as a whole.
The menu has three blocks: **Day to day**, **Notes** and **Upkeep**. When the window is
too short for it, the side scrolls on its own, so **Stop the panel** is always within
reach. On a phone, the menu folds under the name of the page you are on; open, it shows
each block in two columns, and a shadow at its foot says there is more below.

| Page | What it is for | Shows |
|---|---|---|
| [Today](#today) | What is due and what waits on you | every space |
| [Tasks](#tasks) | See, change, open and close tasks | one space |
| [Sessions](#sessions) | Your Claude sessions, and the ones cut off | this computer |
| [Telegram](#telegram) | Your own Telegram account, for your assistant | this computer |
| [Reminders](#reminders) | Watch dates and inbox reminders | one space |
| [Inbox](#inbox) | Loose ideas, to deal with later | one space |
| [Weekly review](#weekly-review) | Empty the inbox, look at stalled tasks | one space |
| [Areas, knowledge, rules](#areas-knowledge-rules-and-people) | Read and write them; create areas | one space, plus the shared notes |
| [People](#areas-knowledge-rules-and-people) | Who is who | every space |
| [Repositories](#repositories) | Work only on this computer | every space |
| [Secrets](#secrets) | The names of your secrets | the same list in every space |
| [Backup](#backup) | Copies of your notes | every space |
| [Health](#health) | Whether the space is in order | one space |
| [Guard](#guard) | What Claude may do | this computer |
| [Versions](#versions) | Earlier configurations | this computer |
| [Help](#help) | Answers, and reporting a problem | — |
| [Profile](#profile) | Who you are, your assistant | every space |

## Today

The first page: every space at once. At the top, **Questions waiting for your answer**:
what a program asked in a task's session that runs in the background, with **Accept**
and **Decline**. The session goes on without it until you answer, and hears of your
answer within a few seconds (see
[When a program asks a question](task-sessions.md#when-a-program-asks-a-question)).
Then, for each space:

- what is due in the next 7 days;
- the tasks waiting on you (the parked ones in one line);
- how many captures wait in the inbox;
- whether the weekly review is due;
- the sessions that were cut off, each with **Keep it in the notes** and **Mark as
  reviewed** (see [Sessions](#sessions));
- notes with problems.

Below, **Repositories**: those your open tasks name in `repos:` that hold changes not
committed or commits not pushed. That is work that is only on this computer. One whose
tasks are all parked (or left for some day) is marked "forgotten?", here and on the
whole map; a clean one never is. A branch never pushed counts only if the repository has
a remote (a copy on a server, such as GitHub) to push it to. **See all repositories**
leads to the whole map.

## Tasks

Grouped by area and [in order of priority](tasks.md#what-goes-first), with their status, their deadline and importance when they have them, and their next step. Filters
show only those waiting on you, under way, parked, untouched, or waiting on one person.
A task nobody has changed for 14 days is marked "untouched N days". At the end, folded,
the tasks left for **Someday** and the **Closed** ones.

Open one. Its essentials come first, then its steps and what you can do with it: write in
its journal, change its title, status, next step, importance or deadline, tick its steps, park it or close it.
Under **Correct, move or remove steps**, fix a step's text, move it up or down, or take it
out of the plan. Each watch date can move to another day or go. The journal says what
changed: an old title, a step taken out, a date moved. Below,
the other sections folded, and the journal newest first. You can open new tasks too. If a
status skips phases, the journal names them. When a task waits on a person you have a
note of, "waits on" leads to them.

Closing a task here does what closing it in a session does: if the task has a session of
its own, that session ends once it finishes its answer, and its worktree goes when it
holds nothing of its own.

To open a closed task again, find it under **Closed**, open it and use **Open it again**:
choose its phase, say what comes next and, if you like, why. Its journal says it was
reopened from the panel, with your reason.

When you save a task, only what you changed on the page is saved. If Claude changed
something else in the meantime, that stays. A step is ticked, corrected, moved or
removed only if it still says what the page showed.

## Sessions

Your Claude sessions on this computer, from the last 30 days. It is in the menu, under
**Day to day**; **Health** and a cut-off session on **Today** also lead to it.

- Those that did not end (closed by force, or cut off when the computer went down) show
  what was said after the last journal entry. Keep it in the notes (it goes to
  `archive/sessions/` with a line in the task's journal) or mark it as reviewed.
- Those running now, and those that ended, with how much disk their transcripts take
  (the files where Claude Code keeps each conversation). You can delete the transcript of
  an ended session; that session can then no longer be resumed.

## Reminders

The watch dates of your tasks (closed ones too) and the inbox reminders: overdue first,
then the next 30 days. Mark one done, or add a watch date to a task. To move a date or
take it out, open its task. A reminder that
belongs to no task is a capture with a date: make it in the [Inbox](#inbox).

## Inbox

Capture an idea, with a date to be reminded if you want one. Mark one as dealt with, or
make it a task. **Correct** changes a capture's text or its reminder (empty removes it);
its date stays, and so does the space it came from.

## Weekly review

The [weekly review](weekly-review.md), on a page. Each capture becomes a task, a
reference or a lesson, or is dropped. Each task untouched for two weeks goes on as it
is, or goes to some day (or you open it to close it). With more than 3 important
tasks, each can lose its mark. What you decide is noted as you go,
and kept in the review's record when you finish.

## Areas, knowledge, rules and people

Knowledge and rules show the space's own and the shared ones, marked "shared". You can
write them here too. **New rule** and **New reference or lesson** create one, in this
space or shared by every space. On a rule, reference or lesson's page, **Edit** changes
its title, summary, area and text (Markdown); the version it replaces is kept in
`archive/`. If the note changed since the page was shown, nothing is overwritten: reload
and try again. **Retire** moves it to `archive/` with why, so it is never loaded again: a
retired rule no longer reaches your sessions. Nothing is deleted.

A rule changes what every session follows. If you chose to be asked first
(`memory_trust = "ask"`, on the [Guard](#guard) page), these forms show a box to tick
before a rule is saved, changed or retired. This works through the
[remote panel](panel-remote.md) too, with its own sign-in.

You can create areas and change an area's title and summary.

People are listed once, with a badge for each space they are in. A new person starts in
the space you are in. A person's page is one form: the name stays (a new name would be a
new person), then a role and other names for each space, then a list of details. Each
detail has a box per space; tick where it should show. Empty a detail's text to remove it.
A detail with no box ticked is not saved, and the page says so next to it. There is always
an empty row at the end to add one, and "Another detail" reloads the page with one more
(save first: it does not keep what you typed). The page also shows the tasks that wait on
them and those that link to them.

## Repositories

Your map of repositories: every git repository in the work folders of each space, up to
three folders down. It skips folders inside another repository, hidden folders,
`node_modules` and `vendor`. They are grouped by space, those with work pending first.

For each one: its branch, where it pushes (as `host/owner/name`, never with a password),
files changed, commits not pushed, the open tasks that name it, and one line of yours on
what it is. Write that line right there. It is kept in the space's notes, in the
reference "Repositories" (`knowledge/ref-repositories.md`), so the backup keeps it.
Claude can write it too.

The panel only reads your repositories. Git runs without taking locks, so it never gets
in your way, and it never asks for a password. It only runs inside the work folders, and
links to folders outside them are not followed.

## Secrets

The names of the secrets you keep in your system keychain (where your computer keeps
passwords), never their values. Each one as `service/name`, what it is for, and which
tasks name it. So you know which there are, and a new machine knows which to ask you for.

**Check the keychain** says whether each one is on this computer. It asks `secret-tool` on
Linux and `security` on macOS; elsewhere it cannot tell. It asks only when you click,
because a locked keychain asks you for its password. When the keychain lacks one, the
page shows the command that stores it (that command asks you for the value). When the
keychain cannot be asked (on Linux with no desktop session, or a locked keychain on
macOS), the secret shows "cannot tell here", not missing: check it there before storing
it again. When the keychain is locked (a Linux computer with no desktop, after a reboot),
the page says so at the top, with a line that opens it, and checking marks each secret
"keychain locked": open it, then check again.

You can add a name, or take one off the list (the secret stays in the keychain). Anything
that looks like a value is refused. The list is the same in every space, and lives in
`secrets.toml` (see [Configuration](configuration.md#secretstoml)).

## Backup

Whether the notes of each space have a copy elsewhere, in a private repository, so they
survive if this computer breaks. A space with no backup says so in red.

- For a space with a backup: how the last copy went, where it goes, the last copies
  with the date and the computer that made them, and **Back up now**. The copy runs in
  the background and takes a few seconds; reload the page to see how it went. It also
  runs by itself every time a session ends.
- Each copy shows **What it changed**, note by note, with the lines. **Go back to this
  copy** shows first what would change in your notes now, and asks for a box and the
  space's name. What you had is kept as a copy first, so it can be undone. See [Go back
  to a copy](backup.md#go-back-to-a-copy).
- For a space with none: **Set it up on my GitHub** makes a private repository called
  `augmented-brain-<space>` in your GitHub account and the first copy. It needs the
  GitHub command line, `gh`, which the installer offers. If `gh` has not entered your
  account yet, the page gives you a short code to type at github.com/login/device; then
  press the button again. A repository of that name with notes in it (another computer's
  backup) is left alone: the copy goes to one named after this computer, and the page says
  so.
  **I already have a private repository** takes its address instead.
- For your shared notes, when they have a backup: how their last copy went, and which
  computer is the [primary](backup.md#one-primary-computer). Below, the proposals from
  your other computers, with **What it proposes**. On the primary one, each has
  **Apply** and **Drop**; on the others, they are only shown.
- **Bring the notes back on another computer** shows the command to run there. Restoring
  is never done from the panel: it is for a computer that does not have the notes yet.

Moving a backup that exists somewhere else is done in a terminal, with `augmented-brain
backup setup`. From another device the page only shows. See [Backup](backup.md).

## Health

The space's notes folder and work folders, whether it is the default space, notes that
are not valid, repositories that notes point at and that are no longer on this computer,
the index, the last backup, the last weekly review, and a link to the space's
[Sessions](#sessions).

## Guard

Every list the guard answers to, in one page, to read and change:

- **Where augmented brain acts**: on the whole computer (as it comes), or only in your
  spaces. Choosing your spaces asks you to tick that you understand what the guard stops
  watching outside them. [Outside every space](spaces.md#outside-every-space) tells it.
- **Untouchable repositories**, where Claude never commits, pushes or merges. Removing one
  warns that the other lists decide again for it (if one lets Claude commit and push
  there, it will), and asks you to type the folder's name.
- **Repositories** where Claude commits and pushes without asking, and where it asks you
  each time: one list each, with every space's repositories and the space each belongs
  to, and a form to add (you choose the space) or remove. Adding to the first warns what
  it allows and asks you to tick that you understand.
- **Root exceptions**, with the date each ends (the ones that ended are marked). Adding
  one warns what it allows and asks you to type the machine's name again. The date
  cannot have passed and is 30 days ahead at most. From another device, ask Claude
  instead: it adds the exception after you confirm (see
  [Root on one machine, for a while](guard.md#root-on-one-machine-for-a-while)).
- **Production profiles** and **untouchable machines**.
- **The model of your sessions** (`preferred_model` in `session.toml`): when a session
  answers with another one, Claude tells you. Below it, what Claude Code said about its
  model at the last session start.
- **What the assistant saves on its own** (`memory_trust` in `session.toml`): whether
  Claude saves a rule, your profile and additions to the guard's lists and you are told,
  or asks you first. [The guard](guard.md#asking-before-claude-saves-a-rule) tells it.
- The files Claude cannot change on its own.

How it behaves:

- Each setting says how it is now. The forms to add or change are folded away under
  their title (**Add a repository**, **Change**…): click it to open one. One that could
  not be saved comes back open, with what you typed and the error.
- A repository whose folder is not on this computer is saved anyway, and the list says
  so next to it: most often its name was typed wrong.
- Your comments in `config.toml` stay where they are.
- If the lists are not the ones you last saw (something changed them outside this page),
  a notice says what was added and what was removed, list by list, compared with the
  lists you last accepted. When those are no longer among the kept versions, it says so.
- Then a button, **I have seen them, accept**. Until you press it, or start a new session, a commit, push
  or merge that the lists allow asks you first.
- Whatever you change or accept here, Claude Code tells you in your open sessions, after
  the next answer or message, in a line that starts with "augmented brain · the guard's
  lists". If you did not do it, look here.
- Claude cannot open this page: it never sees the panel's address, and the guard denies
  it the panel's key.
- From another device the page only shows. The lists decide what Claude may do on this
  computer, so they change only from this computer's panel.

How each list works is in [The guard](guard.md).

## Telegram

Connects your own Telegram account, as one more device of it, so your assistant can read
a chat when a task needs it and write from your account. What it is, and its risks, are
in [Telegram (your account)](telegram.md). The page goes step by step:

1. **Download the Telegram program**: about 6 MB, once, from the release of your version,
   checked against its checksums. If the keychain still holds your session, the page says
   so: download it and you are connected again, with no QR code.
2. **Your application**: the steps to make it at my.telegram.org, and a form for its
   `api_id` and `api_hash`. **Save and show the QR code** keeps them in this computer's
   keychain, never in a file.
3. **The QR code**: scan it on your phone, in Telegram → Settings → Devices → Link
   Desktop Device. It changes about every 30 seconds, and the page follows it. **Cancel**
   stops waiting. After 5 minutes it stops by itself: **Show the QR code** starts again.
4. **The two-step password**, if your account has one. It goes to Telegram once and is
   kept nowhere.
5. **Connected**, with your name. Start a new Claude session to use it.

Connected, **Disconnect** ends the session in Telegram (**augmented brain (<computer name>)**
leaves Settings → Devices) and takes it out of the keychain. Tick **Also forget the
application** to take the `api_id` and `api_hash` out too. It asks you to tick that you
mean it.

From another device the page only shows whether it is connected: connecting and
disconnecting are done only on this computer, because the session is your whole account.
On Windows the page says it is not supported yet.

## Versions

The last 10 versions of your configuration (spaces, guard, remote access,
session settings, profile and your secrets' names),
kept only on this computer, newest first, with when and who changed it. **What it
changed** shows the lines of each one; **Go back to this one** makes it the
configuration again, keeping the one you had as a version first. It asks you to tick a
box, and warns first when the guard's lists would change, with what. Afterwards, Claude
Code tells you in your open sessions what changed in the lists, and also in what
Claude saves on its own, the model you expect or remote access. They are never in
the backup: your notes are, with their own history. From another device
the page only shows. See [Configuration versions](config-history.md).

## Help

First, a reminder that you can ask Claude: in a session, ask in your own words how to do
something, and it answers with the guides of the version you have installed. With
`/brain:help` and no question, it proposes your next step.

Then links to the answers on this website, in your language. And a way to tell us about a
problem or propose an idea on GitHub (the website where the project lives; you need a
free account there).

Click **Report a problem on GitHub**. The panel runs the health check (what
`augmented-brain doctor` says) at that moment. Then it opens GitHub's form in a new tab,
with the version, your system and that check filled in.

Before it opens, the panel takes out what is personal: your home folder (shown as `~`),
your notes and work folders, e-mail addresses, the names of your spaces, this
computer's name and its Tailscale name, untouchable machines, production AWS profiles,
and any line that looks like a password or a key.
You write what happened, and read the rest: change or delete what you prefer not to
share. Nothing is sent until you press GitHub's submit button. To be honest about it:
the text travels to GitHub inside the page's address as soon as it opens, so GitHub can
see it then, even if you never submit.

## Profile

At the top of the side, above the space list (on a phone, last in the menu). Who you are
and how you like to work: the same profile every space uses.

Under **Your assistant** you can give Claude a name and a personality. Every session
starts with them. They change how it talks, never the rules, the guard or its honesty.
With a name, every session asks Claude to sign the emails it writes in your name with
that name and, under it, a line such as "Ana's assistant (AI, Claude)", so whoever reads
it knows no person wrote it. The program writes that line, not you, so you cannot leave
it out; Claude is the one who adds it to the email. The page shows the signature. Leave
both fields empty for no name and no personality.

## Search and reading notes

The **search** box at the side looks through the notes of every space and the shared
ones (titles, summaries and text), each space's inbox, and the journals moved out of long
tasks into `archive/journals/`. Something shows up when it holds every word, in any case,
with accents or without, and the words are marked. A result from another space says which
space; one from an archived journal leads to its task. What matches in its title comes
first, then what is in the space you are in.

Notes read as text, not as raw Markdown (the plain-text format notes are
written in): headings, lists, tables, code and links. A
`[[link]]` to another note takes you to it. If a note changes on disk while its page is
open (Claude wrote in it, say), the page tells you, with a link to see it as it is now.

## Made to stay yours

- It runs **only while you use it**. After 30 minutes without use it stops by itself.
  Typing in one of its forms counts as use, so a long text is not left without a panel
  to save it in; a tab left open does not count. To stop it now: `augmented-brain panel stop`, or the link at the bottom of the page.
- It works **only on this computer**. Other machines on your network cannot reach it.
  To open it from your phone or another computer of yours, use
  `augmented-brain panel remote`: see [The panel from another device](panel-remote.md).
- The address you get opens it **once**. The panel then takes your browser to its
  pages, whose address carries a **key**, made new each time the panel starts. Without
  it the panel answers nothing, so another program or web page on your computer cannot
  use it. Treat the address of the pages like a password: do not share it. It stops
  working when the panel stops. If something else used your link first, your browser
  says "This link was already used" instead of opening: you know.
- On Linux the browser gets a small file, readable only by you, that takes it to the
  address, instead of the address itself: what a program is started with can be read by
  every user of the computer. When your default browser is a snap or a flatpak (the
  Firefox that comes with Ubuntu is a snap), it cannot read that file, and gets the
  address as before; so do the browsers of macOS.
- It loads **nothing from the internet**: no fonts, no statistics. It works offline. A
  note cannot put HTML or scripts of its own in the page. The links of the Help page go to
  the website only when you click them.
- Checking whether a note changed does not count as using the panel: a tab left open
  does not keep it running.
