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
