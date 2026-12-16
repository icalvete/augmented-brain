# On a server managed by Puppet

[Leer en español](puppet.es.md)

If your machines are set up with Puppet, augmented brain can be too. The module
[icalvete/puppet-augmented_brain](https://github.com/icalvete/puppet-augmented_brain)
prepares a Linux machine without a desktop (a server, a VPS) for one person: what needs
root, and the programs, installed once in that person's home. What only a person can do,
like signing in, is left to them, and this page goes through it.

It is for people who already use Puppet. Without it, the same server is set up by hand:
see [On a server without a desktop](server.md).

## What the module does

One class, `augmented_brain`, with the user as its only required parameter. Each part can
be turned off with its parameter.

- **A keychain:** `gnome-keyring`, `libsecret-tools` (the `secret-tool` command) and
  `dbus-user-session`, so augmented brain can keep secrets on a machine with no desktop.
- **gh and glab**, GitHub's and GitLab's programs: gh from GitHub's own apt repository,
  glab from one release, checked by its sha256.
- **Tailscale**, from its own apt repository, running.
- **Linger** for the user: their services start when the machine starts, with nobody
  logged in. [Remote access](remote.md) needs it.
- **Claude Code and the augmented brain program** in `~/.local/bin`, as that user, with
  their own installers, once. Both update themselves afterwards, so the module pins no
  version. The program is installed without setting anything up: no space is created.

Every parameter, with its default, is in the module's
[README](https://github.com/icalvete/puppet-augmented_brain#readme).

## What it leaves to you

- **Signing in to Claude Code.**
- **Your spaces:** new ones with `augmented-brain init`, or yours from a backup with
  `augmented-brain restore`.
- **The keychain itself:** creating it with a password, and opening it after every
  reboot. Nobody types that password at boot on a machine with no desktop.
- **Joining your tailnet,** if you use Tailscale: `sudo tailscale up`, and turning off
  key expiry for the machine in Tailscale's admin console, or it drops off after 180 days.

## An example: a VPS you work on from your laptop

Lucía rents a small server, `atlas.example.com`, managed by her Puppet. She wants her
notes and her sessions there, always on, and to work on them from Claude Desktop on her
laptop and from her phone.

### 1. The node

In her Puppet code, next to the rest of the node:

```puppet
node 'atlas.example.com' {
  class { 'augmented_brain':
    user => 'lucia',
  }
}
```

The user must exist already: the module does not create it. On the next Puppet run the
machine has everything in the list above.

### 2. Sign in to Claude

She opens an SSH session as `lucia` and starts Claude once:

```bash
ssh lucia@atlas.example.com
```

```bash
claude
```

Claude shows a link to sign in from any browser. Then `/exit`.

### 3. Create the keychain

The first time, the same command creates the keychain with the password she types; after
that, it opens it. It asks for the password without showing it:

```bash
read -rsp 'Keychain: ' P; echo; printf '%s' "$P" | gnome-keyring-daemon --unlock --replace --components=secrets --daemonize; unset P; augmented-brain keychain
```

The last part, `augmented-brain keychain`, says whether it opened: with a wrong password,
it says it is still locked. While it is closed, augmented brain does not take a secret
for missing: `restore` and the panel's Secrets page say they could not ask the keychain.

### 4. Her spaces

She already had augmented brain on her laptop, with a backup, so she brings each space
back:

```bash
augmented-brain restore https://github.com/lucia/augmented-brain-personal.git
```

`restore` names what it did not bring, such as the guard's lists and the secrets this
keychain lacks, each with the command to store it. See [Backup and restore](backup.md).
Starting from nothing instead, it is `augmented-brain init`.

### 5. Remote access

So that Claude Desktop and the phone reach the server's sessions:

```bash
augmented-brain remote install
```

Linger is already on, by the module. What is left is trusting each folder that `install`
names: open `claude` there once and accept. See [Remote access](remote.md). From then on,
in Claude Desktop she picks the environment named after the server and the space, such
as `atlas-personal` (`augmented-brain remote status` shows the name).

### 6. The panel

On a server there is no browser. From an SSH session, `augmented-brain panel --no-browser`
prints the SSH tunnel command that opens the panel from her laptop. With Tailscale,
`augmented-brain panel remote` opens it for her phone too. See
[The panel from another device](panel-remote.md).

### After a reboot

The remote access comes back by itself. The keychain does not: until it is open, nothing
can read a secret. After a reboot, she opens an SSH session and runs the command of
step 3 again. Background sessions she had started with `claude --bg` do not come back
either: she resumes them from their folder.

## Good to know

- **Over SSH with no terminal** (`ssh atlas.example.com augmented-brain doctor`), the
  program is not found: `~/.local/bin` enters the PATH only in interactive shells. Call it
  as `~/.local/bin/augmented-brain`.
- **Updates are not Puppet's.** Claude Code and augmented brain update themselves, the
  same as on any machine. If the machine is rebuilt, Puppet installs them again.
- **On an Arm machine,** set `glab_sha256` for its `.deb`, or turn glab off
  (`glab => false`).
