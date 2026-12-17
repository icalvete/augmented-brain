# The guard


Claude is about to run `git push origin main`. Before it does, augmented brain reads the
command and stops it: pushing is for you. Claude tells you the change is ready, and you
push it yourself.

That check is the **guard**. It reads every command Claude runs, and every file it writes,
before it happens, and gives one of three answers: go ahead, ask you, or stop. When it
stops something, Claude gets the reason and what to do instead.

The short version, next to Claude Code's own permissions, is
[What Claude may do without asking you](what-claude-may-do.md). This page tells the
whole story; the lists of commands, one by one, are at the end, under
[In detail](#in-detail).

The reasons are in your language, the `language` of your
[configuration](configuration.md) (the system's while it cannot be read).

**The guard is a safety net against slips, not a security boundary.** It reads commands
as text. It catches the mistakes an assistant makes, also hidden inside other commands.
A program determined to get around it could. Read the
[disclaimer](https://github.com/icalvete/augmented-brain/blob/main/DISCLAIMER.md).

## In one minute

**It stops**, and Claude gives you the command to run yourself:

- a commit or a push, in any repository you have not listed (below);
- anything in a repository you marked as untouchable: commit, push and merge;
- becoming root (the administrator of the machine), unless you open an exception;
- a password, token or key written in a command or a file;
- wiping your home folder or the whole disk;
- in PowerShell, anything but reading: Claude reads the system with it, and does the rest in
  Bash.

**It asks you first**, and nothing runs without your yes:

- a commit, push or merge in a repository of your "ask" list;
- a push that overwrites what is on the server, even where Claude may push, or one to
  an address that is not one of the repository's remotes;
- an `aws` command with a profile you marked as production;
- `ssh` and the like to a machine you marked as untouchable;
- starting a release (publishing a version);
- root on a machine with an exception, each command, until its date;
- a command it cannot read to the end, or one that changes its own settings;
- saving a rule, your profile or a guard list, if you chose "ask first".

**It lets the rest through**: reading, writing your notes, building, testing, ordinary
commands. Then Claude Code's own permissions decide.

## Where it watches

As it comes, everywhere. The guard reads every command in every Claude Code session on
this computer, inside your spaces or not, and its lists hold for the whole computer. A
repository that is not in them is closed to commits and pushes, in any project.

If you choose, on the panel's Guard page, that augmented brain acts **only in your
spaces**, outside them the guard keeps to its own files, your home folder and what your
lists name: production profiles, untouchable machines and the repositories of your
lists. Root, secrets and commits elsewhere are then up to Claude Code's permissions. A
command that goes into a space is checked with every rule. The table is in
[Spaces](spaces.md#outside-every-space).

## Let Claude commit in a repository

By default, Claude never commits or pushes. For a repository of yours where you want it
to, list it in the configuration, in any space:

```toml
[spaces.work]
git_allowed_repos = ["~/code/blog", "~/code/blog-*"]   # commit and push freely
git_ask_repos = ["~/code/shop"]                        # ask me each time
```

- Claude must name the repository in the command: `git -C ~/code/blog push`.
- A git worktree (a second working folder of the same repository) counts as its
  repository.
- `~/code/blog-*` covers every `blog-<name>` folder next to `blog`.
- A repository in both lists asks.
- The lists of every space count together: a repository is yours, not the space's.

The easiest way is the panel's **Guard** page. Adding a repository to the list where
Claude commits and pushes without asking shows a warning, and you must tick a box that
says you understand. Add only repositories where a mistake can be undone.

The page can also write why you add a repository: fill in "Why" and it goes next to it
in `config.toml`, with the day (`"~/code/shop",  # 2026-11-28, the online store`). A list
you keep by hand over many lines, with your own comments, stays as it is: the page adds
the new repository before the closing `]`, and taking one out takes only its line.

When the guard stops a commit, Claude tells you so and where to allow it: this page,
which opens when you type `/brain:panel`. In the first-session interview, if you write
code, Claude asks which repositories they are and offers to open it for you.

**Merging a pull request is a push too.** `gh pr merge`, `glab mr merge` and `glab mr
accept` follow the same lists. gh and glab have no `-C`, so the command must say which
repository it is:

- `cd ~/code/blog && gh pr merge 12`: the folder in the `cd` is the repository.
- In the repository's own folder, Claude Code removes that `cd` before the guard sees
  it. There, Claude names the repository: `gh pr merge 12 -R owner/name`, or the pull
  request's address.
- A repository named that way must be one of the folder's remotes, or the merge is
  stopped.
- The folder the session is in does not count on its own.

`gh pr merge --admin`, which skips the branch's protection, always asks. Only the command
itself counts: `gh pr merge` written in a pull request's body or a commit message is not
a merge, and neither is an address or `--admin` in the text given to `--body` or
`--subject`.

## Repositories Claude must never touch

Some repositories are not yours alone, or are one wrong push away from production. List
them as **untouchable** and the guard denies `git commit`, `git push` and merging a pull
request there, whatever the other lists say: it wins over `git_allowed_repos` and
`git_ask_repos`. Also the commands that make a commit without saying so: `merge`,
`cherry-pick`, `revert`, `am`, `pull` and `commit-tree` (`pull --ff-only` and `merge
--ff-only` make none, and pass). They live in `guard.toml`, one list for the whole computer:

```toml
untouchable_repos = ["~/work/core", "~/work/cli-*"]
```

- Same form as the other lists: `~`, a `*` in the last part, and a worktree counts as its
  repository.
- The answer says the repository is untouchable and that only you can change it. Claude
  is told not to look for another way.
- Add and remove them in the panel's **Guard** page. Removing one asks you to type the
  folder's name, and warns you: from then on the other lists decide, so if the repository
  is in `git_allowed_repos`, Claude will commit and push there.

## Questions that say what they are about

When a repository is in `git_ask_repos`, the question names the repository, the branch
and where the remote leads (the address, never a password): `Branch: feat/x. Remote:
git.example.com/acme/app`. The same for merging a pull request.

## Production profiles and untouchable machines

You give them in the first-session interview, or any time: "the AWS profile `shop-prod`
is production", "never touch `db01` without asking me". Claude saves them with the
`safety_save` tool. They hold on the whole machine, in every space.

Claude can only add to these lists. To take one out, use the panel's **Guard** page, or
edit `production_aws_profiles` and `untouchable_hosts` yourself
([Configuration](configuration.md)). An addition does not leave the lists waiting for you
to accept them: if you had accepted them, they stay accepted, and commits and pushes do
not start asking. If something else had changed them first, they still wait for you.

These lists are in no backup, because they may name your work's machines. After a
restore on a new machine, the next session offers to ask you for them again.

## Root on one machine, for a while

Sometimes Claude really needs root on a machine, for a migration, say. The quickest way
is to ask Claude in a session: "give yourself root on db01 until Friday". It uses the
`root_exception_save` tool, and Claude Code always asks you first, showing the machine,
the date and what it is for. Say yes only if you asked for it. This works from a session
you follow on another device too. You can also write the exception, with its end date,
in the configuration:

```toml
root_ask = ["db01 until 2026-12-31"]
```

Until that date, root on `db01` asks you each time instead of being stopped. The command
it runs is still checked. After the date, root is stopped again by itself, and
`augmented-brain doctor` says the line can go. The date is required, so no exception is
left behind.

You can also add it in the panel's **Guard** page, on this computer (from another device
the page only shows). It asks you to type the machine's name again, and reminds you that
until that date Claude may run commands as root there, after you confirm each one.

**On Windows** the exception is for the administrator. Claude becomes it one command at a
time, with `gsudo <command>` (or Windows' own `sudo`): each one asks you, and the command
is still checked. Windows shows its own prompt (UAC) on that computer's screen too, so it
works only when you are in front of it: from a session you follow on another device you
cannot accept it. Nothing stays elevated: gsudo's cache, an elevated shell, SYSTEM, `runas`
and `Start-Process -Verb RunAs` are stopped even with the exception.
`augmented-brain doctor` warns if gsudo keeps its elevation (`CacheMode Auto`) or if you
started from a terminal run as administrator, because then the guard cannot see it.

Either way, the date cannot have passed and is 30 days ahead at most: keep it close, and
add the exception again if the work takes longer. A machine has one exception: adding it
again changes its date. To take one out, ask Claude or use the panel. Claude Code tells
you, after the next answer, every exception Claude added or took out.

## Asking before Claude saves a rule

Some of what Claude saves changes how every session works from then on: a rule, your
profile, and what it adds to the guard's lists. You choose how much it does on its own:

- **Save and tell you.** Claude saves it, and Claude Code tells you in a line of its own
  what was saved. If you did not ask for it, tell Claude to undo it. This is how it works
  unless you choose otherwise.
- **Ask you first.** Before a rule is saved, changed or retired, before your profile
  changes and before anything is added to the guard's lists, Claude Code shows you what
  would be saved and you say yes or no. If you say no, nothing is written.

You choose on the panel's Guard page, under "What the assistant saves on its own"
(`memory_trust` in [`session.toml`](configuration.md#sessiontoml)). Claude cannot change
it on its own: the guard asks before a write to that file. Sessions already open follow
the new choice from their next save.

Tasks, the inbox, references and lessons are always saved without asking: they are the
work itself, and they do not tell Claude how to behave.

In a session that skips Claude Code's questions (see
[below](#sessions-that-skip-claude-codes-questions)), "ask first" cannot ask: the guard
refuses the save there, and Claude tells you what it wanted to save so you can save it
from another session.

## Only you change the guard's lists

The assistant works in the same account as you, so the guard cannot be a wall. It does
four things so that the lists stay yours:

- **It asks before a write to the guard's files** (`config.toml`, `guard.toml`,
  `secrets.toml`, `remote.toml`, `session.toml`, the seal below, Claude Code's
  and Codex's settings, and `~/.claude.json`, where Claude keeps which folders it
  trusts), or to what runs the guard: the plugin as Claude Code keeps it
  (`~/.claude/plugins/cache/augmented-brain/`, `installed_plugins.json`) and the
  `augmented-brain` program. Copying, unpacking or syncing into the folder that holds
  one of them asks too (`cp -t`, `tar -C`, `rsync`).
- **It denies reaching the panel.** Reading `panel.json` (the panel's key) with a tool
  or a command, also by a pattern or by copying, archiving or searching its folder, and
  calling a panel page from a command, are denied, however the address is written: the panel's Guard page is how you change the lists, and it works
  with that key. `augmented-brain panel` never prints the key either: it prints a link
  that works once, and run by Claude it prints none, nor does `augmented-brain panel
  remote`: they ask you to run them in a terminal of your own. They know Claude runs
  them by the `CLAUDECODE` variable, or by a `claude` process among the programs that
  started them; removing, changing or emptying that variable (`env -u CLAUDECODE`,
  `unset`, `env -i`) is denied.
- **It denies answering for you.** Your answer to a question a program asks in a task's
  session comes in through `augmented-brain hook post-tool-use`, which Claude Code runs.
  A command that runs it by hand is denied: it could record a yes you never gave. See
  [When a program asks a question](task-sessions.md#when-a-program-asks-a-question).
- **It notices a change it did not see.** The guard keeps a seal of its lists: taken
  when you start a session and when you save in the panel. A session a program starts
  (`augmented-brain session start`, any `claude --bg`) does not take it. When Claude only adds a
  production profile or a machine to lists you had accepted, the seal follows: adding
  only makes the guard ask more. If the lists differ from the
  seal, something else changed them, and a commit, push or merge that the lists would
  let through asks first, and the Guard page and `doctor` say so, until you accept them
  in the Guard page or you start a new session. Meanwhile the lists cannot soften the
  guard: a root exception for this machine does not count, and every `aws` command
  and every `ssh`, `scp` or `rsync` to another machine asks, since a profile or host
  taken out may be what changed. A new session takes the lists as they
  are, and Claude Code tells you so itself. When Claude Code compacts a conversation, or
  after `/clear`, the seal stays: that is not you looking. If the seal cannot be read,
  the guard asks too, and `doctor` says why. The Guard page shows what was added and
  removed since then.
- **It tells you what the panel changed.** A change to the lists made in the panel, or
  lists accepted there, reaches you as a line from Claude Code itself, not from Claude,
  after the next answer or message in your open sessions.

What this does not stop: a script that Claude writes in line (`python -c`, or a script
typed into the command itself) can still edit the files, as it can anything your account can. The guard then notices the
change and asks before a push, but it did not prevent it. It is a safety net, not a
security boundary.

## Accepting from another device

On a computer you reach from elsewhere (a server, a machine with no screen), open the
panel from your phone with `augmented-brain panel remote` and accept the lists there.
From another device the Guard page only shows, unless the device is one you authorized:

1. Once, on this computer's own panel, open the Guard page and, under **Devices that
   can change the guard**, authorize your phone. On a computer with no screen, reach
   that panel once through an SSH tunnel (`augmented-brain panel --no-browser` prints
   how). Or by hand: the phone's remote Guard page shows its id; add it to
   `remote_devices` in `guard.toml`, then open a Claude session yourself in a terminal
   there (`claude`, not one in the background): the session you open takes the lists.
2. From then on, the phone's remote panel can change and accept the lists. Accepting
   shows what was added and taken away, and asks you to tick that you made or asked
   for those changes.

For each request, the panel checks three things, and if any fails the page only shows:
the request came through Tailscale (on Linux, the kernel says the connection is
Tailscale's, not a program of your account, as the assistant is); Tailscale says which
device sent it, and it is yours and in the list; and it is not this computer.

Authorize only devices the assistant cannot reach: your phone, not a computer where
Claude runs or that it can reach by `ssh`. From there it could change the guard as you.
For a stronger network, turn on
[Tailnet Lock](https://tailscale.com/kb/1226/tailnet-lock): without it, Tailscale's own
servers could add a device to your network.

## Sessions that skip Claude Code's questions

Claude Code has a mode that skips its permission questions: `bypassPermissions` ("bypass
permissions"). Do not use it with the guard. Anthropic's documentation does not promise
that Claude Code still shows you the guard's questions in that mode, and in a test with
Claude Code 2.1.325 it ran a command the guard asked about without showing the question.
So in that mode the guard stops everything it would otherwise ask you about: production,
untouchable machines, the "ask" list, a push that overwrites, a release, saving a rule
with "ask first". Claude tells you what it wanted to do and why. Then you can do it
yourself, or start a session in another mode and allow it there.

## In Codex (experimental)

The guard also works in [Codex](https://developers.openai.com/codex/hooks), OpenAI's
coding assistant, as its `PreToolUse` hook. It was tried with Codex CLI 0.170.0. It is
set up with `augmented-brain codex install`, along with the rest of augmented brain in
Codex: see [Carry on in Codex](codex.md).

Codex cannot show you a question from the guard: when a hook asks, Codex runs the
command anyway. So in Codex the guard never asks. Everything it would ask you about in
Claude Code is refused: production, untouchable machines, the "ask" list, root on a
machine with an exception, a release, saving a rule with "ask first". The assistant tells
you what it wanted to do. Then you do it yourself, or from a Claude Code session.

It checks the same as in Claude Code: commands, file changes (Codex's `apply_patch`, also
when it is named in a command) and the tools that save a rule, the profile or the
guard's lists.

`codex install` also turns off a setting of Codex, `unified_exec_tty`. With it on, the
assistant can open a terminal and type commands into it. What it types there does not go
through the hook, so the guard never sees it. And it trusts the guard's hook for you:
Codex runs a hook only once you trust it.

What to know before relying on it:

- **If the guard fails, the command goes through.** Claude Code stops a command when its
  hook breaks. Codex does not: a hook that ends with an error other than `2`, takes
  longer than its `timeout` or answers something Codex cannot read lets the command run.
  augmented brain answers in a few milliseconds and ends with `2` when it cannot answer.
  On Linux and macOS a missing program is stopped too; on Windows it is not.
- **Keep Codex's own protections on.** Use its sandbox (`sandbox_mode = "workspace-write"`)
  and its approvals. The guard is one more net, not a replacement for them.
- **A new version needs its hooks trusted again.** Codex trusts a hook as it was: when
  an update changes it, Codex stops running it. `augmented-brain update` trusts it again;
  `augmented-brain codex status` and `doctor` say when it is needed.
- The guard protects Codex's `config.toml` and `hooks.json` (in `~/.codex`, in the folder
  `CODEX_HOME` names, and the project's `.codex/`), as it does Claude Code's settings.

## When something is wrong with it

- **The configuration cannot be read.** Then the guard cannot know your lists. It asks
  you before every `aws` and every `ssh` and the like (`scp`, `rsync`, `sftp`, `mosh`,
  `sshfs`, `autossh`), and before the tools that call AWS. To go back to a version that worked, run `augmented-brain config history`
  and then `augmented-brain config restore <number>`
  ([Configuration versions](config-history.md)).
- **The program is missing or broken.** Claude Code stops every command and file change
  instead of letting them through (Claude Code 2.1.295 or later; `doctor` warns about an
  older one). If the guard itself fails while checking, it refuses that one action and
  Claude tells you: it is a bug in augmented brain, which you can report from the
  panel's Help page.
- **The configuration folder is unknown** (no `HOME`, as in some services and
  containers), **or `config.toml` is gone but the rest is still there.** The guard asks,
  as when the configuration cannot be read.
- **`guard.toml` cannot be read.** The guard asks before every commit and push until it
  is fixed or removed.
- `augmented-brain doctor` tries the guard for real and tells you if it is not working.

## In detail

The lists below say, command by command, what the guard stops, what it asks, and
what it reads inside other commands. You do not need them to use it; they are here for
when you want to know why a command was stopped or asked about.

### What it stops

- **Commits and pushes.** `git commit`, `git push`, and what publishes like a push:
  `git subtree push`, `git send-pack`, `gh release create`, `glab release create`, and
  the same through GitHub's API (`gh api` writing a file with `contents`, or a GraphQL
  request, GitHub's other API, that merges or moves a branch). Unless you let Claude in a repository ([above](#let-claude-commit-in-a-repository)). Asking for help passes: `git commit
  --help`, `gh pr merge --help`, `su --version`.
- **Becoming root.** `sudo`, `su` (and `sudo-rs`, `su-rs`), `doas`, `pkexec`, `run0`, `sudoedit`, `systemd-run`
  without `--user`, `ssh root@…` (also `-o User=root`), a container given the whole
  machine (`docker run --privileged`, `-v /:/host`, `--pid=host`, the Docker socket or one
  of the machine's disks; with `podman` and `nerdctl` too, and `kubectl debug node/…`), and on
  Windows `gsudo`, `sudo`, `runas`, `Start-Process -Verb RunAs` and the commands that change
  Windows as its administrator does (`schtasks … /RL HIGHEST`, `sc create`, `reg add
  HKLM\…`). Claude gives you the exact command to run yourself. Running as another user (`sudo -u www-data …`) is fine.
- **Secrets.** A token or key written in a command or in a file Claude writes. Secrets are
  read from the system keychain, an environment variable or a secrets manager, never
  typed in.
- **Wiping your home folder or the whole disk.** `rm -r` of `~` or `/`, also after a
  `cd` (`cd ~ && rm -rf .`) or with a pattern that takes everything in it (`rm -rf ~/*`,
  `~/.*`), and on Windows however the path is written. Moving it away (`mv ~ …`) or
  emptying it with `rsync --delete` too.
- **PowerShell, except reading.** The guard reads a small part of PowerShell: the cmdlets
  that only read (`Get-ChildItem`, `Get-Content`, `Get-CimInstance`, `Select-Object`,
  `Where-Object`, `Format-Table`…), joined with `|`, with plain words, quoted text and
  parameters. Anything else in PowerShell is stopped, above all what could hide a command
  inside a reading one: `$( )`, `$variables`, `{ }` blocks, `[IO.File]::` calls, `&`,
  redirections, the `` ` `` escape. So are a cmdlet that reaches another machine
  (`-ComputerName`), the environment (`Env:`, where secrets often are) and `cmd` from Bash.
  `powershell -Command "…"` from Bash is read like the PowerShell tool. What is stopped,
  Claude does in Bash (Git Bash on Windows).

### What it asks you first

- **Production.** An `aws` command with a profile you marked as production. It checks
  every profile the command may use: `--profile`, `AWS_PROFILE`, `AWS_DEFAULT_PROFILE`,
  or `default` when none is set. An `aws` command that only reads goes through without
  asking: `describe-*`, `list-*` and `get-*`, `wait`, `help`, `logs tail`,
  `logs filter-log-events`, `cloudformation validate-template` and `s3 ls`. Except the
  reads that hand out a secret or a credential: `secretsmanager get-secret-value`,
  `ssm get-parameter*` with `--with-decryption`, the login tokens of `ecr`, `eks` and
  `codeartifact`, the credentials of `sts`, `sso` and `cognito-identity`,
  `lambda get-function*` (it shows the environment variables), `s3api get-object` and
  a few more: those ask. So does an option or a service it does not recognise, or one
  only known when the command runs. The same for tools that call AWS on their own: `cdk`,
  `sam`, `serverless`, `terraform`, `tofu`, `pulumi`, `eksctl`, `copilot`. And any other
  program with a production profile set in the command itself (`AWS_PROFILE=prod bash
  deploy.sh`): whatever it runs may reach AWS with it.
- **Machines not to touch.** `ssh`, `scp`, `rsync`, `sftp`, `mosh`, `sshfs` and `autossh`
  to a host you marked as untouchable, also when they only go through it (`-J`,
  `ProxyJump`, which reach a machine through another) or name it in `-o HostName`. `db01` and `db01.example.com` count as the same host.
- **Starting a release workflow by hand** (`gh workflow run release`, or the same
  through `gh api`). It publishes a version, so it is your call, but you do not need a
  terminal: say yes only if you asked for that release now. If you say no, or nobody
  answers, nothing starts. In a session that
  [skips Claude Code's questions](#sessions-that-skip-claude-codes-questions) it is
  stopped instead. Other workflows go on; one named only by its number
  asks too.
- **Pushes that rewrite history**, even where Claude may push: `--force`, `--delete`,
  `--mirror`, `--prune`, or a branch name written with a `+` or `:` in front (git's way
  of saying "overwrite" or "delete").
- **Pushes to somewhere else.** A push from a repository where Claude may push, to an
  address that is not one of its remotes (a URL, another folder). When that folder is a
  repository of your lists, its own answer counts.
- **git and gh told something the command does not show.** git settings that run a
  command, bring an alias or point to another remote or settings file, however they are
  given (`-c`, `GIT_CONFIG_PARAMETERS`, `git config`, `GIT_CONFIG_GLOBAL`); a change
  made through `gh api graphql`; running a workflow again (`gh run rerun`) or
  starting one with `repository_dispatch`; saving a gh or glab alias.
- **What it cannot read.** A program given as a variable (`$TOOL deploy`), commands
  nested too deep (more than four commands, one inside another: `sudo`, `ssh`, `bash -c`,
  `find -exec`, a git alias), a command longer than 256 KB, `rm -rf "$DIR/"*` with a
  variable that may be empty, an `rm -r .` after a `cd` it cannot follow, a script it
  cannot read or larger than 64 KB, a script that the same command writes in a way it
  cannot read and then runs (`curl -o x.sh … && sh x.sh`). And a shell fed what a
  program writes (`curl … | sh`: save it to a file and run the file, and it is read), a
  script that is a command's output (`source <(…)`), git, gh or glab told what to do by
  a variable (`git $cmd`), `xargs` handing git or a shell the words it reads, and
  `rm -r "$(…)"`.
- **The guard's own settings.** Claude never changes augmented brain's configuration,
  Claude Code's settings or Codex's on its own, since a line there could switch a check
  off.

### It looks inside

The guard reads what runs inside other commands: `ssh host '…'`, `vagrant ssh -c` (and after `--`),
`docker exec`, `podman exec`, `kubectl exec`, `bash -c`, loops, what a pipe feeds a shell
(`echo 'sudo …' | bash`), short scripts Claude runs (`bash deploy.sh`,
`./deploy.sh`), also when the same command writes them first (`echo '…' > x.sh && bash
x.sh`), a file a shell reads (`bash < x.sh`, `cat x.sh | bash`), `env -S '…'`, braces
and `$IFS` as the shell expands them, the programs that run the rest of their line
(`strace`, `screen`, `tmux`, `setpriv`, `sg`, `at`, and the shells `fish`, `tcsh`, `csh`
and `mksh`), your git aliases (`git ci` when `ci` stands for `commit`) and those of gh
and glab, and the commands git runs from its options and variables (`--upload-pack`,
`difftool -x`, `GIT_SSH_COMMAND`, `GIT_EDITOR`). A shell that only checks a script's syntax
(`sh -n install.sh`, `bash -o noexec`) runs nothing, so it is let through. It checks the commands Claude leaves running to watch something, and
those of the helpers Claude starts (subagents and workflows).

## Next

- [Configuration](configuration.md): every list, with an example.
- [Troubleshooting](troubleshooting.md): when the guard stops something it should not.
