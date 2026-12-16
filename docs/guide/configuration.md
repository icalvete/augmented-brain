# Configuration

[Leer en español](configuration.es.md)

The installer writes the configuration for you, and Claude adds to it when you ask
("`shop-prod` is production"). To change what the guard lets through (a repository where
Claude may commit, a root exception, a machine not to touch), use the panel's **Guard**
page: it explains each list and keeps the guard in step. Open the files by hand only for
the rest, such as a new work folder. See [What Claude may change](#what-claude-may-change).

## Where it is

One folder per computer, the **configuration folder**:

- Linux and macOS: `~/.config/augmented-brain/` (or `$XDG_CONFIG_HOME/augmented-brain/`).
- Windows: `%APPDATA%\augmented-brain\`.
- Anywhere else, if you set `AB_CONFIG_DIR`.

Inside it, `config.toml` holds the settings. It is a **TOML** file: `name = value` lines,
and a `[section]` heading for each space. Lines starting with `#` are comments; the
program keeps them when it changes the file, also inside a list that takes many lines.

## The files

| File | What it holds | Who writes it | In the backup |
|---|---|---|---|
| `config.toml` | Your spaces, the language and the guard's lists | The installer, `space add`, `backup setup`, the Guard page, `safety_save` (only adds) | Each space's own section, in that space's backup. The lists for the whole computer, never |
| `guard.toml` | Repositories Claude never touches, and where augmented brain acts | The Guard page, and the installer the first time (`reach`) | No |
| `session.toml` | The model you expect and whether Claude asks before saving a rule | The Guard page | No |
| `secrets.toml` | The names of your secrets, never their values | `secret_name_save`, the Secrets page | Yes, in the default space's backup, or in the shared notes' repository when they have one |
| `remote.toml` | Remote access | `remote install` and `remote uninstall` | No |
| `profile.md` | Your profile | `profile_save`, the Profile page | Yes, in the default space's backup, or in the shared notes' repository when they have one |
| `shared.toml` | The repository of the shared notes, to keep them in step with your other computers | `backup setup --shared` | No |
| `machine.toml` | This computer's name, for its backups and remote sessions | `computer name` | No |
| `dispatch.toml` | How the dispatch of mail and Jira works | `dispatch on` | No |

Why so many files: a program before the one that added a setting refuses a setting of
`config.toml` it does not know, but ignores a file it does not know. So each new kind of
setting got its own file, and an earlier version still reads your configuration.

The lists for the whole computer (production profiles, untouchable machines, root
exceptions) stay out of backups, because they may name your work's machines. After a
restore on a new machine, the next session offers to ask you for them again.

## An example

```toml
# ~/.config/augmented-brain/config.toml
language = "en"
default_space = "personal"
production_aws_profiles = ["shop-prod", "shop-prod-eu"]
untouchable_hosts = ["db01", "backup.example.com"]
root_ask = ["web02 until 2026-12-31"]

[spaces.work]
memory = "~/augmented-brain/work/notes"
work_folders = ["~/augmented-brain/work", "~/code"]
backup = "git@gitlab.com:lucia/brain-work.git"
git_allowed_repos = ["~/code/blog", "~/code/blog-*"]
git_ask_repos = ["~/code/shop"]

[spaces.personal]
memory = "~/augmented-brain/personal/notes"
work_folders = ["~/augmented-brain/personal"]
backup = "https://github.com/lucia/augmented-brain-personal.git"
```

Paths may start with `~`, your home folder. The program reads the file every time it
runs, so a change counts at once.

## Settings for the whole computer

These go at the top, before any `[spaces.…]` heading.

- `language`: the language the program speaks to you, `en` or `es`: its messages and the
  guard's reasons. Default `en`. The installer asks it; change it here whenever you like.
  It counts at once. Folders and notes already made keep their names and language.
- `default_space`: the space used outside every work folder, such as the scratch folder
  the desktop app opens a new session in. Its backup carries your profile and the shared
  notes. Optional; with two spaces or more, `init` and `space add` set it.
- `production_aws_profiles`: AWS profiles that reach production. The guard asks you
  before any command that uses one, in every space, except an `aws` command that only
  reads. See [The guard](guard.md).
- `untouchable_hosts`: machines not to touch without asking. The guard asks before
  `ssh`, `scp`, `rsync`, `sftp`, `mosh`, `sshfs` and `autossh` to them, in every space.
  Names match ignoring case, and a short name matches the full one (`db01` and
  `db01.example.com`).
- `root_ask`: temporary exceptions for root, one machine each, written `"<host> until
  <date>"`. The date is a day (`2026-12-31`, which lasts to its end, in UTC) or a time
  (`2026-12-31T23:59Z`). Until then, the guard asks you before a command as root on that
  machine, instead of stopping it. The date is required. A new one, from the panel or
  from Claude, ends within 30 days. See
  [Root on one machine, for a while](guard.md#root-on-one-machine-for-a-while).
- `format`: the version of the configuration folder. The program writes it when a new
  version needs it; never change it by hand. Without it, it is 1.

## Settings of each space

Each space is a section, `[spaces.<name>]`. Together they are the `spaces` of the file.
The name is lowercase letters, digits and dashes, starting with a letter. A file with no
space at all is an error: there must be one. A name written by hand may hold more (capital
letters, accents, dots, underscores), but never a space, a slash, a line break or a sign
such as `&` or `%`: the name goes into file names and services, so the file does not load,
and the error says how to rename it. Remote access asks for a plain ASCII name.

- `memory`: the space's notes folder. Required.
- `work_folders`: the folders that pick this space when you open Claude in them, or in a
  folder inside them. When work folders are nested (`~/code` in one space,
  `~/code/shop` in another), the deepest one wins. See [Spaces](spaces.md).
- `backup`: the address of the space's private git repository. `backup setup` writes it.
  Without it, the space is not backed up.
- `git_allowed_repos`: repositories where Claude may commit, push and merge a pull
  request without asking. Claude must name the repository in the command
  (`git -C ~/code/blog push`, `cd ~/code/blog && gh pr merge 12`): the folder the session
  is in does not count on its own. The last part of a path may hold a `*`, which matches
  one folder. A git worktree of a listed repository counts as it. See
  [Let Claude commit in a repository](guard.md#let-claude-commit-in-a-repository).
- `git_ask_repos`: the same, but the guard asks you each time. A repository in both
  lists asks.
- `production_aws_profiles` and `untouchable_hosts`: older versions kept these per space.
  They still work there, and the guard joins them with the top-level lists. New ones go
  at the top.

The repository lists of every space count together: a repository listed in one space is
let through from a session in any of them.

## What Claude may change

Claude never edits these files on its own: the guard asks you first. Three tools write
to `config.toml`:

- `safety_save` adds production profiles and untouchable machines. Adding only makes the
  guard ask more, so lists you had accepted stay accepted.
- `root_exception_save` adds a root exception to `root_ask`, or takes one out. Adding
  always asks you first, whatever `memory_trust` says.
- `backup_setup` writes a space's `backup`, only for the repository it creates in your
  GitHub account, and never moves an existing backup elsewhere.

To take anything else out of the guard's lists, or to let Claude do more, use the panel's
**Guard** page. You can edit the files by hand too, but then the guard sees lists you
have not accepted: every commit, push or merge they would let through asks you, and so
does every `aws` command and every connection to another machine, until you accept them
in the Guard page or start a new session. See
[Only you change the guard's lists](guard.md#only-you-change-the-guards-lists).

## When it cannot be read

If the file has a mistake, the program says which line. A setting it does not know is an
error too, named in the message. If the file was written by a newer version, the program
says to update instead. A file with a mistake is told in the system's language (or
`AB_LANGUAGE`), since its own `language` cannot be read. Everything else is told in the
file's `language`: an unknown setting, a newer version, a space with no `memory`, a
`default_space` that is not a space. If `language` itself is wrong, the system's.

While the file cannot be read, the guard does not know your lists. So it asks you before
every `aws` command and every connection to another machine (`ssh`, `scp`, `rsync`,
`sftp`, `mosh`, `sshfs`, `autossh`). `augmented-brain doctor` tells you what is wrong.

To go back to a version that worked, run `augmented-brain config history` and then
`augmented-brain config restore <number>`: both work while the file is broken. See
[Configuration versions](config-history.md).

## `secrets.toml`

Next to `config.toml`, `secrets.toml` names the secrets you keep in your system
keychain, never their values:

```toml
secrets = ["telegram/alerts-bot: alerts to my phone", "smtp/newsletter: sending the newsletter"]
```

Each entry is `service/name: what it is for`. The service and the name are single words,
as the keychain knows them. Claude adds to it with the tool `secret_name_save`, and the
panel's Secrets page lists it. A value is refused. Every session starts with the list,
so Claude knows which secrets there are before saying one is missing. 0.6.0 kept the list
in `config.toml` as `secrets`; `check` and the session start move it here.

## `guard.toml`

Next to `config.toml`, `guard.toml` holds what the guard never allows:

```toml
untouchable_repos = ["~/work/core", "~/work/cli-*"]
reach = "spaces"
```

- `untouchable_repos`: repositories where Claude never commits, pushes or merges,
  whatever `git_allowed_repos` and `git_ask_repos` say. For the whole computer. Same form
  as those lists (`~`, a `*` in the last part, worktrees count).
- `reach`: where augmented brain acts. `"machine"` (or no line, the default): in every
  Claude Code session of the computer. `"spaces"`: only in the folders of your spaces;
  a session outside them gets no memory and no notices, and the guard only protects its
  own files, your home folder and what your lists name. See
  [Outside every space](spaces.md#outside-every-space). Change it on the panel's Guard
  page: written here by hand, it counts only once you accept it there, and until then
  augmented brain acts on the whole computer.
- `remote_devices`: the devices of your Tailscale network (by their stable id, which a
  rename does not change) whose remote panel may change and accept the guard's lists.
  Empty, the default: only this computer's own panel may. For each request the panel
  asks Tailscale which device sends it, on Linux only (elsewhere the remote panel only
  shows the lists), and this computer never counts. Add a device on the Guard page. See
  [Accepting from another device](guard.md#accepting-from-another-device).

The panel's Guard page writes it. If the file is missing, nothing is untouchable. If it
cannot be read, the guard does not know which repositories are untouchable, nor whether
the rest is as you left it: every commit, push or merge the other lists would let
through asks you, and so does every `aws` command and every connection to another
machine, until the file is fixed. A session that still runs a version from before
`guard.toml` does not enforce the list.

## `session.toml`

Next to `config.toml`, `session.toml` holds how you want your sessions:

```toml
preferred_model = "opus"
memory_trust = "ask"
```

- `preferred_model`: the model you expect to answer (`opus`, `sonnet`, `haiku` or a full
  name such as `claude-opus-5-5`). When a session answers with another model, Claude
  tells you. It checks at the start, if Claude Code says which model it starts with. If
  not, it checks after an answer: in a new session, the second one at the latest. It
  checks again if the model changes. Once per session and model. It never changes the
  model itself: you do, with `/model` or the model picker.
- `memory_trust`: what Claude does before it saves something every session follows: a
  rule (new, changed or retired), your profile, or an addition to the guard's lists.
  `"tell"`: Claude saves it and Claude Code tells you what was saved. This is what happens
  when the setting is missing. `"ask"`: Claude Code asks you first, showing what would be
  saved, and nothing is written if you say no. A value the program does not know counts
  as `"ask"`. Tasks, the inbox, references and lessons are always saved without asking.
  In a session that skips permission questions (`bypassPermissions`), `"ask"` refuses
  instead: Claude tells you what it wanted to save. More in
  [the guard](guard.md#asking-before-claude-saves-a-rule).

The panel's Guard page writes it, and the guard asks before Claude writes it. If the file
is missing or `preferred_model` is empty, the model is not checked.

## `shared.toml`

Next to `config.toml`, `shared.toml` holds where the shared notes, your profile and the
names of your secrets are kept in step with your other computers:

```toml
backup = "git@github.com:lucia/brain-shared.git"
```

`augmented-brain backup setup --shared <address>` writes it. Without it, they stay on this
computer and travel in the default space's backup. See
[Several computers](backup.md#several-computers).

## `machine.toml`

Next to `config.toml`, `machine.toml` holds this computer's name for augmented brain:

```toml
name = "home-windows"
id = "3f9c2a7e5b1d4c8e9a0f6b2d7e1c5a93"
```

`augmented-brain computer name <name>` writes it: lowercase letters, digits and dashes,
30 at most. A new backup whose usual repository belongs to another computer goes to
`augmented-brain-<space>-<name>`, and remote sessions are called `<name>-<space>` unless
`name_prefix` in `remote.toml` says otherwise. Without the file, the system's name is
used, as before. It stays on this computer: no backup carries it. See
[augmented-brain computer](commands.md#augmented-brain-computer).

`id` is written by augmented brain the first time it needs to tell this computer from
the others, whatever their names: 32 random hexadecimal digits. Do not change it or
copy it to another computer.

A line of `guard.toml`, `session.toml`, `shared.toml` or `machine.toml` the program does not know is ignored, not
refused: a newer version may add settings there, and an earlier one keeps working.
`doctor` and the start of a session name it, with the right name when it looks like a
typo, because a misspelled setting there does nothing.

## `dispatch.toml`

Next to `config.toml`, `dispatch.toml` holds how [the dispatch](dispatch.md) works on
this computer. `augmented-brain dispatch on` writes it the first time, with these values:

```toml
every = 15
from = 8
to = 20
model = "haiku"
channels = ["gmail", "jira"]
```

- `every`: minutes between two passes, 5 to 720. After changing it, run
  `augmented-brain dispatch on` again.
- `from`, `to`: the hours, 0 to 24, between which the timer's passes run. `from = 22`
  with `to = 6` goes over midnight; the same hour twice means all day. `dispatch now`
  runs at any hour.
- `model`: the model that sorts what came in: `haiku`, `sonnet`, `opus` or a full name.
- `channels`: what a pass reads, through your claude.ai connectors: `"gmail"`, `"jira"`.

A missing setting takes its default. A value out of range stops the passes, with the
reason in `dispatch status`: a timer never runs on a guess.

## `remote.toml`

Next to `config.toml`, `remote.toml` holds the settings of [remote access](remote.md),
which keeps Claude reachable from another computer. `augmented-brain remote install`
creates it.

```toml
enabled = true
spaces = ["personal", "work"]
name_prefix = "my-laptop"
permission_mode = "default"
folders = { work = "~/code/clients" }
```

All are optional:

- `enabled`: whether remote access is set up. `remote install` writes `true` and
  `remote uninstall` writes `false`. Only when it is `true` does `doctor` check the
  services; a file it cannot read is a warning either way.
- `spaces`: the spaces that get a session, each in a service of its own. Default: the
  `default_space`, or the only space when there is one.
- `name_prefix`: sessions are called `<name_prefix>-<space>`, such as `my-laptop-personal`.
  One plain word: letters, digits, dot, dash and underscore. Default: the computer's name
  (`machine.toml`, or else the system's).
- `permission_mode`: how much Claude may do without asking. One of `default`,
  `acceptEdits`, `plan`, `auto`, `dontAsk` and `bypassPermissions`. Default: `default`,
  where Claude asks as usual and the guard stays in force. **Do not use
  `bypassPermissions`**: it lets whoever connects run anything, with no questions, and
  leaves the computer open.
- `folders`: where a space's session starts, when it is not the space's first work folder
  (the default). The folder must exist and lie inside a work folder of that space, so the
  session still loads that space.

Run `augmented-brain remote install` again after changing it, so the services pick it up.

## Other files in the folder

- `profile.md`: your profile, for every space.
- `shared/`: the shared notes (rules, references and lessons for every space).
- `state/`: what this computer knows of each space's sessions. Never backed up.
- `migrations/`: a full copy of notes before a new version moved them.
- `marketplace/`: the Claude Code plugin of the installed version, which Claude Code
  reads from here. The program writes it when it installs or updates the plugin; the
  guard asks before anything else writes there.
- `panel.json` and `panel.lock`: where the panel listens while it runs, and its lock.
  The guard never lets Claude read `panel.json`: it holds the panel's key.
- `remote/<space>/`: the folder where the remote access service of a space starts, only for
  a space with no work folder of its own. It is made a work folder of that space.
- `review-<space>.draft`: a weekly review started in the panel and not finished yet.
- `history/`: the last 10 versions of your configuration, with who changed them. Only on
  this computer, never backed up. See [Configuration versions](config-history.md).

## Environment variables

Set these in your shell to change how the program behaves:

- `AB_CONFIG_DIR`: use this folder as the configuration folder.
- `AB_LANGUAGE`: `en` or `es`, the language before there is a configuration, or while it
  cannot be read (the installer and `init` use it).
- `AB_NO_AUTO_BACKUP=1`: do not back up when a session ends.
- `AB_NO_UPDATE_CHECK=1`: do not ask GitHub, once a day, whether there is a new version.
- `AB_NO_BROWSER=1`: `augmented-brain panel` prints the address instead of opening the
  browser.

The installer reads a few more:

- `AB_YES=1`: answer yes to every question.
- `AB_REACH`: `machine` or `spaces`, where augmented brain acts, instead of asking (it
  asks only when Claude Code was already there). Only for a new installation.
- `AB_NO_DESKTOP=1`: do not offer the Claude desktop app.
- `AB_DESKTOP_TIMEOUT`: on Linux, how many seconds the desktop app's download may take
  before the installer gives up and goes on without it. Default 480 (8 minutes).
- `AB_INSTALL_DIR`: where to put the program. Default `~/.local/bin`, and on Windows
  `%USERPROFILE%\.local\bin`.
- `AB_NO_INIT=1`: only install the program, without setting anything up.
- `AB_VERSION`, `AB_RELEASE_URL`, `AB_API_URL`, `AB_RETRY_DELAY`, `AB_MARKETPLACE`,
  `AB_DESKTOP_URL` and `AB_CLAUDE_STABLE_URL`: for testing: which version, where the
  release files are, the GitHub API to fall back on, the wait between tries, a folder or
  repository to take the plugin from instead of the one inside the program, where the
  desktop app's apt repository is, and where to read Claude Code's latest stable version
  (the installer offers to update an older Claude Code). `augmented-brain update` ignores them all: for its tests it takes `--from`.
- `AB_ALLOW_ROOT=1`: on Linux and macOS, install even as root (`sudo`). Without it the
  installer refuses: it needs no root, and as root the program and its settings would
  end up belonging to root, or in root's home, not yours.

## Claude Code's own settings

One setting of Claude Code matters here. If Claude Code keeps a memory of its own for your
spaces' folders, it drifts from the space's. `augmented-brain doctor` tells you, and the
fix is `"autoMemoryEnabled": false` in Claude Code's settings, in the file `doctor`
names.

The full format of every file is in the [memory format](../spec/memory-format.md).
