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
- Client link execution (`internal/apply/client.go`): pushes client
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

## kit status / kit sync, plugin eject/diff/reset, capabilities in status (2026-12-05)

Three additions landed in one session, all verified live:

- **`stratum kit status` / `stratum kit sync`** (`internal/kit`). The kit
  (built-in plugins + schemas) can drift from its source when a config dir
  is edited in place. `status` compares the installed kit against its
  source by SHA-256 content hash per plugin and reports same/added/changed/
  removed; `sync` mirrors the source into the kit home (removing plugins
  absent from the source). `schema/` travels with the kit but is not a
  plugin axis. `[kit].kit_source` in config.toml names the source; the
  resolver order is config -> `$STRATUM_KIT_SOURCE` -> a self-contained
  config dir -> `~/.stratum/kit`. Self-sync is refused. Live config sets
  `kit_source` to the repo `config/`; 17 plugins synced, drift none.

- **`stratum plugin list|eject|diff|reset`** (`internal/plugin`, ADR-004
  Accepted for these verbs). `eject <axis>/<name>` copies a built-in
  plugin's whole bundle into the user plugin home as `user/<key>` so the
  operator can edit it; `diff` compares an installed plugin against its
  built-in source file by file (empty for a non-ejected plugin, not an
  error); `reset` restores the built-in and removes the ejected copy,
  pruning the axis dir when it empties. `list` shows built-in and ejected
  plugins. Verified live with a marker-script proof: an ejected
  `components/pi/install.sh` ran on `apply`, and `reset` restored the
  built-in. `plugin new`/`validate`/`source` stay deferred (ADR-004).

- **`stratum status` shows agent capabilities** (`cap:route,packages,mcp`
  per machine, from `config.Doc.AgentCapabilities`). Resolves ADR-009's two
  open questions: the status surface is yes, capability parameters are no.

- **`default_agent` accepts an agent CLI name** (not only a component
  key). An agent's identity is its executable name
  (`AgentContract.EffectiveCLI`), so a namespaced `user/pi` plugin keeps
  `default_agent = "pi"` valid. The CLI-name check runs first; the
  component-key check is the fallback. Bug found by the eject work: a
  machine installing `user/pi` failed validation on `default_agent = "pi"`.

- **auth.json placeholder root cause**: the committed template was named
  `config/auth.json` with `REPLACE_ME` placeholders, and a whole-directory
  copy of `config/` into `~/.config/stratum/` (the documented path, and
  what `/tmp/deploy-stratum-config.sh` did) overwrote live secrets. The Go
  binary never writes auth.json. Fix: `git mv config/auth.json
  config/auth.example.json`; the repo template is now an example, and
  live `auth.json` lives only at `~/.config/stratum/auth.json` (mode 600).

- **t3 client records the linked environment id**: the kit passes the
  machine name as a 4th arg to client `link.sh`; t3's `link.sh` records
  the environment id from `t3 environment list --json` in
  `<state>/client-links/t3/<machine>.json`, and `unlink.sh` prefers that
  id, falling back to matching the machine name. A stale record is dropped
  after a successful unlink; a record for a still-linked id survives.
  Closes the "record linked environment id for delete unlink" item from
  headless-pairing.md. `--from` batch linking stays deferred (it does not
  fit the per-machine pairing-token flow).

202 tests pass in 8 packages; gofmt and go vet clean.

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

`runtime` is overloaded - a component names the engine it runs in, a
machine names the engine the host has - and the plan preferred the
component's choice, so it could print a step the host cannot run.
`config validate` now compares the two whenever both are set and refuses a
container engine the machine does not declare, naming the machine, the
component, the required engine and the declared one. `plan` and `apply`
already validate first, so neither reaches the impossible step.

Verified: a docker machine running a podman component is refused by both
`stratum config validate` and `stratum plan`; the repo's own config (all
components bare on a podman host) still validates clean.
failures, and `plan`/`graph` render from the same structures.

## Client link health in status and doctor (2026-12-08)

`stratum apply` records a T3 link in `<state>/client-links/t3/<machine>.json`
and nothing read it back, so a link unlinked by hand, a revoked credential
or an offline peer left every verb green. `status` now reads that record
(environment id only) and asks `t3 environment list --json` whether the
environment still exists:

- `internal/status/client_links.go`: `ClientLinkHealth` per declared t3
  client with state `not_linked`, `present`, `missing` or `unknown`. The
  environment list is parsed tolerantly (the CLI prints upgrade notices on
  stdout) and bounded by a 30s timeout.
- `MachineRow.ClientLinks` renders as a LINKS column plus a detail line.
  A missing environment is drift; a live probe that cannot reach the peer
  is a failure. `--live` adds `status` and `lastError`, with bearer tokens,
  URL credentials and query values redacted.
- `doctor` adds one `client links` check and fails a recorded link whose
  environment is gone. An unreachable peer and a link that could not be
  checked (client missing, slow or broken, record unreadable) stay
  details: all are transient or unverifiable, not known to be wrong, so a
  healthy fleet does not exit nonzero because the client could not be
  asked.
- The report's colours follow the same severities as the row state: a
  missing link is drift (yellow), a live peer that cannot be reached is a
  failure (red), an unverifiable link is yellow. A missing link also
  stays drift through every settle pass, so the row never settles back to
  `ok`.
- `Doc.ClientRecordDir` is the one place that resolves the record
  directory, shared by apply and status, so a namespaced client key cannot
  make the two disagree.

Verified against a temporary fleet with a stub `t3`: present -> `linked`,
empty list -> `missing` (drift, exit 1), unreachable + token-bearing
`lastError` -> `fail` with the token redacted, no record -> `not linked`
(exit 0), `t3` off PATH -> `unknown`.
