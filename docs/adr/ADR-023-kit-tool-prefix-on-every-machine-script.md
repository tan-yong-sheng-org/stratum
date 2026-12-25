# ADR-023: every script the kit runs on a machine carries the kit's tool prefix

## Status

Accepted - 2026-12-25. The change lands with it: `kitPathExport` in
`internal/apply/exec.go`, used by the exec, the component probe, the
component install, the update, the invalidation and the delete.

## Context

A component installs a CLI on the machine. The kit's own install scripts
put it in `$HOME/.local/bin` (codex lands at `/root/.local/bin/codex`),
some in `$HOME/.bun/bin`, some in `$HOME/.magpie/bin`. The machine's own
PATH stops at `/usr/bin`: a login shell on a bare machine carries none of
those directories.

So a command that named a tool a component installed was not found:

```
$ stratum session input 8d7c85746742 --holder 7dabf318a27e15c8 --json "reply with the single word pong"
[ok] session 8d7c85746742 input
exit code 127
codex: command not found
```

The session was open, the agent was installed, the input reached the
machine - and the program was not on PATH. Five of the six scripts the kit
runs on a machine already carried the prefix as a literal; the exec did
not, and the exec is the path a session input and the MCP `exec_command`
tool both take. The literal had been copied five times, so a change to the
prefix had to be made five times, and one of them was missed.

## Decision

One constant holds the prefix:

```go
const kitPathExport = `export PATH="$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH"`
```

It is prepended inside the command string, not set on the origin call, so
it survives the login shell an origin may open around the command and it
travels with the command to the machine. Every script the kit runs on a
machine carries it: the exec (`exec.go`), the component probe
(`context.go`), the component install (`component.go`), the update
(`update.go`), the invalidation (`invalidate.go`) and the delete
(`delete.go`).

The exec builds one shell string, so the export is the first thing in
that string.

## Consequences

- A command that names a kit-installed tool now finds it. Measured after
  the change on a Sandscale machine: `stratum exec --host
  goal-test-browser -- which codex` answered `/root/.local/bin/codex`.
- The prefix goes on every command, including one that names no kit tool.
  It only prepends three directories to PATH.
- The kit still puts nothing in the machine's system PATH: the prefix
  lives in the script, so nothing outside the kit's own commands sees it.
  The bare-runtime rule of ADR-016 stays intact.

## Alternatives

- Put the tools in `/usr/local/bin`. Rejected: it changes the machine
  outside the kit's own commands, and ADR-016 keeps the runtime bare.
- Let the operator put the directories on PATH in the machine's shell
  profile. Rejected: the profile is the machine's, the tool prefix is the
  kit's, and the kit cannot count on the operator knowing which
  directories a component install used.
- Ask the origin to set PATH. Rejected: it moves the fix into every
  adapter, and the adapters are vendor code.
