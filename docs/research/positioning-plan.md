# stratum: the agent-facing surface - implementation plan

Status: plan only. No Go code is written by this effort (wayfinder: plan, don't do).

Evidence labels used throughout:
- [M] measured: read from the repo at the SHA below, or from a primary source on the date shown.
- [G] given: stated by the owner, or locked by a closed issue on the tracker.
- [E] extrapolated: my inference from [M] and [G].

Code SHA: 64a0b4687008541880f27c7545633fec42ef34d9. [M] The Go code at this SHA is identical to
origin/develop de89eac57ed956ea62c5354da9482588e630b097. [M]
GLOSSARY.md is on origin/main only (merged in PR #135); read it with `git show origin/main:GLOSSARY.md`. [M]

------------------------------------------------------------------------
## 0. Verdict

YES to the direction, with one framing correction.

The four things named for the product - cloud agents, remote device use (Linux VM, Android), remote
browser use with GUI, ephemeral sandbox bash - are four CAPABILITIES OF ONE AGENT-FACING SURFACE,
not four product lines. [E, from slices 1, 2, 4, 5]

The surface is two CLI verbs over existing origin verbs:
  1. `stratum exec [dir] --host NAME [--cwd DIR] [--timeout SECONDS] -- <command> [args...]`
  2. `stratum mcp` - a stdio MCP server exposing 7 machine-use tools.

An agent (local or cloud) calls that surface; the target is always a Machine named in the config
document, reached through its Origin, configured by Components. No new axis, no new component kind,
no new lifecycle state. [M, slice 5]

Device use shaped like citrolabs/ego-lite (MIT, 29,039 stars, pushed 2026-12-21) confirms this: ego-lite
delivers itself as an agent skill bundle (`skills/ego-browser/SKILL.md` plus agents, references and
scripts, installed for Claude Code / Codex / Cursor) - exactly a Component of kind `install` with a
free-form capability name, the same shape as the shipped `config/components/agent-browser`. [M,
2026-12-21]

Two honest caveats carried into the plan:
- ego-lite runs on macOS and Windows only; Linux is on its roadmap. [M, README] So a Component
  can install it on a laptop (the `local` origin) today, not on a Linux VM. On Linux VMs the same jobs
  are covered by shipped `agent-browser` and by callstack/agent-device (MIT, 5,836 stars, 2026-12-21;
  transports adb, X11/AT-SPI, CDP, devicectl). [M]
- The competitive verdict (slice 4) is PARTIAL, not a rewrite: sharpen the current position. The sharpened
  audience is people running more than one heterogeneous Machine - volume sits at the single-host,
  single-agent end where Antigravity Free, Codex Free, Cursor Free and t3 code are all $0. [M]

------------------------------------------------------------------------
## 1. Where the plan comes from

Six research slices, all landed in /tmp/swarm-142 (evidence files, not edited here):
  1. 1-agent-surface.md       PASS    650 lines   MCP surface, exec signature, 12 gaps
  2. 2-device-use.md          PASS    415 lines   device use = component + free-form capability
  3. 3-sandbox-bash.md        ISSUES  564 lines   vendor choice, lifecycle answer, kit gaps G1-G5
  4. 4-competitive.md         PASS    589 lines   17 products, verdict PARTIAL
  5. 5-codebase-fit.md        ISSUES  421 lines   ranked change list, file:line against 64a0b46
  6. 6-funding-gaps.md        ISSUES  704 lines   funding arithmetic, 8 ordered gaps

Closed decisions this plan honours: #141 (device use enters only as a component plus a free-form
capability name; stratum does not own ephemeral execution; "sandbox" stops being a second word for
"machine") [G]; #137 [G]; #142 (three funding legs) [G]; #119 (spec: stratum MCP server + stratum exec)
[G]. Left open on purpose: #144 (go/no-go), #146 (what an agent may do to the fleet).

------------------------------------------------------------------------
## 2. Vocabulary used in this plan (GLOSSARY.md)

Machine  - one member of the fleet, named in the config. Avoid: host, node, server, instance.
Origin   - where a Machine lives; an origin is named by instance, not by plugin.
Component - a piece of software the fleet manages. Avoid: plugin, service.
"Sandbox" survives only where a vendor writes it (Instabox, Sandscale) or for an agent harness's own
OS sandbox. An ephemeral shell is a capability of an Origin, not a new word for Machine.

------------------------------------------------------------------------
## 3. The one surface

### 3.1 `stratum exec`

Signature: `stratum exec [dir] --host NAME [--cwd DIR] [--timeout SECONDS] -- <command> [args...]`
[G, slice 1 F3]
Behaviour: remote stdout -> stdout, remote stderr -> stderr, process exit code = remote exit code,
124 on timeout, 1 on local/origin error. [G, slice 1 F3]

The argv shape already exists in three places, so no new convention is invented: `["exec", name, "--"]`
at internal/apply/context.go:158, :196, :215 and internal/status/live.go:168; internal/remoteexec/
remoteexec.go:125-135 already special-cases local and sandscale. [M]

The underlying verb is `exec` (one of the 15 canonical origin verbs, config/schema/origin.schema.json:28-32).

### 3.2 `stratum mcp` - 7 tools, each backed by an existing origin verb [M, slice 1 F2]

  list_machines   no origin verb (reads the config document only)   internal/config/config.go:387
  exec_command    exec                                             internal/apply/context.go:147
  read_file       pull                                             (scripts only today)
  write_file      push                                             internal/apply/context.go:75/:87
  port_url        url                                              internal/apply/clienthash.go:181/:185
  start_machine   start                                            internal/apply/lifecycle.go:33
  stop_machine    stop                                             internal/apply/lifecycle.go:37

Constraints from #119 [G]: machine-use tools only (no apply/update/delete/create/config-edit/install/
snapshot); stdio only; credentials resolved from the existing config dir and environment; filter the
tool list by the verbs each in-scope origin manifest declares (internal/config/plugins.go:45-52 HasVerb,
already used at internal/apply/machine.go:415, internal/status/inventory.go:111/:151); refuse to start
on an invalid config; separate stdout, stderr, remote exit code; report a timeout as a timeout; bound
output with a truncation marker.
Scope note: with no --host, the default scope is every machine in the config document; a mixed fleet
collapses tools/list to list_machines + exec_command (altare has no push/pull; url only on instabox and
sandscale; start/stop absent on ssh and local). [M, slice 1]

### 3.3 The one prerequisite: internal/apply is unexported [M, slice 1 F4]

Every reusable symbol in internal/apply is unexported (the package exports only Run, Delete, Start,
Stop, SnapshotSave, SnapshotList, RunUpdate). The shared layer must be exported (or moved to a new
package beside it). #119 explicitly permits this. Reuse map:
  exec_command -> internal/apply/context.go:147 (execRun), :158 (argv), :190 (loginBashArgv),
                  internal/remoteexec/remoteexec.go:94 (LoginArgv), internal/apply/origin.go:191
                  (runCaptureSplit - already splits stdout/stderr and kills the process group on timeout
                  at :211)
  originScript  -> internal/apply/origin.go:61-67     originEnv -> origin.go:72-89
  runCaptureSplit -> origin.go:186-191 (DO NOT write a third runner; its only caller today is
                  internal/apply/createguard.go:124)
  runCaptureTimeout -> origin.go:111-113 (wall-clock limit)
  write_file -> context.go:75/:87   port_url -> clienthash.go:181/:185   start/stop -> lifecycle.go:33/:37
  read_file -> scripts only today: config/origins/instabox/verbs/remote.sh:90, ssh/origin.sh:105,
                  local/origin.sh:99, sandscale/origin.sh:219
  HasVerb -> internal/config/plugins.go:45-52
  preflight -> internal/apply/preflight.go

### 3.4 The 12 gaps on the exec path [M, slice 1 F5]

 1. no Go caller for `pull` (read_file)
 2. runCapture merges stderr into stdout (origin.go:138 CombinedOutput)
 3. no timeout signal distinct from an exit code
 4. no output caps (64 KiB / 256 KiB / 1 MiB bounds)
 5. no temp-file lifecycle helper for read_file/write_file
 6. the machine-op layer is unexported (see 3.3)
 7. no MCP SDK in go.mod; the official MCP Go SDK declares go 1.26.0 against stratum's go 1.24.0
    -> decide: bump Go, or hand-roll stdio JSON-RPC (newline-delimited, nothing but MCP on stdout)
 8. neither verb exists in the dispatch (cmd/stratum/main.go:39-77; default arm :74-77 prints usage
    and errors)
 9. the remote exit code is not the process exit code today (cmd/stratum/main.go:26)
10. no structured MCP tool content precedent
11. no tools/list filtering precedent beyond the HasVerb data chain (plugins.go:23/:180)
12. no `cd <quoted dir> && ` prefix precedent for --cwd

------------------------------------------------------------------------
## 4. The three pillars (four capabilities) mapped

### 4.1 Cloud agents - fits as-is [M, slice 5(a)]

An origin plus a component of kind `agent` (internal/config/config.go:34; ADR-006:15 allows zero, one or
many agents per machine). Needs nothing structural beyond #119's exec + mcp surface. The shipped cloud
origins are instabox and sandscale (config/origins/). The current fleet config (config/config.toml)
already runs dev-box and build-runner on `work` (instabox), laptop on `here` (local, adopted).

### 4.2 Device use - a Component plus a free-form capability name [M, slice 2; G, #141]

Decision (closed #141): a device is a Machine; it enters as a Component, never as a new kind (the enum is
closed, 5 values, config/schema/component.schema.json:26-36) and never as an Origin.
Evidence it fits: ADR-009 keeps capability names open (internal/config/agentcontract.go:20-28); the
`agents = ["*"]` + `agent_capability` narrowing exists (internal/config/componentconfig.go:70-71,
AgentsWithCapability :79-89); config/components/agent-browser is the working precedent (component.toml:21
kind=install, :32 probe, :55 agents=["*"], :56 agent_capability="mcp", :62 mcp_command; install.sh:42-43;
internal/apply/component.go:92-105).
The gap: a component that is not an agent capability has no carrier of its own today (a component's
[config] `agent_capability` key is agent-scoped). Smallest fix: a component-level `capabilities = [...]`
list on config.Component (internal/config/plugins.go:71-105), validated like agent capabilities
(internal/config/agentcontract.go:285-320) and surfaced in the status row (internal/status/status.go:163-164,
internal/status/report.go:88-94 - agent-only today). New ADR extending ADR-009. Size S.
Side finding: config/schema/component.schema.json:5 says "One axis, four kinds" while the enum has five
- stale doc line, fix in the same change. [M]

The ego-lite shape, concretely: ego-lite ships a skill bundle for agents (SKILL.md + agents/references/
scripts for Claude Code, Codex, Cursor) on macOS/Windows. A stratum component `ego-browser` (or
`agent-device`) of kind install would place that bundle on the target Machine and register it with the
installed agent via the existing mcp_add/agent-contract path (internal/config/agentcontract.go:122/:134,
STRATUM_COMPONENT_AGENT_MCP at internal/apply/component.go:115/:149). Remote browser use WITH GUI is a
browser component (or a desktop template - config/config.toml:214 already lists `android` and `omarchy`
templates on instabox) plus a capability name; GUI on a Linux VM needs a display (virtual display) or a
desktop template. Remote device use is agent-device's transports (adb, AT-SPI/xdotool, CDP) reached over
the existing `exec`/`push`/`pull` verbs or its own daemon. [E, from [M] above]
What pillar (ii) cannot do in year one: provision devices, broker device farms, or treat a cloud device
session as a stratum Machine. [M, slice 2]

### 4.3 Ephemeral sandbox bash - stays off the surface; a vendor feature priced against [G, #141]

#141 Q3: "stratum does not own ephemeral execution. A one-shot shell run is a vendor feature stratum
prices against, not one stratum ships." [G]
How it enters anyway without contradiction:
- Vendor answer [M, slice 3]: E2B first (plain HTTPS+JSON, one static X-API-Key header, OpenAPI 3.1,
  CLI `e2b sandbox create/exec/list/kill` maps 1:1 onto stratum verbs), Daytona v2 as fallback (only
  vendor with a home for all 15 verbs, but OpenAPI says 2.0.0-alpha.6, v2 proprietary, no changelog),
  Fly.io Machines rejected on shape (machines nested under an app against a flat namespace, no Machine
  snapshot, `fly machine exec` exits 0 even when the remote command fails). Rejected: Modal (no public
  REST API), Cloudflare Containers (no instance lifecycle/exec in REST), GitHub Codespaces (per-user
  billing, 12h cap, no org quota).
- Price correction [M]: on the same shape (1 vCPU / 1 GiB / 60 s) the field spans $0.00016 (Fly) to
  $0.00277 (Modal); a month of 1,000 one-minute commands is $1.11 on E2B and $0.16 on Fly. The rate is
  not the discriminator; the API contract is.
- Lifecycle answer [M, slice 3]: NO third lifecycle state. ADR-008's `owned` already means "Stratum may
  create, configure, update and delete" (ADR-008:31; ADR-008:11). "Ephemeral" is a lifetime, expressed
  as an origin-instance setting `ttl_seconds` (precedent config/origins/sandscale/origin.toml:80), and
  optionally a free-form capability name via OriginPlugin.HasCapability (internal/config/plugins.go:35).
  Lifecycle (permission) stays at internal/config/config.go:139/:143/:147/:152-157/:161-162.
- The run half is #119's `stratum exec` verbatim; the dispose half is NOT in #119 and is not added to it.
- Five kit gaps stand between the current kit and a per-command sandbox [M, slice 3]:
  G1 no CLI `exec` command (cmd/stratum/main.go:40-72)
  G2 the create guard refuses a create when the origin holds an unnamed machine
     (internal/apply/createguard.go:94-198)
  G3 the destroy path is interactive and gated (internal/apply/delete.go:78, :89)
  G4 inventory reports a destroyed-by-design machine as `missing` and its leftovers as orphans
     (internal/status/inventory.go:174, :184-199)
  G5 apply requires the `push` verb even for an exec-only origin (internal/apply/machine.go:414-418)

------------------------------------------------------------------------
## 5. Ranked change list (spine: slice 5(f))

 1. `stratum exec` verb - cmd/stratum/main.go:39-77, new cmd/stratum/exec.go, new run package reusing
    internal/apply/origin.go:61-67/:72-89/:186-191. Size M. Serves pillars (i) and (iii) run half.
 2. `stratum mcp` stdio server - new package + cmd/stratum/mcp.go + dispatch case; tools/list filtered
    by HasVerb. Size L. Serves pillar (i).
 3. separate stdout, stderr, remote exit code, timeout and bounded output on the exec path -
    internal/apply/origin.go:92-113 and :186-191. Size M.
 4. component-level `capabilities = [...]` list - internal/config/plugins.go:71-105,
    config/schema/component.schema.json (+ stale "four kinds" line at :5), internal/config/
    agentcontract.go:285-320, internal/status/status.go:163-164, internal/status/report.go:94.
    New ADR extending ADR-009. Size S. Serves pillar (ii).
 5. Ship a device component - new config/components/agent-device/ with component.toml (kind = "install",
    capability name in [config]), install.sh, uninstall.sh. Size M. Serves pillar (ii). Same shape for
    an ego-browser skill component on macOS/Windows laptop Machines.
 6. Let an origin advertise a disposable-machine capability - config/schema/origin.schema.json:28-32
    and/or the origin plugin's informational capabilities at internal/config/plugins.go:24, plus
    vendor origin scripts. New ADR. Size M. The only route by which pillar (iii)'s dispose half enters
    without stratum owning ephemeral execution.

Explicitly REFUSED now:
 7. a third lifecycle state (lifecycle answers "may stratum destroy this", not "when does this die")
 8. moving lifecycle from the origin instance to the machine

Side edge for the bash-only Machine, worth fixing while in there: internal/apply/sync.go:34-38 prints
"[ok] component X skipped: no agent installed" and returns nil - a silent no-op reported as [ok]
[M, slice 5(c)].

------------------------------------------------------------------------
## 6. Funding mechanism (slice 6)

Three legs, recorded in closed #142 [G]:
 L1 sponsorship - the baseline; no traffic, no counterparty, no account held by the project.
 L2 partner seat - a later engine (the magpie pattern, measured: 2 hand-edited registries
    site/partners.js + site/sponsors.js, 8 live seats each with a from/until term, CNY 6,680 observed
    renewal; magpie has no checkout, no billing of users, no paywall; MIT; 50,940 stars). [M]
 L3 per-vendor upkeep - a maintained Origin adapter that drives a vendor's API and reports usage. The
    first thing that can actually be sold.

Measured arithmetic [M, slice 6 C]: sponsorship dominates at every star level (1,000 stars ->
$3,680-$36,500/yr; 10,000 stars -> up to $1,000,000/yr at 40 sponsors x $25,000); the partner seat is
bounded today at 3 by the number of vendor Origins; magpie's own mechanism does not reach USD 1M/yr
even at 50,940 stars. Upkeep 3 x P dominates sponsorship only when P > $7,833/yr (low) or P > $76,333/yr
(high). Per-vendor upkeep price: UNKNOWN - owner sets it.
Pillar mapping: (i) is the only pillar a sponsor or partner pays for (vendor Origins instabox,
sandscale). (ii) and (iii) are decorative as separate legs and are amplifiers of L3. Net: the reposition
changes WHICH product the money buys, not WHICH leg it arrives through. The funding rail is the Origin
axis and survives intact. [M]

Eight ordered gaps [M, slice 6 D]:
 1. A LICENSE at the repo root (Apache-2.0 or MIT). Today licenseInfo is null, so "open source" is
    currently false. OWNER ACTION.
 2. GitHub Sponsors enabled on the owner account (hasSponsorsListing false today; Malaysia supported),
    plus .github/FUNDING.yml and docs/sponsors.md. OWNER ACTION.
 3. docs/process/partners.md, referenced from docs/process/maintenance.md: who may add or change a
    partner address (maintainer, or a signed agreement; a community PR adding one is rejected by
    default), adapter compatibility policy, support boundary, upkeep terms and price.
 4. the `signup_url` carrier: optional string in [auth] of config/schema/origin.schema.json (block is
    additionalProperties:false), SignupURL on config.Auth (internal/config/config.go:279-283), exactly
    one read on the missing-credential error in preflightOrigin
    (internal/apply/preflight.go:122-125). `homepage` cannot carry it - no reader anywhere. [M]
 5. the vendor adapter submission path, written down not coded: vendor sends origin.sh + origin.toml
    or a git URL; maintainer merges to config/origins/. [kit].origin_sources already exists
    (internal/config/sources.go:31). plugin new/validate/source stay deferred (ADR-004:62-72).
 6. a statement of what stratum can report back - currently nothing. Smallest honest version: a
    per-Origin-instance counter of successful origin verbs written into the run/lock record (ADR-003),
    read by stratum inventory (internal/status/inventory.go:61-121). The `usage` verb is not the
    answer (on 1 of 5 Origins, reads vendor account state).
 7. adapter Version visible: add Version to the Plugin struct (internal/kit/kit.go:40-51 has none),
    print in the kit report; surface the origin manifest version in stratum status
    (internal/status/status.go:158-159).
 8. the commercial answer on one page: candidate list = the 3 shipped vendor Origins; the retainer band
    to open at is the one number the owner must set. OWNER DECISION.

------------------------------------------------------------------------
## 7. Repo hygiene (measured 2026-12-21)

licenseInfo null; no .github; repo description empty; homepage empty; topics null; 1 star;
hasSponsorsListing false; community health 14%. GLOSSARY.md exists on origin/main only, not on
origin/develop. Homepage is declared in 4 schemas and 3 Go structs and read by 0 Go code and 0 tests.
No commercial vocabulary exists anywhere in the tree (strict grep, exit 1).

------------------------------------------------------------------------
## 8. Known gaps (do not paper over)

- slice 3: the "other serious contenders" row (agents.dev, Northflank, Vercel Sandbox API, Deno, Warp)
  is NOT RESEARCHED. Marked as a gap.
- slice 3: exit-status propagation is UNVERIFIED for every vendor (Fly documents CLI exiting 0 even
  when the remote command failed). This is the one thing that can disqualify a vendor.
- slice 3: Fly per-second pricing and Daytona per-second/per-hour cells did not render; 14 URLs were
  unreachable and are recorded as unknown.
- slice 3's nested 12-vendor Firecracker survey (Archil, zdr.sh, Ostra, Prized, EQVPS, Nori, rent.dev,
  Lizard, Sandscale, DeepInfra, DigitalOcean MicroVMs, Ephemeral) suggests Prized as best fit and
  rent.dev as runner-up - secondary candidates, not chosen.
- slice 4: t3 code dollar prices unknown (HTTP 429); Codex cloud publishes no numeric credit allowance;
  docs.cursor.com redirects to docs.grok.com/build.
- slice 6: per-vendor upkeep price UNKNOWN.
- slice 1: 8 open design questions (Go version bump vs hand-rolled JSON-RPC; where the shared layer
  lives; --json result for stratum exec; timeout range; whether list_machines reports components;
  whether `info` surfaces; what a device component looks like in practice; who owns pillar (iii)).

------------------------------------------------------------------------
## 9. Sequence (for the later implementation effort - not this one)

 Phase 0  repo hygiene: LICENSE, .github/FUNDING.yml, description, topics, GLOSSARY.md onto develop.
 Phase 1  export the shared layer; stratum exec + stream separation + timeout + output caps.
 Phase 2  stratum mcp stdio server (7 tools, HasVerb-filtered, scope rules).
 Phase 3  component-level capabilities list + ADR; ship agent-device component; ego-browser skill
          component for non-Linux Machines.
 Phase 4  funding rails: signup_url, partners.md, origin-verb counters, Plugin.Version.
 Phase 5  (only if decided) E2B origin adapter with ttl_seconds and a disposable capability name.

------------------------------------------------------------------------
## 10. Phase status (2026-12-22)

Where each phase actually stands. Phases 1 to 4 and the two ADRs are open pull requests, all left
open for the owner to merge. Phase 5 is delayed.

 Phase 1  PR #149  exec verb, stream separation, timeout, output caps.
 Phase 2  PR #152  stratum mcp stdio server, 7 tools.
 Phase 3  PR #153  component-level capabilities list + ADR-013.
          PR #154  agent-device component.
          ego-browser skill component CANCELLED. It is not in the repo and must not land: ego-lite
          publishes no Linux build, and ADR-014 limits the kit to Linux hosts. The ego-lite lines
          above (31-38, 170-171, 227, 320) are superseded by ADR-014.
 Phase 4  PR #155  funding carriers: signup_url, partners.md.
          PR #156  origin-verb counters, Plugin.Version.
 Phase 3b PR #157  sync target paths.
          PR #159  ADR-014, Linux-only hosts.
          PR #160  ADR-015, live verification before shipping.
 Phase 5  DELAYED. E2B is not in config/origins/ and no adapter code landed, per ADR-015.

### Phase 5: what was tried, and why it stopped

The E2B free plan is real, but this account cannot reach it without a card payment, so the live
test ADR-015 requires could not be run. The provider is delayed and nothing lands first.

- Plan and Billing shows Hobby, FREE: 10 concurrent sandboxes, 1 hour per session, 8 vCPU, 8 GiB.
- Every console page carries the banner "API requests are blocked for every project in Personal
  Workspace. The workspace needs a one-time verification payment, which comes back as credits."
- "Create a key" answers "Error: Verification required.", and the API Keys page reads "No keys
  added yet".
- "Create sandbox" answers "Couldn't confirm sandbox creation. Check the list before trying
  again.", and the sandbox list stays at 0.
- The only unlock is a one-time $5 card verification. E2B's pricing page says that check applies
  to some accounts and not all, so a fresh account may never be asked for it.

The one action that unblocks it is the owner's: either create an API key on the E2B console API
keys page and hand over the e2b_... value, or approve the $5 workspace verification, which touches
billing. Until one of those happens E2B stays delayed and config/origins/e2b/ stays empty.

One note for whoever writes that adapter later: the E2B CLI cannot carry what stratum needs. It has
no file transfer at all, no --metadata at create, and no user-chosen sandbox name, and the stratum
machine name would have to travel in the sandbox metadata. The adapter has to be a REST adapter
like Sandscale's, with a Connect-protocol client for exec.
