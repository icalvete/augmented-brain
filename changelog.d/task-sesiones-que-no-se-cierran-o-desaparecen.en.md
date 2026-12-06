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
