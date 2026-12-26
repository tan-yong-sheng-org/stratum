# ADR-025: the web surface gets machine and app lifecycle writes

## Status

Accepted 2026-12-26. This ADR supersedes one clause of ADR-021 and
nothing else. The owner's approval is recorded below.

The scope is approved, not built. At this branch no web route writes a
fleet apply, a machine create, a delete, a start, a stop, an app
install, an app update or an app uninstall, and no check that would
prove one has run. The decision fixes the boundary the surface must
meet; the implementation and its checks are separate work, tracked in
`docs/plan/web-ui.md`. The work that follows it spends no model run and
no money.

Approval: I approve the web-write scope in ADR-025: apply, create,
delete, start, stop, install, update, and uninstall. (owner,
2026-12-26)

## Context

ADR-021 (Accepted in effect on the `feat/web-ui` branch) settled the web
surface's write boundary at exactly one thing: the fleet config file,
edited as text, plus two compose-only forms that produce config text and
two other checked writes (a component overlay, a gateway key). Its
"Fleet admin: the config edit only" section says, verbatim
(`docs/adr/ADR-021-web-surface-and-operator-sessions.md:297-301`):

> Everything else in fleet admin stays out: no apply, no create, no
> delete and no lifecycle, ever. Those are the CLI's job, because a
> human checks what a change does to a remote machine there. The surface
> shows the diff and the CLI command for each of them, instead of a
> button that does nothing.

Round-10 answer E repeats the same boundary
(`docs/adr/ADR-021-web-surface-and-operator-sessions.md:312`): "Write
only. The page shows the diff, and the operator runs plan then apply in
the CLI."

The owner has since said the surface is not enough: "I feel your
UI/UX still very hard to understand and I don't have much control on
the machines to create, start, stop, delete and apps to install,
uninstall, update." That is a decision request, and this ADR is the
decision record for it.

The code already holds most of what such a boundary needs. The safety
machinery of the config editor (check-before-write, stale-save refusal
by hash, atomic write, one save at a time) is in
`internal/webui/configedit.go` and `internal/webui/overlay.go`; the
listener's loopback-only bind, per-run token, Host check and Origin
check are in `internal/webui/webui.go`. The writes themselves live in
`internal/apply` and are already callable without a terminal: the MCP
server calls `apply.Start` and `apply.Stop` today
(`internal/mcp/tools.go:642`, `internal/mcp/tools.go:662`), and
`apply.Delete`, `apply.Run` and `apply.RunUpdate` take an options
struct. The prompts are the catch: the delete confirmation reads
`os.Stdin` directly (`internal/apply/delete.go:88-89`), while the
lifecycle confirmation can be answered through `LifecycleOptions.Yes`
and `LifecycleOptions.Writer` (`internal/apply/lifecycle.go:25`,
`internal/apply/lifecycle.go:30`) - which is exactly how the MCP server
calls `apply.Start` and `apply.Stop` today
(`internal/mcp/tools.go:642`, `internal/mcp/tools.go:651`,
`internal/mcp/tools.go:669`, `internal/mcp/tools.go:673`,
`internal/mcp/tools.go:676`, `internal/mcp/tools.go:678`).

What does not exist is the boundary itself: which of those writes the
web surface may reach, under which rules, and what stays out.

## Decision

ADR-025 supersedes exactly one clause of ADR-021: the sentence at
`docs/adr/ADR-021-web-surface-and-operator-sessions.md:297-301` - "no
apply, no create, no delete and no lifecycle, ever" - and its
reinforcement in round-10 answer E at line 312. Under this ADR the web
surface may drive the machine and app lifecycle writes listed in the
ownership matrix below, each behind the safety rules of the section
"Safety rules a web write must reuse".

ADR-025 does NOT supersede:

- The loopback-only bind (`internal/webui/webui.go:113` `Listen`,
  refusal text at `internal/webui/webui.go:119`, default
  `127.0.0.1:8790` at `internal/webui/webui.go:41`).
- The per-run token minted in memory (`internal/webui/webui.go:337`
  `mintToken`, `internal/webui/webui.go:63`; `cmd/stratum/web.go:5-6`),
  its constant-time compare (`internal/webui/webui.go:305`
  `tokenMatches`), its three acceptance paths
  (`internal/webui/webui.go:290` `authorized`), and the rule that the
  token never reaches the page (`internal/webui/webui.go:190` `page`).
- The Host check (`internal/webui/webui.go:225` `guard`,
  `internal/webui/webui.go:247` `localHost`) and the Origin check
  (`internal/webui/webui.go:262` `localOrigin`).
- The read-only-until-approved posture of the config editor itself:
  check-before-write (`internal/webui/configedit.go:176`
  `checkConfigAgainst`), stale-save refusal by hash
  (`internal/webui/configedit.go:139`), atomic write with mode kept
  (`internal/webui/configedit.go:147`, `internal/webui/configedit.go:255`
  `writeFileAtomic`), one save at a time (`internal/webui/configedit.go:132`
  `s.cfgMu`). These stay exactly as ADR-021 lines 276-285 set them.
- The propose-without-writing path for the compose forms
  (`internal/webui/fleetedit.go:87-89`, `internal/webui/fleetedit.go:90`
  `apiFleetMachine`, `internal/webui/fleetedit.go:156` `apiFleetApp`,
  `internal/webui/fleetedit.go:208` `writeProposal`,
  `internal/webui/fleetedit.go:30` `FleetProposal`). A form still
  returns text, diff, hash and the CLI command; a lifecycle button is a
  different thing and is covered by the rules below.
- The never-on-a-cloud-VM confirm (`internal/webui/fleetedit.go:138`
  `notLaptopWarning`, round-10 answer G at
  `docs/adr/ADR-021-web-surface-and-operator-sessions.md:314`).
- The secret non-disclosure rule: the gateway value is written to
  `auth.json`, never shown, never returned
  (`internal/webui/gateway.go:419` `apiGatewaySet`,
  `internal/webui/gateway.go:405` `gatewayRequest`,
  `internal/webui/gateway.go:39` `GatewayForm`,
  `internal/webui/gateway.go:404`; rollback for multi-file writes at
  `internal/webui/gateway.go:597` `trackedWriter`).
- The one-session model of ADR-020
  (`docs/adr/ADR-020-one-session-model-for-cli-mcp-and-web.md`): the
  surface drives `internal/session`, not a second store.
- Everything else ADR-021 decided that this ADR does not name: the
  session schema, the screen picture rules, the device kind staying
  unbuilt, the vocabulary rule.

## Ownership matrix

One row per operation the owner named. "CLI verb" is the command as
typed today; "MCP today" and "Web today" are what the surfaces can
reach at this branch; "Recommended owner" is the surface that should
own the operation once ADR-025 lands, with the reason in one line.

| Operation | CLI verb today (file:line) | MCP today | Web today | Recommended owner | Reason |
|---|---|---|---|---|---|
| Apply a fleet config | `stratum apply [dir] [--host NAME] [--component NAME] [--dry-run] [--force]` (`cmd/stratum/main.go:79`, usage `cmd/stratum/main.go:133`; runs `internal/apply/apply.go:48` `Run`) | No - no apply tool exists (`internal/mcp/tools.go:74-207` lists 7 tools, none is apply) | No - compose forms only, no apply route (`internal/webui/fleetedit.go:87-89`) | Web, plan-then-apply | The owner asked for control; `--dry-run` already gives the plan-only half (`internal/apply/apply.go:34`), and the surface already shows diffs. |
| Create a machine | No dedicated verb; creation happens inside `stratum apply` via `internal/apply/machine.go:402` `ensureOrigin` (origin `create` verb) | No | Compose-only: `internal/webui/fleetedit.go:90` `apiFleetMachine` writes config text, never creates on the provider | Web, through apply | Creating without applying leaves a config entry for a machine that does not exist; the create guard (`internal/apply/createguard.go:94` `guardCreate`) and create gate (`internal/apply/creategate.go:85` `acquireCreate`) already protect the provider side. |
| Delete a machine | `stratum delete [dir] --host NAME [--yes] [--uninstall-first] [--uninstall-only] [--purge] [--force]` (`cmd/stratum/main.go:83`, usage `cmd/stratum/main.go:149`; runs `internal/apply/delete.go:50` `Delete`) | No | No | Web, behind a typed confirm | Destructive and remote; the surface must reproduce the `--yes` gate (`internal/apply/delete.go:88`) and the adopted-origin `--force` gate (`internal/apply/delete.go:78`) as explicit UI confirms, never defaults. |
| Start a machine | `stratum start [dir] --host NAME \| --all` (`cmd/stratum/main.go:93`, usage `cmd/stratum/main.go:168`; runs `internal/apply/lifecycle.go:38` `Start`) | Yes - `start_machine` (`internal/mcp/tools.go:180`, handler `internal/mcp/tools.go:642` `runStartMachine`, calls `apply.Start` at `internal/mcp/tools.go:676`) | No | Web | Already proven callable without a TTY by the MCP server; `LifecycleOptions.Writer` takes a buffer (`internal/apply/lifecycle.go:30`) so progress can be captured for the page. |
| Stop a machine | `stratum stop [dir] --host NAME \| --all [--yes]` (`cmd/stratum/main.go:95`, usage `cmd/stratum/main.go:170`; runs `internal/apply/lifecycle.go:42` `Stop`) | Yes - `stop_machine` (`internal/mcp/tools.go:194`, handler `internal/mcp/tools.go:651` `runStopMachine`, answers the prompt with yes via `LifecycleOptions.Yes` at `internal/mcp/tools.go:673`) | No | Web | Same as start, plus the confirmation the CLI asks first (`internal/apply/lifecycle.go:65-71`) becomes a web confirm the operator clicks. |
| Install an app | No verb of its own; install is a step inside `stratum apply` (`internal/apply/component.go:18` `applyComponent`) | No | Compose-only: `internal/webui/fleetedit.go:156` `apiFleetApp` writes config text | Web, through apply | Installing is what apply does to a component; a separate install verb would be a second path to the same code. The Apps screen form already names the component. |
| Update an app | `stratum update [dir] [--host NAME] [--component NAME] [--dry-run]` (`cmd/stratum/main.go:81`, usage `cmd/stratum/main.go:141`; runs `internal/apply/update.go:35` `RunUpdate`) | No | No | Web, plan-then-apply | `--dry-run` exists (`internal/apply/update.go:28`); only components declaring an `update` script are touched (`internal/apply/update.go:9-11`), so the page can say plainly when there is nothing to update. |
| Uninstall an app | No verb of its own; reached through `stratum delete --uninstall-first` / `--uninstall-only` (`cmd/stratum/main.go:149`; runs `internal/apply/delete.go:260` `uninstallComponents`) | No | No | Web, through delete | Uninstall is a mode of delete, not a separate operation; giving it its own button would hide the `--purge` interaction (`internal/apply/delete.go:60`). |

Rows: 8. Every row names one recommended owner; none is "both" or
"decide later". Where the recommendation is "through apply" or "through
delete", the surface exposes the lifecycle verb and the plan/apply
machinery underneath stays the single writer - the web surface does not
get a private path into `internal/apply`.

## Safety rules a web write must reuse

Every rule below is already implemented for the config editor or the
listener; a web lifecycle write inherits them. Where the surface has no
machinery for a rule today, the gap is named.

1. **Confirm before write.** The CLI's own confirmations are the model:
   stop asks first (`internal/apply/lifecycle.go:65-71`, `--yes` at
   `cmd/stratum/lifecycle.go:32`), delete asks first and prints "A
   destructive remote delete is never implicit"
   (`internal/apply/delete.go:85-90`). The web surface has no generic
   confirm component today - the only confirms are the non-laptop
   warning (`internal/webui/fleetedit.go:138` `notLaptopWarning`) and
   the gateway secret's 409 on an existing value
   (`internal/webui/gateway.go:480-484`). **To build:** a confirm step
   in the page that names the machine, the operation and the consequence
   before the POST is sent; the server must treat a missing or false
   confirm as a refusal, the way `apiFleetMachine` treats `confirm`
   (`internal/webui/fleetedit.go:105-110`).

2. **Show the diff before write.** The config editor already returns a
   line diff (`same`/`add`/`remove`,
   `internal/webui/configedit.go:44-62`) and the compose forms return a
   `FleetProposal` carrying text, diff, hash, checks and the CLI
   command (`internal/webui/fleetedit.go:30-48`). For lifecycle writes
   the "diff" is the plan: `plan.Build` (`internal/plan/plan.go:41`)
   computes the steps without touching a machine, and `apply.Run`'s
   `opts.DryRun` (`internal/apply/apply.go:34`) prints them. **To
   build:** a plan preview endpoint that runs the plan half and returns
   the steps; the page shows them before the apply POST. Nothing like
   this exists in `internal/webui` today.

3. **Refuse a stale save.** The hash-of-what-was-shown rule is
   `internal/webui/configedit.go:139` (HTTP 409, "the file changed
   since you opened it") and the overlay variant at
   `internal/webui/overlay.go:131`. For lifecycle writes the analogue
   is the machine's observed state: a start pressed against a machine
   the origin reports as already running, or a delete against a
   machine whose config entry changed since the page loaded, must be
   refused, not silently applied. **To build:** the lifecycle handlers
   must re-read the config (and where cheap, probe the origin) inside
   `s.cfgMu` (`internal/webui/configedit.go:132`) before acting, and
   return 409 on drift. No such check exists today because no lifecycle
   handler exists.

4. **Loopback-only bind.** `internal/webui/webui.go:113` `Listen`
   refuses any non-loopback address (`internal/webui/webui.go:119`);
   default `127.0.0.1:8790` (`internal/webui/webui.go:41`). Unchanged
   by this ADR; every new route inherits it because `Handler` wraps the
   whole mux in `s.guard` (`internal/webui/webui.go:157`,
   `internal/webui/webui.go:182`).

5. **The per-run token that never reaches the page.** Minted per run in
   memory (`internal/webui/webui.go:337` `mintToken`,
   `internal/webui/webui.go:63`), printed once in the URL
   (`cmd/stratum/web.go:5-6`), moved into an HttpOnly cookie and out of
   the URL on first load (`internal/webui/webui.go:190` `page`),
   compared in constant time (`internal/webui/webui.go:305`
   `tokenMatches`), accepted three ways (`internal/webui/webui.go:290`
   `authorized`). New routes get it free through `s.guard`; nothing new
   to build.

6. **The Host check.** `internal/webui/webui.go:225` `guard` calls
   `localHost` (`internal/webui/webui.go:247`); a foreign `Host` is 403
   (`internal/webui/webui.go:228-231`). Inherited by every route;
   nothing new to build.

7. **The Origin check.** `localOrigin` (`internal/webui/webui.go:262`)
   refuses a foreign `Origin` with 403 (`internal/webui/webui.go:232-235`).
   Inherited by every route; nothing new to build.

8. **Never display a secret value.** The gateway form is the pattern:
   `GatewayForm` has no value field (`internal/webui/gateway.go:39`),
   `gatewayRequest.Value` is write-only (`internal/webui/gateway.go:405`),
   and the doc comment says "The value never comes back. It is read,
   written and dropped." (`internal/webui/gateway.go:404`). The fleet
   config edit shows secret *names*, never values, because the config
   file itself only carries names. Any lifecycle write that touches
   secrets (e.g. `--purge` paths that read `auth.json`) must keep this
   rule: no response body, no page state, no log line carries a secret
   value. The origin-side scrub (`internal/apply/scrub.go`, ADR-019)
   covers error text that might echo one.

9. **One save at a time.** `s.cfgMu` (`internal/webui/configedit.go:132`)
   serializes read-compare-write so two saves cannot both pass the
   staleness check. Lifecycle writes that mutate shared state (the
   lockfile, link records, `auth.json`) need the same serialization or
   a wider lock; **to build:** decide whether `cfgMu` is the right lock
   or a second `lifecycleMu` is needed, and hold it across the remote
   call's decision point, not across the whole remote call (a remote
   call can take minutes; holding a mutex that long would stall config
   saves - the check-then-act window must be closed by re-reading state
   inside the lock and acting immediately after).

10. **Request body cap.** `maxBody` = 1 MiB (`internal/webui/webui.go:53`).
    Lifecycle requests are small (a machine name, an operation, a
    confirm flag); inherited, nothing new.

11. **Security headers and route allowlist.** `securityHeaders`
    (`internal/webui/webui.go:311`) runs before every handler; the
    listener refuses paths outside the registered set
    (`docs/adr/ADR-021-web-surface-and-operator-sessions.md:265-269`).
    New routes register on the same mux and inherit both.

## The agent-cost gate

Every message in an agent session runs a model, so it costs money
(`docs/design/surfaces/cloud-agents.md:7-8`). If Claude Code becomes
the default agent for a machine, the first-run next action must name
the agent and say that a message costs a model run
(`docs/design/surfaces/cloud-agents.md:77-80`, which records this as a
planned rule tied to ADR-025). This ADR states that rule: the surface
may not open an agent session, or nudge the operator toward one,
without the next action naming the agent and the per-message model
cost. This ADR's own work - the boundary, the handlers, the tests -
spends no model run and no money.

## Consequences

What becomes possible once this ADR's scope is built:

- The operator can create, start, stop and delete machines from the
  web surface, and install, update and uninstall apps on them, without
  opening a terminal.
- Plan-then-apply becomes a surface flow: the page shows the plan, the
  operator confirms, the apply runs. `--dry-run` semantics carry over.
- The CLI remains the fallback for everything, unchanged; `stratum
  apply`, `delete`, `start`, `stop`, `update` keep working exactly as
  today.

What stays refused:

- No write reaches a machine the config does not name: the MCP scope
  check (`internal/mcp/tools.go:669` `f.inScope`) has a web analogue
  to build - a lifecycle request naming an unknown machine is refused,
  not resolved.
- No secret value is ever displayed, on any screen, for any write.
- No lifecycle write runs without the confirm and (where the operation
  is destructive or remote) the plan preview.
- The device kind stays unbuilt (`docs/adr/ADR-021-web-surface-and-operator-sessions.md:376-377`,
  `docs/adr/ADR-020-one-session-model-for-cli-mcp-and-web.md:121`).
- Apply, create, delete and lifecycle no longer "stay in the CLI for
  good" (`docs/adr/ADR-021-web-surface-and-operator-sessions.md:390-393`)
  - that sentence is part of the superseded clause.

Open issues this decision touches:

- **#146** "What an agent may do to the fleet on the operator's behalf"
  (open): the web surface is a third client alongside CLI and MCP; what
  an agent driving the surface may do inherits whatever #146 decides
  for agent-initiated fleet writes. This ADR covers the human operator
  at the browser; it does not settle agent authority.
- **#180** "default_agent accepted as an agent CLI name fails at apply
  time" (open): the Machines compose form already asks for a
  `default_agent` (`internal/webui/fleetedit.go` compose path,
  `docs/adr/ADR-021-web-surface-and-operator-sessions.md:287-289`); if
  #180 is fixed by validating the name at compose time, the form's
  check should reuse that validation. Not built here.
- The surface-spec work tracked under `docs/design/surfaces/` and the
  web-ui plan (`docs/plan/web-ui.md`) names the screens this boundary
  lands on; the plan's "What stays in the CLI" table
  (`docs/plan/web-ui.md:300-305`) is superseded in the same clause as
  ADR-021's, and the plan doc now records that on 2026-12-26.

## Out of scope

Each item below is tracked elsewhere; this ADR decides none of them.

- **Device kind.** Declared in the session schema, not built; no origin
  offers a device screen (`docs/adr/ADR-021-web-surface-and-operator-sessions.md:181-183`,
  `docs/adr/ADR-020-one-session-model-for-cli-mcp-and-web.md:143`).
  Tracked by the device-use surface doc
  (`docs/design/surfaces/device-use.md`) and issue #192 "What do the
  device and browser views show?".
- **Agent default-agent resolution.** Which agent a machine runs, and
  the `default_agent` name check that fails at apply time, is issue
  #180; the picker on the session form is a planned gap recorded at
  `docs/design/surfaces/cloud-agents.md:68-75`.
- **The pty question.** Sessions have no pty; `stratum ssh` is the
  interactive path (`docs/design/surfaces/ephemeral-terminal.md:71-72`,
  `:186`). Whether the surface ever grows a real terminal is a separate
  decision, not this one.
- **The MCP session tool.** MCP serves 7 tools, none session-related
  (`internal/mcp/tools.go:74-207`); whether MCP gains session verbs is
  issue #119 "Spec: machine-scoped MCP server and exec verb for
  stratum" territory and is not decided here.
