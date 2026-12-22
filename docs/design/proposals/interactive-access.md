# Interactive access to a machine

Design proposal. `stratum ssh` hands the operator an interactive terminal
on a machine stratum manages, using the `ssh-config` verb four origins
already implement.

## The gap

`docs/design/capability-matrix.md` marked two rows unsupported when this
proposal was written:

- "An interactive terminal on a machine | unsupported"
- "An interactive terminal a human can type into | unsupported"

They are `partial` now. `stratum ssh` opens a terminal with the operator's
own ssh client, and stratum still owns no session of its own
(`docs/design/implemented/fleet.md`).

The kit has no pty, no termios and no tty. `stratum exec` runs one command
and returns; nothing in the kit holds a shell open for a human. That is
the right boundary for the agent-facing surface - an agent wants a command
and its output, not a terminal - but it leaves the operator with no path to
a machine the fleet manages.

The pieces are already there. Four origins declare the `ssh-config` verb
(altare, instabox, sandscale, ssh) and the kit already calls it, for
client linking: `internal/apply/clienthash.go` asks the origin for the
block and hands it to a client plugin. The block is exactly the operator's
entry point into the machine. Nothing reads it for a human.

## The contract

```
stratum ssh [dir] --host NAME [--print] [-- SSH ARG...]
```

- The machine's origin is asked for its `ssh-config` block.
- The block is written to a temporary file with mode 0600 and the system
  `ssh` is run against it with `-F`, inheriting stdin, stdout and stderr.
  The terminal is the operator's own tty: stratum is not in the byte path
  and holds no session.
- `--print` writes the block to stdout instead of connecting.
- Arguments after `--` go to `ssh` unchanged, so a port forward
  (`-L 8080:localhost:3000`) reaches a service on the remote machine.
  They are placed before the destination, and a bare word after `--` is
  refused: ssh would read it as the destination and the machine would
  become a remote command.
- ssh's exit code is stratum's exit code. A session killed by a signal
  exits 128 plus the signal number.
- An origin without the `ssh-config` verb is refused by name. The `local`
  origin is one of them: it has no ssh entry point, and stratum does not
  invent one.
- The block is rebuilt from an allow-list of the directives a plain
  terminal needs, and a block that carries a directive which runs a
  command or loads another config is refused rather than trimmed. The
  `Host` alias is validated as a plain name. The reasoning and the list
  are in `docs/design/implemented/fleet.md`.

## What it is not

- Not a pty layer, not a session manager, not a multiplexed terminal.
- Not a change to `stratum exec`, which stays one-shot and
  non-interactive.
- Not a new origin verb, not a new plugin axis, not a config format
  change, not a new lifecycle state.

## Alternatives

1. **A `shell` origin verb and a pty in Go.** The kit would own the
   terminal: a new contract verb, adapter code in every origin, a pty
   dependency, and stratum in the byte path of every keystroke. The
   operator's own ssh client already does this well.
2. **tmux inside the machine, `stratum exec` to attach.** Keeps the
   terminal out of the kit, but needs tmux on every host, and the operator
   has to know the session name. This is the answer for a session that
   must outlive the command that started it, which is a different
   capability than an interactive shell.
3. **The herdr client** (`config/clients/herdr-app`) already links a remote
   machine into the operator's herdr app. That is a better experience for
   an operator who runs herdr and it needs no new code - but it is a
   third-party app rather than a stratum path, and it carries no port
   forward.
4. **Print the block and let the operator run ssh themselves.** The
   cheapest thing that works, and `--print` is exactly that. It costs one
   copy-paste per session.

## Trade-offs

- `-F` means the operator's own `~/.ssh/config` is not read, so a host
  that resolves only through that file does not resolve. `--print` is the
  escape hatch: the operator merges the block into their own config.
- The block is written to disk while ssh runs. It names the identity file
  and can carry whatever the vendor's own CLI put in it, so it is written
  0600 into the temp directory and removed when ssh exits. A signal that
  reaches stratum is passed on to ssh and waited for, so the file is
  removed however the session ends.
- The block is the origin's control-plane answer, and ssh runs a
  `ProxyCommand` through the shell, so the kit rebuilds the block from an
  allow-list and refuses a block that carries a command. The cost is that
  `altare` and `sandscale`, whose blocks depend on a `ProxyCommand`, are
  not reachable through this verb: the operator uses the origin's own
  client, or passes their own `-o ProxyCommand=...` after `--`.
- The kit does not check that the machine is reachable. ssh does that, and
  its message is the useful one.
- Nothing here makes a session survive the command that opened it. That is
  tmux's job, and it is not this proposal.
