# Ephemeral sandbox UX research: Daytona, Modal, Morph, Shipyard

All strings below are quoted from primary sources fetched on 2026-12-23. Where a source does not
state something, this file says "not documented" instead of guessing.

Important source caveat: `daytonaio/daytona` is an archived repository (last push 2026-07-24; `main`
now holds only a README plus a "daytona maintenance notice" commit). Every dashboard string quoted
here comes from the historical commit `b5a5d9e7` (2026-06-23), file paths noted per item.

---

## DAYTONA

### Create form (dashboard source, commit `b5a5d9e7`)

File: `apps/dashboard/src/components/Sandbox/CreateSandboxSheet.tsx`

Sheet title "Create Sandbox", sheet description "Create a new sandbox in your organization."

Exact fields, labels and defaults:

- "Name" - input placeholder "my-sandbox"; description "Optional. If not provided, the sandbox ID will be used as the name. Names are reusable"
- "Source" - two tabs, "Snapshot" and "Image"; default is `Source.SNAPSHOT`
- "Snapshot" - select, placeholder "Default snapshot"; helper text "<defaultSnapshot> will be used."
- "Image" - input, placeholder "ubuntu:22.04"
- "Resources" group header, then "Compute (vCPU):" (placeholder "1"), "Memory (GiB):" (placeholder "1"), "Storage (GiB):" (placeholder "3")
- "GPU type" select, and an "Allocate GPU" checkbox whose description is "GPU sandboxes are always ephemeral and auto-deleted when stopped."
- "Region" - select; a separate checkbox "Set this as the organization's default region" with description "Use the selected region by default for future sandboxes in this organization."
- "Lifecycle" group: "Auto-stop (min):", "Auto-archive (min):" (placeholder "10080 (7 days)"), "Auto-delete (min):"
- "Ephemeral" checkbox, description "Automatically delete the sandbox when it stops." (for GPU: "Required for GPU sandboxes - automatically deleted when stopped.")
- "Network" group: "Public HTTP Preview" ("Allow public access to HTTP preview URLs.") and "Block All Network Access" ("Block all outbound network access from the sandbox.")
- "Environment Variables" (row placeholders "Key" / "Value") and "Labels"

Form defaults, from the `defaultValues` object in the same file: `name: ''`, `source: Source.SNAPSHOT`,
`snapshot: undefined`, `image: ''`, `regionId: undefined`, `cpu/memory/disk: undefined`,
`autoStopInterval: undefined`, `autoArchiveInterval: undefined`, `autoDeleteInterval: undefined`,
`envVars: []`, `labels: []`, `public: false`, `networkBlockAll: false`, `ephemeral: false`,
`setAsDefaultRegion: false`, `gpu: false`. Every numeric field is blank in the form, so the server
default applies. Documented server defaults (www.daytona.io/docs/sandboxes.md): auto-stop "15 minutes"
when unspecified, auto-archive "0" disables it, auto-delete "0" disables it, TTL "0" means no
wall-clock deadline.

Primary button: "Create" (submit button in the sheet footer; the trigger uses `CreateResourceButton`
whose default label is "Create"). Secondary button "Cancel".

### Expiry and cleanup communication

Expiry is expressed as three interval fields, never as a countdown. Tooltips: auto-stop is "Minutes of
inactivity before stopping. Resets on preview access, SSH, or Toolbox API calls." with "0 = disabled";
auto-archive shows "0 = max (30 days)"; auto-delete shows "0 = deleted on stop" and "-1 = disabled".
The legacy CLI documents the same knobs as "--auto-stop", "--auto-archive", "--auto-delete",
"--auto-pause". There is also a separate wall-clock "ttl" (SDK) / "ttl" (JSON) field: "Wall-clock TTL
destroys a sandbox after a fixed deadline regardless of state."

### What the UI shows and does not show

Daytona's sandbox table does show infrastructure identifiers. Column headers in
`apps/dashboard/src/components/SandboxTable/columns.tsx`: "Name", "UUID", "State", "Class", "Snapshot",
"Region", "Resources", "Labels", "Last Event", "Created". A UUID, the sandbox class and the region are
all on screen. Never surfaced in the dashboard: node or host name, internal or private IP, CPU
architecture (arch is a CLI-only flag, `--cpu-arch`, documented as "CPU architecture constraint"), and
raw disk or image layers.

### How a sandbox is stopped

Row action menu items, from `apps/dashboard/src/components/SandboxTable/SandboxTableActions.tsx`:
"Stop", "Pause", "Archive", "Delete", plus the strings "Stopping sandbox" and "Stop sandbox".
On the detail page, `apps/dashboard/src/components/sandboxes/SandboxActionsSegmented.tsx` uses tooltip
"Start sandbox" / "Resume sandbox" (the latter when state is paused) and aria-labels "Pause sandbox",
"Archive sandbox", "Delete sandbox". Stopping is explicit; auto-stop is the automatic path.

### How the user knows a sandbox is live

A "State" column plus per-sandbox state badges. v1 states: "Creating" ("The sandbox is provisioning
and will be ready to use."), "Started" ("The sandbox has started and is ready to use."), "Stopping"
("the sandbox is in the stopping state and does not accept new requests."), "Stopped", "Deleting",
"Error" ("An operation fails or times out."). v2 states: queued, creating, starting, started, pausing,
paused, stopping, stopped, destroying, destroyed, error, unknown.

### Navigation and auth

Dashboard sidebar labels (v1, `apps/dashboard/src/components/Sidebar.tsx`): "Sandboxes", "Snapshots",
"Registries", "Volumes", "Audit Logs", "API Keys", "Webhooks", "Limits", "Members", "Settings",
"Spending", "Wallet", "Regions", "Runners". v2 docs site sections: "Get started", "SDKs", "Sandboxes",
"Toolbox", "Access", "Guides". Credential is an organization-scoped API key issued on the "API Keys"
page; the create button is disabled when no organization is selected, so an org context is mandatory.

### Failure states

Form-level validation error: "Selected snapshot is not available in any region you can use."
API constants in `apps/api/src/common/constants/error-messages.ts`:
"To increase concurrency limits, upgrade your organization's Tier by visiting ${dashboardUrl}/limits.",
"Consider archiving your unused Sandboxes to free up available storage.",
"Need higher resource limits per-sandbox? Contact us at ... and let us know about your use case."
CLI error codes: "DEFAULT_IMAGE_NOT_CONFIGURED", "403 FEATURE_NOT_ENABLED", "503 SERVICE_UNAVAILABLE".

### Onboarding and shell

There is a "Default snapshot" preset path (a snapshot is the default source) and an Onboarding route.
A shell appears in the sandbox detail page as one of seven tabs: logs, traces, metrics, spending,
terminal, filesystem, vnc (component `SandboxTerminalTab`).

---

## MODAL

### Creation

Modal's sandbox creation is SDK-first; there is no documented dashboard form. Exact signature from
https://modal.com/docs/reference/modal.Sandbox: `Sandbox.create(*args, app=None, name=None, tags=None,
image=None, env=None, secrets=None, timeout=300, idle_timeout=None, workdir=None, gpu=None, cloud=None,
region=None, cpu=None, memory=None, runtime=None, block_network=False, outbound_cidr_allowlist=None,
outbound_domain_allowlist=None, outbound_policy=None, inbound_cidr_allowlist=None, volumes={}, pty=False,
encrypted_ports=[], h2_ports=[], unencrypted_ports=[], custom_domain=None, proxy=None,
include_oidc_identity_token=False, readiness_probe=None, verbose=False, environment_name=None, ...)`.
Documented defaults: `timeout=300` ("Maximum lifetime of the sandbox in seconds."), `idle_timeout=None`,
`block_network=False`, `pty=False`, `include_oidc_identity_token=False`, `volumes={}`.

A sandbox needs a host App: "Sandboxes require an `App` to be passed when spawned from outside of a
Modal container." and "Each name must be unique within an App - only one *running* Sandbox can use a
given name at a time."

Primary button label: not documented. The Modal dashboard is not public and the docs never show a
creation sheet, so there is no button string to quote.

### Expiry and cleanup

Two independent timers, both numeric fields in the SDK: `timeout` (300 s default) and `idle_timeout`
(default `None`). Termination reasons are a documented enum: exited, failed, start_failed,
scheduling_timeout, user_terminated, app_stopped, timeout, idle_timeout, preempted, memory_contention,
memory_thrashing, memory_limit, platform_error, security_policy, spend_limit. Definitions include
"timeout" ("The Sandbox reached its configured `timeout`."), "idle_timeout" ("The Sandbox reached its
configured `idle_timeout`."), "user_terminated" ("The Sandbox was explicitly terminated through the SDK
or dashboard.") and "spend_limit" ("The Workspace or Environment reached its spend limit.").
Status is read with `Sandbox.status()`; `is_running` is True "while the Sandbox is `starting`, `ready`,
or `terminating`." An error flag "is `None` until the Sandbox is `terminated`", then False for
exited/user_terminated/idle_timeout/app_stopped and True for all others. States: created, scheduled,
starting, ready, terminating, terminated.

### What the UI never shows

Modal's own surfaces are code and CLI, so there is no console showing container IDs, node names or
internal IPs. The public dashboard shows a URL per sandbox and nothing else infrastructural.

### CLI groups (from https://modal.com/docs/cli/latest.md)

"modal run" ("Run a Modal function or local entrypoint."), "modal serve", "modal deploy", "modal shell"
("Run a command or interactive shell inside a Modal container."), "modal curl". Compute group: "modal
app", "modal container", "modal endpoint", "modal function", "modal server". Storage: "modal image",
"modal dict", "modal secret", "modal queue", "modal volume". Configuration: "modal workspace", "modal
environment", "modal profile", "modal config", "modal token", "modal skills", "modal setup".
Observability: "modal billing", "modal changelog", "modal dashboard" ("Open the Modal Dashboard in a
web browser."). There is no sandbox command group - the closest thing is "modal shell".

### Auth, presets, onboarding

Credential is a workspace token: "modal token" ("Manage tokens."), "modal workspace" ("Interact with
the current Modal Workspace."), "modal profile", "modal setup" ("Bootstrap Modal's configuration.").
The template analogue is an Image ("modal image" - "Manage Images.") plus the App; a sandbox always
starts from an App plus an image. Docs onboarding pages are not listed publicly; the "apps" page is
referenced: "You can view a list of all currently running Apps on the `apps` page." App teardown is
explicit: an app runs "until you stop it via the `web UI` or the `modal app stop` command."

---

## MORPH

Note: `docs.morphllc.com` does not resolve. The live docs are `cloud.morph.so/docs`, and the CLI is
`morphcloud`.

### Concept

"Devboxes are the primary user-facing object in Morph Cloud." "Every devbox is created from a template",
or "Create a devbox from a snapshot (frozen state)". Underlying primitives are instances and snapshots:
"To launch a new instance, you need a Snapshot ID." and "Each instance runs from a saved snapshot."

### Creation fields

The dashboard creation form is not documented (login required), so field labels and the primary button
label are not documented. What is documented is the CLI shape: `morphcloud devbox template list`, then
`morphcloud devbox start "$TEMPLATE_ID" --name "my-devbox" --json` (the response carries `.id`).
Instances: `morphcloud instance start snapshot_abc123 --ttl-seconds 3600 --ttl-action stop`. HTTP
exposure: `morphcloud devbox expose-http "$DEVBOX_ID" --name app --port 3000`.

### TTL and expiry

Fields are `ttl_seconds` (Python) / `ttlSeconds` (TypeScript) / `--ttl-seconds` (CLI) plus an action
`ttl_action` / `ttlAction` / `--ttl-action` with values 'stop' or 'pause'. Wording for "stop": "The
instance will be completely shut down, and all resources will be released." and "You will no longer be
charged for the instance after it stops." For "pause": "The instance will be paused, preserving its
memory state." and "You will still be charged for storage, but not for compute resources while the
instance is paused." Devbox auto-sleep: "Devboxes can auto-pause when idle (serverless-style) while
preserving memory state for instant resume." To keep one running, "disable auto-sleep / TTL policies
for the devbox in the dashboard". Default TTL duration and default action: not documented.

### How the user knows it is live

Dashboard affordances documented by name: "Open in VSCode", "Open in Cursor", "Live Preview". A
devbox "can expose a live preview URL for a web app or API." Instance status field is shown but the
status values are not listed on the page.

### How it is stopped

Explicit CLI: `morphcloud instance stop morphvm_abc123` ("Stopping an instance terminates the virtual
machine and releases the resources."), `morphcloud devbox pause`, `morphcloud devbox resume`,
`morphcloud devbox delete`. Snapshotting a live instance: `morphcloud instance snapshot morphvm_abc123`.

### Navigation, auth, presets, shell

Docs sidebar labels: "Morph Cloud", "Start Here", "Concepts", "Devboxes", "Actions", "EFS",
"Responses Proxy", "Documentation", "REST API", "Frequently Asked Questions", "Blog", "Changelog";
under Start Here: "First Success", "Developers". Devbox sub-pages: "Getting started", "Development",
"Deep links", "Agent tokens", "Prototyping", "Sharing & collaboration", "How Devboxes map to VM
primitives". Credential: "MORPH_API_KEY" (optional "MORPH_DEVBOX_BASE_URL"); sharing is by URL
"to anyone in your Morph Cloud organization". Presets are templates: `morphcloud devbox template list`.
Shell: SSH (`morphcloud devbox ssh "$DEVBOX_ID" ...`) plus a tmux API (POST
`/api/devboxes/{id}/tmux/sessions`), and "Deep links" - "Open a Devbox directly to a tmux session for
a specific Linux user, embedded preview, and workspace window layout."

### Failure

Not documented. The docs show a `status` field without enumerating values or error strings.

---

## SHIPYARD

Note: `docs.shipyard.build` now 301-redirects to `https://docs.stackgen.com/shipyard`. The
`shipyardmcp.com` site is a different product (a project-scaffolding CLI whose commands include
"shipyard init <name> --domain"); it is a name collision and its labels are excluded below.

### Creation

Shipyard's unit is an environment built from a Docker Compose file, not a generic sandbox. Dashboard
flow: the "+ Application" button, then "Select repository and branch" (GitHub, GitLab or Bitbucket),
"+ Add repository" for multi-repo apps, "Select Compose file & services" (services auto-detected from
`docker-compose.yml`), "Add environment variables", optional "Compose Override", "Unique Domain" and
"CORS Headers", then the button "Create application". Validation runs as "Preflight Checks" on
"ports, volumes, labels".

### Navigation

Docs sidebar labels: "Shipyard", "All documentation", "Introduction"; "Getting Started" with "What is
Shipyard?", "Quickstart", "Installation"; "Environments" with "Deploy an Environment", "Configuration",
"Observability & Reporting", "Integrations", "CLI", "API", "MCP"; then "Resources".

### Live state and URL

A green "Visit" button appears when the build is done and "opens the environment's 'uniquely-generated
URL'". "Build Details" streams Docker build logs; container logs appear once services run. Teammates
get access via "adding visitors".

### Lifecycle

CLI, from the shipyard/shipyard-cli README: `shipyard get environments` (flags `--branch`, `--deleted`
(default false), `--json` (default false), `--name`, `--org-name` (default: your default org),
`--page` (default 1), `--page-size` (default 20), `--pull-request-number`, `--repo-name`),
`shipyard get environment {environment_uuid}` (flags `--json` default false, `--org-name` default org,
`--bypass-token` default false), `shipyard stop environment {environment_uuid}` ("Stop a running
environment"), `shipyard restart environment {environment_uuid}`, `shipyard cancel environment
{environment_uuid}` ("Cancel ongoing build for an environment"), `shipyard rebuild environment
{environment_uuid}`, `shipyard revive environment {environment_uuid}` ("Revive a deleted environment"),
`shipyard detached deploy {application_build_uuid} --name my-detached-env`, `shipyard detached delete
{environment_uuid}`. Environments rebuild automatically on push: the dashboard shows the environment
"immediately start rebuilding".

TTL or expiry: not documented. Quota is expressed in "Drydocks": "One Drydock will allow you one
running environment at a time", and you "spin them up and down to fit within your Drydock allotment."

### Auth

`shipyard set token`; env var "SHIPYARD_API_TOKEN"; config keys "SHIPYARD_API_TOKEN" and "ORG";
default config "$HOME/.shipyard/config.yaml"; per-invocation "--config {path}". "The values of your
environment variables override their corresponding values in the config." Org is resolved by
`shipyard get orgs` / `shipyard set org {org-name}`.

### Snippets and stacks

Neither "snippets" nor "stacks" appears in the current Shipyard docs or in the shipyard/shipyard-cli
README: not documented. The only "stack" wording found belongs to the unrelated shipyardmcp product.

### Onboarding and failure

Onboarding is a forked starter repo (React + Flask) plus the "+ Application" wizard. Failure detail is
a build log under "Build Details"; exact error strings: not documented.

---

## Takeaways for Stratum

- Daytona is the only one of the four with a real console form, and it shows UUID, Class, Region and
  Resources as first-class columns. Its expiry story is three interval fields with explicit
  "0 = disabled" semantics, never a countdown.
- Modal pushes every parameter into the SDK, so a dashboard design would have to invent the form
  itself; the durable concepts are `timeout` (300 s default), `idle_timeout`, and a named termination
  reason enum.
- Morph separates user-facing "devbox" from primitive "instance"/"snapshot", uses a TTL with an
  explicit stop-or-pause action, and offers VSCode, Cursor and tmux as the way in.
- Shipyard has no TTL at all: it models ephemerality as "environment per PR, rebuild on push", with
  concurrency metered in "Drydocks".

## URLs fetched

- https://www.daytona.io/docs/sandboxes.md - v1 sandbox API, defaults, states
- https://daytona.com/docs/lifecycle - v2 states and CLI wait semantics
- https://daytona.com/docs - v2 docs site section labels
- https://daytona.com/docs/cli/sandboxes-and-resources.md - v2 create flags, defaults, errors
- https://www.daytona.io/docs/tools/cli - legacy daytona-v0 create flags
- https://raw.githubusercontent.com/daytonaio/daytona/b5a5d9e7/apps/dashboard/src/components/Sandbox/CreateSandboxSheet.tsx - create form labels and defaults
- .../b5a5d9e7/apps/dashboard/src/components/SandboxTable/columns.tsx - table column headers
- .../b5a5d9e7/apps/dashboard/src/components/SandboxTable/SandboxTableActions.tsx - row action labels
- .../b5a5d9e7/apps/dashboard/src/components/sandboxes/SandboxActionsSegmented.tsx - detail page actions
- .../b5a5d9e7/apps/dashboard/src/components/sandboxes/SandboxContentTabs.tsx - detail tab names
- .../b5a5d9e7/apps/dashboard/src/components/Sidebar.tsx - dashboard nav labels
- .../b5a5d9e7/apps/dashboard/src/components/CreateResourceButton.tsx - "Create" button label
- .../b5a5d9e7/apps/api/src/common/constants/error-messages.ts - quota and limit error text
- https://modal.com/docs/guide/sandboxes.md - Modal sandbox concepts
- https://modal.com/docs/guide/sandbox.md - App versus Sandbox relation
- https://modal.com/docs/guide/sandbox-lifecycle - states and termination reasons
- https://modal.com/docs/guide/apps.md - apps page and app stop
- https://modal.com/docs/reference/modal.Sandbox - create signature and defaults
- https://modal.com/docs/cli/latest.md - CLI command groups
- https://cloud.morph.so/docs/developers - concepts and docs sidebar
- https://cloud.morph.so/docs/devboxes - devbox doc pages
- https://cloud.morph.so/docs/devboxes/getting-started - devbox CLI and dashboard buttons
- https://cloud.morph.so/docs/devboxes/prototyping - preview URLs and auto-sleep
- https://cloud.morph.so/docs/documentation/instances/ttl - TTL fields and actions
- https://cloud.morph.so/docs/documentation/instances/basic-lifecycle - start, snapshot, stop
- https://docs.morphllm.com/cli - legacy morph compute CLI
- https://docs.stackgen.com/shipyard - Shipyard docs navigation
- https://docs.stackgen.com/shipyard/getting-started/quickstart - application creation flow
- https://docs.stackgen.com/shipyard/environments/deploy-an-environment - compose based creation
- https://docs.stackgen.com/shipyard/environments/cli - Shipyard CLI reference
- https://github.com/shipyard/shipyard-cli - CLI README, no snippet or stack wording
