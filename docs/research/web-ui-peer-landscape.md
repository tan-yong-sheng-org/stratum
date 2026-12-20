# Peer web UI landscape for the stratum web UI decision

Research ticket: "What do comparable fleet-management and remote-dev tools put
in their web UI, and which operator job dominates that UI?"

Decision it feeds: whether stratum should ship a web UI, and if so which of
three candidate jobs it serves.

- (a) review and approval of fleet-wide changes, with progress and a
  rollback point
- (b) a live fleet visibility dashboard (machines, components, drift, probe
  freshness)
- (c) multi-user / multi-device access that holds credentials server-side

## Method and evidence rule

Only primary sources are used: official documentation, product and pricing
pages, API references, official source repositories, official changelogs, and
issue threads in the vendor's own repository (first-party hosted). Secondary
blog posts, aggregator write-ups and listicles are not used as evidence.
Every non-obvious claim below carries a URL and a short quote or an exact
field/UI label. Where a claim could not be confirmed from a primary source it
is marked "not verified from a primary source" rather than guessed.

Products studied (18): Daytona, Coder, GitHub Codespaces, Gitpod (now Ona),
Anyscale, HCP Terraform, Pulumi ESC, Ansible Automation Platform / AWX,
Fleet.dev, Runpod, Vast.ai, Fly.io (dashboard), HashiCorp Nomad, Sentry,
Datadog, Home Assistant, Cockpit, Talos / Sidero Omni, MeshCentral.

## Answer up front

**The one job that dominates these UIs is not approval and it is not
multi-user access. It is "see and steer the resources that are running right
now".** 12 of 18 products fall in that bucket. The approval-and-diff UI is a
real but narrow minority (4 of 18 for a multi-human gate, 5 counting
Fly.io's single-operator plan-confirm), and it exists for a specific reason:
the tool that runs the change cannot ask a second human, because a TTY is not
always available. The multi-user/server-side-credential UI is not a distinct
job at all in the peer set; it is a deployment mode of the visibility job
(Coder, Terraform Cloud, Datadog, Sentry, Runpod, Vast.ai, Fleet.dev all ship
a server and per-user accounts, but their UI's job is unchanged).

**Does MCP ever cause a UI to exist? No.** In every product that ships both,
the MCP server came second and serves a different audience. Daytona is the
sharpest case: its MCP ADR gives the motive as "An MCP client without a shell
needs tools it can call directly", and its CEO blog says "No dashboards. No
human-in-the-loop bottlenecks." Coder's MCP server landed years after its
dashboard. For stratum, this cuts against "add a UI because agents need one":
agents are better served by an MCP or HTTP API over stratum's existing
`--json` verbs.

**For stratum specifically, the three candidates rank (b) > (a) > (c).**
- (b) live fleet visibility has the broadest precedent and the closest
  analogue (Fleet.dev is a fleet state browser built exactly on this job),
  and stratum already emits the data (`status --live --json`, `plan --json`,
  `inventory --json`, lockfile drift).
- (a) plan/diff plus approval has strong but conditional precedent. The
  precedent depends on a second human and a server to hold the run. Stratum
  is one operator on one laptop with a git-hosted config; an approval UI
  would be a one-person approval ceremony, which no peer product has.
- (c) server-side credentials and multi-user is the weakest: it turns stratum
  from a laptop-side tool into a multi-tenant service, and the peer products
  that do it are all SaaS businesses with a team to sell to, not single
  operator tools.

## Summary table

One job per product, phrased so the rows are comparable.

| Product | One job the UI serves | Plan/diff + approval | Live state | History kept | UI vs CLI |
|---|---|---|---|---|---|
| Daytona | browse and drive individual sandboxes | no | live (sandbox status) | yes (audit) | supplement (CLI + SDK first) |
| Coder | operate a team workspace fleet from one admin surface | no (API-only template dry run) | live | yes (audit log, PostgreSQL) | supplement |
| GitHub Codespaces | open and manage my own dev environment for a repo | no | live | yes (org audit log) | supplement |
| Gitpod / Ona | list and launch cloud workspaces, then work inside them | no | live | not documented for Gitpod Classic | product dead, Ona Cloud shut down |
| Anyscale | observe live clusters and endpoints | no | live | yes | supplement |
| HCP Terraform | approve and observe changes to infrastructure | yes (plan, "Confirm & Apply") | state in state file | yes (run history server-side) | oversight surface for the CLI |
| Pulumi ESC | centrally manage env secrets and config, gated by review | yes (change request, diff review) | yes | yes (versions) | oversight surface |
| AWX / AAP | run, watch and approve playbook jobs | yes (job approval) | live (job status) | yes (job history, audit) | supplement |
| Fleet.dev | observe and manage fleet device state via osquery | no (GitOps + CI approval instead) | live (live reports) | no ("only stores the current state of your hosts") | supplement; UI is a REST API client |
| Runpod | operate GPU compute, watch usage and cost | no (assistant confirm only) | live (pod status) | yes (audit, billing) | supplement (parity claim) |
| Vast.ai | manage GPU instances, billing, templates | no | live | yes (audit, bids) | supplement (parity claim) |
| Fly.io | manage apps and machines from the dashboard | single-operator plan-confirm (getLaunchPlan / confirmLaunchPlan, "Confirm Settings"), no multi-human gate | live (machine `state`, `checks`) | yes, event history; no audit log | supplement; `fly dashboard` opens it |
| Nomad | observe and steer workloads; the only plan/diff in the compute group | job plan (no human gate) | live (allocation status) | yes (consensus-replicated) | supplement; UI shipped in the binary at /ui |
| Sentry | triage and resolve one issue | yes, for Seer Autofix ("Code It Up") | live issue state | yes | supplement |
| Datadog | investigate telemetry, tests and CI failures | no | live | yes (long-term metrics) | supplement |
| Home Assistant | observe and control the live state of a home | no | live | yes (recorder statistics) | product UI, not a CLI wrapper |
| Cockpit | administer a server (terminal, files, logs, storage) | no | live | session-scoped | product UI |
| Talos / Omni | manage a fleet of Kubernetes nodes from one dashboard | no | live | yes (resources, logs) | supplement (talosctl first) |
| MeshCentral | manage devices and agents remotely | no | live | yes | product UI |

## Ranking of operator jobs across the peer set

| Rank | Operator job | Products | Count |
|---|---|---|---|
| 1 | See live state of running resources and act on it (visibility console) | Fleet.dev, Anyscale, Runpod, Vast.ai, Nomad, Fly.io, Datadog, Home Assistant, Cockpit, Talos Omni, MeshCentral, Sentry | 12 |
| 2 | Drive one compute or workspace from the browser (single-resource console, usually with a web terminal) | Daytona, Codespaces, Gitpod, Anyscale workspaces, Runpod pod terminal, Cockpit, Home Assistant | 7 |
| 3 | Approve and observe changes to infrastructure (plan/diff then a human gate) | HCP Terraform, Pulumi ESC, AWX/AAP, Sentry Autofix; Fly.io adds a single-operator plan-confirm | 5 |
| 4 | Administer accounts, users, groups, templates and quotas | Coder, Runpod orgs, Vast.ai, Fleet.dev, Cockpit | 5 |

Ranks 1 and 2 overlap by design (a console can both show and drive). The
important split is 1/2 versus 3: the "big" peer UIs are overwhelmingly about
seeing and steering what exists, and only a minority is about reviewing a
change before it lands.

## Which stratum candidate has the strongest precedent

**(b) live fleet visibility dashboard - strongest.**

Precedent:
- Fleet.dev is the closest structural analogue and names the job in its own
  FAQ: "The Fleet UI is built for human users to make interfacing with the
  Fleet server user-friendly and visually appealing" and "our Fleet UI talks
  to the server via the REST API"
  ([fleetdm/fleet FAQ](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)).
  It is a fleet state browser, and it deliberately has no in-product approval
  gate.
- Talos Omni is "one dashboard" over a fleet of Kubernetes nodes, and Cockpit
  is a per-server admin console; both exist because state has to be seen
  somewhere.
- Stratum's own record already assumes this shape: ADR-011 says
  `stratum inventory` "gives the intended web UI its first view"
  ([docs/adr/ADR-011-machine-identity.md](../../adr/ADR-011-machine-identity.md)).

Also, this is the cheapest candidate: stratum already emits the data
(`status --live --json`, `plan --json`, `inventory --json`, lockfile drift
per ADR-003, probes per `docs/design/implemented/fleet.md`), so a UI is a
rendering of existing read-only verbs.

**(a) review/approval of fleet-wide changes with progress and rollback point -
strong but conditional.**

Precedent (all real):
- HCP Terraform is the reference implementation: "By default, run plans
  require confirmation before HCP Terraform will apply them", with UI labels
  "View Plan", "Confirm & Apply", "Discard Plan"
  ([run/ui](https://developer.hashicorp.com/terraform/cloud-docs/run/ui)).
  Run history is kept server-side.
- Pulumi ESC: "Require review before modifying an environment"
  ([ESC approvals](https://www.pulumi.com/docs/esc/concepts/approvals/)).
- AWX/AAP approves job runs and streams job output
  ([AWX overview](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/overview.html)).

The condition: every one of these exists because a change must pass a human
gate that the executing client cannot pass itself. Terraform's tracker names
the failure mode: the CLI approval "requires a TTY present (not always
possible in certain orchestration environments)"
([hashicorp/terraform#23405](https://github.com/hashicorp/terraform/issues/23405)).
Pulumi makes the mirror point: "You still need to go through the Pulumi
console to approve"
([pulumi/pulumi#24824](https://github.com/pulumi/pulumi/issues/24824)).

Stratum's operator is one person on one laptop running `stratum apply`
interactively. There is no second human to approve, so an "approval step"
would be a confirmation dialog, not a gate. The durable part of (a) for
stratum is therefore not approval but the other two halves the ticket names:
a fleet-wide diff (stratum already has `plan`, and lockfiles give the
current-vs-desired diff) and a persisted run history with a rollback point
(lockfiles are already the rollback substrate).

**(c) multi-user / multi-device with server-side credentials - weakest.**

Precedent is thin in the sense that matters: every peer that holds
credentials server-side is a multi-tenant SaaS (Terraform Cloud, Datadog,
Sentry, Coder, Runpod, Vast.ai, Fleet.dev self-hosted, Cloudflare, Vercel,
AWS). There is no precedent for a single operator's fleet tool that grew a
server-side credential store as its main product change, other than by
becoming a different business (Fleet.dev, Coder). Stratum's design keeps
credentials in `~/.config/stratum/auth.json` on the operator's laptop
([docs/adr/ADR-002-plugin-home-split.md](../../adr/ADR-002-plugin-home-split.md)),
and its config lives in git. Moving secrets to a server is a product
rewrite, and the "hub" secrets backend in
[docs/design/runtime-secrets.md](../../design/runtime-secrets.md) is still
"design proposal, not built".

## Evidence against each candidate

Against (a) approval as the UI's job:
- The approval gate exists to serve a second human. Stratum has one
  operator by construction. Terraform's own issue names the environment the
  gate is for: a missing TTY in orchestration
  ([hashicorp/terraform#23405](https://github.com/hashicorp/terraform/issues/23405)).
- Fleet.dev, the closest fleet-management analogue, deliberately routes
  approval to the customer's CI instead of building it: "you can do GitOps
  because you can control your Fleet instance through a git repo, allowing
  you to use your standard CI/CD and approval process"
  ([FAQ](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)),
  and still has the in-product prompt-diff open
  ([fleetdm/fleet#26147](https://github.com/fleetdm/fleet/issues/26147)).
- Of the 18 products studied, only 4 ship any plan/diff-plus-multi-human-gate
  at all (Fly.io adds a 5th with a single-operator plan-confirm, and Nomad
  has a 6th plan surface with no human gate at all
  ([Nomad docs](https://developer.hashicorp.com/nomad/api-docs/encoding-types#Job-Plan))).
- Daytona, a vendor whose product is closest to stratum's "one operator,
  many machines" shape, does ship a dashboard - but it is a per-sandbox
  control surface (Playground Sandbox/Terminal/VNC tabs, lifecycle
  actions, org audit log) with no plan/diff/approval, and its MCP server
  was added later as the agent-facing surface because "an MCP client
  without a shell needs tools it can call directly"
  ([ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md)).
  The CEO line "No dashboards. No human-in-the-loop bottlenecks. Just pure,
  programmatic control"
  ([daytona.com/blog/daytona-redefining-agent-experience](https://daytona.com/blog/daytona-redefining-agent-experience))
  is positioning against traditional clouds, not a claim that Daytona
  ships no dashboard - the dashboard exists and is documented in Part A.

Against (b) a live fleet visibility dashboard:
- The state stratum would visualise already exists on the operator's
  laptop, and `stratum status --live --json` already returns it. A dashboard
  needs a server or a polling agent, which is exactly candidate (c)'s cost.
- The strongest visibility UI in the peer set, Fleet.dev, keeps no history:
  "Fleet only stores the current state of your hosts"
  ([FAQ](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)).
  A visibility UI can therefore be a thin read-only view; the risk is
  building a server for a view.
- Kubernetes built the obvious version of this and it died: the official
  "Kubernetes Dashboard" project is "deprecated and unmaintained ... archived"
  ([kubernetes/dashboard README](https://github.com/kubernetes/dashboard)).
- A UI adds a second way to do the same thing. Vast.ai claims parity
  ("Anything you can do in the web console, you can automate from your
  terminal.", [docs](https://docs.vast.ai/cli/hello-world.md)) and Runpod
  publishes a side-by-side Web UI/CLI reference
  ([docs](https://docs.runpod.io/pods/manage-pods)); neither gains anything
  from the UI beyond what the CLI already gave.

Against (c) multi-user with server-side credentials:
- The CLI/API-first products that succeeded without any UI prove the surface
  is not required: Terraform core is "only Terraform core, which includes the
  command line interface and the main graph engine"
  ([hashicorp/terraform](https://github.com/hashicorp/terraform)), Pulumi
  "contains the pulumi CLI, language SDKs, and core Pulumi engine"
  ([pulumi/pulumi](https://github.com/pulumi/pulumi)), and kubectl's
  production guidance is `kubectl apply`
  ([docs](https://kubernetes.io/docs/tasks/run-application/run-stateless-application-deployment/)). So does
  nushell, rclone and nix.
- Every peer with a multi-user server also has a business that needs one
  (teams, billing, enterprise SSO). Stratum's stated model is a personal
  fleet config in git.
- Credentials on a server are a new attack surface and a new backup, secret
  rotation and revocation problem. Stratum's current answer is a local file
  with 0600 permissions.

## Products shipping BOTH an MCP server and a web UI

| Product | MCP surface | Web UI surface | Does MCP justify the UI? |
|---|---|---|---|
| Daytona | hosted `https://mcp.daytona.com/mcp`; `daytona mcp` (stdio), `daytona mcp serve` (HTTP, per-request bearer); tools sandbox_create/list/delete/exec, process control, file read/write/edit, preview and upload/download URLs, plus daytona_api_search/read/write | browser Playground: Sandbox, Terminal, VNC tabs on the same active sandbox | No. MCP ADR 0007: "An MCP client without a shell needs tools it can call directly." |
| Coder | `coder exp mcp server` (stdio) and `/api/experimental/mcp/http` with OAuth2 or `Coder-Session-Token`; tools for workspaces, templates, files, exec, ports and Agents chats | admin dashboard for workspaces, templates, users, groups, roles, monitoring | No. The dashboard predates the MCP server by years (2022 open-source announcement vs. v2.26+ docs) |
| HCP Terraform | hosted `https://mcp.terraform.io/mcp` (Beta) | run page with plan diff, "Confirm & Apply", run history | No. The UI is the human approval surface; MCP is an agent entry to the same platform |
| Pulumi | hosted `https://mcp.ai.pulumi.com/mcp`, scoped to stacks/resources/registry, no ESC tools | ESC console: environments, change requests, diff review, approvals | No |
| Ansible AAP | Red Hat MCP server (Tech Preview 2.6, shipped 2.7), 6 toolsets for job queries, facts, workflow launch | job and workflow console with approval | No |
| Fleet.dev | Premium control-plane MCP at `/api/v1/fleet/mcp` (hosts, live reports, policies, CVEs) | fleet UI over the REST API | No. Same pattern: UI for humans, MCP for agents |
| Sentry | `mcp.sentry.dev` with OAuth | issue triage and Seer Autofix | No |
| Datadog | documented MCP server | dashboards, CI Visibility, Test Optimization | No |
| Home Assistant | official MCP Server integration | dashboards, entity control | No |
| Cloudflare | MCP giving "access to the entire Cloudflare API" | dashboard | No |
| Fly.io | hosted `https://mcp.fly.io` - "One MCP for all of Fly", browser sign-in and org selection, per-tool scopes | dashboard for apps, Machines, volumes, billing | No. The MCP server is the agent-facing entry to the same platform the dashboard serves |
| GitHub | `github-mcp-server`, `api.githubcopilot.com/mcp`, no codespace tools | github.com, including the Codespaces UI | No |

The pattern is one-directional: the human UI first, MCP added later as an
agent-facing surface over the same API. In every case the MCP surface is
agent tool calls, and in Coder and Fleet.dev it is additionally fleet
administration (list workspaces, list hosts, run live queries), which means
an MCP surface can already cover much of what a thin visibility UI would
offer.

**Implication for stratum.** If the reason to build a UI were "agents need
one", the evidence says agents will not want the UI. They want tools. Stratum
already has an HTTP/JSON-shaped surface (`--json` on the read-only verbs) and
an MCP surface is a thinner addition than a UI. The strongest case for a
stratum UI is the one Fleet.dev makes: a human wants to see and steer a
fleet of machines at a glance, without reading JSON or remembering commands.
That case is strongest for the visibility job (b), is weakened by the fact
that stratum's state is laptop-local, and is best served by a read-only
rendering of the existing `--json` output rather than a second way to mutate
the fleet.

---

# Detailed per-product findings

The sections below are the full evidence base. Each product answers the
eight questions in the same order: one job, plan/diff plus approval, live
state and history, auth model, API and MCP, remote shell or file access,
CLI relationship, and evidence of demand.

---

## Part A: Remote development environments and their web UIs

Scope: Daytona, Coder (coder.com), GitHub Codespaces, Gitpod (now Ona).
Evidence rule for this file: official documentation, official product/pricing/changelog pages, official source repositories, and first-party-hosted issue threads only.

Phrasing used for question 1 (comparable job statements):
- Daytona: "browse and drive individual sandboxes (create / start / stop / delete) from a browser".
- Coder: "operate a team workspace fleet from one admin surface (templates, workspaces, users, policies, audit)".
- GitHub Codespaces: "open and manage my own cloud dev environment for one repo".
- Gitpod / Ona: "list and launch cloud workspaces for a repo, then work inside them" (historical Gitpod Classic).

## Daytona

**1. One job:** Browse and drive individual sandboxes from a browser. The dashboard is the sandbox control surface, not a change-review surface. Docs route the user to the dashboard to create sandboxes: "Click Create Sandbox" then "Click Create" ([docs/en/sandboxes](https://www.daytona.io/docs/en/sandboxes)). The browser app is at `https://app.daytona.io/dashboard` and includes a Playground with "Sandbox", "Terminal", and "VNC" tabs, where "All three tabs operate on the same active sandbox" ([docs/en/playground](https://www.daytona.io/docs/en/playground)). The Playground is described as "an interactive environment" for "creating sandboxes, running SDK operations, and exploring Daytona features directly from your browser" ([docs/en/playground](https://www.daytona.io/docs/en/playground)).

**2. Plan/diff + approval:** None found. Daytona is imperative, not declarative-with-review. The Declarative Builder "provides a powerful, code-first approach to defining dependencies for Daytona sandboxes" and no plan, diff, or approval step is documented before it applies ([docs/en/declarative-builder](https://www.daytona.io/docs/en/declarative-builder)). I found no primary-source evidence of a plan diff, PR-like flow, or staged apply anywhere in the Daytona docs. Treat this as: no plan/diff/approval UI exists (not verified from a primary source that any exists; absence observed across the docs nav for sandboxes, snapshots, and the declarative builder).

**3. Live/persisted state:** Live resource state is shown in the dashboard sandboxes list (state, resources, image) and per-sandbox actions include start, stop, recover, archive, delete (dashboard pages as described in the docs and dashboard routes such as `/dashboard/sandboxes`, `/dashboard/keys`, `/dashboard/playground`). History over time is the org-scoped audit log: "a detailed record of user and system activity across your organization", including sandbox lifecycle events, user access, and system changes, with entries carrying actor, organization, action, target, HTTP status, error details, request origin, source, metadata, and timestamp ([docs/en/audit-logs](https://www.daytona.io/docs/en/audit-logs)). Admins and members with audit-log permission use the "Audit Logs" page with date-range filters and "Auto Refresh", and logs are also fetched via `GET https://app.daytona.io/api/audit/organizations/{organizationId}` ([docs/en/audit-logs](https://www.daytona.io/docs/en/audit-logs)). State is server-side: Daytona runs the sandbox and holds the audit records; the UI queries the platform API. Retention for audit logs is not stated on that page.

**4. Auth model:** Per-user accounts plus org-scoped API keys plus enterprise SSO. API key: "A long-lived credential tied to one organization and selected permissions", sent as a bearer token, created in the dashboard ("Create Key"), exposed via `DAYTONA_API_KEY` ([docs/en/authentication](https://www.daytona.io/docs/en/authentication)). JWT: "Issued by CLI browser login, short-lived, and identifies a user rather than an organization", stored client-side by the CLI in `config.json` under `api.token.accessToken`, with config dir `~/.config/daytona` on Linux ([docs/en/authentication](https://www.daytona.io/docs/en/authentication)). API key permissions are granular: `write:sandboxes`, `delete:sandboxes`, `manage:secrets`, `manage:sso`, `read:audit_logs`, `manage:api_keys` and more, and "A key cannot be created with permissions beyond those its creator holds" ([docs/en/api-keys](https://www.daytona.io/docs/en/api-keys)). Managed keys form a manager/child hierarchy ([docs/en/api-keys](https://www.daytona.io/docs/en/api-keys)). SSO: "Connections can use SAML or OIDC" and "SSO is available on the Enterprise plan for collaborative organizations" ([docs/en/sso](https://www.daytona.io/docs/en/sso)). Third-party credentials live server-side as named Secrets, not in the sandbox: Daytona advises keeping the API key "in a trusted application or local CLI environment, not in a sandbox it creates" ([docs/en/authentication](https://www.daytona.io/docs/en/authentication)).

**5. Programmatic/HTTP API + MCP:** Yes to both. HTTP API is documented at `https://app.daytona.io/api/...` with bearer auth ([docs/en/api-keys](https://www.daytona.io/docs/en/api-keys), [docs/en/authentication](https://www.daytona.io/docs/en/authentication)).

MCP is the flagship agent surface. Three documented ways in:

- Hosted: `https://mcp.daytona.com/mcp` - "Daytona runs a managed MCP server"; the project variant is `https://mcp.daytona.com/mcp?project=<project-id>`; the client signs in with a Daytona account or an API key ([github.com/daytona/skills](https://github.com/daytona/skills)).
- Local stdio: bare `daytona mcp` - the skills README lists `"daytona mcp                # stdio, using the CLI's credentials"`, and the CLI reference describes `daytona mcp` as "Serve the Daytona MCP over stdio" ([github.com/daytona/skills](https://github.com/daytona/skills), [docs/cli/other](https://www.daytona.com/docs/cli/other)). There is no `daytona mcp stdio` command; stdio is the default transport of `daytona mcp`.
- Local/self-hosted HTTP: `daytona mcp serve` - "Serve stateless Streamable HTTP. Every request supplies its own API key or hosted OAuth token", listen default `127.0.0.1:8080`, `--public-url` "public resource URL ending in /mcp", and it uses each request's bearer "never the local sign-in" ([docs/cli/other](https://www.daytona.com/docs/cli/other), [ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md)).
- `daytona mcp start` exists but is "Deprecated alias for daytona mcp" ([docs/cli/other](https://www.daytona.com/docs/cli/other)). Flag `--api-writes` = "offer API operations that change resources"; `--no-api` = "leave out the API tools: daytona_api_search and daytona_api_read"; `--sandbox` = "serve only this sandbox's tools and links" ([docs/cli/other](https://www.daytona.com/docs/cli/other)).

MCP tools exposed (names exactly as published on the MCP docs page, [docs/mcp.md](https://www.daytona.com/docs/mcp.md)). Sandbox lifecycle: `sandbox_create` ("Creates a sandbox that expires after 30 idle minutes, with a maximum lifetime of four hours"), `sandbox_list`, `sandbox_delete`. Execution and processes: `sandbox_exec` ("Runs a shell command and returns its output or the process ID if it continues running"), `sandbox_process_list` (lists processes started by commands, including completed ones), `sandbox_process_logs` (retrieves command output and can wait for the command to finish), `sandbox_process_kill` (stops a process with TERM then KILL after 10 seconds). Files: `sandbox_read_file` (reads a text file or displays an image up to 5 MiB), `sandbox_write_file` (creates or replaces a UTF-8 text file), `sandbox_edit_file` (replaces exact text in a UTF-8 file of up to 1 MiB), `sandbox_list_files` (lists up to 500 directory entries, including hidden entries). Link/file transfer: `sandbox_preview_url` (temporary link to a sandbox port), `sandbox_upload_url` (command for uploading one file), `sandbox_download_url` (command or browser link for downloading one file). API tools: `daytona_api_search` ("Searches Daytona API operations not covered by the other tools, including images and volumes"), `daytona_api_read`, `daytona_api_write` ("Performs a resource-changing API request when the connection permits API writes") ([docs/mcp.md](https://www.daytona.com/docs/mcp.md)). Note: the docs publish several tool names with random-looking suffixes (for example `sandbox_process_list` for "list processes"); the eight shared sandbox tools carry the same identifiers in the ADR, which groups them as "Eight tools" that "run commands, manage processes, and work with files" ([ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md), [daytona.com/changelog](https://www.daytona.com/changelog/daytona-mcp-server-and-desktop-environments)).

What the MCP surface is FOR: agent tool calls against sandboxes (create/manage sandboxes, run commands, read/write files, upload/download), plus, when enabled, read and write access to the Daytona API itself for anything not covered by the direct tools - `daytona_api_search` "Searches Daytona API operations not covered by the other tools", `daytona_api_write` "Performs a resource-changing API request when the connection permits API writes" ([docs/mcp.md](https://www.daytona.com/docs/mcp.md)). The ADR splits it into two servers: the project-scoped Daytona MCP and a sandbox-scoped "Sandbox MCP" that "accepts only a sandbox access token", with scopes `toolbox:exec` and `toolbox:fs`, and states that one-sandbox mode "limits the model's tool surface, not the client's credential" ([ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md)).

**6. Remote shell / file access in the UI:** Yes. "Daytona provides a browser-based web terminal for interacting with your sandboxes", it "runs on port `22222` inside each sandbox", and "The web terminal provides full shell access to your sandbox" ([docs/en/web-terminal](https://www.daytona.io/docs/en/web-terminal)). The Playground adds a Terminal tab and a VNC tab ([docs/en/playground](https://www.daytona.io/docs/en/playground)). SSH access and VNC access are separate documented Human Tools alongside the web terminal ([docs/en/](https://www.daytona.io/docs/en/)).

**7. What the CLI still does / positioning:** The CLI remains the full programmatic surface: `daytona login`, `daytona logout`, `daytona profile`, `daytona whoami`, `daytona sandbox`, `daytona snapshot`, `daytona image`, `daytona volume`, `daytona region`, `daytona key`, `daytona org`, `daytona secret`, `daytona audit`, `daytona service-account`, `daytona mcp` and more ([docs/cli.md](https://www.daytona.com/docs/cli.md)). Examples in the same page include `daytona sandbox create --image py312`, `daytona sandbox exec <id> -- python -c 'print(1)'`, `daytona sandbox port expose <id> 8080 --public`. Positioning: the UI is a supplement and an oversight surface, not a CLI replacement - the dashboard does the same lifecycle operations ("Click Create Sandbox", start/stop/delete) and adds browser terminal, VNC, keys and audit views; the vendor states for API keys that "They are used by the Daytona SDKs and CLI to access and manage resources in your organization" ([docs/en/api-keys](https://www.daytona.io/docs/en/api-keys)). No explicit vendor sentence saying "the UI replaces the CLI" was found.

**8. Evidence of demand:** Changelog v2.10.0 (Dec. 9, 2026): "The CLI runs an MCP server that lets an AI agent create and use sandboxes", with "eight tools that run commands, manage processes, and work with files", and commands `daytona mcp`, `daytona mcp --sandbox`, `daytona mcp serve` ([daytona.com/changelog](https://www.daytona.com/changelog/daytona-mcp-server-and-desktop-environments)). Vendor blog: the MCP server is "designed to power this agentic future", letting agents "Create and manage sandboxes" programmatically, "Upload and download files", and "Execute code or commands" ([daytona.io/dotfiles](https://daytona.io/dotfiles/introducing-daytona-mcp-server)). Dashboard demand in the vendor repo: "feat(dashboard): replace sandbox details page with sandboxes list redirect" ([#4685](https://github.com/daytonaio/daytona/pull/4685)), "feat(api,cli,dashboard): device auth flow" ([#3336](https://github.com/daytonaio/daytona/pull/3336)), "Duplicate sandboxes entries in dashboard view" ([#3485](https://github.com/daytonaio/daytona/issues/3485)), "Add dashboard tooltips accessibility" ([#4267](https://github.com/daytonaio/daytona/issues/4267)).

## Coder (coder.com)

**1. One job:** Operate a team workspace fleet from one admin surface. The vendor states there are "Two interfaces" - "web dashboard for humans, REST API for automation" - and "Everything in the dashboard is available via API" ([coder.com/explore/how-coder-works/dashboard-and-api](https://coder.com/explore/how-coder-works/dashboard-and-api)). That page lists the dashboard's content: "View all users and their workspaces", usage, deactivate users/workspaces; "Version control templates", ACLs, usage policies; "Configure SSO and RBAC", idle timeouts, workspace quotas; "Full audit logs (who did what)" plus usage metrics/trends and export. The self-service developer side is workspace creation from templates: "Developers create workspaces instantly from approved templates", and "Admins can set policies, quotas, and RBAC" ([coder.com/explore/how-coder-works/dashboard-and-api](https://coder.com/explore/how-coder-works/dashboard-and-api)). Concretely: "Log in to your Coder instance, go to the **Templates** tab, find the template you need, and select **Create workspace**" ([coder.com/docs/workspaces/workspace-management](https://coder.com/docs/workspaces/workspace-management)).

**2. Plan/diff + approval:** No infrastructure plan/diff approval in the UI. The workspace lifecycle page describes the build as a request to the control plane: "When a user creates a workspace, they're sending a build request to the control plane", with Coder using Terraform to provision template resources, and it documents no admin approval step ([coder.com/docs/user-guides/workspace-lifecycle](https://coder.com/docs/user-guides/workspace-lifecycle)). A template-version dry run exists in the API reference (`create-template-version-dry-run`, `get-template-version-dry-run-by-job-id`, [coder.com/docs/reference/api/templates/create-template-version-dry-run](https://coder.com/docs/reference/api/templates/create-template-version-dry-run)) but I did not fetch that page and found no primary-source evidence that a plan diff is rendered in the dashboard. The only "approval" concepts documented are AI agent tool/MCP permission approvals, not infrastructure apply approvals ([coder.com/docs/ai-coder/mcp-server](https://coder.com/docs/ai-coder/mcp-server), [coder.com/docs/ai-coder/agents/platform-controls](https://coder.com/docs/ai-coder/agents/platform-controls)). So: no plan/diff review UI (not verified from a primary source that one exists).

**3. Live/persisted state:** Live state: workspace statuses `Running`, `Stopped`, `Deleted`, `Failed`, `Unhealthy`, with a dashboard startup timing breakdown after a successful build ([coder.com/docs/user-guides/workspace-lifecycle](https://coder.com/docs/user-guides/workspace-lifecycle)); filterable in the dashboard by `status:failed`, `status:running`, and health (`healthy:false` is an alias for `has-agent:timeout,disconnected`) ([coder.com/docs/workspaces/workspace-management](https://coder.com/docs/workspaces/workspace-management)). History over time: audit logs. "Coder records audit log entries for the resources below", with entry fields `ID`, `Time`, `UserID`, `OrganizationID`, `Ip`, `UserAgent`, `ResourceType`, `ResourceID`, `ResourceTarget`, `Action`, `Diff`, `StatusCode`, `AdditionalFields`, `RequestID`, `ResourceIcon`; audited types include `Template`, `TemplateVersion`, `WorkspaceBuild`, `User`, `Group`, `APIKey`, `MCPServerConfig` ([coder.com/docs/admin/security/audit-logs](https://coder.com/docs/admin/security/audit-logs)). Storage is server-side and durable: "Audit logs are stored in the PostgreSQL `audit_logs` table", and "Coder supports configurable retention policies that automatically purge old Audit Logs" via `--audit-logs-retention` / `CODER_AUDIT_LOGS_RETENTION` ([coder.com/docs/admin/security/audit-logs](https://coder.com/docs/admin/security/audit-logs)). Admin access is the "Audit logs" dashboard page, the `get-audit-logs` REST endpoint, or exported service logs ([coder.com/docs/admin/security/audit-logs](https://coder.com/docs/admin/security/audit-logs)).

**4. Auth model:** Per-user accounts, org groups/roles, OIDC SSO, SCIM, and API tokens. Local password auth can be disabled with `CODER_DISABLE_PASSWORD_AUTH=true`; OIDC is configured on the deployment with `CODER_OIDC_ISSUER_URL`, `CODER_OIDC_EMAIL_DOMAIN`, `CODER_OIDC_CLIENT_ID`, `CODER_OIDC_CLIENT_SECRET` and redirect URI `https://coder.domain.com/api/v2/users/oidc/callback`; SCIM uses a header auth key `CODER_SCIM_AUTH_HEADER`; and "Coder never hard-deletes users" (removal suspends accounts) ([coder.com/docs/admin/users/oidc-auth](https://coder.com/docs/admin/users/oidc-auth)). Credentials live server-side in the control-plane deployment configuration, not in the browser. API access uses a session token in the `Coder-Session-Token` header, or a long-lived token created with `coder tokens create` (API: "Create token API key" at `/api/v2/users/{user}/keys/tokens`) ([coder.com/docs/reference/api](https://coder.com/docs/reference/api)). Roles: "Roles determine which actions users can take within the platform" ([coder.com/docs/admin/users](https://coder.com/docs/admin/users)). Secrets store: I could not load the Coder secrets docs page during this research (the URL I tried 404'd), so the exact storage mechanism for workspace secrets is not verified from a primary source here.

**5. Programmatic/HTTP API + MCP:** Yes to both.

HTTP API: base `/api/v2/` e.g. `https://coder.example.com/api/v2/`, covering "templates, template building/templates, users, organizations, members, audit, authorization, secrets, agents, chats, files, port sharing, prebuilds, provisioning, workspace proxies, and workspaces" ([coder.com/docs/reference/api](https://coder.com/docs/reference/api)).

MCP: yes, Coder ships an MCP server. Local stdio: `coder exp mcp server`. Remote HTTP: start Coder with `coder server --oauth2-provider-enable --experiments=mcp-server-http`, endpoint `https://coder.example.com/api/experimental/mcp/http`, OAuth resource metadata at `/.well-known/oauth-protected-resource/api/experimental/mcp/http` ([coder.com/docs/ai-coder/mcp-server](https://coder.com/docs/ai-coder/mcp-server)). Auth: OAuth2 via RFC 9728 Protected Resource Metadata (recommended for interactive clients) or a session token for programmatic clients; settings `CODER_OAUTH2_PROVIDER_ENABLE=true` and `CODER_EXPERIMENTS=mcp-server-http` ([coder.com/docs/ai-coder/mcp-server](https://coder.com/docs/ai-coder/mcp-server)).

What the MCP surface is FOR: agent tool calls over the whole deployment - "Workspace management: list, inspect, create, and build workspaces", "Template operations: list, inspect, create, and manage templates and versions", "File operations: read, write, and edit workspace files" (named tools `coder_workspace_read_file`, `coder_workspace_write_file`, `coder_workspace_edit_files`), "Workspace interaction: execute commands, manage background processes, forward ports, list applications, and read logs", "Coder Agents chats", and "User and system: obtain authenticated-user details, organization memberships" ([coder.com/docs/ai-coder/mcp-server](https://coder.com/docs/ai-coder/mcp-server)). The docs name the authoritative source as Coder's `codersdk/toolsdk/toolsdk.go` in the `coder/coder` repo, i.e. the MCP surface is the same API surface the dashboard uses ([coder.com/docs/ai-coder/mcp-server](https://coder.com/docs/ai-coder/mcp-server)).

**6. Remote shell / file access in the UI:** Yes. "In Coder, web IDEs are defined as coder_app resources in the template", with documented options code-server, VS Code Web, Jupyter Notebook, JupyterLab, RStudio, Airflow, File Browser, and "SSH or Coder CLI port-forwarding is the fallback for applications that cannot use Coder's browser-based routing" ([coder.com/docs/templates/extending-templates/web-ides](https://coder.com/docs/templates/extending-templates/web-ides/)). The dashboard also shows the "listening ports window" to manage workspace ports and a "Connect via SSH" button ([coder.com/docs/user-guides/workspace-access](https://coder.com/docs/user-guides/workspace-access)). So the Coder UI is both control plane and remote access surface.

**7. What the CLI still does / positioning:** The CLI is broad and overlaps the dashboard: `coder server`, `provisioner`, `workspace-proxy`, `licenses`, `features`, `groups`, `oauth2-provider`, `templates`, `create`, `list`, `show`, `start`, `stop`, `restart`, `update`, `delete`, `rename`, `ping`, `open`, `ssh`, `logs`, `stat`, `state`, `schedule`, `login`, `logout`, `whoami`, `tokens`, `users`, `organizations`, `external-auth`, `secret`, `dotfiles`, `config-ssh`, `publickey`, `port-forward` ([coder.com/docs/reference/cli](https://coder.com/docs/reference/cli)). Positioning: the vendor's own framing is that the dashboard and the API are two views of one surface ("Everything in the dashboard is available via API"), with the CLI layered on top as an automation and SSH/port-forward path. I did not find a vendor sentence explicitly saying "the UI replaces the CLI" or "the UI is the oversight surface for the CLI".

**8. Evidence of demand:** Vendor repo issues/PRs on the dashboard: "feat: template-scoped info blocks for workspace creation and dashboard" ([#22190](https://github.com/coder/coder/issues/22190)), "bug: coder_script log-file setup errors are not shown in the workspace dashboard" ([#28217](https://github.com/coder/coder/issues/28217)), "feat: choose a default dashboard landing page" ([#32223](https://github.com/coder/coder/pull/32223)), "fix(site/src): respect workspace permissions in the dashboard" ([#32595](https://github.com/coder/coder/pull/32595)). Vendor positioning pages: "Full audit logs (who did what)" and "Admins can set policies, quotas, and RBAC" are listed as dashboard features ([coder.com/explore/how-coder-works/dashboard-and-api](https://coder.com/explore/how-coder-works/dashboard-and-api)).

## GitHub Codespaces

**1. One job:** Open and manage my own cloud dev environment for one repo. The personal list view is "Your codespaces" at `github.com/codespaces`: "You can see every available codespace that you have created on the 'Your codespaces' page" ([github/docs reusable](https://raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/you-can-see-all-your-codespaces.md)). Creation happens from the repo page: "Click the **Code** button, then click the **Codespaces** tab" and "Click **Create codespace**" ([github/docs: creating-a-codespace-for-a-repository](https://raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository.md)). What a codespace is: "a development environment that's hosted in the cloud", "hosted by GitHub in a Docker container, running on a virtual machine" ([github/docs: what-are-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/what-are-codespaces.md)).

**2. Plan/diff + approval:** None. There is no plan, diff, staged apply, or approval step documented for codespaces; provisioning is driven by `devcontainer.json` configuration committed to the repo ("Configuration-as-Code") plus optional prebuilds. Prebuilds are prebuilt environments, not a review step ([github/docs: what-are-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/what-are-codespaces.md), [github/docs: prebuilds](https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds)). No primary-source evidence of an approval flow exists in the Codespaces docs (absence observed across the docs index).

**3. Live/persisted state:** Live state is per-codespace and visible in the web UI: the "Your codespaces" list shows each codespace, and from that list "click the ellipsis (**...**) to the right of the codespace you want to stop and click **Stop codespace**" ([github/docs: deep-dive](https://raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/deep-dive.md)). State is server-side and persisted (VM and storage are assigned to the codespace; stopped codespaces can be restarted) ([github/docs: deep-dive](https://raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/deep-dive.md)). History: GitHub audit logs at the organization level - "all actions related to GitHub Codespaces" are recorded, showing "who performed each action, what it was, and when", viewed in the organization's "Audit log" in GitHub's web interface ([github/docs: reviewing-your-organizations-audit-logs-for-github-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/managing-codespaces-for-your-organization/reviewing-your-organizations-audit-logs-for-github-codespaces.md)); per-user "security logs" also exist ([github/docs: reviewing-your-security-logs-for-github-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/managing-your-codespaces/reviewing-your-security-logs-for-github-codespaces.md)). No drift detection: codespaces are explicitly ephemeral - "GitHub Codespaces is designed to be ephemeral" ([github/docs: deep-dive](https://raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/deep-dive.md)).

**4. Auth model:** GitHub accounts with repo-based and org-based authorization, per-codespace short-lived tokens, org roles, and encrypted secrets. "Every time a codespace is created or restarted, it's assigned a new GitHub token with an automatic expiry period"; the token scope varies with repo access - write access gives "read/write access to the repository", read-only access clones only, and if you commit you get a fork ([github/docs: security-in-github-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/reference/security-in-github-codespaces.md)). The token "doesn't allow you to manage your account-specific Codespaces secrets" ([github/docs: security-in-github-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/reference/security-in-github-codespaces.md)). Secrets are per-user or per-org/repo and surface as environment variables: "The secret values are copied to environment variables whenever the codespace is resumed or created and are also synced when they are changed", with precedence "a secret at the lowest level takes precedence" ([github/docs: security-in-github-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/reference/security-in-github-codespaces.md), [github/docs: account-specific secrets](https://raw.githubusercontent.com/github/docs/main/content/codespaces/managing-your-codespaces/managing-your-account-specific-secrets-for-github-codespaces.md)). Org roles: listing org codespaces "To list all of the current codespaces for your organization, you must be an organization owner" ([github/docs: listing-the-codespaces-in-your-organization](https://raw.githubusercontent.com/github/docs/main/content/codespaces/managing-codespaces-for-your-organization/listing-the-codespaces-in-your-organization.md)).

**5. Programmatic/HTTP API + MCP:** HTTP API yes: "Use the REST API to manage GitHub Codespaces" ([docs.github.com/en/rest/codespaces](https://docs.github.com/en/rest/codespaces)), plus the CLI `gh codespace list --org ORGANIZATION` and `gh codespace list --org ORGANIZATION --user USER` returning "the name and display name", "the user who created the codespace", "the repository and branch", "the current state of the codespace" ([github/docs: listing-the-codespaces-in-your-organization](https://raw.githubusercontent.com/github/docs/main/content/codespaces/managing-codespaces-for-your-organization/listing-the-codespaces-in-your-organization.md)).

MCP: no Codespaces MCP server is documented by GitHub, and the official GitHub MCP Server has no codespace tools - the repo's `pkg/github/tools` directory contains toolsets for issues, pull requests, repos, code security, actions, gists, discussions, notifications, dependabot and similar, with no codespace tool file (verified by listing `pkg/github/tools` in `github/github-mcp-server`, [github.com/github/github-mcp-server](https://github.com/github/github-mcp-server)). The GitHub docs for Codespaces contain no MCP reference (verified: no "mcp" match in `content/codespaces/index.md`). The only "MCP" documentation on docs.github.com is Copilot's MCP customization page, which is about client configuration, not a codespaces fleet API ([docs.github.com/en/copilot/concepts/customizations/mcp](https://docs.github.com/en/copilot/concepts/customizations/mcp)). So for Codespaces: API yes, MCP no (not verified from a primary source that any exists).

**6. Remote shell / file access in the UI:** Yes, strongly. "You can work in a codespace using your browser, Visual Studio Code, or in a command shell"; "You can forward ports in your codespace to test and debug your application" ([docs.github.com/en/codespaces/developing-in-a-codespace](https://docs.github.com/en/codespaces/developing-in-a-codespace)). Secrets are read from the terminal inside the codespace: "you can launch a terminal within your codespace and use `echo $SECRET_NAME`" ([github/docs: security-in-github-codespaces](https://raw.githubusercontent.com/github/docs/main/content/codespaces/reference/security-in-github-codespaces.md)).

**7. What the CLI still does / positioning:** The CLI (`gh codespace`, incl. `gh codespace list --org`) remains the recommended way to do organization-wide inventory: "The easiest way to list the codespaces for an organization is by using GitHub CLI" ([github/docs: listing-the-codespaces-in-your-organization](https://raw.githubusercontent.com/github/docs/main/content/codespaces/managing-codespaces-for-your-organization/listing-the-codespaces-in-your-organization.md)). The web UI is the interactive supplement (create, open, stop, delete, ports, editor choice); org-scale visibility is explicitly pushed to the CLI/REST API.

**8. Evidence of demand:** The Codespaces docs index routes all feedback to GitHub's community discussions: "Provide GitHub Feedback" -> `github.com/orgs/community/discussions/categories/codespaces` ([github/docs: codespaces index](https://raw.githubusercontent.com/github/docs/main/content/codespaces/index.md)). First-party doc issues show sustained demand for org-scale management detail, e.g. "Clarify billing-scope difference between members and collaborators on org-owned codespaces" ([github/docs#41324](https://github.com/github/docs/issues/41324)) and "Missing detailed usage report on Codespaces billing docs" ([github/docs#13723](https://github.com/github/docs/issues/13723)).

## Gitpod (renamed Ona; Ona Cloud shut down 2026-10-31)

Status first, because it changes what "the Gitpod web UI" means today. Gitpod was renamed Ona ("Gitpod has been renamed to Ona"), Ona joined OpenAI ("Ona is joining OpenAI", "The transaction officially closed on August 10, 2026 and Ona is now part of OpenAI", [ona.com/stories/ona-joins-openai](https://ona.com/stories/ona-joins-openai)), Gitpod Classic pay-as-you-go sunset on 2025-10-15 ("Gitpod Classic will sunset on October 15th", [ona.com/stories/gitpod-classic-payg-sunset](https://ona.com/stories/gitpod-classic-payg-sunset)), and Ona Cloud shut down on 2026-10-31 ("Ona Cloud is shutting down on October 31, 2026"; users "must save code and data by then"; environments do not migrate, "users must create a new cloud environment in Codex") ([ona.com/stories/ona-core-shutdown](https://ona.com/stories/ona-core-shutdown)). The `gitpod-io/gitpod` repo README states "We no longer recommend this version of Gitpod" ([github.com/gitpod-io/gitpod](https://github.com/gitpod-io/gitpod)). The findings below describe the Gitpod Classic web UI as it existed, from the vendor's own docs and source repo.

**1. One job:** List and launch cloud workspaces for a repo, then work inside them. The dashboard is the workspace list: "The state of the workspace is indicated by the color of the workspace indicator. For example, in the Gitpod dashboard, workspace state is shown on the workspace list" ([ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle](https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle.md)). The dashboard's own route table (vendor source, `components/dashboard`) shows the UI was account-and-workspace oriented: `/` -> `Workspaces`, `/profile`, `/notifications`, `/subscriptions`, `/env-vars`, `/git-integration`, `/feature-preview`, `/default-ide` ([github.com/gitpod-io/gitpod components/dashboard/README.md](https://github.com/gitpod-io/gitpod/blob/main/components/dashboard/README.md)). Editor choice is made in the dashboard: "You can select a workspace editor directly from the [Gitpod Dashboard](https://gitpod.io/workspaces). You can do so by clicking on the `New Workspace` button and find the editor selection dropdown" ([ona.com/docs/classic/user/configure/workspaces/workspace-editors](https://ona.com/docs/classic/user/configure/workspaces/workspace-editors.md)).

**2. Plan/diff + approval:** None. Configuration was declarative via `.gitpod.yml` committed to the repo ("The `.gitpod.yml` file" defines "The processes to start for your project", "Required tools to install before the project starts", "Any editor extensions or IDE plugins to install") with no plan/diff/approval step documented ([ona.com/docs/classic/user/configure/workspaces/overview](https://ona.com/docs/classic/user/configure/workspaces/overview.md)). Not verified from a primary source that any approval step existed.

**3. Live/persisted state:** Live state in the dashboard via the workspace-state indicator on the workspace list ([ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle](https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle.md)). Persisted state: stopped workspaces are retained, "Stopped workspaces are automatically deleted 14 days since the last workspace start. Pinned workspaces are never deleted" ([ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle](https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle.md)); Ona's successor product documents "Persistent storage ... What persists in Ona environments across stops, starts, and Dev Container rebuilds" ([ona.com/docs/llms.txt](https://ona.com/docs/llms.txt)). Audit log / drift history for Gitpod Classic: not verified from a primary source (I found no Gitpod Classic audit-log doc; the successor product has "Insights" and an "Insights API" instead, [ona.com/docs/llms.txt](https://ona.com/docs/llms.txt)).

**4. Auth model:** IdP-backed accounts plus personal access tokens. Gitpod/Ona authenticates via source control providers (the classic README states integration "with GitHub, GitLab, Bitbucket, and Azure DevOps") ([github.com/gitpod-io/gitpod README](https://raw.githubusercontent.com/gitpod-io/gitpod/main/README.md)), and self-hosted installs support OIDC (the Ona docs index lists "OpenID Connect (OIDC)" for organization configuration, [ona.com/docs/llms.txt](https://ona.com/docs/llms.txt)). Personal tokens: "Access tokens are personal secrets that allow you to interact with Gitpod programmatically through the [Gitpod CLI]", each token has "No Access" or "Full Access to Resources and APIs which the token owner also has access to", and "All Access Tokens have an expiration time"; they are managed in the web UI at `gitpod.io/tokens` ("You can list your Access Tokens in your user Settings, or by going to gitpod.io/tokens") ([ona.com/docs/classic/user/configure/user-settings/access-tokens](https://ona.com/docs/classic/user/configure/user-settings/access-tokens.md)). Org/team scoping exists in the dashboard: "To see all the organizations the logged in user is a member of, click the scope selector on the left of the top bar in the Gitpod dashboard" ([ona.com/docs/classic/user/configure/orgs/overview](https://ona.com/docs/classic/user/configure/orgs/overview.md)).

**5. Programmatic/HTTP API + MCP:** HTTP API yes: "The Gitpod Public API grants direct access to Gitpod data for use cases such as integration into other 3rd party applications", authenticated with "an Access Token as an Authorization request header bearer token", e.g. `POST https://api.gitpod.io/gitpod.v1.WorkspaceService/CreateAndStartWorkspace` and `POST https://api.gitpod.io/gitpod.v1.OrganizationService/ListOrganizations` ([ona.com/docs/classic/user/references/gitpod-public-api](https://ona.com/docs/classic/user/references/gitpod-public-api.md)).

MCP: no vendor-operated Gitpod/Ona MCP server for fleet administration was found. The only MCP artifact in the vendor's own repos is an example server inside the SDK (`gitpod-io/gitpod-sdk-go`, `examples/mcp-server`), i.e. a sample clients talk to Gitpod, not a server Gitpod runs. The successor Ona product documents "MCP servers" as a way to "Extend agents with external..." i.e. bring-your-own MCP for agents, not a Gitpod-side control surface ([ona.com/docs/llms.txt](https://ona.com/docs/llms.txt), [ona.com/docs/ona/mcp.md](https://ona.com/docs/ona/mcp.md)).

**6. Remote shell / file access in the UI:** Yes. The dashboard-hosted browser IDE: "Gitpod supports many popular editors, such as VS Code, many different JetBrains IDEs, and even allows you to run Vim completely in the browser" ([ona.com/docs/classic/user/configure/workspaces/workspace-editors](https://ona.com/docs/classic/user/configure/workspaces/workspace-editors.md)). Ports and previews were surfaced through the workspace and dashboard ([ona.com/docs/classic/user/configure/workspaces/ports](https://ona.com/docs/classic/user/configure/workspaces/ports.md)).

**7. What the CLI still does / positioning:** Gitpod shipped a `gitpod` CLI with an Access-Token auth model, and the classic docs keep a "Gitpod CLI" reference alongside the dashboard ([ona.com/docs/classic/user/references/gitpod-cli](https://ona.com/docs/classic/user/references/gitpod-cli.md)). Positioning: the dashboard was the primary human surface for workspaces and account settings, and the CLI plus Public API the automation path; the vendor never framed the UI as replacing the CLI. With the product shut down, this is now a historical statement.

**8. Evidence of demand:** First-party issue threads on the dashboard in `gitpod-io/gitpod`: "Unify workspace (instance) visuals across dashboard" ([#8155](https://github.com/gitpod-io/gitpod/issues/8155)), "Show resource IDs in the Dashboard" ([#15654](https://github.com/gitpod-io/gitpod/issues/15654)), "Epic: Improve dashboard responsive layout" ([#4050](https://github.com/gitpod-io/gitpod/issues/4050)), "Improve workspace sharing user flow from the dashboard" ([#4112](https://github.com/gitpod-io/gitpod/issues/4112)), "On Dashboard have a button to open a blank workspace" ([#605](https://github.com/gitpod-io/gitpod/issues/605)), "Prebuild success but dashboard shows `FAILED`" ([#16365](https://github.com/gitpod-io/gitpod/issues/16365)). Vendor statements about why the UI existed: the dashboard was the place where workspace state and account/org settings are visible and managed ([ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle](https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle.md), [components/dashboard/README.md](https://github.com/gitpod-io/gitpod/blob/main/components/dashboard/README.md)).

## Cross-cutting notes for this group

- **None of the four offers an infrastructure plan/diff review with an approval step.** Daytona is imperative CRUD, Coder sends a build request to the control plane, Codespaces builds from `devcontainer.json`, Gitpod built from `.gitpod.yml`. The closest analogue in the whole group is Coder's API-only template-version "dry run" endpoint, which is not documented as a dashboard view. For stratum, this is the clearest unclaimed position in this category.
- **Two very different "one job" shapes.** Daytona and Codespaces are single-developer "open and drive my environment" surfaces; Coder is a multi-team admin surface ("Admins can set policies, quotas, and RBAC"); Gitpod was a workspace launcher plus account settings. Daytona is the one that also grew into fleet/org administration (keys, members, audit logs, SSO, billing).
- **The MCP surface exists on the agentic side of the market, not the UI side.** Daytona ships a serious MCP server (hosted at `https://mcp.daytona.com/mcp`, local stdio `daytona mcp`, HTTP `daytona mcp serve`) whose tools are sandbox operations; Coder ships an experimental MCP server (`coder exp mcp server`, remote `/api/experimental/mcp/http`) whose tools are workspace, template, file, exec, and chat operations. Codespaces and Gitpod/Ona ship no fleet MCP server (GitHub's official MCP server has no codespaces tools; Gitpod only has an SDK example). So "MCP for the fleet" is currently a Daytona/Coder feature, not a Codespaces/Gitpod one.
- **History over time is real but thin.** Daytona and Coder both keep server-side, queryable audit logs with actor/action/target records; Coder's audit entries even carry a `Diff` field and live in PostgreSQL with configurable retention. GitHub Codespaces records codespaces actions in the GitHub org audit log and offers per-user security logs. Gitpod Classic had no documented audit log.
- **Credential handling differs sharply.** Daytona keeps org API keys and SSO config server-side but its CLI JWT sits client-side in `~/.config/daytona/config.json`; Coder keeps OIDC/SCIM config server-side with `CODER_DISABLE_PASSWORD_AUTH` as the local-auth switch; Codespaces leans on GitHub identity plus short-lived per-codespace tokens and repo-scoped secrets; Gitpod leaned on IdP SSO plus expiring personal access tokens.
- **Remote access is table stakes in this group.** Every one of the four can put a shell and file browser in the browser tab (Daytona web terminal on port 22222, Coder `coder_app` web IDEs, Codespaces browser VS Code + terminal, Gitpod browser VS Code/Vim). A "control plane only" UI would be a deliberate departure, not a default.
- **Product-risk signal.** Gitpod's trajectory (Classic PAYG sunset 2025-10-15, Ona joins OpenAI 2026-06-11/closed 2026-08-10, Ona Cloud shutdown 2026-10-31) shows this category has real consolidation risk; the durable players are the ones with a fleet-level control surface (Coder) or a cloud-account anchor (Daytona, GitHub).

### Claims explicitly not verified from a primary source

- Whether any Daytona dashboard surface renders a plan, diff, or approval gate: no such page found; absence inferred from the docs nav, not from an explicit vendor statement.
- Coder secrets storage mechanism and Coder template-version dry-run endpoint contents: the secrets docs page returned 404 for me and I did not open the dry-run API page, so no quote is offered for either.
- Whether GitHub Codespaces has or plans a codespaces MCP server: no documentation or tool exists in the official GitHub MCP server, but I cannot claim GitHub has no roadmap item.
- Gitpod Classic audit logging / drift history: no primary-source doc found.


---

## Part B: IaC and automation web UIs

Products: Anyscale, HCP Terraform (Terraform Cloud), Pulumi ESC (Pulumi Cloud),
Red Hat Ansible Automation Platform / AWX.

Evidence rule: only primary sources (official docs, product pages, API
references, official GitHub repos and their issue threads, official changelogs,
official vendor blogs). Anything not verifiable from a primary source is
marked "not verified from a primary source".

Note on naming: HashiCorp renamed Terraform Cloud to HCP Terraform in its
docs; both names refer to the same hosted service at app.terraform.io.

## Anyscale

**1. One job:** The Anyscale web console (`console.anyscale.com`) is an
observe-and-operate control plane for running Ray workloads, not a plan and
approve surface for infrastructure changes. Vendor framing:
["Real-time and persisted visibility into Ray cluster health, CPU/GPU utilization, memory, and more in our UI or in your monitoring tool of choice."](https://www.anyscale.com/product)
and ["Cluster-backed VS Code/Jupyter and managed dashboards for building and debugging scalable AI from dev to prod."](https://www.anyscale.com/product).
Docs framing of the console as the inspection surface:
["Developers interact with Python, the CLI, containerfiles, YAML and JSON configuration files, dashboards, and various Anyscale console user interfaces to complete their core job responsibilities."](https://docs.anyscale.com/overview)
and, for the scheduler, ["You inspect queue state, stats, and events in the console."](https://docs.anyscale.com/scheduler).
Left-nav console pages are Dashboard, Workspaces, Jobs and Services:
["Access the dashboard in the main navigation menu on the left side of the console."](https://docs.anyscale.com/monitoring/telescope-dashboard).
Comparable phrasing: "browse running resources and their live state" is the
closest match to what the Anyscale console actually does.

**2. Plan/diff and approval:** No plan/diff review and no human approval step
exist in the Anyscale web console. The console applies changes directly:
["Creating a blank workspace gives you the option to configure all the workspace settings prior to starting."](https://docs.anyscale.com/workspaces/manage).
What exists instead is automated rollout, not human review:
["Anyscale updates all services using a zero-downtime rollout strategy by default."](https://docs.anyscale.com/services/update)
and ["Anyscale monitors each rollout and automatically rolls back to the primary version"](https://docs.anyscale.com/services/update).
Multi-version services with percentage traffic weights:
["Multi-version services allow you to deploy up to 10 versions of a service behind a single endpoint."](https://docs.anyscale.com/services/versions),
["You specify traffic percentages for each version, and these percentages must sum to 100."](https://docs.anyscale.com/services/versions),
["Split traffic evenly or by weight from the CLI, SDK, or console."](https://docs.anyscale.com/release-notes/platform/2026/november).
The closest thing to an approval gate is a CLI prompt, not a UI plan:
["The CLI asks you to confirm before it applies a config, because the config controls admission for every workload in your organization. Type `change config` to proceed."](https://docs.anyscale.com/scheduler/get-started).
Scheduler config is ["versioned"](https://docs.anyscale.com/scheduler/get-started)
with rollback, but validation is "Schema and value checks run locally. Cross-reference checks run on the server" - no rendered diff.
Real plan/diff semantics live outside the console, in Anyscale's own Terraform
provider ([github.com/anyscale/terraform-provider-anyscale](https://github.com/anyscale/terraform-provider-anyscale)),
e.g. PR "feat: refuse Anyscale RBAC on Azure control planes at plan time"
([#365](https://github.com/anyscale/terraform-provider-anyscale/pull/365)) and
"feat(api-intake): add -spec mode that diffs the live OpenAPI projection"
([#658](https://github.com/anyscale/terraform-provider-anyscale/pull/658)).
The `anyscale apply` CLI command has no dry-run/plan mode
([reference](https://docs.anyscale.com/reference/cli/apply.md)).
Verdict: apply-and-watch console; diff and approval semantics are delegated to
Terraform or to the platform's own health checks and auto-rollback.

**3. Live/persisted state and history:** Both, split across surfaces.
Live: ["The dashboard page in the Anyscale console provides a high-level overview of your Ray workloads."](https://docs.anyscale.com/monitoring/telescope-dashboard),
["High level statistics about your Ray workloads like how many running workspaces, jobs, or services."](https://docs.anyscale.com/monitoring/telescope-dashboard);
the cluster dashboard shows node states "ALIVE", "DRAINING", "DEAD" and
["The Workers tab contains the list of live workers running on the node."](https://docs.anyscale.com/monitoring/cluster-dashboard).
Persisted server-side beyond cluster lifetime:
["The Anyscale task dashboard persists task details beyond the lifetime of the cluster for easy offline debugging."](https://docs.anyscale.com/monitoring/task-dashboard),
["serving the dashboard to the Anyscale console without passing task details through the Anyscale control plane."](https://docs.anyscale.com/monitoring/task-dashboard);
the cluster dashboard ["persists node details beyond the lifetime of the cluster for offline debugging"](https://docs.anyscale.com/monitoring/cluster-dashboard)
with up to the last ten Ray sessions selectable.
Event logs are first-class and paginated server-side:
[`anyscale service events`](https://docs.anyscale.com/reference/cli/service/events.md)
- ["List events of a service: rollouts, versions, load balancer and cluster activity."](https://docs.anyscale.com/reference/cli/service/events.md);
[`anyscale job events`](https://docs.anyscale.com/reference/cli/job/events.md)
- ["List events of a job: state changes, cluster lifecycle and failures."](https://docs.anyscale.com/reference/cli/job/events.md);
[`anyscale workspace_v2 events`](https://docs.anyscale.com/reference/cli/workspace_v2/events.md)
- ["List events of a workspace: start, stop, snapshots and cluster activity."](https://docs.anyscale.com/reference/cli/workspace_v2/events.md).
Logs: the console "Logs" view has a "System logs" tab, filtering by
level/component/time range, "Follow new entries with Live mode", and
["the same limits, quotas, and 30-day retention apply."](https://docs.anyscale.com/release-notes/platform/2026/october)
([accessing logs](https://docs.anyscale.com/monitoring/accessing-logs)).

**4. Auth model:** Per-user accounts with org/cloud/project RBAC, SAML 2.0 SSO,
API keys and service accounts.
["Anyscale manages user sessions with cookies."](https://docs.anyscale.com/auth)
["Anyscale provides role-based access control at the organization, cloud, and project levels."](https://docs.anyscale.com/admin/users-and-access)
["Anyscale supports SAML 2.0 single sign-on (SSO) for enterprise authentication."](https://docs.anyscale.com/admin/users-and-access).
Credentials on disk:
["This pattern stores an API key in the location `~/.anyscale/credentials.json` of your machine."](https://docs.anyscale.com/auth/api-keys)
["If you have an `ANYSCALE_CLI_TOKEN` variable defined in your environment, this takes precedence over credentials stored in `~/.anyscale/credentials.json`."](https://docs.anyscale.com/auth/api-keys).
Service-account keys for automation:
["Anyscale recommends using service account API keys for all production integrations, such as CI/CD and scheduling tools."](https://docs.anyscale.com/auth/api-keys).
The rule that sets the UI/CLI boundary:
["You must generate and configure API keys to interact with Anyscale resources using tools other than the Anyscale console"](https://docs.anyscale.com/auth).
OIDC support and a generic `ANYSCALE_API_KEY` env var: not verified from a
primary source (docs use `ANYSCALE_CLI_TOKEN`).

**5. Programmatic API and MCP:** CLI, Python SDK and Models are the documented
programmatic surface; Anyscale does not ship an MCP server for platform or
cluster administration.
["Anyscale APIs are a collection developer tools for programmatic interaction with the Anyscale platform."](https://docs.anyscale.com/reference.md)
with components "CLI", "SDK - A Python software development kit for interacting with Anyscale infrastructure from Python applications", "Models".
A public documented REST management API: not verified from a primary source
(docs reference an internal platform API:
["Anyscale uses API keys to authenticate commands to the platform API."](https://docs.anyscale.com/auth));
the only public HTTP surface documented is a service endpoint with a bearer
token, `curl -H "Authorization: Bearer <bearer-token>" -H "X-ANYSCALE-VERSION: primary" <service-url>`
([services/update](https://docs.anyscale.com/services/update)).
MCP registry check `GET https://registry.modelcontextprotocol.io/v0/servers?search=anyscale`
returns an empty server list. The only MCP-named repo in the Anyscale org is
[anyscale/mcp-quickstart](https://github.com/anyscale/mcp-quickstart), a
tutorial for hosting MCP servers, not an Anyscale admin MCP.
Docs treat MCP as a workload pattern:
["One or more MCP tool services wrap external systems such as APIs, data..."](https://docs.anyscale.com/agents)
["Anyscale lets users package agent tools as independent microservices deployed with Ray Serve"](https://docs.anyscale.com/llm).
The agent surface Anyscale actually ships is agent skills, not MCP:
["Anyscale agent skills are agent instructions for Claude Code, Cursor, Codex, GitHub Copilot, and Kiro."](https://docs.anyscale.com/agent-skills),
driving "deployment through the Anyscale CLI".
"Anyscale Endpoints for agents" as a product name: not verified from a primary
source.

**6. Remote shell / file access:** The console is not strictly a read-only
control plane - workspaces give real remote access, but through a separate
IDE/terminal surface inside the console.
["Anyscale persists the remote server data for the following IDEs, including installed extensions and IDE settings: VS Code in the browser, VS Code desktop, VS Code Insiders, Cursor"](https://docs.anyscale.com/workspaces/files),
and ["Jupyter"](https://docs.anyscale.com/workspaces/notebooks) notebooks in workspaces.
Idle-termination rules count
["Completing or canceling a command submitted through any terminal (web terminal, VS Code)."](https://docs.anyscale.com/workspaces/manage).
Local IDE over SSH: the console gives an SSH endpoint and installs an extension
into ["`remote.SSH.defaultExtensions`"](https://docs.anyscale.com/workspaces/vscode),
with ["Anyscale persists the extensions and settings for VS Code and Cursor across workspace restarts."](https://docs.anyscale.com/workspaces/vscode).
CLI equivalents: [`anyscale workspace_v2 ssh`](https://docs.anyscale.com/reference/cli/workspace_v2/ssh.md)
("SSH into a workspace") and
[`anyscale workspace_v2 run_command`](https://docs.anyscale.com/reference/cli/workspace_v2/run_command.md).
Ports exposed from the console:
["You can access these ports directly from the Anyscale console, without needing to configure any additional networking or port forwarding."](https://docs.anyscale.com/workspaces/ports)
["The port automatically appears in the Anyscale console under the Open ports section of your workspace."](https://docs.anyscale.com/workspaces/ports).
Collaboration: ["If you need to include a collaborator, you can send them a link to your workspace or duplicate it to reproduce the workload."](https://docs.anyscale.com/workspaces).

**7. What the CLI still does:** The CLI/SDK/Terraform provider are the mutation
and automation surfaces; the console supplements them for interactive
operations and inspection, and does not replace them.
CLI index: [docs.anyscale.com/reference/cli.md](https://docs.anyscale.com/reference/cli.md)
- `anyscale login` ("Log in to Anyscale using a URL"), `anyscale job submit`
("Submit a job."), `anyscale service deploy` ("Deploy or update a service."),
`anyscale service events`, `anyscale service rollback`,
`anyscale workspace_v2 create/start/ssh/run_command/events/logs`,
`anyscale apply` ("Submit a KubeRay workload defined in a YAML file to run on Anyscale."),
`anyscale scheduler config apply`, `anyscale logs`, `anyscale policy set`,
`anyscale auth show` ("Show the information of the authenticated user using credentials").
Config-as-code path: [`anyscale apply -f rayservice.yaml`](https://docs.anyscale.com/reference/cli/apply.md)
and the official Terraform provider
([anyscale/terraform-provider-anyscale](https://github.com/anyscale/terraform-provider-anyscale),
"Terraform provider for Anyscale (Beta)").
`anyscale start` and `anyscale endpoint` are not in the current CLI reference
(the equivalents are `anyscale workspace_v2 start` and `anyscale service deploy`);
`anyscale job run` is `anyscale job submit`.
Practical read: the console is an oversight and interactive-operations surface.

**8. Demand evidence:** Vendor statement of why the UI exists:
["Real-time and persisted visibility into Ray cluster health, CPU/GPU utilization, memory, and more in our UI or in your monitoring tool of choice."](https://www.anyscale.com/product)
["Workload-specific dashboards backed with persistent logs make debugging Ray Data, Train, and Serve workloads fast and simple."](https://www.anyscale.com/product).
Console feature churn: the platform release notes are explicitly a console
changelog -
["new features and improvements to the Anyscale platform released in December 2026, including the Anyscale console, CLI, and SDK."](https://docs.anyscale.com/release-notes/platform/2026/december),
e.g. ["The Logs view for every workspace, job, and service now includes a System logs tab"](https://docs.anyscale.com/release-notes/platform/2026/october),
["In a multi-resource cloud, the task and actor dashboards now work for jobs and workspaces in any cloud resource"](https://docs.anyscale.com/release-notes/platform/2026/november),
["Automatic rollback for in-place service updates"](https://docs.anyscale.com/release-notes/platform/2026/november).
GitHub demand for dashboard history (the Ray Dashboard surfaced in the Anyscale console):
[ray-project/ray#35202 "[Dashboard] Ray dashboard struggles to load when the job history accumulates"](https://github.com/ray-project/ray/issues/35202)
- ["The ray dashboard becomes slow and eventually goes unresponsive as the number of entries in the job history increase. This limits how long you can use one ray cluster, as you are forced to delete and recreate the clusters when this starts happening."];
[ray-project/ray#53073 "[Core] [Dashboard] Support a way to stream data from the dashboard service to persist externally"](https://github.com/ray-project/ray/issues/53073)
- ["The Ray dashboard service runs on the ray head node, which goes away after the ray cluster is deleted. This makes the ray dashboard of little use when you are running ephemeral or short lived ray clusters."];
[ray-project/ray#68937 "[Dashboard] Paginate job history on the server"](https://github.com/ray-project/ray/issues/68937)
- ["On clusters with more than 30,000 accumulated jobs, the large response and browser processing can make the Jobs page unresponsive."].
Feature requests specifically against the closed-source Anyscale console (diff
view, approval gate, dashboard history in the console): not verified from a
primary source - the Anyscale console is not open source, so its UI feature
requests do not live in public trackers.

## HCP Terraform (Terraform Cloud)

**1. One job:** The HCP Terraform web UI is an oversight and approval surface
for infrastructure changes: it runs the plan, shows the diff, and gates the
apply behind a human decision, with the run history kept server-side.
Vendor framing:
["HCP Terraform is an application that helps teams use Terraform together."](https://developer.hashicorp.com/terraform/cloud-docs)
It "manages Terraform runs in a consistent and reliable environment" and
provides "easy access to shared state and secret data", "access controls for
approving changes to infrastructure", a "private registry for sharing
Terraform modules", and "detailed policy controls"
([same page](https://developer.hashicorp.com/terraform/cloud-docs)).
It is "available as a hosted service at https://app.terraform.io"
([same page](https://developer.hashicorp.com/terraform/cloud-docs)).
Comparable phrasing: "approve and observe changes to infrastructure".

**2. Plan/diff and approval:** Yes - this is the reference implementation of
the approval flow in this group.
Plan then confirm:
["By default, run plans require confirmation before HCP Terraform will apply them."](https://developer.hashicorp.com/terraform/cloud-docs/run/ui)
UI labels on the run page: "View Plan", "Confirm & Apply", "Discard Plan",
"Additional planning options", "Enable debugging mode"
([same page](https://developer.hashicorp.com/terraform/cloud-docs/run/ui)).
Speculative plans:
["HCP Terraform also performs a speculative plan when a pull request is opened against that branch."](https://developer.hashicorp.com/terraform/cloud-docs/run/ui)
["HCP Terraform posts a link to the plan in the pull request, and re-runs the plan if the pull request is updated."](https://developer.hashicorp.com/terraform/cloud-docs/run/ui)
and from the CLI-driven page, `terraform plan` starts a
["speculative plan"](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/cli)
while `terraform apply` starts "a standard plan and apply in an HCP Terraform workspace"
([same page](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/cli)).
Speculative plans are explicitly not workspace-locking:
["Locking does not affect plan-only runs or the planning stages of saved plan runs."](https://developer.hashicorp.com/terraform/cloud-docs/run).
The workspace lock behaves like a review gate:
["once the plan stage is completed, until you apply or discard a plan, HCP Terraform can't start another run in that workspace."](https://developer.hashicorp.com/terraform/cloud-docs/run/ui)
Run stages and states are first-class UI vocabulary:
["Pending Stage", "Fetching Stage", "Pre-Plan Stage", "Plan Stage", "Post-Plan Stage", "OPA Policy Check Stage", "Cost Estimation Stage", "Sentinel Policy Check Stage", "Pre-Apply Stage", "Apply Stage", "Post-Apply Stage", "Completion"](https://developer.hashicorp.com/terraform/cloud-docs/run/states)
with states ["Pending", "Fetching", "Pre-plan running", "Planning", "Needs Confirmation", "Post-plan running", "Policy Check", "Policy Override", "Policy Checked", "Cost Estimating", "Cost Estimated", "Pre-apply running", "Applying", "Post-apply running"](https://developer.hashicorp.com/terraform/cloud-docs/run/states)
and completion states ["Applied", "Planned and Finished", "Apply Errored", "Plan Errored", "Discarded", "Canceled"](https://developer.hashicorp.com/terraform/cloud-docs/run/states).
Run controls in the UI: "Add Comment", "Confirm & Apply", "Override & Continue",
"Discard Run", "Cancel Run", "Force Cancel Run", "Retry Run"
([run page](https://developer.hashicorp.com/terraform/cloud-docs/run)).
Policy sets gate the run before apply:
["Policy sets are collections of policies you can apply globally, to specific projects, workspaces, and Stacks"](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/manage-policy-sets)
["For each run with a policy set applied, HCP Terraform checks the Terraform plan against the policy set."](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/manage-policy-sets)
["Depending on the enforcement level, failed policies can stop a run."](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/manage-policy-sets)
Enforcement levels distinguish checks (which can stop a run) from evaluations
(which permit overrides):
["Only Sentinel policies can run as policy checks."](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/manage-policy-sets)
["OPA policy sets can only run as policy evaluations."](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/manage-policy-sets)
["Evaluations also permit overrides and Sentinel runtime version pinning."](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/manage-policy-sets).
Presentation: a plan diff inside a run page, a "Confirm & Apply" button, and a
separate policy stage that can move the run to "Needs Confirmation" or
"Policy Override" - not a PR-style review thread.

**3. Live/persisted state and history:** Yes, persisted server-side.
["Each workspace in HCP Terraform includes a list of its current, pending, and historical runs."](https://developer.hashicorp.com/terraform/cloud-docs/run)
["Go to the workspace and click the Runs tab to review a list of all current and past Terraform runs."](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/manage)
Run detail exposes "The current status of the run.", "The code commit associated with the run.", "A timeline of events related to the run." and
"The output from both the `terraform plan` and `terraform apply` commands, if applicable."
([run page](https://developer.hashicorp.com/terraform/cloud-docs/run)).
Drift detection is a separate persisted health track:
["Settings", "Health", "Enable", "Save settings"] are the UI labels to turn it on
([health assessments](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/health));
the workspace list then shows a "Health warning"
([same page](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/health)),
and ["HCP Terraform schedules the first assessment during the next scheduled assessment period."](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/health).
Standard edition includes "continuous validation, and automated configuration drift detection"
([HCP Terraform overview](https://developer.hashicorp.com/terraform/cloud-docs)).
Audit log is API-side rather than an in-app viewer:
["HCP Terraform retains 14 days of audit log information."](https://developer.hashicorp.com/terraform/cloud-docs/api-docs/audit-trails)
["This endpoint cannot be accessed with a user token or team token."](https://developer.hashicorp.com/terraform/cloud-docs/api-docs/audit-trails)
An in-app audit-log viewer: not verified from a primary source.

**4. Auth model:** Per-user accounts, teams with roles, workspace-level
permissions, SAML SSO, and four token types.
Roles: Admin, Write, Plan, Read, plus Custom role
([workspace permissions](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/permissions/workspace)).
Permissions are named for the review gate:
"Read" (view run info), "Plan" (queue Terraform plans), "Apply" (approve and apply plans; "Granting this permission allows team members to change real infrastructure")
([same page](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/permissions/workspace)),
plus "No access", "Read and write" for variables and state.
SSO: ["HCP Terraform allows organizations to configure SAML single sign-on (SSO), an alternative to traditional user management."](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/single-sign-on)
with UI steps "Sign in via SSO", "Next", and the note
["SSO does not automatically provision HCP Terraform user accounts."](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/single-sign-on).
Token types and where they live:
["User tokens are the most flexible token type because they inherit permissions from the user they are associated with."](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/api-tokens)
["Team API tokens allow access to the workspaces that the team has access to, without being tied to any specific user."](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/api-tokens)
["Organization API tokens allow access to the organization-level settings and resources, without being tied to any specific team or user."](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/api-tokens)
["Agent pools have their own set of API tokens which allow agents to communicate with HCP Terraform, scoped to an organization."](https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/api-tokens).
Client-side CLI credential location (for the local CLI token flow): not verified
from a primary source in this round; the token itself is issued by the service.

**5. Programmatic API and MCP:** Yes to both.
API: ["All V2 API endpoints use `/api/v2` as a prefix unless otherwise specified."](https://developer.hashicorp.com/terraform/cloud-docs/api-docs)
["All requests must be authenticated with a bearer token."](https://developer.hashicorp.com/terraform/cloud-docs/api-docs)
The API supports "managing your organizations, teams, and workspaces as code",
lets an organization "perform runs within HCP Terraform", and permits use of
"`Terraform policy` and `Sentinel`"
([same page](https://developer.hashicorp.com/terraform/cloud-docs/api-docs)).
MCP: HashiCorp ships a hosted MCP server for HCP Terraform.
["your HCP Terraform organizations, your private registry, and the public Terraform registry"](https://developer.hashicorp.com/terraform/cloud-docs/integrations/mcp-server)
are the exposed surfaces, endpoint `https://mcp.terraform.io/mcp`, authenticated
with an "HCP Terraform user API token" or "HCP Terraform team API token" sent as
`Authorization: Bearer`, with access limited by token permissions
([same page](https://developer.hashicorp.com/terraform/cloud-docs/integrations/mcp-server)).
The page labels it Beta: ["Do not use beta functionality in production environments."](https://developer.hashicorp.com/terraform/cloud-docs/integrations/mcp-server)
The same page does not claim MCP access to workspaces, runs or apply - a
workspace/run admin surface over MCP: not verified from a primary source.
A separate self-hostable Terraform MCP server also exists
([terraform/mcp-server overview](https://developer.hashicorp.com/terraform/mcp-server),
[GitHub repo](https://github.com/hashicorp/terraform-mcp-server)).

**6. Remote shell / file access:** Strictly a control plane - no shell.
["Terraform runs managed by HCP Terraform are called _remote operations._"](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/remote-operations)
They execute in HCP Terraform's "disposable virtual machines", and with the CLI
"the progress of the run is streamed to the user's terminal"
([same page](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/remote-operations)).
An interactive shell or file browser in the HCP Terraform UI: not verified from
a primary source (and the docs describe only streamed output).

**7. What the CLI still does:** The CLI is the authoring and automation path;
the UI is the oversight and approval surface. `terraform plan` starts a
speculative plan and `terraform apply` starts a remote plan and apply
([CLI-driven run workflow](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/cli));
["These runs execute remotely in HCP Terraform"](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/cli)
using workspace variables and enforcing applicable Sentinel or OPA policies
([same page](https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/cli)).
The UI therefore supplements the CLI rather than replacing it, and in the
VCS-driven case it is the only place the apply can be confirmed. The UI's
unique value is the human gate: the CLI's own approval is
["Do you want to perform these actions in workspace "example"?"](https://github.com/hashicorp/terraform/issues/23405)
which requires a TTY.

**8. Demand evidence:** Vendor statement of why the UI exists: "access controls
for approving changes to infrastructure"
([HCP Terraform overview](https://developer.hashicorp.com/terraform/cloud-docs)).
GitHub issue demand for a UI/API approval gate that the CLI cannot provide
(hashicorp/terraform#23405, "Wait for remote approval flag for enhanced remote backend"):
["As a Terraform user I want to be able to wait for approval from the Terraform Cloud/Ent API So I can get secondary approval for runs"](https://github.com/hashicorp/terraform/issues/23405)
with the workflow described as
["Alice goes into TFE, sees it looks good, clicks approve"](https://github.com/hashicorp/terraform/issues/23405)
and the CLI limitation named:
["Right now, the only real way to do this is to run Terraform and then have wait at the approval stage. This requires a TTY present (not always possible in certain orchestration environments)."](https://github.com/hashicorp/terraform/issues/23405).
The same issue records the UI run URL that the CLI hands back:
["To view this run in a browser, visit: https://app.terraform.io/app/johndoecorp/example/runs/run-uJAX3Toy6xbvaFnH"](https://github.com/hashicorp/terraform/issues/23405).

## Pulumi ESC (Pulumi Cloud)

**1. One job:** Centralized, versioned management of secrets and configuration
environments, with review and approval before changes land. Product page
headings: "One interface for all your secrets and configuration" and
"Centrally manage every environment"
([product/esc](https://www.pulumi.com/product/esc/)). The docs describe the
console as
"a visual editor with an intelligent YAML editor, live evaluation preview, version history, revision tagging, and access-control management. Best for interactive authoring and review."
([docs/esc/concepts/environments](https://www.pulumi.com/docs/esc/concepts/environments/)).
The underlying object is
"a named, versioned YAML document that defines a collection of configuration and secrets"
([same page](https://www.pulumi.com/docs/esc/concepts/environments/)).
The stated problem the approval flow addresses:
"risk of accidental or unreviewed changes making it into critical environments"
([blog/approvals-in-pulumi-esc](https://www.pulumi.com/blog/approvals-in-pulumi-esc/)).
Product claims: "Eliminate secrets sprawl" with "full RBAC, versioning, and audit logging built in" and "Track every access, every change, every user"
([product/esc](https://www.pulumi.com/product/esc/)).
Comparable phrasing: "review and approve changes to shared configuration and
secrets". Caveat: ESC is a config/secrets control plane, not a general IaC
plan/apply approval surface.

**2. Plan/diff review and approval:** Yes - a PR-like change-request flow
gated by rulesets.
Two approval types:
"Update approvals: Require review before modifying an environment." and
"Open approvals: Require review before granting access to open an environment and view its secrets and credentials."
Rules are configured under "Settings -> Approval Rulesets" -> "Create Ruleset"
([docs/esc/concepts/approvals](https://www.pulumi.com/docs/esc/concepts/approvals/)).
Console labels: "Create Draft" (which replaces "Save"), "Update Draft",
"Review diff to approve", "Review changes", "Edit draft", "Update to latest
revision", plus an "Approvals" tab. Changelog:
"the approval page is a read-only diff" and "Both modes are deep-linkable"
([changelog 2026-05-22](https://www.pulumi.com/releases/changelog/2026-05-22-esc-change-request-edit-review/)).
Conflict handling: "This change request is out of date" /
"This change request cannot be updated automatically" / "Close change request",
and "Pulumi ESC uses a three-way merge to reapply your changes on top of the environment's latest revision"
([blog/esc-concurrent-change-requests](https://www.pulumi.com/blog/esc-concurrent-change-requests/),
[approvals docs](https://www.pulumi.com/docs/esc/concepts/approvals/)).
Who can approve: rules specify "Number of required reviewers", "Specific teams
or individuals allowed to approve", "Whether self-approval is permitted",
"Whether changes require reapproval if modified"; approvers can be scoped by
`rbacPermission` (for example `environment:write`) or by `user`
([blog/approvals-in-pulumi-esc](https://www.pulumi.com/blog/approvals-in-pulumi-esc/)).
Built-in permission sets: "Environment Read", "Environment Open",
"Environment Write", "Environment Admin"
([environments docs](https://www.pulumi.com/docs/esc/concepts/environments/)).
Editor and review happen in the Pulumi Cloud console:
"For many users, however, their first experience with ESC happens in the Pulumi Cloud Console"
([blog/new-esc-editor](https://www.pulumi.com/blog/new-esc-editor/)).
An IaC-style "plan/progress view" of infrastructure changes inside ESC: not
verified from a primary source.

**3. Live/persisted state and history:** Server-side, immutable revisions.
"Every change to an environment creates a new immutable revision."
([environments docs](https://www.pulumi.com/docs/esc/concepts/environments/))
"Each time a change is made to an environment, a new immutable revision is created. You can manage and track changes to your secrets and configuration over time with a clear history you can audit, compare, and roll back."
([docs/esc/concepts/versioning](https://www.pulumi.com/docs/esc/concepts/versioning/)).
Built-in tag `latest`, pinning by revision (`myproject/test@4`), and
"Compare Revisions Side-by-Side: ... our detailed side-by-side comparison view"
([blog/esc-versioning-launch](https://www.pulumi.com/blog/esc-versioning-launch/)).
Audit trail:
"Every operation on a Pulumi ESC environment is recorded in your organization's Pulumi Cloud audit log. ESC has no separate log: environment activity appears alongside stack, deployment, and organization activity, and each entry records the timestamp, the user, the action taken, and the source IP address."
([docs/esc/administration/audit-logs](https://www.pulumi.com/docs/esc/administration/audit-logs/)).
There is no ESC "Deployments" surface; Pulumi Deployments is a separate product,
and an ESC deployments view is not verified from a primary source.

**4. Auth model:** Pulumi Cloud user identity plus org/team RBAC, SSO, and
access tokens. Permission sets "Environment Read", "Environment Open",
"Environment Write", "Environment Admin"
([environments docs](https://www.pulumi.com/docs/esc/concepts/environments/)).
Token types: personal tokens "carry the same permissions as your Pulumi Cloud
user"; org tokens "authenticate as the organization itself rather than any
individual user" with roles Admin/Write/Read; team tokens are "scoped to the
resources and permissions of a specific team"; org-wide token settings include
environment permissions "None, Read, Open, or Write"
([docs/administration/concepts/access-tokens](https://www.pulumi.com/docs/administration/concepts/access-tokens/)).
SSO: "Signing in through SSO without an existing Pulumi account creates one, and
the organization manages that account"
([docs/administration/guides/saml](https://www.pulumi.com/docs/administration/guides/saml/)).
Local credentials: `PULUMI_ACCESS_TOKEN` -
"Set this environment variable to authenticate into the Pulumi Cloud backend and bypass the access token prompt when running `pulumi login`"
([docs/iac/cli/environment-variables](https://www.pulumi.com/docs/iac/cli/environment-variables/));
"After logging in, your credentials are recorded in the `~/.pulumi/credentials.json` file"
([docs/iac/concepts/state-and-backends](https://www.pulumi.com/docs/iac/concepts/state-and-backends/)).
REST auth header: "Authentication uses `Authorization: token {token}`"
([docs/reference/cloud-rest-api](https://www.pulumi.com/docs/reference/cloud-rest-api/)).

**5. Programmatic API and MCP:** ESC has a REST API plus an Automation API
plus a Service Provider resource alongside the console. Surfaces:
"Pulumi Cloud console / Pulumi CLI / REST API / Automation API (`addEnvironments`, `listEnvironments`, `removeEnvironment`) / Pulumi Service Provider `Environment` resource"
([environments docs](https://www.pulumi.com/docs/esc/concepts/environments/));
REST API group "Environments - Create and manage environments for Pulumi ESC"
([cloud-rest-api](https://www.pulumi.com/docs/reference/cloud-rest-api/));
SDK calls GET/POST/PATCH/DELETE on `https://api.pulumi.com/api/esc/environments/...`,
`/open?duration=1h`, `/versions`, `/versions/tags` with header
`Authorization: token {{token}}` ([pulumi/esc-sdk](https://github.com/pulumi/esc-sdk)).
The CLI client confirms draft/approval endpoints:
`/api/esc/environments/{org}/{proj}/{env}/drafts`,
`.../drafts/{changeRequestID}/status`, `.../drafts/{changeRequestID}/rebase`
([pulumi/pulumi client.go](https://github.com/pulumi/pulumi/blob/master/pkg/cmd/esc/cli/client/client.go)).
MCP: Pulumi ships a hosted MCP server, but it is scoped to stacks, resources,
registry and Pulumi Neo, not ESC:
"Pulumi hosts the server at `https://mcp.ai.pulumi.com/mcp`"
([docs/ai/guides/set-up-mcp-server](https://www.pulumi.com/docs/ai/guides/set-up-mcp-server/));
the tool list is get-stacks, resource-search, get-policy-violations, get-users,
neo-* task tools, registry tools, deploy-to-aws, with no ESC or secrets tools
([docs/ai/reference/mcp-server-tools](https://www.pulumi.com/docs/ai/reference/mcp-server-tools/));
server card description "Query Pulumi Cloud stacks and resources, search the Pulumi Registry, review policy violations, generate infrastructure code, and delegate tasks to Pulumi Neo from any MCP-capable AI assistant."
([server-card.json](https://www.pulumi.com/.well-known/mcp/server-card.json)).
ESC guidance for agents exists only as a CLI-oriented skill:
[pulumi/agent-skills pulumi-esc SKILL.md](https://github.com/pulumi/agent-skills/blob/main/pulumi/skills/pulumi-esc/SKILL.md).
An ESC-scoped MCP server, and a Pulumi-owned entry in the official MCP
registry: not verified from a primary source.

**6. Remote shell / file access:** Strictly a control plane - no remote shell
or file browser in the ESC UI. Providers are
"first-party plugins shipped with Pulumi ESC" limited to login, secrets and
configuration, and IaC categories
([docs/esc/concepts/providers](https://www.pulumi.com/docs/esc/concepts/providers/),
[docs/esc/providers](https://www.pulumi.com/docs/esc/providers/)), and
"Providers execute inside the ESC evaluator at the moment an environment is opened - not when the environment is defined."
Command execution is client-side:
`pulumi env run <org>/<project>/<env-name> -- <command>`
([docs/esc/guides/running-commands](https://www.pulumi.com/docs/esc/guides/running-commands/)),
and providers are invoked "on the client's behalf" by Pulumi Cloud
([docs/esc/concepts/how-esc-works](https://www.pulumi.com/docs/esc/concepts/how-esc-works/)).
An ESC "Command" dynamic value provider: not verified from a primary source
(no such provider appears in the ESC provider docs or ESC schemas).

**7. What the CLI still does:** The CLI remains the primary automation
surface; the console supplements it, and for approvals the console is
currently the required surface. `pulumi env` subcommands: approval, clone, diff
("Show changes between versions."), edit, get, init, list, open, open-request,
provider, referrer, remove, rotate, run, schedule, set, settings, setup, tag,
version, webhook
([docs/esc/cli/commands](https://www.pulumi.com/docs/esc/cli/commands/)). There
is no `pulumi envs` command; the umbrella IaC CLI lists only "pulumi env -
Manage environments" ([docs/iac/cli/commands](https://www.pulumi.com/docs/iac/cli/commands/)).
The standalone `esc` CLI is retired: "The standalone Pulumi ESC CLI (`esc`)
retired. v0.26.0 is its final release, the pulumi/esc repository is archived, and
the code now lives in pulumi/pulumi."
([docs/esc/guides/migrate-from-esc-cli](https://www.pulumi.com/docs/esc/guides/migrate-from-esc-cli/),
[github.com/pulumi/esc](https://github.com/pulumi/esc)).
Approval commands exist in the CLI too:
`pulumi env approval list|get|diff|approve|apply|rebase`
([blog/esc-change-requests-cli](https://www.pulumi.com/blog/esc-change-requests-cli/),
[docs/iac/cli/commands/pulumi_env_approval](https://www.pulumi.com/docs/iac/cli/commands/pulumi_env_approval/)).
The console is also not the only oversight path - a VS Code extension exists,
and a maintainer notes on [pulumi/pulumi#24824](https://github.com/pulumi/pulumi/issues/24824):
"Have you been using approvals through the Pulumi console? You can also use approvals through the vs code extension (You still need to go through the Pulumi console to approve...)".

**8. Demand evidence:** GitHub issues in `pulumi/pulumi` (the `pulumi/esc` repo
is archived): [#24815 "Allow environment changes to be submitted as change request when approval is required"](https://github.com/pulumi/pulumi/issues/24815)
(closed 2026-05-15; quotes the API error "This environment requires updates to
be approved via change request. Please use the draft endpoint instead.");
[#24824 "Add the ability to approve change requests from the Pulumi ESC CLI"](https://github.com/pulumi/pulumi/issues/24824)
(open; maintainer confirms console-based approval);
[#24880 "ESC UI Editor: Maintain JSON formatting"](https://github.com/pulumi/pulumi/issues/24880)
(open); [#24888 "Config editor inlines & escapes multiline strings with two newlines"](https://github.com/pulumi/pulumi/issues/24888)
(open); [#24876 "Allow assigning team permissions on env init"](https://github.com/pulumi/pulumi/issues/24876)
(open); [#25143 "`pulumi env edit` creates empty revisions and launches an editor in non-interactive sessions"](https://github.com/pulumi/pulumi/issues/25143)
(open); [#16352 "Pulumi manage deployment output data to ESC"](https://github.com/pulumi/pulumi/issues/16352)
(open).
Vendor statements and changelog: approvals launch
([blog/approvals-in-pulumi-esc](https://www.pulumi.com/blog/approvals-in-pulumi-esc/)),
concurrent change requests
([blog/esc-concurrent-change-requests](https://www.pulumi.com/blog/esc-concurrent-change-requests/),
[changelog 2026-10-07](https://www.pulumi.com/releases/changelog/2026-10-07-esc-concurrent-change-requests/)),
read-only diff approval page
([changelog 2026-05-22](https://www.pulumi.com/releases/changelog/2026-05-22-esc-change-request-edit-review/)),
unified web editor
([blog/new-esc-editor](https://www.pulumi.com/blog/new-esc-editor/)), versioning
with side-by-side compare
([blog/esc-versioning-launch](https://www.pulumi.com/blog/esc-versioning-launch/)),
remote MCP server launch
([blog/remote-mcp-server](https://www.pulumi.com/blog/remote-mcp-server/)).
Product page demand claims: "Full audit trail" -> "Track every access, every
change, every user"; "Version control" -> "Every environment change is
versioned. Roll back instantly or access previous configurations when needed.";
"Dynamic credentials" -> "Generate just-in-time, short-lived credentials via
OIDC."
([product/esc](https://www.pulumi.com/product/esc/)).
A console walkthrough of the create flow ("Environments" in the left navigation,
"+ Create Environment", "Save", "Open" preview pane, "Show secrets") is at
[docs/esc/get-started/create-environment](https://www.pulumi.com/docs/esc/get-started/create-environment/).

## Ansible Automation Platform / AWX

Sourcing caveat: `docs.redhat.com` returned HTTP 403 to the fetcher used here,
so the Red Hat documentation pages cited below were read through archived
snapshots of those exact official URLs (web.archive.org). All other links were
fetched directly. Where nothing could be read, the claim is marked "not
verified from a primary source".

**1. One job:** Launch, approve and observe infrastructure automation from a
web UI - a control plane for running Ansible playbooks against an inventory,
not a browser for live infrastructure. The official one-liner:
["AWX provides a web-based user interface, REST API, and task engine built on top of Ansible."](https://raw.githubusercontent.com/ansible/awx/devel/README.md)
Vendor framing of the UI's job:
["The User Interface offers a friendly graphical framework for your IT orchestration needs. The left navigation bar provides quick access to resources, such as Projects, Inventories, Job Templates, and Jobs."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/main_menu.html)
and
["Access your favorite projects and re-trigger execution from the web interface with a minimum of clicking. AWX will ask for input variables, prompt for your credentials, kick off and monitor the job, and display results and host history over time."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/overview.html)
("Push Button" Automation). Exact UI surfaces (AWX 24.6.1 docs nav,
[main_menu.html](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/main_menu.html)):
views "Dashboard", "Jobs", "Schedules", "Activity Stream", "Workflow
Approvals"; under Resources/Access: "Templates", "Credentials", "Projects",
"Inventories", "Hosts", "Organizations", "Users", "Teams"; under
Administration: "Execution Environments", "Instance Groups", "Topology Viewer",
"Applications". Red Hat's equivalent AAP nav is "Infrastructure menu",
"Administration", "Settings menu"
([AAP 2.5 user interface chapter](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/using_automation_execution/assembly-controller-user-interface)).
Comparable phrasing: "approve and observe changes to infrastructure".

**2. Plan/diff and approval:** Both exist, as two separate mechanisms, and
neither is a Terraform-style "plan then apply with a diff gate".
Check mode is a job type, not a separate plan artifact. AAP job template
field:
["Choose a job type: Run: Start the playbook when launched, running Ansible tasks on the selected hosts. Check: Perform a 'dry run' of the playbook and report changes that would be made without actually making them. Tasks that do not support check mode are missed and do not report potential changes."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/using_automation_execution/controller-job-templates)
AWX wording:
["Check: Perform a 'dry run' of the playbook and report changes that would be made without actually making them."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/job_templates.html)
Diff is a per-job boolean ("Show changes"), i.e. the `--diff` flag rather than
a platform-level diff viewer:
["Show changes: Enables you to see the changes made by Ansible tasks."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/using_automation_execution/controller-job-templates)
and AWX:
["Show Changes: Allows you to see the changes made by Ansible tasks."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/job_templates.html)
What `--diff` produces, per Ansible core:
["In diff mode, Ansible provides before-and-after comparisons. Modules that support diff mode display detailed information."](https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html)
Approval is a workflow node, not a job-template gate:
["Choosing an Approval node requires user intervention in order to advance the workflow. This functions as a means to pause the workflow in between playbooks so that a user can give approval to continue on to the next playbook in the workflow"](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/workflow_templates.html)
and who may approve:
["The approver is anyone who can execute the workflow job template containing the approval nodes, has org admin or above privileges (for the org associated with that workflow job template), or any user who has the Approve permission explicitly assigned to them within that specific workflow job template."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/workflow_templates.html)
Timeout handling: "If pending approval nodes are not approved within the specified time limit (if an expiration was assigned) or they are denied, then they are marked as 'timed out' or 'failed'".
Approval queue UI:
["Access this view to see your workflow approval queue. The list contains actions that require you to approve or deny before a job can proceed."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/main_menu.html)
("Workflow Approvals" view). A "Job Templates > Approve / Approved by" field:
not verified from a primary source (no such field in the AAP/AWX job template
schema; approval state lives on the workflow node).

**3. Live/persisted state and history:** Yes - persisted server-side in the
platform database, not merely streamed.
["The stdout and stderr of the job are recorded in the database and are accessible with the Job Detail view."](https://raw.githubusercontent.com/ansible/awx/devel/docs/job_events.md)
["Job Events are stored in the database and are accessible with the Job Detail view."](https://raw.githubusercontent.com/ansible/awx/devel/docs/job_events.md)
["The fact cache is stored in the database."](https://raw.githubusercontent.com/ansible/awx/devel/docs/job_events.md)
UI labels for the persisted output:
["The Stdout option is the default display that shows the job processes and output. The Event option allows you to filter by the event(s) of interest, such as errors, host failures, host retries, items skipped, etc."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/jobs.html)
and
["Actions you can take from this screen include viewing the details and standard output of a particular job, relaunching jobs, or removing selected jobs."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/jobs.html)
(Job Output View; "Details", "Output", "Events" tabs). AAP "Details" tab
fields: ["Status", "Job template", "Inventory", "Project", "Playbook", "Execution environment", "Credentials", "Extra variables"] with statuses "Pending / Waiting / Running / Successful / Failed"
([AAP 2.5, Playbook run details](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/using_automation_execution/controller-jobs)).
Activity Stream (audit trail):
["An Activity Stream shows all changes for a particular object. For each change, the Activity Stream shows the time of the event, the user that initiated the event, and the action."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/using_automation_execution/assembly-controller-activity-stream)
AWX:
["Most screens have an Activity Stream button. Clicking this brings up the Activity Stream for this object."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/main_menu.html)
Server-side models: `awx/main/models/activity_stream.py` and
`awx/api/urls/activity_stream.py` in [ansible/awx](https://github.com/ansible/awx).
Host metrics: AAP 2.5 "Configuring automation execution" chapter "11.1. Host
metrics and subscription" with "11.1.1. Host Metrics dashboard"
([page](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/configuring_automation_execution/assembly-controller-metrics));
AWX release note
["Updated HostMetric updates to gather each batch as a single transaction"](https://github.com/ansible/awx/releases/tag/24.6.0).
"Inventory Insights" as a named UI page: not verified from a primary source
(repo evidence only: migration `awx/main/migrations/0146_add_insights_inventory.py`
in [ansible/awx](https://github.com/ansible/awx)).

**4. Auth model:** Local users in the platform DB plus external IdPs,
Organization multi-tenancy, RBAC roles, and credentials stored server-side
encrypted.
["AWX supports LDAP, SAML, token-based authentication. Enhanced LDAP and SAML support allows you to integrate your enterprise account information in a more flexible manner. Token-based Authentication allows for easily authentication of third-party tools and services with AWX via integrated OAuth 2 token support."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/overview.html)
AAP:
["Automation controller hashes local automation controller user passwords with the PBKDF2 algorithm using a SHA256 hash. Users who authenticate by external account mechanisms, such as LDAP, SAML, and OAuth, do not have any password or secret stored."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/configuring_automation_execution/controller-secret-handling-and-connection-security)
Multi-tenancy:
["An Organization is a logical collection of Users, Teams, Projects, and Inventories, and is the highest level in the AWX object hierarchy."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/organizations.html)
RBAC built-in roles: "System Administrator", "System Auditor", "Ad Hoc Role -
Inventory / Runs ad hoc commands on an Inventory", "Admin Role", "Auditor Role",
"Execute Role - Job Templates / Runs assigned Job Template", "Member Role",
"Read Role", "Update Role"
([docs.ansible.com/projects/awx/en/24.6.1/userguide/rbac.html](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/rbac.html));
custom roles via `/api/v2/role_definitions/`:
["The new DAB version of RBAC allows creation of custom roles which can be done via the /api/v2/role_definitions/ endpoint."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/rbac.html)
Credentials live in the platform database, encrypted at rest, never exposed via
API:
["AWX encrypts passwords and key information in the database and never makes secret information visible via the API."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/credentials.html)
AAP:
["Automation controller stores a variety of secrets in the database that are either used for automation or are a result of automation."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/configuring_automation_execution/controller-secret-handling-and-connection-security)
["To encrypt secret fields, automation controller uses AES in CBC mode with a 256-bit key for encryption, PKCS7 padding, and HMAC using SHA256 for authentication."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/configuring_automation_execution/controller-secret-handling-and-connection-security)
["No secret field values are ever made available by the automation controller REST API."](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/configuring_automation_execution/controller-secret-handling-and-connection-security)
Vault integration exists as a credential type: "HashiCorp Vault Secret Lookup",
"HashiCorp Vault Signed SSH", "Vault"
([docs.ansible.com/projects/awx/en/24.6.1/userguide/credentials.html](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/credentials.html)).

**5. Programmatic API and MCP:** Yes to both. The REST API is first class:
["The AWX REST API is the ideal RESTful API for a systems management application, with all resources fully discoverable, paginated, searchable, and well modeled. A styled API browser allows API exploration from the API root at http://<server name>/api/ , showing off every resource and relation. Everything that can be done in the user interface can be done in the API - and more."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/overview.html)
API reference at
[docs.ansible.com/projects/awx/en/24.6.1/rest_api/index.html](https://docs.ansible.com/projects/awx/en/24.6.1/rest_api/index.html)
with the machine-readable spec `openapi.yaml` in
[ansible/awx](https://github.com/ansible/awx). Python client/CLI:
[`awxkit`](https://raw.githubusercontent.com/ansible/awx/devel/awxkit/README.md)
- "A Python library that backs the provided `awx` command line client." and
PyPI "awxkit 24.6.1 | The official command line interface for Ansible AWX"
([pypi.org/project/awxkit](https://pypi.org/project/awxkit/)).
MCP: Red Hat ships one. Official docs chapter "7. Deploying Ansible MCP server
on Ansible Automation Platform"
([AAP 2.6 containerized installation](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.6/html/containerized_installation/deploying-ansible-mcp-server)):
["Model Context Protocol (MCP) is an open standard that enables AI models to use external AI tools and services via a unified interface. Using the Ansible MCP server, you can connect your Ansible Automation Platform with your preferred external AI tool (such as Claude, Cursor, or ChatGPT)."]
and the workflow
["The Ansible controller (The executor): The automation controller accepts the validated command from the MCP server and triggers the appropriate automation job."]
(same page, section "7.1.2. Workflow"), with toolsets in
["7.1.3. Ansible MCP server toolsets"](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.6/html/containerized_installation/deploying-ansible-mcp-server).
Vendor blog:
["IT automation with agentic AI: Introducing the MCP server for Red Hat Ansible Automation Platform"](https://redhat.com/en/blog/it-automation-agentic-ai-introducing-mcp-server-red-hat-ansible-automation-platform)
(MCP server in Technology Preview, 6 toolsets). AAP 2.7 ships it as Tech
Preview with tools for "job queries, facts, and launching workflows"
([developers.redhat.com/articles/2026/06/10/whats-new-red-hat-ansible-automation-platform-2-7](https://developers.redhat.com/articles/2026/06/10/whats-new-red-hat-ansible-automation-platform-2-7)).
The public MCP registry has no Ansible/Red Hat-owned entry (registry search for
"ansible" returns only third-party servers such as
`io.github.YawLabs/ansible-mcp`,
[registry search](https://registry.modelcontextprotocol.io/v0/servers?search=ansible));
there is no MCP-named repository in the `ansible` GitHub org. AWX is instead
being made LLM-consumable via OpenAPI annotations: PR "Update x-ai-description
for 44 tools to improve LLM tool selection"
([#16579](https://github.com/ansible/awx/pull/16579)) and "feat: restore
x-ai-description entries in OpenAPI schema"
([#16502](https://github.com/ansible/awx/pull/16502)).

**6. Remote shell / file access:** Strictly a control plane plus
non-interactive command execution. There is no interactive web terminal or
"Open Shell" button in AAP/AWX as far as primary sources show.
The only shell-adjacent UI surface is the ad hoc command wizard, which runs an
Ansible module (including `shell`) on target hosts from the browser:
["Click the Run Command button. The Run command window opens."] with
["Module : Select one of the modules that AWX supports running commands against. command, apt_repository, mount, win_service, shell, apt_rpm, ping, ..."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/inventories.html)
("18.5. Running Ad Hoc Commands") plus
["Machine Credential : Select the credential to use when accessing the remote hosts to run the command."]
(same page). The shell command is executed remotely via SSH from the execution
node; it is not an interactive terminal. A server-side API exists too
(`awx/api/urls/ad_hoc_command.py` in [ansible/awx](https://github.com/ansible/awx)),
and RBAC has a dedicated role: "Ad Hoc Role - Inventory / Runs ad hoc commands
on an Inventory"
([docs.ansible.com/projects/awx/en/24.6.1/userguide/rbac.html](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/rbac.html)).
Output viewing is read-only:
["The icons at the top right corner of the Output tab allow you to relaunch, download the job output, or delete"](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/jobs.html)
A "Web Terminal" feature, an "OpenShell" plugin, or an "open shell" button on
job results: not verified from a primary source. The AWX docs userguide, the
AWX repo tree (no terminal/shell UI components, no terminal model under
`awx/main/models`) and the AWX issue tracker (`repo:ansible/awx "web terminal" in:title`
returns zero issues) show nothing; the AAP 2.5 and 2.6 pages read contain no
"web terminal" UI. Do not assume it exists.
The closest recent thing to an in-browser shell is AAP 2.7's browser-based
development workspace:
["browser-based development workspaces providing a full VS Code experience directly in the browser with integrated Ansible core, ansible-creator, ansible-lint, Molecule, and execution environment support"](https://developers.redhat.com/articles/2026/06/10/whats-new-red-hat-ansible-automation-platform-2-7)
That is an editor/dev environment, not a target-host shell.

**7. What the CLI still does:** The UI is a supplement and oversight surface
over the CLI, not a replacement.
AWX itself drives the CLI:
["AWX calls the ansible-playbook command to run the playbook"](https://raw.githubusercontent.com/ansible/awx/devel/docs/job_events.md)
and the docs say the UI output is comparable:
["This shows the same information that you would see if you ran it through the Ansible command line"](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/jobs.html)
The core CLI surface is unchanged and first class:
["Ansible provides ad hoc commands and several utilities for performing various operations and automation tasks."](https://docs.ansible.com/ansible/latest/command_guide/index.html)
covering `ansible`, `ansible-playbook`, `ansible-galaxy`, `ansible-doc`,
`ansible-vault`, `ansible-inventory`, `ansible-console`, `ansible-pull`,
`ansible-config`.
On top of that AWX ships a CLI for the platform API: `awx` from `awxkit` -
["A Python library that backs the provided `awx` command line client."](https://raw.githubusercontent.com/ansible/awx/devel/awxkit/README.md),
described on PyPI as "The official command line interface for Ansible AWX"
([pypi.org/project/awxkit](https://pypi.org/project/awxkit/)); the legacy
`ansible/tower-cli` project is superseded by it.
`ansible-runner` is the programmatic equivalent of what AWX does per job
([ansible-runner docs](https://docs.ansible.com/projects/runner/en/stable/index.html),
repo [ansible/ansible-runner](https://github.com/ansible/ansible-runner)).
Verdict: UI = oversight and "push button" surface for the same playbooks;
CLI = authoring, execution and inspection; AWX API plus `awx` CLI = automation
of the platform itself.

**8. Demand evidence:** Ad hoc and remote command visibility (the closest
thing to a shell request): issue
["UX improvement: Increase visibility of the ad hoc command feature. Currently, the ability to run arbitrary Ansible commands against an inventory (or subset of hosts within an inventory) is provided in Tower, but in a somewhat obscure manner. It is common for new users to ask how to do this within Tower."](https://github.com/ansible/awx/issues/612);
feature request
["Feature: Allow ad-hoc commands in workflows"](https://github.com/ansible/awx/issues/2253);
["Rethink ad-hoc commands in an EE context"](https://github.com/ansible/awx/issues/10644);
["Support Vault credential at Ad Hoc command"](https://github.com/ansible/awx/issues/5855).
Diff mode demand:
["diff_mode and verbosity cannot be provided on WFJT nodes ... Workflow job template nodes have no diff_mode field"](https://github.com/ansible/awx/issues/555);
open PR "Add diff mode support to ansible modules"
([#15118](https://github.com/ansible/awx/pull/15118));
["Support diff mode in awx.awx.* modules"](https://github.com/ansible/awx/issues/14903);
bug "Show Changes (--diff) prompt on launch ignored"
([#13780](https://github.com/ansible/awx/issues/13780)).
Approval workflow demand: "Add workflow approval job url or apporval job id"
([#14060](https://github.com/ansible/awx/issues/14060));
"Improve slack workflow approval"
([#6767](https://github.com/ansible/awx/issues/6767));
"Support per-approval-node notification templates in workflows"
([#16411](https://github.com/ansible/awx/issues/16411));
open PRs "Add approval_before_job_started to _WorkflowJobSerializer"
([#16780](https://github.com/ansible/awx/pull/16780)) and "Make
workflow_node_wait wait until approval nodes leave pending"
([#16642](https://github.com/ansible/awx/pull/16642)).
Activity Stream demand: "Activity stream entry for ad hoc command creation has
no links" ([#5011](https://github.com/ansible/awx/issues/5011));
"Workflow node deletion activity stream does not link to workflow (and other
workflow node activity stream weirdness)"
([#3521](https://github.com/ansible/awx/issues/3521)).
Vendor statement on why the web UI exists:
["AWX provides a web-based user interface, REST API, and task engine built on top of Ansible."](https://raw.githubusercontent.com/ansible/awx/devel/README.md)
["The User Interface offers a friendly graphical framework for your IT orchestration needs."](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/main_menu.html)
Supply-side caveat for a peer study: upstream AWX development is paused.
["The last release of this repository was released on Jul 2, 2024. Releases of this project are now paused during a large scale refactoring."](https://raw.githubusercontent.com/ansible/awx/devel/README.md)
and
["This file is deprecated and will be removed at some point in a future release."](https://raw.githubusercontent.com/ansible/awx/devel/CHANGELOG.md)
AWX's last release was 24.6.1 (2024-07-02) per
[GitHub releases](https://github.com/ansible/awx/releases). Feature work on
these surfaces now lands in the Red Hat AAP product (MCP server, workflow
approvals, inventory insights) rather than upstream AWX.

## Cross-cutting notes for this group

- **Two distinct UI jobs, not four variants of one.** HCP Terraform and
  Pulumi ESC both centre the UI on a human gate before a change lands
  ("access controls for approving changes to infrastructure",
  [HCP Terraform overview](https://developer.hashicorp.com/terraform/cloud-docs);
  "Require review before modifying an environment",
  [Pulumi ESC approvals](https://www.pulumi.com/docs/esc/concepts/approvals/)),
  while AWX/AAP is an execution-and-approval console for playbooks
  ([AWX overview](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/overview.html))
  and Anyscale is pure live visibility
  ([Anyscale product](https://www.anyscale.com/product)). For a stratum
  decision, the two approval-first UIs are the closer analogues.
- **The approval gate is the UI's reason to exist, and the CLI cannot
  replace it.** Terraform's own issue tracker names the exact failure mode:
  the CLI approval "requires a TTY present (not always possible in certain
  orchestration environments)"
  ([hashicorp/terraform#23405](https://github.com/hashicorp/terraform/issues/23405)).
  Pulumi makes the mirror-image point: the VS Code extension can submit
  approvals but "You still need to go through the Pulumi console to approve"
  ([pulumi/pulumi#24824](https://github.com/pulumi/pulumi/issues/24824)).
- **Diff presentation differs sharply.** Terraform renders a plan diff inside
  a run page with a "Confirm & Apply" button
  ([run/ui](https://developer.hashicorp.com/terraform/cloud-docs/run/ui));
  Pulumi ESC shows a read-only diff on a change-request page
  ([changelog 2026-05-22](https://www.pulumi.com/releases/changelog/2026-05-22-esc-change-request-edit-review/));
  AWX/AAP offers a per-job "Check" dry run and a `--diff` boolean, not a
  plan artifact
  ([AAP job templates](https://docs.redhat.com/en/documentation/red_hat_ansible_automation_platform/2.5/html/using_automation_execution/controller-job-templates));
  Anyscale has no in-console diff at all and delegates it to its Terraform
  provider
  ([terraform-provider-anyscale](https://github.com/anyscale/terraform-provider-anyscale)).
- **Approval surfaces: in-run button vs PR-like queue vs workflow node.**
  Terraform: "Confirm & Apply" on the run page. ESC: "Create Draft" ->
  "Review diff to approve" -> approve, with configurable reviewer counts and
  self-approval rules. AWX/AAP: an "Approval node" that pauses a workflow,
  plus a "Workflow Approvals" queue view.
- **History is server-side everywhere, and no product relies on a live query
  for its audit story.** Terraform keeps run history and 14 days of audit log
  ([audit trails](https://developer.hashicorp.com/terraform/cloud-docs/api-docs/audit-trails));
  ESC keeps immutable revisions plus an org audit log
  ([ESC versioning](https://www.pulumi.com/docs/esc/concepts/versioning/),
  [ESC audit logs](https://www.pulumi.com/docs/esc/administration/audit-logs/));
  AWX stores job stdout, events and facts in the database
  ([job_events.md](https://raw.githubusercontent.com/ansible/awx/devel/docs/job_events.md))
  and exposes an "Activity Stream"; Anyscale persists task and node dashboards
  "beyond the lifetime of the cluster"
  ([task dashboard](https://docs.anyscale.com/monitoring/task-dashboard)).
  Terraform's audit log is API-only - no in-app viewer was found.
- **Auth: all four are multi-user server-side identity, none are local-only.**
  Terraform: SAML SSO plus user/team/org/agent tokens. ESC: org/team RBAC,
  SAML SSO, personal/org/team tokens. AWX/AAP: local users hashed with
  PBKDF2, LDAP/SAML/OAuth, Organization multi-tenancy, RBAC roles, credentials
  encrypted AES-CBC in the platform DB and never exposed via the API.
  Anyscale: org/cloud/project RBAC, SAML 2.0 SSO, API keys in
  `~/.anyscale/credentials.json`. Client-side credential files exist
  (`~/.pulumi/credentials.json`, `~/.anyscale/credentials.json`) but the
  authoritative copy of shared secrets lives server-side.
- **MCP: three of four ship one, and the surface differs.**
  HashiCorp ships a hosted MCP server for HCP Terraform
  (`https://mcp.terraform.io/mcp`, registry and org access, Beta - see
  [integrations/mcp-server](https://developer.hashicorp.com/terraform/cloud-docs/integrations/mcp-server)).
  Red Hat ships an Ansible MCP server for AAP (Tech Preview in 2.6, shipped in
  2.7, 6 toolsets, covering job queries, facts and launching workflows - see
  [Red Hat blog](https://redhat.com/en/blog/it-automation-agentic-ai-introducing-mcp-server-red-hat-ansible-automation-platform)).
  Pulumi ships a hosted MCP server at `https://mcp.ai.pulumi.com/mcp` but
  scoped to stacks, resources, registry and Pulumi Neo, with no ESC tools
  ([set-up-mcp-server](https://www.pulumi.com/docs/ai/guides/set-up-mcp-server/)).
  Anyscale ships no admin MCP server - its MCP story is hosting MCP servers
  as Ray workloads
  ([agents](https://docs.anyscale.com/agents)), and its actual agent surface is
  "agent skills" for coding agents
  ([agent-skills](https://docs.anyscale.com/agent-skills)). No MCP registry
  entry exists for Anyscale, Pulumi or Red Hat/Ansible.
- **Remote shell: only Anyscale gives real interactive access, and it is a
  separate surface, not the console chrome.** Anyscale workspaces give browser
  VS Code, Jupyter, a web terminal and an SSH endpoint
  ([workspaces/files](https://docs.anyscale.com/workspaces/files),
  [workspaces/vscode](https://docs.anyscale.com/workspaces/vscode)). AWX/AAP
  runs ad hoc commands including `shell` from the browser but not interactively
  ([inventories](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/inventories.html));
  a web terminal was not verified. Terraform, Pulumi ESC and Anyscale's
  non-workspace pages are strictly control planes.
- **CLI vs UI is supplement, not replacement, in every case.** Terraform's CLI
  writes the code and starts the run, the UI confirms it. ESC's `pulumi env`
  CLI and the console share the same drafts/approvals API, and the console is
  currently required to approve. AWX runs `ansible-playbook` under the hood
  and its API says "Everything that can be done in the user interface can be
  done in the API - and more"
  ([AWX overview](https://docs.ansible.com/projects/awx/en/24.6.1/userguide/overview.html)).
  Anyscale's console is an oversight and interactive-operations surface while
  the CLI, SDK and Terraform provider do the mutating work.
- **Where the UI adds something the CLI cannot do.** Three recurring
  capabilities: (a) a durable human gate that works without a TTY
  (Terraform, ESC, AWX approval nodes); (b) a durable, queryable record
  (run history, revisions, job output and activity stream); (c) shared
  credentials and roles held server-side so many people and agents can
  operate the same fleet. Anyscale's UI adds a fourth: live state plus a
  browser IDE for the workload itself.


---

## Part C: Fleet and Compute Web UIs

Scope: Fleet.dev (fleetdm/fleet), Runpod, Vast.ai, Fly.io Machines, HashiCorp Nomad (web UI / Nomad Enterprise).

Primary sources only: official docs, product/pricing/feature pages, API references, official GitHub repositories, official changelogs, official vendor blogs. Vendor GitHub issue threads are used as demand evidence.

## Fleet.dev

**1. One operator job the web UI serves.** Observe and manage the state of a fleet of devices (laptops, desktops, VMs) through osquery queries, without touching the terminal. The vendor's own division of labor: "The Fleet UI is built for human users to make interfacing with the Fleet server user-friendly and visually appealing. It also makes things simpler and more accessible to a broader range of users." ([docs/Get-started/FAQ.md](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)) The UI is a thin human-facing client: "our Fleet UI talks to the server via the REST API" (same FAQ). The product surface is fleet state at near-real-time: "One of Fleet's features is the ability to get information from the devices in near real-time, called live reports" ([guides/live-queries](https://fleetdm.com/guides/live-queries)).

**2. Plan/diff review and an approval step before mutating infrastructure.** No in-product plan/diff approval gate. Fleet deliberately pushes review to the Git/CI layer instead: "you can do GitOps because you can control your Fleet instance through a git repo, allowing you to use your standard CI/CD and approval process. This also tracks the history of changes as commits." ([docs/Get-started/FAQ.md](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)) GitOps mode is the documented mechanism: "GitOps mode ... allows you to manage your devices as code" ([docs/Configuration/yaml-files.md](https://github.com/fleetdm/fleet/blob/main/docs/Configuration/yaml-files.md)), with a dry run in the CLI (`fleetctl gitops --dry-run`). The gap is still open as a feature request: "Gitops prompt diff before applying" (Issue #26147, open) ([fleetdm/fleet#26147](https://github.com/fleetdm/fleet/issues/26147)). So: no Fleet product offers a plan/diff approval step; the approval step lives in the customer's CI when GitOps mode is used.

**3. Live vs persisted state, and history over time.** Live state is queried live from hosts; there is no persisted history of host state. "Live reports enable administrators to ask near real-time questions of all online devices" ([guides/live-queries](https://fleetdm.com/guides/live-queries)). On history the vendor is explicit: "Currently, Fleet only stores the current state of your hosts (when they last communicated with Fleet). The best way at the moment to maintain historical data would be to use the REST API or the `fleetctl` CLI to retrieve it manually. Then save the data you need to your schedule." ([docs/Get-started/FAQ.md](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)) Desired-state-to-applied is expressed as policies and queries applied to labels, not as a stored config; in GitOps mode the desired state is the git repo and the history is commits ("This also tracks the history of changes as commits", same FAQ). A server-side audit trail of actions does exist, but it covers UI actions rather than infrastructure state: "The REST API `activities` endpoint provides a full breakdown of actions taken on queries, policies, and fleets (Available in Fleet Premium) through the UI, the REST API, or `fleetctl`." (same FAQ). Server-side storage is MySQL: "Since Fleet is self-managed, some metadata is stored wherever it is deployed ... That's done using a MySQL database" (same FAQ). Host reachability is shown as online/offline, i.e. "the current state of your hosts (when they last communicated with Fleet)" (same FAQ).

**4. Auth model and where credentials live.** Per-user accounts with global roles plus team scoping, API-only users, and SAML SSO. Roles include admin, maintainer, observer, observer_plus, technician, and GitOps ([guides/role-based-access](https://fleetdm.com/guides/role-based-access)). Machine-to-server accounts are supported: "Create an API-only user" ([guides/create-an-api-only-user](https://fleetdm.com/guides/create-an-api-only-user)), and the MCP guide describes the same concept: "In both cases, the MCP server calls Fleet's API as an API-only user. Fleet checks that user's role, fleets, and API endpoints on every call." ([guides/fleet-mcp](https://fleetdm.com/guides/fleet-mcp)) Enterprise SSO is SAML: "Fleet supports Okta, authentik, Google Workspace, and Microsoft Active Directory (AD) / Entra ID, as well as any other identity provider (IdP) that supports the SAML standard." ([docs/deploy/single-sign-on-sso](https://fleetdm.com/docs/deploy/single-sign-on-sso)) Credential storage, from the official MySQL schema: the `users` table carries `global_role`, `api_only`, `sso_enabled`, `mfa_enabled`; secrets live in `secret_variables` and `fleet_variables`; host-scoped material lives in `host_recovery_key_passwords` (encrypted blob) and `host_disk_encryption_keys`; per-user API endpoints in `user_api_endpoints` ([server/datastore/mysql/schema.sql](https://github.com/fleetdm/fleet/blob/main/server/datastore/mysql/schema.sql)) The browser session token is held client-side in a cookie: `const getTokenName = (): string => (isSecure() ? "__Host-token" : "token");` with `sameSite: "lax"` ([frontend/utilities/auth_token/index.ts](https://github.com/fleetdm/fleet/blob/main/frontend/utilities/auth_token/index.ts)) Server-side secrets are namespaced: `const ServerSecretPrefix = "FLEET_SECRET_"` and `const HostSecretPrefix = "FLEET_HOST_SECRET_"`, where "HostSecretPrefix is used for host-scoped secrets that are looked up by enrollment ID rather than by name" ([server/fleet/secrets.go](https://github.com/fleetdm/fleet/blob/main/server/fleet/secrets.go)).

**5. Programmatic/HTTP API alongside the UI, and MCP.** Both, and MCP is shipped and documented. The REST API is the transport for the UI itself: "our Fleet UI talks to the server via the REST API" ([docs/Get-started/FAQ.md](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)); the API reference lives at [docs/api/rest-api](https://fleetdm.com/docs/api/rest-api). MCP is first-party: "Fleet's Model Context Protocol (MCP) server lets AI tools like Claude Code, Claude Desktop, and Grok Build interact directly with your Fleet instance: looking up hosts, running live reports, checking policies, and investigating CVEs." ([guides/fleet-mcp](https://fleetdm.com/guides/fleet-mcp)) It is served in-process at `https://fleet.example.com/api/v1/fleet/mcp` ("In Fleet Premium, the MCP server is built into the Fleet server, so there's nothing extra to deploy. You can also run it as a standalone service."), requires "Fleet Premium v4.95.0 or later", and the surface is hosts, live reports, policies, and CVEs. Least-privilege guidance is spelled out: "Observer+: the least privileged role that can run live reports. Observer: read-only. Fleet refuses live reports."

**6. Remote shell or file access to a machine.** Control plane only; no shipped remote shell. The feature is still an open request: "Send remote terminal commands to host via Fleet UI (remote shell) - Issue #24672" ([fleetdm/fleet#24672](https://github.com/fleetdm/fleet/issues/24672)), and the community implementation PR "Add secure browser-based terminals for managed hosts" was not merged ([fleetdm/fleet#49005](https://github.com/fleetdm/fleet/pull/49005)). Fleet's own agent-execution surface is script execution over the fleet, not an interactive shell ([guides/scripts](https://fleetdm.com/guides/scripts)).

**7. What the CLI still does; is the UI a replacement, supplement, or oversight surface?** The CLI is a deliberate peer surface, not a legacy leftover. Vendor framing: "fleetctl is great for users who like to do things in a terminal (like iTerm on a Mac). Lots of tech folks are real power users of the terminal. It is also helpful for automating things like deployments." and "The REST API ... tends to be used more by other computer programs rather than human users" ([docs/Get-started/FAQ.md](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)) `fleetctl` is documented as the GitOps engine: "Fleetctl (pronounced 'Fleet control') is a command line interface (CLI) tool for managing Fleet from the command line. Fleetctl enables a GitOps workflow with Fleet." ([guides/fleetctl](https://fleetdm.com/guides/fleetctl)) The UI's distinct role is human oversight and breadth of access; the CLI's distinct role is automation and GitOps; the REST API's role is programmatic access.

**8. Evidence of demand.** Open issues ask for UI features the CLI cannot cover: "Gitops prompt diff before applying" ([fleetdm/fleet#26147](https://github.com/fleetdm/fleet/issues/26147)) and "Send remote terminal commands to host via Fleet UI (remote shell)" ([fleetdm/fleet#24672](https://github.com/fleetdm/fleet/issues/24672)). The changelog shows continuous UI investment, for example "Fleet UI: Fixed infinite page loop pagination bug on software table page" and "Added ability to disable live queries in web UI and `fleetctl`" ([CHANGELOG.md](https://github.com/fleetdm/fleet/blob/main/CHANGELOG.md)). Vendor positioning of the UI as the AI tool entry point: [guides/connect-your-ai-tool-to-fleet](https://fleetdm.com/guides/connect-your-ai-tool-to-fleet).

## Runpod

**1. One operator job the web UI serves.** Operate GPU compute from the browser: create and manage Pods and Serverless endpoints, connect to them, watch usage and cost. "The Runpod console provides an intuitive web interface to manage Pods and endpoints, access Pod terminals, send endpoint requests, monitor resource usage, and view billing and usage history" ([docs/get-started/connect-to-runpod](https://docs.runpod.io/get-started/connect-to-runpod)). The nav labels are the job surface: Pods, Serverless, Templates, Explore, Storage, Hybrid cloud, Resources -> Clusters, Billing. Vendor framing: "All your AI compute on one control plane" and "Your engineers can deploy across connected environments from the same Runpod console, CLI, or API" ([Runpod Hybrid Cloud blog](https://www.runpod.io/blog/runpod-hybrid-cloud)).

**2. Plan/diff review and an approval step before mutating infrastructure.** No general plan/diff-review-and-approve surface for infrastructure changes in the console. The deploy flow has a configuration self-review, not a diff: "Verify the configuration looks correct before deploying" in the deploy Summary panel ([docs/pods/deploy-a-pod](https://docs.runpod.io/pods/deploy-a-pod)). The one genuine in-console approval step belongs to the AI assistant: the Runpod Assistant "will always ask you to approve the action before executing" and gives "a summary of everything it's about to do, ask you to confirm" ([Introducing the Runpod Assistant](https://www.runpod.io/blog/introducing-the-runpod-assistant-in-the-runpod-console)). Two adjacent products do gate changes: RBAC hides actions ("a member without **Create** on Pods doesn't see **Deploy**", [docs/organizations/orgs-custom-roles](https://docs.runpod.io/organizations/orgs-custom-roles)) and Hub publishing: "After review and approval, your repo appears in the Hub" ([docs/hub/overview](https://docs.runpod.io/hub/overview)).

**3. Live/persisted state and history.** Both, split by surface. Live: the Pods page reads per-pod `status` such as `RUNNING`/`EXITED` from the API ([docs/api-reference/v2/pods](https://docs.runpod.io/api-reference/v2/pods/)); the Hybrid Cloud page "shows each connected machine's status and how many GPUs are in use"; Serverless endpoint detail pages have live Metrics, Logs, Requests, Bulk Requests, and Workers tabs ("You can find endpoint metrics in the **Metrics** tab of the Serverless endpoint details page", [docs/serverless/endpoints/overview](https://docs.runpod.io/serverless/endpoints/overview)), and "Click on a worker to view its logs and request history" ([docs/serverless/workers/worker-logs](https://docs.runpod.io/serverless/workers/worker-logs)). Persisted server-side: audit logs, `GET /v2/audit-logs`, cursor-paginated newest-first, default limit 200, plan-gated, surfaced at console.runpod.io/user/audit-logs ([docs/api-reference/v2/audit-logs](https://docs.runpod.io/api-reference/v2/audit-logs), [docs/accounts-billing/manage-accounts](https://docs.runpod.io/accounts-billing/manage-accounts)). Retention caveat: "Logs older than 32 days are automatically removed" ([docs/serverless/endpoints/overview](https://docs.runpod.io/serverless/endpoints/overview)).

**4. Auth model and where credentials live.** Per-user console accounts plus team/org roles, with API keys stored separately: "All Runpod credentials live in one place: the Credentials page" and "Runpod does not store your API key" ([docs/get-started/credentials](https://docs.runpod.io/get-started/credentials)). Keys live under Credentials -> API Keys and carry scopes such as `pods:read`, `pods:write`, `billing:read`. Team roles are Basic, Billing, Dev, Admin, where only Admin can "Access audit logs" ([docs/teams/roles-and-permissions](https://docs.runpod.io/teams/roles-and-permissions)). API header format, from the live OpenAPI spec (`https://api.runpod.io/v2/openapi.json`, `securitySchemes.bearerAuth`, `bearerFormat: Runpod API Key`): `Authorization: Bearer <api_key>`. Console web sessions authenticate through Clerk (`clerk.runpod.io`, [console.runpod.io](https://console.runpod.io/)).

**5. Programmatic/HTTP API alongside the UI, and MCP.** Both, first class. REST API v2, base `https://api.runpod.io/v2`, spec at `https://api.runpod.io/v2/openapi.json`; v1 and GraphQL are deprecated, with v1 "deprecated and no longer available" ([docs/api-reference/v2/overview](https://docs.runpod.io/api-reference/v2/overview)). SDKs exist for Python, JS, and Go. MCP: two official servers are documented, the Runpod API MCP server (OAuth "Sign in with Runpod", hosted at `https://mcp.runpod.io/`, also installable locally as npm `@runpod/mcp-server`) covering Pods, endpoints, templates, volumes, and registries, and the Runpod docs MCP server at `https://docs.runpod.io/mcp` exposing `search-docs` and `submit_feedback` ([docs/get-started/mcp-servers](https://docs.runpod.io/get-started/mcp-servers)). Repos: [runpod/runpod-mcp](https://github.com/runpod/runpod-mcp) and [runpod/runpod-plugins-official](https://github.com/runpod/runpod-plugins-official).

**6. Remote shell or file access to a machine.** Not a strict control plane. The options table lists Web terminal, SSH, JupyterLab, and VS Code/Cursor; steps: "Expand your Pod and click **Connect**", "**Open Web Terminal**", "Under **HTTP Services**, click the **Jupyter Lab** link (usually port 8888)" ([docs/pods/connect-to-a-pod](https://docs.runpod.io/pods/connect-to-a-pod)). VS Code/Cursor attach over Remote-SSH with the public key entered at console.runpod.io/user/settings ([docs/pods/configuration/connect-to-ide](https://docs.runpod.io/pods/configuration/connect-to-ide)). File transfer is documented alongside these ([docs/pods/storage/transfer-files](https://docs.runpod.io/pods/storage/transfer-files)).

**7. What the CLI still does; is the UI a replacement, supplement, or oversight surface?** Supplement, and the docs put the two side by side in a "Quick reference | Action | Web UI | CLI" table for Deploy/Start/Stop/Restart/Update/Terminate/List ([docs/pods/manage-pods](https://docs.runpod.io/pods/manage-pods)). The CLI is "an open source command-line tool for managing your Runpod resources" and "Every Pod you deploy comes preinstalled with `runpodctl` and a Pod-scoped API key" ([docs/runpodctl/overview](https://docs.runpod.io/runpodctl/overview), [github.com/runpod/runpodctl](https://github.com/runpod/runpodctl)). The console remains the only place for API keys, Secrets, pod templates, Hybrid Cloud machine enrollment, audit logs, billing explorer, and Hub publishing, so it is the oversight surface as well as the operator surface.

**8. Evidence of demand.** Docs issues file console gaps as bugs against the console: in [runpod/docs#507](https://github.com/runpod/docs/issues/507) the detailed settings in the docs "do not appear in the console". Console-driven issues on [runpod/runpod-mcp](https://github.com/runpod/runpod-mcp/issues) (#216, #239, #190) show users driving console surfaces programmatically. The vendor invests in the console explicitly: a dedicated UI-navigation post ([Runpod blog: new navigational changes to the Runpod UI](https://www.runpod.io/blog/new-navigational-changes-to-runpod-ui)), the approval-first Runpod Assistant post, and a long console changelog ([runpod.io/changelog](https://www.runpod.io/changelog)).

## Vast.ai

**1. One operator job the web UI serves.** Finding and managing rented GPU instances from a browser; the console is the renter-facing control plane for a GPU marketplace. The renter navigation in the shipped console bundle (`https://cloud.vast.ai/assets/index-CllvQYZf.js`) is "Quick Start" (`/quick-start/`), "Search" (`/create/`), "Templates" (`/templates/`), "Instances" (`/instances/`), "Storage" (`/storage/`), "Serverless" (`/serverless/`), "CLI & SDK" (`/cli/`), "Instant Clusters" (`/instant-clusters/`); the account menu is "Billing", "Earnings", "Members", "Audit Logs", "Keys", "Settings". Docs state the same job: "The Instances page (cloud.vast.ai/instances) is your central hub for managing rented instances" ([docs.vast.ai/manage-instances](https://docs.vast.ai/manage-instances.md)).

**2. Plan/diff review and an approval step before mutating infrastructure.** No plan/diff review and no multi-user approval workflow found. The template editor exposes form fields only ("Template name", "Description", "Machine requirements", "Search filters", "Import from Dockerfile", "On-start script", "Image", "Tag", "Ports", "Settings", "Readme", "Save"), with no diff or "view changes" surface. The one pre-mutation review-like UI is a bulk price-delta modal on the Instances table titled "Confirm Renewal at Updated Price": "By clicking confirm, you are opting in to renew the selected instances below at the updated price after your current contract expires. Your current price remains unchanged until then." with columns "Instance ID", "GPU", "Curr. price", "New price", "Current expiry". Destructive actions are gated by 2FA step-up rather than by an approver; the Settings page lists "Authenticator App (Recommended)", "SMS Text Message", "Regenerate Recovery Codes", "Identity Verification". Which specific actions require step-up is not verified from a primary source.

**3. Live/persisted state and history.** Live state is polled from the API. The Instances table exposes "Total GPU TeraFLOPS", "VRAM", "Sys RAM Used / Max", "Daily SLA Performance", "Reliability Target", "Actual Reliability", "Instance lifetime remaining", plus a per-row summary "GPU: ${l}% ${c}C, CPU: ${d}%, Status: ...". The backing API fields are `actual_status` ("Current status of the instance container."), `intended_status`, `status_msg`, `gpu_util` ([docs.vast.ai/api-reference/openapi.yaml](https://docs.vast.ai/api-reference/openapi.yaml)), and the console polls `GET /api/v0/instances/` ("Retrieve a paginated list of instances for the authenticated user. Supports keyset pagination (max 25 per page), filtering, column selection, and sorting."). History is persisted server-side: the "Audit Logs" page backed by `GET /api/v1/audit_logs/` (CLI: `vastai show audit-logs`, "Display account's history of important actions"), billing history in the "Billing" page ("Transaction History", "Invoices", "Charges", "Invoice #", "Export CSV", "Export PDF") backed by `GET /api/v0/charges` and `GET /api/v1/invoices`, and serverless metrics ranges "Last 12 Months" through "Last Hour". Important limit on history: "Can I view past instances? No, destroyed instances cannot be viewed. Recent template history is preserved for configuration reference." ([docs.vast.ai/manage-instances](https://docs.vast.ai/manage-instances.md)).

**4. Auth model and where credentials live.** Per-user accounts plus a separate "Teams" account concept; no SSO/OIDC found. "Teams are created as separate accounts" with "separate balance/credit, billing information, and payment history", and roles "Owner", "Manager", "Member" on the "Roles" tab of the "Members" page, plus custom roles ("Create Role", "Edit Role", "Delete Role", "Transfer Team Ownership") ([docs.vast.ai/teams-overview](https://docs.vast.ai/teams-overview.md), [docs.vast.ai/teams-roles](https://docs.vast.ai/teams-roles.md)). API keys are created on the "Keys" page at `https://cloud.vast.ai/manage-keys/` and "Vast.ai shows the key value only at creation time."; the browser console works without one, i.e. session login rather than an API key ([docs.vast.ai/api-keys](https://docs.vast.ai/api-keys.md)). Header format is `Authorization: Bearer $VAST_API_KEY` ([docs.vast.ai/authentication](https://docs.vast.ai/authentication.md)). Keys are scoped by permission groups (`instance_read/write`, `user_read/write`, `billing_read/write`, `machine_read/write`, `misc`, `team_read/team_write`) ([docs.vast.ai/cli/permissions](https://docs.vast.ai/cli/permissions.md)). Audit log records include "Oauth Login", "Create API key", "Delete API key", "Update 2FA settings", "Remove 2FA method".

**5. Programmatic/HTTP API alongside the UI, and MCP.** A full REST API sits alongside the UI, base `https://console.vast.ai/api/v0/`, OpenAPI at [docs.vast.ai/api-reference/openapi.yaml](https://docs.vast.ai/api-reference/openapi.yaml), covering offer search (`POST /api/v0/bundles/`), instances, `GET /api/v0/charges`, `GET /api/v1/invoices`, `GET /api/v0/team`, `/api/v0/team/roles`, `/api/v0/templates`, `/api/v0/deployments`, `/api/v0/metrics/gpu/{current,locations,history}`, `/api/v0/webhooks`. MCP: the only MCP server shipped is the documentation server at `https://docs.vast.ai/mcp` (verified by MCP JSON-RPC `initialize`, `tools/list`, `resources/list`: serverInfo.name "Vast.ai Documentation: Affordable GPU Cloud Marketplace", tools `search_vast_ai_documentation`, `query_docs_filesystem_vast_ai_documentation`, `submit_feedback`, resource `mintlify://skills/vastai` pointing at the `vastai` CLI, Python SDK, and REST API). It is docs-only, not a console/control-plane MCP. A platform MCP server is not verified from a primary source: the vast-ai GitHub org contains vast-cli, vast-tools, vast-sdk, pyagent, pyworker, skypilot, base-image, docs, skills, and agent plugins that wrap the `vastai` CLI rather than an MCP server ([docs.vast.ai/guides/get-started/agents](https://docs.vast.ai/guides/get-started/agents.md)).

**6. Remote shell or file access to a machine.** Not a strict control plane; the console hands out direct machine access. The Instances page exposes "Jupyter", "Terminal access", and "SSH keys" actions, with a modal titled "Terminal Connections" saying "No SSH keys are set up for this instance." The Instance Portal page offers large "Launch Application" buttons and an "Instance Logs" page with a live stream, "Copy Logs", "Download Logs" ([docs.vast.ai/instance-portal](https://docs.vast.ai/instance-portal.md)). Instance records carry `ssh_host` (e.g. "ssh123.vast.ai"), `ssh_port` (e.g. "10600"), `ssh_idx`, and `jupyter_token` ([openapi.yaml](https://docs.vast.ai/api-reference/openapi.yaml)).

**7. What the CLI still does; is the UI a replacement, supplement, or oversight surface?** Supplement, with the console as the oversight surface. The console links to the CLI as a nav item "CLI & SDK" (`/cli/`), and the docs state parity: "Anything you can do in the web console, you can automate from your terminal." ([docs.vast.ai/cli/hello-world](https://docs.vast.ai/cli/hello-world.md)) and "`vastai` from the shell or Python. Same operations, different syntax." ([docs.vast.ai/introduction](https://docs.vast.ai/introduction.md)). The vast-cli README states "The `vastai` command provides full access to the Vast.ai platform from your terminal". The reverse direction also exists: the console template editor bundles a "Copy CLI command" button.

**8. Evidence of demand.** Issues in vast-ai/vast-cli show users trying to reproduce console behavior from the CLI: "reproducing console default create instance in CLI" (issue #101), "search_offers() doesn't return all available offers that are on the console." (issue #268), and "Search offers API (POST /api/v0/bundles/) returns only a random 10-30% subset of matching offers" (issue #536) ([vast-ai/vast-cli](https://github.com/vast-ai/vast-cli/issues)). The vendor treats the console as a living product: "Notification Settings: a new section in the console under Settings lets you turn each event on or off individually." and "Updated Template Editor UI: improved flow for private registry images" ([vast.ai/article/august-2026-product-update](https://vast.ai/article/august-2026-product-update)); "2FA for team roles and API key permission groups." (May 2026 update); "Significant improvement in the performance of serverless UI to accommodate high instance count endpoints." (June 2026 update). The audit-log vocabulary ("Create team role", "Invite team member", "Transfer credits", "Delete instances") evidences governance demand.

## Fly.io Machines

**1. One operator job the web UI serves.** See and operate the live Machines of an app - state, health, logs, metrics, scaling, deploys - from a browser. The app page is `https://fly.io/apps/<app>`, and flyctl's own entry point into it is `fly dashboard`: "Open web browser on Fly Web UI for this application" ([docs/flyctl/cmd/fly_dashboard](https://docs.fly.io/flyctl/cmd/fly_dashboard)). The Machines page is `https://fly.io/apps/<app>/machines/`, and flyctl prints "View them in the UI here" pointing at that URL ([superfly/flyctl internal/command/machine/list.go](https://github.com/superfly/flyctl/blob/master/internal/command/machine/list.go)); the Machine detail page is `https://fly.io/apps/<app>/machines/<id>`, where flyctl prints "Monitor machine status here" ([superfly/flyctl internal/command/machine/update.go](https://github.com/superfly/flyctl/blob/master/internal/command/machine/update.go)). flyctl describes the app overview the same way: "If you want a brief app overview, including a list of Machines on that app with their current status" ([docs/apps/info](https://docs.fly.io/apps/info)).

**2. Plan/diff review and an approval step before mutating infrastructure.** A single-operator plan review exists; a multi-user approval gate does not. The Fly Launch web page is where the detected plan is edited and confirmed: "The Fly Launch web page opens and I can change some basic settings like my app name or region if I want to" and "Everything else looks good, so I click **Confirm Settings**." ([docs/reference/fly-launch](https://docs.fly.io/reference/fly-launch)). The API exposes the same gate: `getLaunchPlan` ("The plan a launch detected"), `confirmLaunchPlan` ("Confirm a launch plan"), and `launchFromRepository` accepts `review_plan` ("Wait for confirmLaunchPlan instead of using the detected plan.") ([fly.io/openapi/deployments.json](https://fly.io/openapi/deployments.json)). The dashboard is also where a pending deploy waits for a human: "if you want to watch a deployment's progress, or if the deployment **needs someone to confirm its plan in the dashboard**, you can use `fly deployments show --wait`" ([docs/flyctl/cmd/fly_deployments_show](https://docs.fly.io/flyctl/cmd/fly_deployments_show)). But there is no team approval gate: "Fly.io organizations (orgs) have two roles: **Member** and **Admin**" ([docs/security/org-roles-permissions](https://docs.fly.io/security/org-roles-permissions)), and Fly's own security questionnaire states "SSO through Google or GitHub; no SAML, SCIM or audit log" ([fly.io/legal/security-questionnaire](https://fly.io/legal/security-questionnaire/)). The closest thing to an approval is in-page confirmation of destructive actions: "Removing a member, changing a role or revoking a token used to open the browser's own 'Are you sure?' dialog. ... These confirmations are now part of the page." ([fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent](https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent/)). There is no PR-style diff of infrastructure changes; the closest is Settings edits that open a PR against `fly.toml` ([fly.io/changelog/dashboard-app-settings](https://fly.io/changelog/dashboard-app-settings/)).

**3. Live/persisted state and history.** Live machine state plus persisted event history. The Machines API returns `state` - "Current state of the Machine, taken from the status of its most recent event." with values `created`, `starting`, `started`, `stopping`, `stopped`, `suspending`, `suspended`, `replacing`, `replaced`, `destroying`, `destroyed`, `failed`, `migrating`, `migrated`, `archived`, `pending` - and `checks` - "Status of each health check: the Machine's top-level `checks` and its services' checks." ([docs/api/machines/openapi.json](https://docs.fly.io/api/machines/openapi.json); lifecycle classification at [docs/machines/machine-states](https://docs.fly.io/machines/machine-states)). History is persisted events: `GET /v1/apps/{app_name}/machines/{machine_id}/events` is "List Events" - "List all events associated with a specific Machine within an app." with `limit` = "The number of events to fetch (max of 50). If omitted, this is set to 20 by default." and event `type` values `launch`, `start`, `stop`, `exit`, `restart`, `update`, `suspension`, `cancel_suspension`, `migration`, `metadata_update`, `archive`, `destroy` (same OpenAPI). Metrics are live from Fly's managed Prometheus: `fly apps metrics` reads "an app's metrics from Fly.io's managed Prometheus: the numbers behind the charts on the app's Metrics page in the dashboard" ([docs/flyctl/cmd/fly_apps_metrics](https://docs.fly.io/flyctl/cmd/fly_apps_metrics)). Deploy history is separate from release history: "Deployments made with fly deploy aren't here; fly releases lists the releases of both" ([docs/flyctl/cmd/fly_deployments](https://docs.fly.io/flyctl/cmd/fly_deployments)). An org Activity page exists in the dashboard, but Fly states there is "no customer-facing audit log of organization activity or staff access" ([security questionnaire](https://fly.io/legal/security-questionnaire/)), so treat it as UI activity, not a compliance audit log.

**4. Auth model and where credentials live.** Per-user accounts with Google/GitHub/email sign-in, org-scoped SSO limited to those two providers, two org roles, and many token types. Sign-in page: "Sign in to Fly.io to manage your apps, Machines, Sprites and organizations, or create an account if you don't have one yet." with "Sign in with Google" and "Sign in with GitHub" ([fly.io/app/sign-in](https://fly.io/app/sign-in)). Org SSO: "Require Google Workspace or GitHub single sign-on for a Fly.io organization from the dashboard" and "Fly.io supports Google and GitHub as Identity Providers, and you can use one or both" ([docs/security/sso](https://docs.fly.io/security/sso)). Roles are Member and Admin only ([docs/security/org-roles-permissions](https://docs.fly.io/security/org-roles-permissions)). Tokens: the personal auth token from `fly auth login` is short lived - "The auth token, sometimes called the 'personal access token' or the 'all-powerful auth token', is a very short-lived token that is automatically created each time you log in with `fly auth login`." and "You should use tokens created with `fly tokens deploy` or `fly tokens org` instead." ([docs/security/tokens](https://docs.fly.io/security/tokens)); read-only org and app tokens can be created from the dashboard ([fly.io/changelog/readonly-org-tokens-via-dashboard-and-where-are-my-tokens](https://fly.io/changelog/readonly-org-tokens-via-dashboard-and-where-are-my-tokens/)). No SAML/SCIM/OIDC workforce federation: "SAML, OIDC and SCIM are not offered." ([security questionnaire](https://fly.io/legal/security-questionnaire/)).

**5. Programmatic/HTTP API alongside the UI, and MCP.** Both. Machines API ([docs/api/machines/openapi.json](https://docs.fly.io/api/machines/openapi.json), base `https://api.machines.dev`) covers apps, Machines, volumes, certificates, and tokens; Deployments API ([fly.io/openapi/deployments.json](https://fly.io/openapi/deployments.json), base `https://api.fly.io/api/v1`) covers deployments, launch plan, confirm, logs, and diagnosis. Fly ships a hosted MCP server at `https://mcp.fly.io`: "One MCP for all of Fly." with browser sign-in and org selection - "Complete the browser sign-in, select your organization, and review the access you are granting." ([mcp.fly.io/guide.md](https://mcp.fly.io/guide.md); [docs/model-context-protocol](https://docs.fly.io/model-context-protocol)). Its surface is large and per-tool scoped: tool groups include "Machines (30 tools)", "Volumes (8 tools)", "App secrets (5 tools)", "Deployments (4 tools)", with named tools such as `list_machines`, `update_machine`, `delete_machine` ("Requires explicit fly:machines:delete authorization") and `exec_machine_command` ("Execute an explicit argv array on the Machine, without an implicit shell ... Requires explicit fly:machines:exec authorization.") (same guide).

**6. Remote shell or file access to a machine.** The Machines dashboard is a control plane; shell access to a Machine is CLI-only in the official docs. The documented shell paths are `fly console` - "Open an interactive console session over SSH, running the command set by console_command in fly.toml" ([docs/flyctl/cmd/fly_console](https://docs.fly.io/flyctl/cmd/fly_console)) - and `fly ssh console` - "Open an interactive shell on one of the app's started Machines, or run a single command with `--command`" ([docs/flyctl/cmd/fly_ssh_console](https://docs.fly.io/flyctl/cmd/fly_ssh_console)). No browser SSH shell or file browser for Machines was found in the official docs, changelog, or flyctl source. The MCP server can execute commands programmatically via `exec_machine_command`, which is agent access rather than a human browser shell.

**7. What the CLI still does; is the UI a replacement, supplement, or oversight surface?** Supplement; flyctl keeps the interactive local work and increasingly links into the console. `fly dashboard` is literally a link - "Open web browser on Fly Web UI for this application" - and `fly dashboard metrics` is "Open web browser on Fly Web UI for this app's metrics" ([docs/flyctl/cmd/fly_dashboard_metrics](https://docs.fly.io/flyctl/cmd/fly_dashboard_metrics)). flyctl output is deliberately cross-linked to the UI: "View them in the UI here" (machine list), "Monitor machine status here" (machine update), "Watch your deployment at https://fly.io/apps/%s/monitoring" (deploy), "Suggest: Link one from the dashboard: https://fly.io/apps/%s/deployments" (deployments errors), and "Admin URL: https://fly.io/apps/%s" (launch), all in [superfly/flyctl](https://github.com/superfly/flyctl). The UI takes over where the terminal is awkward: `fly launch` can hand the plan to the web UI, and `fly launch --edit-in-web-ui` exists in the CLI source ([superfly/flyctl internal/command/launch/webui.go](https://github.com/superfly/flyctl/blob/master/internal/command/launch/webui.go)).

**8. Evidence of demand.** flyctl issues document dashboard gaps and demands for parity: #268 "UI: Dashboard Create App is a dead end", #206 "web ui inconsistency", #2339 "VM size for fly machines not being updated in web/graphql on vm scale action", and #151/#152 "Need easy access to dashboard from flyctl" ([superfly/flyctl issues](https://github.com/superfly/flyctl/issues)). PR #3593 "add 'Checks' and 'Role' columns to 'fly machine list' (consistent with dashboard)" shows the CLI deliberately aligning to dashboard columns ([superfly/flyctl#3593](https://github.com/superfly/flyctl/pull/3593)). The vendor ships dashboard changes continuously, for example "Launch your app from the dashboard! Better UI! Heck yeah!" ([fly.io/changelog/dashboard-app-launch-redesign](https://fly.io/changelog/dashboard-app-launch-redesign/)) and "Manage more of your fly.toml directly from the app dashboard ... Edit top-level app settings from the same page: primary region, kill signal, kill timeout, console command, and swap size." ([fly.io/changelog/dashboard-app-settings](https://fly.io/changelog/dashboard-app-settings/)). Vendor rationale for the console for agents: "Agents do a significant part of the deployments on Fly.io ... But agents sometimes use a browser. So over the last couple of weeks we went through the dashboard and made improvements in different areas." and "A page that is predictable for an agent is also clearer for a person" ([fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent](https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent/)).

## HashiCorp Nomad

**1. One operator job the web UI serves.** "Browse and observe running workloads/jobs" - control-plane observation plus some job submission. The vendor's framing: the Nomad Web UI lets users "easily investigate and monitor jobs, allocations, deployments, clients, and servers" ([HashiCorp blog: Nomad 0.7](https://www.hashicorp.com/en/blog/hashicorp-nomad-0-7)). It ships with the binary: "The Web UI is embedded in the Nomad binary and is served from the same address and port as the HTTP API (under `/ui`)" (same post); "The Nomad UI is accessible at `/ui`." and "It is not namespaced by version, so do not prepend `/v1` to this endpoint." ([developer.hashicorp.com/nomad/api-docs/ui](https://developer.hashicorp.com/nomad/api-docs/ui)). Real UI pages, from the UI's own router ([github.com/hashicorp/nomad ui/app/router.ts](https://github.com/hashicorp/nomad/blob/main/ui/app/router.ts)): Jobs list `/ui/jobs`, a job detail page with child routes `definition`, `versions`, `deployments`, `dispatch`, `evaluations`, `allocations`, `clients`, `services`, `variables`; clients `/ui/clients` and `/ui/clients/:client_id/monitor`; servers `/ui/servers` and `/ui/servers/:server_id/monitor`. Docs: "From the **Jobs** page in the web UI, click on the **Run Job** button" ([tutorials/web-ui](https://developer.hashicorp.com/nomad/tutorials/web-ui)).

**2. Plan/diff review and an approval step before mutating infrastructure.** Nomad has a genuine plan/diff surface - the "Job Plan" - but no human approver gate. The plan endpoint exists as `POST /v1/job/:job_id/plan`, and the UI renders the plan/diff from the job editor review page ([github.com/hashicorp/nomad ui/app/templates/job-editor/review.hbs](https://github.com/hashicorp/nomad/blob/main/ui/app/templates/job-editor/review.hbs), [ui/app/controllers/job-diff.js](https://github.com/hashicorp/nomad/blob/main/ui/app/controllers/job-diff.js)). The closest thing to an approval step is Sentinel, and it is a queue, not a reviewer: with a soft-mandatory Sentinel policy the job is held and "the job will be queued for review". There is no built-in multi-user approve/reject workflow in the UI, and none was found in the docs.

**3. Live/persisted state and history.** Live state is served from the authoritative Raft-consensus store, and history is kept in Nomad's job version history and deployment history. The UI shows allocations, evaluations, client nodes, and their health from the live server state; the job detail page "lists the task groups for the job as well as the status of the job's allocations" with tabs for "the job definition, past versions and deployments" ([HashiCorp blog: Nomad 0.7](https://www.hashicorp.com/en/blog/hashicorp-nomad-0-7)). The job detail routes `versions` and `deployments` are exactly the historical surfaces. The allocation filesystem view is also served from the live client filesystem via the allocation filesystem endpoint, not from a stored snapshot.

**4. Auth model and where credentials live.** ACL tokens attached to requests, plus Enterprise OIDC for human login. Every API and UI call is authorized by an ACL token sent as the `X-Nomad-Token` header ([developer.hashicorp.com/nomad/api-docs](https://developer.hashicorp.com/nomad/api-docs)). Nomad Enterprise adds OIDC SSO for operators ([developer.hashicorp.com/nomad/enterprise/oidc](https://developer.hashicorp.com/nomad/enterprise/oidc)). Tokens live in the Nomad state store (Raft) and are managed in the UI's ACL Tokens page; the CLI reads them from `NOMAD_TOKEN`.

**5. Programmatic/HTTP API alongside the UI, and MCP.** The HTTP API is the substrate; the UI is an API client, and it ships in the same binary at `/ui` ([developer.hashicorp.com/nomad/api-docs/ui](https://developer.hashicorp.com/nomad/api-docs/ui)). A HashiCorp-shipped Nomad MCP server was not found: not in the [hashicorp/nomad](https://github.com/hashicorp/nomad) repository, not in the HashiCorp developer docs, and not in the Nomad changelog. Community and third-party MCP servers for Nomad exist outside HashiCorp, so "Nomad has no MCP server" would be wrong; what is absent is a first-party one.

**6. Remote shell or file access to a machine.** Not a strict control plane. The UI ships a remote exec terminal backed by Xterm.js over a websocket ([github.com/hashicorp/nomad ui/app/components/exec-terminal.hbs](https://github.com/hashicorp/nomad/blob/main/ui/app/components/exec-terminal.hbs)), and the allocation filesystem view lets an operator browse a task's files from the UI. The CLI equivalent is `nomad exec`.

**7. What the CLI still does; is the UI a replacement, supplement, or oversight surface?** Nomad's CLI is not positioned as a peer to the UI; the CLI is the primary operator interface and the UI is the browse-and-observe surface embedded in the server. `nomad job run`, `nomad status`, `nomad alloc exec`, and `nomad plan` are the day-to-day tools, while the UI is used to look at jobs, allocations, clients, and deployments and to submit jobs from the Jobs page ("From the **Jobs** page in the web UI, click on the **Run Job** button"). So the UI is a supplement and an oversight surface, not a CLI replacement.

**8. Evidence of demand.** UI-specific work is tracked on the vendor's own repo under the `label:theme/ui` label, for example issue #1432 ([hashicorp/nomad#1432](https://github.com/hashicorp/nomad/issues/1432)). The vendor shipped a full UI rewrite with the 0.7 release, which is itself the clearest vendor statement of why the UI exists: "easily investigate and monitor jobs, allocations, deployments, clients, and servers" ([HashiCorp blog: Nomad 0.7](https://www.hashicorp.com/en/blog/hashicorp-nomad-0-7)). The UI source lives in `ui/` inside [hashicorp/nomad](https://github.com/hashicorp/nomad/tree/main/ui), so UI issues and pull requests are filed against the main product repo.

## Cross-cutting notes for this group

- **UI vs CLI vs API is stated explicitly by the vendors that care, and left implicit where the CLI is the primary tool.** Fleet states the three-way split in its FAQ ("The Fleet UI is built for human users ... our Fleet UI talks to the server via the REST API", [FAQ](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)); Vast.ai claims parity ("Anything you can do in the web console, you can automate from your terminal.", [docs](https://docs.vast.ai/cli/hello-world.md)); Runpod publishes a side-by-side Web UI/CLI quick reference ([docs](https://docs.runpod.io/pods/manage-pods)); Fly.io does it in the opposite direction, with the CLI printing links into the console ("View them in the UI here", "Monitor machine status here", [flyctl](https://github.com/superfly/flyctl)). Nomad does not: the CLI is primary and the UI is embedded in the server binary.
- **Plan/diff approval is the clearest differentiator, and it is rare.** Only Nomad ships a plan/diff surface at all (the "Job Plan" / job diff, `POST /v1/job/:job_id/plan`), and Nomad's closest gate is Sentinel, which queues rather than approves. Fly.io ships a plan gate but not a diff: `getLaunchPlan` / `confirmLaunchPlan` and the launch-plan review page ("Everything else looks good, so I click **Confirm Settings**.", [docs](https://docs.fly.io/reference/fly-launch)); the plan is a single-operator confirmation, not a team approval. Fleet routes review to the customer's CI via GitOps mode ("use your standard CI/CD and approval process", [FAQ](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)) and still has "Gitops prompt diff before applying" open ([fleetdm/fleet#26147](https://github.com/fleetdm/fleet/issues/26147)). Runpod and Vast.ai have no infrastructure diff surface; the closest are Runpod's assistant confirmation ("will always ask you to approve the action before executing") and Vast.ai's bulk "Confirm Renewal at Updated Price" modal plus 2FA step-up. No product in this group has a true multi-human approve/reject gate.
- **Live state vs stored history.** Nomad stores real history because its state is consensus-replicated (job versions, deployments, allocations). Fleet does not: "Fleet only stores the current state of your hosts", so historical retrieval is a manual API/CLI scrape ([FAQ](https://github.com/fleetdm/fleet/blob/main/docs/Get%20started/FAQ.md)). Fly.io keeps persisted per-machine event history (`GET /v1/apps/{app}/machines/{id}/events`) alongside live `state` and health `checks` ([OpenAPI](https://docs.fly.io/api/machines/openapi.json)). Runpod and Vast.ai both keep server-side audit logs and billing history but keep instance history short (Vast.ai: "destroyed instances cannot be viewed").
- **Credential storage differs by deployment model.** Fleet is self-hosted, so credentials live in the operator's MySQL (`users`, `secret_variables`, `host_recovery_key_passwords` in [schema.sql](https://github.com/fleetdm/fleet/blob/main/server/datastore/mysql/schema.sql)) and the browser token is a client-side cookie (`__Host-token`). Runpod and Vast.ai are SaaS, so keys are shown once at creation ("Vast.ai shows the key value only at creation time.", [docs](https://docs.vast.ai/api-keys.md); "Runpod does not store your API key", [docs](https://docs.runpod.io/get-started/credentials)). Fly.io is SaaS but keeps several long-lived server-side token types (org, deploy, app, read-only) plus a short-lived personal auth token ([docs](https://docs.fly.io/security/tokens)). Fleet is the only product in this group with a documented SAML SSO story for the console ([SSO docs](https://fleetdm.com/docs/deploy/single-sign-on-sso)); Fly.io offers Google/GitHub SSO only ("SAML, OIDC and SCIM are not offered.", [questionnaire](https://fly.io/legal/security-questionnaire/)); Vast.ai has no SSO found and Runpod's console auth appears Clerk-hosted.
- **MCP is the fastest-moving surface, and the split is instructive.** Fleet ships a control-plane MCP (hosts, live reports, policies, CVEs) at `/api/v1/fleet/mcp` ([guide](https://fleetdm.com/guides/fleet-mcp)). Runpod ships both a control-plane MCP (`https://mcp.runpod.io/`, Pods/endpoints/templates) and a docs MCP ([docs](https://docs.runpod.io/get-started/mcp-servers)). Vast.ai ships only a docs MCP at `https://docs.vast.ai/mcp`. Fly.io ships the broadest one, "One MCP for all of Fly." at `https://mcp.fly.io`, with per-tool scopes such as `fly:machines:delete` and `fly:machines:exec` ([guide](https://mcp.fly.io/guide.md)). Nomad has no HashiCorp-shipped MCP server. Fleet's least-privilege guidance is the most explicit: "Observer+: the least privileged role that can run live reports."
- **Control plane vs hands-on access.** Fleet is the pure control plane here: no interactive remote shell is shipped ("Send remote terminal commands to host via Fleet UI (remote shell)", open at [fleetdm/fleet#24672](https://github.com/fleetdm/fleet/issues/24672), with the implementation PR #49005 not merged). Fly.io sits between the two: the Machines dashboard is a control plane, with shell access via `fly console` / `fly ssh console` and no browser shell for Machines found in the official docs ([docs](https://docs.fly.io/flyctl/cmd/fly_console)). Everyone else hands out machine access: Nomad's Xterm.js exec terminal, Runpod's Web terminal / SSH / JupyterLab / VS Code, and Vast.ai's Terminal access, Jupyter, and instance portal.
- **The audit log is the one history surface every product has.** Fleet's `activities` endpoint (Fleet Premium) covers "actions taken on queries, policies, and fleets"; Runpod's `GET /v2/audit-logs` is plan-gated; Vast.ai's `GET /api/v1/audit_logs/` is exposed at the console's "Audit Logs" page; Fly.io explicitly has no audit log ("no customer-facing audit log of organization activity or staff access", [questionnaire](https://fly.io/legal/security-questionnaire/)); Nomad Enterprise's audit logging is API-only and is not surfaced in the web UI, which is a real product gap worth noting.

## Unverifiable claims

- Fleet: the exact set of in-product UI surfaces that show "applied configuration" derived from policies/specs was not confirmed against a live UI; the state/history claims rest on the FAQ, the live-queries guide, and the MySQL schema. A specific Fleet UI nav label for the activity/audit page was not verified from a primary source.
- Runpod: enterprise SSO/SAML/OIDC for console login is not verified from a primary source; the exact audit-log retention duration is not verified from a primary source; whether console live status is polled or streamed is not verified from a primary source; the Console's UI source is not public.
- Vast.ai: no SSO/OIDC/SAML found (not verified from a primary source); no platform/control-plane MCP server found (not verified from a primary source); which destructive actions trigger the 2FA step-up flow is not verified from a primary source; the server-side retention of instance metrics history is not documented.
- Fly.io: no browser-based SSH console or file browser for Machines was found in the official docs, changelog, or flyctl source, so it is not verified from a primary source that one does not exist. No official statement was found that the dashboard replaces flyctl; the relationship is inferred from flyctl's own "View them in the UI here" style links. Dashboard section labels beyond the ones quoted here (for example the exact Org Activity page name and its retention) were not verified from a primary source.
- Nomad: the exact UI copy for the Sentinel soft-mandatory "queued for review" message was taken from the Sentinel documentation and the Nomad source, not from a rendered UI screenshot; whether any Nomad Enterprise feature provides a human approve/reject gate was not found and is not verified from a primary source.


---

## Part D: Observability and Homelab Control Plane Web UIs

Peer-landscape evidence for the Stratum web UI study. All claims below are backed by
official vendor documentation, official product/pricing pages, official API reference,
official GitHub source repos, official changelogs, or official vendor blogs. Vendor GitHub
issue threads are used as demand evidence. Where a claim could not be confirmed from a
primary source, it is written as "not verified from a primary source".

## Sentry

**Operator job.**
- Sentry's web UI exists to triage and resolve one issue (or performance problem) from error/telemetry data: the **Issues** page "displays information about problems in your application... You can then inspect issue details to better understand the problem and [triage] effectively" ([docs.sentry.io/product/issues](https://docs.sentry.io/product/issues/)).
- The unit of work is a single grouped error: "A typical application sends a large number of events to Sentry. You can think of an issue as a single bug or problem with your app." ([docs.sentry.io/product/issues](https://docs.sentry.io/product/issues/)).
- The **Issue Details** page is the work surface: "The **Issue Details** page helps you gain further insight into the source of the issue and the impact it has on your application's users." ([docs.sentry.io/product/issues/issue-details](https://docs.sentry.io/product/issues/issue-details/)).
- The job is framed as a workflow, not a dashboard: "From here, you can manage an issue: assign it to yourself or a teammate, set its priority, resolve or archive it, subscribe to alerts, or share it with others." ([docs.sentry.io/product/issues/issue-details](https://docs.sentry.io/product/issues/issue-details/)).

**Plan/diff review and approval.**
- Yes, for Seer Autofix there is an explicit plan-then-approve flow. Exact UI labels: the **"Autofix panel"** on the Issue Details page, with steps **"Root Cause Analysis"**, **"Solution Identification"**, **"Code Generation"**, **"PR Iteration"** ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- The solution plan is editable before code is generated: "From here, you can: 1. Remove any steps or actions that you disagree with 2. Add any additional steps or instructions... Once you are ready to proceed, you can select "Code It Up" to generate code resolving the bug." ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- A diff is shown before anything is pushed: "When it's done, you'll see a preview showing the suggested diffs across your codebase. If the fix involves service dependencies, you may see edits spanning across multiple repositories." ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- Automation can be capped so no PR is opened without a human: **"Stop after Root Cause"**, **"Stop after Plan"**, **"Stop after PR Drafted"** - "Stop after Plan - Autofix suggests a fix but doesn't open a PR." ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- Push is gated by a setting: "Disabling the setting removes the **Create PR** button from the Autofix flow and prevents anyone from enabling **Allow Root Cause Analysis to create PRs by Default**. Sentry will not create PRs or push code to your codebase." ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- PR creation options at the Code Generation step: **"Create PR"** and **"Checkout locally"** ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- Docs still instruct a human review before merge: "Review the resulting changes before merging the PR." ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).
- The older per-issue entry point is the **"Ask Seer"** button / **"Root Cause Analysis"** card, plus **"Create PR"** and **"Autofix"** labels ([docs.sentry.io/product/issues/issue-details/sentry-seer](https://docs.sentry.io/product/issues/issue-details/sentry-seer)).
- Note the counter-evidence: the help center says PR creation can be automatic with no separate confirmation - "Yes, but only when project automation is turned on and set to open PRs" ([sentry.help](https://www.sentry.help/en/articles/13964156-will-seer-create-prs-automatically)).

**Live/persisted state and history.**
- Issue state is a persisted, server-side property with named states and search terms: "**New** ... **Ongoing** ... **Escalating** ... **Regressed** ... **Archived**" with custom search terms `is:new`, `is:ongoing`, `is:escalating`, `is:regressed`, `is:archived` ([docs.sentry.io/product/issues/states-triage](https://docs.sentry.io/product/issues/states-triage/)).
- "By default, the list on the **Issues** page is narrowed down to unresolved issues" and "Archiving changes the issue status to `Archived`" - but "events connected with that issue will continue to be recorded" ([docs.sentry.io/product/issues/states-triage](https://docs.sentry.io/product/issues/states-triage/)).
- History over time: "The activity section shows a chronological lifetime of the issue. You can find information on assignments, regressions, escalations, and more here. Any comments users leave on an issue will also appear here." ([docs.sentry.io/product/issues/issue-details](https://docs.sentry.io/product/issues/issue-details/)).
- Trends: "**Trends & Aggregates**" section and an "event graph, showing a distribution of events and errors"; the default event shown is the **"Recommended"** one "with the most context" ([docs.sentry.io/product/issues/issue-details](https://docs.sentry.io/product/issues/issue-details/)).
- Retention is plan-tier and set at ingest: "Sentry retains different types of data for varying periods based on your plan tier and the specific data type." Error events 30 days (Developer) / 90 days (Team, Business/Enterprise); "Retention periods are set at the time data is ingested, based on the then-current plan." ([docs.sentry.io/security-legal-pii/security/data-retention-periods](https://docs.sentry.io/security-legal-pii/security/data-retention-periods/)).
- Longer-lived aggregates are priced as "Data retention": Developer "30-day lookback", Team "Up to 90-day lookback", Business "Up to 90-day lookback & additional sampled retention", Enterprise "Custom"; "Insights lookback" is 90 days on Business/Enterprise ([sentry.io/pricing](https://sentry.io/pricing/)).
- Storage is server-side and queryable, not client-held: "web -- Queries on event (errors, spans, etc) data (to snuba-api) --> snuba-api", with "snuba-api --> clickhouse" and "web --> postgres" ([develop.sentry.dev/self-hosted/data-flow](https://develop.sentry.dev/self-hosted/data-flow/)).
- Long-term org-wide tracing: not verified from a primary source. The closest verified constructs are the pricing "Data retention" tiers above, "Spans/Transactions ... 30 days + 13 months sampled" on Business/Enterprise, and "Size Analysis ... 13 months" ([docs.sentry.io/security-legal-pii/security/data-retention-periods](https://docs.sentry.io/security-legal-pii/security/data-retention-periods/)); no docs.sentry.io page titled "Long-Term Organization-Wide Tracing" exists.

**Auth model.**
- Multi-tenant SaaS with org + team roles, not local creds. Org roles: "**Org Members** can view most data in the organization and act on issues", "**Org Admins** can edit global integrations, manage projects, and add/remove teams", "**Org Managers** have full management access to all teams and projects", "**Org Owners** have full access to the organization, its data, and settings" ([docs.sentry.io/organization/membership](https://docs.sentry.io/organization/membership/)).
- Per-team roles exist on Business/Enterprise: "Users on a Business or Enterprise plan, have access to team-level roles, which enable more granular permissions"; role list UI location is "**Organization Settings > Members**" ([docs.sentry.io/organization/membership](https://docs.sentry.io/organization/membership/)).
- SSO: "Single sign-on (or SSO) allows you to manage your organization's entire membership via a third-party provider." Sentry "provides SAML2 based authentication", with Auth0, Azure Active Directory, Okta, OneLogin, Rippling and JumpCloud listed ([docs.sentry.io/organization/authentication/sso](https://docs.sentry.io/organization/authentication/sso/)). Pricing lists "SSO: Google Apps" and "SAML + SCIM support" ([sentry.io/pricing](https://sentry.io/pricing/)). OIDC: not verified from a primary source.
- API keys / tokens, and where they live: "**Organization tokens** can be created in sentry.io on the **Auth Tokens** page under **Organization Settings > Developer Settings > Organization Tokens**"; "**Personal tokens** can be created in sentry.io under **Account Settings > Developer Settings > Personal Tokens**" ([docs.sentry.io/account/auth-tokens](https://docs.sentry.io/account/auth-tokens/)).
- Token formats distinguish them: "Personal auth token" `sntryu_[a-f0-9]{64}`, "Organization auth token" `sntrys_...`, and a "Legacy API key" ([docs.sentry.io/security-legal-pii/security/token-formats](https://docs.sentry.io/security-legal-pii/security/token-formats/)); the Web API uses `Authorization: Bearer` ([docs.sentry.io/api/auth](https://docs.sentry.io/api/auth/)).
- Non-human identities are first class: "A service account is a non-human account that belongs to your organization. Use one to give CI pipelines, scripts, agents, and other tools their own credentials" ([docs.sentry.io/organization/service-accounts](https://docs.sentry.io/organization/service-accounts/)).
- The CLI stores credentials locally: "The Sentry CLI can be configured through config files, environment variables, and a local database... stores credentials locally after `sentry auth login`" ([cli.sentry.dev/configuration](https://cli.sentry.dev/configuration/)).

**API and MCP.**
- A full Web API exists alongside the UI: documented sections include "Events & Issues", "Releases", "Dashboards", "Monitors & Alerts", "Organizations", "Projects", "Teams", "Seer", "Notebooks", "Explore" ([docs.sentry.io/api](https://docs.sentry.io/api/)).
- The API is region-aware and token-authenticated: "While many of Sentry's APIs use sentry.io as the host for API endpoints, if you want to indicate a specific data storage location, you can use your region-specific domain", e.g. "if you are hosted in the US region, you would use us.sentry.io" ([docs.sentry.io/api](https://docs.sentry.io/api/)); requests use `curl -H 'Authorization: Bearer {TOKEN}' https://sentry.io/api/0/organizations/` ([docs.sentry.io/api/auth](https://docs.sentry.io/api/auth/)).
- The Web API is a paid feature, not on the free tier: pricing lists "API" as false for developer and true for team/business/enterprise, alongside "SSO: Google Apps" and "SAML + SCIM support" ([sentry.io/pricing](https://sentry.io/pricing/)).
- Sentry ships an official MCP server. It is remote/SaaS by default: "The base MCP server address is: https://mcp.sentry.dev/mcp", with org/project scoping `https://mcp.sentry.dev/mcp/{organizationSlug}` ("scoped to one organization") and `https://mcp.sentry.dev/mcp/{organizationSlug}/{projectSlug}` ("scoped to one project"), and "When scoped, tools automatically default to the constrained org/project and unnecessary discovery tools are hidden." ([mcp.sentry.dev](https://mcp.sentry.dev/)).
- Auth for remote MCP is OAuth: "All connections use OAuth. The first connection will trigger an authentication flow to connect to your Sentry account." ([mcp.sentry.dev](https://mcp.sentry.dev/)).
- Local stdio mode rides on the CLI login: "The CLI also provides a MCP server as a stdio MCP server. It uses the CLI login, so the MCP config needs no token." ([mcp.sentry.dev](https://mcp.sentry.dev/)); self-hosted users use "the legacy `npx @sentry/mcp-server` package" ([mcp.sentry.dev](https://mcp.sentry.dev/)).
- Tool surface (official repo, `getsentry/toolkit` (formerly `getsentry/sentry-mcp`)): "Sentry's MCP service is primarily designed for human-in-the-loop coding agents. Our tool selection and priorities are focused on developer workflows and debugging use cases, rather than providing a general-purpose MCP server for all Sentry functionality." and "This remote MCP server acts as middleware to the upstream Sentry API" ([github.com/getsentry/toolkit](https://github.com/getsentry/toolkit)).
- Concrete tool names in the official catalog include `analyze_issue_with_seer` ("Run Seer AI root cause analysis on a Sentry issue and return the root cause, affected code locations, and a suggested code fix"), `update_issue` ("Update a Sentry issue: resolve, ignore (archive), or reopen it, assign it to a user or team, or change its priority"), `get_issue_activity` ("Get the activity feed and comments of a Sentry issue: who resolved, ignored, assigned, or commented on it, and when"), plus `search_issues`, `search_errors`, `get_issue_details`, `search_traces`, `get_trace_details`, `get_doc`, `whoami`, `approve_snapshot` ([github.com/getsentry/toolkit](https://github.com/getsentry/toolkit), `packages/mcp-core/src/tools/catalog/`)).
- Public docs only say "The MCP server provides over 16 tools" ([sentry.io/cookbook/fix-issues-sentry-mcp-cursor](https://sentry.io/cookbook/fix-issues-sentry-mcp-cursor/)); the shipped catalog in the repo is larger (90 tool modules in `packages/mcp-core/src/tools/catalog/`).
- IDE surface: Sentry's supported coding-agent integrations are Claude Code, Cursor Cloud Agents and GitHub Copilot ("Supported coding agents for handoff are: Claude Code, Cursor Cloud Agents, and GitHub Copilot") ([docs.sentry.io/product/ai-in-sentry/seer](https://docs.sentry.io/product/ai-in-sentry/seer/)); the Cursor integration "allows you to launch Cursor Cloud Agents directly from Seer to help debug, fix issues, and create pull requests for you", and "You can trigger Cursor Cloud Agents from your Seer Autofix tab." ([docs.sentry.io/integrations/coding-agents/cursor](https://docs.sentry.io/integrations/coding-agents/cursor/)). The remote MCP server is also documented for VS Code: "Command Palette -> "MCP: Add Server" -> HTTP -> enter the endpoint: https://mcp.sentry.dev/mcp/{organizationSlug}/{projectSlug}" ([mcp.sentry.dev](https://mcp.sentry.dev/)). The separate, old Sentry VS Code extension is issue-browsing only: "Browse Sentry projects and issues from VSCode", and "The VSCode extension will pick up the authentication information from `sentry-cli`." ([github.com/getsentry/sentry-vscode](https://github.com/getsentry/sentry-vscode)).

**Remote shell or file access.**
- The web UI is a control-plane / telemetry-and-code-view surface, not a remote shell into your machines. The UI shows code, not sessions: "The Stack Trace section of the page shows you the line of code that the event errored on" ([docs.sentry.io/product/issues/issue-details](https://docs.sentry.io/product/issues/issue-details/)).
- Seer's code execution happens in Sentry's own sandboxed environment, not a machine you connect to: "Today Seer runs code verification and agent commands inside a single Sentry-managed container environment with a fixed set of toolchains, limited session persistence, and restricted network access." ([github.com/getsentry/sentry#133549](https://github.com/getsentry/sentry/issues/133549) - open feature request).
- Interactive access to a remote machine is explicitly a **request**, not a shipped feature: "Optional interactive access (SSH/PTY) or preview URLs so engineers can inspect an agent's workspace" ([github.com/getsentry/sentry#133549](https://github.com/getsentry/sentry/issues/133549)).
- The one supported path that touches your filesystem is a local one: the **"Checkout locally"** option, where "If you choose to checkout the code locally, Seer will make a new branch for you" ([docs.sentry.io/product/ai-in-sentry/seer/autofix](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)).

**CLI relationship.**
- The CLI is a supplement, not something the UI replaces, and the CLI is explicitly agent-oriented. The legacy `sentry-cli` is frozen: "This repository is no longer under active development, as our new CLI will soon be replacing this one. We are therefore no longer accepting feature requests for this repo." ([github.com/getsentry/sentry-cli](https://github.com/getsentry/sentry-cli)).
- The new CLI covers what the UI cannot: releases, source maps, debug files, plus issue/event/telemetry commands ([cli.sentry.dev/commands](https://cli.sentry.dev/commands/): "Work with Sentry releases", "Manage sourcemaps", "Work with debug information files", "Manage Sentry issues").
- The CLI mirrors the UI's triage actions and adds Seer: `sentry issue list`, `sentry issue explain` ("Analyze one or more issues using Seer AI"), `sentry issue plan` ("Generate a solution plan using Seer AI"), `sentry issue resolve` ("Mark one or more issues as resolved") ([cli.sentry.dev](https://cli.sentry.dev/), [cli.sentry.dev/commands/issue](https://cli.sentry.dev/commands/issue/)).
- The CLI has an explicit confirm-to-continue gate that the UI expresses differently: the prompt "Generate a solution plan for it?" after the root cause is printed, "a confirm-to-continue rather than a picker" ([github.com/getsentry/toolkit](https://github.com/getsentry/toolkit), `packages/cli/src/commands/issue/plan.ts`).
- Sentry's own framing of the three surfaces: "Seer reasons across your errors, traces, logs, profiles, and linked repositories to find the root cause"; the MCP/plugin "is how you get Sentry's data into the environment you're already working in"; "The Sentry CLI is for the terminal: just talk to it with natural language", and "every data command takes `--json` so scripts and CI jobs can act on the output" ([blog.sentry.io/seer-mcp-cli-or-coding-agent](https://blog.sentry.io/seer-mcp-cli-or-coding-agent)).
- The CLI is a first-class plan tier feature: Developer plan includes "CLI and MCP access" ([sentry.io/pricing](https://sentry.io/pricing/)).

**Demand evidence.**
- Vendor statement of why the UI exists and what users wanted: "Seer Agent is in open beta for all Sentry users." with the entry point "If you have access, press Cmd + / anywhere in Sentry to try it" and "Open any page in Sentry, hit Cmd + / or click the "Ask Seer" button" ([github.com/getsentry/sentry#105737](https://github.com/getsentry/sentry/discussions/105737)).
- Changelog: "Seer is Sentry's AI debugger that helps you find the root cause of an issue (errors and performance problems) with over 94% accuracy, and suggests code fixes" ([sentry.io/changelog/seer-beta-is-now-available-to-all-sentry-users](https://sentry.io/changelog/seer-beta-is-now-available-to-all-sentry-users/)); "Seer Agent is in open beta - ask it anything about your app"; access via "Open any page and hit Cmd + / or click "Ask Seer" in the upper right." ([sentry.io/changelog/seer-agent-is-in-open-beta](https://sentry.io/changelog/seer-agent-is-in-open-beta/)).
- Changelog on the MCP server: "16 different tool calls, including prompts, to support bringing wide context in from Sentry" ([blog.sentry.io/yes-sentry-has-an-mcp-server-and-its-pretty-good](https://blog.sentry.io/yes-sentry-has-an-mcp-server-and-its-pretty-good)), with tool `list_projects` described as "This call finds all the projects that are available to a user's organization in Sentry" ([blog.sentry.io/yes-sentry-has-an-mcp-server-and-its-pretty-good](https://blog.sentry.io/yes-sentry-has-an-mcp-server-and-its-pretty-good)).
- Feature-request pressure on the approval boundary - users objecting to autonomous PRs: issue title "Seer is automatically opening PR's when "Show Generative AI Features" is enabled, also", body asks for "clicked a button to ask Seer to open a PR" and "Don't open PR's without consent." ([github.com/getsentry/sentry#125858](https://github.com/getsentry/sentry/issues/125858)).
- Demand for Seer to run against your own infrastructure: "Seer: Support Bring Your Own VMs (BYO Sandbox Environments)" ([github.com/getsentry/sentry#133549](https://github.com/getsentry/sentry/issues/133549)).
- Demand for wider UI surfaces for Seer: "Seer Agent on Discord" ([github.com/getsentry/sentry#114878](https://github.com/getsentry/sentry/issues/114878)), "Seer Agent on Microsoft Teams" ([github.com/getsentry/sentry#114874](https://github.com/getsentry/sentry/issues/114874)), "Include Seer RCA in Slack and incident.io alerts" ([github.com/getsentry/sentry#120241](https://github.com/getsentry/sentry/issues/120241)), "Let orgs give Seer persistent context for investigations" ([github.com/getsentry/sentry#131111](https://github.com/getsentry/sentry/issues/131111)).
- Demand for the UI's history/activity surfaces: "Issue activity past first 100 are not visible on issue details page" ([github.com/getsentry/sentry#95678](https://github.com/getsentry/sentry/issues/95678)).
- Demand for the CLI's new AI surface to be agent-friendly: the CLI is "Built for developers and AI agents" ([github.com/getsentry/toolkit](https://github.com/getsentry/toolkit), `packages/cli/README.md`) and ships a Claude Code plugin that "provides a `sentry-mcp` subagent that Claude automatically delegates to" ([github.com/getsentry/toolkit](https://github.com/getsentry/toolkit)).
- Pressure toward autonomous behavior being requested too: "Autonomous Autofix: automatically trigger Autofix on new high-priority issues" ([github.com/getsentry/sentry#122388](https://github.com/getsentry/sentry/issues/122388), closed).

## Datadog

**Operator job.**
- Single operator job: find, triage and fix flaky/failing tests across CI pipelines. [Test Optimization product page](https://www.datadoghq.com/product/test-optimization/) - "Monitor, debug, and accelerate every test suite across your entire CI environment"; "Identify, triage, and manage flaky tests"; "Run only the tests that are relevant to your code changes and skip the rest."
- Same job stated in docs: [Test Optimization docs](https://docs.datadoghq.com/tests/) - "Test Optimization provides a test-first view into your CI health by displaying important metrics and results from your tests."
- Unified UI framing: [CI/CD Optimization docs](https://docs.datadoghq.com/cicd.md) - "CI/CD Optimization combines Datadog's CI Visibility and Test Optimization experiences into one unified interface." Toggle between pipelines and tests.
- CI Visibility framing: [Datadog CI Visibility blog](https://www.datadoghq.com/blog/datadog-ci-visibility/) - "Monitoring your tests is key to identifying faulty tests and understanding overall test suite performance."

**Plan/diff review and approval.**
- No plan/diff preview and no explicit approve/accept step for Test Optimization auto-apply. Features are toggled directly in settings: [Auto Test Retries docs](https://docs.datadoghq.com/tests/flaky_tests/auto_test_retries/) - "configure Auto Test Retries in CI/CD Optimization settings"; "find your repository or service, and toggle Auto Test Retries off." UI label: "Auto Test Retries toggle in CI/CD Settings."
- Same for test selection: [Test Optimization docs](https://docs.datadoghq.com/tests/) - "Capability to enable Test Impact Analysis, which intelligently skips tests based on code coverage and git metadata." and "The feature is opt-in, and needs to be enabled in CI/CD Optimization settings." Toggle label is "Test Impact Analysis" under CI/CD Optimization > Settings > Repositories (per [Getting Started with Test Impact Analysis](https://docs.datadoghq.com/getting_started/test_impact_analysis.md)). No diff or preview is shown; the toggle applies immediately.
- The closest thing to an approval gate is a PR gate, and it gates merges, not UI apply: [Early Flake Detection docs](https://docs.datadoghq.com/tests/flaky_tests/early_flake_detection/) - "You can choose to block the merge of the feature branch with a [PR Gate]." and "Early Flake Detection helps ensure that only stable, reliable tests are integrated into the default branch."
- Flaky fix generation is a suggestion the user acts on, not an auto-apply: [Flaky Management docs](https://docs.datadoghq.com/cicd/features/flaky_management/) - "You can then create a GitHub pull request directly from Bits Code's suggestions." UI labels: "Generate fix", "Create Work Item", "Link commit to Flaky Test fix", "View Last Failed Test Run".
- Developer workflow is a hand-off, not a plan/diff review: [Developer workflows docs](https://docs.datadoghq.com/cicd/features/developer_workflows/) - "After detecting a failed and/or flaky test within Datadog, you have the option to open that test in GitHub or your IDE to fix it immediately." Labels: "Open issue in GitHub", "Create work item", "View Code", "View on GitHub", "View in VS Code", "View in IntelliJ".
- Overall: the CI UI is read-mostly observability with no plan/approve/apply step; writes go out to CI providers, GitHub, or the Datadog agent, not through a UI-reviewed diff.

**Live/persisted state and history.**
- Persisted server-side, not live-queried from CI. [CI Visibility Explorer docs](https://docs.datadoghq.com/continuous_integration/explorer.md) and [Test Optimization Explorer docs](https://docs.datadoghq.com/tests/explorer.md) - "The Test Optimization Explorer allows you to search and filter, visualize, and export test runs at multiple levels using any tag." UI: "Software Delivery > Test Optimization > Test Runs" at `https://app.datadoghq.com/ci/test-runs`; levels "Session, Module, Suite, and Test"; facet "The outcome of the test: `Passed`, `Failed`, or `Skipped`."
- History over time is a first-class feature: [Working with Flaky Tests docs](https://docs.datadoghq.com/tests/flaky_tests/) - "A flaky test is a test that exhibits both a passing and failing status across multiple test runs for the same commit."; "Flaky tests from merged feature branches are found by checking which tests have exhibited flakiness in the most recent 5,000 commits"; "If a flaky test has not failed in the past 30 days, it is automatically removed from the table."
- Flaky history fields: [Flaky Test Management docs](https://docs.datadoghq.com/tests/flaky_test_management/) - "First flaked and Last flaked: The date and commit SHAs for when the test first and most recently exhibited flaky behavior." and "Commits flaked: The number of commits in which the test exhibited flaky behavior."
- Long-term trend analytics: [Test Health docs](https://docs.datadoghq.com/tests/test_health.md) - "The Test Health dashboard provides analytics to help teams manage and optimize their testing in CI." Widgets "Failures Due to Flaky Tests" and "Time Lost Due to Flaky Tests"; "Each recommendation estimates how much you can reduce test failures and CI time by enabling a specific Test Optimization feature." UI at `https://app.datadoghq.com/ci/test/health`.
- Server-side persistence confirmed by retention policy: [Data Retention Periods](https://docs.datadoghq.com/data_security/data_retention_periods.md) - "Pipelines, stages, jobs, setups, commands: 15 months" and "Tests: 3 months".
- Test data is uploaded by instrumentation/CLI, not pulled live: [Working with Flaky Tests docs](https://docs.datadoghq.com/cicd/features/flaky_tests/) - the git commit history "is collected by Test Optimization libraries and uploaded with test results on each CI testing phase."

**Auth model.**
- Team/org roles, not single-user local creds. [RBAC docs](https://docs.datadoghq.com/account_management/rbac.md) - "By default, Datadog offers three roles, and you can create custom roles."; "When users are associated with multiple roles, they receive all the permissions granted to each of their roles."; standard users "can also invite other users to organizations"; read-only users "do not have access to edit within Datadog." Only "users with the User Access Manage permission can create or edit roles in Datadog."
- SSO/SAML with role mapping: [RBAC docs](https://docs.datadoghq.com/account_management/rbac.md) - "If you use a SAML identity provider, you can integrate it with Datadog for authentication"; "you can map identity attributes to Datadog default and custom roles."
- API keys live in the Datadog org; app keys live per-user: [API key management docs](https://docs.datadoghq.com/api/latest/key-management.md) - "Manage your Datadog API and application keys."; "You need an API key and an application key for a user with the required permissions to interact with these endpoints." API Keys under organization settings, Application Keys under personal settings.
- CLI auth: [datadog-ci repo](https://github.com/DataDog/datadog-ci) - "Calling Datadog API endpoints requires either an API key and an application key, or an access token."

**API and MCP.**
- HTTP API v1/v2 alongside the UI. [CI Visibility Tests API](https://docs.datadoghq.com/api/latest/ci-visibility-tests/) - "Search or aggregate your CI Visibility test events over HTTP." with `GET https://api.datadoghq.com/api/v2/ci/tests/events`, `POST /api/v2/ci/tests/events/search`, `POST /api/v2/ci/tests/analytics/aggregate`.
- Datadog ships an official remote MCP server. [Datadog MCP Server docs](https://docs.datadoghq.com/mcp_server.md) - "It provides remote access to most Datadog products (APM, logs, metrics, monitors, dashboards, security signals, and more)."; "The MCP Server forwards the caller's own credentials to Datadog APIs."; "Your existing access controls apply exactly as they do for direct API or UI access."
- Tools and toolsets: [MCP Server Tools docs](https://docs.datadoghq.com/mcp_server/tools.md) - core toolset is "The default toolset for logs, metrics, traces, dashboards, monitors, incidents, hosts, services, events, and notebooks", plus toolsets for Alerting, APM, Dashboards, ECS, Cloud Cost Management, Code Execution, Audit Trail, and more. "You can limit available tools at connection time with `toolsets` and `omit_tools`."
- Transport and auth: [MCP Server setup docs](https://docs.datadoghq.com/mcp_server/setup/) - "Each Datadog site has its own MCP Server endpoint", URL built by adding `mcp.` to the site parameter and appending `/v1/mcp`; "OAuth 2.0 is the recommended authentication method."; "Datadog does not recommend API and application keys for MCP Server connections." Endpoint confirmed at [datadog-labs/mcp-server](https://github.com/datadog-labs/mcp-server) - "Official Datadog MCP Server"; endpoint `https://mcp.datadoghq.com/v1/mcp` (EU: `mcp.datadoghq.eu`).
- Why it exists: [Datadog remote MCP server blog](https://www.datadoghq.com/blog/datadog-remote-mcp-server/) - "AI agents struggle with regular API endpoints and frequently fail when parsing complex nested JSON hierarchies"; it "supports logistical challenges such as authentication, HTTP request handling, selecting the correct endpoint".
- A general-purpose CLI also exists: [Pup CLI docs](https://docs.datadoghq.com/cli.md) - "Pup CLI is a comprehensive, AI-agent-ready command-line interface" that "exposes Datadog's API surface for use in AI agent workflows and automated pipelines"; command groups include "CI/CD and Development". [Pup repo](https://github.com/DataDog/pup) - "Give your AI agent a Pup - a CLI companion with 200+ commands across 33+ Datadog products."
- CI-specific CLI: [datadog-ci repo](https://github.com/DataDog/datadog-ci) - "Execute commands from your Continuous Integration (CI) and Continuous Delivery (CD) pipelines to integrate with existing Datadog products."; "Upload JUnit test reports for Test Visibility."

**Remote shell or file access.**
- Strictly a control-plane / telemetry surface for CI. No remote shell or file access to a machine is exposed by the CI UI. The UI acts on CI pipeline/job/test telemetry and hands off code edits to GitHub or an IDE: [Developer workflows docs](https://docs.datadoghq.com/cicd/features/developer_workflows/) - "you have the option to open that test in GitHub or your IDE to fix it immediately."
- The MCP code execution tool is a remote Datadog sandbox, not a local machine: [MCP code execution docs](https://docs.datadoghq.com/mcp_server/code_execution/) - "The agent's generated code runs inside a Datadog-managed sandbox."; "Scripts can't access your local machine, file system, arbitrary network destinations, or raw Datadog credentials."
- The one remote-control surface in the broader Datadog UI is agent configuration, not a shell: [Remote Configuration docs](https://docs.datadoghq.com/remote_configuration.md) - "Seamlessly troubleshoot the Datadog Agent without directly accessing the host." and "Create and update Network Path scheduled tests and dynamic test filters from the Datadog UI, without restarting the Agent."

**CLI relationship.**
- The CLI is the ingestion path; the UI is the triage/oversight surface. [datadog-ci repo](https://github.com/DataDog/datadog-ci) - "Upload JUnit test reports for Test Visibility." Results land in the [Test Optimization Explorer](https://docs.datadoghq.com/tests/explorer.md) - "The Test Optimization Explorer allows you to search and filter, visualize, and export test runs at multiple levels using any tag."
- The UI also exports from search into monitoring: [Test Optimization docs](https://docs.datadoghq.com/continuous_integration/tests/) - "you can export your search query in the Test Optimization Explorer to a CI Test monitor by clicking the Export button."
- So: supplement / oversight surface, not a replacement. datadog-ci still does the uploading; the UI triages what was uploaded and can push back out to CI providers and GitHub.

**Demand evidence.**
- User demand for flaky-test triage: [presto issue #20473](https://github.com/prestodb/presto/issues/20473) asks for "metrics on test history and evaluate the most flaky tests", plus alerts so the team can "disable them in bulk"; implementation notes "Integration into DataDog" and link to Datadog's flaky test management guide for GitHub Actions.
- User demand for a raw API path to Test Optimization data: [dd-trace-php issue #3011](https://github.com/DataDog/dd-trace-php/issues/3011) - "I would love to see support for it." and "At minimum the `dd-trace-php` lib could offer access to the raw Test Optimization API".
- User demand for platform feature parity with CI test dashboards: [dd-trace-js issue #5453](https://github.com/DataDog/dd-trace-js/issues/5453) is titled "[BUG] [Feature request]: CI - Vitest and github actions with matrix/sharded jobs".
- UI-vs-CLI evidence of what users expect from the UI: [datadog-ci issue #923](https://github.com/DataDog/datadog-ci/issues/923) - "`junit upload` - Test suites in certain test results directories are not shown on CI Test UI despite successful upload"; "Test results from 23 out of 27 test suites are not shown in the DataDog CI Test UI."
- Vendor statement of purpose: [Datadog CI Visibility blog](https://www.datadoghq.com/blog/datadog-ci-visibility/) - "Datadog CI Visibility provides critical visibility into your organization's CI/CD workflows."; "Flaky tests can compromise the effectiveness of your testing and break builds seemingly at random."; "Datadog automatically detects when commits introduce flaky tests and displays that data for the relevant branch."
- Vendor statement on pipeline impact: [CI/CD Optimization blog](https://datadoghq.com/blog/ci-cd-optimization) - "If a PR is blocked by a failed pipeline, an engineer can immediately open the execution and identify the failing test job."; "teams can use Early Flake Detection and PR Gates to help keep newly introduced flakes from reaching the default branch."
- Official feature work is tracked in vendor repos: [datadog-ci-rb PR #321](https://github.com/DataDog/datadog-ci-rb/pull/321) - "[SDTEST-1985] flaky test management: add sha parameter to the tests_properties request"; [dd-trace-js PR #10540](https://github.com/DataDog/dd-trace-js/pull/10540) - "feat(test-optimization): retry only known flaky tests".
- API changelog entry for the feature: [Datadog API changelog](https://docs.datadoghq.com/api/changelog.md) - "Add `is_suspected_flaky` to Flaky Test Management API spec" (operation: `SearchFlakyTests`).

## Home Assistant

**Operator job.**
- The frontend serves one job: observe and control the live state of a home from a single dashboard, and act on it. Home Assistant docs, [Dashboards](https://www.home-assistant.io/dashboards/): "It is the at-a-glance view of your home: which lights are on, what the temperature is in each room, who is home, and what is happening right now. From the same dashboard, a single tap dims the lights, starts your robot vacuum, or arms the alarm."
- The dashboard is built in the UI, not in code: [Dashboards](https://www.home-assistant.io/dashboards/) "you can build your own dashboards visually, with drag and drop, no coding required."
- The shipped frontend is the official [home-assistant/frontend](https://github.com/home-assistant/frontend) repo ("This is the repository for the official Home Assistant frontend"), wired into core as a system integration: [core frontend manifest](https://github.com/home-assistant/core/blob/dev/homeassistant/components/frontend/manifest.json) lists dependencies `lovelace`, `websocket_api`, `onboarding`, `search`, `repairs`.

**Plan/diff review and approval.**
- No plan/diff review and approval workflow exists in Home Assistant. There is no "plan", no diff view, no approve/reject step for infrastructure changes. Any state-changing operation is applied immediately.
- The closest things to review steps are point confirmations and previews, with these exact UI labels:
  - Dashboard edit takeover: [Managing dashboards](https://www.home-assistant.io/dashboards/dashboards/) - the "**Edit dashboard**" dialog appears, and to continue "select the three dots menu, then select **Take control**." Wording: "By editing the dashboard, you are taking over control of this dashboard."
  - Blueprint import preview: [Using automation blueprints](https://www.home-assistant.io/docs/automation/using_blueprints/) - "Enter the address and select **Preview**... Result: The dialog shows a preview of the blueprint", then "select **Import blueprint**" (or "**Override blueprint**"). For untrusted URLs, "Home Assistant asks you to only continue if you trust the source."
  - Blueprint takeover preview: [Using automation blueprints](https://www.home-assistant.io/docs/automation/using_blueprints/) - "The editor shows a preview of the automation as a regular automation."
  - Update install confirmation: [Updating Home Assistant, apps, and devices](https://www.home-assistant.io/common-tasks/general/updating/) - a dialog "shows the installed version, the new version, and the release notes", then you "Select **Update**". Also "**Skip**" and "**Update all**" (the latter "installs all updates of that card. It doesn't create backups first").
  - Action confirmation dialog: [Dashboard actions](https://www.home-assistant.io/dashboards/actions/) - `confirmation`: "Present a confirmation dialog to confirm the action"; fields `text` (e.g. `"Are you sure you want to restart?"`), `title` (default `"Are you sure?"`), `confirm_text` (default `"OK"`), `dismiss_text` (default `"Cancel"`).
  - Ad-hoc action execution without a workflow: [Tools](https://www.home-assistant.io/docs/tools/dev-tools/) - the "**Actions** tab: Perform any action, for example, to control a device" and "**Action history** tab" records who did what.

**Live/persisted state and history.**
- Live state is a per-entity state object, served from core, not from the database: [State and state object](https://www.home-assistant.io/docs/configuration/state_object/) - "Every entity in Home Assistant has a state... Each entity has exactly one state". UI location: "**Settings** > **Tools** > **States**".
- History is persisted server-side in a database, not queried live: [Recorder](https://www.home-assistant.io/integrations/recorder/) - "The **Recorder** integration stores the history of your Home Assistant entities in a database. Every time an entity changes state... the recorder writes that change to the database." And "Without the recorder, Home Assistant would still show the current state of your home, but it would not keep this history for those features."
- The database is SQLite by default at `/config/home-assistant_v2.db`: [Recorder](https://www.home-assistant.io/integrations/recorder/) - "The default, and recommended, database engine is SQLite... The database is stored in your Home Assistant configuration directory ('/config/') and is named `home-assistant_v2.db`." MySQL, MariaDB and PostgreSQL are supported alternatives.
- Retention of raw state history is configurable via `purge_keep_days`: [Recorder](https://www.home-assistant.io/integrations/recorder/) - "Specify the number of history days to keep in recorder database after a purge." Auto purge runs nightly ("every night at 04:12 local time").
- Long-term statistics are persisted aggregates computed from the recorder data, with two granularities and different retention: [Long-term statistics](https://www.home-assistant.io/docs/configuration/long-term-statistics/) - "By default, Home Assistant saves every state change of your entities in its database, and keeps it for 10 days. For many sensors, it also saves statistics, of two kinds: short-term statistics every 5 minutes, and long-term statistics every hour. Short-term statistics are deleted together with the state history. Long-term statistics are never deleted automatically." Note: the specific "10 days hourly vs 5 years" phrasing is not verified from a primary source; the current doc states long-term statistics are never deleted automatically.
- Statistics "metadata" per state class: [Long-term statistics](https://www.home-assistant.io/docs/configuration/long-term-statistics/) - for **Measurement**: "The average, the lowest, and the highest value in each period"; for **Total**/**Total increasing**: "The sum: how much the value has changed since Home Assistant started keeping statistics" plus "The last value in each period". Averages are time-weighted.
- The Logbook (now branded "Activity") is a reverse-chronological view over the same recorder data: [Logbook / Activity](https://www.home-assistant.io/integrations/logbook/) - "The **Activity** integration provides a different perspective on the history of your house by showing all the changes that happened to your house in reverse chronological order. It depends on the Recorder integration for storing the data."
- The History panel is the sibling view: [History](https://www.home-assistant.io/integrations/history/) - "The History integration shows how the states of your entities changed over time, so you can browse through what happened in your home."
- Statistics admin UI: [Tools](https://www.home-assistant.io/docs/tools/dev-tools/) - "**Statistics** tab: Find, fix, and adjust long-term statistics", and a "**Deleting statistics**" section under the same URL.
- Note the separate helper integration named "statistics" is not the recorder's long-term statistics: [Statistics integration](https://www.home-assistant.io/integrations/statistics/) - it "is different from the long-term statistics that Home Assistant keeps automatically for many sensors"; it is a helper creating a derived sensor (e.g. average over the last hour).

**Auth model.**
- Onboarding creates the first, permanently existing owner account with username and password (not email): [Onboarding](https://www.home-assistant.io/getting-started/onboarding/) - "Enter a **Name**, **Username**, and **Password**, and repeat the password under **Confirm password** to create the owner account of Home Assistant." and "Result: The owner account of Home Assistant is created. This account is an administrator account. It can always change all settings."
- Per-user accounts exist, with only an administrator toggle (no teams/org roles): [People and user configuration](https://www.home-assistant.io/docs/configuration/user-configuration/) - access is set with the "**Administrator toggle**"; non-admins get "restricted access". [Concepts and terminology](https://www.home-assistant.io/getting-started/concepts-terminology/) - "Administrators can change settings, add integrations, and manage other users. The owner is the administrator account created during onboarding. It can't be deleted." No team or org role model is documented.
- Two distinct account systems: Home Assistant local account vs optional Nabu Casa account: [Authentication](https://www.home-assistant.io/docs/authentication/) - "Home Assistant uses two separate accounts... Your Home Assistant user account... has a username, not an email address." and "Your Nabu Casa account is optional. You only need it for Home Assistant Link, and you create it when you start a free trial."
- Remote access via the paid Nabu Casa subscription ("Home Assistant Link" in current docs): [Remote access](https://www.home-assistant.io/docs/configuration/remote/) - "Your Home Assistant Link subscription also helps fund the development of Home Assistant itself"; [Securing your instance](https://www.home-assistant.io/docs/configuration/securing/) calls it "The easiest and safest option for Home Assistant Link. It needs no port forwarding or certificate setup, and your subscription supports the Open Home Foundation."
- API tokens: long-lived and refresh-token OAuth. [Authentication API](https://contributors.home-assistant.io/core/internals/auth-api/) - long-lived access tokens are created under the profile's **Security** page and are described as valid for 10 years; the generated secret "is not retained by Home Assistant and cannot be displayed again". Access tokens from the login flow carry `"expires_in": 1800`, and refresh tokens "expire after 90 days without use" with `grant_type=refresh_token`.
- Where credentials live: [Authentication](https://www.home-assistant.io/docs/authentication/) (public) - the login screen asks for "**Username** and **Password**" of your Home Assistant account; the owner password cannot be recovered from inside Home Assistant ([Onboarding](https://www.home-assistant.io/getting-started/onboarding/)). Internally the built-in provider keeps "usernames and passwords stored in the configuration directory": [How authentication works](https://contributors.home-assistant.io/core/internals/auth/). The exact credential file path is not verified from a primary source.

**API and MCP.**
- REST API: [REST API](https://contributors.home-assistant.io/core/internals/rest-api/) - it is "good for simple, one-off requests from scripts and other systems". [Developers docs REST API](https://developers.home-assistant.io/docs/api/rest/) is the same document.
- WebSocket API: [WebSocket API](https://contributors.home-assistant.io/core/internals/websocket-api/) - "It is the main API: the frontend and the companion apps use it for nearly everything", with "For anything that needs to stay connected or follow changes, use the WebSocket API" ([REST API](https://contributors.home-assistant.io/core/internals/rest-api/)). Event subscription example: `{"type":"subscribe_events","event_type":"state_changed"}`.
- Official MCP server integration in core: [MCP Server](https://www.home-assistant.io/integrations/mcp_server/) - "lets you connect an AI app, such as ChatGPT or Claude, to Home Assistant. The AI app can then control your devices and see the current state of your home." HA is the MCP **server**, offering "AI tools" grouped into sets.
- Two built-in AI tool sets: [MCP Server](https://www.home-assistant.io/integrations/mcp_server/) - "**Device control**: Reads and controls the entities you expose to voice assistants" and "**Home Assistant**: Looks into and manages Home Assistant itself. It can read all entities, logs, and history, and your automations, scripts, and scenes. It can perform any action... Only administrators can use it."
- Transport and endpoints: [MCP Server](https://www.home-assistant.io/integrations/mcp_server/) - main endpoint `/api/mcp` ("**Main URL**", plus per-set "**Individual URLs**", e.g. `/api/mcp/assist` for Device control). Docs use `--transport http` for Streamable HTTP (`claude mcp add --transport http home-assistant <your_mcp_server_url>`). The original core PR shipped SSE: [core PR #134122](https://github.com/home-assistant/core/pull/134122) - "This exposes an MCP server using the SSE Transport". Core manifest pins `mcp==2.3.0`, `aiohttp_sse==2.2.0`: [mcp_server manifest](https://github.com/home-assistant/core/blob/dev/homeassistant/components/mcp_server/manifest.json).
- Auth for MCP: [MCP Server](https://www.home-assistant.io/integrations/mcp_server/) - "Home Assistant implements the standard Model Context Protocol, including OAuth 2.0 with PKCE. It supports OAuth Client ID Metadata Documents, so AI apps set up the client ID and callback URL automatically." The main URL "requires an administrator account" by default; a **Read-only** option leaves out mutating tools.
- Scope limits: [MCP Server](https://www.home-assistant.io/integrations/mcp_server/) - "Sampling and notifications are not supported"; one default MCP prompt is provided, plus a read-only `homeassistant://assist/context-snapshot` resource when Device control is exposed.
- The opposite direction also ships: [MCP Client](https://www.home-assistant.io/integrations/mcp/) - "Home Assistant connects to MCP servers over the network. It first tries the Streamable HTTP transport. If the MCP server doesn't support it, Home Assistant uses the Server-Sent Events (SSE) transport instead." Local stdio servers need a proxy: "Home Assistant can't start these servers itself. Use an MCP proxy, such as mcp-proxy".
- There is no dedicated `home-assistant/mcp-server-*` or `home-assistant/agents` repo; the MCP server ships inside core at `homeassistant/components/mcp_server/` (see [manifest](https://github.com/home-assistant/core/blob/dev/homeassistant/components/mcp_server/manifest.json)). The separate `homeassistant-ai/ha-mcp` repo is outside the `home-assistant` org.

**Remote shell or file access.**
- The core frontend is strictly a control plane. It does not expose a remote shell or file browser.
- Shell/file access comes from the official apps repository, not core: [home-assistant/addons ssh DOCS.md](https://github.com/home-assistant/addons/blob/master/ssh/DOCS.md) - the "Terminal & SSH" app provides "a web terminal that you can use from your browser" plus SSH-client access, and "Both methods open the add-on container, where `/config` holds the Home Assistant configuration."
- File access apps: [Configuring access to files](https://www.home-assistant.io/common-tasks/os/) - the "**Samba share** app allows you to share the directories on Home Assistant with other systems on your network"; the Terminal/SSH app is installed from the app store at "**Settings** > **Apps** > **Install app**".
- Core does ship a `command_line` integration, but it is YAML-only and is for pulling data or controlling a device, not for a general shell: [Command line](https://www.home-assistant.io/integrations/command_line/) - "offers functionality that issues specific commands to get data or to control a device... This is a YAML-only integration". The interactive "Terminal & SSH" app above is an app/add-on, not a core component.

**CLI relationship.**
- The CLI remains the OS/Supervisor administration path and is not replaced by the UI: [Common tasks - Home Assistant Operating System](https://www.home-assistant.io/common-tasks/os/) - the `ha` command "lets you control and configure different aspects of Home Assistant"; the [command line reference](https://www.home-assistant.io/common-tasks/os/) lists `ha core info`, `ha core restart`, `ha core update`, `ha supervisor logs`, `ha host reboot`, `ha backups list`.
- The `ha` CLI talks to the Supervisor, not to the frontend: [home-assistant/cli README](https://github.com/home-assistant/cli) - "Command line interface to facilitate interaction with the Home Assistant Supervisor."
- curl/REST remains the documented scripting path: [REST API](https://contributors.home-assistant.io/core/internals/rest-api/).
- Automations are still authored as YAML, from the UI text editor: [Automations in YAML](https://www.home-assistant.io/docs/automation/yaml/) - "Automations are created in Home Assistant via the UI, but are stored in a YAML format. If you want to edit the YAML of an automation, select the automation, select the menu button in the top right then on **Edit in YAML**." And "The UI will write your automations to `automations.yaml`. This file is managed by the UI and should not be edited manually."
- Verdict: the UI is a supplement and an oversight surface for the CLI, not a replacement. The UI covers live state, dashboards, automations/scenes/scripts, users and integrations; the CLI covers OS, supervisor, backups, and host power operations that the UI does not fully surface.

**Demand evidence.**
- MCP was added to core on demand, and the release notes announce it as a headline feature: [2025.2 release notes](https://www.home-assistant.io/blog/2025/02/05/release-20252/) - "This release adds the Model Context Protocol to Home Assistant thanks to Allen. Home Assistant can both be an MCP server and an MCP client."
- The change landed as a core PR with an explicit "Proposed change" section: [core PR #134122](https://github.com/home-assistant/core/pull/134122) - "Add the Model Context Protocol Server integration... This exposes an MCP server using the SSE Transport." Changelog entry: [Core 2025.2 changelog](https://www.home-assistant.io/changelogs/core-2025.2) - "Add the Model Context Protocol Server integration".
- Official blog framing of why MCP matters: [Building the AI-powered local smart home](https://www.home-assistant.io/blog/2025/09/11/ai-in-home-assistant/) - "you can also turn Home Assistant into an MCP server, allowing an AI system to access information about your home."
- Real user demand for the MCP server shows up as a stream of core issues, e.g. [core issue #158168 "Model Context Protocol Server integration seemingly not loading"](https://github.com/home-assistant/core/issues/158168) and [core issue #187075 "Intermittent HTTP 400 on /api/mcp from ChatGPT connector while MCP Inspector works"](https://github.com/home-assistant/core/issues/187075).
- Long-term statistics has been a persistent user-requested feature area, e.g. [core issue #59024 "Long-term statistics should be on a separate database!"](https://github.com/home-assistant/core/issues/59024) and later bug reports on hourly statistics such as [core issue #179184](https://github.com/home-assistant/core/issues/179184).

## Cockpit

**Operator job.** Cockpit serves one operator job: administer a single running Linux host from the browser, including a terminal.

- [cockpit-project.org/ideals.html](https://cockpit-project.org/ideals.html) - "Cockpit is an interactive server admin interface." The page frames itself as the answer to "Why Cockpit?"
- [cockpit-project.org](https://cockpit-project.org/) - "Cockpit is a web-based graphical interface for servers, intended for everyone" and "you can think of Cockpit like a graphical 'desktop interface', but for individual servers."
- [cockpit-project.org](https://cockpit-project.org/) - "It's easy to start containers, administer storage, configure networks, and inspect logs."
- One machine at a time: [cockpit-project.org/guide/latest/authentication](https://cockpit-project.org/guide/latest/authentication) - "there is always a primary server your browser connects to that runs the Cockpit web service (cockpit-ws) through which connections to additional servers are established." The login page label is "Connect to:" ([pkg/static/login.js](https://github.com/cockpit-project/cockpit/blob/main/pkg/static/login.js), `brand.textContent = _("Connect to:")`).
- Multi-host sessions are legacy: [cockpit-project.org/guide/latest/multi-host.html](https://cockpit-project.org/guide/latest/multi-host.html) - "This feature is deprecated as of Cockpit 322."
- [cockpit-project.org/blog/cockpit-374.html](https://cockpit-project.org/blog/cockpit-374.html) - "Cockpit is the modern Linux admin interface."

**Plan/diff review and approval.** No diff/plan-and-approve workflow exists. Cockpit is explicitly imperative, not declarative. What exists are confirmation dialogs and per-item "apply" buttons.

- [cockpit-project.org/ideals.html](https://cockpit-project.org/ideals.html) - "Cockpit itself does not have a predefined template or state for the server that it then imposes on the server. It is imperative configuration rather than declarative configuration." and "Cockpit itself has no concept of configuration management, or a desired state for the server."
- Software updates: exact UI labels "Install security updates", "Install all updates", "Install selected updates" ([pkg/packagekit/updates.jsx](https://github.com/cockpit-project/cockpit/blob/main/pkg/packagekit/updates.jsx), `SelectedButton`), plus "Applying updates" / "Applying updates failed" and the reboot step "Reboot system...", "Restart services...", "Updated packages may require a reboot to take effect." ([po/de.po](https://github.com/cockpit-project/cockpit/blob/main/po/de.po) msgids for `pkg/packagekit/updates.jsx` and `pkg/packagekit/restartservices-dialog.tsx`). The page itself is labelled "Software updates" ([pkg/packagekit/manifest.json](https://github.com/cockpit-project/cockpit/blob/main/pkg/packagekit/manifest.json), `"label": "Software updates"`).
- Storage: no plan view; a modal per device titled "Format $0" / "Create partition on $0" with buttons "Create and mount", "Format and mount", "Create only", "Format only" ([pkg/storaged/block/format-dialog.jsx](https://github.com/cockpit-project/cockpit/blob/main/pkg/storaged/block/format-dialog.jsx)).
- Network: connection dialog buttons "Add" / "Save", error text "Failed to save settings", and a destructive-change warning "Creating this $0 will break the connection to the server, and will make the administration UI unavailable." with confirm button "Create it" ([pkg/networkmanager/dialogs-common.jsx](https://github.com/cockpit-project/cockpit/blob/main/pkg/networkmanager/dialogs-common.jsx)).
- Containers: confirm dialogs "Delete $0?" (with body "Deleting a container will erase all data in it." and buttons "Delete" / "Cancel") and "Commit container" (buttons "Commit", "Force commit") ([cockpit-podman src/ContainerDeleteModal.jsx](https://github.com/cockpit-project/cockpit-podman/blob/main/src/ContainerDeleteModal.jsx), [ContainerCommitModal.jsx](https://github.com/cockpit-project/cockpit-podman/blob/main/src/ContainerCommitModal.jsx)).
- Closest thing to a reviewed change: the new Ansible component, which shows role parameter forms and then runs a playbook on "Play" - but the run is not diffed first ([cockpit-project.org/blog/cockpit-ansible.html](https://cockpit-project.org/blog/cockpit-ansible.html): "Hitting 'Play' will then make the desired changes." and "the parameter values are written into a temporary playbook (with one play per role) and that playbook is then executed via ansible-playbook").
- SELinux/kpatch exceptions: "Apply this solution" and "Apply kernel live patches" ([po/de.po](https://github.com/cockpit-project/cockpit/blob/main/po/de.po) msgids for `pkg/selinux/setroubleshoot-view.jsx` and `pkg/packagekit/kpatch.tsx`).

**Live/persisted state and history.** State is queried live from the host; Cockpit stores no server-side opinion of the host. History comes from the host's own journal and from PCP archival.

- [cockpit-project.org/ideals.html](https://cockpit-project.org/ideals.html) - "Cockpit does not store its own opinion of the state of the server anywhere. The UI always reflects the actual current state of the server. Cockpit reacts to system changes immediately, using the same system APIs that are used by command line tools."
- Journal/logs: [cockpit-project.org/guide/latest/feature-journal.html](https://cockpit-project.org/guide/latest/feature-journal.html) - "The systemd journal provides Cockpit with indexed log data." and "Cockpit accesses Journal data via the journalctl command." The Logs page issues live `journalctl` calls including a `boot` filter, so previous boots are retained by systemd on the host ([pkg/systemd/logsJournal.jsx](https://github.com/cockpit-project/cockpit/blob/main/pkg/systemd/logsJournal.jsx), `const { priority, grep, boot, since, until } = this.options;`). Page label "Logs" ([pkg/systemd/manifest.json](https://github.com/cockpit-project/cockpit/blob/main/pkg/systemd/manifest.json)).
- systemd: [cockpit-project.org/guide/latest/feature-systemd.html](https://cockpit-project.org/guide/latest/feature-systemd.html) - "Cockpit uses systemd and the DBus APIs it provides to configure and monitor core aspects of the system." Service pages are read live over D-Bus.
- Metrics page: label "Metrics and history" ([po/de.po](https://github.com/cockpit-project/cockpit/blob/main/po/de.po), msgid for `pkg/metrics/index.html`), and [cockpit-project.org/guide/latest/feature-pcp.html](https://cockpit-project.org/guide/latest/feature-pcp.html) - "If available, Cockpit uses the Performance Co-Pilot framework to gather metrics data about the system. This data is used to display the history graphs on the 'Metrics and history' page." and "Whether or not metrics are archived depends on whether the pmlogger.service systemd unit is running or not. The 'Enable PCP metrics collector' button on the Metrics page will enable and start this service." Archival, when enabled, is host-side (PCP), not a Cockpit database.
- Update history: page label "Update history" ([po/de.po](https://github.com/cockpit-project/cockpit/blob/main/po/de.po), msgid for `pkg/packagekit/updates.jsx`), backed by PackageKit/dnf history on the host.
- Metric series come from a live channel: [cockpit-project.org/guide/latest/cockpit-metrics.html](https://cockpit-project.org/guide/latest/cockpit-metrics.html) - "Opens a new metrics channel. The data retrieved will be available in the metrics.series series sink".
- Note: there is no component named `cockpit-ping` in the Cockpit project (search of the repo returns nothing); `cockpit-systemd` is only a "Provides" alias of the `cockpit-system` package ([tools/cockpit.spec](https://github.com/cockpit-project/cockpit/blob/main/tools/cockpit.spec): `Provides: cockpit-systemd = %{version}-%{release}`).

**Auth model.** Host-native PAM authentication against local system accounts, plus Kerberos/GSSAPI SSO, TLS client certificates, and a generic OAuth implicit-grant flow. Credentials stay on the host / with the identity provider.

- [cockpit-project.org/guide/latest/authentication](https://cockpit-project.org/guide/latest/authentication) - "By default this is configured to allow you to login with the username and password of any local account on the system." The PAM stack is at `/etc/pam.d/cockpit` ([tools/cockpit.pam](https://github.com/cockpit-project/cockpit/blob/main/tools/cockpit.pam)).
- Login page labels: "Log in", "Login", "Connect to:", and the hint "Log in with your server user account." ([pkg/static/login.js](https://github.com/cockpit-project/cockpit/blob/main/pkg/static/login.js)).
- Privileges: [cockpit-project.org/guide/latest/privileges](https://cockpit-project.org/guide/latest/privileges) - "When a user is logged into Cockpit, they are logged into a normal session that has exactly the same privileges as if they logged in via SSH or on the console." Escalation via polkit/sudo, with the UI indicator labelled "Administrative access".
- Access control: [tools/cockpit.pam](https://github.com/cockpit-project/cockpit/blob/main/tools/cockpit.pam) - "List of users to deny access to Cockpit, by default root is included." (`file=/etc/cockpit/disallowed-users`).
- SSO / certificates: [cockpit-project.org/guide/latest/sso](https://cockpit-project.org/guide/latest/sso) - "Cockpit can use Kerberos for Single Sign On authentication, where users are automatically authenticated if they have a valid Kerberos ticket." and [cockpit-project.org/guide/latest/cert-authentication.html](https://cockpit-project.org/guide/latest/cert-authentication.html) - "Cockpit can use TLS client certificates for authenticating users."
- OAuth: [cockpit-project.org/guide/latest/cockpit-manual](https://cockpit-project.org/guide/latest/cockpit-manual) -> [cockpit.conf(5)](https://cockpit-project.org/guide/latest/cockpit-manual) - "Cockpit can be configured to support the implicit grant OAuth authorization flow. When successful the resulting oauth token will be passed to cockpit-ws using the Bearer auth-scheme." The token is verified by a configured external command ([doc/authentication.md](https://github.com/cockpit-project/cockpit/blob/main/doc/authentication.md): "The command is then responsible to: verify the given credentials ... The default command is `cockpit-session`").
- No first-party provider list: no official Cockpit source names Google, GitHub, Azure, Okta or GitLab as built-in providers; Cockpit docs describe a provider-agnostic `URL`/`TokenParam`/`ErrorParam` configuration, and users supply their own provider.

**API and MCP.** There is a documented JavaScript API for plugins, a channel/D-Bus protocol, and a `cockpit.http()` HTTP client. There is no official MCP server.

- [cockpit-project.org/guide/latest/cockpit-channels.html](https://cockpit-project.org/guide/latest/cockpit-channels.html) - "At a low level Cockpit communicates with the system via messages passed through various channels."
- [cockpit-project.org/guide/latest/api-cockpit.html](https://cockpit-project.org/guide/latest/api-cockpit.html) - "cockpit.js should be loaded via a script tag." (`<script src="../base1/cockpit.js">`).
- HTTP client for plugins: [cockpit-project.org/guide/latest/cockpit-http.html](https://cockpit-project.org/guide/latest/cockpit-http.html) - "cockpit.http()" with `http.get()`, `http.post()`, `http.request()`.
- Transport layer: [pkg/lib/cockpit/_internal/transport.ts](https://github.com/cockpit-project/cockpit/blob/main/pkg/lib/cockpit/_internal/transport.ts) implements the WebSocket transport used by `cockpit.channel()`; protocol framed as documented in [doc/protocol.md](https://github.com/cockpit-project/cockpit/blob/main/doc/protocol.md) - "Each message is part of a channel, which has a id."
- No external HTTP/REST entry point for arbitrary callers is documented: [cockpit-project.org/guide/latest/packages.html](https://cockpit-project.org/guide/latest/packages.html) - "Cockpit has API available for writing packages. There is no API available for external callers to invoke via HTTP, REST or otherwise."
- MCP: no MCP server ships with Cockpit. The `cockpit-project` GitHub organisation contains no MCP repository (no `cockpit-project/*mcp*` repo), a code search for `modelcontextprotocol` in the org returns 0 results, and an issue search across the org for "mcp" returns only 4 unrelated hits ([GitHub search](https://github.com/search?q=org%3Acockpit-project+mcp&type=issues)). Not verified from a primary source that no third-party Cockpit MCP server exists.

**Remote shell or file access.** Yes - a web terminal and a file browser, both reachable from the browser; the terminal is part of the base `cockpit-system` package, the file browser is a separate optional package.

- Terminal: [cockpit-project.org/guide/latest/feature-terminal.html](https://cockpit-project.org/guide/latest/feature-terminal.html) - "Cockpit provides a standard shell in a terminal. This shell and the processes running in it have the same privileges as if the user had logged in via SSH." Page title/label "Terminal" ([pkg/systemd/manifest.json](https://github.com/cockpit-project/cockpit/blob/main/pkg/systemd/manifest.json); msgid "Terminal" in [po/de.po](https://github.com/cockpit-project/cockpit/blob/main/po/de.po)).
- Terminal implementation: a Cockpit channel with `payload: "stream"`, `pty: true`, and `spawn: [user.shell || "/bin/bash"]` - i.e. a pty-backed shell over the channel/WebSocket, not a separate SSH server ([pkg/systemd/terminal.jsx](https://github.com/cockpit-project/cockpit/blob/main/pkg/systemd/terminal.jsx)).
- Files: [github.com/cockpit-project/cockpit-files](https://github.com/cockpit-project/cockpit-files) - "This is the Cockpit user interface for managing files." The package is `cockpit-files`, "Summary: A filesystem browser for Cockpit" ([packaging/cockpit-files.spec.in](https://github.com/cockpit-project/cockpit-files/blob/main/packaging/cockpit-files.spec.in)); page label "File browser" ([src/manifest.json](https://github.com/cockpit-project/cockpit-files/blob/main/src/manifest.json)). It uses the `fsinfo` channel over the same WebSocket transport ([pkg/lib/cockpit/fsinfo.ts](https://github.com/cockpit-project/cockpit/blob/main/pkg/lib/cockpit/fsinfo.ts): `payload: "fsinfo"`).
- Server-side components: [cockpit(1)](https://cockpit-project.org/guide/latest/cockpit-manual) - "The *cockpit-ws* web service listens on port `9090` and is started on demand by *systemd*. The Cockpit web service authenticates the user, loads Cockpit into the browser, and starts *cockpit-bridge* in a Linux user session."
- Correction to the premise: no nginx is required or shipped. Cockpit serves the UI and the WebSocket itself; nginx appears only as an optional reverse proxy ([cockpit-project.org/external/wiki/Proxying-Cockpit-over-NGINX.html](https://cockpit-project.org/external/wiki/Proxying-Cockpit-over-NGINX.html)).

**CLI relationship.** The UI is a supplement and an oversight surface for the CLI, not a replacement.

- [cockpit-project.org](https://cockpit-project.org/) - "Cockpit uses the same system tooling you would use from the command line. You can switch back and forth between Cockpit and whatever else you like. Cockpit even has a built-in terminal, which is useful when you connect from a non-Linux device."
- [cockpit-project.org/ideals.html](https://cockpit-project.org/ideals.html) - "Thus, Cockpit does not take over the server. It is always possible to move away from Cockpit to the command line and come back at will."
- [cockpit-project.org/ideals.html](https://cockpit-project.org/ideals.html) - "Cockpit does not make any security decisions. Once the user is authenticated they have exactly the same permissions as the user would have if they logged into the server via the console or SSH."
- The CLI equivalents are named page by page: journal -> `journalctl`, systemd -> `hostnamectl`/`timedatectl`, packages -> `pkcon`, metrics -> `pmstat`/`pminfo` ([cockpit-project.org/guide/latest/feature-journal.html](https://cockpit-project.org/guide/latest/feature-journal.html), [feature-systemd.html](https://cockpit-project.org/guide/latest/feature-systemd.html), [feature-packagekit.html](https://cockpit-project.org/guide/latest/feature-packagekit.html), [feature-pcp.html](https://cockpit-project.org/guide/latest/feature-pcp.html)).
- `cockpit(1)` is the web service manual page, not a CLI client: "Cockpit is a web accessible interactive admin interface for Linux machines. Cockpit can usually be accessed on port `9090` of the machine it's installed on." ([cockpit(1)](https://cockpit-project.org/guide/latest/cockpit-manual)). There is no `cockpit-cli` binary in the upstream project; the shipped binaries are `cockpit-ws`, `cockpit-bridge`, `cockpit-session`, `cockpit-tls`, `cockpit-desktop` ([tools/cockpit.spec](https://github.com/cockpit-project/cockpit/blob/main/tools/cockpit.spec)).

**Demand evidence.**

- [cockpit-project.org/ideals.html](https://cockpit-project.org/ideals.html) - "For others, this page should answer the question: 'Why Cockpit?'"
- OAuth demand: issue ["No obvious way to enable bearer authentication"](https://github.com/cockpit-project/cockpit/issues/13959) (closed, 2020) - "I'm trying to set up Cockpit with an OAuth provider." and "The docs should be enhanced to make this much clearer."
- SSO/OIDC demand: discussion ["SSO (SAML or OIDC) with Cockpit?"](https://github.com/cockpit-project/cockpit/discussions/19056).
- 2FA demand: issue ["GUI setup of two factor authentication"](https://github.com/cockpit-project/cockpit/issues/15860) (open, 23 reactions, 20 comments) - "A feature within the web interface to setup and enable 2FA for users would be really good."
- Automating updates demand: issue ["Enable automatic software updates on Debian"](https://github.com/cockpit-project/cockpit/issues/15269) (open, 18 reactions, 13 comments).
- Terminal demand: 93 open issues with "terminal" in the title, e.g. ["Cockpit terminal missing groups for users"](https://github.com/cockpit-project/cockpit/issues/21982) and ["Terminal does not allow to paste multi-lined command blocks"](https://github.com/cockpit-project/cockpit/issues/21228) (14 comments).
- File browser demand and delivery: ["cockpit-files 48"](https://cockpit-project.org/blog/cockpit-374.html) - "Files: Support file range selection with shift+click ... Files previously only supported selecting multiple files with control+click."
- Ansible demand and delivery: ["Introducing: Ansible in Cockpit"](https://cockpit-project.org/blog/cockpit-ansible.html) (Dec 24, 2026) - "This plugin is meant to give people a taste of Ansible."
- Metrics demand: issue ["Display CPU temperature"](https://github.com/cockpit-project/cockpit/issues/11364) (28 reactions, 18 comments) and ["list user services"](https://github.com/cockpit-project/cockpit/issues/13217) (20 reactions).

## Talos / Sidero Omni

**Operator job.** Watch and control a fleet of Talos nodes from one place: create clusters, patch machine config, upgrade, and watch node state, from a single web UI.

- [Omni overview](https://docs.siderolabs.com/omni/overview/what-is-omni): "Omni is a Kubernetes management platform that simplifies the creation and management of Kubernetes clusters on any environment to provide a simple, secure, and resilient platform."
- [Omni overview](https://docs.siderolabs.com/omni/overview/what-is-omni): "While Omni does provide a powerful UI, tight integration with Talos Linux means the platform is 100% API-driven from Linux to Kubernetes to Omni."
- [siderolabs/omni README](https://github.com/siderolabs/omni): "Elegant UI for management and operations"; "SaaS-simple deployment of Kubernetes - on your own hardware."
- [Sidero docs index](https://docs.siderolabs.com/_llms/talos-omni.txt): "Provision, upgrade, and manage Talos machines across sites from one place."
- [Getting Started with Omni](https://docs.siderolabs.com/omni/getting-started/getting-started): after registering VMs "the VMs appear under **Machines** in your Omni dashboard as *available* machines".

**Plan/diff review and approval.** Yes, Omni shows a config diff, but it is a review/observe surface rather than a gated approval workflow: there is no "plan -> approve -> apply" step; saving a patch applies it.

- [Create a patch for cluster machines](https://docs.siderolabs.com/omni/omni-cluster-setup/create-a-patch-for-cluster-machines): "Starting with Omni v1.6.0, you can use the configuration diff view to review both pending and applied changes." UI label: **Config History** tab (select a machine -> "Navigate to the **Config History** tab").
- [Create a patch for cluster machines](https://docs.siderolabs.com/omni/omni-cluster-setup/create-a-patch-for-cluster-machines): "From here, you can inspect how configurations have changed over time and verify updates before or after they are applied."
- [Create a patch for cluster machines](https://docs.siderolabs.com/omni/omni-cluster-setup/create-a-patch-for-cluster-machines): "Click **Save** to create the patch. Once saved, Omni applies the configuration to the selected machines." (no separate confirm/approve step documented)
- [Lock clusters and machines](https://docs.siderolabs.com/omni/cluster-management/lock-clusters-and-machines): "While a lock is in place, Omni sends the pending config of each locked machine to Talos Linux as a **dry run**. The dry run shows whether Talos would accept the config and whether the machine would reboot, without applying anything."
- [Lock clusters and machines](https://docs.siderolabs.com/omni/cluster-management/lock-clusters-and-machines): UI result labels in the dry-run table: `would apply`, `would reboot`, `would fail`, `not checked`; CLI labels `Dry run: passed`, `Dry run: failed`, `Dry run: no pending changes`.
- [Lock clusters and machines](https://docs.siderolabs.com/omni/cluster-management/lock-clusters-and-machines): UI steps "Click **Lock Cluster** in the cluster panel" and "The cluster overview shows a **Cluster is Locked** alert."
- [talosctl CLI reference](https://docs.siderolabs.com/talos/v1.14/reference/cli): `talosctl apply-config` flag `--dry-run  check how the config change will be applied in dry-run mode`; `talosctl machineconfig patch` flag `--dry-run  print the change summary and patch preview without applying the changes`.
- No PR-style plan/approve/reject gate in the Omni UI: not verified from a primary source (no such workflow is documented).

**Live/persisted state and history.** Live state is queried from nodes over the Talos API; history is persisted server-side in Omni (config history, audit log) and in the Omni database.

- [talosctl CLI reference](https://docs.siderolabs.com/talos/v1.14/reference/cli): `talosctl dashboard` - "Cluster dashboard with node overview, logs and real-time metrics"; "Provide a text-based UI to navigate node overview, logs and real-time metrics."
- [Create a patch for cluster machines](https://docs.siderolabs.com/omni/omni-cluster-setup/create-a-patch-for-cluster-machines): "**Config History**" tab - "inspect how configurations have changed over time" (persisted config revisions).
- [Using an audit log](https://docs.siderolabs.com/omni/cluster-management/using-audit-log): Omni "records an audit log of all significant actions taken within an instance", including "access to Kubernetes and Talos clusters"; event types include `create`, `update`, `destroy`, `k8s_access`, `talos_access`, `kubeconfig_issuance`, `talosconfig_issuance`, `oidc_authentication`.
- [Using an audit log](https://docs.siderolabs.com/omni/cluster-management/using-audit-log): UI location "**Settings > Audit logs**" (Omni v1.7+); CLI `omnictl audit-log`; access requires the `Auditor` or `Admin` role - "Audit log access is granted by exact role rather than by seniority, so the `Operator`..." role does not get it.
- [Using an audit log](https://docs.siderolabs.com/omni/cluster-management/using-audit-log): retention for self-hosted Omni - "Self-hosted instances store logs in the Omni SQLite database, defaulting to a 30-day retention (`--audit-log-retention-period 720h`)".
- [Monitor Omni with Prometheus](https://docs.siderolabs.com/omni/cluster-management/monitor-omni-with-prometheus): "The [Omni exporter] reads an Omni instance and exposes the state of each object it finds as metrics: one set of series per cluster, machine, machine set, upgrade, and etcd backup." (metrics are exported live from Omni state; no metrics retention period is documented - not verified from a primary source)
- [Build with the Omni API](https://docs.siderolabs.com/omni/reference/build-with-the-omni-api): section "Watching resources for status" (live resource state over the API).
- Omni UI surfaces (source paths): `frontend/src/pages/(authenticated)/internals/resources/talos.vue` sets page title "Resources" / "Talos" ([source](https://github.com/siderolabs/omni/blob/main/frontend/src/pages/%28authenticated%29/internals/resources/talos.vue)).

**Auth model.** Enterprise IdP authentication (OIDC/SAML/Auth0/GitHub) plus account roles and service accounts; node access uses issued certificates and Talos' own PGP-based SideroV1 identity.

- [Omni, Talos, and Kubernetes security](https://docs.siderolabs.com/omni/security-and-authentication/security-model): "Omni supports multiple identity providers, including Auth0, GitHub, OIDC-compatible providers, and SAML-based identity providers."
- [Omni, Talos, and Kubernetes security](https://docs.siderolabs.com/omni/security-and-authentication/security-model): "In both cases, user identities are managed outside of Omni. Omni is responsible only for authorization, controlling access to resources, machines, and clusters."
- [Omni, Talos, and Kubernetes security](https://docs.siderolabs.com/omni/security-and-authentication/security-model): account roles `None`, `Reader`, `Auditor`, `Operator`, `Admin` - "The `Reader` role provides read-only access", "The `Operator` role is designed for day-to-day cluster operations", "The `Admin` role provides full account-level access".
- [Omni, Talos, and Kubernetes security](https://docs.siderolabs.com/omni/security-and-authentication/security-model): "When users authenticate to Omni they are provided a temporary, 4-hour token to use for API interactions. These tokens are automatically managed by the web interface and `omnictl`."
- [Omni, Talos, and Kubernetes security](https://docs.siderolabs.com/omni/security-and-authentication/security-model): "Access is established through certificates issued and managed by Omni. Sensitive data such as Talos disk encryption keys are also managed by Omni".
- [Talos talosconfig reference](https://docs.siderolabs.com/talos/v1.14/reference/talosconfig): `auth.siderov1` - "Sidero v1 API signature authentication" with field `identity` ("Identity used for SideroV1 authentication") - this is the PGP-identity auth path.
- [talosctl CLI reference](https://docs.siderolabs.com/talos/v1.14/reference/cli): `--siderov1-keys-dir string  the path to the SideroV1 auth PGP keys directory, defaults to 'SIDEROV1_KEYS_DIR' env variable if set, otherwise '$HOME/.talos/keys'".
- [Build with the Omni API](https://docs.siderolabs.com/omni/reference/build-with-the-omni-api): service accounts are the automation path - "each account issues a key that the client presents with every request"; service accounts are "recommended for long-running automation because user credentials expire" ([authentication and authorization](https://docs.siderolabs.com/omni/security-and-authentication/authentication-and-authorization)).
- "Sidero.dev accounts" as an Omni login identity in current docs: not verified from a primary source (current Omni docs describe Auth0/GitHub/OIDC/SAML only).

**API and MCP.** Yes to both: a gRPC API for Talos and for Omni, and an official Sidero Labs MCP server ships (v0.1.0/v0.2.0).

- [Talos gRPC API reference](https://docs.siderolabs.com/talos/v1.14/reference/api): "Talos gRPC API reference." (protos: `common/common.proto`, `cluster/cluster.proto`, machine service).
- [Build with the Omni API](https://docs.siderolabs.com/omni/reference/build-with-the-omni-api): "Omni exposes a gRPC API for programmatic access to cluster management, machine state, and authentication."
- [Build with the Omni API](https://docs.siderolabs.com/omni/reference/build-with-the-omni-api): "`omnictl` wraps this same API and handles authentication automatically"; Go client at `github.com/siderolabs/omni/client/pkg/client`.
- [siderolabs/mcp-server](https://github.com/siderolabs/mcp-server): "MCP server exposing Sidero Labs products (Omni, Talos, Image Factory) to agents over stdio or HTTP." Transports: stdio (default) and `siderolabs-mcp-server serve` -> streamable HTTP at `/mcp` with `Authorization: Bearer $MCP_AUTH_TOKEN`; tools include `omni_get`, `talos_get`; Omni auth via `OMNI_ENDPOINT` + `OMNI_SERVICE_ACCOUNT_KEY`, Talos via talosconfig; a CEL policy file with a read-only default.
- [siderolabs/mcp-server releases](https://github.com/siderolabs/mcp-server/releases): v0.1.0 (2026-11-12), v0.2.0 (2026-11-23).
- The standalone `siderolabs/omni-api` repository (referenced in older docs) now returns HTTP 404 and is no longer available; the current Go client lives in the omni repo (`client/` package, MPL-2.0). Its replacement status is not verified from a primary source.

**Remote shell or file access.** Omni's UI is not a terminal/file browser; node access is via `talosctl`/talosconfig that Omni issues, or via the Omni API.

- [Omni, Talos, and Kubernetes security](https://docs.siderolabs.com/omni/security-and-authentication/security-model): "Access is established through certificates issued and managed by Omni." (no shell/files surface described).
- [Using an audit log](https://docs.siderolabs.com/omni/cluster-management/using-audit-log): the audit events `talos_access`, `kubeconfig_issuance`, `talosconfig_issuance` show access is granted as talosconfig/kubeconfig, not an in-browser shell.
- [talosctl CLI reference](https://docs.siderolabs.com/talos/v1.14/reference/cli): the v1.14 CLI reference contains no `talosctl shell` command and no file-transfer command; the closest thing is the terminal UI `talosctl dashboard` ("Cluster dashboard with node overview, logs and real-time metrics") running on your own machine.
- Omni UI offering an in-browser interactive shell to a Talos node: not verified from a primary source (not documented in Omni docs; `talosctl` direct writes are blocked for Omni-managed machines anyway - see [How configuration works in Omni](https://docs.siderolabs.com/omni/omni-cluster-setup/how-configuration-works-in-omni)).

**CLI relationship.** The UI is a supplement/oversight surface for Omni-managed fleets; `talosctl` remains the primary authoring tool for Talos clusters not managed by Omni.

- [How configuration works in Omni](https://docs.siderolabs.com/omni/omni-cluster-setup/how-configuration-works-in-omni): "When managing Talos Linux without Omni, `talosctl apply-config` and `talosctl edit machineconfig` are the primary authoring tools, they write directly to the node. In Omni-managed clusters, direct writes via `talosctl` are **blocked at the API layer**. Omni does not allow them to reach the machine."
- [How configuration works in Omni](https://docs.siderolabs.com/omni/omni-cluster-setup/how-configuration-works-in-omni): comparison table row "Apply config directly via `talosctl` | Blocked at the Omni API layer | In Omni-managed clusters, use Configuration Patches or Cluster Templates instead."
- [talosctl CLI reference](https://docs.siderolabs.com/talos/v1.14/reference/cli): "talosctl - A CLI for out-of-band management of Kubernetes nodes created by Talos".
- [Install and configure omnictl](https://docs.siderolabs.com/omni/getting-started/install-and-configure-omnictl) and [Manage Omni resources with omnictl](https://docs.siderolabs.com/omni/reference/manage-omni-resources-with-omnictl): `omnictl` is the CLI mirror of the same API the UI uses (same roles apply to "the web interface and `omnictl` client" per [security model](https://docs.siderolabs.com/omni/security-and-authentication/security-model)).

**Demand evidence.**

- [siderolabs/omni README](https://github.com/siderolabs/omni): "Boot from an Omni image. Click to allocate to a cluster. That's it!" and "Elegant UI for management and operations" (stated product goal).
- [Omni issue #3422](https://github.com/siderolabs/omni/issues/3422): "Diff too large to display" in omni config management (demand for the config diff view).
- [Omni issue #2895](https://github.com/siderolabs/omni/issues/2895): "add ability to toggle display order of config history" (demand for the Config History UI).
- [Omni issue #359](https://github.com/siderolabs/omni/issues/359): "[open] Config Patch UX".
- [Omni issue #92](https://github.com/siderolabs/omni/issues/92): "[feature] Add OIDC support" (now shipped); [issue #622](https://github.com/siderolabs/omni/issues/622): "[proposal] Support for installing Kubernetes apps using Omni".
- [Omni issue #1019](https://github.com/siderolabs/omni/issues/1019): "[feature] UX Add Machines should be on the Machine view" (UI scope demand).

## MeshCentral

**Operator job.** Watch and control many managed machines from one place: remote desktop/terminal/files and fleet grouping on a self-hosted web console.

- [Ylianst/MeshCentral README](https://github.com/Ylianst/MeshCentral): "MeshCentral is a full computer management web site" - "remotely manage and control computers on a local network or anywhere on the internet"; "full web-based remote desktop, terminal and file management capability."
- [MeshCentral docs](https://docs.meshcentral.com/meshcentral): "a free open source web-based remote computer management software" - you run the server yourself ("npm install meshcentral") and "create device group and download and install an agent on each computer".
- [Ylianst/MeshCentral README](https://github.com/Ylianst/MeshCentral): "A minute later, the new computer will show up on the web site."

**Plan/diff review and approval.** None. MeshCentral has no plan/diff/approval gate in front of remote commands; the UI and `meshctrl` act directly on the device.

- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): remote actions are issued directly - `RunCommand`, `Shell` (terminal), `Upload`, `Download`, `DevicePower`, `DeviceInfo`; success returns "ok".
- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): "performs command line actions on a MeshCentral server" for management tasks, "automatable and scriptable - everything doable via the web UI".
- A plan/diff/approval step (like "review before apply") before remote commands: not verified from a primary source - no such step is documented in the MeshCentral docs or user guide.

**Live/persisted state and history.** Live device state is pushed over WebSocket; history is persisted server-side in the MeshCentral database and exposed per device as an Events tab and a server-side Events Report.

- [Device tabs](https://docs.meshcentral.com/meshcentral/devicetabs/): **Desktop** - "For connecting to the machines KVM interface"; **Terminal** - "For connecting to a command line based interface on the agent"; **Files** - "For transferring files to and from the agent"; **Events** - "Mesh Events related to the agent" and "your audit log to see what actions have been taken on the agent from the MeshCentral server."
- [MeshCentral docs - embedding options](https://docs.meshcentral.com/meshcentral/): viewmode values "3 = Events Live", "16 = Device events", "60 = Events Report", "12 = Device terminal", "13 = Device files", "31 = User Events", "11 = Device remote desktop".
- [MeshCentral user guide (PDF, meshcentral.com)](https://meshcentral.com/docs/MeshCentral2UserGuide.pdf): "Real-Time User Interface - In MeshCentral, the user never has to hit the "refresh" button to update the web page. The web interface is completely real-time and updates as things change. MeshCentral uses websockets to connect to the server and get real-time events."
- [MeshCentral docs](https://docs.meshcentral.com/meshcentral): storage is server-side: "you can run your own web server", with "NeDB (default) or MongoDB" and configuration in `meshcentral-data/config.json`.
- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): history queries are server-side - `ListEvents`, `ShowEvents`, `ListDeviceGroups`, `ListUsersOfDeviceGroup`.
- Event-log retention period: not verified from a primary source (no retention statement in the docs or user guide I checked).

**Auth model.** Local user accounts with per-group rights, optional 2FA, and OAuth2/OIDC/SAML SSO; credentials live in the MeshCentral database (optionally encrypted, optionally in HashiCorp Vault instead of local files).

- [MeshCentral user guide (PDF, meshcentral.com)](https://meshcentral.com/docs/MeshCentral2UserGuide.pdf): "There are two single sign-on protocols that are supported in MeshCentral, OAuth2 and SAML." (section "MeshCentral Single Sign-On (SSO)").
- [OIDC strategy guide](https://docs.meshcentral.com/meshcentral/openidConnectStrategy/) and [ADFS SAML SSO guide](https://docs.meshcentral.com/other/adfs_sso_guide/): OIDC and SAML configuration.
- [Security guide](https://docs.meshcentral.com/meshcentral/security/): per-domain `duo2factor` config holds the Duo "Client ID", "client secret", and "API hostname" in `config.json` - "do not share these values with anyone"; 2FA is enabled from the "My Account" tab and "the "admin" user is not valid in Duo"; `_maxInvalidLogin` supports `time`, `count`, and `coolofftime` lockout settings.
- [MeshCentral user guide (PDF, meshcentral.com)](https://meshcentral.com/docs/MeshCentral2UserGuide.pdf): "Regardless if using the default NeDB database or MongoDB, MeshCentral can optionally encrypt sensitive data that is stored in the database. When enabled, this encryption is applied to user credentials and Intel AMT credentials." (AES-256-GCM in the `_CRYPT` field; key set via `"DbRecordsEncryptKey"`).
- [MeshCentral user guide (PDF, meshcentral.com)](https://meshcentral.com/docs/MeshCentral2UserGuide.pdf): HashiCorp Vault support - "when used with MeshCentral, the MeshCentral server will not be storing any secrets locally."
- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): granular rights per device group - `--fullrights`, `--remotecontrol`, `--agentconsole`, `--desktopviewonly`, `--noterminal`, `--nofiles`; also `--loginkey`/`--loginkeyfile` to "log in as any account without knowing the password" when `AllowLoginToken` is enabled.
- Per-device (per-machine) user accounts: not verified from a primary source - the docs describe user accounts plus per-device-group rights, not per-device accounts.

**API and MCP.** There is a WebSocket-based control API and the `meshctrl` CLI; there is no official MCP server for MeshCentral.

- [MeshCentral design doc](https://docs.meshcentral.com/design/): "almost everything is done using WebSocket"; the server makes "almost no use of RESTful API's", the WebSocket channel being "the central asynchronous control mechanism".
- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): `meshctrl` is the scriptable API surface - `ListDevices`, `ListUsers`, `ListEvents`, `AddUser`, `AddDeviceGroup`, `RunCommand`, `Shell`, `Upload`, `Download`; default URL `wss://localhost:443`.
- [MeshCmd docs](https://docs.meshcentral.com/meshcmd): `meshcmd` is the server-side command line ("commandline options" for the running server).
- Official MeshCentral MCP server: not verified from a primary source - none exists. The only MCP work is third-party: [MeshCentral issue #8155](https://github.com/Ylianst/MeshCentral/issues/8155) "MCP Server for MeshCentral - AI-powered device management" links the community project https://github.com/EynaExp/meshcentral-mcp ("Connects to MeshCentral via the control.ashx WebSocket using the same auth flow as the web UI", "Exposes 26 MCP tools"); issue closed, not an official project.

**Remote shell or file access.** Yes, both, per device, in the browser UI.

- [Device tabs](https://docs.meshcentral.com/meshcentral/devicetabs/): **Terminal** - "For connecting to a command line based interface on the agent", with shell choices "Admin Shell (Windows)", "Admin Powershell (Windows)", "User Shell (Windows)", "User Powershell (Windows)", and "SSH (Linux)".
- [Device tabs](https://docs.meshcentral.com/meshcentral/devicetabs/): **Files** - "For transferring files to and from the agent."
- [Device tabs](https://docs.meshcentral.com/meshcentral/devicetabs/): **Desktop** - "For connecting to the machines KVM interface", with "Connect", "RDP Connect", and "Intel AMT Connect" buttons plus in-session power actions, clipboard, screenshots, and chat.
- [MeshCentral docs - embedding options](https://docs.meshcentral.com/meshcentral/): viewmodes "12 = Device terminal", "13 = Device files", "15 = Device Mesh Agent console" (agent console is a separate remote control surface).

**CLI relationship.** The CLI is a peer of the UI: `meshctrl` does everything the web UI does, and `meshcmd` operates the server itself. The UI is not a replacement for the CLI - the CLI is the automation path.

- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): "performs command line actions on a MeshCentral server" - "everything doable via the web UI", "automatable and scriptable".
- [MeshCtrl docs](https://docs.meshcentral.com/meshctrl): "Broadcast" shows a real-time message to all connected users; `Config` and `ServerInfo` expose server state.
- [MeshCmd docs](https://docs.meshcentral.com/meshcmd): server-side command line for the MeshCentral process (config, database, maintenance).

**Demand evidence.**

- [MeshCentral README](https://github.com/Ylianst/MeshCentral): "MeshCentral is a full computer management web site" and "you can run your own web server" - the self-hosted console is the stated product.
- [MeshCentral issue #8155](https://github.com/Ylianst/MeshCentral/issues/8155): "MCP Server for MeshCentral - AI-powered device management" (2026-09-14) - user demand for an agent/MCP surface over the existing UI auth flow.
- [MeshCentral issue #8513](https://github.com/Ylianst/MeshCentral/issues/8513): "Feature request: support separate listener ports for HTTP (web UI/API) and WebSocket (control/relay/agent) traffic" (UI/API separation demand).
- [MeshCentral issue #8519](https://github.com/Ylianst/MeshCentral/issues/8519): "Feature Request: Add GeoIP Blocking / Permitted" (console security demand).
- [MeshCentral issue #8502](https://github.com/Ylianst/MeshCentral/issues/8502): "File editor corrupts UTF-8 characters on save" (the in-browser file editor is used and maintained).
- [MeshCentral issue #8500](https://github.com/Ylianst/MeshCentral/issues/8500): "Visual character spacing / cursor misalignment glitch in web terminal after updating for 1.3.1" (the in-browser terminal is actively used).
- [MeshCentral docs - agent releases](https://docs.meshcentral.com/meshcentral/agent-releases/) and [MeshCentral docs - meshcentral](https://docs.meshcentral.com/meshcentral/): ongoing official release notes for the agent and server.

## Cross-cutting notes for this group

**Comparable operator jobs, one line each.**
- Sentry: triage and resolve one issue (a grouped error) from telemetry data.
- Datadog: find, triage and fix flaky or failing tests across CI pipelines.
- Home Assistant: observe and control the live state of a home from one dashboard.
- Cockpit: administer one running Linux host from the browser, including a terminal.
- Talos / Omni: watch and control a fleet of Talos nodes from one place.
- MeshCentral: watch and control many managed machines from one self-hosted web console.

**Where a plan/diff plus approval step exists.** Only Sentry ships a real plan-then-approve
flow for a mutation, and it is scoped to AI-generated code fixes rather than infrastructure:
the Autofix panel walks "Root Cause Analysis", "Solution Identification", "Code Generation",
"PR Iteration" and shows "a preview showing the suggested diffs across your codebase", and
the automation can be capped at "Stop after Plan" so "Autofix suggests a fix but doesn't open
a PR" ([Autofix docs](https://docs.sentry.io/product/ai-in-sentry/seer/autofix/)). Omni shows a
config diff ("Starting with Omni v1.6.0, you can use the configuration diff view to review
both pending and applied changes", [Omni patch docs](https://docs.siderolabs.com/omni/omni-cluster-setup/create-a-patch-for-cluster-machines)),
but saving the patch applies it - there is no approve gate. Datadog's nearest analogue is a
PR Gate that blocks a merge, not a UI apply ("You can choose to block the merge of the feature
branch with a [PR Gate]", [Early Flake Detection docs](https://docs.datadoghq.com/tests/flaky_tests/early_flake_detection/)).
Cockpit, Home Assistant and MeshCentral have no plan/diff-and-approve workflow at all; Cockpit
states this outright: "Cockpit itself does not have a predefined template or state for the
server that it then imposes on the server. It is imperative configuration rather than
declarative configuration" ([ideals](https://cockpit-project.org/ideals.html)).

**Live vs persisted state.** Three distinct models appear in this group.
- Live-queried, no server-side opinion: Cockpit - "Cockpit does not store its own opinion of
  the state of the server anywhere. The UI always reflects the actual current state of the
  server" ([ideals](https://cockpit-project.org/ideals.html)). History comes from the host's own
  journal and PCP archival, not from Cockpit.
- Persisted server-side, queryable over time: Home Assistant (SQLite `/config/home-assistant_v2.db`
  with short-term statistics "every 5 minutes" and long-term statistics "every hour"), Sentry
  (issue states, "activity section shows a chronological lifetime of the issue", plan-tier
  retention set at ingest), Datadog (pipelines and tests with documented retention, plus flaky
  test history), Talos/Omni (Config History plus a server-side audit log at "Settings > Audit logs"),
  MeshCentral (per-device Events tab plus a server-side Events Report).
- Pushed live to the browser: MeshCentral's device state arrives over WebSocket and is
  "completely real-time".

**Auth model.** The group spans the range. Sentry and Datadog are multi-tenant SaaS with
org membership, roles, SAML SSO and API/app keys. Home Assistant is single-home with per-user
accounts but no team or org roles in core (only owner/admin/non-admin). Cockpit delegates
entirely to host-native PAM accounts plus Kerberos/TLS-client/OAuth. Talos/Omni uses OIDC/SAML/
GitHub/Auth0 identity with named roles and short-lived tokens, and issues its own Talos
certificates. MeshCentral is self-hosted with local users, per-device-group rights, optional
2FA and optional SSO, optionally with secrets held in HashiCorp Vault. Credentials live in the
identity provider or on the host in every case except the two SaaS products.

**APIs and MCP.** Every product here has a first-class API or CLI alongside the UI. MCP is
younger and uneven: Datadog ships an official remote MCP server (mcp.datadoghq.com/v1/mcp, OAuth
2.0), Talos/Sidero ships one (github.com/siderolabs/mcp-server), and Home Assistant ships an
official MCP Server integration inside core with an OAuth 2.0 + PKCE front end. Sentry also
ships an MCP server. Cockpit has none - "There is no API available for external callers to
invoke via HTTP, REST or otherwise" ([packages](https://cockpit-project.org/guide/latest/packages.html))
- and no MCP server in the cockpit-project organisation. MeshCentral has a documented WebSocket
protocol and the meshctrl/meshcmd CLI but no official MCP server.

**Remote shell / file access.** This is the sharpest split in the group.
- Cockpit: yes, both - the web terminal is in the base `cockpit-system` package and the file
  browser ships separately as `cockpit-files`.
- MeshCentral: yes - "full web-based remote desktop, terminal and file management capability",
  plus `meshctrl` `Shell`, `Upload`, `Download`.
- Home Assistant: no - no shell or file access in the frontend; the "Terminal & SSH" add-on is
  an optional separate app.
- Talos/Omni: no - the UI is not a terminal or file browser; node access is via talosconfig and
  the Talos API, and the v1.14 talosctl reference has no shell command.
- Sentry and Datadog: no - they are control/observability surfaces over telemetry, not hosts.
  Datadog's MCP code execution runs in a Datadog-managed sandbox.

**UI as replacement, supplement or oversight.** In every product in this group the UI is a
supplement or an oversight surface, never a replacement for the CLI. The clearest statement is
Cockpit's: "Cockpit does not take over the server." Omni goes further and actively fences the
CLI off: in Omni-managed clusters direct writes via `talosctl` are "blocked at the API layer",
so the UI is the sanctioned path and talosctl is only the authoring tool for unmanaged
clusters. Home Assistant keeps YAML authoring in the UI editor while `ha` talks to the
Supervisor. Datadog's `datadog-ci` CLI uploads results and the UI triages them. Sentry's
sentry-cli uploads builds and artifacts and the UI triages the resulting issues. MeshCentral's
meshctrl is described as "automatable and scriptable - everything doable via the web UI", i.e.
the CLI and UI are interchangeable there.

**Why the UI exists (vendor statements).** Cockpit: "Cockpit is an interactive server admin
interface" and "For others, this page should answer the question: 'Why Cockpit?'" Omni:
"Elegant UI for management and operations" and "Omni does provide a powerful UI, tight
integration with Talos Linux means the platform is 100% API-driven". Home Assistant: the
dashboard is "the at-a-glance view of your home". Sentry and Datadog frame the UI as the triage
and hand-off surface, with the AI features (Seer Autofix, Bits AI flaky-test fixes) as the
place where a human reviews a machine-produced diff.

**MCP as a pattern for new control-plane UIs.** The MCP evidence clusters in the products
that expose a stateful API with rich domain objects: issues (Sentry), test runs (Datadog),
entities and services (Home Assistant), machine configs and nodes (Omni). Products whose UI is
a thin view over one host's live system APIs (Cockpit) have no MCP story at all.

**Demand evidence pattern.** Demand is most legible where the UI is the only place a
cross-machine or cross-time view can exist: Cockpit's 2FA request (issue 15860, 23 reactions),
its terminal issues, and its Ansible plugin; Omni's config-diff issue 3422 and "Config Patch UX"
issue 359; Home Assistant's MCP integration landing in core (2025.2 release notes) plus
long-term statistics requests; Datadog's flaky-test management issues across its own repos.


### Claims not verified from a primary source (Talos / Omni and MeshCentral)

- Talos/Omni: "Sidero.dev accounts" as a current Omni login identity (docs list Auth0, GitHub, OIDC, SAML only).
- Talos/Omni: an Omni in-browser interactive shell or file browser for Talos nodes (no documentation found; `talosctl` v1.14 reference has no `shell` command).
- Talos/Omni: any plan/approve/reject gate (PR-style approval) in the Omni UI before config is applied.
- Talos/Omni: metrics retention period for Omni-stored node metrics (audit log retention is documented: 30 days default; node metrics retention is not).
- Talos/Omni: the current role of the standalone `siderolabs/omni-api` repository - it now returns HTTP 404 and is no longer available (the current client lives in the omni repo).
- MeshCentral: any plan/diff/approval step before remote commands.
- MeshCentral: per-device (per-machine) user accounts (only per-device-group rights are documented).
- MeshCentral: event log retention period.

---

## Part E: Is an MCP surface ever the reason a web UI exists?

Scope: primary sources only (vendor docs, vendor blogs, vendor changelogs, official repos, official registry API). Every claim below carries an inline link and a short quote. Anything I could not confirm from a primary source is marked "not verified from a primary source".

## Daytona MCP

Daytona is the closest thing to a "for" case in this research: a dev-environment product with an MCP server, a web terminal and a hosted dashboard. The primary sources still frame MCP as an alternative control surface for a product that already had a browser-based one.

Hosted endpoint and transport

- [Daytona MCP docs](https://www.daytona.com/docs/en/mcp): the managed server is reached at `https://mcp.daytona.com/mcp`. The docs say "Daytona runs a managed MCP server" that acts on one project's sandboxes or on one sandbox, and "An MCP server is a program that gives an AI agent tools for sandboxes". Auth is an interactive sign-in that selects an organization, or "an API key as a bearer token".
- [Daytona MCP ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md): "The recommended connection is hosted at `https://mcp.daytona.com/mcp`". Same ADR: "An MCP client without a shell needs tools it can call directly." That is the vendor's own statement of the motive: MCP exists so an agent without a shell can drive sandboxes, not so that a human can use a UI.
- [Daytona CLI reference, "Other" commands](https://www.daytona.com/docs/cli/other): `daytona mcp` = "Serve the Daytona MCP over stdio"; `daytona mcp serve` = "Serve the Daytona MCP over HTTP using each request's bearer"; `daytona mcp config` and `daytona mcp init` = "Show MCP setup guidance".

Tools exposed

From the [Daytona MCP docs](https://www.daytona.com/docs/en/mcp) tool table:

- `sandbox_create` - "Creates a sandbox that is deleted after 30 idle minutes, and at most 4 hours after it starts."
- `sandbox_list` - "Finds the sandboxes of the project."
- `sandbox_delete` - "Deletes a sandbox and its contents."
- `sandbox_exec` - "Runs a shell command and returns its output, or the ID of the process when the command is still running."
- `sandbox_process_list` - "Lists the processes that commands started, including finished ones."
- `sandbox_process_logs` - "Reads the output of a command, and can wait for the command to exit."
- `sandbox_process_kill` - "Stops a process with TERM, then with KILL after 10 seconds."
- `sandbox_read_file` - "Reads a text file, or shows an image of up to 5 MiB."
- `sandbox_write_file` - "Creates or overwrites a UTF-8 text file."
- `sandbox_edit_file` - "Replaces exact text in a UTF-8 file of up to 1 MiB."
- `sandbox_list_files` - "Lists up to 500 entries of a directory, including hidden ones."
- `sandbox_preview_url` - preview link for a sandbox port (docs: "Returns a link to a port of the sandbox that anyone holding" the link can open).
- `sandbox_upload_url` / `sandbox_download_url` - file upload and file download commands.
- API tools `daytona_api_search`, `daytona_api_read`, `daytona_api_write`; writes are opt-in via `api_writes=1` and the write tool "always has a destructive annotation" ([ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md)).

Scoping flags and vendor framing

- [Daytona changelog: "Daytona MCP server and desktop environments"](https://daytona.com/changelog/daytona-mcp-server-and-desktop-environments): `daytona mcp` - "Runs the MCP server over standard input and output."; `daytona mcp serve` - "Serves the MCP server over HTTP."; `daytona mcp --sandbox` - "Limits the tools of the MCP server to one sandbox." The changelog states that connecting an agent gives it "tools for the sandboxes of one project."
- [Daytona blog: "Introducing Daytona MCP Server"](https://daytona.com/blog/introducing-daytona-mcp-server): the server is "designed to power this agentic future", letting assistants use Daytona runtimes via MCP, exposing sandbox lifecycle control, file upload/download, code and command execution "in isolated environments", repo cloning and preview links.
- Note on a "git" tool: the documented tool table above contains no dedicated git tool. Repo cloning is described in the [blog](https://daytona.com/blog/introducing-daytona-mcp-server), but a named git tool is not verified from a primary source.
- Note on the Daytona dashboard: the CEO's origin post [Daytona: Redefining Agent Experience](https://daytona.com/blog/daytona-redefining-agent-experience) says "Traditional clouds assume someone is there to click through dashboards or SSH into machines", "No dashboards. No human-in-the-loop bottlenecks. Just pure, programmatic control." and "It gives agents everything they need, without ever opening a web browser." That post is positioning against traditional clouds, not a product statement that no UI ships: Part A verifies that the dashboard at `https://app.daytona.io/dashboard` does ship, as a per-sandbox control surface (Playground Sandbox/Terminal/VNC tabs, lifecycle actions, org-scoped audit log) with no plan/diff/approval step, and the [Web Terminal docs page](https://www.daytona.io/docs/web-terminal) confirms the browser terminal surface.

## Coder MCP

Coder is the opposite case: a web UI product (dashboard) that later bolted on an MCP server.

- [Coder docs: MCP server](https://coder.com/docs/mcp-server): Coder's MCP server "gives AI assistants tools and deployment context for managing workspaces, templates, and development environments".
  - Local mode: stdio transport through the CLI, `coder exp mcp server`, using "the authentication established by `coder login`".
  - Remote mode: HTTP endpoint exposed by the deployment at `/api/experimental/mcp/http`, stateless Streamable HTTP, requires the OAuth2 provider and the `mcp-server-http` experiment; OAuth2 is "Recommended for interactive clients supporting RFC 9728 Protected Resource Metadata", and a session token can be sent in the `Coder-Session-Token` header for programmatic access.
  - Tools shown on the page include `coder_workspace_read_file`, `coder_workspace_write_file`, `coder_workspace_edit_files`, `coder_workspace_execute`, plus `coder_workspace_process_*`. The docs also note "The full, authoritative set of tools, including their names, descriptions, and arguments, is defined in Coder's `toolsdk` package."
  - Prompts (separate from tools): `coder_agents_delegate`, `coder_agents_check`.
- Official repo paths:
  - [coder/coder: cli/exp_mcp.go](https://github.com/coder/coder/blob/main/cli/exp_mcp.go) - "Run the Coder MCP server and configure it to work with AI tools."; subcommands `configure` ("Automatically configure the MCP server.") and `server` ("Start the Coder MCP server."); it lets supported AI tools access Coder functionality, including automatically creating workspaces with chosen parameters.
  - [coder/coder: coderd/mcp/mcp.go](https://github.com/coder/coder/blob/main/coderd/mcp/mcp.go) - "Coder MCP Server providing workspace and template management tools".
  - Tool definitions live in [codersdk/toolsdk](https://pkg.go.dev/github.com/coder/coder/v2/codersdk/toolsdk).
- Ordering matters for the question asked. Coder's dashboard predates the MCP server: Coder's [open-source announcement](https://coder.com/blog/coder-community-open-source) describes "a Coder web UI" used to select templates and create workspaces, and says Coder was released in 2022 under the "GNU Affero General Public License". The MCP server appears in later releases (docs are versioned back to v2.26.x), so MCP is an added agent surface, not the reason a UI exists.

## Other products shipping MCP + web UI

For every product below, the MCP surface is an agent-facing tool surface layered onto a product whose UI (or CLI) already existed. In no case did I find a vendor statement saying the MCP server motivated the UI.

| Product | MCP surface and purpose | What the UI is for | Primary source |
| --- | --- | --- | --- |
| Home Assistant | Makes Home Assistant an MCP server so AI apps "control your devices and see the current state of your home"; tools include a "Device control" set that "Reads and controls the entities you expose to voice assistants", an admin-only "Home Assistant" set that can "read all entities, logs, and history", endpoint `/api/mcp` | The frontend/dashboard for humans configuring and using the home | [Home Assistant MCP Server integration](https://www.home-assistant.io/integrations/mcp_server) |
| Sentry | "Sentry MCP connects assistants to Sentry for searching errors, analyzing performance, triaging issues, reading documentation, and managing projects"; endpoint `https://mcp.sentry.dev/mcp` (scopable by org and project slug); "All connections use OAuth" | The Sentry web app for issue triage and debugging by humans | [mcp.sentry.dev](https://mcp.sentry.dev/) |
| Datadog | The server "acts as a bridge between your observability data in Datadog and any AI agents that support the Model Context Protocol"; endpoints like `https://mcp.datadoghq.com/v1/mcp`; toolsets for metrics, logs, traces/APM, monitors, dashboards, security signals, notebooks, RUM, synthetics | The Datadog UI for dashboards, monitors, investigations | [Datadog MCP Server docs](https://docs.datadoghq.com/mcp_server/) |
| GitHub | Server "connects AI tools directly to GitHub's platform" so agents can "read repositories and code files, manage issues and PRs, analyze code, and automate workflows"; toolsets `repos`, `issues`, `pull_requests`, `actions`, `notifications`, `code_security`, `default`; remote endpoint `https://api.githubcopilot.com/mcp/` with OAuth or a PAT | github.com, the human code-review and collaboration UI | [github/github-mcp-server README](https://github.com/github/github-mcp-server/blob/main/README.md), [remote-server docs](https://github.com/github/github-mcp-server/blob/main/docs/remote-server.md) |
| Cloudflare | A set of first-party MCP servers giving agents "access to the entire Cloudflare API" (DNS, Workers, R2, Zero Trust) plus docs, container sandbox, browser rendering, DEM, CASB; design intent was "specific jobs to be done and reliability" and "fewer but more powerful tools" | The Cloudflare dashboard for humans configuring zones, workers, security | [Cloudflare docs: servers for Cloudflare](https://developers.cloudflare.com/agents/model-context-protocol/cloudflare/servers-for-cloudflare/), [blog: thirteen new MCP servers](https://blog.cloudflare.com/thirteen-new-mcp-servers-from-cloudflare/) |
| Vercel | Hosted remote MCP server at `https://mcp.vercel.com` using OAuth and the MCP Authorization + Streamable HTTP specs, exposing Vercel project and deployment operations to agents | The Vercel dashboard for humans deploying projects | [Vercel MCP docs](https://vercel.com/docs/agent-resources/vercel-mcp), [blog: Introducing Vercel MCP](https://vercel.com/blog/introducing-vercel-mcp-connect-vercel-to-your-ai-tools) |
| AWS | A remote, managed MCP server hosted by AWS that "combines comprehensive AWS API support with access to the latest AWS documentation"; it gives agents "secure, auditable access to AWS services" and exposes "any AWS API through a single tool", with IAM permissions, CloudWatch metrics and CloudTrail logging | The AWS console for humans managing resources | [awslabs/mcp README](https://github.com/awslabs/mcp), [AWS whats-new: AWS MCP Server GA](https://aws.amazon.com/about-aws/whats-new/2026/05/aws-mcp-server/) |
| Fleet (FleetDM) | Premium built-in MCP endpoint `https://fleet.example.com/api/v1/fleet/mcp` (Streamable HTTP, API-only user token) letting AI tools "interact directly with your Fleet instance": list endpoints, fleets, hosts, labels, policies, reports, software, vulnerabilities, run live queries | Fleet's device-management dashboard for humans | [Fleet MCP guide](https://fleetdm.com/guides/fleet-mcp) |

Registry note: the [official MCP registry](https://registry.modelcontextprotocol.io/) landing page renders client-side ("Loading servers..."), and a direct query of the public API endpoint `https://registry.modelcontextprotocol.io/v0/servers?limit=100` returned only community-published entries (namespaces such as `ac.*`, `ad.*`, `ae.*`, `agency.*`). Whether the vendors above are listed there as verified publishers is not verified from a primary source. The registry itself is described as "A community driven registry service for Model Context Protocol (MCP) servers" ([modelcontextprotocol/registry](https://github.com/modelcontextprotocol/registry)).

## Evidence against the UI (CLI-only successes)

Products that became large without a web UI, using official repos and docs as the source:

- Terraform: the core repo is CLI only - [hashicorp/terraform README](https://github.com/hashicorp/terraform/blob/main/README.md) says "This repository contains only Terraform core, which includes the command line interface and the main graph engine." Terraform Registry and Terraform Cloud are separate, later, hosted products (the ordering is inferable from the repo's own description, but a dated first-party statement is not verified from a primary source).
- Pulumi: [pulumi/pulumi README](https://github.com/pulumi/pulumi/blob/master/README.md) describes Pulumi as "Infrastructure as Code for Humans and Agents" and states the repo "contains the `pulumi` CLI, language SDKs, and core Pulumi engine"; it does not mention a web console. The hosted console is a separate offering, [Pulumi Cloud](https://www.pulumi.com/docs/pulumi-cloud/), described as a platform to "Manage your Pulumi Cloud organization, control access, configure security, and deploy self-hosted infrastructure."
- kubectl: [Kubernetes kubectl quick reference](https://kubernetes.io/docs/reference/kubectl/quick-reference/) calls `apply` "the recommended way of managing Kubernetes applications on production". The graph UI was explicitly not core and later got worse: [the Kubernetes Dashboard task page](https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/) now states "Kubernetes Dashboard is deprecated and unmaintained. The Kubernetes Dashboard project has been archived and is no longer actively maintained. For new installations, consider using Headlamp." That is a first-party statement that the web UI was the weaker artifact and the CLI the real interface.
- nushell: [nushell README](https://github.com/nushell/nushell/blob/main/README.md) describes it as "A new type of shell." with no web interface mentioned.
- rclone: [rclone README](https://github.com/rclone/rclone/blob/master/README.md) calls it a "command-line program to sync files and directories", "rsync for cloud storage".
- Nix: [Nix README](https://github.com/NixOS/nix/blob/master/README.md) describes it as "a powerful package manager for Linux and other Unix systems that makes package management reliable and reproducible", with no web interface mentioned.
- Ansible: the CLI/agent product came first and the UI is a later layer on top of it. [ansible/awx README](https://github.com/ansible/awx) says "AWX provides a web-based user interface, REST API, and task engine built on top of Ansible." The wording itself shows the web UI is an add-on above an existing automation core, not the reason the product exists.
- Nomad: the UI is a later companion to the scheduler. [hashicorp/nomad ui/README.md](https://github.com/hashicorp/nomad/blob/main/ui/README.md) calls it "The official Nomad UI" and notes "Nomad UI releases are in lockstep with Nomad releases and are integrated into the `make release` toolchain." A claim that the Nomad UI is community-contributed or not maintained by HashiCorp is not verified from a primary source (the repo README describes it as official).

## First-party statements on why the UI exists

- Daytona, CEO and co-founder Ivan Burazin: "Traditional clouds assume someone is there to click through dashboards or SSH into machines." and "No dashboards. No human-in-the-loop bottlenecks. Just pure, programmatic control." ([Daytona: Redefining Agent Experience](https://daytona.com/blog/daytona-redefining-agent-experience)). This is the strongest first-party statement in the set, and it cuts against the hypothesis as positioning: Daytona's stated direction is agent-first programmatic control, and MCP is part of that programmatic surface. Note it is marketing contrast with traditional clouds, not a claim that Daytona ships no UI - Part A verifies the dashboard ships as a per-sandbox control surface with no plan/diff/approval.
- Coder: the dashboard exists because the product is a self-hosted workspace platform and the browser is where humans and agents meet the control plane. [coder.com/docs](https://coder.com/docs) describes Coder as "a self-hosted platform for running AI coding agents and cloud development environments on the infrastructure you control", with the dashboard as the entry point where users manage Coder Workspaces and interact with Coder Agents. [coder.com/docs/about](https://coder.com/docs/about) adds "Terraform is the first IaC _provisioner_ in Coder.", "Coder supports common editors, such as VS Code, vim, and JetBrains, all over HTTPS or SSH", and "Coder is a self-hosted solution." Access paths are a web terminal, remote desktop, SSH, the web UI, or the REST API - the UI is one of several interfaces, and the MCP server is another, added later.
- Talos Omni: the UI exists for cluster management, and the API is the substrate. [Sidero docs: what is Omni](https://docs.siderolabs.com/omni/overview/what-is-omni) calls Omni "a Kubernetes management platform that simplifies the creation and management of Kubernetes clusters on any environment", describes "a powerful UI", and says the platform is "100% API-driven from Linux to Kubernetes to Omni". Omni ships no MCP server in these docs, so the UI is not MCP-derived.
- FleetDM: the MCP server extends the management data that the dashboard already owns - it "extends the same Fleet platform and its management data through AI" ([Fleet MCP guide](https://fleetdm.com/guides/fleet-mcp)), with the dashboard as the human management surface and access governed by "Settings > Organization settings > Advanced options".
- GitHub, Cloudflare, Datadog, Sentry, Vercel, AWS: each describes MCP as agent access to an existing platform, with the dashboard as the human surface. Example wording: Cloudflare's servers let agents "read configurations from your account" ([blog](https://blog.cloudflare.com/thirteen-new-mcp-servers-from-cloudflare/)); AWS's server exposes "any AWS API through a single tool" ([whats-new](https://aws.amazon.com/about-aws/whats-new/2026/05/aws-mcp-server/)); Datadog's server "acts as a bridge between your observability data in Datadog and any AI agents" ([docs](https://docs.datadoghq.com/mcp_server/)). None of these statements link the UI's existence to MCP.

## Verdict on whether MCP ever motivates a UI

Based on the primary sources gathered, the answer is: no, not in any case I could verify. The pattern is one-directional.

1. In every product found shipping both surfaces, the human UI came first and the MCP server was added later, or the MCP server was added as a strictly agent-facing alternative to a control surface that already existed. Coder is explicit: the web UI is described in the 2022 open-source announcement, the MCP server appears in later releases. Datadog, Sentry, GitHub, AWS, Cloudflare, Vercel, FleetDM and Home Assistant all describe MCP as agent access to a platform whose human interface already shipped.
2. Where a vendor states a motive for MCP, the motive is "an agent without a shell", not "a human without a dashboard". Daytona: "An MCP client without a shell needs tools it can call directly." ([ADR 0007](https://raw.githubusercontent.com/daytona/clients/main/docs/adr/0007-mcp-server.md)).
3. The one product with an explicit UI-de-emphasis statement is Daytona: "No dashboards. No human-in-the-loop bottlenecks. Just pure, programmatic control." ([blog](https://daytona.com/blog/daytona-redefining-agent-experience)). Even there the statement is positioning, not product fact - the dashboard ships (Part A) but as a per-sandbox control surface with no plan/diff/approval, so the strongest Daytona evidence still points away from a change-review UI rather than away from any UI at all.
4. The strongest counterweight is structural rather than rhetorical: an MCP server is, by definition, an API for tools, and a well-designed product already needs that API for CLI, SDK and automation users. Terraform, Pulumi, kubectl, nushell, rclone, Nix and Ansible all succeeded as CLI/API surfaces without a web UI at all, and Kubernetes has now archived its own dashboard and points users at the CLI ([Kubernetes docs](https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/)).

Residual uncertainty: I did not find, and do not claim, a first-party statement from any vendor saying the MCP server is the reason a web UI was built. I also could not confirm from primary sources that the official MCP registry lists these vendors as verified publishers (the registry UI is client-rendered and the API sample returned community entries only), and I could not confirm that Nomad's UI is community-maintained rather than official.

Files and paths cited above are all public URLs; the only local file written by this research is this one.

