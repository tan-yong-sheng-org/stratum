# What is implemented: `stratum ssh` and `stratum mcp`

Two CLI verbs reach one machine without the fleet dashboard: `stratum ssh`
opens an interactive terminal with the operator's own ssh client, and
`stratum mcp` serves the machine tools to an MCP client over stdio. The
fleet context they sit in - origins, verbs and credentials - is in
[fleet.md](fleet.md); the one-command and the drift checks are in
[fleet-exec.md](fleet-exec.md).

## `stratum ssh`: an interactive terminal (2026-12-23)

`stratum ssh [dir] --host NAME [--print] [-- SSH OPTION...]` opens a session
on one machine with the operator's own ssh client. The kit asks the
machine's origin for the ssh_config block it already hands out to a client
link, writes that block to a file of its own, and runs the system `ssh`
against it with the operator's own stdin, stdout and stderr.

The shape is the origin contract the kit already had. `ssh-config` is a
verb three origins already declare (`instabox`, `sandscale`, `ssh`), so
no origin gains a verb, no plugin axis appears and no config format
changes. A machine whose origin does not declare `ssh-config` is
refused with the origin's name in the message, the same way `stratum exec`
refuses an origin without `exec`; the `local` origin is one of those, and
the refusal names it.

What the CLI guarantees:

- The terminal is the operator's ssh process. Stratum owns no pty, no
  termios, no session record and no attach or detach: the session ends
  when ssh ends, and stratum keeps nothing about it.
- `--print` writes the block to stdout instead of connecting. It is the
  escape hatch for an operator who wants the block in their own
  `~/.ssh/config`: that block is what `-F` would have fed ssh.
- ssh's exit code is stratum's exit code. A session that ends with ssh
  exiting 255 exits 255 here too, and a session killed by a signal exits
  128 plus the signal number.
- ssh's own stderr is the operator's stderr, so ssh says why it ended.
  Stratum adds no line of its own to a session that failed.
- The options after `--` go to ssh unchanged, and they are placed BEFORE
  the destination, because that is where ssh reads its own options from.
  The same word after the destination would be a remote command, and a
  remote command is `stratum exec`'s job. A bare word after `--` is
  refused: ssh would read it as the destination, and the machine would
  become a remote command.
- The block is written 0600 into a temporary directory, and that
  directory is removed when ssh exits. A signal that reaches stratum is
  passed on to ssh and waited for, so the file is removed however the
  session ends.
- The alias inside the block is not always the machine name - an origin
  may prefix it - so the session connects to the `Host` the block names,
  not to the name that was asked for.
- The kit does not check that the machine is reachable. ssh does that,
  and ssh's exit code is what stratum reports.
- One-shot commands stay one-shot: `stratum exec` is unchanged, and this
  verb runs no remote command of its own.

What the kit does with the block:

The block comes from the origin's control plane, and the block is written
into a file ssh reads. ssh runs a `ProxyCommand` through the shell, so a
block that carries a command is a command on the operator's machine. The
kit therefore rebuilds the block from an allow-list of the directives a
plain terminal needs - `Host`, `HostName`, `User`, `Port`,
`IdentityFile`, `CertificateFile`, `IdentitiesOnly`, `UserKnownHostsFile`,
`GlobalKnownHostsFile`, `StrictHostKeyChecking`, `UpdateHostKeys`,
`PubkeyAuthentication`, `PasswordAuthentication`,
`PreferredAuthentications`, `BatchMode`, `ConnectTimeout`,
`ServerAliveInterval`, `ServerAliveCountMax`, `Compression`, `LogLevel` -
and drops a directive it does not know.

A block that carries a directive that runs a command, loads another
config, opens a tunnel or hands the environment to the far side is
refused, not trimmed: `ProxyCommand`, `ProxyJump`, `RemoteCommand`,
`LocalCommand`, `PermitLocalCommand`, `Match`, `Include`, `SetEnv`,
`SendEnv`, `LocalForward`, `RemoteForward`, `DynamicForward`,
`IdentityAgent`, `ForwardAgent`. The refusal names the origin, the
machine and the directive.

A block that turns the host key check off is refused the same way, and by
name: `StrictHostKeyChecking` set to `no` (or `off`) accepts whatever host
answers, and a known hosts file of `/dev/null` (or `none`) turns that
source of keys off. The values that keep the check - `yes`, `ask`,
`accept-new` - and a real known hosts path are kept, and no shipped origin
sends anything else. Of those, `accept-new` is the trust-on-first-use one:
it takes the host key the first time it meets a host and refuses a changed
one after that, so the first connection to a host is the one nothing is
checked against yet.

The check runs on the block ssh will read - the directives the kit kept -
and it reads the values the way ssh reads them. The tokenizer follows
OpenSSH: quotes are stripped wherever they sit in a value, so
`/dev/"null"` is the null device and `n"one"` is `none`; a `#` that
starts a value starts a comment and the rest of the line is dropped, so
`yes # the key is checked` is `yes`; a backslash escapes the next
character; the `=` may sit anywhere between the keyword and the value;
and the first occurrence of a directive is the one that counts because
ssh ignores the later ones. Every spelling of a value is therefore read
as the value ssh would read, not as the text the origin wrote.

A known hosts path is resolved before it is judged, the way ssh resolves
it. A leading `~` becomes the operator's home, `%d` becomes that home
and `%%` becomes a `%`, a `~user` path and a `%` token the kit cannot
resolve are refused, a path that walks up out of the directory it names
is refused, and a path that cleans to the null device is refused. The
rule on the value itself is blanket: a known hosts directive that names
the null device or `none` is refused even though the other of the two
files ssh reads would still be there, because the block is the only config
ssh reads and the kit cannot know which source the operator's ssh would
fall back to.

Both paths that hand a block to ssh apply the same host-key rule, so a
block one path refuses is refused by the other. The two paths do not
keep the same directives: the client link path keeps a wider set, because
a `ProxyCommand` is how the machine is reached.

That refusal has a cost worth stating: `sandscale` hands out a block
whose `ProxyCommand` is how the machine is reached, so `stratum ssh`
cannot open a session against that origin. The operator uses the origin's
own client, or passes their own `-o ProxyCommand=...` after `--`. The
`ssh` and `instabox` origins hand out a plain block and are not
affected.

The `Host` alias is validated as a plain name. ssh reads an alias that
starts with a dash as an option, and a wildcard is a pattern and not a
host, so an alias that is neither is refused by name. The client link
path passes the alias on the ssh command line, where ssh reads a leading
dash the same way, so the link path validates the alias the same way.

Files: `cmd/stratum/ssh.go` (the flags, the ssh session and the exit
code), `internal/apply/ssh.go` (the origin call and the allow-list),
`internal/apply/sshconfig.go` (the ssh_config grammar, the host-key
rule and the alias rule both paths share),
`internal/apply/transfer.go` (`machineCtx`, the resolution that
refuses an origin without the verb), `cmd/stratum/main.go` (the verb, the
usage line and the `exitStatus` type that carries a code out of the CLI).
Design: `docs/design/proposals/interactive-access.md`.

Verified: unit tests cover the flag parsing, the option order, the block
and its alias, the refusals and the failure messages.
`.agents/skills/verify-stratum/scripts/verify-ssh.sh` drives the built
binary against the ssh origin in the harness fixture and checks the whole
contract end to end (26 checks): the printed block, the refusal of an
origin without the verb, the refusal of a machine that is not in the
fleet, the refusal of a block that carries a command, the refusal of a
bare word after the separator, and a session against a fake ssh client
that records the command line, the mode of the config file and its
removal, and exits with a code of its own.

## `stratum mcp`: the machine tools over stdio (2026-12-22)

`stratum mcp [dir] [--host NAME]...` serves stratum's machine work to an MCP
client over stdio. It speaks newline-delimited JSON-RPC 2.0 on stdin and
stdout, and it is hand-rolled: the official MCP Go SDK would pull in a
dependency this repository does not carry, and the protocol a client needs
here is small enough to read in one file.

stdout is the protocol channel and nothing else. Every diagnostic, a
config the server refuses to serve included, goes to stderr, so a client
that reads stdout as JSON-RPC never meets a stray line.

The seven tools are the fleet's machine use, and each one is backed by an
origin verb that already exists: `list_machines` (no verb), `exec_command`
(`exec`), `read_file` (`pull`), `write_file` (`push`), `port_url` (`url`),
`start_machine` (`start`) and `stop_machine` (`stop`).

The tool list is filtered by the scope. A tool is offered only when every
machine in scope that takes part declares the verb it needs, so a client
never sees a tool the fleet cannot run. A machine with no origin, or one
whose origin plugin is not loaded, does not take part: stratum cannot
reach it, so it decides nothing. `--host` repeats: naming two machines
scopes the server to those two, and naming the same machine twice still
serves it once. Without the flag, the scope is every machine in the
config document.

What the tools promise:

- stdout, stderr and the remote exit code stay apart, and a command that
  fails or times out comes back as a tool result with `isError` set, not
  as a protocol error. A tool the scope cannot run is the same kind of
  answer: a result that names the missing verb.
- A timeout is its own outcome: the answer says the command timed out
  after its limit, and the exit code line reads -1.
- Output is bounded at 64 KiB per stream, with the same truncation marker
  the CLI writes.
- Every tool carries an output schema, and a tool that answers comes back
  with structured content next to the text: the exit code, the stdout and
  the stderr of a command, the bytes of a file, the machines of the
  fleet. The text stays the same for a client that reads only the text.
- Every tool states its annotations, because the protocol reads an absent
  hint as the risky value: the reads are read-only, the calls that reach
  a machine are open-world, and the tools that can take something away
  are destructive. A tool that runs an arbitrary command and a tool that
  overwrites the file at a path are destructive, because neither only
  adds.
- `read_file` carries text only. A file that is not UTF-8 is refused, and a
  file longer than 256 KiB is trimmed to 256 KiB with a marker that names the
  file's real size. The pull brings back at most 1 MiB, so a file over that
  comes back as its first 1 MiB. The binary check runs on the answer, not on
  the whole file: a file that is text where the answer stops and binary after
  it is still a text file to the caller.
- `write_file` carries text only. Content that is not UTF-8 or is over
  1 MiB is refused before the origin is called, and the file is written
  without the executable bit.

Files: `cmd/stratum/mcp.go` (the flags and the config it serves),
`internal/mcp/server.go` (the JSON-RPC loop, the handshake and the
errors), `internal/mcp/tools.go` (the seven tools and the scope rules),
`internal/apply/transfer.go` (the push and pull helpers the file tools
use).

Verified: `internal/mcp/server_test.go` drives the server over an
in-memory config and a fake origin, and checks the handshake, the
notification rule, the malformed-message path, the tool filter, the scope
refusal, the exec round trip and the file round trip, the read cap, the
truncation marker and the binary refusal. The live check is
the repo's own config: `stratum mcp config` answers the handshake and
lists four of the seven tools, `list_machines`, `exec_command`,
`read_file` and `write_file`. The three that are missing need a verb the
fleet does not have in common: `dev-box` and `build-runner` run on the
instabox origin, which declares `url`, `start` and `stop`, but `laptop`
runs on the local origin, which declares `exec`, `push` and `pull` and
not those three. A tool is offered only when every machine in scope
declares the verb, so the laptop is what drops them.
