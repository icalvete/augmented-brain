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
