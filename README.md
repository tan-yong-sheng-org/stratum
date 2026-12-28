# stratum

Manage a fleet of coding-agent hosts from one configuration.

`stratum` describes what should be on each machine and makes it so. It
replaces a bash kit (`remote-agent-bootstrap`) that did the same thing in
shell; this is the Go rewrite of it.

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
```

`exec` also takes `--cwd DIR` (the working directory on the machine) and
`--timeout SECONDS` (the wall-clock limit; exit 124 means the command was
cut off). It hands back the remote stdout on stdout, the remote stderr on
stderr, and the remote exit code as the exit code. A 124 from stratum
comes with a `stratum: remote command timed out after <limit>` line on
stderr; a remote command that exits 124 itself gets no such line. On the
API-backed origins (instabox, sandscale) output the adapter has not
returned yet is lost when the cut fires, and `--timeout` is forwarded to
the adapter so it does not cut the command first.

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

## Git hooks

The hooks live in `.githooks/`. Point git at them once per clone:

```
git config core.hooksPath .githooks
```

That setting is stored in the repository, so it applies to every
worktree of this clone.

- **pre-commit** runs on the staged files only. It checks that the
  staged Go files are gofmt clean, and that no staged file is over the
  token budget. It fails the commit rather than reformatting: rewriting
  the index from under a commit changes what gets committed, and the
  author did not ask for that.
- **pre-push** runs once per push. It checks the token budget over the
  range being pushed, then runs `go build ./...` and `go vet ./...`. The
  tests are not here: `go test ./...` takes about 12 seconds, and CI
  already runs it with the race detector. The `test` check has to be
  green before a pull request merges, so the server is the gate for the
  slow half.

Both hooks read the staged or committed content rather than the working
tree, so an unstaged edit cannot make a hook fail on a file it is not
committing.

The `test` job in CI runs the same budget script over the range between a
commit and its parent. A local hook can be skipped with `--no-verify`;
the server cannot, so the budget holds even for a commit that skipped the
hooks.

The token budget is 5000 tokens (20000 bytes) per file, with 4000
tokens as the warning line. A file that is already over the limit may
shrink, but it may not grow, so the gate can start without every legacy
file being split at once. Split a file at a module boundary rather than
trimming it.

Files no agent authors are not measured at all: lockfiles (`go.sum`,
`*.lock`, `package-lock.json`), generated code (`*_generated.go`,
`*.pb.go` and the rest of the conventions), and build output (`dist/`,
`vendor/`, `*.pyc`). A file has to be named as generated to count as
generated.

## Design record

Current behavior is recorded under
[docs/design/implemented/](docs/design/implemented.md); the config
contract is [config/README.md](config/README.md).

- [docs/design/open-questions.md](docs/design/open-questions.md) - questions
  raised and not yet answered
- [docs/design/implemented.md](docs/design/implemented.md) - what landed, and why

Proposals and design rationale that are not built behavior live under
[docs/design/proposals/](docs/design/proposals/): headless pairing,
stacks, component update, CLI surface, runtime secrets, and
accounts-and-origins. Decisions live in [docs/adr/](docs/adr/).

## Verified

The core paths were run end to end against a real host (an Instabox
sandbox): deploy, verify, uninstall, verify gone, delete, restore. The
purge path, the MCP bridge tick and the Instabox push retry were each
live-tested on the same host.
