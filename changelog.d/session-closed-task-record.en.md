- **Closing a task leaves no session on record when Claude is slow to end it.** The
  stop now waits for the session's process before taking it out of Claude's lists. If
  Claude keeps the session (its worktree has changes not committed), the record goes
  anyway and the log says why, in Claude's words. A session that still runs stays on
  record, and the next session started tries again.
- **`session list` no longer offers `session start` for a parked or closed task.** It
  says the stop did not finish, and gives the `session stop` that finishes it.
