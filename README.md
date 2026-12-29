# stratum

Manage a fleet of coding-agent hosts from one configuration.

`stratum` describes what should be on each machine and makes it so. It
replaces a bash kit (`remote-agent-bootstrap`) that did the same thing in
shell; this is the Go rewrite of it.

## Supported hosts

stratum manages Linux hosts only, and the kit ships only apps that run
on Linux. A component whose upstream publishes no Linux build is not
shipped. See
[docs/adr/ADR-014-linux-only-hosts.md](docs/adr/ADR-014-linux-only-hosts.md).

## The shape

Three plugin axes, named for **where the code runs**:

| Axis | Directory | Question it answers |
|---|---|---|
| Origins | `config/origins/` | How does a machine come to exist, and how do I reach it? |
| Components | `config/components/` | What is on the target host? |
| Clients | `config/clients/` | What on my laptop points at a host? |

A fourth, data-only axis sits beside them: **stacks** (`config/stacks/`).
A stack is a named preset that contributes machines, and the components,
clients and settings they carry. It is switched on by `[stacks] enabled` in
`config.toml` and expands into ordinary machine declarations at load time,
so nothing downstream changes. See
[docs/design/proposals/stacks.md](docs/design/proposals/stacks.md).

Five component kinds, discriminated by `kind` in `component.toml`:

| Kind | Meaning | Example |
|---|---|---|
| `install` | Put a program on the host | `magpie`, `t3`, `tailscale` |
| `agent` | An install that also declares an agent contract | `pi` |
| `sync` | Make a tree on the host match a source | `dotfiles` |
| `configure` | Mutate another program's settings | `magpie-agent-routing` |
| `package` | Let an agent install an artifact into itself | `pi-packages` |

Naming trap: `agent` in a component `kind` means a coding-agent
contract (pi, codex); `agent-browser` is an `install` component that
happens to have "agent" in its name.

## Verbs

```
stratum config validate [dir]      check the config directory
stratum config show [dir]          print the resolved fleet
stratum plan [dir] [--host NAME]   print the ordered deploy steps
stratum apply [dir] [--host NAME]  execute the deploy steps
stratum delete [dir] --host NAME   delete a remote machine
stratum graph [dir] [--host NAME]  print the ordered component graph
stratum status [dir] [--host NAME] [--live] fleet status and what to run next
stratum inventory [dir]            declared machines against the provider account
stratum doctor [dir] [--host NAME] check config, tools, secrets and machines
stratum start [dir] --host NAME | --all   power on existing machines
stratum stop [dir] --host NAME | --all    power off machines (asks first)
stratum exec [dir] --host NAME -- COMMAND [ARG...]  run a command on one machine
stratum web [--addr ADDR] [--session-ttl DUR]  open the local web surface
stratum ssh [dir] --host NAME [--print] [-- SSH OPTION...]  open a terminal on one machine
stratum mcp [dir] [--host NAME]                      serve the machine tools to an MCP client
```

`web` serves the local surface on `127.0.0.1:8790` and prints the URL once,
with a token that is minted for that run and dies with the process. It only
listens on the loopback address. Open the URL it prints, and the first screen
says the one thing to do next.

The fleet directory is the first positional argument, and it must hold a
working fleet: a `config.toml` the schema accepts (it wants a `machines`
table even when the fleet is empty) and the built-in plugins, either in that
directory or through `STRATUM_KIT_DIR`. With no directory, the verb uses the
default config path: `$STRATUM_CONFIG_DIR`, else `$XDG_CONFIG_HOME/stratum`,
else `~/.config/stratum`. The verbs take no `--help`; run `stratum` on its
own to see the list.

`exec` also takes `--cwd DIR` (the working directory on the machine) and
`--timeout SECONDS` (the wall-clock limit; exit 124 means the command was
cut off). It hands back the remote stdout on stdout, the remote stderr on
stderr, and the remote exit code as the exit code. A 124 from stratum
comes with a `stratum: remote command timed out after <limit>` line on
stderr; a remote command that exits 124 itself gets no such line. On the
API-backed origins (instabox, sandscale) output the adapter has not
returned yet is lost when the cut fires, and `--timeout` is forwarded to
the adapter so it does not cut the command first.

`ssh` opens a terminal instead of running a command: it asks the machine's
origin for the ssh_config block the origin already hands out, and runs the
system `ssh` against it with your own terminal. The terminal is your ssh
process, so stratum keeps no session of its own and ssh's exit code is the
exit code. `--print` writes the block to stdout instead of connecting.
Options after `--` go to ssh unchanged (`-- -L 8080:localhost:3000`); they
are placed before the destination, because that is where ssh reads them
from. The block is rebuilt from the directives a plain terminal needs: a
block that carries a command of its own (a `ProxyCommand`, an `Include`) is
refused rather than run, so the sandscale origin, whose block depends on a
`ProxyCommand`, is not reachable this way. Use the origin's own client for
that, or pass your own `-o ProxyCommand=...` after `--`.

`mcp` serves the same machine work to an MCP client over stdio. stdout
carries the JSON-RPC protocol and nothing else; every diagnostic, including
a config the server refuses to serve, goes to stderr. The tool list is
filtered by what the origins in scope can do, so a client never sees a tool
the fleet cannot run: a tool whose origin verb is missing from an origin in
scope is not offered at all. `--host NAME` narrows the scope to one
machine. The tools are `list_machines`, `exec_command`, `read_file`,
`write_file`, `port_url`, `start_machine` and `stop_machine`.

Read-only verbs share `--json` (the report as data) and `-q` (summary only).
`status` adds `--live` to probe each machine over its origin and `--wide`
for the extra columns of the machine table; `plan` accepts neither;
`inventory` adds `--orphans` to list only provider machines `config.toml`
does not declare.

## Where the config lives

`config.toml` says which machines exist and what is on them. Secret
**values** live in `auth.json` (or another source); `config.toml` only
says where each value comes from.

The kit reads `~/.config/stratum/` by default, or the directory you pass.

## Building

`go build ./cmd/stratum` produces a binary that reports itself as a dev
build. Stamp a release version in at link time to make it report that
version instead:

```
go build -ldflags "-X github.com/tan-yong-sheng/stratum/internal/buildinfo.version=$(git describe --tags --always --dirty)" ./cmd/stratum
```

`stratum version` prints the version and the config format the kit
understands:

```
stratum v0.1.0-89-g0c3de9a (config format 1)
```

## File size gate

Every file in the repository has a token budget of 5000 tokens (20000
bytes). 4000 tokens is the warning line. The thresholds and the
bytes-per-token divisor live in `.filesize.json`.

Enable the pre-commit hook once per checkout:

```
git config core.hooksPath .githooks
```

The hook measures the staged blob, so a partially staged file is judged
on what the commit would contain and not on the working tree. A file
that was already over the line at HEAD may shrink but must not grow.
Generated and vendored files are skipped, marked `linguist-generated` or
`linguist-vendored` in `.gitattributes`; the ignore globs and the
per-file exceptions are in `.filesize.json`. An exception needs a
reason, so it shows up in code review.

The same script runs in CI over the changed files of a pull request, so
a commit made with `--no-verify` is caught too. `FILESIZE_SKIP=1` skips
the local hook with a loud warning; CI ignores it.

To check a range by hand:

```
python3 .githooks/check-filesize.py range <base> HEAD
```

## Design record

Current behavior is recorded under
[docs/design/implemented/](docs/design/implemented.md); the config
contract is [config/README.md](config/README.md).

- [docs/design/open-questions.md](docs/design/open-questions.md) - questions
  raised and not yet answered
- [docs/design/implemented.md](docs/design/implemented.md) - what landed, and why

Proposals and design rationale that are not built behavior live under
[docs/design/proposals/](docs/design/proposals/): headless pairing,
stacks, component update, CLI surface, runtime secrets,
accounts-and-origins, ephemeral bash (a short-lived owned machine,
blocked on its live free-plan test) and the
[source axis](docs/design/proposals/source-axis.md). Decisions live in
[docs/adr/](docs/adr/).

## Verified

The core paths were run end to end against a real host (an Instabox
sandbox): deploy, verify, uninstall, verify gone, delete, restore. The
purge path, the MCP bridge tick and the Instabox push retry were each
live-tested on the same host.
