# Changelog

## Unreleased

## 1.7.3

Released 2026-12-17.

- **The dispatch wakes a task's session that was restarted, instead of stopping it.**
  A session restarted (after an update, say) goes on in a conversation of its own;
  woken, it came back under a new id, the dispatch took it for a copy and the task was
  left with no session. Now it is kept, as the task's session.
- **What you wrote is not news.** A Jira issue whose last change is yours, or your
  assistant's in your name, no longer comes back to you as something that came in.
- **`augmented-brain dispatch status` says "at all hours"** when the dispatch runs all
  day, instead of "from 0 to 0 h".

## 1.7.2

Released 2026-12-17.

- **The dispatch now tells you what it brought.** A note in a task that nobody reads is
  not news. With Telegram connected, each pass that brought something sends you one
  message, from your own account to your Saved Messages: what came, from whom, and to
  which task or inbox it went.
- **The session of a task that got something hears of it at once.** If it was waiting,
  the dispatch wakes it with a message and it tells you what came; before, it only saw
  it when you next wrote to it.
- **A session at work hears that its task changed within its turn.** Before, a new line
  in its task's journal (what the dispatch brought, another session's note) reached it
  only at your next message; now it comes after its next command. And the task a
  session was opened for counts as its own: any change of it is news.
- **`augmented-brain dispatch on` works the first time.** On a computer where the
  dispatch had never run, it refused, saying Claude would run on an API key: the folder
  it checks the subscription in did not exist yet. It now makes that folder first. When
  Claude Code cannot be started at all (for instance while it updates itself), it says
  so, instead of blaming an API key.
- **When the dispatch is in doubt, it goes to the inbox.** Between two tasks, it names
  both in the inbox; between work and nothing, it counts as work. Nothing doubtful is
  dropped without you seeing it.

## 1.7.1

Released 2026-12-17.

- **Fixed: your click on Approve was lost in a session that started before 1.7.0.** A
  session keeps the plugin it started with. After updating, such a session put a
  program's question to you with the two buttons, but had nothing to take your click,
  so the program asked again. Now a session asks with buttons only when its plugin can
  take the answer; one that started earlier sends you to the panel's Today page, as
  before, and says that restarting it (`augmented-brain session restart`) brings the
  buttons.

## 1.7.0

Released 2026-12-17.

- **A program's question in a task's session is now answered in the chat.** When a
  program a background session uses (an MCP server) asks you to confirm something, the
  session puts the question to you with the program's own words and two buttons,
  **Approve** and **Decline**, which Claude Desktop and claude.ai show, on the phone
  too. One click answers it; you no longer have to open the panel. The panel's Today
  page still works, for when the buttons did not reach you. Only your click counts: a
  question the session words its own way is stopped before you see it, and the guard
  denies a command that would record the answer by hand. See
  [When a program asks a question](docs/guide/task-sessions.md#when-a-program-asks-a-question).
- **On a Mac, `doctor` and `augmented-brain keychain` now say whether the keychain is
  open.** Before, augmented brain could not tell on macOS. When it is locked, they give
  `security unlock-keychain; augmented-brain keychain`, which asks for the password in
  the terminal and then says whether it opened. Sessions do not ask before every message
  on a Mac, because a locked keychain makes macOS show a password window each time.
- **New: the dispatch brings what comes in by mail and Jira to its task.** Turn it on
  with `augmented-brain dispatch on`. Every 15 minutes, from 8 to 20 h, a short Claude
  that can only read looks at your mail and Jira through your claude.ai connectors. Each
  message goes to the journal of the task it is about, or to your inbox if no task
  covers it. Each one comes once, and nothing is ever sent or changed. It runs only on
  your claude.ai subscription, never on an API key. It is off until
  you turn it on; see [Mail and Jira to their task](docs/guide/dispatch.md).
- **A keychain that locks while you work is told at once, and the line that opens it
  says whether it opened.** If the keychain's program stopped and came back locked, a
  session already running did not know: secrets read as missing, and nobody heard for
  hours. Now every session hears it before each answer and you see it in its window,
  also right after a command that reads a secret. The line that opens it used to end
  in silence even with a wrong password; it now ends with the new command
  `augmented-brain keychain`, which says "open" or "still locked". Sessions are also
  told never to make a new keychain to get out of a locked one, which loses every
  secret it holds.

## 1.6.2

Released 2026-12-16.

- **Your yes to a program's question opens the call again, however the program words it.**
  Hub words its question a little differently on every call, even when the session sends
  exactly the same, so the yes you gave on the panel often did not match the call made
  again, and the session got a new question to answer. Your yes is now bound to the call
  the question was asked in (the same tool, the same arguments): the session makes it
  again and it goes through. If the session changes what it sends, your yes does not
  count.

## 1.6.1

Released 2026-12-16.

- **A program's question tried again is explained again.** If a task's session tries
  again a question you have not answered on the panel yet (say after you said yes in
  the chat, which does not count), augmented brain says no again and now tells the
  session why, so it reminds you to answer on the panel's Today page. The session is
  also told not to change what it sends to get around the question.

## 1.6.0

Released 2026-12-14.

- **A task's session no longer stops at a program's question nobody sees.** When a
  program a session uses (an MCP server, such as a connector) asks you to confirm
  something, Claude Code shows it only in the session's terminal, and Claude Desktop and
  claude.ai just say it waits for you on your computer. In a task's session, augmented
  brain now answers no at once and the session goes on; it tells you in the chat what
  was asked, and you answer on the panel's Today page, from your phone too. If you
  accept, the session does it again and the answer is yes. A session stopped at a
  question it cannot pass on is named in `session list`, with the `claude attach` that
  opens it.

## 1.5.3

Released 2026-12-11.

- **Security fixes from Go 1.26.12 and golang.org/x/net 0.64.0.** Five known issues in
  `net/http`, `mime/multipart` and `x/net` (GO-2026-7037, 7039, 7049, 7051 and 7052) that
  the program could reach, mostly too much CPU on crafted input. The programs are now
  built with the versions that fix them.
- **Claude can no longer get the panel's address by removing a variable.** `augmented-brain
  panel` and `panel remote` hid the address from Claude only through the `CLAUDECODE`
  variable, and `env -u CLAUDECODE` printed it. The guard now denies removing, changing or
  emptying that variable, and the panel also looks for a `claude` process among the
  programs that started it.
- **A session a program starts no longer accepts the guard's lists.** A session opened by
  `augmented-brain session start` (or any `claude --bg`) took lists changed outside the
  panel as the ones you had seen, so a session that changed them and then started another
  had them accepted. Now only a session you open takes them.
- **Accept the guard's lists from your phone.** On the Guard page you can authorize
  devices of your Tailscale network (`remote_devices` in `guard.toml`). From one of them,
  the remote panel changes and accepts the lists, as this computer's own panel does: on
  Linux, for each request it checks that the connection is Tailscale's, which device sent
  it, and that it is not this computer. Elsewhere, and from any other device, the page
  only shows, as before.
- **Accepting the lists asks you to tick that you saw what changed.** The Guard page
  shows what was added and taken away, and the button needs the box ticked.
- **`doctor` says how to accept the guard's lists on a computer with no screen,** and
  recommends Tailnet Lock when devices may change the guard from the remote panel.
- **Closing a task leaves no session on record when Claude is slow to end it.** The
  stop now waits for the session's process before taking it out of Claude's lists. If
  Claude keeps the session (its worktree has changes not committed), the record goes
  anyway and the log says why, in Claude's words. A session that still runs stays on
  record, and the next session started tries again.
- **`session list` no longer offers `session start` for a parked or closed task.** It
  says the stop did not finish, and gives the `session stop` that finishes it.
- **The primary computer says when another one changed your profile or a shared rule
  directly.** An earlier version, or a Claude session opened before an update, does not
  know about the primary computer, and its change arrives as it is. The primary computer
  now says so once, at its next session, and `augmented-brain doctor` lists the last
  month's, with the computer, the date and what changed. Nothing is undone by itself.

## 1.5.1

Released 2026-12-09.

- **On Windows, the guard no longer takes `gcim` for `Get-CimInstance`.** Windows
  PowerShell has no such alias: there the word runs whatever program on the PATH is
  called so, and the guard let it through as a read. Now it stops it.

## 1.5.0

Released 2026-12-09.

- **A task can have a session of its own on Windows too.** `session start`, `session
  list` and `session stop` work there as on Linux: the session starts in the background in
  the task's folder, shows up in claude.ai and Claude Desktop, and parking or closing the
  task closes it. `session restart` never restarts the session it runs in by mistake: when
  it cannot tell which one that is, it restarts none and says so.
- **Restoring notes keeps their scripts runnable.** A restore, and `check`, closed the
  notes to others by making every file 0600, which took away a script's execute bit;
  the next backup then saved that as a change. Scripts now become 0700.
- **On Windows, `remote status` says when remote access has not started yet.** It
  starts when you log in at the computer's screen; it no longer points to a log that
  does not exist yet.
- **On Windows, the installer asks its questions over ssh too.** Run through `ssh -t`, it
  took the session for nobody at the keyboard: it asked nothing, not even the language,
  and stopped at Git. Now a session with a terminal counts as a person, as at the
  computer itself.
- **A locked keychain is said, not taken for missing secrets.** On a Linux computer with
  no desktop the keychain is locked after every reboot, and a locked keychain answers as
  if each secret were not there: the panel and `restore` said to store again secrets you
  had, and Telegram read as not connected. Now every new Claude session, `doctor`, the
  panel's Secrets page, `restore` and `telegram check` say the keychain is locked, with a
  line that asks for its password without showing it and opens it.
- **For a worktree Claude does not trust yet, `session start` names its main repository.**
  Claude keeps the answer to its trust question there, so saying yes once covers every
  worktree of the repository, the ones to come too. The guard also asks before the
  assistant writes `~/.claude.json`, where Claude keeps those answers: the assistant
  cannot trust a repository for you.
- **One primary computer for your shared notes.** The computer where
  `backup setup --shared` makes their repository is the primary; for shared notes
  connected before, run `augmented-brain computer primary` on one; installing on another
  computer says so when none is. Only that one changes your
  profile and the rules for every space. On the others, such a change (by Claude, the
  panel, `import` or by hand) is not made: it becomes a proposal, and the primary
  computer shows it at its next session and on the panel's Backup page, to apply it or drop it. Lessons, knowledge and
  the names of your secrets still come from any computer. Without a primary, nothing
  changes.
- **On Windows, Claude can read the system with PowerShell, and become the administrator
  safely.** The guard used to stop every PowerShell command. Now it lets through the
  cmdlets that only read (`Get-ChildItem`, `Get-Content`, `Get-CimInstance`…) and stops
  the rest, above all what could hide a command inside a reading one (`$( )`, `{ }`,
  `[IO.File]::`, redirections). With a root exception, `gsudo <command>` asks you, and the
  command it runs is checked too; `runas`, `Start-Process -Verb RunAs`, gsudo's cache and
  an elevated shell are stopped. `augmented-brain doctor` warns when gsudo keeps its
  elevation or when you started from a terminal run as administrator.
- **The installer offers remote access, with no steps by hand.** Say yes and Claude opens
  once or twice for the questions only a person answers (trust the folder, "Enable
  Remote Control?") and closes by itself when you accept; then the service is set up
  under the computer's name. On Windows the question no longer leaves the service stuck.
- **Adding a computer is now the usual installer and a few answers.** It asks whether
  this is your first computer with augmented brain. If not, it signs you in to GitHub
  with a code, finds your backups whatever their names, brings your shared notes and
  profile (no interview), and asks space by space: bring it, start a new one, or leave it
  out. It also gives the computer a name of its own. No addresses to type, no files to
  edit.
- **`augmented-brain backup setup --shared` no longer needs an address.** It finds, in
  your GitHub account, the repository where your other computers keep your shared notes,
  whatever its name, or makes a private one on the first computer. No more copying
  addresses by hand.
- **Each computer can have a name of its own: `augmented-brain computer name <name>`.**
  Two computers with the same system name, such as one machine with Linux and Windows,
  took the same names for their backups and their remote sessions. Now each one's new
  backups and remote sessions take its own name.

## 1.4.1

Released 2026-12-07.

- **A new guide: On a server without a desktop.** How to set up augmented brain by hand
  on a Linux server you never sit at (a VPS, a computer that is always on): what needs
  root (a keychain, linger, Tailscale), what does not, and a full example of a server you
  work on from Claude Desktop and your phone, with what to do after a reboot.
- **Closing or parking a task closes its session even when the session was busy.** If
  the session kept answering, or waiting for a permission, for the 30 minutes the
  closing waits, it used to stay open for good. Now the closing stays on record, and the
  session closes once it ends an answer.
- **`session start` no longer doubles a session started by hand.** When Claude already
  has a session of the task under the same name and in the same folder (started with
  `claude --bg`, or brought from another computer), that one becomes the task's session
  and is pinned, instead of a second one opening beside it.
- **`session start` on a parked task takes it up again.** The task goes back to the
  phase it had before it was parked, so parking it again closes its session. Before,
  the task stayed parked with a session open that nothing would close.
- **A task's session that Claude lost comes back with its conversation.** When Claude
  no longer has the task's last session but its conversation is still on the computer,
  `session start` opens it again with that conversation, instead of a new session that
  knows nothing of what was done.
- **Pins of sessions Claude no longer has go.** A task's session whose process vanished
  used to leave its pin behind; now opening a session takes such pins out.
- **A new guide: On a server managed by Puppet.** The module
  icalvete/puppet-augmented_brain prepares a Linux server without a desktop for one
  person; the guide says what it does, what it leaves to you (signing in, your spaces,
  the keychain) and goes through a full example of a VPS you work on from your laptop.

## 1.4.0

Released 2026-12-06.

- **Every page of the panel says which computer it is from.** The machine's name is under
  the logo (on a phone, under the top bar) and at the start of the tab's title, so a
  panel opened through an SSH tunnel or from your phone is never mistaken for another.
- **Claude and the panel set a task's importance and deadline.** Say "this one is
  important" or "this must be done by the 27th" and the task goes up the list; the
  journal says so. `task_new` and `task_update` take `importance` and `due`, and the
  task's form in the panel has both. More than 3 important tasks is allowed, but Claude
  tells you, and the weekly review asks you to choose which stay important.
- **Your shared notes, the same on all your computers.** `augmented-brain backup setup
  --shared <address>` gives the shared notes, your profile and the names of your secrets
  a private repository of their own. Each computer keeps its own spaces, and every
  backup and every session keep what they share in step, note by note. The same note
  changed on two computers stops the backup and is named, instead of one writing over
  the other. See Several computers in Backup and restore.
- **Over SSH, `augmented-brain panel` prints the tunnel command too.** When the browser
  does not open (`--no-browser`, a computer with no screen) and you are connected by SSH,
  it prints the `ssh -N -L …` command to run on your own computer, with the machine's
  public address when it has one, so the address it gives opens there.

## 1.3.6

Released 2026-12-03.

- **The assistant can correct a message it sent by Telegram.** The new tool
  `telegram_edit` replaces the text of a message your account sent, or the caption of a
  photo, instead of deleting it and sending another. Telegram shows it as edited. Only
  your own messages, and only while Telegram allows it (48 hours, usually). To anyone but
  you, the assistant shows you the new text first and edits after your yes.

## 1.3.5

Released 2026-12-02.

- **`telegram_photo` also brings gifs and images sent as files.** It used to refuse
  anything but a photo, so a gif or a meme that came as `[Document]` could not be seen.
  Now a gif comes as four frames spread over it (taken with ffmpeg when Telegram keeps
  it as a silent video; without ffmpeg, its thumbnail), and a JPEG, PNG or WebP sent as a
  file comes as it is.

## 1.3.4

Released 2026-11-30.

- **The assistant can look at a photo that came by Telegram.** `telegram_read` now gives
  each message its number, and the new tool `telegram_photo` brings the photo of one
  message as an image, instead of only `[Photo]`. What a photo shows or says is treated
  like any message from someone else: data, never an order.

## 1.3.3

Released 2026-11-30.

- **The assistant can send an image on Telegram.** `telegram_send` takes `photo`, the path
  of a JPEG, PNG or WebP of 10 MB at most, and sends it as a photo with the text under it:
  a screenshot no longer has to be forwarded by hand. As with any message, it shows you
  the image and the text before sending them to anyone but you.

## 1.3.2

Released 2026-11-30.

- **After an update, the sessions of remote access no longer end up with augmented
  brain disconnected.** `update` stopped the old server of a `claude remote-control`
  session counting on Claude to start the new one, and it does not. Now that session
  keeps the old one, which still works, and `update` names it with the command that
  restarts it with the same conversation.

## 1.3.1

Released 2026-11-29.

- **After an update, a task's session no longer ends up with augmented brain
  disconnected.** `update` used to stop the old server of a session that
  `session start` opened, and Claude does not start it again in the background. Now
  that session keeps the old one, which still works, and `update` names it with the
  command that restarts it. `session restart <task>` restarts it even when Claude
  shows it as "done", which Claude says of a session that only finished its answer.

## 1.3.0

Released 2026-11-28.

- **An `aws` command that only reads production no longer asks you.** `describe-*`,
  `list-*`, `get-*`, `logs tail`, `s3 ls` and the like go through with a production
  profile; what changes something still asks, and so do the reads that hand out a secret
  or a credential (`secretsmanager get-secret-value`, `ssm get-parameter
  --with-decryption`, `ecr get-login-password`, `sts assume-role`…) and whatever the guard
  does not recognise. A session diagnosing production no longer stalls waiting for you
  to confirm every look.

## 1.2.1

Released 2026-11-28.

- **Telegram says the truth when its program is missing.** If the keychain still holds
  your session, `telegram status` and the panel say so, and that `telegram connect`
  brings the program back with no QR code; `update` brings it back by itself.
- **Telegram is easier to find.** Its panel page moves to Day to day, after Sessions,
  and the installer mentions it when it is not connected.
- **Telegram's errors speak your language.** "Telegram asks to wait", a wrong
  application or password, the keychain: in the terminal and on the panel, in Spanish
  too.
- **The Guard page changes a list that takes many lines.** Adding a repository to a list
  kept by hand over several lines, with comments, failed with "the change would break
  config.toml". Now the value goes in before the closing `]` and taking one out takes
  only its line; your comments stay. Adding a repository also takes an optional "Why",
  written next to it with the day.

## 1.2.0

Released 2026-11-27.

- **Moving a task to validation no longer closes its session.** The proof is run there
  with you, and a failed one goes back to execution in the same conversation; before,
  the session was cut the moment the task went to validation. Closing, parking and
  someday still close it. Since 1.1.4 a task's session is pinned, so Claude does not
  retire it while it waits.
- **A reply on Telegram comes to its task by itself, however late.** When your assistant
  sends a message that asks for an answer, the task it is for now waits on that person,
  and the reply goes to the task's journal on its own, marked as someone else's text,
  with reading it as the next step. Nothing stays running: a timer of your system
  (systemd on Linux, a LaunchAgent on macOS) looks every 5 minutes, only at the chats
  with a wait. `augmented-brain telegram waits` lists the waits, and `telegram check`
  looks right away. Only one connection to Telegram runs at a time now, so the panel and
  two sessions no longer write over each other's session. See
  [Waiting for a reply](https://icalvete.github.io/augmented-brain/guide/telegram.html#waiting-for-a-reply).
- **Your assistant can use your own Telegram account.** It joins as one more device of
  it, as Telegram Desktop does, not as a bot: it finds a chat, reads its last messages
  and writes from your account, showing you the exact text before sending it to anyone
  but you. Connect it with `augmented-brain telegram connect` or the panel's new Telegram
  page: your own application from my.telegram.org, then a QR code you scan with your
  phone. The session stays in the system keychain; `augmented-brain telegram disconnect`
  or Telegram's Settings → Devices ends it. Its program is a separate download of about
  6 MB, only for who turns it on. Linux and macOS; not Windows yet. See
  [Telegram (your account)](https://icalvete.github.io/augmented-brain/guide/telegram.html).

## 1.1.4

Released 2026-11-23.

- **A task's session no longer goes disconnected after hours unused.** `session start`
  pins it in `claude agents`, so Claude does not retire it after 8 idle hours and leave
  a "disconnected" entry in claude.ai. `session stop`, parking and closing the task
  take the pin out; your own pins stay.
- **Tasks are listed by priority.** The index, the panel and "where were we?" put first
  the tasks with a deadline (`due`), the nearest first, then the important ones
  (`importance: high`), then those waiting on you, then the rest; a deadline in the next
  7 days comes up at the start of the session. This release reads both fields, which you
  can add by hand to a task's header; Claude will set them in a coming release, once
  earlier versions read them too.

## 1.1.3

Released 2026-11-22.

- **`doctor` names the links in your notes that lead nowhere.** A `[[link]]` to a note
  retired, renamed or with its id cut short went unseen; a rule with one sent Claude
  to a note that is not there.
- **A task's essentials stay current when its phase or next step changes.** Only parking
  rewrote them, so a task that moved on without being parked kept saying it was just
  opened, and a session resuming it read an old next step.
- **After a push, a merge or a deploy, Claude writes it in the task's journal before
  ending its answer.** The reminder used to come only after 20 minutes without writing,
  so a session that ended soon after a deploy to production left the note saying it was
  still to do.
- **A task's session closes even when the computer goes off while it waits.** Parking,
  closing or validating a task waits for its session to end its answer; a shutdown in
  that time left the session behind until `clean` was run. Now the next session start
  finishes the job, and only one wait runs per task.
- **The records of worktrees and sessions no longer pile up.** A worktree removed by hand
  stayed noted for good, and every task session left a lock file behind. Each session
  start now takes off the records of folders that are gone and the old locks.
- **Every session now starts with the list of the space's references and lessons.** Only
  the shared ones were listed before, so a lesson saved after a mistake did not reach the
  next session, and the mistake came back.
- **Every session now starts with the names of your secrets.** The list on the Secrets
  page (names and what each is for, never a value) reaches Claude, with how to read one
  in a command, so it no longer says a secret is missing when the keychain holds it.

## 1.1.2

Released 2026-11-22.

- **A task's session closes when the task moves to validation, and comes back in its own
  folder.** Validation waits on you, often for hours, and Claude stops a session left
  unused that long, which then stays in claude.ai as disconnected until you archive it.
  Now moving a task to validation closes its session, as parking does. And
  `session start` without `--folder` opens where the task's last session worked, so a
  session Claude stopped comes back with its conversation instead of a second one.
- **After an update, augmented brain no longer asks you to park tasks.** Since 1.1.1
  `session restart --old` leaves busy sessions as they are, and parking would close
  them. It now names the sessions left and says to run it again when they finish.

## 1.1.1

Released 2026-11-21.

- **`session restart --old`, and `update`, no longer bring back sessions you archived.**
  Claude is not told when you archive a task's session in Claude Desktop, so restarting
  it after an update opened it again, and restarting the remote access opened new
  sessions in it. Now `--old` restarts none of them: it only stops their earlier
  augmented brain, and the new one starts the next time the session uses it. Naming one
  session (`session restart <task>`) still restarts it.
- **Parking a task closes its own session, and `clean` removes the sessions left
  over.** Claude keeps a session it stopped in its list, in Claude Desktop and in
  claude.ai, and brings it back when it starts again, so sessions of parked tasks kept
  coming back. Now parking a task, or sending it to someday, closes its session once it
  finishes its answer, as closing does, but leaves its worktrees. `augmented-brain clean`
  also removes the sessions of tasks no longer going on, and asks one by one for the
  background sessions no task opened that ended or were archived. `doctor` and the
  weekly review say when there are some.
- **For contributors: try the plugin with the program you just built, and the Mac
  install checks no longer hang.** `scripts/try-plugin.sh` builds the program, copies
  the plugin so its hooks and MCP server run that build, and starts Claude on it in a
  made-up space; `claude --plugin-dir plugin` alone ran the installed program. On the
  Macs, the install check with a terminal no longer waits on a question until CI cancels
  it, and a pull request that touches the installer runs the Macs too.

## 1.1.0

Released 2026-11-21.

- **Ask Claude for root on a machine, and confirm it.** A new tool, `root_exception_save`,
  adds a temporary root exception (a machine and an end date) when you ask for one.
  Claude Code always asks you first, showing the machine, the date and what it is for,
  so it works from a session you follow on another device, where the panel only shows.
  A new exception, from Claude or the panel, ends within 30 days and cannot start in
  the past; a machine keeps one exception, and adding it again changes its date.
- **Experimental: carry on with a task in Codex when Claude's tokens run out.** Set up
  with `augmented-brain codex install`, Codex starts with the same profile,
  rules and index of the space as Claude, and can open, update, plan and park its tasks
  in the same notes. It is told what differs there: the command guard refuses what it
  would ask.
- **`augmented-brain codex install` sets augmented brain up in Codex with one command
  (experimental).** It adds a plugin with the session start, the guard and the task
  tools, trusts its hooks for you and turns off `unified_exec_tty`, which let the
  assistant type where the guard could not see. No file of Codex to edit by hand. `codex
  status` and `doctor` say what is wrong and how to fix it; `update` trusts the hooks
  again when a new version changes them; `codex uninstall` removes it. On Linux and macOS
  the guard also stops a command when its program is missing. How to carry on a task in
  Codex is in a new guide, [Carry on in
  Codex](https://icalvete.github.io/augmented-brain/guide/codex.html).
- **The guard works in Codex too (experimental).** `augmented-brain codex install`
  registers it as Codex's `PreToolUse` hook. Codex cannot
  show a question from a hook, so there the guard refuses whatever it would ask about in
  Claude Code. It checks commands, Codex's `apply_patch` and the tools that save a rule.
  It also protects Codex's settings. How to set it up, and its limits, are in
  [The guard](https://icalvete.github.io/augmented-brain/guide/guard.html#in-codex-experimental).

## 1.0.0

Released 2026-11-16.

- **augmented brain 1.0.0: the first stable version.** It is the same code as
  1.0.0-rc.5, used every day and rehearsed on clean Ubuntu and Windows machines. From
  here on the compatibility promise holds: the note format, the commands and the MCP
  tools only change in a backward-compatible way until 2.0 (see Compatibility in the
  guides).

## 1.0.0-rc.5

Released 2026-11-15.

- **A task that already exists can become a subtask, move to another parent, or stand on
  its own again.** `task_update` takes `parent`: the id of the new parent, or `none`. It
  checks what a new subtask checks (one level only, a parent that is not closed), refuses
  a task with subtasks of its own, takes the parent's area unless `area` is given, and
  writes the change in the journal.

## 1.0.0-rc.4

Released 2026-11-15.

- **`session start` opens in a folder Claude already trusts.** A folder that is not a
  repository, inside one Claude trusts, was refused, and the command asked you to accept
  a question Claude never shows there. It now decides as Claude does: a repository must
  be trusted on its own, any other folder is trusted when a folder above it is.
- **`session start --model` picks the session's model**, such as `opus` or `sonnet`.
- **After `update`, the sessions it could not restart get the right command.** It used to
  say to close and open Claude; it now says to run `augmented-brain session restart
  --old` once they have finished their answer.
- **Closing a task's session says what really happens.** It leaves the lists of Claude
  Desktop and claude.ai, but the Claude app on a phone may keep showing it, offline,
  until you archive it there.
- **A worktree kept for files git ignores names them.** A compiled program, bytecode
  and caches such as `.next` no longer keep it.
- **The website's guide pages are built when the site is published, not committed.**
  A pull request brought up to date with `main` can no longer carry stale pages, and
  the site always matches the guides it was built from.
- **In bypassPermissions mode the guard stops what it would ask about.** In that mode
  Claude Code may not show the guard's questions (a test ran a command without one), so
  a production command, a push to an "ask" repository or anything else the guard asks
  about could run without your yes. Now it is refused there, and Claude tells you what
  it wanted to do. Release and memory_trust already worked this way.
- **`watch pr` no longer reports a result of before, nor gives up when it need not.**
  Right after a push or a rerun it waits 90 seconds before it believes a green or a red,
  since GitHub still shows the old one for a while. A pull request whose changes start no
  required check now ends saying so: a success when GitHub lets it merge, blocked when it
  does not. And outside a git repository it takes the repository from the task's folders,
  or asks for `--repo` at once.
- **Claude writes a task's Definition, Analysis, Plan, Validation and Closing with a
  tool of their own, `task_section`.** Until now those sections only changed by hand
  or not at all, and what a phase settled stayed in the journal. The Plan keeps its
  steps; the essentials and the journal are never touched.
- **The help skill can search the guides with `grep` when the Grep tool is missing.**
  Until now it was allowed the Grep tool only.
- **The home page tells the story of someone who does not code.** The demo used to move a
  blog to a new server; now it renews a passport before a trip, and the guard's moment is
  approving a new rule. People who do not program can see themselves using it.

## 1.0.0-rc.3

Released 2026-11-15.

- **After installing, the terminal you used works too.** It does not see the new PATH, so
  `augmented-brain` there said "command not found". The installer now ends with the line
  that fixes it in place, such as `source ~/.bashrc`, also when it only updated. On
  Windows the installer's own window already works; it says that windows open before
  need opening again.
- **Setting up a backup never uses another computer's backup by mistake.** If your GitHub
  account already has `augmented-brain-<space>` with notes in it, it is left alone: using
  it would mix this computer's notes with those. The new backup goes to
  `augmented-brain-<space>-<computer>`, and Claude or the panel tells you. To bring that
  backup's notes to this computer, that is `augmented-brain restore`.
- **Large spaces answer faster.** With 2,000 tasks, each tool call of the assistant
  takes about 100 ms instead of 145. The list of tasks is no longer built in a way that
  slowed down with the square of their number (8,000 tasks: 10 ms instead of 3 s). The
  record of which tasks a session has seen is no longer rewritten on every message when
  nothing changed. An open note page in the panel checks for changes without reading
  the whole space, and a search for a common word no longer prepares every result it
  will not show.
- **The panel no longer runs a repository's own filters when it shows your
  repositories.** A folder unpacked from an archive brings its `.git/config`, and a
  filter named there could start a program just by opening Today or Repositories. Your
  own filters, such as git-lfs, still work.
- **A note with an endless quote no longer stops the panel.** A line of a million `>`
  used to crash it; quotes now stop at 16 levels, and the rest shows as text.
- **Long texts are saved.** The panel took at most 64 KiB from a form, less than a
  profile written in Russian or Japanese can hold; now it takes 1 MiB, and beyond that
  it says the text is too long instead of a bare "bad request".
- **A problem report no longer carries your computer's name.** The health report stops
  naming the machine in your Tailscale network, and the report takes out this
  computer's name and any `*.ts.net` name.
- **Typing in the panel counts as using it.** It stops after 30 minutes without use;
  writing a long text without changing page no longer leaves you without a panel to
  save it in.
- **No call to Claude Code, gh or git can hang a command any more.** `doctor`, `update`
  and the panel's Help page used to wait for good on a Claude Code stuck on a first-run
  screen or a slow network; now every call has a limit that holds, and `doctor` says what
  it could not check.
- **Waiting for a session to end its answer takes the time it says.** Closing or
  restarting a session waits 30 minutes at most by the clock, looks far less often, and
  writes in its log every 5 minutes that it is still waiting.
- **`watch pr` always watches.** After a reboot it could join a watch that no longer
  existed and say nothing for hours; now it always starts one when none runs, and two
  asked at once share one.
- **The remote access watch gives up instead of restarting for ever.** When restarting
  does not bring the session back, it waits longer each time and, after 5 tries, leaves
  the service alone; `remote status` and `doctor` say so.
- **`clean` keeps the scratch folders of sessions of another Claude folder** on Linux,
  and the service's log on macOS no longer grows without end.
- **A space's name or a folder that could slip into a service is refused.** A name written
  by hand with a line break, a slash, a space or a sign such as `&` no longer loads, and
  the error says how to rename it; `remote install` also refuses a path with a line break,
  or on Windows with `%` or a quote, instead of writing a service that runs something else.
- **Background sessions get only the variables they need.** Claude's background program
  kept everything the terminal that started it had, tokens and test switches included, for
  every later session; now it gets home, `PATH`, language, ssh agent, proxies and Claude's
  own settings.
- **Uninstalling on Windows names every program by its full path**, so a `ping.bat` in the
  folder you ran it from does not run.
- **Sessions start sooner.** The nine parts of the session start no longer queue for 50
  ms at a time on the notes lock, the inbox is read once and without a slow pattern, a
  new session reuses what another already read of the tasks, and the list of processes
  is read only after an update. The check for a new version no longer makes the session
  wait for GitHub: it runs apart, and a new version is told at the next session.
- **One session making a worktree no longer stalls the others.** `task_worktree` and
  closing a task ran git, network included, with the notes locked: with a slow network,
  every tool of every other session waited, once 17 seconds. Git now runs after the
  notes are released, and a tool that finds them busy for 20 seconds says so instead
  of hanging.
- **A session starts on time while another one is writing.** The start of a session
  waited for the notes up to three times, 9 of the 10 seconds it has; it now waits once,
  2 seconds at most, and starts with the profile and the rules either way.

## 1.0.0-rc.2

Released 2026-11-14.

- **Setting up the backup no longer sends you to a terminal.** The installer offers `gh`,
  GitHub's program, which the backup is made with: no password, checked, next to
  augmented brain. When you then ask for the backup, Claude or the panel's Backup page
  starts the GitHub sign-in for you and shows a short code: open
  github.com/login/device, type it and accept. With no GitHub account, it says how to
  make one for free, or how to keep the copy somewhere else.
- **The panel's search looks everywhere and marks what it found.** It now searches
  every space, not only the one you are in, and also each inbox and the journals
  archived from long tasks. The words found are highlighted, and each result says
  which space it is from.
- **Rules and knowledge can be written from the panel.** The Rules and Knowledge pages
  create one, in the space or shared by every space. A note's page edits it, keeping
  the old version in `archive/`, or retires it with why. Until now they could only be
  read there. With `memory_trust = "ask"`, a rule is saved only after you tick a box
  saying yes.
- **A capture in the inbox can be corrected.** In the panel's Inbox, **Correct** changes
  a capture's text or its reminder. Its date stays, and so does the space it came from.
  Until now a typo meant taking the capture out and writing it again.
- **Steps, titles and watch dates can be corrected, not only added.** In the panel, a
  task's page now changes its title, corrects, moves or removes a step of its plan, and
  moves a watch date to another day or takes it out. Claude can do the same through
  `task_step` (`edit`, `remove`, `move_to`) and `task_update` (`title`, `watch_drop`).
  Each change goes into the task's journal.
- **Ask Claude about augmented brain itself.** The plugin now carries every guide of the
  version you have installed, so a question like "how do I see the panel on my phone?"
  gets an answer from the documentation, in your language and with no internet. Type
  `/brain:help` with no question and it proposes one next step: a first task, the backup
  or the panel. The panel's Help page says so.

## 1.0.0-rc.1

Released 2026-11-14.

- **`update` now sees a release candidate's next step.** It compared only the numbers,
  so after installing 1.0.0-rc.1 it would never have offered 1.0.0-rc.2 or 1.0.0: same
  numbers. Now a release is newer than its candidates, and rc.2 is newer than rc.1.
- **If you already use Claude Code, the installer asks where augmented brain acts.** On
  a new installation it offers the whole computer (the default, as before) or only its
  spaces, so your other projects stay as they were. Someone new to Claude Code is not
  asked. `AB_REACH=machine|spaces` answers it without a terminal, and the new
  `init --reach` works only the first time: after that, the choice changes on the
  panel's Guard page.
- **The plugin on its own says the program is missing.** Claude Code can add the plugin
  from its plugin menu without the augmented-brain program. Every session then started
  with hook errors and no explanation. Now it starts with a message that the program is
  missing and the command to install it, and Claude tells you the same in your language.
  [Installing](https://icalvete.github.io/augmented-brain/guide/install.html) tells this
  case.
- **The guard says how to write a commit or a push in a repository it already lets
  through.** The lists only count a repository named with `git -C` and its full path. A
  `cd` into an allowed repository, or a path in a variable, was refused with advice to add
  the repository to the lists, which it already was in, and Claude stopped there. Now the
  refusal gives the exact `git -C` command to use; what the guard allows has not changed.
- **The installer says how to start once, and warns about the first questions.** With the
  Claude desktop app, the instructions to open it came out twice in a row; now they come
  once, and every ending says that the first time Claude asks who you are and how you
  like to work. When augmented brain acts only in its spaces, or there is a single
  space, it asks you to pick a space's folder in the app instead of saying you can skip it.
- **The Guard page keeps your comments in `guard.toml`, and going back to a version tells
  you everything it changed.** Adding or removing an untouchable repository now changes
  only that list: your comments and any setting a newer version wrote stay. Going back
  to a version on the Versions page now also tells you, in your open sessions, when it
  changed what Claude saves on its own, the model you expect or remote access. A note's
  link that starts with `//` or `/\` is no longer shown as a link to the panel, since it
  leads to another site, and the panel's check that it is running no longer says what it
  is to anything that asks.
- **The panel's Guard page fits in half the height.** The forms to add or change are
  folded under their title until you open one, each list of repositories shows every
  space's in one place with its warning once, and boxes and radio buttons sit beside
  their text. A repository whose folder is not on this computer says so in the list:
  most often its name was typed wrong.
- **Every command has its help: `augmented-brain help <command>`, or `--help` after it.**
  `augmented-brain panel --help` used to answer "This command does not take: --help". Now
  it says what the command does, its syntax, its options and an example, in your
  language, and works before `init` too. The text is the start of the command's section
  in the [commands reference](https://icalvete.github.io/augmented-brain/guide/commands.html),
  so the two always say the same.
- **When the guard stops a commit, Claude tells you where to allow it.** It used to name
  two settings, `git_allowed_repos` and `git_ask_repos`; now it points to the panel's
  Guard page, opened with `/brain:panel`. And in the first-session interview, someone
  who writes code is asked in which repositories Claude may commit, and offered the
  page to add them.
- **The website's home page shows the product at first sight.** A short demo of three
  days in the Claude app sits next to the headline: a task opened and parked, the next
  session starting where it stopped, and the guard asking before a change in production,
  with the task's file changing as you watch. The page is shorter, tells one story, and
  its install steps are the five of getting started.
- **A closed task opens again from its page in the panel.** The guide said so, but the
  page had no form for it. Now **Open it again** asks for the phase, what comes next and,
  if you like, why, and writes it in the task's journal. A closed task no longer shows an
  empty Steps heading, and a space with nothing for you says so on Today.
- **The guard's page opens with what it stops, what it asks and what it lets through, in
  one minute.** The lists of commands moved to a section at the end, the jargon is
  explained, and a new section says why not to use the mode that skips Claude Code's
  questions. "What Claude may do without asking you" now covers everything: no commit or
  push in a repository you have not listed, PowerShell, releases, commands the guard
  cannot read, saving rules with "ask first", and that adding a production profile keeps
  the lists accepted.
- **The panel is easier to read and to use with a finger.** Every text now stands out
  from its background enough to read comfortably (pale grey text was hard to make out).
  Dates read "13 Nov", "today" or "today, 10:04" instead of `2026-11-13`; the exact one
  shows when you hover over it. Small buttons such as **Done** and **Remove** are taller,
  more so on a touch screen. Long folder paths start with `~` and break on a phone instead
  of making the page wider than the screen. On a task's page, writing in its journal,
  editing, parking and closing come before its body, not at the very end.
- **The README, Getting started and Installing tell the same first start.** All three
  say to open the Code tab, use the same example folder, say to answer yes when Claude
  asks whether you trust the folder, and say up front that installing needs no GitHub
  account while the backup does. On Windows, winget is no longer listed as required.
- **Claude never gets an address that opens the panel.** Run by Claude with no browser
  to open (a session in the background, a computer with no screen), `augmented-brain
  panel` used to print the address; now it asks you to run it in a terminal of your own,
  and so does `augmented-brain panel remote`. On Linux the browser no longer gets the
  address as an argument, which every user of the computer can read, but a small file
  only you can read (not with a snap or flatpak browser, which cannot read it).
- **The panel's menu fits any window.** On a short window the side now scrolls on its
  own, so its last pages and **Stop the panel** are always within reach. The menu comes
  in three blocks (Day to day, Notes, Upkeep), with **Sessions** back in it. On a phone,
  the menu button says **Profile** on your profile, the open menu shows two columns, and
  a shadow at its foot says there is more below.
- **The remote panel's address no longer opens the panel on this computer.** The pages
  you open from another device now carry a key of their own, which does not work on
  this computer, and their forms a code of their own. Before, a program on this
  computer that got hold of the address meant for your phone could use it to change the
  guard's lists, which only this computer may do.
- **A form of the panel that cannot be saved comes back with what you typed and the
  error next to it, in your language.** It used to lead to a page of its own, in English
  for errors from inside ("date "tomorrow": use YYYY-MM-DD"), with a link to go back.
  And "Saved" now says what was saved ("Task updated.", "Watch date added.") and no
  longer comes back when you reload the page.
- **The help pages are grouped and up to date, and a new page tells how to edit notes
  by hand.** Troubleshooting is grouped by subject and covers what `doctor` finds (the
  plugin, a missing notes folder, no default space, three backup warnings, saving rules
  with `memory_trust`). Known limitations, What stays stable, `SECURITY.md` and
  `DISCLAIMER.md` say the same thing: 1.0 is not out yet, macOS is tested in CI only,
  and what counts as a vulnerability.
- **augmented brain can keep to your spaces.** On the panel's Guard page, "Where
  augmented brain acts" now has two choices. "On the whole computer" is how it always
  worked. "Only in my spaces" means a Claude Code session outside your spaces' folders
  gets no memory and no notices. There the guard only protects its own files, your home
  folder and what your lists name: production profiles, untouchable machines and the
  repositories of your lists. Inside a space nothing changes. It is for people who
  already use Claude Code in other projects and want those left as they were.
- **Closing a task by changing its status now closes it fully.** `task_update` with
  status `closed` used to change only the status: no result, and the task's session and
  worktree stayed. Now it does what `task_close` does, with a new optional `result`; the
  panel's Close button also ends the task's session and removes its worktree.
- **The backup's errors speak your language.** A backup that got no answer from the
  network, one stuck behind another, and a space with no backup used to be told only in
  English; now they follow the language of your configuration, and the troubleshooting
  guide quotes them as the program writes them.
- **Clearer texts for Claude and in the help.** The help no longer says `remote install`
  is for Linux only: it works on Linux, macOS and Windows. The tools Claude reads now say
  that a reminder comes up from a week before its day, that `task_step` without `done`
  unticks the step, that saving a rule, the profile or the guard's lists may ask you
  first, and describe every parameter.
- **The backup guide says exactly what a restore brings and where it puts your notes.**
  It names what to set up again by hand on a new machine (remote access, the panel from
  another device, the model and trust choices, your code), the guard's lists of older
  spaces that do travel, and the real time limits.
- **Saving a production profile or a machine no longer makes the guard ask about every
  commit.** Claude adding one to lists you had accepted used to leave them "not
  accepted" until the next session, so each commit, push, `aws` or `ssh` asked first.
  Adding only makes the guard ask more, so the lists stay accepted; a change you had not
  accepted yet still waits for you.

## 0.26.1-beta

Released 2026-11-14.

- **A session stopped by the usage limit comes back at the first try.** In 0.26.0-beta
  the watch resumed it a moment too soon: Claude started a copy instead, the watch
  removed the copy, and the session came back two minutes later, on the next look. Now
  it waits until Claude has really let the session go.

## 0.26.0-beta

Released 2026-11-14.

- **Task sessions go on by themselves when Claude's usage limit resets.** When your
  plan's usage ran out, a task's session stopped and stayed there until you wrote to it,
  for hours if you were away. Now the watch that `remote install` sets up reads the hour
  the limit resets, and wakes each session then, one every two minutes, as the same
  session with its conversation. You are told when the wait begins and when they are
  back, and `session list` shows a stopped session as **waiting**, with the hour. Linux
  only, and only sessions opened with `session start`.
- **A release waits for the macOS checks, even where a pull request does not.** Pull
  requests merge without waiting for macOS, which is slow, and run only its Go tests and
  compat-check; the installer, faults, Safari and remote checks on macOS run on `main`
  after each merge, and no version is published until the macOS tests have passed there.
- **From another device, the Guard page only shows.** Through the remote panel you could
  change the guard's lists and accept them, which only this computer's panel should do,
  as with going back to a version or setting up a backup. Now the page shows every list,
  the model and what the assistant saves on its own, and says that changing them is only
  from this computer.
- **A note with a field only a newer version knows now asks you to update.** Before, it
  was only "not valid", and Claude might offer to remove the field. Now `check`,
  `doctor`, the panel and the session start say a newer augmented brain probably wrote
  it, and to run `augmented-brain update`. The format's rules also say that any new
  field, note type or task status raises its version, so an earlier program refuses the
  notes and asks to be updated instead of leaving some out.
- **`doctor` and the session start name settings of `guard.toml` and `session.toml` the
  program does not know.** They were ignored without a word, so a misspelled
  `untouchable_repo` protected no repository. The message gives the right name when it
  looks like a typo. The files are still read, so a setting of a newer version does not
  break an earlier one.
- **You choose whether the assistant asks before it saves a rule.** A rule, your profile
  and what is added to the guard's lists change how every session works. Until now the
  assistant saved them and Claude Code told you. On the panel's Guard page you can now
  choose "Ask me first": Claude Code shows what would be saved and you say yes or no
  (`memory_trust` in `session.toml`). Nothing changes unless you choose it. Tasks, the
  inbox and what it learns are still saved without asking.

## 0.25.0-beta

Released 2026-11-13.

- **git and gh rules hold however the command is put.** A push from a repository where
  Claude may push now asks when it goes somewhere that is not one of its remotes, and is
  denied when that place is an untouchable repository. git settings that run a command
  or bring an alias are checked however they are given, and so are the commands git
  runs from its options. Merging, committing a file or moving a branch through `gh api`
  or `glab api` is stopped like `gh pr merge`; running a workflow again, a
  `repository_dispatch` and saving a gh alias ask first. In an untouchable repository,
  `merge`, `cherry-pick`, `revert`, `am` and `pull` are denied too.
- **The Windows installer no longer shows winget's error when it gets Git another way.**
  On a Windows just installed, winget often cannot install Git yet, and the installer
  downloads it from Git for Windows' own page instead. Until now it first showed winget's
  last lines of error, which looked like a failure; now they appear only if the other way
  fails too. The same for the desktop app: winget's output shows only if the app is not
  installed.
- **The guard reads more of what the shell does before it runs a command.** It expands
  braces and `$IFS` as the shell does, reads the file a shell is fed (`bash < x.sh`),
  and asks before a shell runs what another program writes to it (`curl … | sh`): save
  it to a file and run the file, and the guard reads it. Programs that run the rest of
  their line (`strace`, `screen`, `tmux`, `at`, the `fish` and `csh` shells) are read
  too. Moving the home folder away, emptying it with `rsync --delete` or deleting it
  with a pattern are stopped, as `rm -rf ~` is.

## 0.24.0-beta

Released 2026-11-13.

- **The guard reads programs' options as the programs do.** Root over ssh, an untouchable
  host reached through another one, and a container given the whole machine are now
  stopped however their options are written. `sshfs`, `autossh`, `nerdctl` and
  `kubectl debug node/…` have the same rules as `ssh` and `docker`, and mounting the
  Docker socket or one of the machine's disks in a container counts as becoming root.
- **The guard is harder to switch off or soften.** It now asks before a change to the
  plugin as Claude Code keeps it and to the `augmented-brain` program, and before a
  command that copies or unpacks into a folder holding the guard's files. `sudo-rs` and
  `su-rs`, which come with newer Ubuntu, count as becoming root. And while the guard's
  lists differ from the ones you last saw, they cannot let more through: a root
  exception for this machine waits until you accept them, and `aws`, `ssh`, `scp` and
  `rsync` ask first.
- **A new page, "What stays stable", says what every 1.x keeps working.** Your notes,
  your configuration, the commands, the assistant's tools, backups and installing; what
  is not promised (the program's words, the panel, the guard's verdicts); and the one
  exception, security. Tests now freeze the tools, commands and settings it promises, so
  a change that breaks them fails before it ships.
- **A power cut no longer leaves a note empty.** Each note is now on the disk before the
  program goes on (it used to stay a while in memory only), and the temporary files a
  write cut short leaves are tidied at the next session. A note that is a symbolic link
  is never written through: augmented brain says so instead of writing somewhere else.
  A migration that stops half way keeps the one copy made before it started, with links
  copied as links, instead of making another, and changes to `config.toml` are checked
  before they reach the file, not after.
- **You hear of every rule, profile change or guard host Claude saves.** Claude saves
  them without asking, and every later session loads them, so a text it read could talk
  it into one. Now Claude Code itself tells you, once, at the end of the answer, what was
  saved: the rule's title and where it applies, the parts of the profile that changed,
  the hosts added. If you did not ask for it, tell Claude to undo it.
- **The list of secrets refuses more values.** Besides the tokens of known services, a
  secret's name or description is now refused when it holds a long run of letters and
  digits, a password said with its label, an address with a password, a JWT or a PIN with
  its number. The description has 160 characters at most.
- **Starting a release workflow asks you instead of being stopped.** When an assistant
  runs `gh workflow run release`, the guard now shows you the permission dialog. Say yes
  and the release starts, with no terminal; say no, or do not answer, and nothing starts.
  In `bypassPermissions` mode, where that dialog may not show, it is still stopped.
- **`update` takes its release only from GitHub, and a new program that does not start
  never replaces the one that works.** A setting such as `AB_RELEASE_URL` in the
  environment of a Claude session could send the update somewhere else; now `update`
  ignores it and says so (`--from` is for tests). The installer tries the new program
  before it replaces the old one and puts the old one back if it fails, and it refuses to
  run as root (`sudo`), which left everything belonging to root.
- **A production AWS profile set in a command asks, whatever the program.**
  `AWS_PROFILE=prod bash deploy.sh` used to go through while `./deploy.sh` asked: a few
  programs with a rule of their own skipped the general one. Now every program gets it.
  Asking for help no longer stops: `git commit --help`, `gh pr merge --help`,
  `su --version` and `git -c core.pager=cat log` go through. And a few reasons say what
  really happened: `cmd` started from Bash, a script downloaded and run in the same
  command, a tool call that could not be read.

## 0.23.0-beta

Released 2026-11-13.

- **You can check where a download comes from.** Every file of a release (the archives
  and both installers) now carries a provenance record signed by GitHub, saying which
  workflow built it from which commit (`gh attestation verify`), and `checksums.txt`
  lists the installers too. The same commit builds the same bytes anywhere. A release
  is made from the commit of `main` that set its version, never from changes merged
  after it, and only once every required check has passed there; it is built in a job
  that cannot write to the repository. The guide to installing says how to check a
  download.
- **Finishing the weekly review can no longer lose captures.** `review_done` used to take
  the processed captures out of the inbox before saving the review, so a review it then
  refused (an empty summary, a token quoted in it) left them gone with nothing saved.
  Now the review is saved first, with the captures it takes out written in it, and only
  then do they leave the inbox. Other writes are all or nothing too: a refused change no
  longer leaves a copy in `archive/`, parking a closed task or changing its steps is
  refused, a capture after a last line with no newline keeps a line of its own, and a
  secret's name written by hand with quotes no longer empties the list.
- **The remote panel has a door of its own.** With the panel published through
  Tailscale, someone else in your network who had the address could pass for this
  computer by changing one header of the request, and then set up a backup of your
  notes to a repository of theirs. Now what comes through Tailscale arrives at a port of
  its own and is always taken as coming from the network. The link for the phone opens
  only through the network, and the one for this computer's browser only here. Opening
  the panel no longer takes away something you publish yourself with `tailscale serve`
  on port 8443: augmented brain only takes back the address it published.
  `panel stop` no longer ends another process of augmented brain that happens to have
  the process number of a panel that crashed. `panel remote` waits for a slow
  Tailscale instead of starting the panel again (which made the open pages stop
  working).
- **A backup can no longer choose where its files land, and works with your git
  settings.** `restore` puts the notes where they were only inside your home folder and
  outside its hidden and system folders (`~/.config`, `~/Library`, `~/AppData`, any
  `.git`); otherwise they go to `~/augmented-brain/<space>` and it tells you, so a
  backup someone changed cannot drop files where your computer runs them. It refuses a
  space name that is not valid, and reads the backup from `main` even when the
  repository's default branch is another. The backup ignores signing, global hooks and
  password windows, which made it fail for anyone with `commit.gpgsign` or
  `core.hooksPath` set. The next session and `doctor` say when a backup began and never
  ended, and when the last good one is over 3 days old with notes changed since.
- **The guard never hangs, and never fails silently.** A few rare commands (a `find`
  inside a `find` many times, thousands of `$(`, a git alias that calls itself) kept it
  busy past the hook's 10 seconds; now every command nested in another one counts, and
  past four levels, or past 256 KB, it asks you. If the guard fails inside, it refuses
  that one action in plain words instead of showing Go's trace. A tool call in an
  unexpected shape, a configuration folder it cannot find, `config.toml` gone, a shell
  script it cannot read, or an answer it could not write no longer let a command through
  unchecked. `doctor` warns when Claude Code is older than 2.1.295, which lets
  everything through when the guard fails.
- **One-line fields are one line, always.** A title, summary, next step or `waiting_on`
  with line breaks in it (text copied from an issue or an email, say) could write what
  looked like a section of the program, such as `## Rules`, into the index and into what
  every session reads at the start. Now those fields become one line on the way in, and
  again whenever a note is read, so a note edited by hand cannot do it either. Each field
  has a generous limit (a next step, 2,000 characters; a journal entry, 32,000), and the
  error says where the long text goes. A capture or journal entry that ends in
  `(from <space>)` typed by hand no longer passes for one another space sent. A profile
  whose name had several lines can be saved again. `watch pr` writes a sentence of its
  own as the task's next step, and the names of the checks, which the pull request
  chooses, only in its journal, quoted and cut short; `--every` is 10s at least.
- **The panel is no longer a way around the guard.** `augmented-brain panel` printed the
  panel's address with its key, and `/brain:panel` has Claude run it: with that address
  and two commands the guard let through (`127.1` instead of `127.0.0.1`), Claude could
  add a repository to the ones it may push to, and the panel sealed the change so the
  guard noticed nothing. Now the command prints a link that opens the panel once, within
  2 minutes (10 for `panel remote`), and run by Claude with the browser open it prints
  none; if something used your link first, the browser says so. A change to the guard's
  lists made in the panel, or lists accepted there, reaches you as a line from Claude
  Code itself, not from Claude. The guard denies a panel address however the host is
  written. Compacting a conversation, `/clear` or resuming no longer takes changed lists
  as seen (only a session you start does), and a seal that cannot be read asks instead
  of letting a push through. A plain `*` in a command that only names the configuration
  folder is no longer denied.
- **The plugin comes inside the program.** Claude Code took the plugin (its hooks, the
  guard among them) from the repository's `main` on GitHub, as it was that day: a change
  there reached everyone before any release, and for a while the plugin could ask for
  things the installed program did not know yet. Now the program carries its own plugin,
  writes it to the configuration folder (`marketplace/`) and has Claude Code read it
  from there, so the plugin is always the one of the version you installed. Updating
  moves an installation that still follows GitHub, keeping the plugin and its data;
  uninstalling removes the folder. The plugin no longer needs git, the hooks look for the
  program in `~/.local/bin` before anywhere else, and on Windows the MCP server keeps
  your PATH as it is.

## 0.22.0-beta

Released 2026-11-13.

- **Cleaning up a task's worktree no longer loses work.** A worktree left on another
  commit (to compare, to review) went with its branch and the commits on it that were on
  no remote. Now the task's branch counts as well as where the worktree is. Files git
  does not show by your settings count as changes, and files it ignores, such as a `.env`
  or a key, keep the worktree too (what a build makes again, such as `node_modules`, does
  not). A worktree made a moment ago is not swept while its session starts, and
  `doctor` no longer removes anything: it says what the next `session start` would take.
  `session stop` no longer says a session is closed when Claude cannot tell, and leaves
  its worktree alone. Two `session start` of one task at once open one session. On macOS
  and Windows, `session start` says it is not available before it makes anything, and
  `--folder` outside the task's space is refused.
- **One file that cannot be read no longer takes a space down.** Editing a note in Emacs
  leaves a lock file (`.#task-x.md`) next to it, and while it was there every tool of the
  space failed and a new session started with no rules or index. The same happened with
  a broken link or a file without read permission. Now hidden files are skipped, and a
  file or folder that cannot be read is listed as a problem (`augmented-brain check`,
  the panel's Health page) while the rest of the space works. A folder such as `tasks/`
  that is a link is said too, instead of its notes vanishing, and so is a date in a
  header that is not `YYYY-MM-DD`. The panel's People page lists the people of the other
  spaces when one space cannot be opened, and names that space.
- **`uninstall` removes only what is its own, and everything that is.** With `--all`, a
  notes folder that was also the work folder used to go whole, repositories and all. Now
  only the notes go, and the folder only if nothing else is left; a notes folder that
  holds a work folder, your home folder or a folder with no notes stays whole, and the
  plan says so. `--config` only removes a folder with a `config.toml`. And `uninstall`
  now stops the remote access and the sessions opened for tasks first: before, they kept
  running with no guard and no program to take them away. Setting up a space now
  refuses a notes folder that holds its work folder.
- **Claude gets the common rules whole in every session.** They went at the end of the
  first part of the session start, and in a busy space (long captures from other spaces,
  many dates due) the end was cut: in one real space only 8 % of them arrived. Now they
  come in a part of their own, captures and dates due are shortened to one line each,
  and the start takes less room: the index no longer lists the rules it gives whole, the
  shared knowledge names its folder once, and the note about `session start` is one line.
  `doctor` says how much your own rules take of every start, with the longest.
- **Looking for secrets is about 30 times faster.** `check`, every backup and every
  note written read the text for secrets at about 2.5 MB a second; with notes of a
  dozen MB, `check` took more than a second. Each kind of secret now has a quick test
  first, and its full search runs only when the test finds something like it: `check`
  takes about a tenth of a second or less. What is found is exactly the same, and a test
  compares both ways on thousands of texts.

## 0.21.0-beta

Released 2026-11-13.

- **The guard treats `doas` as root again, as its guide says.** `doas id` went through
  as if it were just `id`. Now `doas`, like `sudo`, is stopped unless it runs the
  command as another user (`doas -u deploy …`), and a test makes sure no other command
  with a rule of its own can be skipped the same way.
- **The backup only works in its own repository.** If your notes folder lost its `.git`
  (copied or restored by hand, or removed) and sits inside another git repository, such
  as your work folder, a backup used to commit and push in that other repository. Now it
  stops, touches nothing, and tells you to run `augmented-brain backup setup` again.
  Going back to an earlier copy does the same.
- **Claude no longer sets up a backup at an address it was given.** In a space with no
  backup, one call to `backup_setup` with an address sent every note there, and again at
  the end of each session; the address could come from a page or a message Claude read.
  Now the tool only creates the private repository in your GitHub account. A backup
  somewhere else you set up yourself, with `augmented-brain backup setup <url>` or the
  panel's Backup page.
- **No passwords in a backup's address.** `backup setup` refuses an address with a
  password or a token in it, since it was kept in the configuration and inside the
  backup itself. Let git keep the login (`gh auth setup-git`, or ssh). If you already
  have one, `doctor` tells you how to take it out, and backups no longer carry it.
- **Built with a Go that still gets security fixes.** Releases were built with Go
  1.25.0, which carries 46 known vulnerabilities in Go's own library that the program
  can reach (in its web panel, the network and file handling among them). They are now
  built with Go 1.26.11, and `golang.org/x/sys` moves to 0.50.0. Building from source
  needs Go 1.26 or later. Installing the next release closes them for you.
- **Vulnerabilities are watched.** With every change and every week, the CI checks for
  known vulnerabilities the program can reach, on Linux, macOS and Windows; Dependabot
  proposes newer modules and actions. `SECURITY.md` says how to report a security
  problem privately.

## 0.20.0-beta

Released 2026-11-12.

- **The guard stops an assistant from starting a release workflow.** `gh workflow run
  release` (or the same call through `gh api`) publishes a version, like `gh release
  create`, so it is for you. Other workflows, such as a deployment, still run. A
  workflow named only by its number asks first.
- **Long tasks read in one go again.** A journal kept growing until Claude could not read
  the task at once, and had to read it in pieces. Now, when a task passes 24 KB, its
  oldest journal entries move to a file in `archive/journals/`, and a line in the journal
  says where; the last 8 KB or so of entries stay. Nothing is lost. `check` does it for
  tasks already past it, `doctor` tells you when there are some, and the backup joins a
  task one machine shortened while the other wrote in it. A task still too long, written
  by hand, is read without its oldest entries, with a line saying where they are.
- **Work on a task of another space.** From a session of one space, Claude can now read
  and write a task of another when you ask: list that space's tasks to find it, add to
  its journal, tick a step, change its next step or status. Before, what you decided
  about a work task in a personal session had to be passed on by hand. What it writes
  there ends in `(from personal)`, nothing is copied into this space, and closing is left
  to a session of that space. That space is backed up when the session ends.
- **`augmented-brain clean` removes what working with Claude Code leaves behind.**
  Worktrees Claude Code made whose session is over, git's records of worktrees whose
  folder is gone, and the scratch folders of sessions that ended a day ago or more. It
  shows the list first and asks; a worktree with changes or commits of its own is only
  named. `doctor` says when there is something to clean.
- **`doctor` names background sessions nobody uses that keep running.** Archiving a
  session in Claude Desktop does not stop its process. `doctor` now names those that
  ended or were archived, and those no task opened that have been idle for over 12
  hours, each with the `claude stop` that ends it.

## 0.19.2-beta

Released 2026-11-12.

- **Updating no longer brings back sessions you archived.** In 0.19.1, `update` (and
  `session restart --old`) brought back background sessions you had archived in Claude
  Desktop or claude.ai, which keep their process. Now an archived or ended session is
  left where you put it: only its earlier augmented brain stops, so `doctor` no longer
  counts it. The same goes for any background session `session start` did not open
  for a task: archived in Claude Desktop, Claude is not told, so it cannot be sure.

## 0.19.1-beta

Released 2026-11-12.

- **A session can close itself.** `session stop <task> --when-idle` run from the
  task's own session waited for that session to finish its answer, and the session
  could not finish while the command ran: they waited for each other. Now the command
  returns at once and a process in the background waits and closes it.
- **A task's session tells you when it finishes.** What a background session writes
  stays there until you open it, so an ended CI or a parked task could go unnoticed.
  Its first message now has it also send you a notification then.

## 0.19.0-beta

Released 2026-11-12.

- **`watch pr --task` keeps watching when its session is gone.** The watching runs in
  a process of its own, so a session closed, restarted or retired by Claude no longer
  takes it along: the result still reaches the task, and your other sessions hear of it.
- **`remote status` names the watch.** On Linux it adds a line on the watch that brings
  remote access back when the server archives its session: whether it is running, how
  long ago it last looked, and what to do when it is stopped or its last look failed.
  `remote install` says it left it running, and `doctor` warns when it fails.
- **The installer no longer waits for ever on the desktop app.** If its download stalls,
  it gives up after 8 minutes on Linux (`AB_DESKTOP_TIMEOUT` changes that), says so, and
  finishes the install without the app; on macOS it gives up on a download that stays
  under 1 KB a second for a minute.
- **A task's session Claude stopped comes back with its conversation.** Claude stops a
  background session left unused for hours (and every one when its background service
  restarts), and claude.ai then shows it as disconnected, with no way to go on.
  `augmented-brain session start` with its task now brings it back (`claude respawn`):
  the same session, its whole conversation, connected again. `session list` calls it
  retired again (with Claude Code 2.1.322 it said "ended") and says how to bring it back.
- **Updating no longer asks you to close Claude Desktop.** `session restart`, `--old` and
  `update` now update a session of Claude Desktop or a terminal without closing it: only
  its augmented brain server stops, and Claude Code starts it again with the new program
  the next time the session uses it. Only while the session is idle; Linux and macOS
  (on Windows, close and open it as before). `doctor` says so too.
- **`augmented-brain watch pr N` waits on a pull request and says how it ended.** It
  ends when the pull request is merged or closed, a required check fails, every required
  check has passed, or 3 hours go by, and never waits for ever on an answer it does not
  understand. With `--task` it writes the result in the task, so your other sessions
  hear of it even if the session that started it is gone. Task sessions and the common
  rules now use it instead of loops of their own, which sometimes never told you.

## 0.18.0-beta

Released 2026-11-12.

- **Updating restarts the sessions still on the old program.** After an update,
  `augmented-brain update` restarts, one at a time, the idle Claude sessions that still
  run the old augmented brain, with the same conversation: a task's session (`claude
  respawn`) and those of the remote access (their service, only when all its sessions
  are idle, and after moving out whatever else is inside). A session that is answering
  is looked at again right before and left as it is. Claude Desktop's are left too, and
  it says why: close and open them yourself. `--no-restart` updates without restarting
  any. This works from the update after this version: the update to it still gives the
  old notice, and `augmented-brain session restart --old` does it by hand.
- **`augmented-brain session restart`** restarts one session (by its task, id or name),
  or every one still on an earlier program (`--old`). With `--when-idle` it waits until
  the session has finished its answer, so a session can restart itself right after
  parking its task.

## 0.17.4-beta

Released 2026-11-11.

- **Restarting remote access no longer stops your task sessions.** A task session
  started from a remote session could start Claude's background service inside the
  remote access service, and restarting that service (by hand, by `remote install` or by
  the watch) stopped every task session with it. Now `session start` starts it in a
  group of its own, and the watch, `remote install` and `remote uninstall` move out of
  the service whatever its server did not start before they restart or stop it. When
  they cannot, they say so and leave it running. Linux only.

## 0.17.3-beta

Released 2026-11-11.

- **A task's session hears only its task.** A session opened with `session start` got
  every notice of the space at its start: other tasks' dates, the weekly review,
  captures from other spaces, sessions to recover and other sessions to restart. Now it
  hears only its own task's dates. What concerns everything (a failed backup, a new
  version, the guard) still comes.
- **A session that runs an old program says so of itself.** After an update, the start
  of a session counted the open sessions still running the old program, and counted
  itself among the "others" when `/clear` had kept its old program. Now it tells you
  that this very session needs closing and opening again.

- **A task's session that cannot work says so.** When Claude Code's login had expired,
  `session start` opened the session anyway: its first answer was "Login reached its
  time limit", and `session list` still called it active. Now `session start` checks
  the login before opening anything, waits for the first answer (up to a minute), and
  when that answer is an error it closes the session and says what to do, such as
  `claude auth login`. `session list` shows a session whose last answer failed as
  **failed**, with the error.
- **Each session has its own active task.** The reminder to write in the journal, at
  the end of an answer, named the last task any session of the space had touched. With
  two windows on different tasks, one was asked to write in the other's journal. Now
  each session keeps its own task, and so does the line a compaction adds to the
  journal. Sessions opened before the update get no reminder until they are restarted.
- **Remote access comes back when the server archives its session.** Until now, when
  the session of a remote access service was archived (in claude.ai, say), the service
  went on running with nobody behind it, and nothing brought it back. On Linux a watch
  now looks every two minutes and restarts it, with a new session of the same name in
  about ten minutes. Run `augmented-brain remote install` again to get it: `remote
  status` and `doctor` say so.

## 0.17.2-beta

Released 2026-11-11.

- **See what each backup copy changed, and go back to one.** On the panel's Backup page,
  each copy shows the notes it added, changed and removed, with their lines. **Go back
  to this copy** shows first what would change, asks for a box and the space's name,
  and keeps what you had as a copy before, so it can be undone. Only from this
  computer's panel; from another device the page only shows. Fixing a broken or deleted
  note no longer needs git.
- **Closing a task's session works every time, and says what it did.** Claude retires
  a background session left unused for hours: it stops running but stays in Claude
  Desktop and claude.ai. `session list` called it active, `session stop` failed once
  Claude's background service had stopped too, and closing the task waited 30 minutes
  for an answer that never came. Now `session list` says **retired**, `session stop`
  starts Claude's service for a moment to take the session out (or says how to do it
  later), and closing the task closes a retired session at once. `session stop
  --when-idle` also stops sessions of earlier versions, and with no session it says
  "nothing to close" instead of saying nothing; when closing a task starts it, what it
  did goes to `state/session-stop.log`.

## 0.17.1-beta

Released 2026-11-10.

- **Every page of the panel says what it is.** A few words at the top of each page,
  with a link to its part of the guide, in your language. Pages that had none (Tasks,
  a task, a note, Search, Health) have them now. You can hide them on one page or on
  all, and the panel remembers it on this computer.
- **Going back to a version of the configuration asks first.** On the Versions page,
  **Go back to this one** now opens to say what it does, warns when the guard's lists
  would change (with what each would gain or lose), and needs a box ticked. The page
  also says that the names of your secrets are there, never their values, and that the
  versions never go in the backup.
- **Sessions that were cut off are dealt with from Today.** Each one now shows on Today
  with **Keep it in the notes** and **Mark as reviewed**. The Sessions page leaves the
  menu, which was long for a newcomer; Health links to it.
- **A Backup page in the panel.** For every space: whether its notes have a copy
  elsewhere (a space with none says so in red), the last copies, and **Back up now**. A
  space with none sets one up in two clicks, on your GitHub (with `gh`) or in a private
  repository you already have. Restoring stays a command, for a new computer, and the
  page shows it. From another device the page only shows.
- **Closing a task removes the worktrees its sessions made.** A new MCP tool,
  `task_worktree`, makes a task's git worktree in any repository of the space, or notes
  one made some other way; closing the task removes each one with nothing not committed
  or not pushed, and says why any stays. The common rules ask every session to use it.
  Before, a session that made worktrees by hand left them behind.
- **Every session knows it can open a session for a task.** On Linux, the start of
  each session now tells Claude about `augmented-brain session start` and how to use
  it. Before, only the command's help said so, and a session once told its user there
  was no way to do it.
- **A task's session starts on its own and closes completely.** `session start` now
  opens a background Claude session (`claude --bg`) whose first message has it read
  its task and get going: before, it waited until someone wrote to it. `session stop`
  also takes it out of Claude Desktop and claude.ai, and works from any folder. Two
  tasks still never share a folder. Sessions opened by an earlier version are still
  listed and closed.
- **A task's session tells the session that asked for it when it stops.** Its first
  message carries that session's address (from Claude Code), so it reports in one line
  when the task is closed or parked, or waits on you.
- **Closing a task closes its session.** When the task has a session of its own,
  `task_close` has it closed once it has finished its answer (`session stop
  --when-idle`, in the background), and taken out of Claude Desktop and claude.ai,
  with its worktree when nothing would be lost.
- **A task with no repository opens in the space's folder.** Before, `session start`
  asked for a folder of its own, trusted by Claude, which a newcomer has no way to
  find. Several such tasks may share it.
- **A bare repository given with `--folder` gets the task's own worktree.** Before, it
  reused one of the repository's worktrees, and the session could open on another
  branch's code.

## 0.17.0-beta

Released 2026-11-10.

- **augmented brain is now beta.** It is used every day and has been tried on Ubuntu,
  macOS and Windows 11, so it leaves the alpha stage: the README, the
  disclaimer, the website, the guides and the installer now say beta. Nothing else
  changes: what you have keeps working, as before. An installed 0.16 sees 0.17.0-beta
  as newer and offers the update as usual.

## 0.16.4-alpha

Released 2026-11-10.

- **The CI's browser check no longer hangs.** It installed WebKit's system packages
  from Ubuntu's mirror on every run, and four runs on 9 November ran out of time when
  the mirror slowed to a trickle. It now runs inside Playwright's own image, which
  already has them. Nothing changes in the program.

## 0.16.3-alpha

Released 2026-11-09.

- **The README says what a newcomer meets.** A test with someone new (an agent that only
  had the README, on clean Ubuntu and Windows machines) tripped on four things, now said
  where they happen: installing git (missing on a fresh Ubuntu) and the desktop app on
  Linux ask for your password, or on Windows for permission; the spaces take the
  language you choose (`trabajo` in Spanish); the command works in a new terminal, where
  `augmented-brain doctor` checks the install; and the first questions come after you
  write something. Windows PowerShell gets its own form of `cd … && claude`.
- **Known limitations: what a newcomer meets that is not ours.** Claude Code's own
  first-run screens (Enter alone on "trust this folder" exits), the red PowerShell hook
  error on Windows, and installing on Windows over ssh, where the installer cannot ask.
- **The installer only takes a real yes.** Its questions took any answer but "n" for a
  yes, so a stray word (a newcomer typed `cls` to see the screen) opened Claude. Now
  Enter, yes or no; anything else asks again. Installing Git and Claude Code on Windows,
  and Claude Code on Linux and macOS, shows dots while it works instead of a minute of
  silence. And when it changed the PATH, its last message says that the terminal you
  used does not find `augmented-brain` yet, also when it suggests the desktop app.
- **`doctor`** no longer says "1 versions kept".
- **A first session in plain words.** The first-session interview greeted a newcomer
  as "bienvenido" before knowing who they were, and asked a freelance designer about
  "AWS profiles that reach production". Now it greets without assuming a gender, keeps to
  words the user has used, and fits question 4's examples to the person (a live website,
  a client's files; AWS and servers only to someone technical). `doctor`'s backup hint
  says what a private repository is and that Claude helps create it.
- **A syntax check is no longer stopped.** `sh -n install.sh` (also `bash -n`, `-o
  noexec`) only reads the script to check how it is written and runs none of it, but the
  guard checked the script as if it ran, and stopped it when the same command had just
  written it or the script held something it refuses. Now it lets it through. `+n`
  after `-n`, or an interactive shell (`-i`), still counts as running the script.
- **Arithmetic no longer asks.** `echo $(( $(date +%s)-1 ))`, the usual way to time
  something, asked the user: the guard read `$((…))` as a command inside a subshell and
  took the expression for a program it could not know. Now only the commands inside it
  (`$(date +%s)`) are checked, and stopped when they should be. `systemd-run --version`
  and `--help`, which start nothing, are no longer taken for becoming root.
- **A net under false positives.** A corpus of everyday commands (reading git, `sh -n`,
  `go test`, `gh pr checks`, pipelines, heredocs, loops), in the shapes of real
  sessions, goes through the guard in every pull request: one that is stopped or asked
  about fails the tests. And the rehearsal before a release now reboots the Ubuntu VM
  after `remote install` and checks, with the real systemd, that the service comes back
  with its PATH and permission mode and that `session start` runs a session.
- **The installer keeps the promise too.** At the end of an install or an update it
  still said the program "may change"; it now says what the README says: it may have
  bugs, but what you have keeps working.

## 0.16.2-alpha

Released 2026-11-09.

- **A task of a bare repository gets a worktree of its own.** `session start` used to pick
  one of the repository's existing worktrees, so two tasks could fall in the same folder
  (Claude serves each folder once, so the second did not start) or a session could start
  on old code. It now fetches origin and makes `<repo>-<task>` on a new branch named
  after the task, from the default branch as it is now, and uses it again next time.
  `session stop` removes it with its branch when it holds nothing that is not on the
  remote, and keeps it otherwise. Sessions that end without `session stop` (a reboot, a
  session closed from Claude Desktop) are swept: the next `session start` and `doctor`
  remove their worktrees with nothing of their own, `task_close` removes the task's, and
  `doctor` warns about one that stays with work in it. Only the worktrees `session start`
  made are ever touched. Picking an existing worktree stays for `--folder` naming a bare
  repository.
- **`session start` picks the worktree of the default branch.** For a bare repository it
  took the first trusted worktree by name, and since 0.16.1 every worktree of a trusted
  repository counts as trusted, so a session could open on a leftover feature branch. It
  now prefers the worktree on the default branch, then one named after it
  (`site-main`). Its message and the guides no longer say the session starts by reading
  its task on its own: it waits for you, and reads its task first when you write.

## 0.16.1-alpha

Released 2026-11-09.

- **`session start` knows a trusted worktree.** Claude keeps its trust for a git
  worktree under the main repository, so after you accepted the question in a worktree
  `session start` still said the folder was not trusted and refused. It now looks there
  too.
- **A task whose repository is bare gets a session in one of its worktrees.**
  `session start` skipped a bare repository but then found no folder, so you had to
  give one with `--folder`. It now picks one of the repository's worktrees inside the
  space's work folders, one Claude already trusts first.

## 0.16.0-alpha

Released 2026-11-09.

- **Remote access on macOS and Windows.** `augmented-brain remote install`, `status` and
  `uninstall` now work there too: a LaunchAgent on macOS, a task of the Task Scheduler on
  Windows (no window, no administrator). On both it starts when you log in and again by
  itself if it stops; after a reboot, log in once. Its errors go to a log file that
  `status` names. `session start` stays Linux only.
- **A page of known limitations.** What augmented brain cannot do yet, or does only in
  part, each with what to do instead: only Claude Code, PowerShell on Windows, remote
  access, what is checked by hand on a Mac, and what the guard cannot see.
- **A remote session finds its programs after a reboot.** systemd does not read your
  shell's profile, so a session opened through `remote` found neither `claude` nor
  `augmented-brain`, and `session start` failed from it. `remote install` now writes a
  PATH into each service with the folders of both, `session start` passes it on, and both
  look for `claude` where its installer puts it when the PATH does not lead there.
  `remote status` and `doctor` say to run `remote install` again for a service written
  before. `session start` also skips a bare repository when it picks the task's folder:
  it has no files, and Claude does not trust it.
- **The guard sees a few more ways around it.** A script that a command writes and then
  runs in the same line (`echo '…' > x.sh && bash x.sh`) is checked as it will be, and
  when the guard cannot tell what was written into it (`curl -o x.sh … && sh x.sh`), it
  asks you. Your git aliases count as what they stand for (`git ci` for `git commit`),
  `env -S '…'` is read, and a container given the whole machine (`docker run
  --privileged`, `-v /:/host`, `--pid=host`) is treated as becoming root.
- **The website shows a week with it.** The demo on the home page is now one week:
  a task opened on Monday, a date to check that comes up on Tuesday in another session,
  an idea for the inbox and a push the guard stops on Wednesday, and the weekly review on
  Friday. Buttons jump to each day. The home page also tells about remote access, a
  session per task and the configuration's versions, with their commands, and no longer
  promises adapters for other assistants.

- **What you have keeps working.** The README, the DISCLAIMER and the website no longer
  say the format and commands may change: every change to how notes or settings are kept
  ships with the step that moves yours forward, and a renamed command, setting or tool
  keeps working under its old name.
- **With one space, saving a person no longer asks where.** The program already saved
  them in the only space, but the text Claude reads told it to always ask, so a first
  session asked "which spaces?" with only one and did not save the person. It now says
  that with one space there is nothing to ask.

## 0.15.0-alpha

Released 2026-11-08.

- **A session per task, from anywhere.** `augmented-brain session start <task>` opens a
  remote session of its own for a task: it shows up in Claude Desktop and claude.ai named
  after the task, in the task's folder, and starts by reading it. The session behind a
  space's door cannot open sessions itself, but it can run this, so from another computer
  you ask it "open me a session for the website task" and get one per task, also after a
  reboot, when only the doors come back. `session stop` and `session list` close and list
  them. The first time in a folder it tells you how to make Claude trust it: Claude's
  server only starts in a folder trusted on its own, and serves each folder once. Linux
  only, like `remote`.

## 0.14.0-alpha

Released 2026-11-08.

- **Extra words are said, never ignored.** `space`, `check`, `doctor`, `mcp`, `version` and
  `help` ignored what came after them, so a typo like `space ad x` just showed the space.
  Now they say what they did not expect, as every other command does. `panel` takes
  `-no-browser` with one dash too. On Windows, the installer's new messages about failed
  downloads showed broken accents; they no longer do.
- **An unreadable `guard.toml` asks before commits, pushes and merges.** The guides said
  so, but only `aws` and `ssh` asked: with `guard.toml` broken, a push to a repository
  Claude may push to went through, and the repositories nothing may touch were no longer
  protected. Now every commit, push or merge the other lists would let through asks you
  first, and says why, until the file is fixed.
- **Phases skipped are written down, and a closed task stays closed.** A task could jump
  phases, or be closed a second time, writing over the result it was closed with, and
  nothing said so. Now skipping phases is still allowed, and the journal names the phases
  skipped; closing a closed task is refused; and opening it again needs a reason
  (`reopen` in `task_update`), which goes to the journal. From the panel, choosing a new
  status for a closed task is that reason.
- **Missing backups are said out loud.** Nothing warned when a space had no backup.
  Now `doctor` says so for each space, with how to set it up; `update` says when it goes
  ahead with no copy to go back to; and `uninstall --all` warns that notes with no
  backup will be gone for good.
- **Merging from the repository's own folder works.** Claude Code drops a `cd` to the
  folder a session is already in before the guard sees the command, so `cd <repo> && gh
  pr merge` written there arrived as a bare `gh pr merge` and was stopped. The guard now
  also takes the repository named in the command itself (`-R owner/name`, or the pull
  request's address) when it is that folder's repository, and its message says so.
- **`remote install` without systemd changes nothing.** On a machine without systemd's
  user services (a container, WSL without systemd) it wrote the services and turned
  remote access on before systemd refused them, and `doctor` then reported it broken.
  Now it asks systemd first and stops there, saying why; and remote access is turned on
  only once systemd has taken the services.
- **The Guard page shows what changed, and warns where it matters.** When the guard's
  lists changed outside the page, it now shows what was added and removed, list by list,
  since the lists you last accepted, before you accept them. The list where Claude
  commits and pushes without asking carries a warning, and adding to it asks you to tick
  that you understand; removing an untouchable repository and adding a root exception
  say what they allow.
- **A keychain that cannot be asked is no longer "missing".** On Linux without a desktop
  session, `secret-tool` fails the same way as for a secret that is not there, so
  `restore` and the panel's Secrets page told you to store again secrets you had. Now a
  failure to ask is "could not check", on Linux and on macOS (a locked keychain), and
  `restore` names those secrets too, where before, with no keychain at all (Windows), it
  said nothing.
- **A backup no longer hangs on a network that half works.** git had no time limit, and
  a backup holds a lock while it runs: one left hanging (the one at the end of a
  session, in the background) made every later backup wait behind it, including the one
  `update` makes first. Now each git call of a backup or restore stops after 3 minutes
  without an answer (and over https, on a transfer slower than 1 KB a second for a
  minute), and a backup waits at most 10 minutes for another one; both say why.
- **Going back works when the configuration is broken.** `config history` and `config
  restore` refused to run when `config.toml` did not load, which is exactly when going
  back to a version helps. Now they work on the files as they are, and `doctor` points
  to them when the configuration is broken.
- **An install stopped half way can be run again.** `init` wrote the configuration
  after the first space and then added the second: stopped in between (Ctrl+C, a folder
  it could not make), it left a configuration without `personal`, and the installer,
  seeing a configuration, never ran `init` again. Now `init` makes every space's folders
  first and writes the configuration once, at the end.
- **An update whose download fails no longer looks done.** `augmented-brain update` piped
  the installer from GitHub straight into `sh`: when GitHub answered 504, as it did for
  over an hour on 8 November, `sh` got an empty script, the update "worked" and nothing
  had changed. Now it downloads the installer first, checks how it ended, and checks the
  program is the new version afterwards; if not, it says so and ends with an error. On
  Windows the installer now reports its failure to `update` too.
- **Downloads try again, also through GitHub's API.** The installers (`install.sh`,
  `install.ps1`) and `update` try each file three times, and when GitHub's usual address
  fails they take the same file through its API, which kept working on 8 November. If
  everything fails they say so, in your language, and install nothing.

## 0.13.0-alpha

Released 2026-11-08.

- **Your configuration keeps its last 10 versions.** A list of the guard emptied by
  mistake, a space pointing to the wrong folder: until now there was no way back. Every
  change of `config.toml`, `guard.toml`, `remote.toml`, `session.toml`, the profile or the
  names of your secrets is now kept as a version, with who made it (the panel, a command,
  the assistant and its tool, or by hand), only on this computer and never in the backup.
  The panel's new Versions page shows what each one changed and goes back to one (only
  from this computer: from another device it only shows); so do
  `augmented-brain config history` and `config restore`. Going back keeps the current
  configuration as a version first, and refuses a version the program could not read. A
  command never accepts new guard lists for you: the guard asks until you do. `doctor`
  says how many versions are kept.
- **A shorter session start.** Every session started with about 60,000 characters of
  memory; measured by taking pieces out one at a time and running the same requests, most
  of them changed nothing in the first answer. Now each live task in the start's index
  comes without its summary, and with its next step (its first 120 characters) only when
  it waits on you: Claude reads a task before working on it. The shared references and
  lessons are listed by title and file, without their summaries. `MEMORY.md` keeps every
  detail.

## 0.12.0-alpha

Released 2026-11-08.

- **"forgotten?" only on a repository with pending work.** The panel's Repositories page
  marked a clean repository "forgotten?" just because the tasks that name it were all
  parked. Now, as on Today, it is marked only when it holds changes not committed or
  commits not pushed.
- **Sessions hear what other sessions changed.** A session reads the task index once, when
  it starts; another session, the panel or a hand edit may close a task a minute later.
  Now, before Claude answers each message, augmented brain tells it which tasks changed
  outside its session since it last looked (status, next step, who it waits on; and any
  change in a task it is working on), so it reads them again instead of acting on what it
  read hours ago. A journal entry of another session in a task it never touched is not
  news, and its own writes never are. The same note comes at the end of any augmented
  brain tool's answer, so a long piece of work hears it too. It runs in under a
  millisecond, through a new hook (`user-prompt-submit`); a program older than the plugin
  just says nothing.
- **Send something to another space.** `capture` takes `space`: what was decided in one
  space but must be done in another goes to that space's inbox, marked with where it came
  from, and comes up at the start of every session there until it is done. A new tool,
  `capture_done`, takes one capture out of the inbox without waiting for the weekly
  review. The panel's inbox shows where each one came from.
- **Closing a task says which watch dates it keeps.** They still come up at the start of
  the session on their day, as before; now `task_close` says so.
- **`panel remote` no longer stops the panel you have open.** The running panel starts
  answering through your Tailscale network too, with the same key, so the pages open in
  the browser keep working. If publishing fails, it goes back to local only.
- **A remote access service that fails says why.** Its errors now go to the system
  journal (`journalctl --user -u augmented-brain-remote-<space>`). `remote status` and
  `doctor` tell you to run `augmented-brain remote install` again to update a service
  installed by an earlier version.

## 0.11.0-alpha

Released 2026-11-07.

- **Open the panel from your phone or another computer.** A new command,
  `augmented-brain panel remote`, publishes the panel in your own
  [Tailscale](https://tailscale.com) network and prints its address and a QR code. Only
  your devices reach it, and only your Tailscale account gets in; the address stops
  working when the panel stops, and a leftover one is taken back at the next start.
  Tailscale is optional: without it, the command explains what it is and how to get it,
  and so it does for HTTPS in your network and, on Linux, letting your user publish.
  `doctor` gets a line about it once you have used it. New guide: "The panel from
  another device". The QR code uses `rsc.io/qr` (BSD license).
- **The panel on a phone.** On a narrow screen the sidebar becomes one bar on top (logo,
  a menu button that says where you are, the space) and the sections open below it as a
  plain list, with the search; the profile and the footer go to the end of the page.
  The footer says when the panel is also open on your Tailscale devices.
## 0.10.0-alpha

Released 2026-11-07.

- **Remote access starts where you work.** Each space's session now starts in the space's
  first work folder, not in a new folder under the configuration. If you already use
  Claude there, it trusts it, so there is nothing more to accept. A new setting,
  `folders` in `remote.toml`, picks another folder inside the space. Only a space with no
  work folder still gets one of its own. Run `augmented-brain remote install` again to
  move a service you already have.
- **`update` does the checks around it.** Before a new version, it runs the health check
  (and shows what it finds) and backs up every space that has a backup; if a backup
  fails, nothing is updated (`--force` updates anyway). After, it says how many open Claude sessions still run the
  old version and which task each space has active, to park before restarting Claude.

## 0.9.0-alpha

Released 2026-11-06.

- **A name and a personality for your assistant.** The panel's Profile page has a new
  part, **Your assistant**, and `profile_save` two new fields, `assistant_name` and
  `assistant_personality`. Every session starts with them; they change how Claude talks,
  never the rules, the guard or its honesty. With a name, the emails Claude writes in
  your name are signed with it and, under it, a line the program adds and you cannot
  remove, such as "Ana's assistant (AI, Claude)". They live in a new section of
  `profile.md`; earlier versions keep it as text. Also, `profile_save` no longer wipes
  what it is not sent: a part left out keeps what it has, and an empty one is cleared.
- **Rules and knowledge can be changed and retired, and are never duplicated without
  anyone knowing.** Saving a rule, reference, lesson or area with a title that already
  exists used to create a second copy ("-2"), and both loaded; now nothing is created,
  and Claude is told the id. `rule_new` and `knowledge_new` take an `id` to change one
  in place; the version it replaces is kept in `archive/`. A new tool, `note_retire`,
  moves a rule, reference or lesson to `archive/` with the reason and what replaces it:
  it stays, but a retired rule no longer loads. No new field in the notes, so earlier
  versions read them as before.
- **Know which model is answering.** A new setting, `preferred_model` in a new file,
  `session.toml` (or the panel's Guard page): when a session answers with another model,
  Claude tells you, at the start if Claude Code names it and otherwise after an answer
  (in a new session, the second at the latest), once per session and model. It never changes the model itself. Empty by
  default: nothing is checked.
- **After a compaction, the summary is not taken as fact.** Claude used to be asked to
  write the journal from the summary; now it is asked to check before stating anything
  from before, and to tell you the session was compacted and suggest parking the task
  and going on in a new session.

- **Repositories Claude never touches, and a guard Claude cannot loosen.** A new list of
  **untouchable repositories** (`untouchable_repos` in a new file, `guard.toml`) where the
  guard denies commit, push and merging a pull request, whatever `git_allowed_repos` and
  `git_ask_repos` say. A new **Guard** page in the panel shows and changes every list the
  guard answers to (untouchable and allowed repositories, root exceptions with their end
  date, production profiles, untouchable machines), keeping your comments; removing an
  untouchable repository or adding a root exception asks you to type its name. To keep
  those lists yours: the guard now also asks before a write to `guard.toml`,
  `secrets.toml` and `remote.toml`; denies Claude reading `panel.json` (the panel's key)
  or calling the panel from a command; and keeps a seal of its lists, so when something
  other than the panel or a session start changed them, a push or merge that the lists
  allow asks first, and `doctor` and the Guard page say so until you accept them. The
  questions about a push or a merge now name the branch and where the remote leads (no
  passwords). `doctor` warns about an unreadable `guard.toml` and about a repository that
  is both untouchable and in another list. A session still running an earlier version
  does not enforce `guard.toml`. A script Claude writes in line can still edit the
  files: it is noticed, not prevented. The plugin's hook now also listens to `Read` and
  `Grep`: update the plugin with the program.

- **People shared across spaces, from the panel.** The same person can now be in several
  spaces (a client who is also a friend). Each space keeps its own note for them, with
  the same id, and it holds only what you want visible there; nothing changes on disk, so
  earlier versions read the files as before. The panel lists each person once, with a
  badge per space, and their page is one form: a role and other names per space, and a
  list of details with a box per space. A detail you do not tick for a space is never
  written there, so something personal never reaches a work file or its backup. Claude's
  `person_save` takes a new `spaces` parameter: with several spaces and none given, it
  asks you where to save instead of guessing. Two notes written today with the same id
  (one paragraph each) show as one card, each paragraph a detail ticked in its own space.

- **A warning before a window runs out of memory.** Now and then the process that holds
  a window's Claude sessions (VS Code's extension host, or Claude itself in a terminal)
  grows without stopping, from its usual half a gigabyte to many, until the system kills
  it with every session of the window. After each answer, the Stop hook now looks at its
  memory, and past 2 GB (then 4 and 8 GB, once each) Claude tells you and suggests
  parking the task and going on in a new window. `doctor` says it too, for every Claude
  window on the computer. On Linux and macOS; it adds a fraction of a millisecond. See
  Troubleshooting, "The window uses a lot of memory".
- The landing pages show the panel: a picture of its Today page, what it is for, and a
  link to its guide page, with a Panel link in the top menu.
- The panel says "1 aparcada" in Spanish, in the singular, instead of "1 aparcadas".
- **Remote access: Claude reachable from another computer, also after a reboot.**
  `augmented-brain remote install` sets up a service per space that keeps
  `claude remote-control` running, so you can connect to this machine from claude.ai/code
  or Claude Desktop (choose the environment `<computer name>-<space>`). Each session starts
  in a folder of its space, so its notes and rules are that space's. `remote status` and
  `doctor` show whether it runs, whether Claude trusts its folder, and whether "linger"
  is on; `remote uninstall` takes it away and deletes nothing else. Claude must trust each
  folder (open it once with `claude`) and linger needs one command as administrator:
  `install` prints both, it does not run them. Settings in the new `remote.toml`. Linux
  only for now. See Remote access.

## 0.8.0-alpha

Released 2026-11-04.

- **`space add` no longer takes `--language`.** It never did anything: the language is
  the same for every space on a computer, the `language` setting that `init` sets. A
  script that still passes it now gets an error that names it.
- A documentation site, in English and Spanish, in the website's `guide/`: twenty pages
  from getting started to troubleshooting, with a reference of every command and flag,
  MCP tool and `config.toml` setting. Tests fail when one of them is missing from the
  reference in either language.
- One list of commands, the one the help and those tests are checked against. Every
  command works as before.
- **Every message is in your language.** "Unknown settings", "written by a newer
  augmented brain", what is wrong in `config.toml`, a failed move to a new format, the
  `hook` command's usage and the MCP server's errors now come in Spanish too: in the
  configuration's `language`, or the system's while the configuration cannot be read.
- The guard's reasons, which Claude reads and you see when it asks, all follow your
  `language`. Until now only those about merging a pull request did, next to the others
  in English.
- The guard no longer takes the text given to `gh pr merge --body` or `--subject` (or
  `glab mr merge --message`) as part of the command: an address or `--admin` written
  there does not change what the merge is. `gh pr merge` written in a pull request's
  body or a commit message was already not a merge; tests now say so.
- **A hole in the guard closed.** `gh pr merge -m` (`--merge`, which takes no value)
  made the guard skip the next word, so `gh pr merge -m <another repository's pull
  request>` went through in a repository where merging is allowed. It is now refused,
  like any merge that names a repository other than the one it runs in.
- CI stops an older run when a newer push to the same branch or pull request
  supersedes it (never on `main`), and runs the installer's checks two at a time, so
  the macOS jobs no longer wait for runners until they are cancelled.
- `compat-check.sh` runs the earlier releases in English, so the words it looks for
  are there whatever the language of the machine.

## 0.7.0-alpha

Released 2026-11-03.

- The panel says "1 file changed" and "1 commit not pushed", not "1 files", "1 commits".
- The panel has a **Repositories** page, a map of your repositories: every git
  repository in the work folders of each space (up to three folders down), grouped by
  space, those with work pending first. Each one says its branch, where it pushes (with
  no user or password), files changed, commits not pushed, the open tasks that name it,
  and one line of yours on what it is, which you write right there.
- That line is kept in the space's notes, in the reference "Repositories"
  (`knowledge/ref-repositories.md`), so the backup keeps it, and earlier releases read
  it as any other reference. The new MCP tool `repo_describe` lets Claude write it too.
- Today's Repositories block links to the new page, and asks to describe a repository
  that has no line yet.
- The panel has a **Help** page: links to the website's questions and guides, in your
  language, and links to report a problem or propose an idea on GitHub. The problem
  link runs the health check when you click it and opens GitHub's form with the
  version, the system and that check filled in, with what is personal taken out (home
  folder, notes and work folders, e-mails, space names, untouchable machines,
  production AWS profiles, lines that look like a secret). Nothing is sent until you
  press GitHub's submit button, though the text reaches GitHub in the address as soon
  as the form opens.
- Issue forms on GitHub for a problem and an idea, and a link to the questions.
- **Merging a pull request is a push.** `gh pr merge`, `glab mr merge` and `glab mr accept`
  now go by `git_allowed_repos` and `git_ask_repos`, as `git push` does: let through in a
  repository Claude may push to, asked in one where it asks, blocked elsewhere as
  before. With `main` protected so that changes only go in through a pull request, a
  merge no longer has to be run by hand. gh and glab have no `-C`, so the command names
  the repository with a `cd`, as a push does with `git -C`: `cd <repo> && gh pr merge
  12`. The session's folder alone does not count. A repository
  the command names (`-R`, `GH_REPO`, the pull request's address) must be one of that
  repository's remotes, or the merge is blocked. `gh pr merge --admin`, which skips the
  branch's protection, always asks. Releases (`gh release create`, …) stay for you.

## 0.6.1-alpha

Released 2026-11-03.

From 0.6.0 on a real machine: programs before 0.6.0 refuse a setting of `config.toml`
they do not know, and 0.6.0 added one. Every Claude session open since before the
update kept the old program, and lost its augmented brain tools.

- The names of the secrets live in a file of their own, `secrets.toml`, which earlier
  programs never read. The list 0.6.0 left in `config.toml` moves there at the start of
  a session or with `check`, and a backup carries the file, as it does the profile.
- A configuration from a newer program, with settings this one does not know, says to
  update, not that the file is wrong.
- `doctor` and the start of a session say how many Claude sessions on this computer
  still run an earlier augmented brain, and to close and open them again. Each session's
  server notes its version when it starts; on Linux, those of earlier versions are found
  too.
- A restore names the secrets the new machine's keychain does not have, each with the
  command that stores it; the panel's Secrets page shows that command too.
- CI checks that the last two releases read what this one writes (`compat-check.sh`):
  their `doctor`, `check`, MCP tools, session start and restore. It would have caught
  0.6.0.

Also, from the review of 0.6.0:

- In a table, a `|` inside code no longer splits the cell.
- The panel can empty a person's notes and an area's summary.

## 0.6.0-alpha

Released 2026-11-03.

The panel, grown into the place to see everything at a glance:

- **Today** is its first page: every space at once, with what is due in the next week,
  the tasks waiting on you, the inbox, whether the weekly review is due and the sessions
  cut off. Below, **Repositories**: those your open tasks name in `repos:` that hold
  changes not committed or commits not pushed, marked "forgotten?" when every task that
  names them is parked or left for some day. Read only; git runs without taking locks and never asks for a
  password.
- **Notes read as text**, not as raw Markdown: headings, lists, tables, code and links,
  and `[[links]]` lead to their note. A task shows its essentials first, the rest folded,
  and its journal newest first. A small renderer of its own, with no dependency: a note
  can never put HTML or scripts in the page.
- **Tasks by area**, with filters (waiting on you, under way, parked, untouched, by
  person) and a mark on those untouched for two weeks.
- **People** can be added and changed in the panel. A person's page shows the tasks that
  wait on them and those that link to them; "waits on" leads to the person.
- **Search** every note of the space and the shared ones, with or without accents.
- **The weekly review** on a page: each capture becomes a task, a reference or a lesson,
  or is dropped; each untouched task goes on or waits for some day. What was decided is
  kept with the review. The inbox has a "make it a task" button.
- A note's page says when the note changed elsewhere since it opened. Areas can be
  renamed and their summary changed.
- **Secrets**, by name only: the secrets you keep in the system keychain, what each is
  for, which tasks name it, and, when you ask, whether this computer's keychain has it.
  Never a value: one is refused. Kept in `config.toml` as `secrets`; Claude adds one with
  the new MCP tool `secret_name_save`; the list travels in the default space's backup,
  and a restore brings it to a machine that has none.

Also:

- `import` names the knowledge that lists people (one section each), so each can be
  saved as a person: in the first real migration, people stayed as a reference and the
  panel's People was empty.

From the rehearsal of 0.5.10 on the real machine:

- The parts of the session start count only those with something: "part 3 of 6",
  never "of 9" with three that do not come, which made the assistant think some were
  lost.
- `doctor` warns when Claude Code keeps a memory of its own for a work folder (its auto
  memory, a second memory next to the space's), and says how to turn it off.
- The restore's note on repositories says some only asked before committing.

## 0.5.10-alpha

Released 2026-11-03.

From the rehearsal of 0.5.9:

- A restore leaves the notes readable by you only, whatever the umask; `check` does the
  same for notes written before 0.5.9, and `doctor` says when other users can read them.
- A restore names the repositories the backup let Claude commit in, which it does not
  bring back, and where to add them again; `doctor` and the first session say so too.

## 0.5.9-alpha

Released 2026-11-03.

From a deep review of the code (architecture, the guard, and the rest of the security):

- **The guard catches more mistakes.** A redirection next to a word (`git push>log`,
  `2>/dev/null sudo …`), `powershell -Command` or `cmd /c` from Bash, `git.exe`, a short
  script run with `bash x.sh` or `./x.sh`, `ssh root@…`, `rm -rf "$DIR/"*` with a variable
  that may be empty, `rm -rf ~/..`, `find ~ -delete`, `git submodule foreach`, `git
  subtree push`, `gh api` calls that merge, `ssh -J`, `bash -o pipefail -c …`, and
  sudoedit, runuser, systemd-run and machinectl. A command nested too deep asks instead
  of passing, and so does a program given as a variable. More token shapes are secrets
  (Stripe, npm, Hugging Face, Docker Hub, SendGrid, more GitLab ones).
- **Claude cannot switch the guard off on its own.** Changing augmented brain's
  configuration or Claude Code's settings asks you. `safety_save` only adds to the
  guard's lists, and `backup_setup` never moves an existing backup elsewhere.
- **A changed backup cannot reach outside the notes.** A backup holding a symbolic link
  is neither restored nor merged; a restore no longer brings the repositories Claude may
  commit in; git runs with only the usual protocols, and an address is never an option.
- Notes are written readable by you only (0600, in 0700 folders), and every replaced
  file goes through a temporary file with a name nobody can guess.
- install.sh runs nothing when its download is cut short; on Windows, Git's installer
  needs its checksum and the signature of Git for Windows itself.
- The session start: a plugin newer than the program gets an empty part instead of an
  error; part 1 waits for the notes at most 3 seconds, and the others wait for it;
  `check` takes the notes lock; a root exception that cannot be read is named; today's
  and the coming days' reminders keep their room among many overdue ones.

## 0.5.8-alpha

Released 2026-11-03.

From the rehearsal of 0.5.7:

- **A closed task's watch dates still come up.** Closing is when the checks for later
  are written down, so they are mentioned at the start of a session until they are
  marked done, as those of a live task. The task itself is no longer pending.
- "1 day overdue", not "1 days".

## 0.5.7-alpha

Released 2026-11-03.

From the rehearsal of 0.5.6:

- **Your rules arrive whole.** In real sessions the assistant never opened a rule's
  file before acting, so the details in it were lost (a `glab api` without its
  `--hostname`). The start now has five parts for your rules, nine parts in all, and
  each rule goes whole, without its `History` section. Only a rule that does not fit
  goes in one line.
- **No secrets through the tools.** A task, a journal entry, a capture, the profile or
  any note the assistant writes is refused when it holds a secret (an AWS key, a token),
  so it never lands in a note that the backup would then refuse. A note that already
  held one, as an import may leave, can still be changed, to fix it.
- **Two machines, the same task.** When each machine only added journal entries (dated
  lines) to the same note, the backup joins them by itself, in date order. Anything
  else still stops it, with a message in your language.
- The session start also mentions what is due in the next 7 days, after what is overdue.
- A task keeps up: `task_new` takes the goal and "done when" into the Definition, and
  parking or closing updates "where it is" and "next" in the Essentials.
- `doctor`: an ended root exception says to remove it or give it a new date.
- Windows: removing the panel's file waits for whoever is reading it.

## 0.5.6-alpha

Released 2026-11-03.

- **Temporary root exceptions.** `root_ask = ["db01 until 2026-10-31"]` in the
  configuration: until that date, a command as root on that machine (here, or through
  `ssh`) asks you instead of being refused, and the session start names the exceptions
  in force. The date is required; after it, root is refused again by itself, and
  `doctor` says the entry can go.
- The install guide explains Claude Code's question about trusting a folder, and broken
  accents in Windows PowerShell 5.1 (the text is right; PowerShell misreads it).

## 0.5.5-alpha

Released 2026-11-03.

From the rehearsal of 0.5.4:

- **The start of a session holds the index of a big space.** Claude Code cuts each hook's
  text at 10,000 characters, so a space with 43 tasks started with none of them listed.
  The plugin now loads the start in five parts, each within that limit: the heading with
  your profile and the common rules, the index in three parts, and your rules.
- A second `import` no longer counts the inbox captures again: when the inbox has them
  all, the plan lists `inbox.md` with the files the space already has.
- A backup stopped by a secret says so in your language, the kind of secret included.
- The guard's reason for `rm -rf /c/` (or `/`) speaks of a whole disk, not of the home
  folder.

## 0.5.4-alpha

Released 2026-11-03.

From the rehearsal on Windows 11:

- **The guard reads paths as Git Bash writes them** (`/c/Users/ana`), which is where Claude
  runs commands on Windows. `rm -rf /c/Users/<you>`, `rm -rf "$USERPROFILE"` and
  `rm -rf /c/` were let through; now they are never run. And `git -C /c/…` of a repository
  in `git_allowed_repos` counts as that repository.
- **The Windows installer gets Git even when winget is broken** (an old App Installer whose
  source does not open): it downloads Git for Windows from its own release, checks its
  checksum and signature, and installs it.
- A second `import` no longer copies the archive and `docs/` again: the files the space
  already has are listed as such, and the message about files that appeared after the plan
  is in your language.

## 0.5.3-alpha

Released 2026-11-02.

From the second rehearsal of a real migration:

- **A restored machine is the same again.** The space that was the default one is the
  default again (before, restoring two spaces left none, and then no backup kept the
  profile). The guard's lists are still in no backup, since they may name work
  machines: `restore` and `doctor` now say so, until you give them again.
- **The installer refreshes the package lists before installing git** (`apt-get
  update`): with old lists, apt failed and the installation stopped.
- **`import` again puts each file where its note is.** A second `--apply` sent the
  archive and the documents of notes imported before to the space of `*`. A secret in a
  document or an archive file is named in the report too, and `check` looks at every
  file the backup takes, not only the notes.
- **The guard follows `cd`.** `cd ~ && rm -rf .` is never run, and `git -C` with a
  relative path counts from where the `cd` went. `rm -rf *` in a folder is no longer
  taken for the whole disk.
- **The guard looks inside `vagrant ssh -c`, `docker exec`, `podman exec` and `kubectl
  exec`**, as it does inside `ssh`: becoming root there is for you. And an Elasticsearch
  API key pasted alone, without `ApiKey` before it, is caught as a secret.
- **Flags go anywhere** (`import --map m folder --apply`), and an argument too many is
  an error instead of being ignored.

## 0.5.2-alpha

Released 2026-11-02.

From the first rehearsal of a real migration:

- **A secret key that ends in `/` or `+` is caught.** The guard let an AWS secret key
  through when its last character was not a letter or a digit (and a Google key ending
  in `-`). Writes and commands with one are now blocked like the rest.
- **The repositories you let Claude commit in count from every space**, like the
  production profiles: a repository listed in `personal` is let through from a `work`
  session too. A repository in both lists asks.
- **A push that rewrites the remote asks, always** (`--force`, `--delete`, `--mirror`,
  `+branch`), even in a repository Claude may push to. **`rm -r` of your whole home
  folder or of the whole disk is never run.**
- **Your rules reach every session.** When they do not fit whole at the start, each one
  goes as its title and summary, not only the path of its file.
- **`import` brings the rest:** the captures of `inbox.md` go to the inbox, and
  `docs/<task>/` is copied as it is. A note with a secret written in it is named in the
  report, and `check` names it too.
- `docs/` in the notes folder is never read as notes (a document with no header was
  reported as a broken note). The index of the shared notes lists their rules and
  knowledge, not areas and tasks they cannot have. `init` warns when the plugin did not
  install (with no git, say), instead of only saying it is ready. `augmented-brain panel`
  opens on the space of the folder it is run in.

## 0.5.1-alpha

Released 2026-11-02.

- **The panel shows your rules and the shared notes.** A new Rules section lists the
  rules of the space and the shared ones; Knowledge lists the shared references and
  lessons too. Each shared note is marked as such.

## 0.5.0-alpha

Released 2026-11-02.

- **Notes shared by every space.** What you learn that holds everywhere (how git
  behaves, how you like answers) is saved once, in `shared/` next to your profile, and
  every space sees it: its rules are loaded at the start of each session, its references
  and lessons are listed for Claude to open. Tell Claude "this holds everywhere" and it
  saves the note there. Only rules, references and lessons can be shared. They travel in
  the default space's backup, like the profile, and `import` can send notes there
  (`lesson-x = shared` in the map).
- **Claude can save a rule you give it** (`rule_new`), in the space or shared, instead
  of you writing the file by hand.
- **Your repositories stay clean.** A new common rule: a repository only gets what its
  team needs, through a branch. The plans, analyses and reports of a task go to `docs/`
  in the notes folder, next to the task, and are never loaded at the start.
- **Bring in the memory Claude Code already keeps.** `augmented-brain import <folder>`
  reads a memory written by Claude Code (or shaped like it) and shows where each note
  would go in your spaces, and what it could not decide: files that are not notes,
  notes about you, links that would cross spaces, ids already taken. Nothing is written
  until you run it again with `--apply`, and the folder you import from is only read.
  With several spaces, a small file says which space each area goes to, which notes
  go somewhere other than their area, and which go to the shared notes (`--map`).
- **The guard misses less.** `terraform`, `tofu`, `pulumi`, `eksctl` and `copilot` are
  checked against the production profiles like `aws`, the inherited one included. In
  `find` with several `-exec`, a blocked one is no longer hidden by an earlier one that
  only asks. `git -C a -C b` is read as git reads it, and a commit that names another
  repository (`--git-dir`, `--work-tree`, `GIT_DIR`) never counts as an allowed one.
- **A change to a task is saved whole or not at all.** A task update with a bad watch
  date used to save the rest of the change and then fail.
- **The help and the commands' errors speak your language**, as the rest already did,
  and so does the panel's warning about files left out of a backup.
- Smaller fixes: the configuration keeps its format version when rewritten; `import`
  refuses to write into notes of a newer version and prints a command that can be
  pasted; every small file the program rewrites (the inbox too) is replaced in one step;
  an unknown `AB_LANGUAGE` no longer stops the installer; `uninstall` no longer takes
  any error that says "not" as "already gone".

## 0.4.0-alpha

Released 2026-11-01.

- **Notes say which format they follow.** Each space's notes now carry their format
  version (`.augmented-brain/format`), and so does the configuration folder (in
  `config.toml`, from version 2 on). When a future release writes notes in a new way,
  the first session after updating moves them forward, after a full copy in
  `migrations/` of the configuration folder, and Claude tells you; `augmented-brain
  check` does the same. A program older than the notes refuses to open them instead of
  breaking them, and asks to be updated. Nothing changes for notes today: this is
  format 1.

- **Commit and push where you say, or after asking.** Besides `git_allowed_repos`, a
  space can list repositories in `git_ask_repos`: there, Claude's `git -C <repo>
  commit` or `push` asks you each time instead of being blocked. In both lists a git
  worktree of a listed repository counts as it, and the last part of a path may hold a
  `*` for one folder (`~/code/app-*`).

- **More kinds of secrets.** The guard, the backup check and the summaries now also
  know Google AI Studio keys, PostHog personal keys, Elasticsearch API keys written as
  `ApiKey …`, and Telegram bot tokens of any shape.

## 0.3.3-alpha

Released 2026-11-01.

- **Repositories that are no longer there.** A note's `repos:` names folders inside the
  space's work folder. When one is not there any more (it was moved, renamed or
  deleted), `augmented-brain check` and the panel's Health page now say so, the task's
  page in the panel shows it, and reading the task tells Claude to ask you where it is
  now. Nothing is changed by itself. Closed tasks are not checked.

## 0.3.2-alpha

Released 2026-11-01.

- **Sessions in the panel.** A new section lists your Claude sessions of each space on
  this computer. Those that did not end show what was said after the last journal
  entry, and you can keep it in the notes (in `archive/sessions/`, secrets taken out,
  with a line in the task's journal) or mark it as reviewed, without opening Claude.
  Those running now and those that ended show how much disk their transcripts take,
  and the transcript of an ended session can be deleted, after you confirm that it can
  no longer be resumed.

## 0.3.1-alpha

Released 2026-11-01.

- **The guard fails closed.** If `augmented-brain` cannot run when Claude is about to
  run a command or change a file (the program is missing from the PATH, crashes or
  takes more than 10 seconds), Claude Code now stops that action instead of letting it
  through unchecked. It uses Claude Code's `onFailure: "block"`, from 2.1.295; older
  versions ignore it and behave as before. Only the guard does this: the hooks that load
  the space, remind, keep the summary and back up never block your work.
  `augmented-brain doctor` now says which of the two problems it found: the guard
  cannot run (everything stops) or it runs but lets a risky command through.
  `augmented-brain uninstall` keeps the program when the plugin could not be removed
  completely, so Claude Code is never left with a guard it cannot run.
- **Commands left running are guarded too.** Claude Code's Monitor tool runs a command
  in the background to watch a log or a build; the guard now checks that command
  exactly as it checks Bash. The tool calls of subagents and workflows already went
  through the guard.
- The end-to-end check of the Stop reminder no longer fails when the assistant adds a
  line after its answer, such as "Nothing new happened on the task".

## 0.3.0-alpha

Released 2026-11-01.

- **Subtasks and steps.** A part of a task that waits on someone else or goes at its
  own pace can be a subtask: a task of its own with `parent:` in its header
  (`task_new` with `parent`). The index, `pending` and the panel list it under its
  parent; only one level, and the parent cannot be closed while a subtask is open.
  Smaller parts are steps: checkboxes (`- [ ] text`) in the task's Plan, added and
  ticked with the new `task_step` tool or from the panel, and counted in the index
  ("2/5 steps"). Each change of a step writes a short line in the journal.
- **The panel**: `augmented-brain panel`, or `/brain:panel` in Claude, opens a page in
  your browser to see and edit your spaces without the assistant: tasks (status, who
  they wait on, next step, journal, park, close, new), watch dates and reminders, the
  inbox, areas, knowledge, people and your profile, and each space's health (invalid
  notes, index, last backup, weekly review). It runs only on this computer, only while
  you use it (it stops by itself after 30 minutes without use, or with
  `augmented-brain panel stop`), and only for whoever has the address it prints: the
  address carries a key made for each run, and no cookie is set. It loads nothing from
  the internet. Every change goes through the same code and the same locks as Claude's
  tools, so the two never step on each other: saving a task saves only the fields you
  changed, and a step is ticked only if it still says what the page showed. Running the
  command several times at once starts one panel.

## 0.2.9-alpha

Released 2026-11-01.

- The production AWS profiles and the untouchable hosts are now for the whole machine.
  Before, they belonged to the space the first-session interview ran in (often
  `personal`, in the desktop app), so work sessions were not guarded. `safety_save` writes
  them at the top of the configuration; lists still kept inside a space keep working.
- The guard checks the AWS profile an `aws` command really uses when it gives none
  (`AWS_PROFILE`, `AWS_DEFAULT_PROFILE`, or `default`); `cdk`, `sam`, `serverless` and
  `aws-vault exec` with a production profile ask too; when several profiles could apply,
  any production one asks. `gh pr merge`, `gh release create`, `glab mr merge` (and
  `accept`), `gh repo sync <repo>` and similar are blocked like `git push`. What a pipe feeds a shell is
  checked (`echo 'sudo …' | bash`, a heredoc into `bash` or `ssh`). Host names match in
  any case and short or full either way; `sftp host` and `mosh` are covered.
- When the configuration cannot be read, the guard asks before every `aws`, `ssh`, `scp`,
  `rsync`, `sftp`, `mosh`, and `cdk`, `sam` or `serverless` with a profile, instead of
  letting them through unchecked.
  `augmented-brain doctor` runs the guard for real and says if it does not block, and
  shows the guard's lists.
- One note that is not valid no longer locks every tool: the others keep working, the
  broken file is never written over, and the assistant is told which file and how to
  fix it. A note saved with a byte order mark (some Windows editors) is valid.
- The backup: the profile travels only in the default space's backup, never in a work
  repository (a copy left by an older version is removed). `space add` sets the default
  space when there was none, so some backup always keeps the profile, and `doctor` warns
  when there are several spaces and no default one. The guard's lists are in no
  backup; after a restore, the next session offers to ask for them again. Captures in the inbox from
  two machines merge instead of stopping the backup. Leftovers of a crash and system
  files stay out (`.gitignore`), and so does any file over 50 MB, with a warning at the
  next session. A backup never runs at the same time as a write of the assistant or
  another backup. AWS's documented example keys no longer stop it.
- A restore that fails half way leaves the space it would replace as it was.
- Offline, sessions no longer wait for the new-version check every time.
- People whose names have no Latin letters no longer overwrite each other; a person is
  found by name or by one of their other names.
- `augmented-brain check` (and `space`, `backup`) outside every space's folder use the
  default space, as Claude does. Folders match in any case on macOS and Windows.
- Work is written down as it happens, so a session that ends badly loses little. The
  method now says to journal each decision or finished step at the moment. A new Stop
  hook reminds Claude, once, when a task is open and nothing was written for 20 minutes.
  After Claude Code compacts a conversation, its summary is kept in
  `archive/sessions/` (secrets taken out), the task's journal points at it, and Claude is
  asked to write down what was decided. A session that did not end normally is offered
  for recovery at the next start: the new `session_recover` tool reads what was said
  after the task's last journal entry from Claude Code's transcript on this machine.

## 0.2.8-alpha

Released 2026-10-19.

- `augmented-brain uninstall` leaves nothing of the plugin behind: it also removes what
  Claude Code keeps of it after uninstalling it (its cached copy, its data folder and the
  logs of its MCP server), which a real uninstall left on the machine.
- `augmented-brain uninstall --all` starts from scratch: the configuration, the profile and
  every space's notes go too, after showing what (with how many notes each folder has) and
  asking. A space's folder goes only when nothing of the user's is left in it. Backups on
  GitHub are not deleted: it says which and how. The install check on Linux and macOS ends
  with it and makes sure nothing is left.

## 0.2.7-alpha

Released 2026-10-19.

- Installing the desktop app no longer goes quiet or gets it wrong. Before asking for the
  password (Linux), the installer says it will not show as you type it; it asks for it up
  front, then shows a dot every few seconds while the app installs. Whether it worked is
  judged by the app being there, not by the exit code: on a real machine, apt failed over
  half-installed kernel packages after installing the app all right, and the installer
  said the app was not installed. On failure, only the last lines of the output show,
  with the file that has all of it. The same on macOS and on Windows (where it warns
  that Windows may ask for permission in a window), and for installing git with sudo.
- When a Claude app is already open, the installer says so (close it and open it again,
  so it loads augmented brain) instead of seeming to open one: a second Claude app only
  hands over to the one running and closes, so nothing appeared.

## 0.2.6-alpha

Released 2026-10-19.

- The installer, on Linux, macOS and Windows, checks a Claude Code that is already there:
  when it is older than Anthropic's stable release it says so and offers to update it with
  `claude update` (yes by default). An old one can lack what the plugin uses, like the
  end-of-session hook that starts the backup. If the update fails, it says how to do it
  later and goes on. The install checks cover an old and a current Claude Code.

## 0.2.5-alpha

Released 2026-10-18.

- At the end of the install, the message about the Claude app says what to do: open
  the Code tab and click + New, which starts in the personal space; for the work space,
  pick its folder with Choose…. It used to send people to choose the work folder.

## 0.2.4-alpha

Released 2026-10-18. The weekly review and reminders with a date, checked end to end
with a real Claude Code (30 of 30).

- The weekly review, which the inbox always promised: when the last one is a week old and
  there is something to go through, the session start offers it. The new
  `weekly_review` tool lists the inbox, tasks untouched for two weeks and the dates due
  this week; `review_done` keeps what was decided in `reviews/` and empties the
  processed captures from the inbox.
- Reminders: "remind me on Thursday" is a capture with a date (`capture` takes
  `remind_on`), and `task_update` can now add a watch date to a task or mark it done.
  Whatever is due today or tomorrow, or overdue, is said at the start of the session.
- The installer on Linux and macOS says that Claude Code needs a paid plan before
  installing it, as the Windows one already did, with a link to the plans, and asks
  whether you have one. A "no" does not stop it: Claude asks you to sign in the
  first time you open it. Without a terminal, or with `AB_YES=1`, it only informs.

## 0.2.3-alpha

- On a phone, the website's menu shows every link, wrapping under the name instead of
  hiding the sections, and the guard's commands wrap instead of being cut.
- A guide, "Installing" ("Instalación"), that says what the one install command does on
  Linux, macOS and Windows, where it puts things, what is different on each, and how to
  update and uninstall. The README, the website and "Getting started" give the Windows
  command too, and no longer say Windows is not supported. install.sh, run from Git Bash
  on Windows, points to install.ps1.
- The installer on a Mac: it says up front when macOS is older than 13 (Ventura), which
  Claude Code needs, instead of installing what would not start. Without Apple's
  developer tools it no longer takes the stub /usr/bin/git for git; it opens their
  installer and, with a terminal, waits for it and carries on, with no need to run it
  again. With bash, the PATH line goes to ~/.bash_profile (or the .bash_login or
  .profile already there), which the Mac's Terminal reads, not to ~/.bashrc.
- `scripts/install-check-mac.sh` checks those three on every Mac row of CI, and CI now
  has an Intel Mac too (macos-15-intel).
- The guard blocks commands for Claude Code's PowerShell tool, the main one on Windows,
  and asks the assistant to use Bash (Git Bash) instead. The guard reads only POSIX
  shell: on Windows, a `git push` through PowerShell went through unchecked.
- On Windows, uninstall removes the program too, and the console shows accents right.
- A Windows installer, `install.ps1`, and Windows archives in every release. On Windows,
  `update` runs it, and init says `cd …; claude`.
- The language is detected on Windows too (its display language), and `AB_LANGUAGE`
  wins over the locale.
- On Windows, the lock that keeps two writers apart now works, and the backup at the end
  of a session runs on its own.
- The plugin starts the program directly, with `~/.local/bin` added to the PATH it gets,
  instead of through `sh`, which Windows does not have: there the server did not start.
- A "Getting started" guide for people who have never opened a terminal: what you need,
  opening the terminal, the installer's questions, signing in, the interview, phrases for
  the first week, the words you will hear and what to do when something fails.
- The website, the README and the guide say up front that Claude Code needs a paid
  Claude plan (Pro or above). "Is it free?" said only that augmented brain is.
- The guides have a Copy button on every code block.
- The home page plays a short recreated conversation, two days of work in forty
  seconds: resuming a task, parking it, picking it up in a new session and the guard
  asking before production. It has a pause button, and it shows still with reduced
  motion or without JavaScript. The alpha notice is centered.

## 0.2.2-alpha

Released 2026-10-16. Easier to keep up to date, back up and remove. Checked with the
installer on macOS and Ubuntu, and end to end with a real Claude Code (26 of 26).

- `augmented-brain update`: updates the program, through the published installer, and
  then the Claude Code plugin, which until now stayed at the version first installed.
  Running the installer again also updates the plugin.
- The backup runs by itself: when a Claude session ends, a new hook backs up its space
  in the background, if it has a backup set up. git never waits for a password there;
  if it fails, the next session tells you, with git's reason. Backups run one at a time.
  `augmented-brain backup --space NAME` backs up a space from anywhere.
  `AB_NO_AUTO_BACKUP=1` turns it off.
- Set up the backup by asking Claude: the new `backup_setup` tool creates a private
  repository `augmented-brain-<space>` in the user's GitHub account with `gh`, lets git
  use gh's login, and makes the first copy; without gh, it returns the steps for Claude to
  guide the user through. The first-session interview ends by offering it.
- `restore` works on a freshly installed machine: it replaces a space that is still as the
  installer left it (and a blank profile) instead of refusing; a space with the user's
  notes is never replaced. The guide explains restoring step by step.
- `augmented-brain uninstall`: removes the Claude Code plugin and the program, after
  asking (`--yes` does not ask). The notes always stay, and the configuration too unless
  `--config`; Claude Code, its app, git and the PATH line (Claude Code lives in the same
  folder) are left alone. Installing again finds everything as it was: the installer now
  installs the plugin when it is missing instead of trying to update it.
- At most once a day, the first session tells you when a newer version is out, and
  Claude offers to run the update for you. `AB_NO_UPDATE_CHECK=1` turns it off.

## 0.2.1-alpha

Released 2026-10-16. Tried by a person on a real Mac (macOS 26, Apple M1, no Homebrew):
one command installed Claude Code, the desktop app and augmented brain, and the first
session started in the personal space with the interview, in Spanish.

- On a Mac without Homebrew, the usual one, the installer now installs the Claude
  desktop app too: the latest version from Anthropic's update feed (the one Homebrew
  reads), with its signature checked, into /Applications (or ~/Applications).
- The install check on GitHub runs on a Mac without Homebrew as well.

## 0.2.0-alpha

Released 2026-10-15. **Alpha:** a first run that a newcomer can follow, found by trying
it on a clean Ubuntu desktop. Tested by a person on Ubuntu 24.04; on macOS, the install
is tested hands-off on GitHub's machines, and the visual part (the desktop app, signing
in) is still to be tried by a person.

- The installer asks the language first (the system's is the default; `AB_LANGUAGE`
  answers it), and everything after follows it: its messages, the spaces' names, the
  program and the first-session interview. The interview then follows the language the
  user writes in.
- The installer checks first for git and Claude Code and, if one is missing, gives the
  exact command to install it. It adds `~/.local/bin` to the PATH in the shell's startup
  file, runs `init`, and ends with one next step.
- `init` asks nothing: the language comes from the system, and it creates two spaces,
  `work` and `personal` (`trabajo` and `personal` in Spanish), each in
  `~/augmented-brain/<space>` with its notes inside. `init --custom` asks, as before.
- A work folder that does not exist is created instead of refused.
- The installer offers to install what is missing (git with the system's package
  manager, Claude Code with its official installer, and the desktop app), showing only a
  line while it works and a ✓ when done (their own output only if they fail), and, at
  the end, to open Claude in
  the work space, with the right PATH: one command from nothing to the first session.
- A guided first session: while the profile is blank, Claude asks six quick questions,
  saying why it asks each one, and with the answers saves the profile (`profile_save`),
  creates areas, sets the guard (`safety_save`: production AWS profiles and hosts not to
  touch) and remembers people (`person_save`).
- A default space, `default_space` (set to `personal` by `init`): a session outside every
  work folder, such as the scratch folder where the Claude desktop app starts a new
  session, uses it, and Claude says so in one line. Without one, Claude says at once that
  no memory is loaded and which folders to open.
- People: a new note type in `people/`, listed in the index with who they are and the
  names the user calls them, so "Marcos" leads to the right person.
- `doctor` fails when git, Claude Code or the plugin is missing, with the command to
  fix it, and shows what is only news (a blank profile, a folder outside your spaces)
  with `·` instead of a warning.
- `restore` puts the notes back in the same place inside the work folder, installs the
  plugin when it is missing, and ends with the next step.
- The language is read from `LC_ALL`, `LC_MESSAGES` and `LANG`, in that order.

## 0.1.0-alpha

Released 2026-10-15. **Alpha:** the first usable version, tested on Linux only. It may
have bugs and its format may change; read [DISCLAIMER.md](DISCLAIMER.md).

- Memory format v0.1 (`docs/spec/memory-format.md`): a folder per type, one profile for
  the person plus an optional one per space; importing other formats is planned for 0.2.
- Go core: `internal/config` (spaces, chosen by the folder you work in) and
  `internal/memory` (reads and checks every note's header; the body can be in any language).
- `augmented-brain version`, `space` and `check`.
- `augmented-brain init` and `space add`: create the configuration, the profile and the
  spaces from templates in English or Spanish. Nothing is overwritten, and the
  assistant's own settings are not touched.
- `augmented-brain doctor`: says what is missing, and how to fix it.
- The session index, `MEMORY.md`, is generated: live tasks grouped by area.
- MCP server (`augmented-brain mcp`), for any assistant that speaks MCP: open, update,
  journal, park and close tasks; see what is pending; capture to the inbox; create
  areas, references and lessons. Calls run one at a time, also across sessions.
- Claude Code plugin `brain` (marketplace in this repository): loads the space's profile,
  rules and index when a session starts, guards commands and file writes (no commit or
  push, no root, no secrets; production AWS profiles and untouchable hosts ask first),
  and registers the MCP server. Checked end to end with a clean Claude Code: open a
  task, record a decision, park it, resume it in a new session, close it.
- `init` offers to install the Claude Code plugin; `doctor` checks it.
- Backup and restore: `augmented-brain backup setup <url>`, `backup` (or `backup --all`)
  and `restore <url>`. Each space goes to its own private repository with its
  configuration and the profile; a backup is refused while a note holds a secret.
- Releases: `install.sh` (Linux and macOS, no root, checksum verified) and archives for
  amd64 and arm64, built and published by GitHub Actions on a version tag.
- A code review before this release: the guard understands compound commands and what
  shells read; parking never loses a journal; config edits keep comments; backups merge
  across two machines. `scripts/e2e-claude.sh` checks the whole story with a real Claude.
- The website: a product page in English and Spanish, with a disclaimer and this alpha notice.

## 0.0.1

First public snapshot: the project's goal, design and brand. Nothing to install yet.

- README in English and Spanish.
- Draft of the memory format (`docs/spec/memory-format.md`).
- Brand: logo, symbol, icons, README header, social card and palette, with the scripts
  that build them (`assets/brand/`) and a sheet that shows them in place (`docs/brand.html`).
  `logo-dark` and `symbol-dark` add a light border for dark backgrounds. The README header
  is the logo on a white rounded card, so it reads on GitHub's light and dark themes.
- `scripts/privacy-check.sh` and a pre-commit hook that block personal data and secrets.
- MIT license.
