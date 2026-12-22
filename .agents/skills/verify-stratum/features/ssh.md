# Interactive terminal

`stratum ssh` opens a session on one machine with the operator's own ssh
client. The kit asks the machine's origin for the ssh_config block it
already hands out to a client link, writes that block to a file of its
own, and runs the system `ssh` against it with the operator's own stdin,
stdout and stderr. The terminal is the operator's ssh process: stratum
owns no pty, no session and no multiplexer, and the session ends when
that process ends.

## Sub-features

- `print` the origin's ssh_config block goes to stdout instead of a
  session.
- `session` ssh connects and inherits the operator's terminal.
- `exit-code` ssh's exit code is stratum's exit code.
- `options` the operator's own options after `--` reach ssh unchanged.
- `no-verb` an origin that declares no `ssh-config` verb is refused by
  name.
- `no-machine` a machine that is not in the fleet is refused.
- `bad-flags` a flag without a value is refused before any origin runs.

## How to get to it (user POV)

- `stratum ssh [dir] --host NAME`
- `stratum ssh [dir] --host NAME --print`
- `stratum ssh [dir] --host NAME -- -L 8080:localhost:3000`

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run. The fixture's config carries a second
  origin of type `ssh` (`config/origins/ssh` copied into
  `$FIXTURE/origins/`), and a machine `remotebox` on it. The `testbox`
  machine stays on the `local` origin, which declares no `ssh-config`
  verb, so the refusal path is driven by the same fixture.

Recipe (`scripts/verify-ssh.sh`):

- **Print.** `stratum ssh "$FIXTURE" --host remotebox --print`. Exit code
  `0`. Stdout holds the block, with `Host remotebox` and
  `HostName remotebox` in it. Stderr holds no `stratum:` line.
- **No verb.** `stratum ssh "$FIXTURE" --host testbox --print`. Exit code
  `1`. Stderr says the origin `does not support the "ssh-config" verb`.
  Stdout holds no `Host ` line.
- **No machine.** `stratum ssh "$FIXTURE" --host nope --print`. Exit code
  `1`. Stderr says `no machine named`.
- **Bad flags.** `stratum ssh "$FIXTURE" --host`. Exit code `1`. Stderr
  says `--host needs a value`.
- **Session.** `stratum ssh "$FIXTURE" --host remotebox -- -o
  BatchMode=yes -o ConnectTimeout=5`. Exit code `255`, the exit code ssh
  itself gives. Stderr holds ssh's own `ssh: ` line. Stdout holds no
  `Host ` line.

## Gotchas

- The `--` separator is what keeps an ssh option that starts with a dash
  out of stratum's own parser. Without it, `-- -L 8080:...` would be
  read as a stratum flag.
- The options are placed BEFORE the destination. That is where ssh reads
  its own options from; the same word after the destination would be a
  remote command, and a remote command is `stratum exec`'s job, not this
  verb's.
- `-F` means the operator's own `~/.ssh/config` is not read. `--print` is
  the escape hatch: it hands the block over so the operator can use it
  as they please.
- The block is written `0600` into a temporary directory that is removed
  when ssh exits.
- The alias inside the block is not always the machine name - an origin
  may prefix it - so the session connects to the `Host` the block names,
  not to the name that was asked for.
- The kit does not check that the machine is reachable. ssh does that,
  and ssh's exit code is what stratum reports.
- No real host is reached in this pass. The `ssh` origin's `ssh-config`
  prints the block out of the machine's own settings, and the session
  case ends with a host name that does not resolve.
