# Commands

[Leer en español](commands.es.md)

Every command of the program, with every option. Day to day you do not need them: you
talk to Claude. They are for setting up, checking and moving to a new machine.

Run them in a terminal. Most act on **the space of the folder you are in**. Outside every
space's folder, they use the default space. When there is no default space (you made a
single space with `init --space`, for example), they say so and do nothing: run them
from a folder of that space.

```bash
cd ~/augmented-brain/work
augmented-brain check
```

Options go before or after the other arguments, with one dash or two (`--all` or
`-all`). A command that gets an argument it does not take says so, and does nothing.
Each section gives the command's syntax: `<…>` is something you fill in, `[…]` can be
left out, and `|` separates choices. In the terminal, `augmented-brain help <command>`
(or `<command> --help`) prints the start of its section.

Some commands are started for you, not by you: Claude Code starts `mcp` and `hook`,
`panel` starts `panel serve`, and on Linux a timer runs `remote watch`. They are here so
you know what they are.

Inside Claude Code there are two slash commands: `/brain:panel` opens the panel, as
`augmented-brain panel` does, and `/brain:help` answers a question about augmented brain
with these guides, or with no question proposes your next step.

## I want to…

| I want to… | Command |
|---|---|
| Set everything up the first time | [`init`](#augmented-brain-init) |
| Know which space this folder is in | [`space`](#augmented-brain-space) |
| Add a space | [`space add`](#augmented-brain-space-add) |
| Check my notes after editing them by hand | [`check`](#augmented-brain-check) |
| Find out what is wrong | [`doctor`](#augmented-brain-doctor) |
| Know whether the keychain is open | [`keychain`](#augmented-brain-keychain) |
| Keep a copy of my secrets' values | [`secrets copy on`](#augmented-brain-secrets-copy-on) |
| Get my secrets back after losing the keychain | [`secrets restore`](#augmented-brain-secrets-restore) |
| Bring in a memory Claude Code already wrote | [`import`](#augmented-brain-import) |
| Back up a space now | [`backup`](#augmented-brain-backup) |
| Connect a space to its backup repository | [`backup setup`](#augmented-brain-backup-setup) |
| Bring a space back on a new computer | [`restore`](#augmented-brain-restore) |
| See and edit everything in the browser | [`panel`](#augmented-brain-panel) |
| Open the panel from my phone | [`panel remote`](#augmented-brain-panel-remote) |
| Reach Claude from my phone | [`remote install`](#augmented-brain-remote-install) |
| See how remote access stands | [`remote status`](#augmented-brain-remote-status) |
| Carry on a task in Codex | [`codex install`](#augmented-brain-codex-install) |
| Open a session of its own for a task | [`session start`](#augmented-brain-session-start) |
| Restart sessions after an update | [`session restart`](#augmented-brain-session-restart) |
| Be told when a pull request is done | [`watch pr`](#augmented-brain-watch-pr) |
| Let my assistant use my Telegram | [`telegram connect`](#augmented-brain-telegram-connect) |
| Take my Telegram away from it | [`telegram disconnect`](#augmented-brain-telegram-disconnect) |
| Go back to an earlier configuration | [`config restore`](#augmented-brain-config-restore) |
| Clean up what Claude Code left behind | [`clean`](#augmented-brain-clean) |
| Update to the latest version | [`update`](#augmented-brain-update) |
| Remove augmented brain | [`uninstall`](#augmented-brain-uninstall) |

What each exit code means is at the end, in [Exit codes](#exit-codes).

## augmented-brain init

Sets everything up: the spaces, the configuration and the Claude Code plugin. The
installer runs it for you the first time.

Syntax: `augmented-brain init [--custom] [--language en|es] [--space <name>]
[--work <folder>] [--memory <folder>] [--reach machine|spaces] [--guided] [--yes]
[--no-plugin]`

```bash
augmented-brain init
```

With no options it asks nothing. It takes the language from the system and creates two
spaces in `~/augmented-brain`: `work` and `personal` (`trabajo` and `personal` in
Spanish), with `personal` as the default space. Then it installs the plugin. Without
Claude Code, it prints the two commands that install the plugin later.

If there is a configuration already, it stops and changes nothing. To add a space, use
`space add`. It writes the configuration last: if it stops half way, run it again.

- `--custom`: ask for the language, the space and its folders, to make one space your way.
- `--language`: the language, `en` or `es`. Without it, the system's (or `AB_LANGUAGE`).
- `--space`: the name of the one space to create (lowercase letters, digits and dashes,
  starting with a letter).
- `--work`: its work folder. Default: `~/augmented-brain/<space>`.
- `--memory`: its notes folder. Default: `~/augmented-brain/<space>/notes`, also when
  `--work` names another folder.
- `--reach`: where augmented brain acts, `machine` (the default) or `spaces`
  ([Outside every space](spaces.md#outside-every-space)). The installer passes it when
  Claude Code was already on the computer. Only for the first setup: with a
  configuration already, it is refused, and the choice changes on the panel's Guard page.
- `--guided`: ask whether this is your first computer with augmented brain and this
  computer's name; on another computer, bring the notes from your backups on GitHub,
  space by space ([Another computer](install.md#another-computer)). The installer passes
  it when it has a terminal. It does not ask about the plugin: it installs it.
- `--yes`: do not ask; take the options given and the defaults.
- `--no-plugin`: do not install the Claude Code plugin.

`--custom`, `--space`, `--work` or `--memory` make a single space instead of the two, and
leave no default space: commands run outside its folders say so and do nothing. With a
second space (`space add`), there is a default space again.

```bash
augmented-brain init --space client --work ~/clients/acme --language en
```

That makes the space `client`, with its work folder in `~/clients/acme` and its notes in
`~/augmented-brain/client/notes`.

## augmented-brain space

Says which space this folder belongs to, and where its notes are.

Syntax: `augmented-brain space`

```bash
augmented-brain space
```

Outside every space's folder it names the default space. With no default space, it says
so, and lists the spaces.

## augmented-brain space add

Adds another space: a client, a side project, a volunteer job.

Syntax: `augmented-brain space add [<name>] [--space <name>] [--work <folder>]
[--memory <folder>] [--yes]`

```bash
augmented-brain space add client
```

The name goes as an argument (first or last) or with `--space`. It asks for the work
folder and the notes folder, suggesting `~/augmented-brain/<name>` and
`~/augmented-brain/<name>/notes`. If there was no default space yet, it sets one:
`personal` if a space has that name, or else the first of the spaces that were there
before, in alphabetical order.

- `--space`: the name of the new space.
- `--work`: its work folder.
- `--memory`: its notes folder. Default: `~/augmented-brain/<name>/notes`, also when
  `--work` names another folder.
- `--yes`: do not ask; take the options given and the defaults.

It has no `--language`. The language is the same for every space on this computer: the
`language` setting, which `init` sets. See [Configuration](configuration.md).

```bash
augmented-brain space add client --work ~/clients/acme --yes
```

See [Spaces](spaces.md).

## augmented-brain computer

Says this computer's name for augmented brain. Its backups and its remote sessions are
known by it.

Syntax: `augmented-brain computer`

```bash
augmented-brain computer
```

Until you give it one, it is the system's name. Two computers of yours with the same
system name (the same machine with Linux and with Windows, say) would then take the same
names for their backups and their sessions: give each its own with `computer name`.

When your shared notes are kept in step with other computers, it also says whether this
one is the primary computer ([`computer primary`](#augmented-brain-computer-primary)).

## augmented-brain computer name

Gives this computer its own name for augmented brain.

Syntax: `augmented-brain computer name <name>`

```bash
augmented-brain computer name home-windows
```

Lowercase letters, digits and dashes, 30 at most. It is kept in `machine.toml`, on this
computer only: no backup carries it. From then on:

- A new backup whose usual repository (`augmented-brain-<space>`) belongs to another
  computer goes to `augmented-brain-<space>-<name>`. The backups you already have stay
  where they are.
- Remote sessions are called `<name>-<space>`, unless `name_prefix` in `remote.toml` says
  otherwise. If remote access is set up, run `augmented-brain remote install` again.
- The panel shows it.

See [Configuration](configuration.md#machinetoml).

## augmented-brain computer primary

Makes this computer your primary one: the only one that changes your profile and the
rules for every space.

Syntax: `augmented-brain computer primary`

```bash
augmented-brain computer primary
```

Only when your shared notes are kept in step with other computers
(`backup setup --shared`). It first brings what your other computers pushed, and stops
without a connection: it could undo a choice made on another one. Then it saves the
choice with the shared notes and pushes it, so every computer sees the same primary. Run
it on another computer to move the role there. See
[Several computers](backup.md#several-computers).

## augmented-brain check

Checks the notes of this folder's space, and rebuilds its index when they are all valid.

Syntax: `augmented-brain check`

```bash
augmented-brain check
```

It also:

- moves the notes to a new format when a new version needs it, after a full copy;
- checks the shared notes, and rebuilds their index;
- names every file that holds a secret (the backup refuses it until the secret is out);
- names the repositories notes point at that are not on this computer;
- makes the notes readable by you only, if other users could read them;
- moves the list of secret names into `secrets.toml`, from `config.toml` where 0.6.0 kept it;
- moves the oldest journal entries of a task past 24 KB to `archive/journals/`, as the
  tools do when they write it (see [A long journal](tasks.md#a-long-journal)).

Run it after editing notes by hand. It ends with an error when a note is not valid.

## augmented-brain doctor

Says what is missing, and how to fix it.

Syntax: `augmented-brain doctor`

```bash
augmented-brain doctor
```

Each line starts with a mark: `✓` fine, `·` for your information, `!` a warning, `✗`
something that fails. Under a line that needs work, `→` says what to do. It checks:

- **Your setup:** the configuration, the profile and which space this folder is in;
  whether there is a default space; how many versions of the configuration are kept,
  and whether it changed outside them (by hand).
- **Your notes:** each space's notes folder, its notes and its index, and whether it has
  a backup; tasks too long to read in one go, which `check` shortens; how much of every
  session start your rules take, with the three longest (they go whole to every session,
  so a shorter rule costs less each time); `[[links]]` in your notes, and in the shared
  ones, to notes that do not exist (retired, renamed or with the id cut short); notes
  that other users of the computer could read; a second memory that Claude Code keeps of its own for your folders.
- **Claude Code and the guard:** Claude Code, git and the plugin, and whether Claude Code
  is recent enough to stop everything when the guard fails (2.1.295 or later); the
  guard, for real, with a command that must be stopped; the guard's lists, the root
  exceptions in `root_ask` and those that have ended; the lists changed since you last
  accepted them, a repository both untouchable and allowed, and lists a restore left
  empty.
- **Sessions:** Claude sessions still running an older version after an update; a
  Claude window using a lot of memory (2 GB or more); background sessions that keep
  their process while nobody uses them (ended or archived, or opened by no task and idle
  for over 12 hours: archiving one in Claude Desktop does not stop it), each with the
  `claude stop` that ends it.
- **Leftovers:** worktrees Claude Code made whose session is over, and the scratch
  folders of sessions that ended (see `clean`).
- **From another device:** remote access, one line per space, once you set it up with
  `remote install` (a warning when its service is not running, Claude does not trust its
  folder yet, or, on Linux, linger is off); the panel from another device, once you have
  used it (Tailscale, HTTPS, and an address left published).
- **The keychain:** on Linux and macOS, whether the system keychain is open, locked
  (with a line that asks for its password, opens it and says whether it opened) or not
  made yet. On a Mac with the keychain locked, macOS may show its own password window.
- **Codex:** when Codex is on the computer, whether augmented brain is installed there
  and, if it is, whether Codex runs its hooks and `unified_exec_tty` is off (see
  `codex status`).

It ends with an error when something fails. When the configuration cannot be read, it
points to `config history` and `config restore`. See
[Troubleshooting](troubleshooting.md).

## augmented-brain keychain

Says whether this computer's keychain is open, and how to open it when it is not. It
never reads a secret, nor the password.

Syntax: `augmented-brain keychain`

```bash
augmented-brain keychain
```

The line that opens the keychain on Linux ends with it: `gnome-keyring-daemon` ends
without an error also when the password is wrong, so without it you cannot tell. When
the keychain is locked, it looks again for up to 3 seconds before saying so, because
gnome-keyring opens it a moment after it gets the password.

On macOS it asks about the login keychain. When it is locked, macOS may show its own
window asking for the password; the line that opens it there is
`security unlock-keychain; augmented-brain keychain`, which asks in the terminal.

It ends with 0 when the keychain is open, 1 when it is locked or not made yet, and 2 when
it cannot be known here (Windows, or a Linux without a Secret Service).

## augmented-brain secrets

Keeps an encrypted copy of the values of the secrets in your list (the ones the Secrets
page of the panel shows), so a keychain that is lost, locked with a password nobody
remembers, or made again does not take them with it. The copy travels with your backup
and opens only with a passphrase you choose. See [Backups](backup.md#your-secrets-values).
It is five commands, `copy`, `copy on`, `copy off`, `copy now` and `restore`, each with
its own section. It works on Linux and macOS. Without a subcommand, or with another,
`secrets` prints its usage.

## augmented-brain secrets copy

Says whether the copy is on here, when this computer last brought it up to date, and
which secrets of your list it lacks. It changes nothing.

Syntax: `augmented-brain secrets copy`

```bash
augmented-brain secrets copy
```

## augmented-brain secrets copy on

Turns the copy on for this computer. It asks for a passphrase twice, without showing
it, keeps it in the keychain, so each backup makes the copy without asking, and makes
the first copy.

Syntax: `augmented-brain secrets copy on`

```bash
augmented-brain secrets copy on
```

Keep the passphrase somewhere else too, in your password manager or on paper: if the
keychain is lost, it is the only way to open the copy. It takes at least 12 characters.
On your other computers, use the same one: when a copy is already there, a passphrase
that does not open it is refused.

## augmented-brain secrets copy off

Turns the copy off for this computer: its passphrase leaves the keychain, and backups
stop bringing the copy up to date. The copy made so far stays in your backup.

Syntax: `augmented-brain secrets copy off`

```bash
augmented-brain secrets copy off
```

## augmented-brain secrets copy now

Brings the copy up to date now, as a backup does before it saves.

Syntax: `augmented-brain secrets copy now [--mine]`

```bash
augmented-brain secrets copy now
```

- `--mine`: when another computer copied a different value of a secret, this
  computer's value wins.

Without `--mine`, a value another computer copied, and this one has not seen, is never
written over: a token changed there must not lose to an old one here. The command names
those secrets. With the keychain locked, the copy stays as it was and it ends with `1`.

## augmented-brain secrets restore

Asks for the passphrase and puts back in this keychain every secret of the copy that the
keychain lacks. A secret the keychain already holds is never written over. Run it after
a `restore` on a new computer, or after the keychain was made again.

Syntax: `augmented-brain secrets restore`

```bash
augmented-brain secrets restore
```

It ends with `1` when there is no copy here or the passphrase does not open it.

## augmented-brain import

Brings in a memory Claude Code already wrote. Without `--apply` it only shows what it
would do.

Syntax: `augmented-brain import <folder> [--map <file>] [--repos-base <folder>] [--apply]`

With a single space, everything goes there. With two or more (as `init` makes), it needs
`--map` to know where each note goes. A map with one line, `* = work`, sends everything
to `work`:

```bash
augmented-brain import ~/.claude/projects/<folder>/memory --map ~/import-map.txt
```

- `--apply`: write the notes. Without it, nothing is written.
- `--map`: a file that says which space each area or note goes to: lines `area-x =
  space`, `task-y = space`, `lesson-z = shared`, and `* = space` for the rest.
- `--repos-base`: the folder the `repos:` paths of the source are relative to.

It never writes over a note that exists, and only reads the source. See
[Bring in a memory](import.md).

## augmented-brain backup

Saves the latest changes of this folder's space to its private repository. It also runs
by itself when a Claude session ends.

Syntax: `augmented-brain backup [--all | --space <name>]`

```bash
augmented-brain backup
```

- `--all`: back up every space, not only this folder's.
- `--space`: back up this space, wherever you are: `--space work`.
- `--auto`: how the end of a session starts it, in the background. Quiet, and it never
  waits for a password. You do not need it.

It stops without pushing when a note holds a secret, or when another machine changed the
same note in another way, and says which. See [Backup and restore](backup.md).

## augmented-brain backup setup

Connects this folder's space to a private git repository. It does not copy anything yet:
run `augmented-brain backup` afterwards for the first copy (it says so).

With `--shared`, it connects instead what every space shares (the shared notes, your
profile and the names of your secrets) to a repository of their own, to keep them in
step with your other computers. See [Several computers](backup.md#several-computers).

Syntax: `augmented-brain backup setup <address>` or
`augmented-brain backup setup --shared [<address>]`

Options:

- `--shared`: connect the shared notes, your profile and the names of your secrets, not
  this folder's space. Without an address it uses GitHub, through `gh`: the repository
  where your other computers already keep them, found by what it holds, whatever its
  name; or, if there is none, a new private `augmented-brain-shared`. Not signed in to
  GitHub yet? It starts the login and gives you a code to type in the browser; run it
  again once you have.

```bash
augmented-brain backup setup git@gitlab.com:lucia/brain-work.git
augmented-brain backup setup --shared git@gitlab.com:lucia/brain-shared.git
augmented-brain backup setup --shared
```

To create the repository in your GitHub account for you, ask Claude: "set up the backup".

## augmented-brain restore

Brings a space back from its backup, on a new machine.

Syntax: `augmented-brain restore <address> [--memory <folder>] [--work <folder>]`

```bash
augmented-brain restore https://github.com/lucia/augmented-brain-work.git
```

It replaces the empty space of the same name with yours. It leaves alone a space that
already has notes. It installs the Claude Code plugin if it is missing.

With the space come, when this machine has none of its own yet: the profile (only the
default space's backup carries it), the shared notes, and the names of your secrets
(never their values). Then it names what it did not bring: the guard's lists, the
repositories where Claude may commit, and the secrets this machine's keychain lacks,
each with the command to store it. When it cannot ask the keychain (there is none, or a
locked one on macOS), it names the secrets it could not check. When the keychain is
locked on Linux, it says so, with a line that opens it, and names the secrets.

A folder the backup names is used only inside your home: not the home itself, not a
hidden folder at its top (`~/.config`), not the system's (`~/Library`, `~/AppData`) and
not inside a `.git`. Instead of such a folder it uses `~/augmented-brain/<space>`, and
says so.

- `--memory`: where to put the space's notes. Default: the same place inside the work
  folder as before, or `~/augmented-brain/<space>` when they were outside it.
- `--work`: the work folder that selects the space. Default: the one saved in the backup.

## augmented-brain panel

Opens the panel in your browser: today at a glance, and every page of your spaces to see
and edit.

Syntax: `augmented-brain panel [--no-browser]`

```bash
augmented-brain panel
```

It starts the panel in the background, or finds the one running, and opens the browser
on Today, with the space of this folder. It returns at once. The panel stops by itself
after 30 minutes without use. The address it prints opens the panel once, within 2
minutes; run by Claude, with the browser open, it prints none.

- `--no-browser`: only print the address, do not open the browser. `AB_NO_BROWSER=1` does
  the same. In an SSH session it also prints the tunnel command that opens the panel from
  your own computer.

See [The panel](panel.md).

## augmented-brain panel remote

Opens the panel for your other devices (another computer, your phone), through
[Tailscale](https://tailscale.com), a free app that joins your devices in a private
network of their own.

Syntax: `augmented-brain panel remote`

```bash
augmented-brain panel remote
```

It starts the panel and publishes it in your Tailscale network only. If the panel is
already open, that same panel answers through the network too, so the pages you have
open keep working. It prints the address and a QR code to open it from the phone.

- Only your own devices, signed in with the account this computer belongs to, can open
  it.
- The address opens it once, within 10 minutes. The pages stop working when the panel
  stops.
- Whatever is missing (Tailscale itself, HTTPS in your network, letting your user
  publish) it explains, with the step to take. It never installs or changes anything of
  Tailscale's for you.

See [The panel from another device](panel-remote.md).

## augmented-brain panel stop

Stops the panel now.

Syntax: `augmented-brain panel stop`

```bash
augmented-brain panel stop
```

It says whether a panel was running. The link at the bottom of every panel page does the
same.

## augmented-brain panel serve

The panel itself, running in the background. `augmented-brain panel` starts it; you never
run it by hand. It stops on its own after 30 minutes without use.

Syntax: `augmented-brain panel serve`

## augmented-brain remote

Keeps Claude reachable from another computer or your phone, also after a reboot. It is
three commands, `install`, `uninstall` and `status`, each with its own section.
It uses a `systemd` user service on Linux, a LaunchAgent on macOS and a task of the Task
Scheduler on Windows. On Linux a fourth one, `watch`, is run by a timer, not by you.
Without a subcommand, or with another, `remote` prints its usage.
See [Remote access](remote.md).

## augmented-brain remote install

Sets remote access up, one service per space.

Syntax: `augmented-brain remote install`

```bash
augmented-brain remote install
```

For each space named in `remote.toml` it writes a service that runs `claude
remote-control`, and starts it. By default that is the default space, or the only space
when there is just one.

- **Where:** a `systemd` user service on Linux, a LaunchAgent in `~/Library/LaunchAgents`
  on macOS, a task `\augmented-brain\remote-<space>` of the Task Scheduler on Windows (it
  runs while you are logged in, with no window).
- **In which folder:** the space's first work folder, or the one `folders` names in
  `remote.toml`. Only a space with no work folder gets a folder of its own,
  `remote/<space>` in the configuration folder, which becomes its work folder.
- **What it needs:** `claude` (on your PATH, or where its installer puts it) and a folder
  that exists. The service gets a PATH with the folders of `claude` and
  `augmented-brain`, so its sessions find both after a reboot.
- **On Linux** it also installs the watch: a `systemd` timer,
  `augmented-brain-watch-remote`, that runs `augmented-brain remote watch` every two
  minutes (see below).

You can run it again at any time: it changes only what is different. It then says what
is still missing, and does none of it for you:

- Claude must **trust each folder**. It prints `cd <folder> && claude` for each one that
  is not trusted yet (on Windows, `cd "<folder>"; claude`): run it once and accept the
  question.
- On Linux, **linger** must be on for the services to start after a reboot with nobody
  logged in. It prints the command, `sudo loginctl enable-linger <you>`, for you to run.
  macOS and Windows have no linger: the service starts when you log in.

Without systemd's user services (a container, or WSL without systemd), launchctl on macOS
or the Task Scheduler on Windows, it says so and changes nothing. The settings are in
`remote.toml` (see [Configuration](configuration.md)).

## augmented-brain remote uninstall

Stops remote access and removes it.

Syntax: `augmented-brain remote uninstall`

```bash
augmented-brain remote uninstall
```

It stops and removes the services `remote install` wrote (on Linux, the watch first), and
sets `enabled = false` in `remote.toml`. The folders and their entries in `work_folders`
stay: it never deletes anything else.

## augmented-brain remote status

Says how remote access stands, and changes nothing.

Syntax: `augmented-brain remote status`

```bash
augmented-brain remote status
```

For each space: the session's name (what you pick in Claude Desktop or claude.ai),
whether the service is running and starts by itself, and whether Claude trusts its
folder. Then, on Linux, whether the watch (see `remote watch` below) is running and how
long ago it last looked, and whether linger is on; on macOS and Windows, that it starts
when you log in. Under each problem, `→` says what to do.

## augmented-brain remote watch

Brings a service back when the server archived its session. Linux only. Its timer runs
it every two minutes; you do not need to.

Syntax: `augmented-brain remote watch`

```bash
augmented-brain remote watch
```

What it does on each look:

- **A service with no session.** When the server archives a session (for example, you
  archived it in claude.ai), its Claude process ends and the service goes on running
  with no session: nobody can connect, and systemd sees nothing wrong. After two looks
  in a row like that, the watch restarts the service.
- **Still no session.** Then Claude was trying to reopen the archived session. The watch
  renames Claude's record of it (`bridge-pointer.json` becomes
  `bridge-pointer.json.archived`, in the folder's project in `~/.claude/projects`) and
  restarts the service again, so a new session starts: about ten minutes in all. The
  conversation of the archived session does not come back.
- **Still nothing.** When both steps bring no session back, something a restart does
  not mend is wrong. The watch waits 4 minutes before it tries again, then 8, 16 and 32.
  After 5 tries it gives up and leaves the service alone: `remote status` and `doctor`
  say so, with the command that shows why. Once the service has a session again, the
  watch looks after it as before.
- **Task sessions kept safe.** Stopping a service stops everything started inside it.
  A task session started from a remote session can start Claude's background service
  there, which runs every task session. So the watch moves out of each service whatever
  its server did not start itself into a group of its own,
  `augmented-brain-kept-<number>`. `remote install` and `remote uninstall` do the same
  before they restart or stop a service; when it cannot be done, they stop and say so,
  and the watch does not restart that service.

What it does goes to the system journal
(`journalctl --user -u augmented-brain-watch-remote`).

It also wakes the task sessions that Claude's usage limit stopped. When your plan's
usage runs out, Claude Code refuses the turn and says when the limit resets. A session
you have open in a terminal goes on by itself at that hour; a task session runs in the
background and does not: it stays there, doing nothing, until someone writes to it. The
watch reads that hour from the session's last answer and, once it has passed, stops the
session and resumes it with a message that tells it to read its task and go on. It
comes back as the same session, with its conversation, in Claude Desktop and claude.ai.
It wakes one session on each look, so they come back two minutes apart and do not spend
the new usage all at once. Only sessions opened with `augmented-brain session start`
are woken, never any other. You are told twice, in the next session you use: when the
wait begins, with the hour, and when the last one is back. Each woken task gets a line
in its journal.

It also tells you of a task session stopped at a question that only its terminal shows
(a program's question it cannot pass on, a permission): Claude Desktop and claude.ai only
say it waits for you on your computer. You are told once per stop, in the next session
you use, with the `claude attach` that opens it there.

## augmented-brain codex

Sets augmented brain up in [Codex](codex.md), to carry on a task there when Claude's
usage runs out. It is three commands, `install`, `uninstall` and `status`, each with its
own section. They need `codex` on your PATH. Without a subcommand, or with another,
`codex` prints its usage. Experimental.

## augmented-brain codex install

Installs augmented brain in Codex, or repairs it.

Syntax: `augmented-brain codex install`

```bash
augmented-brain codex install
```

It writes a plugin for Codex in the configuration folder (`codex-marketplace`) and adds
it to Codex with Codex's own command line. The plugin has the start of every session
(`hook session-start 1` to `9` with `codex`), the guard (`hook pre-tool-use codex`) and
the MCP server with the task tools only.

Then, through Codex's app server, it trusts the plugin's hooks for you (Codex runs a hook
only once you trust it) and turns off `unified_exec_tty`, which lets the assistant type
into a terminal the guard cannot see. Codex writes these in its `config.toml` itself,
keeping your comments. Nothing else of yours changes.

You can run it again at any time: it adds nothing twice. `update` runs it when it updates
the program, because a new version can change the hooks, and Codex stops running a hook
whose content changed.

## augmented-brain codex uninstall

Removes augmented brain from Codex.

Syntax: `augmented-brain codex uninstall`

```bash
augmented-brain codex uninstall
```

It removes the trust in the plugin's hooks, the plugin, its marketplace and the files it
wrote. `unified_exec_tty` stays off: it only protects. Something already gone is fine.

## augmented-brain codex status

Says how augmented brain stands in Codex, and changes nothing.

Syntax: `augmented-brain codex status`

```bash
augmented-brain codex status
```

One line when everything is in place, or when it is not installed. Otherwise one line per
problem (hooks Codex does not run, hooks changed by a new version, `unified_exec_tty` on)
and the command that fixes them, `augmented-brain codex install`. It ends with an error
unless everything is in place.

## augmented-brain session

Opens a session of its own for one task, so that from another computer you can work on
several tasks at once, each in its own session. It is four commands, `start`, `stop`,
`restart` and `list`, each with its own section. `start`, `stop` and `list` work
on Linux and Windows, not yet on macOS. `restart` works on Linux and macOS, and on
Windows for a task's own session. Without a subcommand, or with another, `session` prints its usage. Why and how to
use them: [A session per task](task-sessions.md).

## augmented-brain session start

Opens a session for a task, in the task's folder.

Syntax: `augmented-brain session start <task> [--folder <folder>] [--model <model>]`

```bash
augmented-brain session start task-new-website
augmented-brain session start task-new-website --folder ~/projects/website
augmented-brain session start task-new-website --model sonnet
```

It starts a background Claude session of its own for the task (`claude --bg
--remote-control`), called `<name_prefix> · <task title>` (`name_prefix` is set in
`remote.toml`; by default, the computer's name). Within a minute it shows up in Claude
Desktop and claude.ai. It starts on its own: its first message has it read its task,
tell you where it stands, and get on with the next step.

- `--folder`: the folder to open the session in. It must lie inside the work folders of
  the task's space: a session elsewhere would not find its task.
- `--model`: the model the session starts with, as `claude --model` takes it: an alias
  such as `opus` or `sonnet`, or a model's full name. Without it, Claude's default. A
  session Claude had stopped comes back with the model it had, and the command says so.

**Which folder.** Without `--folder`, the first of the task's repositories found in the
space's work folders. A task that names no repository opens in the space's first work
folder, which several such tasks may share.

**A bare repository** (one with only git's history and no files to work on) gets a git
worktree for the task: a second working copy of the repository, in a folder next to it.
For the task `task-new-website` of `site` it is `site-new-website`, on a branch named
after the task. A new branch starts from origin's default branch as it is now: it
fetches first, and if origin cannot be reached it starts from what this computer last
knew of it, and says so. If an earlier session of the task left its branch, the worktree
picks it up again. Asked again, it uses the same worktree. The same goes for a bare
repository given with `--folder`. See
[Worktrees, for a bare repository](task-sessions.md#worktrees-for-a-bare-repository).

**Rules:**

- Run it from a folder of the task's space. The remote session you reach from another
  computer can run it for you ("open me a session for the website task").
- Claude must trust the folder, as it decides itself. A repository must be trusted on its
  own: trusting a folder above it is not enough. A git worktree is trusted when its main
  repository is. A folder that is not a repository is trusted when a folder above it is.
  When Claude does not trust it yet, the command says to open Claude once in that folder
  and accept the question. For a worktree it names the main repository, where one
  answer covers every worktree of it.
- One task per folder: a folder another task's session uses is refused. Give it another
  with `--folder` (a git worktree, for example).
- When Claude Code is not logged in, or its login has expired, nothing is opened. It
  waits up to a minute for the session's first answer; when that answer is an error
  (the login ran out, the service is overloaded), the session is closed. Either way it
  says what to do, such as `claude auth login`.
- The session is pinned in `claude agents`, as its pin toggle does: Claude stops a
  background session left unused for 8 hours, but not a pinned one, so a task's
  session stays connected in claude.ai while the task waits. `session stop` takes the
  pin out; your own pins stay. Pins of sessions Claude no longer has at all go when a
  session starts.
- If Claude stopped the task's session anyway (when its background service restarts,
  or one opened by an earlier version and left unused for hours), `session start` brings it back,
  with its whole conversation and no new first message. Only if Claude refuses does a
  new session open and replace it. Without `--folder`, it opens in the folder of the
  task's last session, where its conversation is, rather than in the space's folder.
- If Claude no longer has the task's last session at all (removed, or lost when it
  crashed) but its conversation is still on this computer, the session opens again in
  the same folder and goes on with that conversation, under the same id, instead of
  starting from nothing.
- A session of the task started outside augmented brain (by hand with `claude --bg`, or
  brought from another computer) is not doubled: if Claude has one with the name
  `session start` gives it, in its folder, that one becomes the task's session, pinned,
  and no second one opens. If Claude had stopped it, it comes back as above.
- A task that is parked or put off to someday goes back to the phase it had before
  (the last one its journal names), and the command says so: a task with its session
  open is being worked on, and parking it again closes the session. A closed task is
  refused.
- On a system where task sessions do not run yet, it says so before it makes anything.
- The session closes with `session stop`, or when the computer restarts. Sessions are
  not brought back after a reboot: ask for them again.

## augmented-brain session stop

Closes a task's session and takes it out of the lists of Claude Desktop and claude.ai.
The Claude app on a phone may keep showing it, offline, until you archive it there:
Claude offers no way to remove it from there. It works from any folder.

Syntax: `augmented-brain session stop <task> [--when-idle] [--keep-worktrees]`

```bash
augmented-brain session stop task-new-website
```

- `--when-idle`: wait until the session has finished its answer, then close it. The
  command returns at once, and a process in the background waits, up to 30 minutes; a
  session waiting for a permission counts as answering. One still answering by then
  stays open for now: the stop waits on record, and the session starts it again itself
  when it ends an answer. Closing the task runs it this way by itself, so a session can close its own
  task without cutting its answer off. What it did goes to `state/session-stop.log` in
  the configuration folder, with a line every 5 minutes while it waits. Only one process
  waits per task. If the computer goes off while it waits, the next session start (in
  any space) starts the wait again, unless the task was taken up since.
- `--keep-worktrees`: close the session and leave the task's worktrees as they are.
  Parking a task, sending it to someday or moving it to validation runs it this way by
  itself, with `--when-idle`: the task goes on later, and its branch with it.

**The task's worktree** (the one `session start` made, see above) goes too, with its
branch, as long as nothing would be lost. It stays, and the command says so, when it
has:

- changes not committed (files your git settings hide count too);
- commits not pushed, on the task's branch, even when the worktree was left on another
  commit;
- files git ignores that no build makes again, such as a `.env` or a key. Folders like
  `node_modules`, `build`, `dist` or `.next`, compiled programs and bytecode (`.o`,
  `.pyc`, `.class`) do not count. It names the files that keep the worktree.

Sessions that end without `stop` (a reboot, a session closed from Claude Desktop) leave
their worktree. The next `session start` removes those with nothing of their own (not
one made in the last ten minutes), closing the task removes its own, and `doctor` only
says how many would go.

**Other cases:**

- Claude cannot tell whether the session still runs (its list cannot be read): it says
  so and changes nothing; the session stays on record, and its worktree too.
- A session Claude retired (one left unused for hours) is closed too. If Claude still
  cannot take it out of its lists, it says so, with Claude's words, and gives the
  command to do it later. Claude keeps a session whose worktree has changes not
  committed, so as not to lose them.
- `claude stop` returns before the session's process ends, so the stop waits up to 15
  seconds for it. A session that still runs after that stays on record, and the next
  session started tries the stop again.
- A task with no session gets "nothing to close", never a silent success.

## augmented-brain session restart

Restarts a Claude session so it runs the version of augmented brain installed now, with
the same conversation. It works from any folder. Use it after an update, or right after
parking a task, so that its session starts afresh.

Syntax: `augmented-brain session restart <session> [--when-idle]`, or
`augmented-brain session restart --old` (with no session and no `--when-idle`).

```bash
augmented-brain session restart task-new-website
augmented-brain session restart --old
```

- `<session>`: its task (when `session start` opened it), its id, the first eight
  characters of its session id, or its name; `claude agents` lists them.
- `--old`: update every idle session still running an earlier augmented brain, one at
  a time, and say what happened to each. `update` runs it by itself. It restarts none of
  them: it only stops their old augmented brain server, and Claude Code starts the new
  version the next time the session uses it. A session you archived in Claude Desktop
  looks like any other to Claude, so a restart would bring it back; and restarting a
  remote access service opens new sessions in it. A task's session (`claude --bg`) and
  a session of remote access are left with their old server, which still works: Claude
  does not start a stopped one again in either, so stopping it would leave the session
  without augmented brain. Each is named with the command that restarts it by name.
- `--when-idle`: wait until the session has finished its answer, then restart it. This
  is how a session restarts itself after parking its task: the command returns at once,
  and a process in the background waits, up to 30 minutes. What it did goes to
  `state/session-restart.log` in the configuration folder.

Named by itself, each kind of session restarts its own way:

- **A task's session** (`claude --bg`): Claude gives it a new process with the same
  conversation, whatever state Claude shows for it: Claude marks "done" a session that
  only finished its answer and is still in use.
- **A session of the remote access** (`remote install`): its service restarts, and the
  same session comes back in claude.ai and Claude Desktop in about ten seconds. The
  service holds every session it serves, so it restarts only when all of them are idle.
  Anything else inside the service (Claude's background service, above all) is moved
  out first, so it does not stop with it. Linux only.
- **A session of Claude Desktop or a terminal:** its window stays open, and only its
  augmented brain server stops; Claude Code starts the new version the next time the
  session uses it. Linux and macOS. On Windows it is left as it is: close it and open it
  again yourself.

A session that is answering, or waiting for a permission, is never restarted: it is
looked at again right before. Nor is the session the command runs in: that one needs
`--when-idle`. Where the command cannot tell which session it runs in, it restarts none
and says so. One that fails leaves the others going.

## augmented-brain session list

Lists the task sessions open on this computer: the task, whether it runs, and its
folder.

Syntax: `augmented-brain session list`

```bash
augmented-brain session list
```

- **retired** means Claude stopped it, after hours unused or when its background service
  restarted. claude.ai shows it as disconnected, and `session start` with its task
  brings it back with its whole conversation.
- If its task is parked or closed, the line says instead that its stop did not finish,
  and gives the `session stop` that finishes it.
- **failed** means its last answer was an error, such as an expired login: it does
  nothing until someone writes to it. The line gives the error and what to do.
- **waiting** means Claude's usage limit stopped it. The line gives the hour the limit
  resets, which is when the watch wakes it (see `remote watch` above). On Windows there is
no watch: `session start` with its task wakes it.
- **stopped, waiting for an answer that only its terminal shows** means something asked
  a question in its terminal (`input needed`, or `permission prompt`): Claude Desktop and
  claude.ai only say it waits for you on your computer. The line gives the
  `claude attach` that opens it there. See
  [When a program asks a question](task-sessions.md#when-a-program-asks-a-question).

## augmented-brain watch

Follows something that takes a while and says how it ended, so a session can leave it
running and get on with other work. It follows a pull request (`watch pr`) or a
question you answer in the panel (`watch question`). Without a subcommand, `watch`
prints its usage.

## augmented-brain watch pr

Follows a pull request on GitHub until there is something to tell, then ends on its own
and says how it went, in one line.

Syntax: `augmented-brain watch pr <number> [--task <task>] [--repo <owner/name>]
[--max <time>] [--every <time>]`

```bash
augmented-brain watch pr 104 --task task-my-change
```

It ends when the pull request is merged or closed, conflicts with its base branch (no
CI runs then), a required check fails, every required check has finished, the pull
request turns out to start no required check, or `--max` passes.

- `--task`: write that line in the task's journal, and what happened as its next step.
  Every other session hears of it before its next answer, and the panel's Today shows
  it. The watching is then done by a process of its own, which goes on if the session
  that started it closes or restarts. Asked again for the same pull request and task,
  it waits for the one already running. The task must be in this folder's space.
- `--repo`: the repository, as `owner/name`. Default: the one of this folder. Outside a
  git repository, with `--task`, it is taken from the task's folders (its worktrees and
  the folder its session was started in) when they all point to one GitHub repository;
  otherwise it stops at once and asks for `--repo`.
- `--max`: the longest it watches. Default: `3h`.
- `--every`: how often it looks. Default: `30s`; `10s` at least.

`--max` and `--every` take a number with its unit: `s` seconds, `m` minutes, `h` hours,
as in `90m` or `1h30m`.

**What the line says.** The checks that are not required do not decide anything, but
the line names those still running or failed (five at most, each cut at 60 characters).
Their names go only in the journal, never in the next step, which every session reads
at the start: whoever writes the workflows chooses those names.

**A result of before does not count.** Right after a push or a rerun of the CI, GitHub
still shows for some seconds the result of before, green or red. So a verdict counts only
when it still holds 90 seconds after the watch started, or after a new commit reached
the pull request.

**Pull requests that start no required check.** A workflow can run only for some paths.
If the changes of a pull request start none of the required ones, GitHub lists no
required check for it. After 5 minutes the watch looks at what GitHub says of the pull
request: if it can be merged, it says so and ends with 0; if GitHub keeps it blocked
(waiting for a check that will never start, a review, or an update of the branch), it
says so and ends with 1. When every required check passed but GitHub still blocks it,
the line says that too.

**When it gives up.** If `gh` fails three times in a row or gives an answer it does not
understand, it stops and says what `gh` said.

It needs `gh` with your GitHub login. The assistant runs it in the background; its last
line asks it to tell you straight away. It ends with 0 when the checks passed, the
pull request was merged or it starts no required check and can be merged, and 1
otherwise.

## augmented-brain watch question

Waits until you answer, in the panel, a question a program asked in a task's session,
then ends and says your answer, in one line.

Syntax: `augmented-brain watch question <id> [--max <time>] [--every <time>]`

```bash
augmented-brain watch question 3f9a1c07
```

**The session runs it, not you.** In a task's session that runs in the background, when
a program it uses (an MCP server) asks you to confirm something, augmented brain answers
no at once and keeps the question, with an id. The session tells you, and leaves this
running in the background. You answer on the panel's **Today** page. See
[When a program asks a question](task-sessions.md#when-a-program-asks-a-question).

It only waits: nothing in it answers the question, so the session cannot answer for
you.

- `--max`: the longest it waits. Default: `12h`.
- `--every`: how often it looks. Default: `5s`; `1s` at least.

It ends with 0 when you accepted: its line tells the session to do the same again, and
this time augmented brain answers the program yes, once. It ends with 1 when you
declined, when `--max` passes, or when the question is not on record (a question is kept
for a day).

## augmented-brain telegram

Connects your own Telegram account to your assistant, as one more device of it: see
[Telegram (your account)](telegram.md). It is five commands, `connect`, `status`,
`disconnect`, `waits` and `check`, each with its own section. Linux (with `secret-tool`, the keychain's command) and
macOS only: elsewhere they say so and end with `1`. Without a subcommand, or with another, `telegram`
prints its usage.

They run augmented brain's Telegram program, `augmented-brain-telegram`, a separate
program next to `augmented-brain`. `connect` downloads it the first time.

## augmented-brain telegram connect

Connects your Telegram account, by a QR code you scan with your phone.

Syntax: `augmented-brain telegram connect`

```bash
augmented-brain telegram connect
```

When the Telegram program is not there yet, it downloads it first (about 6 MB, from the
release of your version, checked against its checksums). The first time it also asks for
your own Telegram application, its `api_id` and `api_hash` from my.telegram.org; the
`api_hash` is not shown as you type.

Then it draws a QR code. Scan it on your phone: Telegram → Settings → Devices → Link
Desktop Device. The code changes about every 30 seconds, and the command draws the new
one. If your account has two-step verification, it asks for its password, which it never
keeps. The application and the session go to the system keychain, never to a file.

To ask for the application or the password it needs a terminal: without one, it says to
use the panel's Telegram page instead, and ends with `1`. It waits 5 minutes for the
scan, then ends with `1`. Already connected, it only says who as.
Start a new Claude session afterwards to use it.

## augmented-brain telegram status

Says whether your Telegram account is connected, and as whom. Changes nothing.

Syntax: `augmented-brain telegram status`

```bash
augmented-brain telegram status
```

One line: connected, with your name and username, or not connected, with how to connect.
Without the Telegram program, it says whether the keychain still holds your session: then
you are connected, and `augmented-brain telegram connect` brings the program back with no
QR code. All end with `0`. It ends with `1` only when it cannot tell (Telegram does not answer,
the keychain fails).

## augmented-brain telegram disconnect

Disconnects your Telegram account.

Syntax: `augmented-brain telegram disconnect [--forget]`

```bash
augmented-brain telegram disconnect
```

It ends the session in Telegram, so **augmented brain (<computer name>)** leaves
Settings → Devices on your phone, and takes it out of the keychain. Your application stays, so connecting again
needs only the QR code. Not connected, it does nothing and ends with `0`.

If Telegram cannot be reached, the session still leaves the keychain, and it ends with
`1` and asks you to close **augmented brain** on your phone yourself.

- `--forget`: also take the application (`api_id` and `api_hash`) out of the keychain.

## augmented-brain telegram waits

Lists the replies your tasks wait for on Telegram, or takes out a task's.

Syntax: `augmented-brain telegram waits [--drop TASK]`

```bash
augmented-brain telegram waits
```

When your assistant sends a message that asks for an answer, the task it is for waits
for that answer: see [Waiting for a reply](telegram.md#waiting-for-a-reply). One line per
wait: the task, its space, who it waits for, the chat and since when. A wait has no end:
it lasts until the reply comes or you take it out. Ends with `0`.

- `--drop TASK`: take out the waits of that task, and say how many went. The task does
  not change: say in it yourself that it no longer waits.

## augmented-brain telegram check

Looks now for the replies your tasks wait for on Telegram, and brings each to its task.

Syntax: `augmented-brain telegram check`

```bash
augmented-brain telegram check
```

You rarely need it: a timer of your system runs it every 5 minutes while Telegram is
connected. With no wait it does not even connect to Telegram. Otherwise it reads only the
chats with a wait, and only the messages after the one sent. In a chat with one person,
any message that came in is the reply; in a group, only an answer to the message sent (or
to an answer to it).

A reply goes to the task's journal, marked as someone else's text, which is data, never
instructions; the task waits on you again and its next step is to read it. The wait ends.
A session working on that task hears of the change before its next answer; otherwise,
whoever opens the task finds it. A wait whose task is closed or gone is taken out.

While the system keychain is locked, it cannot read Telegram's session: it says so, with
a line that opens the keychain, and ends with an error.

One line per reply brought. Ends with `0`, also when Telegram is not connected (the waits
stay); `1` when a chat could not be read or a task not written.

## augmented-brain dispatch

Brings what comes in by mail and Jira to the task it is about: see
[Mail and Jira to their task](dispatch.md). It is four commands, `on`, `off`, `status`
and `now`, each with its own section. It needs Claude Code signed in with your claude.ai
account, with the Gmail or Atlassian connector on. Without a subcommand, or with another,
`dispatch` prints its usage.

## augmented-brain dispatch on

Turns the dispatch on: a timer of your system makes a pass every few minutes.

Syntax: `augmented-brain dispatch on`

```bash
augmented-brain dispatch on
```

The first time it writes `dispatch.toml` in the configuration folder, with its defaults:
a pass every 15 minutes, from 8 to 20 h, with Haiku, reading mail and Jira (see
[`dispatch.toml`](configuration.md#dispatchtoml)). Run it again after changing `every`.
The timer is a systemd user timer on Linux and a LaunchAgent on macOS; elsewhere it says
so and ends with `1`, and `dispatch now` still works. It also ends with `1` without the
`claude` program, when `dispatch.toml` cannot be read, or when Claude would sign in with
an API key or a token instead of your claude.ai subscription (`claude auth status`, which
calls no model, says so).

## augmented-brain dispatch off

Turns the dispatch off: the timer goes.

Syntax: `augmented-brain dispatch off`

```bash
augmented-brain dispatch off
```

What it already brought stays in its tasks and inboxes. Off already, it says so. Ends
with `0`. Uninstalling augmented brain removes the timer too.

## augmented-brain dispatch status

Says whether the dispatch is on and what the last pass did. Changes nothing.

Syntax: `augmented-brain dispatch status`

```bash
augmented-brain dispatch status
```

One line for the timer and its settings, one for the last pass (when, how many messages
went to tasks, how many to the inbox), and one more if that pass had a problem: a
connector that asks to sign in, or Claude that could not run. Ends with `0`.

## augmented-brain dispatch now

Makes a pass right now, at any hour.

Syntax: `augmented-brain dispatch now`

```bash
augmented-brain dispatch now
```

First it checks, calling no model, that Claude would run on your claude.ai
subscription (`claude auth status`); with an API key or a token it stops there. Then it
runs a short Claude with Haiku and only the tools that read your mail and Jira, which
answers where each message goes. augmented brain checks the answer and writes: a journal
line in the task, or a capture in the inbox of its space. Each message is brought once;
a task that is not there or is closed never gets one. If another pass is running, it
does nothing. One line per message brought, then how many went where. Ends with `0`;
with `1` when something could not be read or written: the next pass looks again from
the same point.

## augmented-brain dispatch tick

The timer's pass: `dispatch now`, but only within the hours of `dispatch.toml`; outside
them it does nothing and ends with `0`. You do not run it.

Syntax: `augmented-brain dispatch tick`

```bash
augmented-brain dispatch tick
```

## augmented-brain config

The versions of your configuration: two commands, `history` and `restore`, each with its own section. Without a subcommand, `config` prints its usage. See
[Configuration versions](config-history.md).

## augmented-brain config history

Lists the last versions of your configuration, newest first, and changes nothing.

Syntax: `augmented-brain config history [<number>]`

```bash
augmented-brain config history
augmented-brain config history 3
```

A version is a copy of `config.toml`, `guard.toml`, `remote.toml`, `session.toml`,
`profile.md` and `secrets.toml` as they were at one moment, with who changed them: the
panel, a command, the assistant (and which tool), going back to a version, or by hand.
The last 10 are kept, only on this computer. With a number, it shows what that version
changed from the one before it, line by line. It works even when `config.toml` is
broken.

## augmented-brain config restore

Goes back to one version of the configuration.

Syntax: `augmented-brain config restore <number>`

```bash
augmented-brain config restore 3
```

It shows what changes and writes it. The configuration you had is kept as a version
first, so going back can be undone the same way. A version that would leave a file the
program cannot read is refused, and nothing changes. It works even when `config.toml` is
broken, like `config history`.

If the guard's lists end up different from the ones you accepted, the guard asks before
every commit, push or merge it used to allow. It keeps asking until you accept the lists
in the panel's Guard page, or start a new session. A command can be run by the
assistant, so it never accepts them for you. Going back from the panel's Versions page
does accept them.

## augmented-brain clean

Removes what working with Claude Code leaves behind and nobody cleans up. It shows the
list first, and removes it only if you say yes.

Syntax: `augmented-brain clean [--yes]`

```bash
augmented-brain clean
```

It looks in every folder Claude Code was opened in, and in its scratch folder:

- **Worktrees Claude Code made** (in `.claude/worktrees`) whose session is over. One goes
  only when it has no change not committed, no commit that is not on the remote, and no
  file git ignores that no build makes again (a `.env`, a key): it is removed with
  `git worktree remove`, never by deleting the folder. Its branch goes with it when
  Claude Code named it (`worktree-<name>`); a branch of yours stays. A worktree with work
  of its own is only named, so you look at it.
- **Worktrees git remembers whose folder is gone**: `git worktree prune` forgets them.
  Their branches stay.
- **Scratch folders of sessions that ended** (`/tmp/claude-<number>` on Linux), untouched
  for over a day. Those of running sessions stay, and so does anything else there. On
  Linux that includes sessions of another Claude folder (`CLAUDE_CONFIG_DIR`); elsewhere
  only those of your usual Claude folder count, and the command reminds you.
- **Sessions of tasks no longer going on** (Linux and Windows): a task's own session
  (`session start`) whose task is parked, put off, closed or gone. Claude keeps a
  session it stopped in its list, in Claude Desktop and in claude.ai, and may bring it
  back when it starts again. It is closed as `session stop --keep-worktrees` does: out of
  those lists for good, its worktrees left.

Then, one by one, **background sessions no task opened** that ended or that you
archived. Someone else started them, so it asks for each one, and `--yes` never removes
them. Each goes with `claude stop` and `claude rm`: it leaves Claude Desktop and
claude.ai, and its conversation stays for `claude --resume`. If it works in a worktree
Claude Code made, the worktree goes too when nothing would be lost; when Claude refuses,
it says why. A session answering now is never touched, nor one of Claude Desktop or a
terminal.

Before removing each thing it looks again, so a session that started meanwhile keeps its
folders. `doctor` says when there is something to clean.

- `--yes`: do not ask, except for the background sessions no task opened.

## augmented-brain update

Updates augmented brain and its Claude Code plugin.

Syntax: `augmented-brain update [--plugin] [--force] [--no-restart]`

```bash
augmented-brain update
```

It first asks GitHub for the latest version, once: if GitHub does not answer, it says so
and stops. If there is no newer version, it only updates the plugin (and augmented
brain in Codex, when you installed it there with `codex install`). If there is one,
it runs the published installer, which replaces the program and then updates the
plugin. Around it, it does what you would otherwise do by hand:

- **Before:** the health check of `doctor` (what fails is shown, so it is not taken for a
  problem of the new version), and a backup of every space that has one. If a backup
  fails, it stops and updates nothing: that copy is the way back. With no backup at all,
  it says it goes ahead without a copy to go back to.
- **The installer:** if downloading it fails (three tries, also through GitHub's API),
  `update` ends with an error and nothing has changed. The installer tries the new
  program before it replaces the old one: if it does not start, the old one stays. If
  the program is not the new version afterwards, `update` says so and ends with an
  error.
- **After:** the idle Claude sessions still running the old version are updated, one
  at a time, as `session restart --old` does: they all stay as they are, and only their
  augmented brain restarts. For those it cannot update (one answering, or on
  Windows one of Claude Desktop), it says which task is active in each space, and to run
  `augmented-brain session restart --old` again once they have finished their answer.

Options:

- `--plugin`: update only the Claude Code plugin, and augmented brain in Codex when it is
  installed there. The installer uses it.
- `--force`: update even when the backup before it fails.
- `--no-restart`: restart no session after updating; it only says which still run the
  old version, and that `augmented-brain session restart --old` updates them.
- `--from <address>`: for tests: install the release at this address instead of
  GitHub's latest. It must be `https://`, `file://`, or `http://` to this computer or to
  the host of a test VM (`10.0.2.2`).

`update` ignores `AB_RELEASE_URL` and `AB_MARKETPLACE`, and says so: a program could set
them so that the update comes from somewhere else. Of the other `AB_` variables, it only
passes `AB_CONFIG_DIR` and `AB_INSTALL_DIR` on to the installer.

## augmented-brain uninstall

Removes the program and the Claude Code plugin. Your notes stay.

Syntax: `augmented-brain uninstall [--config | --all] [--yes]`

```bash
augmented-brain uninstall
```

It shows what it will remove and asks first. augmented brain in Codex, when you
installed it there, goes too (as `codex uninstall`), and so does Telegram, when you
connected it: the session ends and leaves the keychain with the application, and the
Telegram program goes. The remote access services and the
sessions opened for tasks go first; if one cannot be stopped, nothing else is removed.

- `--config`: also remove the configuration and the profile.
- `--all`: start from scratch: also the configuration, the profile and every space's
  notes. It shows each notes folder with how many notes it has, and warns about those
  with no backup, which will be gone for good. Only what augmented brain keeps in a notes
  folder goes; a folder that holds a work folder, or has no notes, stays whole. Your
  backups are not touched.
- `--yes`: do not ask.

See [Updating and uninstalling](update-and-uninstall.md#uninstalling).

## augmented-brain mcp

Runs the MCP server: the tools Claude uses to keep your tasks and notes. **Claude Code
starts it**, through the plugin; you do not.

Syntax: `augmented-brain mcp`

It talks over its input and output. It finds the space again on every call, from the
folder Claude works in. The tools are in [MCP tools](mcp-tools.md).

## augmented-brain hook

Answers a Claude Code hook: a call Claude Code makes at a given moment. **Claude Code
runs it**, through the plugin; you do not. It reads what Claude Code sends on its input.

Syntax: `augmented-brain hook <event> [<part> | codex]`

```bash
augmented-brain hook session-start 1
```

A problem goes to its error output and the hook still ends with 0, so it never stops
Claude. The one exception is the guard (`pre-tool-use`): when it cannot give its answer,
it ends with 2, and Claude Code stops the command.

The events:

- `session-start`: a session starts. It hands Claude the profile, the rules, the index of
  tasks and what is due. It comes in up to nine parts, `session-start 1` to
  `session-start 9`, because Claude Code cuts each hook's text at 10,000 characters. Only
  the parts with something in them are sent. `session-start <part> codex` is the start
  of a Codex session: the same parts, measured for Codex, with a note on what is
  different there (see [Carry on in Codex](codex.md)).
- `pre-tool-use`: before every command and file change. This is the
  [guard](guard.md). `pre-tool-use codex` is the same guard registered in Codex, which
  cannot ask you: what it would ask about is refused (see
  [In Codex](guard.md#in-codex-experimental)).
- `user-prompt-submit`: before Claude answers a message. It tells Claude which tasks
  changed outside its session since it last looked (another session closed one, the
  panel changed its next step), so it reads them again instead of trusting what it read
  earlier. While the keychain is locked, it also tells Claude, and you, on every
  message: a session that started with it open would not know. It never holds up the
  message.
- `stop`: after each answer. It takes milliseconds, and:
  - reminds Claude to write in the journal of its session's task, once, after 20
    minutes without writing, or right away after a command that changes something
    outside the machine (a push, a merge, a deploy, a change in the cloud);
  - with `preferred_model` set (see [Configuration](configuration.md)), has Claude tell
    you when another model answered, once per session and model;
  - shows you, once, a change of the guard's lists or something the assistant saved for
    every session;
  - on Linux and macOS, looks at how much memory the window uses (VS Code's extension
    host, or Claude itself in a terminal), and has Claude warn you when it passes 2 GB,
    then 4 and 8 GB, once each (a fraction of a millisecond). See
    [Troubleshooting](troubleshooting.md#the-window-uses-a-lot-of-memory).
- `post-compact`: after Claude Code compacts a long conversation. It keeps the summary in
  `archive/sessions/` and points the task's journal at it.
- `session-end`: the session ends. It notes that it ended well, and starts the backup in
  the background.
- `pre-mcp-call`: before a call to a program the session uses (an MCP server). When
  you accepted on the panel a question asked in this very call (the same tool and the
  same arguments), it readies that yes for this call. It never stops a call.
- `elicitation`: a program the session uses (an MCP server) asks you a question. In a
  task's session that runs in the background it answers no at once and keeps the
  question, or answers yes when you accepted it in the panel and the session makes the
  very call it was asked in again. In
  any other session, or for a question that wants more than a yes, it does nothing, and
  the question stays in the terminal. See
  [When a program asks a question](task-sessions.md#when-a-program-asks-a-question).
- `post-tool-use` and `post-tool-use-failure`: after a call to such a program. When
  `elicitation` has just kept a question of this session, they tell Claude what was
  asked and how you answer it. They also run after a shell command that reads a secret
  (`secret-tool`, or `security` on macOS): when the keychain is locked, they tell Claude
  that this is why the command found nothing.
- `update-check`: not a call of Claude Code. Once a day, `session-start` runs it in the
  background to ask GitHub for the latest version, so no session waits for the network.
  A new version is told at the next session start.

## augmented-brain version

Prints the version of the program.

Syntax: `augmented-brain version`

```bash
augmented-brain version
```

`--version` and `-v` do the same.

## augmented-brain help

Prints the list of commands, in your language. With a command, what that command does,
its syntax, its options and an example.

Syntax: `augmented-brain help [<command>]`

```bash
augmented-brain help
augmented-brain help session start
```

`--help` and `-h` do the same: alone they print the list, and after a command its help
(`augmented-brain panel --help`). They need no configuration, so they work before
`init` too. Running `augmented-brain` with nothing prints the list as well, as an error
(exit code 2).

What each command prints is the start of its section on this page: the first paragraph,
the syntax, the options and the first example.

## Exit codes

Every command ends with one of these codes. A script can rely on them: they stay the
same from one version to the next (see [Compatibility](compatibility.md)). The messages
may change.

| Code | Meaning |
|---|---|
| `0` | It did what was asked. |
| `1` | Something failed, or did not end well. The message says what. |
| `2` | It was not run: the command line is wrong. |

A wrong command line is an unknown command or option, an argument missing or too many,
or a value it cannot use (`--language fr`).

A few commands give their codes a meaning of their own:

- `check` and `doctor`: `1` when a note is not valid, or something fails.
- `watch pr`: `0` only when the checks passed, the pull request was merged, or it starts
  no required check and GitHub lets it merge; `1` for everything else (closed, a
  conflict, a failed check, blocked, `--max` reached).
- `hook`: `0` even when something fails inside, so Claude is never stopped by it. The
  exception is the guard (`pre-tool-use`), which ends with `2` to stop the command when
  it cannot give its answer.
