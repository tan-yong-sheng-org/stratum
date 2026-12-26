# Capability matrix

What stratum does today, per domain, with the code that proves it. The
status column is one of:

| Status | Meaning |
|---|---|
| implemented | works end to end, and a test or the run script covers it |
| partial | works for some providers, components or hosts, and says so |
| planned | the design exists, the code does not |
| unsupported | deliberately out of scope, or no mechanism exists |

A row is never marked implemented on the strength of a document. Every
implemented row names the file that carries it.

The four domains are the ones the product keeps apart:

- **Machines** - where workloads run.
- **Applications** - what is installed on a machine.
- **Executions** - running workloads and sessions.
- **Access** - how a user or an agent reaches a machine.

## Machines

| Capability | Status | Where it lives |
|---|---|---|
| Provision a machine on a cloud provider | implemented | origin verbs `create`; `config/origins/instabox`, `config/origins/sandscale`; apply can only create through an origin that declares `exists`, `exec` and `push` as well as `create` (`internal/apply/machine.go`), so of the shipped plugins that is `instabox` and `sandscale` |
| Adopt an existing remote host | implemented | `config/origins/ssh` (exec, push, pull, ssh-config) |
| Run against the local machine | implemented | `config/origins/local` |
| Machine lifecycle (start, stop, delete) | partial | `internal/apply/lifecycle.go`; the local and ssh origins have no lifecycle verbs, so a machine there is only ever created once |
| Create pacing and provider cooldowns | implemented | `internal/apply/createguard.go`, `internal/cooldown` |
| Idempotent apply (skip what is unchanged) | implemented | `internal/apply/skip.go`, ADR-010 |
| Stable machine identity across a re-create | implemented | `internal/lockfile`, ADR-011 |
| Preflight before a change lands | implemented | `internal/apply/clientpreflight.go`, `internal/clientcheck/preflight.go` |
| Diagnostics on a fleet | implemented | `stratum doctor`, `cmd/stratum/report.go` |
| Recover from a failed provisioning | partial | `internal/apply/delete.go` removes a machine that exists; a half-created machine is not reclaimed by the same run that failed to create it |
| One config, several providers at once | implemented | `[origins.<instance>]` and `[machines.<name>].origin`; `config/origins/` |
| Several accounts on one provider | implemented | `docs/design/proposals/accounts-and-origins.md` |
| OS-user accounts on a machine | planned | `docs/design/open-questions.md` section 2 |
| Host capability requirements (sudo, kvm) | planned | `docs/design/open-questions.md` section 1 |

## Applications

| Capability | Status | Where it lives |
|---|---|---|
| Component kinds: install, agent, sync, configure, package | implemented | `internal/config/config.go` |
| Install a component and verify it with a probe | implemented | `internal/apply/component.go` |
| Configure a component without installing | implemented | kind `configure`, `internal/apply/component.go` |
| Sync files into an agent's own directories | implemented | `internal/apply/sync.go`; per-target sync paths |
| Agent contract (config dir, skills, extensions, route) | implemented | `internal/config/agentcontract.go`, ADR-009 |
| Declare what a component offers the machine | implemented | `internal/config/componentcapabilities.go`, `internal/config/validate_component.go`, `internal/status/status.go`, ADR-013 |
| Update a component to a new version | planned | `docs/design/proposals/component-update.md` |
| Know what a host can satisfy | planned | `docs/design/open-questions.md` section 1 |
| Remove a component and its files | implemented | `internal/apply/sync_uninstall.go`, `internal/apply/delete.go` |

## Executions

| Capability | Status | Where it lives |
|---|---|---|
| Run one command on one machine | implemented | `stratum exec`, `internal/apply/exec.go` |
| The remote exit code becomes the local exit code | implemented | `cmd/stratum/exec.go` |
| A timeout is its own outcome, not a failure | implemented | `internal/apply/exec.go` (`ExecResult.TimedOut`) |
| Bounded output per stream | implemented | `execOutputCap` in `internal/apply/exec.go` |
| A command that reads input | partial | `internal/apply/exec.go`: the input is forwarded as a file when the origin declares the `exec-stdin` capability (`config/origins/local`, `config/origins/ssh`); an origin without it is refused by name. The MCP path passes no input, and the API-backed origins cannot carry any |
| An interactive terminal on a machine | partial | `stratum ssh` opens one with the operator's own ssh client (`cmd/stratum/ssh.go`, `internal/apply/ssh.go`); a session's terminal kind runs `bash -lc` and captures the output as events (`internal/sessionrun/sessionrun.go:47`) but there is no pty, so a program that needs a terminal does not get one; a block that carries a command is refused, so the `sandscale` origin is not reachable through it; a block that turns the host key check off, or that names a known hosts source which turns it off, is refused too |
| A session that outlives the command that started it | implemented | `internal/session` holds the record and its event stream; `stratum session open/input/watch/take/release/close` is the CLI verb (`cmd/stratum/session.go`) and the web surface drives the same package (`internal/sessionrun`, `internal/webui/sessions.go:139`); ADR-020 makes it the one model |
| A session an agent can open and keep | unsupported | no session tool: the server offers `exec_command`, `read_file`, `write_file` and `list_machines`, plus `port_url`, `start_machine` and `stop_machine` where the machines in scope have the verbs (`internal/mcp/tools.go`) |
| An isolated, temporary environment | partial | the sandscale origin is a sandbox with a lifetime (`config/origins/README.md`), but the sandbox lifecycle lives in the provider, not in stratum |
| Save a snapshot of a machine | implemented | `stratum snapshot save`, `internal/apply/snapshot.go` |
| List snapshots | implemented | `stratum snapshot list`, `internal/apply/snapshot.go` |
| Create a machine from a snapshot | partial | `origin_settings.snapshot` reaches the origin's create as `--snapshot` (`internal/apply/machine.go`); the two origins apply can create through both carry it - `instabox` sends `snapshotId` (`config/origins/instabox/verbs/lifecycle.sh`) and `sandscale` sends `snapshot_id` |
| Restore a snapshot | unsupported | by design (`internal/apply/snapshot.go`): a machine from a snapshot is created declaratively, and the vendors' restore means different things - `sandscale` restores into a new sandbox - so one kit-level restore could not mean one thing |
| Reuse a template as a new machine | partial | `origin_settings.template` reaches the origin's create as `--template` (`internal/apply/machine.go`) and the two origins apply can create through take it, but nothing lists or names templates: the origin contract has no template verb |
| Resource limits and isolation per execution | unsupported | the exec timeout bounds time only |

## Access

| Capability | Status | Where it lives |
|---|---|---|
| An agent drives the fleet over MCP | implemented | `stratum mcp serve`, `internal/mcp/server.go` |
| Fleet operations an agent can call | implemented | list_machines, exec_command, read_file, write_file, port_url, start_machine, stop_machine (`internal/mcp/tools.go`) |
| SSH reachability, with a host block to paste | implemented | `config/origins/ssh`, verb `ssh-config`; `stratum ssh --print` hands the block over, `stratum ssh` connects with it; the block is rebuilt from an allow-list, and a block that carries a command or turns the host key check off is refused |
| File transfer both ways | implemented | origin verbs `push` and `pull` |
| A local tool linked to a machine | implemented | `internal/apply/clientlink.go`, `docs/design/implemented/client-links.md` |
| A browser an agent drives | implemented | `config/components/agent-browser` (headless Chromium over CDP plus the browser MCP server) |
| A remote browser a human can watch | partial | the t3 components publish one (`config/components/t3`, `config/components/t3-mcp-endpoint`, `docs/design/implemented/t3-browser-host-setup.md`); it is one provider's feature, not a stratum capability |
| An interactive terminal a human can type into | partial | `stratum ssh` opens one with the operator's own ssh client (`cmd/stratum/ssh.go`); a session's terminal kind is a `bash -lc` command whose output is captured as events (`internal/sessionrun/sessionrun.go:47`) and there is no pty, so it is not an interactive shell; the `sandscale` origin is not reachable through it, because its block carries the `ProxyCommand` that reaches the machine; a block that turns the host key check off, or that names a known hosts source which turns it off, is refused |
| Authentication for a remote MCP endpoint | partial | the t3 endpoint authenticates through the vendor's own OAuth (`docs/design/t3-mcp-endpoint.md`); the local `stratum mcp` server is a stdio process with no authentication of its own |
| Access control beyond the vendor's | unsupported | no role, group or capability model over who may reach a machine |

## Where the gaps bite

The three product outcomes, read off the matrix:

1. **Cloud environments** - the strongest area. Provisioning, lifecycle,
   idempotency, preflight and diagnostics are implemented across the two
   providers apply can create through (`instabox`, `sandscale`). One end
   stays open: a failed create is not recovered.
2. **Remote access** - one-shot command, file transfer and agent-driven
   browser work are implemented. Interactive human access is now a
   session the operator's own ssh client runs (`stratum ssh`), but
   Stratum now owns a session: a record, an event stream and a holder rule, in `internal/session` and behind `stratum session` and the web surface (ADR-020). What it does not own is a pty, so a session's terminal is a captured `bash -lc` rather than an interactive shell - `stratum ssh` is still what gives a human one.
   or detach. One origin stays outside it: its block carries the
   `ProxyCommand` that reaches the machine, and stratum refuses a block
   that carries a command.
3. **Ephemeral execution** - the weakest area. The provider's own sandbox
   is usable and snapshots save, and a machine can be started from a
   template or a snapshot by config alone, but stratum has no sandbox
   session, no sandbox lifecycle and no restore verb of its own.

The interactive-session gap now runs through both the Executions and the
Access domain, but it is a narrower gap than it was: stratum keeps the
record, the events and the holder, so a session outlives the command that
opened it, and the web surface shows it live. Two things are still
missing. There is no pty, so the session's terminal is a captured
`bash -lc` and not a shell a human can type into - that is still
`stratum ssh`'s job. And the MCP server has no session tool at all
(`internal/mcp/tools.go`), so an agent can drive `exec_command` but cannot
open a session and keep it.
