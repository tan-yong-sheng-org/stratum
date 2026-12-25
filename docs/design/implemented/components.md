# What is implemented: the component model

How a component is declared, ordered, applied and torn down. Moved here
from `implemented.md` so the component record and the fleet record can
each grow without the other.

## 2. Ported baseline components are untested

`references/` (the bash baseline) had 3 scripts that were not components
in early v1. All three are now ported, so v1 ships 15 components:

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

Live-tested when it shipped: `pi install --no-approve git:https://github.com/tan-yong-sheng/pi-extensions`
installed the package and its postinstall dependencies; `pi remove` drops it.
The one component that used this kind, `pi-packages`, was removed on
2026-12-26 at the owner's request, so the kind now ships with no component
of its own. It stays in the schema and in the code: it is the shape the
next package component would take.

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

Three components ship `update.sh` in v1: magpie (`magpie update`), t3
(`t3 update`) and pi (`pi update --self`). Each is a thin wrapper around
the vendor's own updater; the kit does not reimplement upgrade logic.
tailscale and agent-browser are deferred.

Version tracking is deferred: `update --dry-run` says "would update", not
"0.1.5538 -> latest". Two candidate designs (a `version_probe` field vs an
on-host state file) are documented in `docs/design/proposals/component-update.md` and
settle after "would update" proves annoying in practice.

`stratum update [dir] [--host NAME] [--component NAME] [--dry-run]` shares
ordering, preflight, origin handling and secret staging with `apply`, but
filters to components that declare `update`. 80 tests pass (5 new).

## Invalidating a cached component (2026-10)

A `configure` or `sync` component that changes a provider's configuration can
leave a daemon that cached that configuration at boot serving the old answer.
The T3 server is the case that forced this: it probes each provider's status
and model list once, when it starts, and keeps the result. Routing an agent to
a different magpie group after that leaves the server showing the provider it
had before.

A component that invalidates another declares the edge in its manifest:

```toml
invalidates = ["t3"]
```

This is a consequence edge, not a sequence edge. It does not join the Kahn
sort, so the component that invalidates another does not have to run after it.

The invalidated component declares how to be restarted:

```toml
restart = "restart.sh"
```

The script runs on the machine with no arguments and exits non-zero when the
restart fails. The kit pushes it the same way it pushes `install.sh`.

The kit restarts an invalidated component only when the component that names
it changed something. A `configure` or `sync` component learns that through
`STRATUM_CHANGE_MARKER`: the kit sets it to a path on the machine, and the
script touches that path when it changed something. The kit removes the marker
before the run and reads it afterwards. A no-op run does not bounce a healthy
daemon, which is the whole point.

`t3` ships `restart.sh`, which restarts the server's systemd user unit and
says so when the unit is absent. `magpie-agent-routing` declares
`invalidates = ["t3"]` and marks the run only when a routing actually changed.

## T3 service unit is upstream-owned (2026-12)

`config/components/t3/install.sh` used to write `~/.config/systemd/user/t3code.service`
by hand. Upstream T3 owns that exact path: `t3 service install`, `t3 up` and
`t3 update` all render and write the same unit from `apps/server/src/cloud/bootService.ts`.
Two writers, two different templates, and `t3 service status` reported
"needs an update or repair" forever because the on-disk unit never matched
upstream's template.

The component now lets upstream install the service. The bind address and
port go in `{T3CODE_HOME}/service.env` (`T3CODE_HOST=127.0.0.1`,
`T3CODE_PORT=3773`), which upstream's `readServiceEnvironment` reads. That
path is the BASE directory, not the state directory: upstream joins its
base dir with `SERVICE_ENV_FILE`, and the base dir is `T3CODE_HOME` when
the operator set it, else `~/.t3`. `~/.t3/userdata` is a different thing -
it holds `settings.json` and the database - and upstream never looks for
`service.env` there. PATH cannot go into `service.env` either (it is a
managed name upstream refuses), so provider CLI visibility comes from a
systemd drop-in at `~/.config/systemd/user/t3code.service.d/stratum.conf`.

A host provisioned before the path was corrected has stratum's keys in the
old `~/.t3/userdata/service.env`, where upstream ignored them while the
apply log printed `[OK] ... in service.env`. The next deploy migrates
them: only the keys on the ownership list move, because only those are
stratum's, and a key the operator wrote by hand stays in the old file
where upstream will not read it. The migration runs before the
ownership-list consistency check, because that check drops the list when
the new file is absent - and on a legacy host the new file is exactly
what is absent.

The uninstall script removes the drop-in and the stratum keys from
`service.env`, in both the current and the legacy location. Which keys
are stratum's is decided by an ownership list
(`~/.rb-t3-service-env`), not by the value: install.sh appends a key to
that list only when it wrote the key itself, so a host that already had
`T3CODE_HOST=127.0.0.1` keeps it through the uninstall even though the
value is identical to the one stratum would write. A key on the list is
updated in place on a later deploy, and the list is removed with it.

## T3 project declaration (2026-12)

Issue #65: a provisioned T3 host served no project. Upstream `t3 serve`
forces auto-bootstrap off for headless startup
(`apps/server/src/cli/config.ts`, PR #34227), so the server never picks
a project by itself - and with no project, the linked-environment MCP
surface stratum's `clients/t3` relies on has nothing to launch against.

The t3 component now declares a project per machine through `per_machine`
keys, set under `[machines.<m>.overrides.t3]`:

- `project_path` - the workspace root the server serves as a project
  (required to enable; `~` expands).
- `project_title` - optional title passed as `--title`.
- `project_tracks` - optional comma-separated folders passed as
  `--track`, for folders outside the workspace root the project also
  works in.

`install.sh` ends by running `project.sh`, which no-ops without
`project_path`. A declared path that does not exist fails the install -
a silently skipped declaration reproduces the bug this fixes. Tracked
folders get the same check.

Idempotency: upstream has no `t3 project list`, and `t3 project add`
fails with ProjectAlreadyExistsError ("An active project already exists
for '<root>'") for a path that is already an active project. The script
treats that specific failure as success - it IS the desired end state -
and any other failure is fatal. An archived project at the same path is
restored by the same command. A changed declaration re-runs install.sh
because the merged config feeds the component's config hash.

Two limits of that idempotency are handled rather than hidden:

- The already-exists failure has to name the DECLARED path. An
  "already exists" that names a different path means the server still
  serves the old project, so the script fails instead of reporting
  success for a declaration that did not take effect. The comparison is
  against the RESOLVED path, because upstream reports the resolved
  root - a declaration with a trailing slash, or a $HOME that is a
  symlink, would otherwise miss and fail a converged host. The
  resolution is portable: `realpath -m` is a GNU flag that BSD realpath
  (macOS) does not have, so the script resolves the path with `realpath`
  when the host has one, and folds it in the shell when it does not -
  a `cd -P`/`pwd -P` pair for a directory that is there, and a
  path-segment walk for one that is not. No external tool decides the
  split, so the `--` operand separator that strict BSD `dirname` and
  `basename` do not share is never needed.
- Upstream does not apply a new `project_title` or a new `project_track`
  to a project that is already registered. The script cannot make that
  happen, so it warns that the declaration was not applied instead of
  letting the operator believe it was.

No restart is needed: `t3 project add` goes through
`RunningServer.changeState`, which prefers the live server (the mutation
is applied and visible to clients immediately) and only writes the
server's own state directly when no server answers - the same state the
server reads at next boot.

Removing the declaration does not remove the project: the server's
project list is upstream state, and `t3 project remove` stays a manual
action. `project_title` applies at creation; renaming an existing
project is `t3 project rename` by hand.

The override table for "t3" feeds both the t3 component and the t3
client, because a name can be both. Both sides therefore declare the
same key set: the component's `per_machine` list carries the three
project keys, and the client's list carries them too, or the client
linker would reject a table that config.toml accepts.

The client then drops them again, in its `ignored_overrides` list. The
link hash is made of the merged config, so a component-only change - a
new project_path - would otherwise move the hash and force the
environment to pair again for a value the client never reads.

## Component capabilities (2026-12)

ADR-013: a component can say what it brings. The manifest carries a
top-level `capabilities` array, free-form like the agent contract's
capabilities (ADR-009):

```toml
name = "agent-device"
kind = "install"
capabilities = ["device"]
```

`config/schema/component.schema.json` holds the property, because the
manifest schema is `additionalProperties: false` and a new key needs
one.

Validation in `internal/config/validate_component.go` checks only what a
free-form set can get wrong: a name that is empty after trimming, and
two names that differ only in case. The kit carries an unknown name
through unchanged, so a plugin can add a capability without a kit
change.

The report is its own field. `internal/config/componentcapabilities.go`
resolves, per machine, which components offer which capability, and
`internal/status` prints them as `component_caps`
(`device:agent-device`) next to the agent `capabilities` line; the
report JSON carries `component_capabilities`. The agent field is
unchanged and still means only what the machine's agents can be asked to
do.

## Sync paths per target agent (2026-12)

A sync component that reaches several agents gives each agent its own
destination, receipt and backup. Before this change only `destination`
could name a target field, so a wildcard component shared one receipt
across the agents: the first uninstall deleted the receipt and the
other agents' files were left behind with nothing naming them.

`receipt` and `backup` now resolve `{target.<field>}` the same way
`destination` does, and the fields come from the agent contract
(`config_dir`, `config_path`, `dotfiles_dir`, `extensions_dir`,
`route`, `route_probe`, `skills_dir`). The kit resolves them per target
before it builds the remote script's environment, so the script that
writes to the destination also writes to that agent's receipt.

An agent that cannot host the component is skipped, not failed. With
`targets = "*"`, an agent whose contract does not declare a directory
the component needs (a skill bundle that needs `skills_dir`, for
instance) is skipped with a line naming the missing field, and the
component still lands in the agents that can host it. A *named* target
that cannot host the component is an error: the operator asked for the
files to land there. A field name outside the agent contract is a typo
and stays an error for a wildcard target too, because skipping it would
hide the mistake.

Uninstall mirrors the rule: an agent that was never synced into has
nothing to remove, so it is skipped instead of failing.

The uninstall script expands a leading `~` at run time, the same way the
apply script does. It used to expand it in Go and then quote the result,
which turned `~/.pi/agent` into a literal `$HOME/...` string that could
never match the receipt the apply script had written.

None of the three paths may name `{target.config_path}`, the agent's own
configuration file. The destination is a directory, so naming the file
would have the sync treat it as a directory. The receipt is a file the
kit owns: the copy overwrites it with the list of files it wrote, and
the uninstall deletes it, so a receipt on the agent's configuration file
would take that file with it. The backup is a directory the copy fills
with the operator's displaced files, and it could not be created on a
file. The refusal happens at validation time as well as at apply time,
because the advice has to be followable: the operator is pointed at
`config_dir` instead. A sync with no target agent uses its paths
literally, so a path that happens to be named `{target.config_path}` is
accepted there.

Files: `internal/apply/sync.go` (path resolution, the skip rule, the
environment), `internal/apply/sync_uninstall.go` (the per-target
uninstall and the `~` expansion), `internal/config/validate_component.go`
(the validation-time refusal).

Verified: `internal/apply/sync_test.go` and `internal/apply/sync_uninstall_test.go`
drive the kit against a fake origin with two agents on one machine - one
that declares a skills directory, one that does not - and check that the
first agent gets the bundle, the second is skipped, and that each
agent's uninstall removes only its own files.
