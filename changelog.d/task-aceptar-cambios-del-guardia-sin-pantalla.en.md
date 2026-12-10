- **Claude can no longer get the panel's address by removing a variable.** `augmented-brain
  panel` and `panel remote` hid the address from Claude only through the `CLAUDECODE`
  variable, and `env -u CLAUDECODE` printed it. The guard now denies removing, changing or
  emptying that variable, and the panel also looks for a `claude` process among the
  programs that started it.
