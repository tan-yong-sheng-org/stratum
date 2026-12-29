# What is implemented

The record of what landed and why it was built that way. It is split by
responsibility so each part can grow on its own:

- [`capability-matrix.md`](capability-matrix.md) - **what the code does
  today, per domain**, with the file that proves each row: implemented,
  partial, planned or unsupported.

- [`implemented/components.md`](implemented/components.md) - the component
  model: kinds, the ported baseline, preflight, probes, sync uninstall,
  the update path.
- [`implemented/t3-component.md`](implemented/t3-component.md) - the T3
  component: the service unit upstream owns, and the project a provisioned
  host serves.
- [`implemented/component-declarations.md`](implemented/component-declarations.md) -
  what a component declares: capabilities, and the sync paths it writes per
  target agent.
- [`implemented/fleet.md`](implemented/fleet.md) - fleet state and the CLI:
  applying and recording, the kit and plugin homes, capabilities,
  skipping unchanged components.
- [`implemented/fleet-exec.md`](implemented/fleet-exec.md) - code drift, the
  origin credential check, and `stratum exec`.
- [`implemented/fleet-remote.md`](implemented/fleet-remote.md) - `stratum
  ssh` and `stratum mcp`, the two verbs that reach one machine directly.
- [`implemented/systemd-env.md`](implemented/systemd-env.md) - the machine
  environment reaching `systemd --user` services: the opt-in list, the
  env file, the drop-ins, the restart rule and the state.
- [`implemented/cloud-agents.md`](implemented/cloud-agents.md) - the path
  from a declared machine to a coding agent running on it: the config, the
  steps, the proof test, and what is still missing.
- [`implemented/create-pacing.md`](implemented/create-pacing.md) - create
  pacing per provider type and provider cooldowns.
- [`implemented/client-links.md`](implemented/client-links.md) - reading
  client link records back: link health in `status`.
- [`implemented/snapshots.md`](implemented/snapshots.md) - the origin
  snapshot verbs, how the origin's capabilities become visible, and how a
  machine is created from a snapshot.
- [`implemented/t3-browser-host-setup.md`](implemented/t3-browser-host-setup.md) -
  the T3 browser's host support and the launch check that proves the
  sandbox starts.
- [`implemented/kit-and-plugins.md`](implemented/kit-and-plugins.md) - kit
  drift and sync, plugin eject/diff/reset, agent capabilities.
- [`implemented/t3-host.md`](implemented/t3-host.md) - what a machine that
  serves a T3 environment runs: the MCP endpoint its agents reach, and
  the pointer to the browser's own page.
- [`implemented/t3-telemetry.md`](implemented/t3-telemetry.md) - the t3
  component's telemetry decision: off by default, and the value upstream
  can actually parse.
- [`implemented/t3-permission-mode.md`](implemented/t3-permission-mode.md) -
  the permission mode agents start in: upstream defaults to Full access,
  and the kit now lets the operator lower it.
- [`implemented/build-version.md`](implemented/build-version.md) - how a
  build reports which version of stratum it is.
- [`implemented/sessions.md`](implemented/sessions.md) - the session record
  and its event stream: what another process reads to watch a machine's
  sessions and send input to them.
- [`implemented/web-surface.md`](implemented/web-surface.md) - the web
  surface: how a screen is put together, where its state comes from, the
  token's lifecycle, and the rules of the fleet config edit.

Design decisions behind the code live in [`docs/adr/`](../adr/).

## Entries

| Entry | Where | Why |
|---|---|---|
| Ported baseline components | [components](implemented/components.md#2-ported-baseline-components-are-untested) | the 3 loose bash scripts became components |
| `kind = "package"` | [components](implemented/components.md#kind--package-2026-07) | the agent installs its own packages |
| Preflight gate | [components](implemented/components.md#preflight-gate-2026-07) | prove credentials before creating anything |
| Live status probes | [components](implemented/components.md#live-status-probes-2026-07) | `status --live` runs each component's probe |
| Sync uninstall | [components](implemented/components.md#sync-uninstall-2026-07) | a sync component cleans up what it copied |
| Dotfiles dropped | [components](implemented/components.md#dotfiles-dropped-2026-07) | one component per concern, not per file tree |
| Component update path | [components](implemented/components.md#component-update-path-2026-07) | `stratum update` wraps the vendor updater |
| Component capabilities | [component-declarations](implemented/component-declarations.md#component-capabilities-2026-12) | a component says what it brings, so it can be asked for by name |
| `secret_env` and apply | [fleet](implemented/fleet.md#9-secret_env-and-stratum-apply---implemented-live-tested-on-build-runner) | secrets reach a host without being written to config |
| Kit landings | [fleet](implemented/fleet.md#10-kit-landings-receipt-teardown-scratch-cleanup-implemented-2026-12-02) | receipt, teardown, scratch cleanup |
| Overnight port | [fleet](implemented/fleet.md#12-overnight-port-read-only-verbs-sync-clients-containers-sources-implemented-2026-12-03) | read-only verbs, sync, clients, containers, sources |
| `stratum exec` | [fleet-exec](implemented/fleet-exec.md#stratum-exec-one-command-on-one-machine-2026-12-22) | run one command on one machine, pass on its output and exit code |
| `stratum ssh` | [fleet-remote](implemented/fleet-remote.md#stratum-ssh-an-interactive-terminal-2026-12-23) | open a terminal on one machine with the operator's own ssh client |
| `stratum mcp` | [fleet-remote](implemented/fleet-remote.md#stratum-mcp-the-machine-tools-over-stdio-2026-12-22) | the machine tools over stdio, filtered by what the origins in scope can do |
| Auto-tick MCP bridge | [fleet](implemented/fleet.md#13-auto-tick-mcp-bridge-agents-on-fresh-install-implemented-2026-12-03) | bridge agents tick on a fresh install |
| kit status / kit sync, plugin verbs, capabilities | [kit-and-plugins](implemented/kit-and-plugins.md#kit-status--kit-sync-plugin-ejectdiffreset-capabilities-in-status-2026-12-05) | kit drift, user plugin overrides, per-machine capabilities |
| Skip unchanged components | [fleet](implemented/fleet.md#skip-unchanged-components-on-apply-2026-12-05) | `apply` stops reinstalling what is already there (ADR-010) |
| Create pacing | [create-pacing](implemented/create-pacing.md#create-pacing-2026-12-06) | only a create is vendor-visible, so only creates are paced |
| Structured reports, inventory, start/stop | [fleet](implemented/fleet.md#structured-reports-status-inventory-doctor-startstop-2026-12-08) | one report, one renderer, `--json`; declared fleet vs provider account; power verbs |
| Client link health in status | [client-links](implemented/client-links.md#client-link-health-in-status-2026-12-08) | `status` reads the link record back and reports a link that is gone |
| Separate record directories per client source | [client-links](implemented/client-links.md#separate-record-directories-per-client-source-2026-12-08) | two same-named clients from different sources keep their own link records |
| Moving a link to a new address | [client-links](implemented/client-links.md#moving-a-link-to-a-new-address-2026-12-08) | the t3 client drops a stale link before linking a machine's new address |
| Snapshot verbs | [snapshots](implemented/snapshots.md#snapshot-verbs-reach-the-origin-2026-12-08) | `stratum snapshot save|list` reaches the origin's snapshot verb |
| A machine from a snapshot | [snapshots](implemented/snapshots.md#a-machine-from-a-snapshot-2026-12-23) | `origin_settings.snapshot` reaches the origin's create as `--snapshot`, and both origins apply can create through carry it |
| Agent homes and T3 isolation | [agent-homes](implemented/agent-homes.md) | `doctor`/`plan` report when T3 isolates an agent whose user-home paths stratum configures |
| Machine environment reaches systemd services | [systemd-env](implemented/systemd-env.md) | `machine.env` reaches a `systemd --user` unit, with an opt-in per machine (issue #57) |
| T3 browser host setup | [t3-browser-host-setup](implemented/t3-browser-host-setup.md) | the browser's sandbox needs host support, and a profile on disk is not proof it launches (issue #80) |
| Kit status/sync, plugin eject/diff/reset | [kit-and-plugins](implemented/kit-and-plugins.md#kit-status--kit-sync-plugin-ejectdiffreset-capabilities-in-status-2026-12-05) | the kit can drift from its source, and a plugin can be ejected and edited |
| MCP endpoint registration for agents | [t3-host](implemented/t3-host.md#mcp-endpoint-registration-for-agents-2026-12) | an agent on a linked machine reaches its environment's MCP server |
| T3 telemetry is off unless asked | [t3-telemetry](implemented/t3-telemetry.md) | upstream T3 Code enables product analytics outside CI, so a provisioned VM would phone home with no knob to stop it (issue #85) |
| T3 default permission mode | [t3-permission-mode](implemented/t3-permission-mode.md) | upstream defaults agents to Full access; the operator can now lower it (issue #86) |
| The build reports its version | [build-version](implemented/build-version.md) | `stratum version` names the build, so a bug report can name it too |
| A stdio MCP server is registered the same way | [agent-browser-mcp](implemented/agent-browser-mcp.md) | an agent can be told to start a server itself, not only to reach one at a URL (issue #108) |

## What ships now

23 built-in plugins in three axes (4 origins, 16 components, 3 clients),
plus a user plugin home:

- **origins** - `instabox` (owned machines), `sandscale` (owned machines),
  `ssh` (adopted), `local` (`here`).
- **components** - `pi`, `codex`, `t3`, `t3-transport`, `t3-mcp-endpoint`,
  `herdr-core`, `tailscale`, `magpie`, `magpie-agent-routing`,
  `magpie-hub-provider`, `magpie-routing`, `orca`, `pi-packages`,
  `agent-browser`, `agent-context`, `agent-device`.
- **clients** - `t3`, `herdr-app`, `orca`.

Commands: `version`, `config validate|show`, `kit status|sync|budget`,
`plugin list|eject|diff|reset`, `plan`, `apply [--force]`, `update`,
`delete`, `graph`, `status [--live]`, `inventory`, `doctor`, `start`,
`stop`, `exec`, `session open|list|show|input|watch|take|release|close`,
`ssh`, `mcp`, `snapshot save|list`.

State: `<config-dir>/locks/<machine>.toml` records what was applied
(ADR-003); `apply` skips a component whose recorded config hash still
matches (ADR-010).