# What is implemented

The record of what landed, and why it was built that way.

## 2. Ported baseline components are untested

`references/` (the bash baseline) had 3 scripts that were not components
in early v1. All three are now ported, so v1 ships 11 components:

| Baseline script | Lines | Now | Tested? |
|---|---|---|---|
| `provider.sh` | 86 | `components/magpie-hub-provider/` | live on build-runner |
| `magpie-sync.sh` | 207 | dropped (see below) | n/a |
| `ext-deps.sh` | 154 | `components/pi-ext-deps/` | never run against a target |

The domain rules in each are preserved (the `s3 off` before `s3 on`
ordering, the section allowlist, the fail-closed dcg install). What
changed is only the argument plumbing: positional args became
`STRATUM_COMPONENT_<KEY>` env vars and `$STRATUM_SECRETS_DIR/<file>`
staged secrets, matching the other components.

`magpie-sync` was dropped: a Remote magpie provider whose key may use
all of the hub already carries the hub's library (skills, prompts, MCP
servers) across, so an S3 transport duplicates a path magpie already
has. The three S3 secrets left the fleet registry with it.

---
---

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

## kind = "package" (2026-07)

The fifth component kind. A package declares an artifact an AGENT installs
into itself: the kit names the agent (`targets`) and the spec (`source`),
runs the agent's own installer, and asks the agent to remove it on teardown.
The agent keeps the clone, runs the repo's postinstall, and records the
package in its own settings, so `pi update` / `pi remove` keep working
without the kit.

Why it exists: the old `pi-extensions` was `kind = "sync"`, copying a tree
into the extensions directory. That bypassed Pi's package mechanism — no
settings entry, no update path — and needed a second component
(`pi-ext-deps`) to install the binaries the extensions expected. Pi's
postinstall now owns those binaries, so both components are gone.

Schema: `runtime`, `targets` (an agent component) and `source` are required;
`install_version`, `daemon`, `container`, `program`, `agent`, the sync fields
and `secret_bindings` are rejected. `source` reaches the scripts as
`STRATUM_COMPONENT_SOURCE` in both `install.sh` and `uninstall.sh`, because
it is a manifest field, not a `[config]` key.

Validation rejects a package with no `source`, with no `targets`, or whose
`targets` is not an agent. Plan renders it as `package  <source>, via <agent>`.

Live-tested: `pi install --no-approve git:https://github.com/tan-yong-sheng/pi-extensions`
installs the package and its postinstall dependencies; `pi remove` drops it.

## Preflight gate (2026-07)

`apply` now proves every credential a machine needs resolves BEFORE the
origin creates anything. Without it, a missing secret was discovered
mid-flight: the origin created the machine, some components installed, and
only then did a secret lookup fail - leaving a half-configured machine the
operator had to delete by hand.

`internal/apply/preflight.go` checks two things, for one machine, before
`ensureOrigin`:

1. **Secrets.** The union of component `secret_bindings`, `machines.<m>.secrets`
   and `machines.<m>.secret_env` values, each resolved through the same
   `resolveSecret` apply uses. Values are never printed - only the error.
2. **Origin credentials.** The origin plugin's `[auth].keys` must be present
   and non-empty in `auth.json origins.<instance>`. A machine with no origin
   (ssh/address) is skipped: it is reached with the operator's own ssh setup,
   which preflight cannot verify without connecting, and connecting is what
   preflight exists to avoid doing early.

It collects every problem rather than stopping at the first, so one run names
them all. Component resolution moved ahead of `ensureOrigin` too, since it is
pure config work.

**Placeholder detection (2026-07).** A third check rejects template values.
The committed `config/auth.example.json` ships `REPLACE_ME` for every
credential (renamed from `config/auth.json` after the placeholder-rewriting
incident: a whole-directory copy of the config dir overwrote the live
`auth.json` with the template, destroying real secrets - the file is now
named so a copy can never produce `auth.json`). Pointing `apply` at the
repository config fails preflight - correctly. But the
error used to read like a dead key, and the provider's own 401 (`malformed
API key: expected ibk_...`) gave no hint that the config was a template. Now
`isPlaceholder` matches whole values case-insensitively (`replace_me`, `todo`,
`fixme`, `changeme`, `your-token`, `your-api-key`) and the message names the
config dir, so a template is unmistakable from a revoked key. Substrings do
not match: a real key containing one of these words is unaffected. The value
is never printed.

Live-tested with a stub origin: a missing `secret_env` secret and a missing
origin key each fail with `machine box preflight failed:` and NO origin call;
with both present, apply proceeds to `machine box applied`. 75 tests pass
(8 preflight/placeholder cases).

Note: preflight checks PRESENCE, not validity. A well-formed but revoked key
still passes preflight and fails at the origin's `exists` verb - which also
runs before `create`, so no machine is made either way.

## Live status probes (2026-07)

`stratum status` stays config-only by default; `stratum status --live` adds
probes run ON each machine. The component `probe` field existed in the schema
and in five manifests but was never executed - this wires it up.

`internal/status/live.go` reuses Status's report, then for each origin-backed
machine: checks reachability with one `origin exec ... true`, then runs each
component's `probe` through the origin's exec verb and reports pass/fail. A
machine that cannot be reached is a Problem, not a fatal error, so one dead
host does not hide the others. ssh/address machines are skipped explicitly,
because live status cannot verify the operator's own ssh setup without
connecting.

The probe runs under a 30s timeout so a wedged machine cannot hang the verb.
Output is not interpreted - only the exit code. Secret values are never
printed; the origin env is built from auth.json exactly as apply builds it.

Live-tested against a stub origin: a passing probe reports `probe pi: ok`, a
failing one reports `box/magpie: probe failed (magpie --version) exit 1`, and
a dead origin reports `unreachable: origin exec exited 2`. Against the real
build-runner the dead Instabox key correctly surfaces as unreachable.
68 tests pass (3 new).

## Sync uninstall (2026-07)

`delete --uninstall-first` now handles `kind = "sync"`. Only `mode = "copy"`
is reversible: copy never deletes, so its receipt names exactly the files it
wrote and its backup holds the operator's originals. `uninstallSync` restores
each backed-up original first, then removes the kit-created files that have
no backup, drops empty directories, and removes the receipt. It is idempotent
(a missing receipt is a no-op) and never touches a file the receipt does not
name.

`mode = "mirror"` is a no-op by design: mirror makes the destination match the
source and deletes everything else, so there is no receipt and nothing safe to
remove by name. Guessing would delete the operator's files.

Live-tested against a temp tree: a backed-up file came back as its original, a
kit-created file was deleted, the receipt was removed, backups were preserved,
and a second run reported "no receipt ... nothing to remove". 71 tests pass
(3 new).

## Dotfiles dropped (2026-07)

The `dotfiles` sync component is removed. It existed to ship a tracked
dotfiles tree with a dcg merge-guard policy; that workflow was retired (dcg
is now a warn guard, not a merge guard), so the component no longer earns its
place. Its `source = "archive:dotfiles"` never resolved to a real archive, so
`apply` on dev-box would have failed at that step - removing it also removes
the last broken step in the plan.

Nothing else was removed. `kind = "sync"`, its schema fields, the
receipt/backup contract, and the copy-mode uninstall path all stay: they are
general capability, not dotfiles-specific, and a future sync component can use
them. The agent contract keeps `dotfiles_dir` for the same reason - it is one
field among several that sync components resolve through `{target.*}`.

dev-box drops from 11 plan steps to 10.

## Component update path (2026-07)

`stratum update` upgrades already-installed components in place. A component
opts in with an optional `update = "update.sh"` manifest field, a sibling of
`install` / `uninstall`. The kit runs it only when the component's probe
passes (it is present and healthy), then re-runs the probe after - a probe
failure after a successful script is the real failure signal.

`configure` and `sync` cannot declare `update`: their "update" is re-running
`install.sh`, which `apply` already does. `stratum update` skips components
without `update` silently and components whose probe fails (not installed or
unhealthy - run `apply` first).

Four components ship `update.sh` in v1: magpie (`magpie update`), t3
(`t3 update`), pi (`pi update --self`), and pi-packages
(`pi update --extension "$STRATUM_COMPONENT_SOURCE"`). Each is a thin
wrapper around the vendor's own updater; the kit does not reimplement
upgrade logic. tailscale and agent-browser are deferred.

Version tracking is deferred: `update --dry-run` says "would update", not
"0.1.5538 -> latest". Two candidate designs (a `version_probe` field vs an
on-host state file) are documented in `docs/design/component-update.md` and
settle after "would update" proves annoying in practice.

`stratum update [dir] [--host NAME] [--component NAME] [--dry-run]` shares
ordering, preflight, origin handling and secret staging with `apply`, but
filters to components that declare `update`. 80 tests pass (5 new).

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
