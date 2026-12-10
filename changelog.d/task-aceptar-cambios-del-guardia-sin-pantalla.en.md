- **Claude can no longer get the panel's address by removing a variable.** `augmented-brain
  panel` and `panel remote` hid the address from Claude only through the `CLAUDECODE`
  variable, and `env -u CLAUDECODE` printed it. The guard now denies removing, changing or
  emptying that variable, and the panel also looks for a `claude` process among the
  programs that started it.
- **A session a program starts no longer accepts the guard's lists.** A session opened by
  `augmented-brain session start` (or any `claude --bg`) took lists changed outside the
  panel as the ones you had seen, so a session that changed them and then started another
  had them accepted. Now only a session you open takes them.
