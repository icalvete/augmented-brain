# What the tests cover

Every case the beta tests set out to cover, and what covers it. **Go** is `go test ./...`
(Linux, macOS and Windows in CI); the scripts run in CI where the last column says. On a
pull request, macOS runs only the Go tests and compat-check; the rest of its column runs on
`main` after each merge. A case
with **by hand** has no automated test: it is a step of the release rehearsal or of the
pass on a real Mac, written in [the Mac pass](#the-pass-on-a-real-mac).

When you add a command, a tool, a panel page or a way something can be missing, add its
row here with the test that covers it.

## Installing, updating, uninstalling

| Case | Covered by | Where |
|---|---|---|
| From nothing, with nothing installed | `scripts/install-check.sh`, `install-check.ps1` | CI: Ubuntu, macOS (Apple and Intel, with and without Homebrew), Windows |
| A second run only updates | `install-check.sh` step 3, `install-check.ps1` | CI |
| Stopped half way (Ctrl+C, a space that fails) | `internal/setup` `TestInitSpacesAllOrNothing` | Go |
| Update from the release published last | `install-check.sh` step 8, `install-check.ps1` step 5 | CI, real download from GitHub |
| A download that fails (504, 404, cut, checksum) | `cmd` `TestUpdateDownloadFails`, `TestInstallerDownloadFails`, `TestInstallerFallsBackToAPI`, `TestInstallPs1DownloadFails`; `internal/update` `TestDownload` | Go |
| Update with nothing newer, or GitHub out of reach | `cmd` `TestUpdateNothingNewer` | Go |
| Which commit of `main` a release is made from | `cmd` `TestReleaseCommit` | Go |
| A release waits for every required check, comes from `main`, is reproducible and attested | `release.yml` (`gate`, `build`, `publish`) | by hand: the next real release, and `gh attestation verify` on one of its files |
| The workflows hold no unpinned action, kept credential or shared cache | `zizmor`, `actionlint` | CI (`workflows` in `ci.yml`) |
| `update` ignores `AB_RELEASE_URL` and `AB_MARKETPLACE`; `--from` takes only https, file or http to this computer; the installer gets no other `AB_` variable | `cmd` `TestUpdateIgnoresReleaseURL`, `TestUpdateFrom`, `TestInstallerEnviron`, `TestUpdateDownloadFails` | Go |
| A new program that does not start never replaces the old one; the installer refuses root | `cmd` `TestInstallerKeepsWorkingProgram`, `TestInstallerRefusesRoot`; `install.ps1`'s check only by reading, not yet tried with a broken program on Windows | Go |
| Notes in an older format | `internal/format` tests, `scripts/compat-check.sh` | Go, CI |
| Uninstall, and install again | `install-check.sh` step 4, `install-check.ps1` step 4 | CI |
| `uninstall --config`, and install again | `install-check.sh` step 5, `cmd` `TestUninstallConfig` | CI, Go |
| `uninstall --all` | `install-check.sh` step 7, `cmd` `TestSaysThereIsNoBackup` | CI, Go |
| `uninstall --all` takes only notes: a notes folder holding a work folder, the home folder or a folder with no notes stays whole; `--config` needs a `config.toml` | `cmd` `TestUninstallAllKeepsNotesThatHoldTheWork`, `TestUninstallAllTakesOnlyNotes`, `TestUninstallAllRefusesWhatIsNotNotes`, `TestUninstallConfigNeedsAConfiguration`; `internal/setup` `TestAddSpaceErrors` | Go |
| `uninstall` stops the remote access and the task sessions first, and removes nothing else when it cannot | `cmd` `TestUninstallTakesTheRemoteAccessFirst`, `TestUninstallClosesTaskSessionsAndStopsWhenItCannot` (fakes); `scripts/remote-check.py` for real on macOS and Windows | Go, CI |
| The desktop app's download stalls (Linux: gives up with its message, the install goes on) | `install-check.sh` step 1b, a local server that trickles | CI: Ubuntu |
| The installers offer gh: GitHub's release, checked, next to the program, no password (Homebrew's on a Mac with it) | `install-check.sh` step 2 and `install-check.ps1` step 2 (`AB_GH_ABSENT=1`: CI runners have gh) | CI: Ubuntu, macOS, Windows |
| A home with spaces and accents | `install-check.sh` step 6 | CI |
| macOS: shells, version, Apple's developer tools | `scripts/install-check-mac.sh` | CI |
| macOS: downloaded with a browser (Gatekeeper) | `scripts/mac-check.py` (what macOS says of it, and that it still runs from Terminal); the Finder's dialog by hand | CI: macOS; Mac pass |
| Windows: PowerShell's policy, no winget | by hand | Windows VM rehearsal |
| The installer's Spanish on Windows | `cmd` `TestInstallPs1IsASCII` | Go |
| The plugin comes from the program, never from GitHub's `main`: written to the configuration folder with this version's hooks, an installation that follows GitHub moved there on update (plugin and data kept), the folder gone on uninstall | `internal/claudecode` `TestMarketplaceIsLocal`, `TestFilesAreTheRepositorys`, `TestWriteLocal`, `TestUpdate`, `TestUninstall`; `install-check.sh` steps 3, 4 and 8, `install-check.ps1`; `test/rehearsal/checks.py` | Go, CI, rehearsal |
| The plugin added from Claude Code without the program: the session start says so and gives the install command (English and Spanish), the other hooks end quietly, a program that fails keeps its exit code, the guard still fails closed | `cmd` `TestHooksWithoutTheProgram`; on 14-nov, a real Claude Code 2.1.322 isolated, plugin from GitHub with `claude plugin install`, no program: the nine start hooks failed with `not found` before, part 1 told it after; `init` over it moved the plugin to the program's copy. On 15-nov, the same with a logged-in Claude Code 2.1.325 (plugin of the 1.0.0-rc.4): PreToolUse exits 127 and Claude Code blocks the tool (`onFailure` "block"), so `ls` and Read both stopped before running, and Claude told the user to install the program | Go; by hand |
| The hooks find the program in `~/.local/bin` before the inherited PATH; on Windows the MCP server keeps the user's PATH | `internal/claudecode` `TestInstallFolderFirst`, `TestMCPOnWindows`; the MCP server connects in `install-check.ps1` | Go, CI: Windows |

## Commands

| Command | Covered by |
|---|---|
| `init --guided`, remote access offered: Claude opened once for trust and "Enable Remote Control?", closed when answered | `cmd` `TestAcceptOnceClosesClaude`, `TestAcceptOnceNoAnswer`, `TestGuidedRemoteDeclined` |
| `init --guided` (the installer with a terminal): first computer, another computer from GitHub backups, nothing to join, set up already | `cmd` `TestGuidedFirstComputer`, `TestGuidedAnotherComputer`, `TestGuidedNothingToJoin`, `TestGuidedSetUpAlready`, `TestFreeName` |
| `init` | `cmd` `TestInitDefaultSpaces`, `TestInitOneSpace`, `TestInitCustomAsks`, `TestInitRefusesAnUnknownLanguage`, `TestInitWarnsWithoutThePlugin`; `internal/setup` |
| `space`, `space add` | `cmd` `TestSpaceCommand`, `TestSpaceAdd`; `internal/setup` `TestAddSpaceErrors` |
| `backup setup --shared` without an address: copies found by what they hold, the shared repository found or made | `internal/backup` `TestFindCopies`, `TestFindCopiesNeedsGitHub`, `TestSharedRepo`; `cmd` `TestBackupSetupSharedWithoutAddress` |
| `computer`, `computer name`; `machine.toml` (backup repository name, remote prefix) | `cmd` `TestComputer`; `internal/config` `TestMachineFile`, `TestMachineNames`; `internal/backup` `TestRepoNamesComputer`; `internal/remote` `TestSettings` |
| `machine.toml` id: made once, kept when renamed, the same for two processes at once | `internal/config` `TestMachineID`, `TestMachineIDAtOnce`, `TestMachineIDs` |
| `computer primary`, the primary computer of the shared notes: chosen, moved to another, refused offline, the role in `computer` and `doctor`; the computer that makes the shared repository becomes it; joining shared notes with none says so | `internal/backup` `TestMakePrimary`, `TestMakePrimaryOffline`; `internal/config` `TestSharedRole`; `cmd` `TestComputer`, `TestBackupSetupSharedWithoutAddress`, `TestGuidedAnotherComputer`, `TestGuidedJoinsAPrimary` |
| A secondary computer proposes, the primary decides: the profile and the rules for every space held back (tools, panel, `import`, edits by hand), `proposal_list`, `proposal_resolve`, the session start | `internal/brain` `TestProposals`; `internal/importer` `TestImportOnSecondary`; `internal/backup` `TestHoldBackByHand`; `internal/session` `TestProposalsAtStart`; `internal/mcpserver` (tool list); the panel's Backup page (role, apply, drop) `internal/panel` `TestBackupProposals`; a change that reached the primary without a proposal (an earlier program), told once at the session start and in `doctor`: `internal/backup` `TestForeignChanges`, `internal/session` `TestForeignAtStart`, `internal/doctor` `TestForeignChangesWarned` |
| `check` | `cmd` `TestCheckUsesTheDefaultSpace`, `TestCheckWarnsOfMissingRepos`, `TestCheckFindsSecretsInDocs`, `TestCheckMakesNotesPrivate` |
| `doctor` | `internal/doctor` (12 tests), `internal/remote` `TestLingering` (background sessions that keep their process), `cmd` `TestSaysThereIsNoBackup`, `TestConfigRestoreFixesABrokenConfig` |
| `clean` and its `doctor` line (worktrees of Claude Code: clean, with changes, with commits, locked by a dead or a live session, locked for another reason, used by a running session, on a branch of the user's; records of missing worktrees; scratch folders of running, recent and old sessions) | `internal/leftovers` (3 tests, real git repositories); tried by hand on 12-nov on a real computer (the list only) |
| `import` | `internal/importer`, `cmd` `TestImportMissingSource` |
| `backup`, `backup setup`, `restore` | `internal/backup` (39 tests, `TestBackupMessagesInSpanish` for their errors in Spanish), `cmd` `TestBackupSpaceFlag`, `TestRestoreNamesTheSecrets`; a backup of the last two releases restored by the new program: `compat-check.sh` |
| `panel`, `panel remote`, `panel stop` | `internal/panel`, `cmd` `TestPanelRemoteExplains`, `TestExplainTailnet`; `scripts/panel-browser-check.py` |
| `remote install`, `uninstall`, `status` | `test/rehearsal/smoke.py`: on Linux with the real systemd and a pretend claude, install, a reboot of the VM, and the unit back with its PATH (claude's folder and the program's) and permission mode (rehearsal, Ubuntu VM); `internal/remote` (14 tests on Linux's systemd; `TestLaunchdInstallStatusUninstall`, `TestPlistText`, `TestLaunchdErrors` for macOS; `TestTasksInstallStatusUninstall`, `TestTaskText`, `TestTasksErrors` for Windows, all with fakes); `scripts/remote-check.py` for real with a pretend claude (CI: macOS and Windows; tried in the Windows VM, also with the real claude not signed in); a real connection from claude.ai on a Mac and on Windows by hand |
| Task sessions outlive a restart of remote access (Claude's daemon kept out of the service) | `internal/remote` `TestWatchKeepsTheDaemonOutside`, `TestWatchDoesNotRestartOverTheDaemon`, `TestInstallAndUninstallKeepTheDaemon`, `TestStartInItsOwnScope` (fakes); on 11-nov, by hand on a real Linux machine with throwaway user services: a detached process moved to `augmented-brain-kept-<pid>.scope` outlived a restart, and one started through `systemd-run --scope` inside a service outlived its stop |
| `remote watch` (a service whose session the server archived) | `internal/remote` `TestWatchInstalled`, `TestWatchTwoSteps`, `TestWatchLeavesStoppedServices`, `TestWatchOnlyOnLinux` (fakes); the signal (a server with no child) and the pointer measured on a real Linux machine from the debug logs of 8-nov and by hand on 11-nov; on 11-nov a session archived in claude.ai came back with a new one through the two steps, by hand on a real Linux machine (about ten minutes at the timer's pace) |
| `remote watch` wakes the task sessions the usage limit stopped | `internal/state` `TestQuotaStop` (the refusal as Claude Code 2.1.322 wrote it on 12-nov); `internal/remote` `TestWakeQuota`, `TestWakeQuotaLeavesOthers`, `TestWakeQuotaProblems`, `TestWakeQuotaWaitsForTheDaemon`, `TestWakeQuotaOnlyOnLinux` (fakes); `cmd` `TestRemoteWatchWakesQuota` (notices, journal, `session list`); stop and `claude --bg --resume` with a message measured by hand on 13-nov on a real Linux machine (same id, same remote thread), and on 14-nov the whole look, with the refusal written into a throwaway session's transcript: woken on the first look, six seconds after the stop. A real limit is left for the day it happens |
| `session start`, `stop`, `list` | `internal/remote` `TestStartRefuses`, `TestStartRunsAndStops`, `TestStartRunsAndStopsOnWindows`, `TestStartReportsFailure`, `TestStartFindsSessionWithoutID`, `TestStopEarlierUnit`, `TestFolderTrustedIsExact`; `internal/hook` `TestStartIgnoresTaskInEnvironment`, `TestFirstMessageNamesTheTask`, `TestEverySessionKnowsTheLauncher`, `TestSessionStartOwnOldServer`, `TestRecoveryOffer`; `internal/remote` `TestLaunchedTask`; `internal/session` `TestContextDueAndReview` (a task's session hears only its task); `test/rehearsal/smoke.py` after the reboot, with a pretend claude (`--bg` in its folder with the mode and a first message naming the task, no task in its environment, `list`, `stop` from any folder runs `claude rm`); tried by hand on Linux on 10-nov (a real session started on its own, showed up in Claude Desktop, and `stop` took it out of it); on Windows, `claude --bg --remote-control`, `agents --json`, `stop`, `respawn` and `rm` measured by hand on 8-dic in the Windows VM (2.1.339) |
| `session restart` (one session, `--old`, `--when-idle`; what `update` does after updating) | `internal/remote` `TestSessionsKinds`, `TestOldSessions`, `TestRestartEachItsWay`, `TestRestartLooksAgain`, `TestRestartServiceOnce`, `TestRestartNotSelf`, `TestRestartSelfUnknownTouchesNothing`, `TestOutsideSession`, `TestRestartFailureLeavesOthers`, `TestRestartKeepsOutsideFirst`, `TestFindSession`, `TestRestartWhenIdle`, `TestRestartDesktopServer`, `TestRestartOldDesktopServer` (a Claude Desktop session: only its augmented-brain mcp stops); `cmd` `TestAfterUpdate`; `claude respawn` keeping the conversation, tried by hand on Linux on 12-nov; remote services keep their session on restart, measured on 11-nov; on Windows, measured by hand on 9-dic in the Windows VM (2.1.339): a task's session restarted from outside, refused from inside (Self, by its real parent chain), and restarted by `--when-idle` once the detached copy went without `CLAUDECODE` and `CLAUDE_JOB_DIR` (with both, `claude respawn` refuses) |
| `watch pr` (merged, closed, in conflict, failed, green, timed out, an answer not understood, no required checks: mergeable or blocked; a verdict of before a push or rerun not believed; green but still blocked; the repository from the task's folders outside a repository; the result in the task) | `internal/watch` (13 tests, a pretend gh), `cmd` `TestWatchWritesTheTask`, `TestWatchRepoOutsideARepository`, `TestWatchNoRequiredCheck`, `TestWatchChecksTheTaskFirst`, `TestWatchFailedEndsWithOne`, `TestWatchUsage`, `TestWatchKeeperLost`, `TestWatchJoinsTheKeeper` (with `--task` the watching is a detached process: the session only waits for its result); tried by hand on 12-nov against real pull requests (#101, #102 merged, #103, #104 closed, #105, #106 pending) | CI: Linux, macOS, Windows |
| An MCP server's question in a background task session (`elicitation`, `post-tool-use`, `post-tool-use-failure`, `watch question`, the panel's Today; `session list` and `remote watch` for a session stopped at its terminal): declined at once and kept, told to the assistant once, a yes given in the panel opens that very call once and for two hours, a no never; other sessions, fields to fill in and pages left to the dialog; a form without the panel's code answers nothing; a stop told once per stop | `internal/state` `TestQuestionAskedOnce`, `TestQuestionYesOpensOneCall`, `TestQuestionYesExpires`, `TestQuestionNoNeverOpens`, `TestQuestionToldOnce`, `TestQuestionsForgotten`; `internal/hook` `TestElicitationInTaskSession`, `TestElicitationLeavesOtherSessions`, `TestElicitationLeavesFieldsAndPages`; `cmd` `TestWatchQuestionYes`, `TestWatchQuestionNo`, `TestWatchQuestionMax`, `TestWatchQuestionUnknown`, `TestWatchQuestionUsage`; `internal/panel` `TestQuestionsOnToday`, `TestQuestionNeedsThePanelsForm`; `internal/remote` `TestNewlyAsking`, `TestLaunchesSayWhatASessionWaitsFor`; measured by hand on 14-dic (2.1.347, Linux) with a pretend MCP server that asks: what the Elicitation, PermissionRequest, Notification, PostToolUse and UserPromptSubmit hooks receive, `waitingFor` in `claude agents --json`, a decline and an accept reaching the server, a hook holding the question 12 minutes | Go |
| `telegram connect`, `status`, `disconnect` (`--forget`): the application checked and kept in the keychain, the session as base64, nothing reaches Telegram without both, Telegram's errors made readable; the program downloaded from the release and checked against its checksum | `internal/telegram` `TestParseApp`, `TestSaveAndLoadApp`, `TestKeychainStorage`, `TestNotConnected`, `TestExplain`; `internal/telegramprog` `TestInstall` (a local release). `cmd/augmented-brain/telegram.go` and `cmd/augmented-brain-telegram` have no test of their own; a real login by QR code, the two-step password, `disconnect` and Windows refusing: by hand |
| `telegram check`, `telegram waits` (`--drop`): with no wait no connection; only the chats with a wait, only after the message sent; in a group only its thread; the reply to the journal marked as someone else's text, waiting on the user, the next step; a closed task's wait taken out; logged out, the waits stay. The waits' file; one connection to Telegram at a time; the timer (systemd, launchd; none on Windows), set by connect and the panel, removed by disconnect and uninstall; doctor's line | `cmd/augmented-brain` `TestTelegramCheck*`, `TestTelegramWaitsListAndDrop` (a pretend program); `internal/replywait` `TestReplies*`, `TestAddListRemove`; `internal/telegram` `TestLockOneAtATime`, `TestMessageOfReplyTo`; `internal/remote` `TestTelegramTimer*`; `internal/doctor` `TestDoctorTelegramWaits`. A real reply hours later, and the timer on macOS: by hand |
| A task's own worktree of a bare repository, and the sweep of those left behind | `internal/remote` `TestTaskWorktree`, `TestSweepWorktrees` (real git, pretend systemd) | CI: Linux, macOS |
| Removing a worktree never loses work: commits on the task's branch with the worktree elsewhere, files hidden by git settings, ignored files (and `node_modules` not counting), a record pointing elsewhere, a path with a tab, a folder git does not know as a worktree, a record made a moment ago | `internal/remote` `TestRemoveKeepsBranchCommits`, `TestRemoveKeepsIgnoredFiles`, `TestRemoveSeesHiddenWork`, `TestRemoveIgnoresForeignRecord`, `TestNoteRefusesOddPath`, `TestRemoveNeedsRegisteredWorktree`, `TestSweepLeavesFreshWorktree` (real git) | CI: Linux, macOS |
| Parking a task closes its own session and keeps its worktrees (`task_park`, `task_update` to parked or someday, the panel's Park; validation keeps the session, from `task_update` and the panel; running: the detached `session stop --when-idle --keep-worktrees`; retired: at once); `clean` removes the sessions left over (of tasks no longer going on with one yes or `--yes`; those no task opened one by one, never with `--yes`; never one answering); doctor's and the weekly review's lines | `internal/mcpserver` `TestParkStopsTheTaskSession`, `TestWeeklyReviewNamesSpareSessions`; `internal/panel` `TestParkFromThePanelStopsTheSession`; `cmd` `TestSessionStopKeepWorktreesDetaches`, `TestCleanSpareSessions`; `internal/remote` `TestRemoveSpareSaysWhy`, `TestSpareInWorktree`; `internal/doctor` `TestSpareSessionsLine` (fakes); Claude's daemon bringing back the sessions it retired, read in its `daemon.log` on 21-nov (2.1.330) | CI: Linux, macOS, Windows |
| `session stop` when Claude cannot tell, an odd session id; two starts of one task at once; `session start` on macOS, `--folder` outside the space | `internal/remote` `TestStopWhenClaudeCannotTell`, `TestStopRefusesOddID`, `TestStartOneAtATime`; `TestSessionStartUnsupportedMakesNothing`, `TestSessionFolderOutsideSpace` | CI: Linux, macOS |
| Task sessions that close and come back (6-dic): a stop that gave up because the session kept answering stays on record and the session's own Stop hook starts it again; `session start` adopts a session of the task started by hand (same name and folder, no record) instead of opening a second one; takes a parked or someday task back to its last phase and refuses a closed one; resumes with its conversation (`claude --bg --resume`) a last session Claude no longer has; takes out the pins of sessions Claude no longer has; the stop waits for the process `claude stop` leaves running, and when `claude rm` keeps a session (a worktree with changes not committed) the record goes with Claude's words (9-dic); `session list` gives `session stop`, not `session start`, for a leftover of a parked or closed task | `cmd` `TestSessionStopStillBusyStaysPending`, `TestSessionListLeftoverOfClosedTask`, `TestSessionStartAdoptsSessionStartedByHand`, `TestSessionStartResumesParkedTask`, `TestSessionStartRefusesClosedTask`; `internal/hook` `TestStopHookResumesOwnStop`; `internal/remote` `TestAdoptSessionStartedByHand`, `TestStartResumesLostSession`, `TestStartPrunesDeadPins`, `TestStopWaitsForTheProcess`; `internal/brain` `TestResumeParkedTask`, `TestPhaseBeforeParkFallbacks`; `claude --bg --resume <session id>` after `claude rm` keeping id, transcript and conversation, measured by hand on Linux on 6-dic (2.1.337); `claude rm` refusing a session whose worktree has changes not committed, measured on 9-dic (2.1.340) | Go |
| `config history`, `config restore` | `cmd` `TestConfigHistoryAndRestore`, `TestConfigRestoreFixesABrokenConfig`; `internal/confighistory` |
| `update` | see Installing |
| `uninstall` | see Installing |
| `mcp` | `internal/mcpserver` |
| `hook` | `internal/hook` (34 tests), `test/rehearsal/checks.py` |
| `version`, `help`, nothing, an unknown command, extra words | `cmd` `TestNoArguments`, `TestExtraWordsAreRefused`, `TestUsageListsEveryCommand` |
| `help <command>` and `--help` after each command, with no configuration | `cmd` `TestEveryCommandHasHelp`, `TestHelpAsked`, `TestWantsHelp`, `TestHelpLayout` |
| Every command and flag documented | `cmd` `TestCommandsDocumented` |

## The guard

| Case | Covered by | Where |
|---|---|---|
| What it stops: push, root, secrets, production, untouchable hosts and repositories | `internal/guard` (one test file per subject), `internal/hook` `TestPreToolUse`; `checks.py` | Go, rehearsal |
| The guard in Codex (`hook pre-tool-use codex`): every "ask" refused; `apply_patch` as a tool and in a shell command; the memory tools under `augmented_brain`; Codex's `config.toml` and `hooks.json` protected; `write_stdin` closed by `unified_exec_tty = false` | `internal/hook` `TestPreToolUseCodex`, `TestPreToolUseCodexPatch`, `TestPreToolUseCodexMemoryTools`; `cmd` `TestHookPreToolUseCodex`; `scripts/codex-guard-check.py` with a real Codex CLI (on 19-nov, 0.170.0: 12 ok). The interactive Codex and its desktop app: not tried | Go; by hand |
| PowerShell: the cmdlets that read pass, anything else denied (hidden code, other machines, `Env:`); `powershell -Command` from Bash read the same; on Windows, `gsudo` as `sudo` (root exception, its command checked), its cache, SYSTEM and elevated shell denied, `runas` and `Start-Process -Verb RunAs` denied; doctor warns when elevated or when gsudo caches | `internal/guard` `TestPowerShellCommand`, `TestPowerShellReasons`, `TestPowerShellSecretsAndPanel`, `TestWindowsElevation`, pinned rows; `internal/hook` `TestPreToolUse`; `internal/doctor` `TestAdminChecks`. In real PowerShell and with a real gsudo and UAC: the Windows VM, by hand | Go; Windows VM |
| A panel address however the host is written; a bare `*` only in the configuration folder | `internal/guard` `TestPanelAccessShapes`, `TestPanelAccessBareNames`; `testdata/innocent-commands.txt` | Go |
| `reach = "spaces"`: outside the spaces only its own files and what the lists name; a line that reaches into a space is read whole; every pinned row in both modes; hooks quiet outside; unaccepted reach counts as the whole machine; the Guard page and doctor | `internal/guard` `TestOutsideVerdicts`, `TestOutsideWrite`, `TestOutsideEveryRule`, `checkOutside` (every `checkPinned` row); `internal/hook` `TestOutsideIsQuiet`, `TestOutsideGuard`, `TestOutsideNeedsTheSeal`; `internal/reach`; `internal/panel` `TestGuardPageReach`; `internal/doctor` `TestGuardFileChecks` | Go |
| The installer asks where augmented brain acts only when Claude Code was already there; `AB_REACH`, `AB_YES` and Enter; `init --reach` only the first time, sealed | `cmd` `TestInitReach`, `TestInitReachRefused`; `install-check.sh` (the question through a pseudo-terminal, Linux), `install-check.ps1` (`AB_REACH`; the question itself only by hand on Windows) | Go, CI |
| The seal: kept on compaction, /clear, resume and fork; one that cannot be read asks | `internal/hook` `TestSessionStartCompactKeepsAsking`, `TestSealUnreadableAsks` | Go |
| What it must let through: everyday commands, in the shapes of real sessions (reading git, `sh -n`, `go test`, `gh pr checks`, pipelines, heredocs, loops, `$((…))`) | `internal/hook` `TestInnocentCommands`, over `internal/hook/testdata/innocent-commands.txt` | Go, every pull request |

A false positive found by hand goes into that corpus with its fix. The corpus is made up
in the shapes of real commands: this repository is public, so no real paths or names.

## MCP tools

| Case | Covered by |
|---|---|
| Every tool, its use and its errors | `internal/mcpserver` `TestTools` and one test per tool; `internal/brain` |
| `review_done`, `secret_name_save` through the server | `TestReviewDoneThroughMCP`, `TestSecretNameSaveThroughMCP` |
| `telegram_chats`, `telegram_read`, `telegram_send`: only with the Telegram program and not in Codex's tasks-only mode; the program called with the right words; what is read headed as other people's words; "not connected" says how to connect | `TestTelegramTools` (a pretend program); `internal/telegram` `TestChatOfAndMatch`, `TestTextOfAndSentID`, `TestSendRefusesBeforeConnecting`. Against a real account: by hand |
| `telegram_edit`: the program called with `edit`, the chat, the message and the new text on standard input; no message number refused before calling; an empty or too long text refused before connecting; Telegram's errors (someone else's message, too old, the same text, no such message, caption too long) readable in both languages | `TestTelegramTools` (a pretend program); `internal/telegram` `TestEditRefusesBeforeConnecting`, `TestExplain`, `TestErrorsSpeakSpanish`. A real edit, of a message and of a photo's caption: by hand |
| `telegram_send` with `wait_task`, `wait_who`: refused before sending for a task not there or closed and for `me`; the wait kept, a journal line, waiting on who answers | `TestTelegramSendWaits` (a pretend program) |
| A required parameter left out | `TestMissingParameters` |
| A secret in a note is refused | `TestSecretRefusedInATask`, `internal/brain`, `checks.py` |
| Two sessions writing at once | `TestConcurrentCalls`, `TestFreshBothWritingAtOnce` |
| Phases: skipped, closing twice, reopening | `internal/brain` `TestPhases` |
| A parent with open subtasks | `internal/brain` `TestSubtasks` |
| Priority: the order (deadline, importance, waiting on the user, untouched longest), values not known read as nothing, the marks in the index and the panel, a deadline among the reminders and at the session start (not ticked as a watch date) | `internal/memory` `TestCompareTasks`, `TestPriorityFieldsAreRead`; `internal/brain` `TestPendingPriority`; `internal/session` `TestContextDueAndReview`; `internal/panel` `TestPriorityMarks` |
| A task of another space (`space` in `task_get`, `task_journal`, `task_update`, `task_step`, `pending`): origin mark, nothing in this space, closing refused, its backup at session end | `TestTasksOfAnotherSpaceThroughTools`; `internal/hook` `TestSessionEndBacksUpWrittenFromOutside` |
| `task_worktree`, and closing removes the task's worktrees (made, noted, with work, in use) | `TestTaskWorktreeTool`; `internal/remote` `TestNotedWorktrees` |
| Closing a task whose own session runs | `TestCloseStopsTheTaskSession`; `internal/remote` `TestStopWhenIdle`; tried by hand on 10-nov |
| A session Claude retired (no pid), Claude's daemon stopped, a session waiting for a permission, `stop` with nothing to close | `TestCloseStopsTheTaskSession`; `internal/remote` `TestRetiredSession`, `TestWakeRetiredSession` (`session start` brings it back with `claude respawn`), `TestAgentsWithoutAll`, `TestStopWakesDaemon`, `TestWaitingForPermissionIsBusy`, `TestStopEarlierUnit`; `cmd` `TestSessionStopSaysWhatHappened`; `claude agents` outputs and the daemon measured by hand on 11-nov (2.1.322) |
| A session that cannot work: no login or an expired one, a first answer that is an API error (as Claude Code writes it when the login ran out, measured on 11-nov, 2.1.322), a slow first answer, a session whose last answer failed (`list` says failed) | `internal/state` `TestLastAnswer`; `internal/remote` `TestStartNeedsLogin`, `TestStartFirstTurnFails`, `TestStartWaitsForFirstAnswer`, `TestLaunchesFailed`; `cmd` `TestSessionListFailed` |
| Correcting, moving and removing steps (`task_step` `edit`, `remove`, `move_to`); a task's title; taking out or moving a watch date (`task_update` `title`, `watch_drop`) | `internal/brain` `TestChangeStep`, `TestMoveStepKeepsOtherLines`, `TestUpdateTitleAndWatchDrop`; `TestFixThroughTools` |
| `root_exception_save`: a date not past and within 30 days, one exception a machine, the seal kept only when the lists were accepted and nothing else changed, the user told; the hook asks at every `memory_trust`, refuses without a dialog, lets `remove` through; the panel checks the same way and, from another device, says to ask the assistant | `internal/config` `TestNewRootAsk`; `internal/brain` `TestSaveRootException`, `TestSaveRootExceptionLeavesChangedListsUnsealed`, `TestRemoveRootException`; `TestRootExceptionSave`; `internal/hook` `TestRootExceptionSaveAlwaysAsks`; `internal/panel` `TestGuardPageEditsTheLists`, `TestGuardPageRemoteOnlyShows`. The dialog through Remote Control: by hand |
| Every tool and parameter documented | `TestToolsDocumented` |
| Codex: the start in nine parts measured in bytes, from a work or notes folder, without what only Claude Code has; the tasks-only MCP tools and their refusal of another space; a task handed between sessions and clients; how Codex treats a hook's decisions | `internal/hook` `TestCodexStart`; `internal/session` `TestCodexParts`; `internal/mcpserver` `TestTasksOnlyTools`; `internal/config` `TestSpaceOf`; `scripts/codex-check.py` (real Codex and Claude Code CLIs, scripted local models; by hand, see [Codex integration](../dev/codex-integration.md)) |
| `codex install`, `uninstall`, `status`; doctor's Codex line; `update --plugin` trusting the hooks again | `internal/codex` `TestInstallTrustsAndRepeats`, `TestNewVersionIsSeenAndInstallFixesIt`, `TestUninstallLeavesTheRest`, `TestInstallFailsLoudly`, `TestHooks` (a fake Codex); `internal/doctor` `TestCodexChecks`; `scripts/codex-check.py` `check_install` with a real Codex CLI (on 19-nov, 0.170.0). Windows, the interactive Codex and its desktop app: not tried |

## The panel

| Case | Covered by | Where |
|---|---|---|
| Every page loads, no console error, fits a phone | `scripts/panel-browser-check.py` | CI: Chromium and WebKit |
| Every edit saves | `internal/panel` (one test per page) | Go |
| A form that cannot be saved comes back with what was typed and the error next to it, in the panel's language; "Saved" says what, once | `internal/panel` `TestFormErrorNextToField`, `TestFormErrorRootUntil`, `TestFormErrorRepeatedForm`, `TestFormErrorAtTop`, `TestEveryFormHasItsError`, `TestSavedSaysWhat`, `internal/i18n` `TestError`; the browser check | Go, CI |
| Steps corrected, moved and removed, a task's title, watch dates moved or taken out, from the task's page (a stale page touches no other step) | `internal/panel` `TestFixStepsAndTitle`, `TestMoveAndDropWatch` | Go |
| A capture corrected from the inbox: text and reminder, its date and origin kept, a mark typed as text stays text, a secret refused | `internal/brain` `TestInboxEdit`, `internal/panel` `TestInboxEdit` | Go |
| Rules and knowledge from the panel: created, edited (old version in `archive/`, a stale page overwrites nothing), retired, in the space or shared; with `memory_trust = "ask"` a rule needs the box ticked; through the network with its own form code | `internal/panel` `TestRulesAndKnowledgeFromThePanel`, `TestRuleAsksWhenTrustIsAsk`, `TestRuleThroughTheNetwork` | Go |
| Search in every space, the shared notes, each inbox and the archived journals, the words marked, never a note's HTML | `internal/panel` `TestSearch`, `TestSearchEverywhere` | Go |
| Configuration edits leave a version | `internal/panel` `TestPanelChangesLeaveVersions` | Go |
| `memory_trust`: with "ask", saving a rule, the profile or the guard's lists asks first (refused where questions are skipped); the Guard page saves it | `internal/hook` `TestPreToolUseMemoryTrust`, `TestMatcherNamesTheMemoryTools`, `internal/config` `TestMemoryTrust`, `internal/panel` `TestGuardPageTrust`, the browser check, the rehearsal. The question itself, in a real session: by hand | Go, CI, VMs |
| The Guard page: what changed, the box, the warnings | `TestGuardPageShowsWhatChanged`, `TestGuardPageWarnsOnDangerousLists`, the browser check | Go, CI |
| The Guard page from another device: shows, changes nothing, seals nothing | `TestGuardPageRemoteOnlyShows` | Go |
| The Guard page from an authorized device (`remote_devices`): changes and accepts only when the connection is tailscaled's (root's socket on Linux), Tailscale names an owner's device in the list, not this computer; accepting needs the box; devices added from this computer's panel, only the owner's | `internal/panel` `TestGuardRemoteAuthorizedDevice`, `TestConnOwnerIn`, `TestConnOwnerReal` (Linux); `internal/tailnet` `TestWhois`, `TestDevices`; `internal/config` `TestGuardRemoteDevices`. With a real phone through `tailscale serve`: by hand | Go; by hand |
| Claude cannot get the panel's address: `CLAUDECODE` removed, changed or emptied is denied; the panel also looks for a `claude` parent | `internal/guard` pinned rows; `internal/hostmem` `TestUnderClaude`; `cmd` `TestPanelUnderClaudePrintsNoAddress` | Go |
| A session a program starts (`session start`, `claude --bg`) does not seal the lists | `internal/hook` `TestSessionStartLaunchedKeepsAsking`, `TestGuardSealNoteLaunched` | Go |
| A list setting edited in place: many lines, several values a line, comments kept, a reason with the day; taking a setting out takes all its lines | `internal/config` `TestListShapes`, `TestListRemoveKeepsTheRest`, `TestListAddBeforeTheBracket`, `TestTopListOfManyLines`, `TestNewListWithReason`; `internal/panel` `TestGuardPageEditsAListOfManyLines` | Go |
| The Telegram page: download, the application, the QR code followed, the two-step password, disconnect with or without `--forget`; from another device it shows and refuses every change | `internal/panel` `TestTelegramPage`, `TestQRSVG` (a pretend program). And in `scripts/panel-browser-check.py` (without the program). With a real account: by hand | Go |
| A ticket opens the panel once (303, then 410); only the command gets one; through the network, for the owner only | `internal/panel` `TestTicketOnce`, `TestTicketOnlyForTheCommand`, `TestTicketFromTheCommand`; the browser and Mac checks spend one | Go, CI |
| Through Tailscale, the panel's own socket: no Host makes a request local, local-only actions refused; the local socket refuses proxied requests; tickets only through their own socket | `internal/panel` `TestNetSocketIgnoresHost`, `TestLocalSocketRefusesProxied`, `TestNetSocketIsItsOwn`, `TestTicketOnlyForTheCommand` | Go |
| Only the address the panel published is taken back; the user's own `tailscale serve` on 8443 stays | `internal/tailnet` `TestALocalProxyOfTheUser`, `internal/panel` `TestUnpublishLeftoverOnlyOurs`, `cmd` `TestPanelRemoteLeavesTheUsersProxy`, `internal/doctor` `TestPanelRemoteLine` | Go |
| A stale `panel.json` never ends another process (not `panel serve`, or started later) | `internal/panel` `TestStopLeavesAReusedPID`, `TestStopEndsAServerThatHangs` | Go |
| `panel remote` waits for a slow Tailscale and never restarts the panel for it | `internal/panel` `TestGoRemoteWaitsForASlowTailscale` | Go |
| A change to the guard's lists made in the panel reaches the user once, from Claude Code | panel `TestGuardChangeLeavesNotice`, hook `TestGuardNoticeOnce` | Go |
| Each page says what it is; hiding it is remembered | `TestIntroHideAndShow`, `TestIntroAnchors` (the guide's anchors exist) | Go |
| Going back to a version asks, and warns about the guard | `TestVersionsPage` | Go |
| Cut-off sessions from Today; Sessions out of the menu | `TestSessions` | Go |
| The Backup page: set up (own repository, GitHub), back up now, last copies | `TestBackupPage`, `TestBackupSetupWithoutGitHub`, the browser check | Go, CI |
| What each copy changed; going back to a copy (box and name, undone by going back again, local only) | `internal/backup` `TestCopiesChangesAndGoingBack`, `TestGoBackOnlyToACopy`, `TestGoBackRefusesNotesNotValid`, panel `TestBackupGoBack` | Go |
| The shared notes, the profile and the names of the secrets in a repository of their own (`backup setup --shared`): two computers join and merge note by note, a new one never blanks the profile, the same note changed on both stops and is named, the start of a session brings what is new without pushing and survives a repository gone, the default space's backup stops carrying them; doctor and the Backup page say how it went | `internal/backup` `TestSharedBetweenTwoMachines`, `TestSharedJoinWithNotesOfItsOwn`, `TestPullShared`, `TestSharedLeavesTheSpaceBackup`; `internal/hook` `TestSessionStartPullsShared` | Go |
| Repositories and Today run none of a repository's own programs (fsmonitor, clean, process and required filters, included or per worktree); the user's own filters still run | `internal/repostat` `TestReadRunsNoProgramOfTheRepository`, `TestReadKeepsTheUsersFilters` | Go |
| A note with a line of millions of `>` ends, quotes stop at 16 levels | `internal/panel` `TestMarkdownQuoteDepth`, `FuzzMarkdown` | Go |
| Every form fits in the body the panel reads, in any script; past it, a page that says so | `internal/panel` `TestFormsFitTheBody`, `TestWritesNeedTheirOrigin` | Go |
| A problem report leaves out this computer's name and Tailscale names; a placeholder is never replaced again | `internal/panel` `TestRedact`, `TestRedactPlaceholdersStay`, `internal/doctor` `TestPanelRemoteLine` | Go |
| Typing in a form keeps the panel running (`/alive`); the pages' check for changes does not | `internal/panel` `TestAliveCountsAsUse`; the browser check | Go, CI |
| From another device (access, the switch) | `TestRemoteAccess`, `TestRemoteSwitchInPlace` and the others | Go |
| Firefox | `panel-browser-check.py firefox` | by hand, before a release |
| Safari for real (every page, its stylesheet, a capture) | `scripts/mac-check.py`, through safaridriver | CI: macOS |

## When something is missing

| Case | Covered by | Where |
|---|---|---|
| No backup set up | `scripts/faults-check.py`, `cmd` `TestSaysThereIsNoBackup` | CI: Linux, macOS, Windows |
| A repository `augmented-brain-<space>` with notes in it (another computer's backup) is never used for a new backup: `-<computer>` instead, or nothing when both are taken | `internal/backup` `TestGitHubRepoLeavesAnotherBackupAlone`, `TestRepoNames`, panel `TestBackupSetupLeavesAnotherBackupAlone`, `faults-check.py` (a pretend gh with both taken) | Go, CI |
| No gh, gh not logged in: the login started for the person, its code from Claude (online and offline) and on the Backup page | `faults-check.py` (a pretend gh), `internal/backup` `TestGitHubRepo`, `TestGitHubRepoStartsLogin`, `TestStartLogin`, `TestStartLoginFails`, panel `TestBackupSetupGitHubLogin`; against the real GitHub only by hand (the code shows up; accepting it needs an account) | CI, Go |
| No GitHub account (GitLab, a server) | `internal/backup` (bare repositories as remotes) | Go |
| No git | `faults-check.py` | CI |
| No network, a remote that is gone or hangs | `faults-check.py`, `internal/backup` `TestBackupGivesUpOnAHangingRemote`, `TestBackupDoesNotWaitForeverForAnother` | CI, Go |
| No Claude Code | `faults-check.py`, `cmd` `TestInitWarnsWithoutThePlugin` | CI, Go |
| No Tailscale | `faults-check.py`, `internal/tailnet` `TestMissing` | CI, Go |
| No keychain, or one that does not answer | `internal/keyring` `TestClassify`, `cmd` `TestRestoreNamesTheSecrets` | Go |
| A locked Linux keychain (no desktop, after a reboot): never "missing", said at every session start, in `doctor`, the Secrets page, `restore` and Telegram, with the line that opens it | `internal/keyring` `TestReadLocked`, `TestCheckFallsBackToGdbus`, `TestLockedError`; `internal/session` `TestContextKeychainLocked`; `internal/doctor` `TestKeychainCheck`; `internal/panel` `TestSecretsPageLocked`; `cmd` `TestRestoreNamesTheSecrets`. Against a real gnome-keyring, locked and opened: by hand in a private D-Bus (`dbus-run-session`) | Go; by hand |
| A locked macOS keychain: no password dialog, never "missing" | `scripts/mac-check.py` (only the secret's attributes are read, which needs no unlocking) | CI: macOS |
| No systemd, no launchctl, no Task Scheduler | `faults-check.py` (Linux, macOS), `internal/remote` `TestInstallErrors`, `TestLaunchdErrors`, `TestTasksErrors` | CI, Go |
| A configuration that does not load | `faults-check.py`, `cmd` `TestConfigRestoreFixesABrokenConfig` | CI, Go |
| `guard.toml` that does not load | `internal/hook` `TestPreToolUseGuardFile` | Go |
| Notes that cannot be written | `faults-check.py` (Unix) | CI |
| A full disk | not covered: writes go through a temporary file and a rename, so a failed write leaves the old note | — |

## The documentation

| Case | Covered by |
|---|---|
| Links and anchors, Spanish pages link Spanish guides | `cmd` `TestDocLinks` |
| Every guide in both languages, same headings and examples | `cmd` `TestGuidesInBothLanguages` |
| Every guide in the sidebar and in both READMEs | `cmd` `TestGuidesInTheSidebar`, `TestReadmesLinkEveryGuide` |
| Every example is a real command with real flags | `cmd` `TestDocExamples` |
| The website's pages match the guides | CI, `privacy` job |
| The help skill carries every guide in both languages, its links lead to files it carries, its description fits | `internal/claudecode` `TestHelpSkillCarriesTheGuides`; CI, `privacy` job (generated copy up to date) |
| Claude uses the help skill by itself for a question, and `/brain:help` proposes one step | by hand: `claude -p --plugin-dir plugin --allowedTools Skill "<question>"`; in Claude Desktop, by the user before a release |
| What the guides claim is true | by hand: a page-by-page review against the code before a release |

## The pass on a real Mac

What only a person on a real Mac can see. There is no Mac to do it on for now (decided on
9-nov: macOS is covered by CI), so these are written as
[known limitations](../docs/guide/limitations.md#macos) until someone does:

1. Install with the terminal, answering the questions; then download the program with a
   browser, open it from the Finder and see that "Open Anyway" works (`mac-check.py`
   already checks what Gatekeeper says, and that it runs from Terminal).
2. Open a real Claude Code session: the guard stops a push, the session start loads.
3. Claude Desktop installed by the installer, and Tailscale with `panel remote`.
4. Switch the network off: `backup`, `update` and `panel remote` say so and leave nothing
   half done.
5. `augmented-brain remote install` with a signed-in Claude: the session shows up in
   claude.ai, and comes back after logging out and in again, and after a reboot and a
   login (`remote-check.py` covers the rest with a pretend claude).
6. Open the panel in Safari and look at the console: safaridriver cannot read it, so
   `mac-check.py` checks the pages load whole, not that the console is quiet.

A locked keychain and Safari loading every page are no longer here: `mac-check.py` checks
them on every pull request.
