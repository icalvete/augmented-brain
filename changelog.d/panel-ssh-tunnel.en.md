- **Over SSH, `augmented-brain panel` prints the tunnel command too.** When the browser
  does not open (`--no-browser`, a computer with no screen) and you are connected by SSH,
  it prints the `ssh -N -L …` command to run on your own computer, with the machine's
  public address when it has one, so the address it gives opens there.
