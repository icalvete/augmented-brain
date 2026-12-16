# On a server without a desktop

[Leer en español](server.es.md)

augmented brain can live on a machine you never sit at: a rented server (a VPS), or a
computer at home that is always on. Your notes and your sessions stay there, and you
work on them from Claude Desktop, [claude.ai/code](https://claude.ai/code) or your phone.
Close the laptop and the sessions keep going.

This page sets up such a machine by hand, from an empty Ubuntu or Debian server, with an
example from start to end. If your machines are set up with Puppet, a module does the
part that needs root: see [On a server managed by Puppet](puppet.md).

## What you need

- A Linux server with systemd, such as Ubuntu or Debian, that you reach over SSH.
- An ordinary user on it, not root, who can use `sudo`. The installer refuses to run as
  root.
- Your Claude account, the same one you use on your laptop.

## What needs root, and what does not

Three things need an administrator, once:

- **A keychain:** on a machine with no desktop, nothing provides one. augmented brain
  keeps secrets, such as Telegram's session or the names of your tokens, in the system
  keychain. Three packages give one: `gnome-keyring`, `libsecret-tools` and
  `dbus-user-session`.
- **Linger:** a user's services normally run only while that user is logged in. Linger
  keeps them running after a reboot, with nobody logged in. Remote access needs it.
- **Tailscale,** only if you want it: a private network between your devices, so the
  panel opens on your phone without opening the server to the internet.

Everything else is yours, with no password: the program, Claude Code, signing in, your
spaces and remote access.

## An example: a VPS you work on from your laptop

Sam rents a small Ubuntu server, `vega.example.com`, with a user `sam`. Sam wants the
notes and the sessions there, always on, and to work on them from Claude Desktop on a
laptop and from a phone.

### 1. The packages

In an SSH session on the server:

```bash
ssh sam@vega.example.com
```

```bash
sudo apt-get update && sudo apt-get install -y git curl gnome-keyring libsecret-tools dbus-user-session
```

`dbus-user-session` takes effect at the next login: close the SSH session and open it
again.

### 2. The program and Claude Code

The usual installer, with one setting: `AB_NO_DESKTOP=1`, so it does not offer the
desktop app, which is no use on a server.

```bash
curl -fsSL https://github.com/icalvete/augmented-brain/releases/latest/download/install.sh | AB_NO_DESKTOP=1 sh
```

It installs Claude Code and the program in `~/.local/bin`, adds that folder to the PATH,
and creates your spaces in `~/augmented-brain`: `personal` and `work`. It first asks
your language, then before each install; it also offers gh, GitHub's program, which
makes the backup. See [Install](install.md).

### 3. Sign in to Claude

At the end, the installer offers to open Claude in your work space. Say no: remote
access starts in the personal space, so sign in there. Open a new SSH session (so the
new PATH is in force) and run:

```bash
cd ~/augmented-brain/personal && claude
```

Claude shows a link: open it in any browser, on the laptop or the phone, and sign in.
Accept "trust this folder". Then `/exit`. Do not skip this step: without it, remote
access cannot work.

### 4. Create the keychain

The first time, this command creates the keychain with the password typed; after that,
it opens it. It asks for the password without showing it:

```bash
read -rsp 'Keychain: ' P; echo; printf '%s' "$P" | gnome-keyring-daemon --unlock --replace --components=secrets --daemonize; unset P; augmented-brain keychain
```

It prints a couple of lines, such as `Replacing daemon…` and `GNOME_KEYRING_CONTROL=…`:
that is normal. `gnome-keyring-daemon` says the same with a wrong password, so the line
ends with [`augmented-brain keychain`](commands.md#augmented-brain-keychain), which says
whether the keychain opened. If it says it is locked, the password was not the right one:
run the line again.

Choose a password just for this keychain, and keep it in your password manager: it is
needed after every reboot, and also when the keychain's program stops and comes back
locked, which can happen without a reboot. Never make a new keychain to get out of a
locked one: a new keychain loses every secret the old one holds. Keep a copy of your
secrets somewhere else too, such as your password manager.

While the keychain is closed, augmented brain does not take a secret for missing: every
new Claude session, `doctor`, `restore` and the panel's Secrets page say it is locked,
with the line that opens it. A session that is already running hears it before each
answer, and you see it in its window.

### 5. Your spaces

Sam starts from nothing, so the spaces the installer made are enough. Coming from another
computer with a backup, bring each space back instead:

```bash
augmented-brain restore https://github.com/sam/augmented-brain-personal.git
```

`restore` names what it did not bring, such as the guard's lists and the secrets this
keychain lacks, each with the command to store it. See [Backup and restore](backup.md).

### 6. Linger

Once, with your own user name:

```bash
sudo loginctl enable-linger sam
```

### 7. Remote access

So that Claude Desktop and the phone reach the server's sessions:

```bash
augmented-brain remote install
```

It starts a service for your default space, `personal`, and names any folder Claude
does not trust yet: open `claude` there once and accept, as in step 3. To reach `work`
too, list both spaces in `remote.toml` and install again: see
[One door per space](remote.md#one-door-per-space). Then check it:

```bash
augmented-brain remote status
```

It shows, for each space, the service, the folder's trust and linger, and the
environment's name, such as `vega-personal`. On the laptop, in Claude Desktop (Code tab)
or at claude.ai/code, Sam picks that environment and starts a session. See
[Remote access](remote.md).

If the environment does not show up, look at the service's own log. "You must be logged
in" there means step 3 is missing: sign in, and the service tries again by itself.

```bash
journalctl --user -u augmented-brain-remote-personal -n 20
```

### 8. The panel

A server has no browser. From an SSH session:

```bash
augmented-brain panel --no-browser
```

It prints the address and the SSH tunnel command to run on the laptop. Start the tunnel
first and leave it running, then open the address in the laptop's browser: it works
once, within 2 minutes. If the time runs out, run `panel --no-browser` again for a new
one. With Tailscale, `augmented-brain panel remote` opens it for the phone
too. See [The panel from another device](panel-remote.md).

### 9. Tailscale, if you want it

From Tailscale's own instructions for Ubuntu, then joining your tailnet:

```bash
curl -fsSL https://tailscale.com/install.sh | sh
```

```bash
sudo tailscale up
```

In Tailscale's admin console, turn off **key expiry** for the server, or it drops off
the tailnet after 180 days.

### After a reboot

Remote access comes back by itself, thanks to linger. The keychain does not: nobody types
its password at boot on a machine with no desktop. After a reboot, open an SSH session
and run the command of step 4 again. Until you do, every new Claude session tells you,
and so does `augmented-brain doctor`, with a line that does the same. Background sessions started with `claude --bg` do
not come back either: resume them from their folder.

## Good to know

- **Over SSH with no terminal** (`ssh vega.example.com augmented-brain doctor`), the
  program is not found: on Ubuntu, `~/.bashrc` stops early in a shell that is not
  interactive, before the line that adds `~/.local/bin`. Call it as
  `~/.local/bin/augmented-brain`. Even so, `doctor` run that way says Claude Code is
  missing, for the same reason: check it from an interactive session (`ssh -t`).
- **Updates** are as on any machine: Claude Code and augmented brain update themselves.
- **Keep it safe:** remote access is a permanent door to the server for whoever gets into
  your Claude account. Read [Keep it safe](remote.md#keep-it-safe) before you leave it
  open.
- **Check everything at once** with `augmented-brain doctor`.
