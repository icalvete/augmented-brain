- **After an update, a task's session no longer ends up with augmented brain
  disconnected.** `update` used to stop the old server of a session that
  `session start` opened, and Claude does not start it again in the background. Now
  that session keeps the old one, which still works, and `update` names it with the
  command that restarts it. `session restart <task>` restarts it even when Claude
  shows it as "done", which Claude says of a session that only finished its answer.
