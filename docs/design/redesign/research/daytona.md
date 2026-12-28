# Daytona (daytona.io / daytona.com) - Competitive UX Research Notes

Research date: 2026-12-23. ASCII only by design.

## 0. Scope and version landscape (read this first)

Daytona is now TWO products behind one brand, and this dominates every finding below.

- Legacy "Daytona v0" (open source, Go server + React dashboard, CLI binary `daytona-v0`, docs say v0.251).
  Docs site: https://www.daytona.io/docs (v0.251). Dashboard: https://app.daytona.io.
- Current "Daytona v2" (closed source since June 2026, VM-based sandboxes, CLI binary `daytona`).
  Docs site: https://www.daytona.com/docs. Dashboard: https://app.daytona.com. API: https://api.daytona.com.
- The v0 GitHub repo was ARCHIVED 2026-10-03 and its source was REMOVED: the repo root now contains only
  `README.md` and `assets/` (verified via https://api.github.com/repos/daytonaio/daytona and the tree API).
  README: "This repository is no longer maintained. As of June 2026, Daytona's core development has moved to a
  private codebase." ("will receive no further updates, fixes, or releases").
  https://raw.githubusercontent.com/daytonaio/daytona/main/README.md
- Reason given by Daytona: AI-accelerated vulnerability discovery against an isolation product.
  https://www.daytona.io/dotfiles/updates/daytona-is-going-closed-source (2026-06-11)
- SDKs, CLI, docs, guides remain open in the NEW org: https://github.com/daytona (not `daytonaio`).

---

## 1. ACTUAL TOP-LEVEL NAVIGATION ITEMS (dashboard left nav)

VERIFICATION LIMIT, stated plainly: the CURRENT (v2) dashboard source is NOT public (repo archived + private
codebase since June 2026), and https://app.daytona.com/dashboard/sandboxes renders only the string "Daytona" to a
non-browser fetcher (no login wall text, no nav markup). So the v2 sidebar labels below CANNOT be confirmed from
the live UI. Two evidence tiers are given instead.

### 1a. VERIFIED v0 sidebar labels (exact strings, from source)
Source: https://raw.githubusercontent.com/daytonaio/daytona/v0.190.0/apps/dashboard/src/components/Sidebar.tsx
(file lines 109-254). Grouped exactly as the component groups them:

Group 1 (compute/resources):
- Sandboxes
- Snapshots
- Registries
- Volumes              (permission-gated: READ_VOLUMES)
- Audit Logs           (permission-gated: READ_AUDIT_LOGS)

Group 2 (settings):
- API Keys
- Webhooks
- Limits               (owner only)
- Members
- Settings             (organization settings)

Group 3 (billing, owner only, billingEnabled flag):
- Spending
- Wallet

Group 4 (infrastructure, behind a PostHog feature flag ORGANIZATION_INFRASTRUCTURE):
- Regions
- Runners              (permission-gated: READ_RUNNERS)

Group 5 (misc):
- Playground

Route table (lazy routes) confirms additional non-nav pages: AccountSettings, EmailVerify, Onboarding,
UserOrganizationInvitations, SandboxDetails.
Source: https://raw.githubusercontent.com/daytonaio/daytona/v0.190.0/apps/dashboard/src/routes.ts

### 1b. v2 routes seen in first-party docs (routes, NOT confirmed sidebar labels)
Extracted from https://www.daytona.com/llms-full.txt (all occurrences of app.daytona.com/dashboard/*):

/dashboard/sandboxes (112 hits) /dashboard/projects (17) /dashboard/images (15) /dashboard/reservations (14)
/dashboard/regions (13) /dashboard/settings (12) /dashboard/billing/wallet (12) /dashboard/keys (10)
/dashboard/registries (7) /dashboard/volumes (6) /dashboard/secrets (5) /dashboard/members (5)
/dashboard/roles (4) /dashboard/webhooks (3) /dashboard/spending (3) /dashboard/snapshots (3)
/dashboard/service-accounts (3) /dashboard/playground (3) /dashboard/audit-logs (3) /dashboard/runners (2)
/dashboard/limits (2) /dashboard/sso (1)

First-party doc text that names these surfaces: "Go to Daytona Sandboxes", "Go to Daytona Snapshots",
"Go to Daytona Volumes", "Go to Daytona Images", "Go to Daytona Reservations".

BEST-EVIDENCED CURRENT NAV (v2, labelled as inference from doc routes, not a verified sidebar):
Sandboxes, Images, Snapshots, Volumes, Projects, Reservations, Regions, Runners, Registries, Secrets,
Service Accounts, API Keys, Members, Roles, Webhooks, Audit Logs, Limits, SSO, Spending, Wallet,
Settings, Playground.

DELTA v0 -> v2: "Snapshots" persists but changes meaning (filesystem -> memory); "Images" is NEW as its own top-level
item; "Projects" is NEW as a top-level item; "Volumes"/"Registries" persist; "Warm Pools" and "Declarative Builder"
were v0 doc sections and have no v2 nav item; v0 "Spending"/"Wallet" survive; v2 adds "Reservations", "Secrets",
"Service Accounts", "Roles", "SSO".

---

## 2. NAVIGATION STRUCTURE / IA

### v2 hierarchy (current)
Organization -> Project -> Sandbox, with resource artifacts hanging off Project/Org.

FIRST-CLASS OBJECTS (have their own list page, own REST collection, own CLI noun):
- Sandbox (`/sandboxes`) - the unit of compute. A VM with dedicated kernel, filesystem, network, vCPU/RAM/disk.
- Image (`/images`) - filesystem artifact. v0 snapshot's successor. Built from Dockerfile, declarative build,
  registry image, or captured sandbox.
- Snapshot (`/snapshots`) - MEMORY artifact (v2 sense): filesystem + RAM + live processes.
- Volume (`/volumes`) - persistent, shared, read-write directory. Survives sandbox deletion.
- Project (`/projects`) - the scope for sandboxes, API keys and secrets. Default project exists per org.
- Organization (`/orgs`) - owner of billing, plans, limits, members, projects, org-level keys.
- Region (`/regions`) - geography + price multiplier + default CPU type/arch.
- Runner (`/runners`) - a host that runs sandboxes. BYOC/self-managed hosts appear here.
- Reservation (`/reservations`) - prepaid macOS host.
- Registry (`/registries`) - private container registry credentials.
- Secret (`/secrets`) - project-scoped sensitive values, mapped to env vars in a sandbox.
- Service Account (`/service-accounts`) - non-human key owner.
- API Key / Org Key - scoped bearer tokens.

SETTINGS (not first-class objects; they are attributes or config):
- Lifecycle policy on the sandbox itself: idle timeout, create TTL, auto-delete, persistence mode.
- Network policy on the sandbox: domain allow list, CIDR allow list, block-all.
- Labels on the sandbox (max 10 key-value pairs) - the de-facto grouping key (see issue #4412).
- Org-level: plan, limits, members/roles, audit logs, spending, wallet, SSO, webhooks.
- Project-level defaults: default region, default image, secrets.

ORGANIZING RULE OBSERVED: v2 groups by ARTIFACT TYPE at the top level (Sandboxes / Images / Snapshots / Volumes),
and puts scope and policy INSIDE Organization -> Project -> object rather than at the top level. v0 did the same for
Sandboxes/Snapshots/Registries/Volumes but had NO Projects concept in the nav, because v0 had no project scope at
all (v0 keys were org-wide). Projects are the biggest IA change in v2.

---

## 3. ONBOARDING

### v2 quickstart, exactly as documented
Source: https://www.daytona.com/docs/quickstart

1. Create an account -> https://app.daytona.com
2. Get an API key -> https://app.daytona.com/dashboard/keys (copy the secret once)
3. Save it as `DAYTONA_API_KEY` env var, or in a `.env` file on a trusted host.
   Docs warning: "Never upload that file into a sandbox." Outbound credentials for sandbox code go in project Secrets.
4. Install ONE of: Python SDK (`pip install "daytona>=2,<3"`), TypeScript SDK (`npm install @daytona/sdk@2`),
   Go SDK (`go get go.daytona.com/sdk/v2@latest`), or CLI
   (Mac `brew install daytonaio/cli/daytona`, Linux `curl -fsSL .../install.sh | sh`, Windows `irm ...install.ps1 | iex`).
5. CLI auth: `daytona login --token "$DAYTONA_API_KEY" --api-url https://api.daytona.com`
6. Create + run: `daytona sandbox create` then `daytona sandbox exec {sandboxId} -- python -c 'print("Hello World")'`
   SDK equivalent: `daytona.v2.create()` (Python/TS) or `client.Create(ctx, "", nil)` (Go).
   Raw API equivalent: `POST https://api.daytona.com/sandboxes` with body `{}`.

DECISION COUNT the CLI asks the user at create time: ZERO. `daytona sandbox create` takes no required flags; every
field has a default. The only human decisions are upstream of the CLI: which account, which project, which API key.

DEFAULTS the create command applies (from the flag table in https://www.daytona.com/llms-full.txt):
- `--name` default: "a generated name, sandbox- followed by 8 hexadecimal characters" (auto-naming confirmed).
  Reserved prefixes: sbx_, vol_, fn_, img_, snap_, snap-, build-, refs, by-digest, prj-, glb-.
- `--cpu` default 0.5 core (min 0.125); `--cpu-max` default 16 (or the guarantee rounded up to 0.5).
- `--cpu-arch` default: the region's default architecture, else amd64.
- `--cpu-type` default: the region's default CPU type when no arch is set.
- `--create-ttl` default `1h` (min 1s, max 24h): how long the sandbox has to reach running before the server deletes it.
- `--block-all` default: true only when `--allow-domain` is used, otherwise false (i.e. egress is open by default).
- `--label` max 10 labels; secrets max 64 per sandbox.
- `--image` default: "the platform default image" (fails if none configured).

LOGIN MODES (all three documented, https://www.daytona.com/docs/cli/login-and-context):
- Browser flow: opens a browser, prints a one-time 127.0.0.1 URL, asks the user to approve access. The link must be
  opened by the FIRST client that receives the cookie (a real footgun, documented).
- Device flow: automatic when there is no terminal or over SSH; forced with `--device`. Emits
  `verification_uri`, `verification_uri_complete`, `user_code`, `expires_in`.
- Static token: `--token` stores a credential with no prompt; rejects empty or non-printable-ASCII values.
- `--profile NAME` selects or creates a named connection.

PROFILE = named connection holding API URL + credential + selected organization + selected project.
`daytona profile list|use|delete`; delete also tries to revoke login-minted project keys (3s limit).
`daytona whoami` reports identity, credential type, selected org/project, resolved `org_id`/`project_id` and a
`context_resolved` boolean that is false when a name cannot be mapped to an ID.

### v0 CLI (for comparison)
`daytona-v0` v0.251 command tree (from https://www.daytona.io/docs/en/tools/cli):
archive, autocomplete, create, delete, docs, exec, info, list, login, logout, mcp (config|init|start),
organization (create|delete|list|members|use), pause, preview-url, snapshot (activate|create|delete|list|push),
ssh, start, stop, version, volume (create|delete|get|list).
Note: the v0 tree has NO `daytona sandbox` group (top-level create/list/info) and NO `daytona server` command.

### "daytona new"
NOT FOUND: there is no `daytona new` command in v0 or v2. The closest are v0 `daytona create` and v2
`daytona sandbox create`.

### Agent-oriented onboarding (v2 only, and unusual)
The v2 quickstart opens with an "Agent Prompt" block that instructs an agent to install the Daytona skill
(`npx skills add https://github.com/daytona/skills --skill daytona -y`), verify SDK install, check the env var,
write a hello-world, and run it. Repo: https://github.com/daytona/skills (public, not archived).

---

## 4. GLOSSARY OF DAYTONA'S OWN WORDS (current + churn)

### Current v2 vocabulary (source: https://www.daytona.com/llms.txt and /docs pages)
- **Sandbox** - "a full composable computer"; isolated VM with dedicated kernel, filesystem, network, cores, RAM, disk.
  Default 0.5 core / 1 GB / 3 GiB per https://www.daytona.io/docs/en/sandboxes (v0 defaults; v2 defaults differ).
- **Image** - persisted FILESYSTEM of a sandbox: files, packages, repos, build artifacts, config. No memory/processes.
  Created by `daytona image build|create|capture|promote`; from a registry, a Dockerfile, a declarative build, or a
  captured sandbox. Deleting the sandbox does not delete the image.
- **Snapshot** - persisted RUNTIME MEMORY of a sandbox: RAM plus live processes, resumable after restore.
  Cannot capture a sandbox with an attached volume. Cannot be captured from a stopped sandbox.
- **Volume** - persistent shared read-write directory, survives sandbox deletion.
- **Project** - scope for sandboxes, project API keys and project Secrets.
- **Organization** - owner of billing, plan, limits, members, projects, org keys.
- **Region** - location; carries default CPU type/arch and a 1.15x-2x price multiplier.
- **Runner** - host that runs sandboxes; BYOC/enterprise runner enrolled via a registration token.
- **Reservation** - prepaid macOS host, per 24h period.
- **Registry** - private container registry used as an image source.
- **Secret** - project-scoped sensitive value, injected as an env var at create (max 64 per sandbox).
- **Service Account** - non-human owner of API keys.
- **Labels** - up to 10 key-value pairs on a sandbox; the grouping key the dashboard is missing (issue #4412).
- **Idle timeout** - the v2 name for what v0 called auto-stop; stops the sandbox when idle.
- **Create TTL** - how long a sandbox may take to reach running before the server deletes it (default 1h).
- **Preemption / spot** - preemptible capacity; `spotEvictedAt` records eviction; evicted sandboxes stay retrievable 24h.
- **Daytona Server / daemon / toolbox** - v0 terms. v2 replaced "daemon" with the **Toolbox API** (per-sandbox HTTP
  API) and "server" with a **control plane / API**. "Daemon" does appear in v2 issue titles (`daytona-daemon`, #3425).

### v0 vocabulary (retired or reshaped)
- **Workspace** - the v0 unit (renamed to Sandbox). GitHub issue #600 was literally titled
  "Rename Workspace to Dev Environment" (2024). Docs commit 24ecacb: "feat: rename workspace to sandbox in text (#251)".
  https://github.com/daytonaio/docs/commit/24ecacb01a828dedaf496a577dc40522cdc81a03
- **Dev Container / Project** - v0 top-level concepts, later folded into Snapshots + Declarative Builder.
  https://www.daytona.io/definitions/d/development-container now returns HTTP 404.
- **Provider** - v0 pluggable compute provider (AWS, GCP, Azure, Docker, Hetzner, DigitalOcean, macOS, Windows),
  installed with `daytona provider install`. Repos survive as `legacy-daytona-provider-*` in github.com/daytona.
  Providers are GONE from the v2 docs (the word appears only in the generic sense, e.g. "S3 provider").
- **Target** - v0 provider+region combo, chosen in a "Choose a Target" TUI. Gone in v2; split into Region + Runner.
- **Prebuild** - v0 concept for pre-built snapshots. NOT FOUND in the current v2 docs: grep of
  https://www.daytona.com/llms-full.txt for "prebuild" returns 0 hits.
- **Devcontainer** - NOT FOUND in current v2 docs (grep returns 0 for "devcontainer" and "dev-container").
- **Warm Pools** - a v0 doc section (https://www.daytona.io/docs, Configuration). NOT FOUND in v2 (0 hits for "warm-pool").
- **Auto-archive / auto-delete interval** - v0 lifecycle. v2 explicitly dropped them; the v2 migration table states:
  "Daytona v2 has no archive state and no delete-after-stop timer. An idle timeout that deletes the sandbox replaces
  an auto-delete interval." (https://www.daytona.com/llms-full.txt, line ~54430)
- **Declarative Builder** - v0 doc section. The v2 equivalent survives as "Declarative image" / "Declarative builds"
  (a chain of steps instead of a Dockerfile).

### Rename map (old -> new), with dates
- workspace (2024) -> dev environment (proposed, #600) -> sandbox (2025) -> sandbox (2026, unchanged in v2).
- dev container (2024) -> declarative builder (v0.251 docs) -> image + declarative build (v2).
- snapshot, filesystem sense (v0) -> IMAGE (v2). Stated verbatim in the migration guide:
  "A Daytona v0 snapshot is an image on Daytona v2."
- snapshot, MEMORY sense (v2) - the word now means something DIFFERENT from what it meant in v0. Same word, new meaning.
- target (v0) -> region + runner (v2).
- provider (v0) -> region / runner / BYOC (v2). Provider plugins retired.
- auto-stop (v0) -> idle timeout (v2).
- auto-archive + auto-delete interval (v0) -> dropped, replaced by idle timeout (v2).
- permission `write:snapshots` / `delete:snapshots` (v0) -> `write:images` / `delete:images` (v2).
- permission `manage:secrets` (v0) -> split into `read:secrets` / `write:secrets` / `delete:secrets` (v2).
- secret env-var attachment: org-level names (v0) -> project-level names or `{name, env alias}` objects (v2).

---

## 5. SEPARATING "INSTALL AN APP" FROM "CONFIGURE AN APP"

Four distinct surfaces, one per job:

(a) IMAGES = "install an app" (the toolchain). This is the ONLY surface that decides what software is inside the
    machine. `daytona image build` (from Dockerfile or declarative build), `daytona image create` (from a registry
    image; needs an explicit tag or digest, rolling tags like `latest`/`lts`/`stable` are rejected),
    `daytona image capture` (from a live sandbox), `daytona image promote`, `daytona image builds`, `daytona image logs`.
    Docs line: "Use images to preinstall software once for many sandboxes, or to turn a configured sandbox into a
    template." and "Configured sandboxes as templates. A sandbox set up by hand or by an agent is captured, and new
    sandboxes start from its filesystem." A change that a sandbox makes to its files stays in that sandbox and never
    reaches the image.
    Image size matters for cost: images are billed per GiB-hour (platform images are free).

(b) SANDBOX CONFIGURATION = the dashboard/SDK create-time fields: image, CPU/cores, memory, disk, region, labels,
    secrets, network policy, idle timeout, persistence mode, create TTL. These are per-sandbox attributes, not
    "apps".

(c) ORG/PROJECT SETTINGS = plan, limits, members/roles, SSO, audit logs, webhooks, spending, wallet, regions, runners,
    reservations, registries, secrets, service accounts, API keys. Dashboard pages, not CLI noun groups.

(d) SDK / API = the programmatic equivalent of (b) and (c). Same objects, different surface.

THE SEAM TO WATCH: registry credentials (c) are for pulling IMAGES (a) - they are NOT a way to install software
inside a sandbox. And sandbox Secrets are NOT for pulling images; the v0 snapshot docs state plainly that private
registry credentials authorize image pulls and "sandbox Secrets do not serve that purpose", and that raw credentials
should never be embedded in images, snapshots, files or captured process memory.

---

## 6. PERSISTENT vs TEMPORARY / EPHEMERAL

Source: https://www.daytona.com/docs/persistence (v2) and https://www.daytona.io/docs/en/persistence (v0.251).

- "Persistent" and "ephemeral" are PERSISTENCE MODES, fixed at creation. A sandbox cannot switch later.
- PERSISTENT (default): disk survives stop -> start; memory + live processes survive pause -> resume on
  pause-capable types; can stop, start, pause, resume and fork.
- EPHEMERAL: state exists only while the sandbox exists. It CANNOT stop, start, pause, resume or fork. An idle
  timeout or any other lifecycle event DELETES it. Deleting discards files and runtime state, and there is no
  stopped-state disk charge (i.e. ephemeral disk is free - https://www.daytona.com/pricing).
- IMAGE = filesystem capture. Keeps files, installed packages, repos, build artifacts, config. Does NOT keep memory
  or running processes. The source sandbox may keep running during capture. Deleting the source does not delete the image.
- SNAPSHOT = memory capture. Keeps runtime memory and running processes, which resume after restore. Deleting the
  source does not delete the snapshot. Cannot capture a sandbox with an attached volume.
- v0 contrasts differently: "Daytona sandboxes are persistent by default"; a stopped sandbox keeps identity,
  config and disk; RAM does not survive a stop; GPU sandboxes are deleted on stop (use a volume); v0 cold snapshot =
  filesystem, v0 hot snapshot (includeMemory=True, Linux/Windows VMs only) = filesystem + memory. v0 also had
  auto-archive and auto-delete intervals, where `60` = one hour after stopping, `0` = immediate, `-1` = disabled.

BILLING CONSEQUENCE (this is the real persistent-vs-ephemeral UX lever):
- Ephemeral disk: free. Persistent block: $0.000108/GiB/hour, billed EVEN WHEN STOPPED OR PAUSED.
- Images: $0.000108/GiB/hour (platform images free). Snapshots: $0.000108/GiB/hour (checkpoints free).
- Volumes: GiB-hour + GiB transfer + 1,000 requests.
- A stopped persistent sandbox still costs money; a deleted one costs nothing.

HOW THE UI MARKS EACH: PARTIALLY VERIFIED. I could NOT verify live badges (source private, app renders nothing to a
fetcher). Evidence that exists:
- Images and Snapshots are separate top-level nav items in the v2 dashboard routes, so the artifact TYPE is a
  first-class, separately browsable thing rather than a per-sandbox badge.
- Labels (max 10, key-value) are the only user-controlled grouping mechanism on a sandbox, and the dashboard does
  NOT yet group by them - that is the open request in issue #4412 ("Projects / Teams: Dashboard Sandbox Grouping and
  CLI Discoverability for Label-Based Projects").
- There is NO documented v2 "archived" state and no auto-archive timer (explicitly dropped).
- v0 had a per-sandbox "Last Event" column (dashboard) and issue #4332 asks to align it with real activity - i.e.
  the persistence state was NOT reliably visible in the v0 dashboard either.

WHAT SURVIVES WHAT (v2, one table):
| Operation | Retained |
| stop/start | filesystem (persistent sandboxes) |
| pause/resume | memory + running processes (pause-capable types) |
| image capture | filesystem only; image outlives the source sandbox |
| snapshot capture | memory + processes; snapshot outlives the source sandbox |
| delete | nothing (snapshots/images persist, volumes persist, deleted sandbox bills nothing) |
| ephemeral delete | everything; it cannot be paused or stopped first |

---

## 7. OPERATIONAL STATUS AND FAILED INSTALLS

### v2 state machine (authoritative)
Source: https://www.daytona.com/docs/lifecycle

| SDK state | API status | Meaning |
| --- | --- | --- |
| queued | queued | request accepted, awaiting image readiness |
| creating | pending, assigned | waiting for a host and image prep |
| starting | booting | VM booting |
| started | running | active and ready |
| pausing | pausing | saving memory and process state |
| paused | paused | resting; persistent sandbox retains memory, processes, disk |
| stopping | stopping | VM shutting down |
| stopped | stopped | resting; disk remains, machine off |
| destroying | deleting | deletion underway |
| destroyed | deleted | final; resources and storage gone |
| error | failed, lost | FINAL failure; start and resume are REJECTED; delete remains available |
| unknown | - | SDK fallback for an unrecognized API status |

There is NO `archived` state in v2 (v0 had archive + recover + fork).

TRANSITIONS: Create -> queued -> creating -> starting -> started. Stop -> started -> stopping -> stopped.
Start -> stopped -> creating -> starting -> started. Resume -> paused -> creating -> starting -> started.
Restart -> (Linux/Windows) started -> stopping -> stopped -> creating -> starting -> started; GPU reboots in place;
macOS does stop-then-start. Pause -> started -> pausing -> paused. Delete is legal from creating/starting/stopped.

FAILURE HANDLING: the `error` state is terminal and blocks start/resume but NOT delete. A sandbox that never reaches
running is deleted by the server after `--create-ttl` (default 1h).

LOGS (the "how do I tell it died" surface):
- `daytona sandbox logs {sandboxId}` - serial console log.
- `daytona sandbox logs {sandboxId} --follow` - keep printing.
- `daytona sandbox logs {sandboxId} --entrypoint` - entrypoint log.
- API: `GET https://api.daytona.com/sandboxes/{sandboxId}/console-logs`.
- Documented guarantee: "The log stays readable after the sandbox stops or fails." This is the single best
  operational property in the whole product.
- v0 CLI also had `daytona preview-url`, `daytona ssh`, `daytona exec`, `daytona info`.

METRICS (live sandbox only): `sandbox.metrics()` -> `cpu_utilization`, `memory_usage_bytes`, `disk_usage_bytes`;
API `GET {toolboxProxyUrl}/{sandboxId}/system/metrics`. Time series: `GET https://analytics.api.daytona.com/orgs/{ORG_ID}/sandboxes/{SANDBOX_ID}/telemetry/metrics`
with `from` (required), `to` (required, max 7 days after from), `metric_names` (max 20), `resolution` (1m/5m/15m/1h),
max 100 series, requires a `read:telemetry` org key.

PREVIEW / ACCESS: `daytona sandbox port preview-url`; per-sandbox access tokens via
`daytona sandbox access-token {id} --operations ... --ttl ...` where operations are an explicit enum
(`toolbox`, `toolbox:exec`, `toolbox:fs`, `toolbox:git`, `desktop`, `ssh`, `sandbox:stop`, `sandbox:pause`,
`sandbox:delete`, or `[]`/`none` for preview ports only). TTL 1s-24h, default 3600s. Token is sandbox-scoped and
non-refreshable. Ports max 128, excluding daemon ports 2280, 2281, 22220.

HEALTH: NOT FOUND as a first-class concept. There is no documented per-sandbox health endpoint. The closest signals
are the API status `lost`, the `spotEvictedAt` field for preempted GPUs (evicted sandboxes stay retrievable 24h), and
`daytona sandbox wait` / `daytona sandbox list` including destroying sandboxes.

KNOWN OPERATIONAL DEFECTS (open issues, self-reported):
- #5142 "VM sandbox error-state resources are not reclaimed automatically" (open) - a dead VM keeps its resources.
- #4332 "Align Dashboard 'Last Event' with Actual Sandbox Activity" (open) - the activity column lies.
- #3485 "Duplicate sandboxes entries in dashboard view" (open) - the list shows duplicates.
- #3425 "502 Bad Gateway when executing commands in sandbox (runner missing daytona-daemon)" (open).
- #4564 "Runner env var DAEMON_START_TIMEOUT_SEC and SANDBOX_START_TIMEOUT_SEC not enforced due to missing setting
  in apps/runner/cmd/runner/main.go" (open) - the timeout knobs silently do nothing.

---

## 8. REDUCING DECISIONS

- "ONE COMMAND" CREATE: `daytona sandbox create` with zero required arguments. Raw API: `POST /sandboxes` with body `{}`.
  SDK: `daytona.v2.create()` / `client.Create(ctx, "", nil)`. Zero interactive prompts at create time.
- DEFAULTS REMOVE DECISIONS, not hide them: every flag in the create table carries an explicit "Default:" line, so
  the user can discover what they got. Example: `--cpu` default 0.5 core, `--cpu-max` default 16, `--cpu-arch` default
  "the region's default architecture, or amd64", `--cpu-type` default "the region's default CPU type",
  `--create-ttl` default 1h, `--block-all` default false unless `--allow-domain`.
- AUTO-NAMING: confirmed. Default name is "sandbox-" plus 8 hex characters. Reserved prefixes are documented
  (sbx_, vol_, fn_, img_, snap_, snap-, build-, refs, by-digest, prj-, glb-), so auto-generated names never collide
  with user-chosen ones.
- IMAGES AS TEMPLATES: "Use images to preinstall software once for many sandboxes, or to turn a configured sandbox
  into a template." A hand-configured sandbox can be captured and reused as a starting point - this is the v2
  replacement for the old "template" concept and removes the need to author a Dockerfile for routine setups.
- PROFILE REMEMBERS CONTEXT: after the first browser login, the selected organization and project are remembered, so
  later commands need no --org/--project flags. `daytona whoami` confirms the resolved context and flags
  `context_resolved: false` when a name cannot be mapped, which is the only "you are in the wrong scope" guard.
- MACHINE-READABLE MODE NEVER PROMPTS: "destructive actions prompt interactively, but piped/redirected output never
  prompts and emits JSON." CI-friendly by construction, with `DAYTONA_YES=1` / `--yes` as the escape hatch.
- FAILED CREATE IS AUTO-CLEANED: the 1h default create TTL means a broken image build does not silently leak a
  half-started sandbox forever.
- NOT REDUCED (still user decisions): which image, which project, which credentials, whether egress is allowed,
  and the price tier implied by the chosen region and CPU type.

---

## 9. WHAT WORKS WELL (each tied to a source)

1. Zero-argument create with documented defaults. https://www.daytona.com/docs/quickstart and the create flag table
   in https://www.daytona.com/llms-full.txt - no required flags, every default stated.
2. Two separate artifact types with crisp, non-overlapping semantics (image = filesystem, snapshot = memory + live
   processes). https://www.daytona.com/docs/persistence - users can reason about "what survives" without folklore.
3. Log survives the failure: "The log stays readable after the sandbox stops or fails." https://www.daytona.com/docs/operations
4. Least-privilege access tokens as a named enum, with TTL, per sandbox, non-refreshable.
   https://www.daytona.com/docs/operations
5. Explicit lifecycle state machine with documented API statuses AND SDK states, including a terminal `error` state
   that still allows delete. https://www.daytona.com/docs/lifecycle
6. Secrets are a first-class, project-scoped object, separate from sandboxes and separate from registry credentials.
   https://www.daytona.com/docs/secrets and https://www.daytona.com/docs/api-keys
7. Per-project API keys with resource/action scopes (`read:sandboxes`, `write:images`, ...) and a rule that write
   implies read. https://www.daytona.com/docs/api-keys
8. Agent-first onboarding: an "Agent Prompt" block at the top of the quickstart, an installable skill
   (https://github.com/daytona/skills) and a public SKILL.md fallback. https://www.daytona.com/docs/quickstart
9. Machine-readable output that never prompts, so the same CLI works for humans and CI.
   https://www.daytona.com/docs/cli
10. Ephemeral disk free and ephemeral sandboxes free of stopped-state charges - the cost model rewards the
    throwaway-agent workload Daytona is sold for. https://www.daytona.com/docs/billing and https://www.daytona.com/pricing
11. Explicit migration guide with a machine-readable upgrade path: `daytona upgrade <path>` with
    `--dry --force --strict --suggest-v2`. https://www.daytona.com/docs/migrate-from-v0
12. Measured claims where they exist: preemption and eviction are documented (`spotEvictedAt`, 24h retrievability)
    rather than hidden. https://www.daytona.com/docs/preemption

---

## 10. WHAT DOES NOT WORK WELL

COMPLAINT COUNT, three explicit units, all mutually consistent:
- 24 NUMBERED ENTRIES in this section (DOCS 7, PRICING 6, SELF-HOSTING 8, OTHER 3).
- 27 DISTINCT UPSTREAM THREADS behind those 24 entries (9 GitHub issues in DOCS, 2 in PRICING, 11 in
  SELF-HOSTING, 5 in OTHER). The gap exists because D4 bundles 6 separate doc-accuracy and migration-UX issues,
  S7 bundles 6 separate provider-plugin issues, and O3 quotes 4 separate HN threads.
- Of the 24 entries, 14 are COMPLAINT-BACKED (a person or thread filed it), 8 are FIRST-PARTY OBSERVATIONS I
  verified myself (dead doc pages, repo status, BYOC requirements, missing pricing policy), 1 is a THIRD-PARTY
  analyst page (P5), and 1 is a SYNTHESIS of an already-counted thread (O2 reuses D1's issue #937).

PROVENANCE of the 27 threads: title + body read first-hand for the 9 DOCS issues, the 2 PRICING issues, the 5
SELF-HOSTING issues S1-S5, and #600. S7's six provider-plugin issues were captured at title level plus body
detail for #372 and #1335. The 4 HN items were seen in HN Algolia search results with their point counts; only
item 48509317 was fetched for its comment text. Reddit items are listed as UNVERIFIED because Reddit blocked
every fetch path I tried, and they are NOT counted in any number above.

### DOCS
D1. DASHBOARD "GET STARTED" SNIPPET IS BROKEN ON THE SDK IT INSTALLS.
    Label: dashboard quickstart broken.
    Paraphrase: the TypeScript example on the dashboard Get Started page installs @daytona/sdk 2.12.0 and then
    calls `daytona.create()`, which SDK 2.x moved to `daytona.v0.create()`; running it throws "SDK 2.x moved
    Daytona.create to Daytona.v0.create ... To migrate 0.x code, run npx @daytona/upgrade@2.12.0". The reporter
    explicitly notes "the dashboard's source doesn't seem to be public" so he filed it in the SDK repo instead.
    URL: https://github.com/daytona/clients/issues/937 - state CLOSED 2026-12-12, 1 comment. Consensus: single
    reporter, confirmed by a maintainer close, no wider thread.
D2. CLI HELP AND GENERATED DOCS HAVE NO EXAMPLES.
    Label: no copy-pasteable examples.
    Paraphrase: Daytona CLI help and generated docs have no practical Examples sections, making it hard for humans
    AND agents to discover correct command invocations; the fix is Cobra Example blocks on create/list/info/
    start/stop/delete/exec/preview-url/snapshot/volume/organization/mcp so terminal help, generated markdown and
    docs stay in sync.
    URL: https://github.com/daytonaio/daytona/issues/4881 - OPEN, 0 comments, labels cli/enhancement, child of #4878.
D3. UNSUPPORTED DOCKERFILE INSTRUCTIONS FAIL SILENTLY.
    Label: silent build failures.
    Paraphrase: Dockerfile instructions such as ADD and COPY are not supported in Daytona's remote build
    environment but fail silently or without explanation; users and AI agents get unclear feedback, waste time
    troubleshooting, and do not learn that local files were never uploaded as build context. The requested fix is an
    explicit error plus a doc listing supported instructions.
    URL: https://github.com/daytonaio/daytona/issues/2828 - OPEN, 1 comment, labels api/docs/sdk.
D4. A CLUSTER OF DOC-ACCURACY FIXES SHIPPED WITHIN FOUR DAYS.
    Label: docs contradicted the code.
    Paraphrase: between 2026-11-30 and 2026-12-03 the SDK repo merged "fix README and docstring statements that
    contradict the SDK", "document behaviour callers currently find out by trial and error", "correct and complete
    command help and the CLI README", "fix broken cleanup and misleading example names", and "delete() returns
    before the sandbox is destroyed, and the quickstarts don't say so". The published docs were wrong on the
    headline destroy semantics. A related migration-UX gap shipped later: "hint when sandbox list is empty but the
    organization still has Daytona v0 sandboxes" (opened 2026-12-19, closed 2026-12-21) - the CLI had to be taught
    that a v0 org still has sandboxes.
    URLs: https://github.com/daytona/clients/issues/579 https://github.com/daytona/clients/issues/580
    https://github.com/daytona/clients/issues/583 https://github.com/daytona/clients/issues/582
    https://github.com/daytona/clients/issues/369 https://github.com/daytona/clients/issues/1011 - all CLOSED.
D5. THE SELF-HOSTING DOC PAGE IS DELETED (404).
    Label: self-host docs removed.
    Paraphrase: the OSS deployment page that search engines still index
    (https://www.daytona.io/docs/en/oss-deployment) returns HTTP 404 as of 2026-12-23 (verified with curl). The
    live v0 docs index (https://www.daytona.io/docs, v0.251) has NO self-hosting, server, provider or target entry -
    only "Bring Your Own Compute" - and the v2 docs index (https://www.daytona.com/llms.txt) has no self-hosting
    page at all. The 404 list I probed (all 404): /docs/en/oss-deployment, /docs/en/providers,
    /docs/en/configuration/server, /docs/en/server, /docs/en/self-hosting, /docs/en/cli.
D6. TWO LIVE DOC SITES FOR ONE PRODUCT, AND THE OLD ONE STILL LOOKS CURRENT.
    Label: doc site split.
    Paraphrase: daytona.io/docs still serves a full v0.251 site (including a "Deployments" section) with its own
    top nav, while daytona.com/docs serves v2; the v0 CLI binary is `daytona-v0` and the v2 binary is `daytona`,
    so a user reading the wrong site gets commands that do not exist.
    URLs: https://www.daytona.io/docs/en/tools/cli and https://www.daytona.com/docs/cli
D7. The `daytonaio/docs` repo is ARCHIVED. https://github.com/daytonaio/docs (org repo list, archived=true).

### PRICING
P1. CREDITS BURNED FAR FASTER THAN EXPECTED.
    Label: surprise credit burn.
    Paraphrase: one 2 vCPU / 4 GB / 10 GB sandbox running for ONE HOUR drained almost $5 of credits; the reporter
    expected that budget to last weeks. Title: "Billing finishes credits wayyyyyyy faster than normally".
    URL: https://github.com/daytonaio/daytona/issues/4791 - CLOSED, 1 comment, labels bug. Consensus: 1 reporter,
    no maintainer explanation captured in the thread.
P2. NO PROACTIVE LOW-BALANCE ALERT; THE FIRST SIGN IS A FAILED SANDBOX CREATE.
    Label: no low-balance warning.
    Paraphrase: the wallet balance is only visible at /dashboard/billing/wallet; there is no proactive alert when
    funds run low, so the first sign of a depleted balance is a failed sandbox creation rather than a warning.
    For teams running automated pipelines or always-on sandboxes, silent balance depletion causes unexpected
    service interruption with no chance to act in advance. Proposed: a threshold field on the wallet page plus
    email alerts to org admins.
    URL: https://github.com/daytonaio/daytona/issues/4416 - OPEN, 0 comments, labels none.
P3. NO PUBLISHED OVERAGE / SPENDING-CAP POLICY.
    Label: no spend ceiling.
    Paraphrase: the pricing page publishes plan fee, included credits, per-hour rates and hard limits, but no
    overage policy, no hard spending cap, no throttling rule and no statement of what happens when credits run
    out. The docs also split the free-credit rule in two ways: the pricing page says "no credit card required"
    for the trial while Starter credits are split $100 for adding a card and $100 for verifying email, and the
    billing docs say "A pre-paid organization must have a payment method on file to move to a plan with a monthly fee."
    URLs: https://www.daytona.com/pricing and https://www.daytona.com/docs/billing
P4. SESSION-LENGTH CAP MAKES "ALWAYS-ON" IMPOSSIBLE ON STARTER.
    Label: 24h session cap.
    Paraphrase: the published limits table caps a session at 24h on Starter and 48h on Team, with 100 sandboxes on
    Starter and 5,000 on Team, and non-preemptible GPUs plus BYOC restricted to Team/Enterprise. A team that wants
    a long-lived box has to discover the cap by hitting it.
    URL: https://www.daytona.com/pricing (limits table)
P5. THIRD-PARTY CATCHES (cited as third-party, not verified against first-party):
    botperch.com lists burstable billing that charges the guaranteed floor rather than the burst, no published
    outbound data pricing, undocumented volume traffic rates, no published patch cadence for platform images, and
    an example always-on 2 vCPU / 4 GiB / 20 GiB box at about $122.61/month. It also flags that Linux sandboxes
    cannot stop or pause, so they bill until deleted, and that the platform's advertised limits contradict the
    pricing page.
    URL: https://botperch.com/providers/daytona
P6. PRICING-PAGE / DOCS-PAGE DRIFT ON THE SAME FACTS (first-party vs first-party).
    The docs index calls Billing "charges for measured usage instead of a fixed fee"; the pricing page headline
    offers "$200 in free compute ... no credit card required"; the limits page is separate. Both exist and are not
    cross-linked on the pricing page. URLs: https://www.daytona.com/docs/billing https://www.daytona.com/pricing

### SELF-HOSTING
S1. SELF-HOSTED OSS DISK GROWTH FILLS THE HOST.
    Label: disk exhaustion.
    Paraphrase: on a self-hosted OSS Docker Compose deployment with a runner running inner Docker and sandboxes
    also running inner Docker (no Sysbox), one live sandbox grew to 31.2G, its backup image to 31.8G, the runner
    volume to 109G, and the host root disk hit 100%. The bloat is layer duplication under /var/lib/docker/vfs/dir
    from the vfs storage driver; backup snapshots mirror the already-bloated filesystem. The reporter asks whether
    vfs is unavoidable in DinD mode and whether a supported runtime path exists; no answer yet.
    URL: https://github.com/daytonaio/daytona/issues/4680 - OPEN, 0 comments.
S2. DASHBOARD WEBHOOK MANAGEMENT SILENTLY FALLS BACK TO SVIX CLOUD.
    Label: self-host leaks to SaaS.
    Paraphrase: the Daytona API honours SVIX_SERVER_URL, but the dashboard does not pass a self-hosted Svix API
    URL to svix-react, so browser requests for webhook management go to https://api.svix.com instead of the
    configured in-cluster Svix - in self-hosted or split-route deployments.
    URL: https://github.com/daytonaio/daytona/issues/5078 - OPEN, 1 comment, labels bug.
S3. K8S SELF-HOST: RUNNER CANNOT REACH THE API.
    Label: k8s runner connectivity.
    Paraphrase: self-hosted Kubernetes deployment where the runner cannot connect to the API, in containerd clusters.
    URL: https://github.com/daytonaio/daytona/issues/4232 - OPEN.
S4. DOCKER COMPOSE SELF-HOST IGNORES THE OTel COLLECTOR IMAGE.
    Label: compose image mismatch.
    Paraphrase: the Docker Compose for self-hosted does not use the image built from the Snapshot Manager OTel
    Collector Dockerfile.
    URL: https://github.com/daytonaio/daytona/issues/4337 - OPEN.
S5. MINIO DEPENDENCY IS UNMAINTAINED.
    Label: unmaintained dependency.
    Paraphrase: MinIO is no longer maintained and the recommendation is to migrate to RustFS to mitigate risks.
    URL: https://github.com/daytonaio/daytona/issues/4617 - OPEN.
S6. THE OSS SERVER PATH ITSELF IS UNMAINTAINED (the largest self-hosting finding).
    Label: self-host is abandoned.
    Paraphrase: the open-source server repo was archived on 2026-10-03 with the source REMOVED (the repo root now
    holds only README.md and assets/), the README states core development moved to a private codebase in June 2026
    and that the repo will receive no further updates, fixes or releases, and the self-hosting docs page 404s. The
    provider plugins survive only as `legacy-daytona-provider-*` repos. Self-hosting the OSS Daytona server is now
    an unsupported, undocumented, frozen path.
    URLs: https://github.com/daytonaio/daytona https://raw.githubusercontent.com/daytonaio/daytona/main/README.md
    https://www.daytona.io/docs/en/oss-deployment (404)
S7. PROVIDER PLUGIN UX WAS A KNOWN PAIN EVEN WHEN IT WAS SUPPORTED (v0 era, closed issues).
    - "daytona provider install is randomized": every run returns a shuffled provider list so the user has to eyeball
      the selection, which "just increases cognitive load". https://github.com/daytonaio/daytona/issues/1335
    - "Provider configuration UX": provider config values (OS/arch combos, image name, build name+version) are hard
      to guess and need recognition-over-recall with substring suggestions and dropdowns, which the TUI lacked and
      the issue argued is easier in a web app. 17 comments, bounty, rewarded.
      https://github.com/daytonaio/daytona/issues/372
    - "Add non-installed providers to the 'Choose a Target' TUI screen".
      https://github.com/daytonaio/daytona/issues/1204
    - "daytona provider list fails to list installed providers".
      https://github.com/daytonaio/daytona/issues/1334
    - "Docker Provider Plugin Error Preventing Daytona Startup".
      https://github.com/daytonaio/daytona/issues/1408
    - "I can't create a workspace successfully using AWS provider".
      https://github.com/daytonaio/daytona/issues/1633
S8. THE V2 ANSWER TO SELF-HOSTING IS BYOC, AND IT IS ENTERPRISE-ONLY, ENTERPRISE-ONLY, AND KUBERNETES-ONLY.
    BYOC requires amd64 KVM nodes on bare metal or nested virtualization, nftables and conntrack, privileged pods with
    host networking and host PID namespace, a dedicated node pool for the region proxy, a registration token, a proxy
    token, a private IPv4 sandbox range (default 10.213.0.0/16, immutable), an HTTPS toolbox-proxy URL, a unique
    preview domain, Helm 3.8+. Non-preemptible GPUs and BYOC are Team/Enterprise; BYOC is Enterprise-only.
    URL: https://www.daytona.com/docs/bring-your-own-compute and https://www.daytona.com/pricing

### OTHER
O1. NAMING CHURN IS SEVERE AND THE WORD "SNAPSHOT" CHANGED MEANING.
    workspace -> dev environment -> sandbox; dev container -> declarative builder -> image; snapshot (filesystem) ->
    image, while snapshot now means MEMORY; target -> region + runner; providers retired; auto-stop -> idle timeout;
    auto-archive dropped; `write:snapshots` -> `write:images`. The same word ("snapshot") means a filesystem artifact
    in v0 and a memory artifact in v2, which is the worst kind of churn for a product whose whole pitch is
    "persistent vs ephemeral".
    URLs: https://github.com/daytonaio/daytona/issues/600 https://github.com/daytonaio/docs/commit/24ecacb01a828dedaf496a577dc40522cdc81a03
    https://www.daytona.com/docs/migrate-from-v0
O2. THE DASHBOARD IS NOT OPEN SOURCE WHILE THE SDK IS - AND THEY DRIFTED.
    The dashboard's own Get Started page shipped a snippet the SDK had already broken (D1), and the reporter could
    not file it in the right place because the dashboard source is not public. Two surfaces, one product, no shared
    source of truth for the examples.
    URL: https://github.com/daytona/clients/issues/937
O3. CLOSED SOURCE + ISOLATION CONCERNS, plus two very recent security headlines (HN titles and points only - I did
    NOT read the linked articles).
    - "Daytona is going closed source" (7 points, 3 comments, 2026-06-12). Top comments: "Security by obscurity is
      not the answer"; "Don't know what the product is, but thanks for the warning to never use it. The
      vulnerabilities will still easily be found without the source. This is just a lame excuse."
      URL: https://news.ycombinator.com/item?id=48509317
    - "We paid for one normal Daytona account and got root access on 8 servers" (6 points, 0 comments, 2026-12-22).
      URL: https://news.ycombinator.com/item?id=50999646
    - "Daytona critical vulnerability leads to root escape" (4 points, 0 comments, 2026-12-21), pointing at
      https://codeant.ai/security-research/syncjack-daytona-sysbox-container-escape (seen in HN metadata, NOT fetched).
      URL: https://news.ycombinator.com/item?id=50996020

### EXPLICIT "NOT FOUND" ANSWERS
- NOT FOUND: a complaint about a sudden PRICE INCREASE or a published price-change announcement plus backlash.
  I found no first-party price-change notice and no issue titled about a price rise.
- NOT FOUND: a complaint about a switch from credit-based to pay-as-you-go. The current model IS pay-as-you-go
  with credits layered on top; no thread describes a transition, so the "credit-based -> PAYG" pain is unfindable
  in this evidence base.
- NOT FOUND: "SURPRISE INVOICE" complaints. I found credits-drained-too-fast and no-low-balance-alert (P1, P2),
  which are adjacent but not the same claim.
- NOT FOUND: any Reddit thread I could actually READ. Reddit blocked WebFetch on www.reddit.com and
  old.reddit.com, and https://www.reddit.com/search.json returned an HTML beta page instead of JSON. Reddit URLs
  that appear in search results (UNVERIFIED, bodies not read, not counted as findings):
  https://www.reddit.com/r/AI_Agents/comments/1ua4fvp/best_daytona_io_alternative_for_persistent_agents/
  https://www.reddit.com/r/LangChain/comments/1sr60mz/sandbox_pricing_calculator_vercel_vs_freestyle/
  https://www.reddit.com/r/computing/comments/1qhrwai/looking_for_guidance_on_transferring_or_utilizing/
- NOT FOUND: a "docs only cover the CLI not the server" complaint phrased that way. The equivalent, and stronger,
  finding is D5: the server / self-hosting docs were deleted outright.
- NOT FOUND: a `daytona new` command in any Daytona version.
- NOT FOUND: "prebuild" or "devcontainer" anywhere in the current v2 docs (0 grep hits in llms-full.txt).
- NOT FOUND: an "archived" state, auto-archive timer, or auto-delete interval in v2 (explicitly dropped).
- NOT FOUND: a first-party or live-verified v2 dashboard sidebar label list.
- NOT FOUND: a published overage/spending-cap policy and no published outbound data pricing (first-party).

---

## 11. INTERACTION PATTERNS WORTH ADOPTING

1. ONE-COMMAND CREATE FROM A DEFAULT ARTIFACT. `daytona sandbox create` / `POST /sandboxes {}` with every field
   defaulted and every default printed in the docs. Copy this: make the zero-argument path the documented path.
2. ZERO-PROMPT MACHINE-READABLE MODE. The same binary emits JSON in non-TTY mode and NEVER prompts there, so one CLI
   serves humans and CI. Adopt the "piped output never prompts" rule literally.
3. ARTIFACT TYPE = BROWSABLE CATEGORY. Image and Snapshot are separate top-level resources, not per-sandbox badges.
   Two artifact types with disjoint semantics is easier to learn than one "snapshot" with modes.
4. ARTIFACT-SCOPED TEMPLATES. "Configured sandboxes as templates" - capture a hand-built sandbox and boot the next
   one from it. Removes the need to author a Dockerfile for everyday setups.
5. AUTO-NAMING WITH RESERVED PREFIXES. "sandbox-" + 8 hex chars by default, and a published reserved-prefix list
   (sbx_, vol_, img_, snap_, prj_, ...) so generated names cannot collide with chosen ones.
6. AUTO-CLEANUP OF A FAILED CREATE. `--create-ttl` default 1h: if it never reaches running, the server deletes it.
   A broken build cannot leak a zombie sandbox.
7. LOG THAT SURVIVES THE FAILURE. "The log stays readable after the sandbox stops or fails." Adopt: never tear down
   the artifact that explains the failure.
8. SCOPED, TTL-BOUND, SANDBOX-LOCAL ACCESS TOKENS with an explicit operation enum (toolbox, desktop, ssh,
   sandbox:stop, ...) instead of a general-purpose key.
9. POLICY ON THE OBJECT, NOT IN A GLOBAL SETTINGS PAGE. Idle timeout, create TTL, network allow list and labels live
   on the sandbox. Globals stay for org-level things only.
10. LABEL-BASED GROUPING AS THE ORGANIZING SPINE. Up to 10 key-value labels per sandbox, and make the dashboard
    group by them (Daytona has not; issue #4412 is the request).
11. PROVIDER/REGION AS AN ABSTRACTION WITH A DEFAULT. The region's default CPU type and architecture are chosen for
    you; you only pick hardware when you care. The v0 "Choose a Target" TUI was the opposite lesson.
12. HEADLESS-FIRST AUTH. Three login modes (browser, device code, static token) chosen by environment rather than by
    the user, plus named profiles that remember org+project context.
13. DOCS THAT START WITH AN AGENT PROMPT. The v2 quickstart opens with a copy-pasteable block that tells an agent
    how to set itself up, with a skill repo and a SKILL.md fallback.
14. EXPLICIT "WHAT SURVIVES" TABLE. The persistence doc publishes an operation -> retained-state table. Publish the
    equivalent for every ambiguous user question.
15. WRITE-IMPLIES-READ SCOPES. Picking a write scope grants read automatically; users cannot accidentally
    under-scope a key and fail at runtime.

---

## 12. WHAT NEEDS A BACKEND CHANGE vs WHAT IS PURE UI

### Needs a backend change (server, API or data model)
- Low-balance email alert: needs a wallet-balance-threshold setting, a balance read, and an email dispatcher.
  Issue #4416.
- A spend ceiling / overage policy: needs metering plus a hard-stop path, plus a public statement of what happens
  at zero credit. Issue #4791 plus the missing policy on https://www.daytona.com/pricing.
- Billing aggregation per project and per label group: needs an org usage rollup keyed by labels.
  Issue #4414 (https://github.com/daytonaio/daytona/issues/4414).
- Dashboard grouping of sandboxes by label: needs a list endpoint that filters/groups by label.
  Issue #4412.
- A self-hosted Svix URL that the BROWSER can read: needs a public runtime-config endpoint exposing the Svix API URL.
  Issue #5078.
- Reclaiming resources of error-state VMs: needs a reaper. Issue #5142.
- Accurate sandbox activity events ("Last Event"): needs a correct event stream. Issue #4332.
- Sandbox list de-duplication: needs a list-endpoint fix. Issue #3485.
- Enforcing DAEMON_START_TIMEOUT_SEC / SANDBOX_START_TIMEOUT_SEC: a runner config bug. Issue #4564.
- A per-sandbox HEALTH signal: no documented health endpoint exists; "lost" status and the create TTL are the only
  proxies. A heartbeat plus an explicit health field would be a backend addition.
- Warm-pool / pre-warmed capacity: NOT FOUND in v2; would be a backend feature (it was a v0 doc section).
- Preemptible GPU recovery after eviction: `spotEvictedAt` plus 24h retrievability exist; automatic re-provisioning
  would be backend work.

### Pure UI / client-side (no backend change needed)
- Show PERSISTENCE MODE as a visible badge on each sandbox row (persistent vs ephemeral).
- Show PROVENANCE on each sandbox row: "booted from image X" or "restored from snapshot Y".
- Show the IDLE TIMEOUT COUNTDOWN and the CREATE-TTL COUNTDOWN while the sandbox is queued/creating.
- Show the last console log lines inline on the sandbox row, using the endpoint that already works.
- Show LABELS as chips, with grouping and filtering by label.
- Show the failing reason inline when a sandbox is in `error` (the state already exists server-side).
- Show the resolved price tier (region multiplier, CPU type, preemptible vs on-demand) on the CREATE screen so cost
  is predictable before the click.
- Put a project/organization switcher in the header (the context already resolves server-side).
- Show a live "spending" figure per sandbox where a telemetry key exists.
- Fix the Get Started snippet to the v2 API. Issue #937.
- Add Examples sections to CLI help and regenerate the docs from them. Issue #4881.
- Render the supported / unsupported Dockerfile instruction list in the build UI and in the docs. Issue #2828.
- Show reserved-name prefixes and auto-generated name format next to the name field.
- Add a persistent, always-visible indicator of which API version (v0 vs v2) a given command belongs to, to end the
  two-doc-sites split.
- Provide a self-hosting status page or banner in the OSS dashboard stating that the self-hosted server is frozen
  and unsupported, so operators are not silently guessing.

---

## URLS ACTUALLY USED (every one was seen in a search result or fetched)

FIRST-PARTY DOCS AND PRODUCT
- https://www.daytona.io/docs - v0 (v0.251) docs index, full sidebar
- https://www.daytona.io/docs/ - v0 docs index, top nav and sidebar
- https://www.daytona.io/docs/en/sandboxes - v0 sandbox concepts and defaults
- https://www.daytona.io/docs/en/persistence - v0 persistent vs ephemeral, cold/hot snapshots
- https://www.daytona.io/docs/en/snapshots - v0 snapshots and images
- https://www.daytona.io/docs/en/architecture - v0 control plane / runner / proxy
- https://www.daytona.io/docs/en/tools/cli - v0 CLI reference (daytona-v0 tree)
- https://www.daytona.io/docs/en/oss-deployment - v0 self-hosting page, NOW 404
- https://www.daytona.io/pricing - v0 pricing page
- https://www.daytona.io/dotfiles/updates/daytona-is-going-closed-source - closed-source announcement, 2026-06-11
- https://www.daytona.io/definitions/d/development-container - devcontainer definition page, NOW 404
- https://www.daytona.com/docs - v2 docs index
- https://www.daytona.com/llms.txt - v2 docs index with all page URLs
- https://www.daytona.com/llms-full.txt - v2 full docs dump (CLI flags, states, migration tables)
- https://www.daytona.com/docs/cli - v2 CLI overview and command groups
- https://www.daytona.com/docs/cli/sandboxes-and-resources - v2 sandbox/image/snapshot/volume commands
- https://www.daytona.com/docs/cli/login-and-context - v2 login, profile, whoami
- https://www.daytona.com/docs/migrate-from-v0 - v0 -> v2 rename and permission mapping
- https://www.daytona.com/docs/billing - v2 plans, wallet, credits, rate modifiers
- https://www.daytona.com/docs/lifecycle - v2 state machine and idle timeout
- https://www.daytona.com/docs/persistence - v2 persistent vs ephemeral, image vs snapshot
- https://www.daytona.com/docs/operations - v2 logs, metrics, access tokens, labels
- https://www.daytona.com/docs/api-keys - v2 key types, scopes, dashboard links
- https://www.daytona.com/docs/quickstart - v2 onboarding steps and the Agent Prompt block
- https://www.daytona.com/docs/bring-your-own-compute - v2 BYOC/self-host requirements
- https://www.daytona.com/pricing - v2 plans, rates, limits table
- https://app.daytona.com - v2 dashboard root (no nav renderable)
- https://app.daytona.com/dashboard/sandboxes - v2 dashboard sandboxes route (no nav renderable)

GITHUB
- https://github.com/daytonaio/daytona - archived repo README
- https://raw.githubusercontent.com/daytonaio/daytona/main/README.md - archive + closed-source notice
- https://raw.githubusercontent.com/daytonaio/daytona/v0.190.0/apps/dashboard/src/components/Sidebar.tsx - v0 sidebar labels (VERIFIED)
- https://raw.githubusercontent.com/daytonaio/daytona/v0.190.0/apps/dashboard/src/routes.ts - v0 route table
- https://raw.githubusercontent.com/daytonaio/daytona/v0.190.0/apps/dashboard/src/enums/RoutePath.ts - v0 route enum
- https://api.github.com/repos/daytonaio/daytona - archived=true, pushed_at 2026-07-24
- https://api.github.com/orgs/daytonaio/repos?per_page=100&sort=updated - daytonaio repo list (docs archived)
- https://api.github.com/orgs/daytona/repos?per_page=100&sort=updated - daytona repo list (legacy providers, clients, skills)
- https://github.com/daytonaio/docs/commit/24ecacb01a828dedaf496a577dc40522cdc81a03 - "rename workspace to sandbox in text (#251)"
- https://github.com/daytonaio/daytona/issues/600 - "Rename Workspace to Dev Environment"
- https://github.com/daytonaio/daytona/issues/372 - Provider configuration UX
- https://github.com/daytonaio/daytona/issues/1335 - provider install is randomized
- https://github.com/daytonaio/daytona/issues/1204 - Choose a Target TUI
- https://github.com/daytonaio/daytona/issues/1334 - provider list fails
- https://github.com/daytonaio/daytona/issues/1408 - Docker Provider Plugin Error
- https://github.com/daytonaio/daytona/issues/1633 - AWS provider workspace creation fails
- https://github.com/daytonaio/daytona/issues/2828 - Dockerfile instructions fail silently
- https://github.com/daytonaio/daytona/issues/4881 - CLI help needs Examples
- https://github.com/daytonaio/daytona/issues/4791 - credits burned fast
- https://github.com/daytonaio/daytona/issues/4416 - no low-balance alert
- https://github.com/daytonaio/daytona/issues/4414 - billing aggregation per label group
- https://github.com/daytonaio/daytona/issues/4412 - dashboard grouping by label
- https://github.com/daytonaio/daytona/issues/4680 - self-host disk growth
- https://github.com/daytonaio/daytona/issues/5078 - dashboard uses Svix Cloud when self-hosted
- https://github.com/daytonaio/daytona/issues/4232 - k8s self-host runner cannot reach API
- https://github.com/daytonaio/daytona/issues/4337 - compose does not use the OTel collector image
- https://github.com/daytonaio/daytona/issues/4617 - MinIO unmaintained
- https://github.com/daytonaio/daytona/issues/5142 - error-state resources not reclaimed
- https://github.com/daytonaio/daytona/issues/4332 - dashboard Last Event inaccurate
- https://github.com/daytonaio/daytona/issues/3485 - duplicate sandbox rows
- https://github.com/daytonaio/daytona/issues/3425 - 502 missing daytona-daemon
- https://github.com/daytonaio/daytona/issues/4564 - runner timeout env vars not enforced
- https://github.com/daytona/clients/issues/937 - dashboard Get Started snippet broken on SDK 2.x
- https://github.com/daytona/clients/issues/579 - README/docstrings contradict the SDK
- https://github.com/daytona/clients/issues/580 - document behaviour found by trial and error
- https://github.com/daytona/clients/issues/582 - broken cleanup and misleading example names
- https://github.com/daytona/clients/issues/583 - command help and CLI README
- https://github.com/daytona/clients/issues/369 - delete() returns before destroy; quickstarts do not say so
- https://github.com/daytona/clients/issues/1011 - CLI hint when list is empty but v0 sandboxes exist
- https://github.com/daytona/skills - agent skill repo referenced by the quickstart

COMMUNITY AND THIRD PARTY
- https://news.ycombinator.com/item?id=48509317 - "Daytona is going closed source" (7 points, 3 comments)
- https://news.ycombinator.com/item?id=50999646 - "We paid for one normal Daytona account and got root access on 8 servers" (6 points)
- https://news.ycombinator.com/item?id=50996020 - "Daytona critical vulnerability leads to root escape" (4 points)
- https://news.ycombinator.com/item?id=50060249 - HN thread mentioning Daytona credits and tier-3 restrictions (3 comments)
- https://botperch.com/providers/daytona - third-party pricing "catches" and dashboard description
- https://www.reddit.com/r/AI_Agents/comments/1ua4fvp/best_daytona_io_alternative_for_persistent_agents/ - UNVERIFIED, not readable
- https://www.reddit.com/r/LangChain/comments/1sr60mz/sandbox_pricing_calculator_vercel_vs_freestyle/ - UNVERIFIED, not readable
- https://www.reddit.com/r/computing/comments/1qhrwai/looking_for_guidance_on_transferring_or_utilizing/ - UNVERIFIED, not readable
- https://codeant.ai/security-research/syncjack-daytona-sysbox-container-escape - seen in HN item metadata, NOT fetched

---

END NOTE: complaint count as of this file: 24 numbered entries (DOCS 7, PRICING 6, SELF-HOSTING 8, OTHER 3)
covering 27 distinct upstream threads; Reddit threads are UNVERIFIED and excluded from both numbers.
Nav labels: v0 verified from Sidebar.tsx at tag v0.190.0; v2 labels are INFERRED from doc routes and were NOT
verified against the live dashboard (source private, app renders no nav to a fetcher).
Report file: /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/redesign/research/daytona.md
