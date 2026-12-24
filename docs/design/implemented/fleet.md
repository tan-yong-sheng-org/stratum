# What is implemented: fleet state and the CLI

Applying a fleet, recording what was applied, detecting drift, the kit
and plugin homes, and the verbs that read or change fleet state. Moved
here from `implemented.md`.

## 9. `secret_env` and `stratum apply` - implemented, live-tested on build-runner

Implemented after the user approved the two approved designs.

### What landed

- `[machines.<name>.secret_env]` (config.toml schema + `Machine.SecretEnv`)
  maps an environment variable name on the VM to a `[secrets]` registry
  name. Validation rejects unknown registry names and non-POSIX env names.
  `stratum apply` writes the resolved values to
  `~/.config/stratum/machine.env` (mode 0600) on the VM and appends an
  idempotent source line to `~/.profile`. Values never appear in argv or
  plan output.
- `stratum apply [--host] [--component] [--dry-run]` is the missing mutating
  executor. Per machine it: ensures the origin exists (REST for Instabox),
  stages every component `secret_bindings` file to
  `/tmp/stratum-<id>/secrets` (mode 0600) and env bindings to `exec.env`,
  writes `machine.env`, then runs each bare `install/agent/configure`
  component's `install.sh` with `STRATUM_COMPONENT_*` +
  `STRATUM_SECRETS_DIR` env. Component config merges manifest `[config]`
  <- `components/<name>/config.toml` `[config]` <- machine `overrides`
  (per_machine keys only). Clients, `sync` components, and container
  runtimes are explicitly out of scope for now.
- Unit tests: 33 passing (`internal/apply` covers env formatting, config
  merge order, remote script, secret resolution).

### Live result on build-runner (VERIFIED on host via Herdr)

Command: `/tmp/stratum apply --host build-runner` against
`~/.config/stratum`.

- origin ensure: `origin has machine build-runner`.
- `machine.env`: `-rw------- 1 user user 112 ... /data/home/.config/stratum/machine.env`, `GH_TOKEN_LINES=1`.
- pi: `[OK] pi already installed: 1.7.0`.
- tailscale: `[OK] tailscale already installed: 1.104.7`, `[OK] tailscale up succeeded`.
- magpie: provider configured (`added Remote magpie (hub)`, `9 models from 100.94.91.88:3425`) but `magpie provider test hub` failed (`chat no answer in 28s`, `responses/anthropic no answer`) -> apply exited 1. This is a gateway health problem, not an apply defect.
- agent-routing was not reached (apply stops at first component failure).

### Bug found by the live test

TOML `up_flags = []` decoded to `[]any{}` and was serialized as the string
`"[]"`, which `tailscale up` rejected (`too many non-flag arguments: ["[]" ...]`).
Fixed with `envValue`: slices join with commas, empty slice -> empty string.

### Open items

- magpie provider test failure on build-runner (gateway at 100.94.91.88:3425
  serves models but does not answer chat). Decide whether to keep or remove
  the provider that apply just added.
- agent-routing and `sync` components, container runtimes, and client links
  are not executed by apply yet.
- dev-box cannot be live-tested: the free plan allows one sandbox per org.
- Origin deletion semantics: decided - direct remote deletion is the
  authoritative act; uninstall-first is opt-in via `--uninstall-first`.
  `stratum delete --host NAME [--yes]` confirms, deletes on the origin
  (absent machine = success), then unlinks clients as best effort.
  Implementation: `internal/apply/delete.go`.
---

## 10. Kit landings: receipt, teardown, scratch cleanup (implemented 2026-12-02)

### Problem

`machine.env` and its `.profile` source line had no owner, so `delete`
could not remove them. Worse, two leaks were found on the live VM:
`/tmp/stratum-<id>/secrets/` survived every apply (raw secret values until
reboot), and the staged `machine.env` copy was mode 644 because only
component `secret_bindings` pushes were chmodded.

### What landed

- `applySecretEnv` writes `~/.config/stratum/machine.env` (0600), appends
  one canonical `$HOME`-based `.profile` line (idempotent), and writes the
  kit receipt `~/.config/stratum/stratum.json` (0600) in the SAME remote
  script - the receipt travels as `STRATUM_KIT_RECEIPT` (the origin
  forwards `STRATUM_*` vars), so landing and record cannot diverge.
- Receipt contents: version, `machine_env` {path, mode, sha256, profile,
  profile_line}, written_at. No secret values.
- `applyMachine` defers scratch cleanup: `rm -rf /tmp/stratum-<id>` on
  success AND failure. `stageSecrets` chmods the secrets dir 700; the
  staged `machine.env` is chmodded 600 before install.
- `delete --uninstall-first|--uninstall-only` runs `teardownKitLandings`
  AFTER component uninstalls (they may still need the env) and BEFORE VM
  deletion: removes receipt-listed files, removes the `.profile` line only
  on a byte-exact match (operator edits win), removes the receipt, rmdirs
  the landing dir if empty. Unsafe receipt paths are rejected.
- `apply` on a machine whose config dropped `secret_env` removes the stale
  landing (teardown on apply).
- `uninstallComponents` cleans `/tmp/stratum-uninstall-<name>` after each
  uninstall.
- Tests: `internal/apply/kit_test.go` (safeRelPath, install script,
  teardown script, receipt round-trip). Full suite green.

### Known edge

Machines applied BEFORE this change have no receipt: their
`machine.env`/`.profile` line are not removed by teardown (same as
before). Their `.profile` line is the old absolute-path form, which the
idempotency grep still matches, so re-apply does not duplicate it; the
`-f` guard makes the stale line harmless once the file is gone.
---

## 12. Overnight port: read-only verbs, sync, clients, containers, sources (implemented 2026-12-03)

Continued the references/ -> Go port with config changes parked. Landed:

- `stratum graph|status|doctor [dir] [--host]` (`internal/status`,
  `cmd/stratum/report.go`). Read-only: ordered component graph with
  edges, config-level status (origin/runtime/components/secret_env and
  secret names only), doctor (config validation + origin CLI + runtime +
  client binary + secret resolvability). 49 -> 57 tests green.
- `kind = "sync"` apply (`internal/apply/sync.go`): resolves
  `{target.<field>}` from the agent contract, sources `archive:<name>`
  (`archives/<name>` or `components/<name>/archive`), `git:<url>[@ref]`,
  `s3://`; ships a tar through the origin; remote script does `mirror`
  (replace dest) or `copy` (receipt + first-original backup, never
  deletes). Sync uninstall was wired later (copy mode only - see
  "Sync uninstall" below).
- Client link execution (`internal/apply/clientlink.go`): pushes client
  scripts to the target, runs `remote_link` through the origin, pipes the
  pairing line into local `link.sh` with merged `[config]` +
  `machines.<m>.overrides.<client>` (per_machine keys only).
- Container runtimes (`internal/apply/container.go`): `runtime =
  "podman"|"docker"` pulls `[container].image` and recreates
  `stratum-<component>` detached (`--restart unless-stopped`), with
  env/volumes/ports/command from the manifest; delete removes the
  container instead of running the bare uninstall.sh.
- Origin capability dispatch: apply refuses an origin plugin missing
  `exists`/`exec`/`push` (and `create` when the machine is absent) before
  calling the adapter.
- Plugin sources (`config.Load`): `[kit].{origin,component,client}_sources`
  entries `name=path:/dir` or `name=git:<url>[@ref]` (bare path also
  works; git clones into the user cache, no auto-update). Plugins register
  as `source/name`; manifests keep the short name (`pluginNameOK`).
  `Doc.PluginDirs` tracks where each plugin's files live so apply,
  delete, validate and sync resolve sourced files outside `config/`.

Parked pending human approval (config changes): build-runner magpie
daemon, optional t3 on build-runner, remote-magpie provider key scope.

---
---

## 13. Auto-tick MCP bridge agents on fresh install (implemented 2026-12-03)

Gap: after a fresh `stratum apply`, magpie adopts the hub's MCP servers
as a library "bridge" server (`remote-magpie`, `bridge=hub`) but with
`agents=[]` — `library.hubAgents()` is empty on a fresh install because
no other server has agents yet and `MCPHub` is off. Every fresh apply
needed a manual `magpie library mcp agents remote-magpie pi` +
`magpie library sync` before pi got `~/.pi/agent/mcp.json`.

Fix: `magpie-agent-routing/install.sh` now has a bridge-tick step after
model routing. It reads `~/.config/magpie/library.json`, finds every
server with a `bridge` field, computes the union of the server's current
agents and the installed agents from `[config].agents`, and runs
`magpie library mcp agents <name> <union>` only when the set changes,
then `magpie library sync`. Idempotent: a second run reports "MCP bridge
already has the installed agents" and does nothing. Never removes an
agent ticked by hand (union, not replace).

Live-tested on build-runner: reset bridge to `agents=[]` (pi's
`mcp.json` became `{"mcpServers": {}}`), ran the new install.sh →
`[OK] MCP bridge 'remote-magpie' -> pi` + sync → bridge back to
`agents=['pi']`, pi's `mcp.json` fully restored. Re-run confirmed
idempotent. 57 tests still green.


## Skip unchanged components on apply (2026-12-05)

`apply` now reads the ADR-003 lockfile before running a component and skips
its install step when the record proves the component is already in the
declared state: same kind, and a non-empty config hash equal to the hash of
the merged config as it is now. `--force` re-runs everything; `--component`
names one component and therefore always runs it. `configure` and `sync`
kinds always run: they are convergence steps, cheap, and re-running them is
how a host edited behind stratum's back gets repaired.

`internal/apply/skip.go` holds the rule as a pure function
(`shouldSkip(c, rec, hash, explicit, force)`) so the whole table is unit
tested without an origin; `skipped()` in `machine.go` is the one-line
adapter that hashes the current config and reads the previous record.
Preflight, secret staging and secret env still run for every component, so a
rotated secret reaches the host even on a fully skipped apply.

Verified live, not only in tests:

- `laptop`: first apply skipped nothing (records existed from earlier work,
  config unchanged) - codex and pi skipped; `--component pi` ran pi;
  `--force` ran both.
- Changing pi's `[config]` in the live kit made pi re-run while codex still
  skipped; restoring the kit config made pi run once more. `kit status`
  flagged the edit and `kit sync` restored it.
- `build-runner`: 7 of 8 components skipped (codex, herdr-core, pi, t3,
  t3-transport, tailscale, magpie) while `magpie-agent-routing`
  (kind `configure`) re-ran and both client links re-ran.
- `t3 environment list` still shows exactly 2 environments after repeated
  re-links: the environment id is stable, so re-linking does not accumulate
  duplicates.

Decision recorded in `docs/adr/ADR-010-skip-unchanged-components.md`.

## Structured reports: status, inventory, doctor, start/stop (2026-12-08)

The read-only verbs used to build finished strings (`Report{Lines,
Problems}`), which meant one renderer per verb, no `--json`, and tables the
caller could not align. The report is now data:

- `internal/status/report.go`: `Report` with `Machines`, `Orphans`, `Graph`,
  `Checks`, `Summary`, `Next`, `Problems`; `MachineRow` carries the state,
  missing secrets, drift, unapplied config, probes and wide-only facts.
- `cmd/stratum/report.go`: the only renderer. It prints a machine table with
  a computed STATE column, then per-machine details, orphans, graph steps
  and doctor checks. `--json` marshals the same report, `-q` prints only
  the summary, `--wide` adds clients/capabilities/env, colour is gated on a
  TTY and `NO_COLOR`.
- State settles in one order: remote missing, then missing secrets, then a
  failed probe, then drift, then ok. "Never applied" (no lockfile) is its
  own field, so it reads differently from "applied, then config changed".

`stratum inventory` compares the declared fleet with each origin account,
using the `list` verb the origin plugins already declared but nothing
called. It groups by origin instance (list is an account question), parses
bare arrays or objects wrapped under machines/servers/data/items, and
reports undeclared provider machines as orphans. Origins without `list`
yield `remote: unknown`, never a guess.

`stratum start` / `stratum stop` expose the origin `start`/`stop` verbs.
They check `exists` first and refuse to create: a machine the provider does
not know gets "run stratum apply first". `--all` skips origins that lack
the verb and prints the skip; `--host` fails, because naming one machine is
an explicit request. `stop` asks for confirmation unless `--yes`.

Verified with the local config (3 machines): `status` shows one drift and
two blocked machines with the missing secret names, `doctor` groups four
checks (config, tools, secrets, machines) and exits nonzero on the two
failures, and `inventory` reports `remote: unknown` with the auth problem
rather than inventing a state when `auth.json` is absent. Unit tests cover
inventory parsing/orphans and the start/stop guard rails.

## Refuse a runtime the host does not have (2026-12-08)

`runtime` is overloaded: a component names the engine it runs in, a
machine names the engine the host has, and the plan preferred the
component's choice - so it could print a step the host cannot run.
`config validate` now compares the two when both are set and refuses a
container engine the machine does not declare, naming the machine, the
component, the required engine and the declared one. `plan` and `apply`
validate first, so neither reaches the impossible step.

Verified: a docker machine running a podman component is refused by both
`stratum config validate` and `stratum plan`; the repo's own config still
validates clean.

## Machine profiles (2026-12-09)

Every machine in a fleet tends to carry the same component list, and
writing it out N times means adding one component is N edits, and a
machine that misses an edit silently diverges. A profile declares the
common shape once.

`[profiles.<name>]` holds `origin`, `components`, `agents` and
`default_agent`. A machine names one with
`profile = "<name>"` and says only what is different:

```toml
[profiles.agent-host]
components = ["tailscale", "magpie"]
agents = ["pi"]
default_agent = "pi"

[machines.work1]
profile = "agent-host"
address = "work1@vm1.tailnet.example"

[machines.work2]
profile = "agent-host"
address = "work2@vm2.tailnet.example"
components = ["t3"]   # work2 gets t3; the profile does not
```

The profile's lists are ADDED to the machine's: the machine's components
are the profile's plus its own, with duplicates dropped. The profile's
origin and default agent fill in only when the machine does not name its
own value. A profile is a
plain list, not a hierarchy: it composes lists and does not inherit from
another profile, so resolution is a single merge with no cycle to
detect. Profiles expand at load time, before validation, so a plan, a
status report or a validation message shows what the machine actually
resolved to rather than the reference.

An unknown profile name is a config error, and the message names the
machines that inherit it, so the operator sees the blast radius rather
than one machine at a time.

Verified: `config validate` refuses an unknown profile and names the
inheritors; `config show` and `plan` print the resolved components per
machine; unit tests cover the merge order, dedup, scalar-override rule,
stack-member profiles and the error message.

## Code drift: the kit ships newer code than the host runs (2026-12-09)

Issue #36. The config hash answers "what was this component told to do".
It says nothing about "what does the kit's own code do", and those are
different questions. A kit release that fixes a component's `install.sh`
changes no config, so before this every host read "unchanged", `apply`
skipped the component, and the fix reached nobody until somebody noticed.

- `internal/config/codehash.go`: `ComponentCodeHashes` digests the
  component's code, split by the command that runs it: `Install` for
  `stratum apply`, `Update` for `stratum update`. Each digest covers the
  declared version, the install version, the DECLARED script path (the
  name the manifest gives - that is the file the kit runs), and the
  helper files in that script's own directory, so a manifest naming
  `scripts/setup.sh` also covers `scripts/lib.sh`. The other command's
  script is left out: the kit pushes the whole component directory on
  every run, so a change to it cannot leave a stale copy, and hashing it
  here would make `apply` re-run the install for a fix that lives in
  `update.sh`. The install digest also covers the container recipe - the
  image, the command, the volumes, the ports and the environment - since
  all of them change what `apply` runs and none are in the merged
  config. An absent script is hashed as absent, so removing one is a
  change. The digest is empty when the component's version is unknown or a
  file cannot be read: empty means "unknown", and unknown is never
  "unchanged".
- `internal/lockfile/lockfile.go`: the record carries
  `install_code_hash` and `update_code_hash` alongside `config_hash`.
- `internal/apply/skip.go`: a component is skipped only when the config
  hash AND the install code hash both match. A missing code hash on
  either side means the component re-applies, so a fleet recorded before
  this change re-applies once and then skips again. A changed UPDATE
  digest does not make `apply` re-run the install.
- `internal/apply/update.go`: a successful `stratum update` records the
  update digest it ran, so the host stops being reported as behind the
  kit. It leaves the install digest alone: an update does not re-install.
  An update the probe gate SKIPPED records nothing, because no update
  code ran.
- `internal/apply/machine.go`: `apply` records the install digest it ran
  and carries the PRIOR update digest over. It did not run the update
  script, so recording the current update digest would claim the host
  runs update code it never ran, and an update that is still owed would
  look done.
- `internal/apply/component.go`: every file of a component is pushed,
  including the ones in subdirectories. A manifest may name a script in a
  subdirectory, and that script runs from the component directory on the
  host, so its subdirectory has to exist there too.
- `internal/status/drift.go`: a new `behind` drift kind. The config
  matches but the kit's code does not, so the host is behind the kit.
  The detail names the verb that carries the change: `stratum apply` for
  a changed install script, `stratum update` for a changed update
  script, and both when both scripts changed. An empty digest on either
  side is not a finding - unknown is not proof of a difference.
- `internal/status/status.go`: `doctor` gained a `kit version` check
  that reports the machines running older code. It is drift, not
  failure: the host is not broken, it is behind, and `doctor` still
  exits zero. A lockfile that cannot be read fails the check rather than
  being treated as no lockfile, and a later drift finding does not
  downgrade that failure - a fleet it could not read must not exit
  zero. Only the components the machine's config still asks for are
  checked.

Verified: unit tests cover the digest's stability and sensitivity, the
helper files beside a script in a subdirectory, the container recipe, the
declared version in both digests, the skip rule with matching, changed
and unknown digests, the `behind` finding with each verb and with both,
the summary count, the doctor check, the unreadable-lockfile path and
its interaction with a later drift finding, the update recording, and
the skipped update. Each new test fails against the pre-change code.

---

## Origin credential check (2026-12-20)

An origin instance's credential lives in `auth.json` and can expire or be
revoked while the config stays exactly the same. Nothing in the kit
noticed: `apply` preflight checks that a credential is PRESENT, never
that it still works, and it stays offline on purpose.

The check lives in the plugin, because the plugin is the only thing that
knows the vendor. A plugin MAY declare the optional `auth-check` verb;
the kit then runs it once per origin instance that carries a credential:

    origins/<plugin>/origin.sh auth-check <instance>

with the same environment the kit already builds for the instance
(`<TYPE>_<KEY>` from `auth.json`, `STRATUM_ORIGIN_<KEY>` from the
instance settings). The exit code is the whole contract:

| exit | meaning | doctor |
|------|---------|--------|
| 0 | the vendor accepted the credential | ok |
| 1 | the vendor rejected it (expired, revoked, wrong scope) | FAIL |
| other | the plugin could not tell (API down, body unreadable) | ok, as a detail |

The distinction between 1 and "other" is the point: a vendor that cannot
be reached must not look like an expired key. The check runs on the
machine that holds `auth.json`, not on the fleet - the credential is a
local secret, and the point is to find out before an apply needs it.

- `internal/status/auth_check.go`: `doctorAuthCheck` runs the verb for
  every declared origin instance whose plugin declares the verb and whose
  credential exists. It reads the plugin's output as a detail line and
  redacts every credential value out of it first: a doctor output ends up
  in a terminal, a CI log or a bug report. The redaction covers every
  value the runner handed to the adapter, not only the declared
  credential, because the runner passes the whole `auth.json` entry for
  the instance. The counts are kept apart - an inconclusive check is
  never counted as an accepted credential.
- `config/schema/origin.schema.json`: `auth-check` joins the canonical
  verb enum.
- `config/origins/instabox/`: the plugin declares the verb and answers it
  with `GET /me`, the cheapest authenticated endpoint the API exposes. A
  200 that carries no account is not proof the key works, so it counts as
  "could not tell" rather than accepted. The body is parsed and only
  top-level account fields count, so an error envelope with a nested `id`
  cannot pass for an account. The Authorization header travels on curl's
  standard input, never in curl's command line and never in a file: a
  credential in argv is readable by every other process on the machine,
  and a file would survive a timeout that kills the script. The
  header-from-stdin form of `-H` needs curl 7.55.0 (2017), so the plugin
  checks the curl version before it sends anything and reports "could not
  tell" on an older curl rather than a false rejection.

The check is skipped, not failed, for an origin whose plugin does not
declare the verb, and for an instance with no credential - there is
nothing to ask the vendor about. Such an instance is still named in the
details, so the gap is never silent: `apply` preflight is what stops a
deploy when a credential is missing outright.

## `stratum exec`: one command on one machine (2026-12-22)

`stratum exec [dir] --host NAME [--cwd DIR] [--timeout SECONDS] -- COMMAND
[ARG...]` runs one command on one machine through the origin's `exec` verb
and hands back what the command produced: the remote stdout on stdout, the
remote stderr on stderr, and the remote exit code as the exit code.

The shape is the origin contract the kit already had. The origin receives
`exec <machine> -- <argv>` in its own argv shape (see `remoteexec.Argv`),
so an origin that can run a command needs no new plugin surface. A
machine whose origin does not declare the `exec` verb is refused with the
origin's name in the message, rather than failing inside the adapter.

What the CLI guarantees:

- stdout and stderr stay apart, each capped at 64 KiB. A stream over the
  cap keeps its first 64 KiB and carries one
  `[stratum: output truncated at 65536 bytes]` marker on that same stream.
- A timeout is its own outcome: exit 124, one
  `stratum: remote command timed out after <limit>` line on stderr, where
  `<limit>` is the `--timeout` value, and the output produced before the
  cut is kept. Exit 124 is unambiguous: a remote command that exits 124
  itself passes 124 on and gets no such line.
- On the API-backed origins (instabox, sandscale) the cut is still made by
  stratum, and those adapters print only once their request returns, so
  output they had not returned yet is lost when the cut fires. The
  `--timeout` value is forwarded to the adapter as
  `STRATUM_ORIGIN_EXEC_TIMEOUT` so the adapter's own default (600s) never
  cuts a command the caller allowed to run longer; with no `--timeout`,
  the adapter's default applies. When the adapter's own cut fires, it
  prints its own timeout marker on stderr and exits with the status the
  API returned, so the caller sees an ordinary remote status rather than
  stratum's timeout outcome. Telling an adapter-side timeout from a
  remote command that failed needs a status channel the origin contract
  does not have yet.
- A remote command that fails is silent about it. The exit code is the
  answer and stratum adds no line of its own. A local error (no such
  machine, a missing `--host`, an origin without the verb) exits 1 with
  the usual `stratum: ...` line. So does a remote command that ended
  without an exit status at all (killed by a signal, or the origin lost
  it): stratum exits 1 with `stratum: remote command on NAME ended
  without an exit status` rather than passing a negative code on.
- An origin adapter that fails itself (an API error, a cooldown, a parser
  error) exits with its own status (1, 2 or 3) and prints its own
  `[FAIL] ...` line on stderr. That status arrives as the exit code like a
  remote status; stratum does not reinterpret it, so an adapter failure and
  a remote command that exited 1 or 2 look the same to the caller. The
  adapter's line is what tells them apart.
- Each word is quoted twice, once per shell. The caller's own shell splits
  the command line first, so an unquoted space or semicolon is already gone
  by the time stratum sees it: quote for your own shell as usual. Stratum
  then quotes every word it received again for the remote shell, so a word
  with a space or a semicolon in it stays one word there.
- The loader environment (`LD_*`, `GLIBC_TUNABLES`) is stripped before the
  origin adapter is spawned, because the loader acts before any script
  could clear them. A command that needs one sets it itself (`env
  LD_LIBRARY_PATH=... prog`), and it reaches the remote command.
- The shell startup variables (`BASH_ENV`, `ENV`) are stripped as well, and
  after the adapter's own settings are added, because a non-interactive
  bash sources the file they name before the script's first line. A
  startup file that reached the launch environment would run there, ahead
  of the adapter.
- The command's input is forwarded when the origin can carry it. An origin
  declares the `exec-stdin` capability in its manifest; the `local` and
  `ssh` origins declare it, because `ssh` hands stdin to the remote
  command unless it is told not to. The `ssh` adapter pins
  `StdinNull=no` on its own command line, so a user ssh config that asks
  for the null device cannot turn the forwarding off. The pin is only passed
  to a client that knows the option: `StdinNull` arrived in OpenSSH 8.7, and
  an older client refuses a command line it cannot parse. An older client
  cannot carry `StdinNull` in its own config either, so it gets the input
  without the pin rather than a failed exec. When the caller
  gives a command some input and the origin does not declare the
  capability, stratum refuses before the command runs and names the origin
  and the machine: the bytes would be dropped and the operator would never
  know.
- The input is handed over as a file, not a reader. os/exec connects a
  file to the child's descriptor directly, while any other reader is
  copied by a goroutine that the wait blocks on until the reader reaches
  its end. A reader that never ends would leave the command waiting
  forever after it has already exited, so the contract takes a file.
- The CLI forwards its own stdin only when there is input to forward: a
  pipe, a socket, or a file with content. A terminal (where the operator
  types), `/dev/null`, an empty file and a file already read to its end
  carry none, so nothing is forwarded and an origin that cannot carry
  input is not asked to. Every character device is left out, including a
  data device such as `/dev/zero`: it has no end, so a command that
  reads its input to the end would wait for one that never comes. A
  command that reads its input to the end waits for the end of the pipe,
  the way `ssh host cat` does: a stream that stays open keeps the command
  waiting until the stream closes or the timeout fires.
- Whether a file still has something to read is decided by the file, not
  by its size: a procfs file such as `/proc/cpuinfo` reports a size of
  zero and still reads as text. One byte is read and the position is put
  back, so the remote command reads the file from where the operator
  left it. An input that cannot be classified is handed over rather than
  dropped on a guess: the origin decides whether it can carry it.
- The MCP path is unchanged: it passes no input, so a plugin that read the
  kit's stdin would not eat the JSON-RPC session.

Files: `cmd/stratum/exec.go` (the flags, the exit codes and the rule for
what stdin is forwarded),
`internal/apply/exec.go` (the origin call, the caps, the timeout and the
`exec-stdin` check),
`internal/apply/origin.go` (`runCaptureSplitTo`, the shared runner that
splits the two streams), `cmd/stratum/main.go` (the verb, the usage line
and the `exitStatus` type that carries a code out of the CLI).

Verified: unit tests cover the flag parsing, the stream split, the exit
codes (including a command with no exit status), the timeout, the
per-stream caps, the refusals, the rule for what stdin is forwarded (a
pipe, a socket and a file with content carry the input; `/dev/null`, an
empty file, a file already read to its end and a procfs file whose size
lies are each covered) and the `exec-stdin` refusal.
`.agents/skills/verify-stratum/scripts/verify-exec.sh` drives the built
binary against the local origin and the ssh origin in the harness fixture
and checks the whole contract end to end (45 checks, including a
byte-for-byte check of the truncated stream, a control proving that check
can fail, a line piped into the CLI coming back out of the remote command
over the local origin, the same line reaching a remote command over
ssh while a user ssh config asks for the null device, and the same line
reaching a remote command over an ssh client too old to know the option
the adapter pins).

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
