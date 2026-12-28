# Managed PaaS vendors: competitive UX research

Products: Railway, Render, Fly.io Machines, Vercel, Supabase.
Question: what IA, status vocabulary, and interaction patterns can Stratum borrow
for its own concepts (machine, origin, component, set, client link, snapshot)?

## How evidence is marked

- `[DOC]`       first-party docs, opened and read.
- `[COMMUNITY]` a real user complaint thread, opened and read (Discourse forum,
                GitHub issue). Quote is my ASCII paraphrase.
- `[SEARCH]`    seen only in a search-engine result or snippet, NOT opened.
                Lower confidence, treated as a lead not a fact.
- `NO COMPLAINT FOUND` - searched and nothing real turned up. Not replaced with
                marketing copy.

Reddit could not be fetched directly from this environment: `reddit.com` and
`old.reddit.com` return HTTP 403, and the public JSON endpoint redirects to a
login wall. Reddit threads below are therefore marked `[SEARCH]` and the
search-engine snippet is the evidence. Discourse forums (community.render.com,
community.vercel.com, community.fly.io, station.railway.com) and GitHub fetch
fine, so those threads are marked `[COMMUNITY]` and were read in full.

## Target vocabulary (Stratum)

- machine      - a remote host you provision
- origin       - a hosting-provider plugin that creates machines
- component    - an app/agent/tool installed onto a machine
- set          - a named group/preset of machines (the config calls these "stacks")
- client link  - the thing on your laptop that connects to a machine (terminal/browser)
- snapshot     - a saved machine image/state

---

# 1. Railway

## 1.1 Actual top-level navigation

Workspace left sidebar, current ("Express release") dashboard `[DOC]`:
- New
- Dashboard
- Agents
- Projects
- Templates
- Usage
- People
- Settings

Inside a project `[DOC]`:
- Agents
- Architecture
- Observability
- Automations
- Sandboxes
- Settings

Older/classic shape `[DOC]`: "Dashboard" is the "Main entrypoint for all projects
under your account", projects listed "in the order they were last opened". A
project opens to the "Project / project canvas", described as the default view
for a project. A project contains "services" and "environments".

Service page tabs, as named in docs `[DOC]`:
- Deployments
- Variables
- Service settings (contains "Source", "Networking", "Custom Build Command",
  "Custom Start Command")
- Backups (only when a volume is attached)
- Service metrics

Volume pages: Volume metrics, Volume settings.
Project settings sections: Transfer Project, Environments, Members, Danger.

`[SEARCH]` The same docs index also lists first-class docs sections for
"Railway for Agents", "Cloud agents", "Terminal sessions", "Herdr", "Agent
skills", "Agent Connectors", "Automations", "MCP server" - so Railway treats
agents as a top-level product area, not a setting.

## 1.2 What works well

- **Project canvas as the default view.** One screen where services and
  environments live and where you select a service to view its configuration.
  It makes "what exists" and "where do I click" the same question `[DOC]`.
- **A complete, explicit deployment status vocabulary** `[DOC]`:
  Initializing, Building, Deploying, Failed, Active, Completed, Crashed,
  Removing, Removed. Each has a one-line definition, and the authoritative list
  is exposed in the GraphQL playground as `DeploymentStatus`. Nothing is
  ambiguous like "error".
- **Instant rollback that restores config too** `[DOC]`. Rollback reuses the
  stored image (no build) and restores "both the Docker image and the custom
  variables from that deployment", so a bad env var is rolled back with the bad
  code. Rollback is dashboard-only; the CLI only does redeploy/restart.
  Image retention is per plan: Free/Trial 24h, Hobby 72h, Pro 120h,
  Enterprise 360h - and once expired the Rollback option simply is not there.
- **Four distinct variable concepts with stated rules** `[DOC]`: service
  variables, shared variables, reference variables (`${{SERVICE.VAR}}`),
  and sealed variables. Sealed is defined precisely: "provided to builds and
  deployments but is never visible in the UI nor can it be retrieved via the
  API", cannot be un-sealed, cannot be edited in the Raw Editor, and are not
  copied to PR environments or duplicated services. That is an unusually
  well-specified secret model.
- **Changes are staged, not applied** `[DOC]`. Variable and service changes are
  staged and require a review/deploy to take effect. Two different acts, named
  differently.
- **Cost control is a first-class screen** `[DOC]`. Usage limits with a soft
  target and a hard target (`railway usage limit set --target workspace --soft
  75 --hard 125`), hard-limit reminders at 75/90/100 percent, and the hard
  limit taking all workloads offline. Auto-redeploys when the limit is raised.
  Compute usage and Agent (LLM) usage are tracked independently.
- **Cloud Agents get ephemeral-vs-persistent right** `[DOC]`. A Cloud Agent is
  "a personal virtual machine in a Railway project environment". It sleeps
  after five minutes idle, wakes on "SSH, HTTP, or API access", "Sleeping stops
  the agent's processes and compute billing while retaining files", and
  "Deleting the agent removes its disk".
- **A real client-link story, finally** `[DOC]`. `railway code --claude`,
  `railway ca ssh <agent> -- bash`, and Railway CA (an in-terminal menu) that
  lets you "browse machines, start sessions, and return to work that's still
  running". A disconnect leaves the machine and its sessions running.

## 1.3 Railway Sandboxes: the closest published analogue to Stratum

This is the single most important finding in the whole comparison. Railway
Sandboxes already model almost exactly what Stratum models, and the mapping is
nearly one-to-one. Every product below was checked for the same thing and none
of them has it.

What a sandbox is `[DOC]`:
- "Sandboxes are isolated Linux VMs you create on demand, run commands in, and
  destroy." Use cases: "coding agents, dependency installs, test runs, builds,
  and isolated code execution".
- Standard image: "Ubuntu with Docker (including buildx and compose), Node.js,
  Python, Git, and the GitHub CLI preinstalled", plus Claude Code and Codex.
- "Each sandbox is scoped to a Railway environment", so it joins that
  environment's private network. That is Stratum's **set**.

The lifecycle, verbatim `[DOC]`:
> "A typical loop looks like this: `create -> configure -> checkpoint ->
> create/fork -> verify -> destroy`."

That is Stratum's whole thesis in one line: prepare once, checkpoint, fork per
attempt, verify, destroy.

- **checkpoint** - "a named snapshot of a sandbox's disk, stored server-side in
  the environment". Capture after expensive setup; `Sandbox.create("after-deps")`
  then boots a fresh sandbox with files preserved but no running processes. The
  source can be gone. Names are reusable. Caps: 1,000 Trial/Free, 5,000 Hobby,
  10,000 Pro per environment.
  - **This is Stratum's `snapshot`, and Railway stores it server-side in the
    environment, not on the machine.**
- **fork** - "Forking clones a running sandbox's filesystem into a new,
  independent sandbox". Files preserved, processes and memory not. The source
  must be RUNNING or SLEEPING. The fork stays in the same environment and
  region but "does not inherit `env`, `resources`, timeouts, or domains - pass
  them again". That last clause is a real gotcha worth quoting in any UI we
  build.
- **client link** - two forms. Browser-based SSH into a running sandbox
  directly from the dashboard, with no local client at all; and, with an SSH
  key under "Account Settings -> SSH Keys", a copyable SSH command for a local
  terminal. Port forwarding is a first-class CLI verb:
  `railway sandbox forward 3000` maps `localhost:3000` to port 3000 inside the
  sandbox, "does not create a public URL", and requires an account SSH key.
- **public browser access** - `networkIsolation: "PRIVATE"` plus `domains`
  gives an HTTPS route, at most 10 per sandbox, each a unique port, servers
  must listen on `0.0.0.0`. Routes are creation-time settings, "cannot be
  changed later, and disappear when the sandbox is destroyed".
- **ephemeral vs persistent** - `destroyAfterIdleMinutes` (default 5 min
  Trial/Free, 30 min Hobby/Pro; range 1-43,200; 0 disables) deletes the VM and
  its files. `sleepAfterIdleMinutes` is opt-in, must be lower than the destroy
  timeout, "preserves the disk while discarding memory and running processes".
  A sleeping VM wakes for exec, SSH, a public-domain request, a fork, or a
  checkpoint. Destruction deletes the VM and its files; "use a checkpoint first
  when state must survive".
- **honest failure reporting** - "Sleeping and failed sandboxes still consume
  environment slots until destroyed or automatically cleaned up." Railway tells
  you a failed sandbox is still holding a slot.
- **surface** - the project's "Sandboxes" tab lists them; each detail page
  shows published routes including the HTTPS link and target port. CLI verbs:
  `sandbox create | fork | exec | ssh | forward | destroy | checkpoint delete`.

## 1.4 What does not work well (community complaints)

### (a) Pricing surprise: the headline price is a floor, not a cap

- `[COMMUNITY]` https://station.railway.com/questions/charges-400-more-than-expected-5edbdf40
  - Title: "Charges 400% more than expected". Posted 2026-09-07, marked solved.
  - Complaint: on the Hobby plan, building and testing an app, the user was
    charged "much more than expected (400% more)" and asked why they had
    received no alerts.
  - Staff answer: the invoice was $41.35, of which memory was $40.88 (vCPU
    $0.24, disk $0.18, network $0.05) plus the $5.00 plan fee, offset by $5.00
    included usage. The key sentence: **"It is a minimum, not a cap"** - usage
    under $5 still costs $5, overage is billed in full. Root cause: services
    ran continuously through the cycle.
  - On alerts: Railway has **no default usage alerts**. You have to configure
    custom email alerts and hard limits yourself, and go to
    railway.com/workspace/usage for a per-service breakdown.
  - Corroborated in the docs: the minimum Compute hard limit is $10, so a $5
    hard cap cannot even be expressed `[DOC]`.
- `[SEARCH]` https://www.reddit.com/r/Backend/comments/1xyxhkq/i_got_scammed_by_railways_5_hobby_plan_5_isnt_a/
  - Title: "I got scammed by Railway's $5 Hobby plan - $5 isn't a spending cap,
    and you can't even set a $5 hard limit". Same post also cross-posted to
    r/devsarg. This is the clearest community statement of the complaint: the
    advertised $5 reads as a cap, the $10 floor on hard limits makes the
    requested $5 limit impossible, and the surprise arrives after the fact.
- `[SEARCH]` https://station.railway.com/questions/ram-allocation-exceeding-plan-and-overch-909fafa3
  - "Ram allocation exceeding plan and overcharges".

### (b) Failed deploys with no clear error, and statuses that lie

- `[COMMUNITY]` https://station.railway.com/questions/15-failed-deployments-with-no-error-log-eebf457b
  - Title: "15+ failed deployments with no error logs, only 'scheduling build'
    message". Posted 2026-08-25, status still open.
  - Complaint: 15+ failed deployments on one service; the only build-log line
    was "scheduling build". The same repo and commit deployed fine as an API
    service, so the builder was failing silently on Railway's side.
  - A second user reproduced it across 7 attempts, 2 services, 2 regions
    (us-west2, us-east4), 3 builder instances, via both GitHub-triggered builds
    and `railway up`, including first-ever deploys and fresh service
    recreation. A Railway moderator asked whether it happened on fresh commits
    or only redeploys; nobody from Railway answered. Thread ends unresolved.
- `[COMMUNITY]` https://station.railway.com/questions/i-dont-know-why-it-says-deployment-faile-8ebaf65b
  - Title: "i dont know why it says deployment failed after deployment was
    successful and service has been running for sometime". 2024-06-15.
  - Complaint: the deployment ran fine for about three minutes, then the service
    was marked failed even though the app was actually running.
  - Staff answer: confirmed it was a bug - Railway "simply marked the
    deployment as 'Failed'" for 6 deploys with no URL; the code "still ran".
    A fix was merged and statuses were corrected by hand.
  - This is the sharpest possible statement of the failure mode: the status
    said Failed while the thing was healthy.
- `[SEARCH]` https://station.railway.com/questions/deployment-fail-without-any-error-messag-17e5395e
  "Deployment fail without any error message".
- `[SEARCH]` https://station.railway.com/questions/can-t-deploy-and-logs-don-t-show-anythin-6c48dce8
  "Can't deploy and logs don't show anything".
- `[SEARCH]` https://station.railway.com/questions/deployment-failing-on-free-plan-with-no-921ccfbf
  "Deployment Failing on Free plan with no log".
- `[SEARCH]` https://station.railway.com/questions/stale-deployment-failed-to-build-warni-712dffec
  "Stale 'Deployment failed to build' warning banner persists on service card
  despite successful deployments".

### (c) Environment / rollout confusion (Railway's "blue/green" is environments)

Railway has no blue/green. Its analogue is environments (persistent, plus
PR-scoped) plus "Staged Changes" that you review and then Deploy. The
confusion this creates is well documented:

- `[COMMUNITY]` https://station.railway.com/questions/staging-production-confusion-8f5e5a02
  - Title: "Staging / Production Confusion". 2024-08-06, closed.
  - Complaint: created a staging environment; production then appeared to point
    at staging's Redis. Wanted to delete staging but found no clear way, and
    was left with an "undeletable zombie Redis Database".
  - Root cause found in thread: the user had hardcoded `REDIS_URL` instead of
    using a reference variable, so the UI drew **no connection arrows** for
    Redis (Postgres had arrows) and the platform did not treat the services as
    linked. Staff: "arrows are not drawn unless you do so", hardcoding is
    "very bad practice".
  - Second finding: destructive actions (deleting a database, deleting an
    environment) require project-owner permission even if you have "can edit".
- `[SEARCH]` https://station.railway.com/questions/railway-up-e-production-deploys-to-st-63742d28
  "\"railway up -e production\" deploys to staging instead".
- `[SEARCH]` https://station.railway.com/questions/deploys-to-production-switches-the-datab-82af4ac1
  "Deploys to production switches the database to staging. Redeploy fixes it".
- `[SEARCH]` https://station.railway.com/questions/deploy-environment-wrong-branch-fa97c40b
  "Deploy environment - wrong branch".

### (d) Environment-variable editing UX

- `[COMMUNITY]` https://station.railway.com/questions/understanding-shared-and-referenced-vari-4c423f93
  - Title: "Understanding shared and referenced variables". 2024-09-29.
  - Complaint: the docs were confusing between "Shared variables" and
    "Reference variables". Promote to shared worked on only three variables;
    the Shared Variables UI did not list the other service; autocomplete only
    showed local variables. The ask was literal: **"a diagram! Or naming! Or
    examples."**
  - Root cause, found three days later: the DB and the consumer were in
    *different projects*, because the service had been created from the
    dashboard/GitHub rather than from the create button inside a project. The
    reference scope is the project canvas, and nothing in the UI said so.
  - Staff committed to updating the docs. The fix was a breadcrumb/nav
    improvement, not a model change.
- `[SEARCH]` https://station.railway.com/questions/ux-bug-on-editing-variables-selecting-204942c4
  "UX bug on editing variables - Selecting elements".
- `[SEARCH]` https://station.railway.com/questions/variable-set-to-reference-variable-value-breaks-on-deploy-8418e77c
  "Variable set to reference variable value breaks on deploy".
- Docs caveats worth copying as UI copy `[DOC]`: variables are staged and need a
  deploy; sealed variables cannot be edited in the Raw Editor; sealed variables
  are not copied when an environment or service is duplicated.

### (e) No real local terminal access from the dashboard

- `[COMMUNITY]` https://station.railway.com/questions/no-shell-access-after-upgrading-to-pro-fc07e824
  - Title: "No Shell access after upgrading to Pro". 2026-04-14, solved.
  - Complaint: upgraded to Pro and still no Shell; had an active deployment;
    was bounced to support; suspected a platform reset.
  - Accepted solution from a moderator: **"dashboard Shell access is not
    offered on any plan."** The workaround is to install the Railway CLI
    locally, right-click the service, "Copy SSH Command", and run it in a local
    terminal.
  - Support's first reply assumed the Pro upgrade had not activated, so the
    whole thread was a support misunderstanding before it was a product answer.
- Cloud Agents partly fix this `[DOC]`, but with a caveat worth naming: a new
  machine starts in `/app` and launching from a local repo "does not upload
  source files - clone it manually with `gh repo clone`".

### (f) Dashboard IA and onboarding

- `[COMMUNITY]` https://station.railway.com/feedback/i-m-quite-confused-by-the-new-railway-da-7908f05f
  - Title: "I'm quite confused by the new Railway Dashboard UI. It doesn't
    display all the elements." 2026-01-23.
  - Complaint: the dashboard lists projects without their URLs, so projects are
    hard to identify among many entries; asked for URLs to be restored.
  - Staff replied by suggesting descriptive project names, descriptions and
    service icons - i.e. asked the user to work around the missing datum.
  - A second user preferred the old UI, said logs were not fully displayed,
    and said the larger layout is especially confusing on mobile.
- `[COMMUNITY]` https://station.railway.com/questions/onboarding-entirely-broken-bc829c1a
  - Title: "Onboarding entirely broken". 2025-10-19, closed.
  - Complaint: a brand new user who had linked GitHub hit a wizard that hung on
    loading with no console errors and no error state for "no repos found";
    they could not tell whether repo access had been granted.
  - Workaround found by another user: integrate GitHub in account settings
    first, then create the project and select the repo.
  - OP's verdict: "a clunky onboarding experience".

## 1.5 Patterns worth adopting

1. **One explicit state per thing, with a closed vocabulary.**
   Initializing/Building/Deploying/Active/Failed/Crashed/Completed/Removed.
   No "error", no "success". The vocabulary is published, so the UI, the CLI
   and the API agree.
2. **Rollback that reverts config, not just code.** The dangerous case is "I
   changed an env var and broke it"; rolling back only the image leaves the
   bad var in place. Railway rolls back both.
3. **Sealed values.** Write-once, never rendered, never returned by the API,
   never copied on duplication, and visibly excluded from the raw editor.
4. **Staged changes with an explicit apply.** Configuration edits are staged
   and reviewed before they take effect. Declaring and applying are two acts
   and the product says so.
5. **Hard and soft cost limits that actually stop the machine.** A soft limit
   warns; a hard limit takes the workload offline and tells you it did.
6. **Auto-sleep with wake-on-access.** Five idle minutes, then compute billing
   stops but files stay; any SSH/HTTP/API access wakes it. The "delete removes
   the disk" rule makes the lifecycle legible.
7. **Agent tree as a first-class view.** Railway CA shows machines and the
   sessions under each machine, and lets you return to work that is still
   running. That is exactly a fleet screen with a live layer.
8. **Templates as the shortcut past the hard parts.** Deploy a template, fill
   the required variables, deploy.

## 1.6 Mapping onto Stratum concepts

| Stratum | Railway analogue | Notes |
|---|---|---|
| machine | service / Cloud Agent / **Sandbox** | Sandbox is the closest: a VM you create, run commands in, and destroy |
| origin | service deployment source (repo or Docker image) | Railway has no plugin layer; origin is our extension |
| component | Agent skills / Agent connectors (both configure the *Railway agent*, not the host) | no direct host-component analogue |
| set (stack) | **Railway environment** - a sandbox is scoped to one and inherits its private network | closest structural match in any of the five products |
| client link | `railway sandbox ssh`, browser SSH in the dashboard, `railway sandbox forward`, Cloud Agent SSH, Railway CA | strongest of the five products |
| snapshot | **checkpoint** - a named disk snapshot stored server-side in the environment | already exists in Stratum as the origin `snapshot save`/`list` verbs |
| status | `DeploymentStatus` enum (9 named states) | copy the shape |
| machine lifecycle | create -> configure -> checkpoint -> fork -> verify -> destroy | the loop to put on screen |

Stratum already has the pieces the sandbox model needs:
- `internal/apply/snapshot.go` exposes the origin verbs `snapshot save` and
  `snapshot list`. The file's own comment states the design constraint:
  "Restore is deliberately absent: creating a machine from a snapshot stays
  declarative through origin_settings.snapshot, so the kit never grows a second
  way to create a machine. The verb produces an id; apply consumes one."
  **Fork must therefore be modelled as "make a machine whose origin_settings
  points at snapshot id X", not as a new imperative restore button.**
- `internal/status/report.go` already has `OriginCapabilities` with a
  `snapshots` flag, so a fleet that mixes snapshot-capable and non-capable
  origins is visible in one report today.
- The report envelope the UI already receives is
  `Report{Verb, Machines, Orphans, Graph, Checks, Steps, Summary, Next, Problems}`
  (internal/status/report.go:119). There is no HTTP API yet - no package in
  `internal/` imports net/http - so "pure UI" here means "pure UI over the
  existing report envelope plus new JSON-emitting CLI verbs".

## 1.7 Backend change or pure UI

- Status vocabulary and badges: **pure UI**, over `stratum status --live`.
  The envelope already carries `state`, `drift`, `missing`, `probes`,
  `client_links`, `origin_capabilities`, `steps`, `graph`, `problems`, `next`.
- Rollback that reverts config too: **backend**. Railway keeps the deployment
  image plus its variables; Stratum would need to persist the resolved config
  per apply.
- Sealed component values (provider keys): **pure UI** for the never-shown
  behaviour, but the backend must stop returning the value and must not copy it
  on duplication. The prototype already stores "a key was saved" only.
- Staged changes with an explicit apply: **backend**, because it needs a
  staging area in the API. `stratum plan` already prints the ordered steps, so
  the plan object is the natural staging record.
- Auto-sleep / destroy-after-idle: **backend** (a lifecycle policy per
  machine, and the origin plugin would need to expose it).
- Hard/soft cost limits: **backend** (metering).
- Templates: **pure UI** over existing component declarations, unless the
  template is server-side.
- **Checkpoint / snapshot**: the backend half exists (`snapshot save`,
  `snapshot list`). What is missing is machine-readable output: `snapshot
  list` already prints "a JSON list", but `snapshot save` prints a bare id as
  text, so a UI cannot consume it without a small backend change (emit a JSON
  envelope with id, name, origin, machine, timestamp). Small, but not zero.
- **Fork from a checkpoint**: **backend**, and it must not be a new imperative
  verb. The declarative path already exists
  (`origin_settings.snapshot` -> apply creates the machine), so the UI needs to
  (a) list checkpoints, (b) let the user pick one, and (c) emit a machine
  declaration that references it. That last step is a config write, which the
  surface would need an endpoint for.
- **Browser-based client link** (SSH and forwarded ports from the dashboard):
  **backend**. This needs a session broker and a websocket/stream per open
  link. It is the single most valuable thing to steal and the most expensive
  to build. A staged version - a copyable SSH command plus a port-forward
  command, which is what Railway itself falls back to - is **pure UI**.
- **Named checkpoints stored per environment**: **backend**, needs an
  environment-scoped store on the origin side.

---

# 2. Render

Source file for this section: `research/render.md` (read in full).

**Evidence caveat, read this before any Render complaint below.** Render's
Discourse forum at `community.render.com` now 301-redirects to
`render.discourse.group`, and that hostname does not resolve from this
environment (three independent fetchers, DNS "no such host"). Render's own
docs at https://render.com/docs/community.md say "The community forum was
sunset on March 24, 2026." and "Render's discussions have moved from the
community forum to Discord." So every forum thread cited here is `[SEARCH]`
tier: the title and URL are exact, the body is the search engine's rendering,
and **no vote count is visible**. The four Reddit threads were opened and read
directly, so they are `[COMMUNITY]`.

## 2.1 Actual top-level navigation

Render does not publish an ordered sidebar list. `[DOC]` The docs name only
three left-pane destinations verbatim:

- Blueprints
- Environment Groups
- Billing (under "Workspace")

`[DOC]` Other verbatim dashboard facts (https://render.com/docs/render-dashboard.md):

- "The Projects page shows projects plus services that are not assigned to a project."
- "Project pages contain their services; service pages expose details, logs, and settings."
- "A workspace-switching dropdown appears at the top of the left pane."
- "Press `[` to collapse or expand that pane."
- "Workspace-wide search opens with `cmd+K` or `CTRL+K`; arrow keys select resources."
- "Breadcrumbs allow movement among services, environments, and projects."
- "The top-right '+ New' button starts service creation."
- "A workspace contains projects and any ungrouped services." and "Projects organize services."

`[DOC]` Service page tabs, confirmed labels: Events, Deploys, Logs, Metrics,
Health, Shell, Settings. There is **no "Overview" tab** - `[DOC] NOT FOUND as a
documented label`. The Deploys page is the service landing page: "Your
service's deploy history, without a date cutoff." and "Status of in-progress
deploys." (https://render.com/blog/deploys-page).

`[SEARCH]` A third-party IA catalogue (a public GitHub file I fetched
directly) lists the sidebar as "Services", "Env Groups", "Blueprints" and a
separate account menu. Treat the catalogue ordering as weaker than the docs.

## 2.2 What works well

- **The "Live" badge answers "what is serving traffic right now" and is
  explicitly separated from "what happened"**. `[DOC]` "A *Live* badge marks the
  deploy serving traffic right now" and, critically, "If a later deploy failed
  or is still building, the badge stays on the deploy actually serving
  traffic." (https://render.com/blog/deploys-page). This is the single best
  idea in Render's ops UI and it maps directly onto Stratum's `state` field.
- **A closed status vocabulary.** `[DOC]` From the public OpenAPI spec
  (https://api-docs.render.com/openapi/render-public-api-1.json), `deployStatus`
  is a closed enum: created, queued, build_in_progress, pre_deploy_in_progress,
  update_in_progress, live, deactivated, build_failed, update_failed, canceled,
  pre_deploy_failed. The pre-deploy step is modelled as its own phase rather
  than folded into the build - that is a detail worth copying.
- **`rollback` is a first-class trigger, not a hidden feature.**
  `[DOC]` `deploy.trigger` is: api, blueprint_sync, deploy_hook,
  deployed_by_render, manual, other, new_commit, rollback, service_resumed,
  service_updated.
- **A plain-language Notices panel.** `[DOC]` On the Deploys page, notices
  render the failure as text a human wrote, e.g. "Exited with status 1 while
  building your code", plus "health check never passed" failures. Render also
  publishes the troubleshooting order it wants you to follow
  (https://render.com/docs/troubleshooting-deploys.md).
- **Install vs configure is split by artifact, not by screen.** `[DOC]`
  https://render.com/docs/infrastructure-as-code.md: the dashboard can IMPORT a
  blueprint ("New > Blueprint") with a diff preview before applying, and can
  GENERATE one ("Generate Blueprint") from the current fleet with env values
  stripped and `sync: false`. The round trip is the feature: declare or derive,
  never hand-edit two places.
- **Env changes name their consequence before you click.** `[DOC]` Three apply
  modes: "Save, rebuild, and deploy", "Save and deploy", "Save only"
  (https://render.com/docs/configure-environment-variables.md). This is the
  clearest example of naming what will happen to the running thing before the
  click.
- **The zero-downtime sequence is documented, not magic.** `[DOC]`
  https://render.com/articles/how-render-handles-zero-downtime-deploys.md:
  build -> pre-deploy in a separate temporary env -> boot the new instance
  alongside the old -> gate on health checks or port binding -> switch traffic
  -> SIGTERM the old instance after 60s -> SIGKILL after the shutdown delay
  (default 30s, max 300s).
- **Health checks have real timeouts.** `[DOC]`
  https://render.com/docs/health-checks.md: default TCP check, configurable HTTP
  path, success within 5s; on a new deploy all instances must pass within 15
  minutes or the deploy is canceled; at runtime 15s of failures removes the
  instance from rotation and 60s restarts it.
- **Maintenance mode.** `[DOC]`
  https://render.com/docs/maintenance-mode.md: a 503 plus a custom page for
  public traffic while the private network and SSH stay up. An honest
  "I am taking this offline" switch.
- **Decisions are pre-filled and priced at the point of choice.** `[DOC]` The
  Blueprint spec has documented defaults for everything: plan `0.5c-512mb`,
  region `oregon`, 1 instance, disk 10 GB, `dockerfilePath ./Dockerfile`. The
  new-service wizard pre-fills examples rather than requiring knowledge
  ("e.g. `npm install`", "e.g. `npm start`, `gunicorn`"). Templates at
  https://render.com/templates are grouped by tag (AI/agents, voice,
  infrastructure, observability, web frameworks, MCP servers) and deploy
  through a Blueprint, with secrets such as SALT and ENCRYPTION_KEY
  "generated and injected automatically on the first Blueprint sync".
- **Generated secrets need no naming thought.** `[DOC]` `generateValue: true`
  produces "a random base64-encoded, 256-bit secret".

## 2.3 Render Sandboxes: the ephemeral-with-snapshot model

`[DOC]` https://render.com/docs/sandboxes.md: "Render Sandboxes provides
managed, ephemeral environments for executing untrusted code." Key facts:

- "Termination permanently deletes the sandbox's local filesystem."
- "Suspend when idle" and resume on demand; admins can "disable timeouts" so
  they "run indefinitely".
- Provisioned via CLI or SDK (`render sandboxes create --timeout=300 --wait`),
  stopped with `render sandboxes stop sbx-abc123 --confirm` or SDK `terminate`.
- Snapshots: "Capture sandbox state to reuse a prepared filesystem or resume a
  process in a new sandbox." Restored sandboxes "reuse files, installed
  packages, and running processes". Snapshots belong to a **sandbox group**
  and "can be used only by sandboxes in that group".
- Public beta: "APIs, defaults, and limits might change during the beta period."

`[DOC]` Execution is command-scoped, not session-scoped
(https://render.com/docs/sandboxes-executing.md): `render sandboxes exec
sbx-abc123 -- echo hello`. "Each command starts in a fresh shell."
"Environment variables inherited at creation remain available, but directory and
shell-variable changes do not persist between commands." "A nonzero command
exit does not itself raise an SDK error; applications must inspect `exit_code`."

`[DOC]` No SSH, no public URLs, no IDE attach, per Render's own comparison
article (https://render.com/articles/render-sandboxes-vs-vercel-sandboxes.md):
"Sandboxes can't reach your other Render services over the private network,
and they have no public URLs or SSH access." The roadmap line names "private
networking, more regions, SSH and public URLs, and CPU and memory bursting".

`[DOC]` **Documentation inconsistency to flag:** `sandboxes.md` says "Expose
ports at unique public HTTPS URLs" while the comparison article says sandboxes
"have no public URLs". The comparison article is newer and more specific, so
treat public sandbox URLs as not yet available. Do not design against them.

## 2.4 What does not work well (community complaints)

### (a) Pricing surprises - COMPLAINT FOUND

- `[COMMUNITY]` r/webdev, "Free" card wording, 0 upvotes, 10 comments
  (https://www.reddit.com/r/webdev/comments/1l9s1u3/rendercom_dont_give_your_credit_card/). The post body was
  removed by Reddit's own filters, so only the title and the comment votes
  are visible (armahillo 5, ZinbaluPrime 4). Consensus is split: the complaint
  is the small print "plus compute costs", defenders cite the pricing page and
  the free compute tiers. The underlying point survives regardless - "[DOC]"
  Hobby is "$0/month + compute" billed per-second, with 750 free instance
  hours and **no documented spend cap** anywhere on
  https://render.com/pricing.
- `[SEARCH]` Forum thread "Hobby plan yet I was charged 7 USD"
  (https://community.render.com/t/hobby-plan-yet-i-was-charged-7-usd/39418).
  Vote counts not visible.
- `[SEARCH]` "Is there any way to set up billing limits, or alarms?"
  (https://community.render.com/t/is-there-any-way-to-set-up-billing-limits-or-alarms/9258).
  Still true today - there is no spend-cap feature on the pricing page.
- `[SEARCH]` "Automatic billing on free tier"
  (https://community.render.com/t/automatic-billing-on-free-tier/38371),
  "Unbilled Charges" (https://community.render.com/t/unbilled-charges/15477),
  "Confused about Billing on Pipeline minutes and instance hour"
  (https://community.render.com/t/confused-about-billing-on-pipeline-minutes-and-instance-hour/36641).
- `[SEARCH]` https://community.render.com/t/hobby-plan-yet-i-was-charged-7-usd/39418

### (b) Failed deploys with no clear error - COMPLAINT FOUND

- `[SEARCH]` "Deploy failed without a reason"
  (https://community.render.com/t/deploy-failed-without-a-reason/6691), with a
  staff reply at /6691/4.
- `[SEARCH]` "Deployment failing without reason or logs"
  (https://community.render.com/t/deployment-failing-without-reason-or-logs/5257).
- `[SEARCH]` "Build successful but stuck on deploying and fails"
  (https://community.render.com/t/build-successful-but-stuck-on-deploying-and-fails/1898).
- `[SEARCH]` "Build is Successful..But taking too long to deploy"
  (https://community.render.com/t/build-is-successful-but-taking-too-long-to-deploy/22011).
- `[SEARCH]` "Web service deployment is stuck on build successful"
  (https://community.render.com/t/web-service-deployment-is-stuck-on-build-successful/22884).
- `[SEARCH]` "Deploy gets stuck and never finishes"
  (https://community.render.com/t/deploy-gets-stuck-and-never-finishes/1396).
- `[SEARCH]` "I have this problem where it Failed the deployment without an
  obvious reason" (https://community.render.com/t/i-have-this-problem-where-it-failed-the-deployment-without-an-obvious-reason-or-any-errors-during-the-deployment-using-render/19769).

The recurring shape is specific and worth naming: **the build succeeds, then
the deploy phase hangs or fails with no error line**. Counter-evidence, and it
matters: Render has since shipped a Notices panel ("Exited with status 1
while building your code") and a troubleshooting doc, so this is a partly
fixed historical failure mode, not necessarily live today.

### (c) Blue/green and rollout confusion - COMPLAINT FOUND

- `[SEARCH]` "Zero downtime deploys"
  (https://community.render.com/t/zero-downtime-deploys/6980).
- `[SEARCH]` "Automatically rollback on failed deploy?"
  (https://community.render.com/t/automatically-rollback-on-failed-deploy/8470).
- `[SEARCH]` "Unable to Rollback"
  (https://community.render.com/t/unable-to-rollback/38829).
- `[SEARCH]` "How to stop a deploy without suspending the whole service?"
  (https://community.render.com/t/how-to-stop-a-deploy-without-suspending-the-whole-service/17135).
- `[SEARCH]` "Rollback deployment on metric threshold"
  (https://community.render.com/t/rollback-deployment-on-metric-threshold/18937).
- The strongest evidence is Render's own blog:
  https://render.com/blog/blue-green-deployments-on-render-with-canary-traffic-splitting
  says Render's "zero-downtime deployment model already implements the core
  blue/green property at the single-service level", but true blue/green needs
  an external traffic router: Cloudflare "routes traffic between blue and
  green with configurable weights", the pipeline deploys to the idle
  environment, "shifts 30% of traffic", verifies, then promotes or rolls back,
  orchestrated by SuperPlane. Limitations Render itself names: shared databases
  require backward-compatible migrations, running two copies doubles
  infrastructure cost, and smoke tests miss what real traffic reveals.
  **Accurate statement: Render has single-service blue/green natively and
  multi-service blue/green only via third-party orchestration.** The trap:
  attaching a persistent disk "prevents zero-downtime deploys", and users
  discover this only at deploy time.
- `[SEARCH]` Reddit: "Can you have zero downtime deploys while using..."
  (https://www.reddit.com/r/AskProgramming/comments/1ajgkaf/can_you_have_zero_downtime_deploys_while_using/).

### (d) Environment variable editing UX - COMPLAINT FOUND

- `[SEARCH]` "Nicer UX for adding environment variables"
  (https://community.render.com/t/nicer-ux-for-adding-environment-variables/54).
- `[SEARCH]` "Make it more obvious you have unsaved Env changes"
  (https://community.render.com/t/make-it-more-obvious-you-have-unsaved-env-changes/15237).
- `[SEARCH]` "Environment Groups in YAML with sync false does not ask for
  variables on deployment"
  (https://community.render.com/t/environment-groups-in-yaml-with-sync-false-does-not-ask-for-variables-on-deployment/915).
- `[SEARCH]` "PR version of envVarGroup is missing keys that have sync: false"
  (https://community.render.com/t/pr-version-of-envvargroup-is-missing-keys-that-have-sync-false/1727).
- `[SEARCH]` "Environment variable changes aren't picked up on new deployments"
  (https://community.render.com/t/environment-variable-changes-arent-picked-up-on-new-deployments/14786).
- `[SEARCH]` "Runtime-only environment variables"
  (https://community.render.com/t/runtime-only-environment-variables/4569).
- `[SEARCH]` "How to export environment variables?"
  (https://community.render.com/t/how-to-export-environment-variables/8804).
- `[SEARCH]` "Slightly wider env group key inputs"
  (https://community.render.com/t/slightly-wider-env-group-key-inputs/20817) -
  the env group key field is too narrow to show a key at a usable width.
- `[SEARCH]` "If I declare a render.yaml blueprint, can I specify env vars
  through the web admin?"
  (https://community.render.com/t/if-i-declare-a-render-yaml-blueprint-can-i-specify-env-vars-through-the-web-admin/17190)
  - the file-based way and the dashboard way do not agree about who owns a
  variable.
- `[SEARCH]` "Secrets in secret file env automatically makes environment
  variables"
  (https://community.render.com/t/secrets-in-secret-file-env-automatically-makes-environment-variables/3598)
  - a secret file silently becomes ordinary environment variables.
- `[SEARCH]` "What point are environment variables created?"
  (https://community.render.com/t/what-point-are-environment-variables-created/1386)
  - the user cannot tell where a variable came from or who will read it.
- `[SEARCH]` "How can I download my render.yml?"
  (https://community.render.com/t/how-can-i-download-my-render-yml/7460) - the
  dashboard state cannot be exported back to the file that describes it.

The root cause is **semantics, not the widget**: three apply modes, `sync:
true/false`, groups vs per-service, and secret files that silently become
variables. Render's own docs confirm the ambiguity is in the model.

### (e) No real local terminal - COMPLAINT FOUND (with a real counter-example)

- `[COMMUNITY]` r/render_, "Shell / Console Access on Free Tier?"
  (https://www.reddit.com/r/render_/comments/110ltxg/shell_console_access_on_free_tier/). Opened and read.
- `[SEARCH]` "Does render support port forwarding?"
  (https://community.render.com/t/does-render-support-port-forwarding/13161),
  with a staff reply that it is not supported.
- `[SEARCH]` "Access to render with ssh"
  (https://community.render.com/t/access-to-render-with-ssh/22698),
  "Ssh connect for service hosted on free tier render instances"
  (https://community.render.com/t/ssh-connect-for-service-hosted-on-free-tier-render-instances/22550),
  "SSH with multiple instances"
  (https://community.render.com/t/ssh-with-multiple-instances/10936),
  "Disable Shell Access to my service"
  (https://community.render.com/t/disable-shell-access-to-my-service/218).

Counter-evidence, and it is the important half: **paid services do get a real
local terminal**. `[DOC]` https://render.com/docs/ssh.md gives the availability
matrix:

| Service type | Dashboard shell | Direct SSH |
|---|---|---|
| Paid web service | Yes | Yes |
| Private service | Yes | Yes |
| Background worker | Yes | Yes |
| Cron job | Yes, with special behavior | No |
| Free web service | No | No |
| Other service types (static sites, datastores) | No | No |

The gaps are exactly: free tier, port forwarding, browser-based IDE attach, and
sandbox SSH. That is a useful shape for Stratum - the capability matrix is the
UI, and the matrix is explicit rather than discovered by failing.

### (f) Dashboard IA confusion - COMPLAINT FOUND, but not as one canonical thread

- `[SEARCH]` "New Render UI is ugly"
  (https://community.render.com/t/new-render-ui-is-ugly/22410), "Grouping
  services in dashboard"
  (https://community.render.com/t/grouping-services-in-dashboard/16767),
  "Missing Projects, Postgres SQL, and Billing History"
  (https://community.render.com/t/missing-projects-postgres-sql-and-billing-history-on-render-dashboard-seeking-urgent-assistance/35949),
  "Dashboard is Blank"
  (https://community.render.com/t/dashboard-is-blank/18130).
- `[SEARCH]` Render's own feature board asks for the OLD UI back
  (https://feedback.render.com/features/p/ability-to-switch-to-the-old-render-ui),
  plus "Make the sidebar collapsible", "The new dashboard UI has some quirks",
  "Redesign services page".
- The finding is not "one thread with many upvotes" - it is that Render
  redesigned the dashboard and then had to offer an opt-out.

### (g) Rollback that is not really a rollback - COMPLAINT FOUND

- `[SEARCH]` https://community.render.com/t/automatically-rollback-on-failed-deploy/8470
  (wants automatic rollback), https://community.render.com/t/unable-to-rollback/38829,
  https://community.render.com/t/rollback-deployment-on-metric-threshold/18937.
- `[DOC]` https://render.com/docs/rollbacks.md: a rollback is **a new deploy
  that reuses an earlier build artifact**. It skips the rebuild but it is not
  instant, and it does **not** restore saved config, instance count,
  autoscaling, disk state, compute plan, domains, redirects or rewrites. The
  target must be deactivated, and the Docker digest must still be pullable.
- `[DOC]` Multi-service blue/green requires third-party tooling, per Render's
  own blog.

## 2.5 Patterns worth adopting

1. **A "Live" badge that means "what is serving traffic right now", separate
   from "what happened".** Partly **backend** (the enum and the event stream
   must distinguish serving from latest), partly **UI** (the badge and the
   Notices panel).
2. **A closed status enum with named phases, including a pre-deploy phase
   modelled separately from the build.** **Backend** for the enum, **UI** for
   the rendering. Stratum already has `StateOK / StateDrift / StateBlocked /
   StateMissing / StateSkipped / StateFailed` in `internal/status/report.go`;
   Render's set is worth comparing against before changing it.
3. **Declare AND generate in both directions, with a documented seam.**
   **Backend** - a manifest import with a diff preview, and an export that
   strips values and marks the result as not-yet-synced. This is the exact
   shape of Stratum's `config validate|show` -> `plan` -> `apply`.
4. **Ephemeral by default; persistence is an explicit attachment that changes
   the availability guarantee.** `[DOC]` Render says a disk "prevents
   zero-downtime deploys". That is the right way to say it: attaching
   persistence costs you a guarantee, and the UI should say so at the moment of
   attachment, not afterwards. **Backend** for the flag; **UI** for the warning.
5. **Name the consequence before the click.** "Save, rebuild, and deploy" /
   "Save and deploy" / "Save only" is the model. **Pure UI** if the backend can
   report which modes an origin supports.
6. **Local access as a first-class, explicitly matrixed capability, plus a
   non-interactive exec path.** "Each command starts in a fresh shell" and
   "applications must inspect `exit_code`" is a good contract for an agent-facing
   exec verb: no shell state, explicit exit code. **Backend** for exec and key
   management; **UI** for the matrix.
7. **An instant "I am taking this offline" switch** (maintenance mode: 503 plus
   a custom page, private network and SSH still up). Mostly **UI** plus a flag.
8. **Do not promise port forwarding.** Render does not have it. If Stratum
   cannot do it, do not draw a box for it.

## 2.6 Mapping onto Stratum concepts

| Stratum | Render analogue | Note |
|---|---|---|
| machine | a service (web service, private service, background worker, cron job, one-off job) | Render's service types are a taxonomy of *roles*, not of *hosts* |
| origin | none - Render is its own origin | Render has no provider-plugin concept |
| component | a deploy from a repo, or a Blueprint | Render installs by running a build, not by attaching a package to an existing host |
| set | a project, or an Environment Group | Render's "set" is a grouping of services, and Environment Groups are a separate secrets concept with the same word shape - a naming collision worth avoiding |
| client link | SSH to a service instance (paid only), or `render sandboxes exec` (command-scoped, no shell) | the SSH path is per-instance, not per-set; there is no port forwarding |
| snapshot | a disk snapshot, or a sandbox snapshot (scoped to a sandbox group) | Render's sandbox snapshot is the closest thing to Stratum's snapshot: named, reusable, group-scoped, and it restores running processes |

Mapping note: Render is the **deploy-a-service** shape of product, not the
**manage-a-host** shape. Its "set" is a grouping of things it built, not a
preset of machines you provisioned. Stratum's set concept has no Render
analogue and has to be designed from Railway Templates or Fly `fly launch`.

## 2.7 Backend change or pure UI

- **Live badge / serving-vs-latest distinction**: **backend**. `internal/status/report.go`
  already carries `State` per machine and a `ClientLinkState`; serving-vs-latest
  needs the same split, and it is not a rendering change.
- **Status enum**: **backend**. The states must be produced by the run, not
  guessed by the view.
- **Manifest import/export with a diff preview**: **backend**. A config write
  plus a read of the current declaration.
- **Ephemeral vs persistent as an availability-changing flag**: **backend**.
  Render's warning ("adding a disk prevents zero-downtime deploys") means the
  flag must be visible to the provisioning layer, not only to the form.
- **Client link**: **mostly backend**. Render's SSH path needs key management
  and per-instance targeting. The staged version - a copyable SSH command plus
  a copyable exec command - is **pure UI**, and it is the version Stratum's
  `ssh-config <name>` origin verb (config/origins/README.md:35) already
  supports.
- **Exec with a fresh shell per command and an explicit exit code**: **backend**,
  but the primitive (`origin exec`) already exists in
  `config/schema/origin.schema.json:30`.
- **Maintenance mode**: **UI plus a flag**.
- **The availability matrix**: **pure UI**, provided the backend can report
  what an origin supports.

---

# 3. Fly.io (Fly Machines)

Source file for this section: `research/flyio.md` (read in full).

## 3.1 Actual top-level navigation

**FINDING: the Fly dashboard nav is NOT publicly verifiable.** `fly.io/dashboard`
and `fly.io/apps` both render the sign-in page. Everything below is
reconstructed from Fly's own changelog and community announcements, and each
label is tagged VERIFIED (named by a Fly source) or UNVERIFIED (inferred) `[DOC]`.

VERIFIED product areas `[DOC]` https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent.md :
- Apps
- Managed Postgres
- Tigris
- Upstash Redis
- tokens (an account-level Tokens list)

VERIFIED org-level sections, same source:
- Team
- Activity
- Tokens
- Settings

VERIFIED app-page areas, named across Fly's own posts `[DOC]`:
- Overview (status, machines, regions, scale, networking)
- Machines (per process group) - `fly.io/apps/<app>/machines/`
- Monitoring
- Volumes
- Secrets
- fly.toml (the config file, editable in the dashboard)
- Settings

One 2026 IA change worth copying `[DOC]`: "Before: Releases, Deployments,
Configuration, Settings. After: Activities, fly.toml, Settings" - Releases and
Deployments were consolidated into "Activities" and "Configuration" was renamed
"fly.toml".

UNVERIFIED as dashboard labels (do not treat as confirmed): Billing,
Certificates, Networking, Deployments, Releases at the top level.

## 3.2 What works well

- **A closed, published state vocabulary.** created, started, stopped, suspended,
  archived, failed, plus the transient states creating, starting, stopping,
  restarting, suspending, destroying, launch_failed, updating, replacing
  `[DOC]` https://docs.fly.io/machines/machine-states.md
- **One sentence that encodes a three-way topology decision.** "An app with no
  volume or database runs on two Machines (--ha) that stop when idle
  (--auto-stop)." And: "If the app keeps data in memory or a local SQLite file,
  pass --ha=false --auto-stop=off for one Machine that stays on" or "add a
  volume with --volume to keep the data across restarts." The platform knows
  the state-preservation consequence of each topology and names the trade-off in
  the user's terms instead of exposing knobs. `[DOC]`
  https://docs.fly.io/flyctl/cmd/fly_launch
- **Diff, then confirm, then act, for every mutating operation.**
  `fly machine update` shows a diff of the config changes and asks you to
  confirm; if nothing would change it exits with an error, with `--yes` as the
  scriptable escape hatch. The dashboard scale flow mirrors it: "Verify Changes"
  then "Confirm" - "Only after hitting Confirm you will actually apply
  changes." `[DOC]` https://docs.fly.io/flyctl/cmd/fly_machine_update
- **A local client link that is one command and one binary.** `fly ssh console`
  implements the SSH client itself, so you do not need a separate ssh binary;
  `fly proxy` does the same for local ports. Both "Start the Fly agent if it
  isn't running." `[DOC]` https://docs.fly.io/flyctl/cmd/fly_ssh
- **Failures get a copyable brief.** `fly deployments diagnose` produces "a
  Markdown brief on a GitHub deployment" for "whoever has to fix the repository,
  a person or a coding agent", covering the failed step, its errors and the end
  of its log, the files Fly generated, the last deployment that worked and what
  to do next. `[DOC]` https://docs.fly.io/flyctl/cmd/fly_deployments_diagnose.md
- **Consistency as a stated goal.** "Apps, Managed Postgres, Tigris, Upstash
  Redis and tokens used to each have their own layout." Now they share "a
  header with the page title, and the create button always in the same corner",
  "the same row actions, in the same place", and empty lists carry "an action
  button, the CLI command and a link to the docs". The principle, verbatim:
  "An agent that has learned one list page now knows all of them. And so do
  you." `[DOC]`
- **The whole platform is written as an agent instruction file.**
  https://fly.io/agents.md , plus `fly setup agent` which detects 11 coding
  agents, installs the Fly agent skills into each, and registers the hosted MCP
  server https://mcp.fly.io with an entry that "stores only the URL". `[DOC]`

## 3.3 Fly has no saved machine snapshot - the honest mapping

This is the sharpest finding for Stratum's "snapshot" concept.

- Fly's own docs say the rootfs is "a blank slate on every startup" and "Attach
  a volume for persistent storage" `[DOC]` https://docs.fly.io/machines/overview.md
- A Machine's rootfs is a read-only image layer plus a writable layer, and the
  writable layer is **reset on stop**. Staff confirmed that tools installed
  over SSH do not survive a restart. `[DOC]`
  https://community.fly.io/t/a-new-way-to-rootfs/19196
- **Stop vs destroy** `[DOC]` https://docs.fly.io/about/pricing :
  - STOP: rootfs writable layer LOST; image layer, secrets, fly.toml, IPs and
    certificates SURVIVE; an attached Volume SURVIVES; but compute stops and
    "For stopped Machines we charge only for the root file system (rootfs)
    needed for each Machine" - "Each 1GB of rootfs for a Machine stopped for 30
    days is $0.15". A stopped machine is **not free**.
  - DESTROY: machine and rootfs GONE; the attached Volume SURVIVES.
- **There is no user-facing saved machine snapshot.** `fly machine clone` copies
  "the same config and image" with "a new empty volume" - it does **not** copy
  disk state `[DOC]` https://docs.fly.io/flyctl/cmd/fly_machine_clone.md .
  Volume snapshots capture **volume data only**. Suspend snapshots are tied to
  "the exact code and state of the machine" and are discarded on deploy.
- The restore path exists but is narrow: `fly volumes create --snapshot-id`
  restores volume data into a NEW volume, and `fly scale count
  --with-new-volumes --from-snapshot` does the equivalent for a machine group.

Consequence for Stratum: "snapshot" must be modelled as **a saved persistent
disk or a saved component definition**, not as a saved machine image - unless
Stratum's origin plugins can promise disk-state copy, which Fly's clone cannot.

## 3.4 What does not work well (community complaints)

### (a) Pricing surprises

`[COMMUNITY]` https://community.fly.io/t/unexpected-and-unexplained-increase-in-costs/22890
- A roughly 70% unexplained increase in the bill, described in the thread as
  "THEFT", with no email sent. Also July 2024 per-region repricing and an
  Oct 2024 unbundling of support (support plans from $29/mo Standard).
- Two structural reasons, both documented rather than accidental:
  - a stopped machine still costs rootfs ($0.15/GB/30 days), and
  - volumes are billed "whether they are attached to a Machine or not".
  So the bill can grow while nothing is running, and nothing in the dashboard
  says which line item grew.

### (b) Failed deploys with no clear error

`[COMMUNITY]` https://community.fly.io/t/deploy-failing-with-no-logs/28064
- June 2026. The dashboard deploy button shows only "Uh oh, deployment failed."
  and never reaches the Build Image step, with no logs; the CLI deploy works.
  Staff replicated it ("dashboard deploys with a custom toml path fail
  silently") and shipped "a change that brings the deployer errors up in the
  Launch UI." Evidence that surfacing the underlying command error is a live,
  valued direction at Fly.

`[COMMUNITY]` https://community.fly.io/t/app-machine-can-t-start-in-gru-no-capacity-available-in-gru/28882
- Oct 20 2026. Production down, site returns 502, dashboard says "Proxy not
  finding machines to route requests", restart disabled, a machine **plus a new
  volume** were created without the user asking, the machine "starts, exits
  after ~3 seconds with exit_code=0, no logs"; `fly machine start` fails with
  "aborted: machine can't start at the moment"; `fly deploy` fails with
  "failed to launch VM: no capacity available in gru". No Fly staff reply.
  Community reply: "the dashboard can be inaccurate sometimes".
- The error vocabulary is inconsistent: "no capacity available in <region>" vs
  "machine can't start at the moment" vs a 502 with no explanation.

`[SEARCH]` more of the same class:
- https://community.fly.io/t/capacity-issues-in-sydney-region/29288
- https://community.fly.io/t/machine-start-error-insufficient-memory-available-to-fulfill-request-in-ams-region/29000
- https://community.fly.io/t/no-capacity-available-in-sjc/25183
- https://community.fly.io/t/apr-22-2025-failed-to-deploy-no-capacity-available-in-region-bom-india/24662
- https://community.fly.io/t/deployment-error-no-capacity-available/16470

`[COMMUNITY]` https://community.fly.io/t/machines-first-impressions/5571
- `fly machine list` could show **stale** state because of caching ("Always
  favor querying the ID directly"); machines could get stuck and require
  deleting and recreating the app; an exit-code-0 autostart did not update
  status or DNS.

### (c) Blue/green and rolling deploy confusion

`[COMMUNITY]` https://community.fly.io/t/blue-green-deployment-always-deploy-instantly/27642
- April 2026. With `strategy = "bluegreen"`, the green machines "always sees my
  green machines as passing health checks immediately" - even before the VMs
  start or the 10s grace period ends - so Fly "instantly stop[s] the blue
  machines and migrate[s] the green machines over", cutting traffic before
  green has booted. `fly checks list` showed both checks as "warning" with "the
  machine hasn't started". Root cause was `processes = ['app']` inside
  `[http_service]`; removing it restored proper gating. Confirmed fixed by the
  OP.

`[COMMUNITY]` https://github.com/superfly/flyctl/issues/4886
- May 2 2026. `bluegreen` deploy launches a new fleet and never destroys the
  blue one when fly.toml lacks an explicit `[processes]` block. Each deploy
  doubles the fleet (2 machines -> 4), the load balancer splits traffic roughly
  50/50 between old and new SHAs, and `fly deploy` still **exits 0**. Fixed by
  a bluegreen safety check in PR #4982.

The documented trap behind all of this `[DOC]`
https://docs.fly.io/blueprints/seamless-deployments : rolling is the default;
canary and bluegreen "can't use attached volumes"; and "Working with health
checks and at least two Machines, you can avoid downtime." One machine means
one unavoidable gap, and Fly's own forum says so: "You can't have a rolling
deployment with a min number of machines of 1 and not have downtime."
https://community.fly.io/t/rolling-update-always-causes-downtime-proxy-errors-in-log/24133

`[SEARCH]` https://community.fly.io/t/how-do-i-eliminate-the-20s-downtime-when-running-flyctl-deploy-strategy-bluegreen/3053
- The bluegreen strategy still leaves roughly 20 seconds of downtime.

### (d) Environment-variable editing UX

`[COMMUNITY]` https://community.fly.io/t/why-is-fly-secrets-list-not-showing-the-values/7192
- Sept 2022. The user points out that anyone who can run `fly secrets list` can
  also `fly ssh console` and run `printenv`; posts a Python script to read the
  values; asks "Would be nice if I could just use fly secrets for this."
  Staff answer: "Our API doesn't have access to the contents of secrets" -
  sealed in a software HSM, only an authenticator tag is stored - and "Our API
  can't recover secrets at all, because it doesn't store them."
- Reading: **write-only secrets are an architecture choice, not a UI bug.** The
  honest UI is "this value is stored and cannot be shown again", which is
  exactly what the Stratum prototype already does with provider keys.

The trap that is a real UX problem `[DOC]`
https://docs.fly.io/reference/configuration/ : "Secrets take precedence over env
variables with the same name." So editing `[env]` in fly.toml while a
same-named secret exists appears to do nothing at all.

And secrets require a redeploy `[DOC]` https://docs.fly.io/reference/secrets/ :
"`fly secrets set` updates each Machine and restarts it". A change to a
variable is not a change until a new release exists.

`NO COMPLAINT FOUND` for "fly.toml in git vs dashboard" drift. Fly treats
fly.toml as the source of truth and exposes it as an editable tab, plus a CLI
round-trip (`fly config save -a APP_NAME`). No community thread complains
about the two going out of sync.

### (e) No real local terminal or browser access

**The browser terminal existed and was removed** `[COMMUNITY]`:
- https://community.fly.io/t/introducing-fly-io-terminal/10464 - the Jan 2023
  announcement. A browser terminal with flyctl built on "machines magic",
  deploying a private terminal per user, which after "10 minutes of inactivity,
  it will automatically shut down". It was fragile from the start: a "Finishing
  Checking if machine is reachable" spinner that stuck, shutdown "for a few
  days" for abuse, file upload freezing the shell, the shell opening in /app/bin
  rather than home, no command history.
- https://community.fly.io/t/cant-find-web-cli/17092 - Dec 2023. The user asks
  "has something changed? has the terminal been removed? is it permanent?" One
  reply from another user; **no Fly staff reply**. Nobody could say where it
  went.

So Fly's local access story in 2026 is CLI + WireGuard + a hosted MCP server.
**There is no browser terminal.** Verified, not inferred.

### (f) Dashboard IA confusion

`[COMMUNITY]` https://community.fly.io/t/machines-first-impressions/5571
- The clearest statement of the Apps-vs-Machines split from a user's side:
  "2 kinds of apps", unclear routing and config boundaries, fly.toml "mainly
  needed for the `app` field", the belief that Volumes "just can't work" with
  Machines (staff admitted "Volumes work but aren't documented"),
  registry.fly.io "almost undocumented", and Machines promoting raw API calls
  over flyctl. A later post in the same thread: "personally I despise any
  notion of machines." Staff kurt: "You don't need to worry about machines. We
  needed them for ourselves."

`[COMMUNITY]` https://community.fly.io/t/difference-between-apps-and-machines/9390
- The user could not tell how Apps and Machines differ, asked whether multiple
  apps can run on one machine and how to deploy "a bare machine with no app on
  it". Staff: "there's no offering at Fly where you get a full VM".
- A Fly Machine is "a single VM instance, in one region, that can boot very
  quickly"; a Fly App is "an abstraction on top of Fly Machines".

`[COMMUNITY]` https://community.fly.io/t/feature-improved-app-page/5213
- "Added volumes and secrets tabs with read-only data for now." The
  read-only caveat is itself the smell: the dashboard could not edit config.

`[COMMUNITY]` https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553
- Scaling moved entirely into the UI, but GPU machines and machines with
  volumes are explicitly out of scope - "CLI (fly machine clone) still
  recommended". The dashboard has a known hole where the CLI is required.

`NO COMPLAINT FOUND` for a Fly-vs-Railway/Render IA comparison as a specific
complaint. Comparison pages exist (fly.io/learn/fly-vs-railway,
fly.io/learn/fly-vs-render) but no forum thread makes the complaint.

### (g) The "lost my trust" thread

`[SEARCH]` Reddit: "Fly.io lost my trust, what do you think about it?"
https://www.reddit.com/r/fly_io/comments/1ga932z/flyio_lost_my_trust_what_do_you_think_about_it/
- Snippet only; the visible engagement is 14 upvotes and 11 comments. The
  reasons were truncated and the body was not read, so the reasons are not
  asserted here.

`[COMMUNITY]` https://community.fly.io/t/lost-trust-in-fly-io-exteremely-unreliable-platform/28682
- Sept 22 2026. The readable equivalent. Ran an app on Fly for several years
  and regrets it: every downtime affecting paying customers traced to Fly,
  citing "network connectivity issues and emergency host maintenance with
  short notice." Verdict: "I'd stay away if I were you from Fly." One reply
  recommending at least 2 instances in different regions because a single
  instance cannot deliver good uptime given "unpredictable network hiccups,
  routing troubles, power outages, platform updates". No Fly staff reply.
  (The thread title has a typo - "exteremely" - reproduced verbatim.)

`[COMMUNITY]` https://community.fly.io/t/hardware-failure-in-lhr-two-of-my-dbs-down-for-24-days-as-a-result/20029
- May 2024. Two DBs down for 24 days after an LHR host failure; the notice
  appeared only as a login/banner message and arrived too late; **volume
  snapshots could not be listed while the machine was down**. The user deleted
  the faulty apps and worried that would block a later restore. This is the
  same failure mode as Vercel issue #546 in a different product: the store
  that is supposed to save you is unreachable exactly when you need it.

## 3.5 Patterns worth adopting

1. **One sentence that encodes a three-way topology decision** rather than a row
   of knobs. Map: the set creator gets one sentence naming the options -
   ephemeral machine that dies with the session, machine plus a persistent
   disk, or a warm pool - with the cost and the data-retention consequence of
   each.
2. **Diff, then confirm, then act, for every mutating operation**, and refuse
   no-op changes ("if nothing would change, it exits with an error"), with a
   non-interactive apply for scripts.
3. **Make ephemerality explicit at the point of creation, and charge honestly
   for what survives.** A machine must be created with an explicit persistence
   choice, and the UI must say in one line what survives a stop and what
   survives a delete.
4. **A local client link that is one command and one binary**, with the client
   bundled, plus a local port-forward for the app's own ports. The UI must
   distinguish three failure domains: the machine is down, the link or tunnel
   is down, and the target service inside the machine is down - because Fly's
   threads show all three being conflated.
5. **Make the machine surface agent-readable, and give failures a copyable
   brief** rather than a banner: failed step, its errors, the tail of its log,
   the last known good state, what to do next.
6. **Write the whole platform as an agent instruction file** plus one setup
   command that installs the skills and registers the MCP endpoint, so a
   client's AI can provision a machine and install a component without
   screen-scraping the UI.

## 3.6 Mapping onto Stratum concepts

| Stratum | Fly analogue | Note |
|---|---|---|
| machine | a Fly Machine | "a single VM instance, in one region, that can boot very quickly"; Stratum's machine is the same primitive |
| origin | none built in - Fly is one origin | Stratum's origin plugins generalise it |
| component | a process group in fly.toml plus the Docker image | Fly has no "install an app onto an existing host"; its per-machine equivalent is `fly machine run` / `fly machine update` |
| set | a Fly App | "an abstraction for a group of Fly Machines running your code" - a named group of machines, exactly a set |
| client link | `fly ssh console` plus `fly proxy` | the best local-access implementation of the five; one command, one binary, no separate ssh needed |
| snapshot | **no true analogue** | the honest mapping is a saved persistent disk (volume snapshot) or a saved component definition - `fly machine clone` copies "the same config and image" with "a new empty volume" |

## 3.7 Backend change or pure UI

- Topology preset sentence -> **pure UI plus copy**, but the backend must
  materialise the chosen topology (a preset id per shape).
- Diff-then-confirm, refuse no-op -> **pure UI** if the backend already returns
  an effective-config diff; `stratum plan` already prints the ordered steps,
  so the plan object is the natural diff.
- Ephemeral vs persistent choice at creation -> **backend**: the origin plugin
  needs a disk/persistence option and the UI must report what survives a stop
  and what survives a delete.
- Volume snapshot create / list / restore-into-new-resource -> **backend**.
  The restore path must state "config copied, disk not copied", because that
  is exactly where Fly's clone surprises people.
- Client link -> **no backend for the link itself**; **yes** for the machine
  API to expose the same events and status that `fly machine status` gives
  (state, health checks, recent events, JSON mode) so the link UI can tell
  "machine down" from "tunnel down" from "service down".
- Copyable failure brief -> **backend** for the brief endpoint; **pure UI** for
  the copy button and the JSON/Markdown toggle.
- agents.md equivalent -> **no backend** for the instruction file and skills;
  **yes** for the MCP surface and for the "show the URL to the human and wait
  for approval" auth step.

---

# 4. Vercel

Source file for this section: `research/vercel.md` (read in full). Evidence
labels below follow the same convention as section 1.

## 4.1 Actual top-level navigation

The Vercel docs do **not** enumerate the dashboard navigation
(`vercel.com/docs/dashboard-features` is HTTP 404). The nav was read from the
server-rendered HTML of vercel.com, where every entry carries a
`data-sidebar-link-key` (label) and `data-sidebar-route` (route) attribute
`[DOC]`.

Account / team level, verbatim, in order `[DOC]`:

```
Repositories  Projects  Deployments  CI  Logs  Traces  Analytics
Speed Insights  Observability  Firewall  CDN  Environment Variables  Domains
Connect  Integrations  Storage  Flags  Agent  Boards  Scans  Vulnerabilities
AI Gateway  Sandboxes  Workflows  Images  Drives  Daemons  Usage  Support
Settings
```

Project level `[DOC]`: Deployments, CI, Logs, Traces, Workflow Runs, Analytics,
Speed Insights, Observability, Firewall, AI Gateway, Connect, Flags, CDN,
Schedules, Daemons, Container Images, Drives, Storage (Postgres / Blob / Global
Config / Integrations), Security (Issues).

Three corrections to the assumed nav, all verified `[DOC]`:
- There is **no** top-level "Teams" item. Teams are chosen with a team
  switcher: "Ensure you have selected your Team from the team switcher."
- There is **no** top-level "Marketplace" item. Marketplace is reachable only
  as Team Settings `/settings/marketplace` and `/integrations/marketplace`.
- There is **no** top-level "Environments" project item. "Environment
  Variables" **is** top-level at account level; "Environments" lives under
  Project Settings.

IA finding: **Sandboxes is scattered three ways** - account `/[team]/~/sandboxes`,
project `/[team]/[project]/sandboxes`, and Project Settings > Sandboxes. By
contrast Deployments is one top-level project item. The project-vs-team split is
the recurring complaint.

## 4.2 What works well

- **Detect and default, do not configure.** "Vercel detects the framework and
  configures the build output, routing, caching, and runtime for the project."
  `[DOC]` The user never fills in a build config for a common framework.
- **The deploy path is one command.** "vercel deploy" - the first deploy
  targets production; `--target=preview` selects the other target. `[DOC]`
- **Promote is a separate, named act from deploy.** Deploy to preview, then
  "manually promote your deployment to production". Deploying and promoting are
  two different acts and the product names both. `[DOC]`
- **Instant Rollback is a first-class action** with its own documentation page,
  and Rolling Releases let you serve a configurable fraction of traffic to the
  new deployment (5%, etc.) and promote it to 100% when ready. `[DOC]`
- **Promotions and rollbacks run one at a time.** Serialised, so two people
  cannot fight over production. `[DOC]`
- **Logs are bound to the artefact.** "To access build logs, click the Build
  Logs button from the production deployment tile from the projects overview
  page." The log lives on the thing it describes, not in a separate log
  browser. `[DOC]`
- **Failure isolation is stated.** With Fluid compute, "Unhandled errors won't
  crash other concurrent requests running on the same instance". `[DOC]`

## 4.3 Vercel Sandbox: the closest analogue to Stratum

`[DOC]` https://vercel.com/docs/sandbox

- "Vercel Sandbox runs untrusted code in isolated Linux microVMs. Give coding
  agents a workspace, control network access, and keep files across sessions
  with Vercel Drives."
- "Each sandbox runs in a Firecracker microVM with its own kernel, filesystem,
  and network namespace."
- Default image `vercel/sandbox/universal`: Node.js LTS, Python 3.14, coding
  agents, utilities, full root. Privileged processes are allowed.
- **Session-based, not continuous.** Default 5 minute session, extendable to
  45 minutes (Hobby) or 24 hours (Pro/Enterprise) via `sandbox.extendTimeout()`.
- **Persistent by default.** "Filesystem and configuration snapshotted on
  stop." `persistent: false` (or `--non-persistent`) discards the filesystem;
  "Not restored on resume" - only the disk survives. Snapshots expire 30 days
  after last use.
- A stopped sandbox's public URL returns **HTTP 410**. The machine is gone and
  says so.
- 64 GB NVMe disk per sandbox. 150 -> 2,000 concurrent sandboxes (Aug 2025) ->
  10,000 (Dec 2026), 4 -> 15 exposed ports each.

**The client-link story, which is the strongest thing Vercel has** `[DOC]`
https://vercel.com/docs/sandbox/sdk/cli:

- `sandbox connect <name>` - "Start an interactive shell in an existing
  sandbox." A real interactive shell in the running microVM.
- `sandbox sh` - create a sandbox and open an interactive shell; `--rm` deletes
  it when the shell exits.
- `sandbox exec <name> -- <cmd>` with `--interactive`, `--workdir`, `--env`,
  `--timeout`, `--detach`, `--stdin`.
- `sandbox create --publish-port 8080` (alias `-p`) makes a port externally
  reachable; `sandbox domain <name> <port>` prints the public domain for it.
- The exposed port set is a **named, listable, revocable resource**:
  `sandbox config ports my-sandbox -p 3000 -p 8000`, and
  `sandbox config ports my-sandbox` clears all.
- `sandbox fork <source>` starts a new sandbox from the source's current saved
  snapshot, inherits its configuration, excludes unsaved changes from a running
  session, and does **not** inherit drive mounts. `--env` replaces the whole
  inherited environment rather than merging it.

**Snapshots are a first-class resource** `[DOC]`
https://vercel.com/docs/sandbox/concepts/snapshots : `sandbox snapshots list |
get | delete | tree`. The tree walks the snapshot ancestry parent -> child.
Snapshots outlive the sandbox they came from. In the nav "Snapshots" is a
first-class item under Observability > Compute, next to Functions, Middleware,
Sandboxes, Policies, Settings, Drives.

**The model worth copying verbatim:** compute is ephemeral and elastic (Fluid
compute shares instances, sandbox sessions time out) while persistence lives in
explicitly named stores - Snapshot, Drive, Container Image, Postgres, Blob -
each with a stated lifetime.

## 4.4 What does not work well (community complaints)

### (a) Pricing surprises - the default is the complaint, not the price

`[COMMUNITY]` https://community.vercel.com/t/184-84-unexpected-build-minutes-charge-turbo-default-invoice-d1daa0bb-0011/39429
- 2026-04-26, 66 views, 2 likes, 3 posts.
- Paraphrase: the invoice was $188.08 and $184.84 of it (about 98%) was Build
  Minutes, which he calculates at roughly the Turbo rate of $0.126/min. He
  upgraded to Pro expecting only the $20/month fee and says he was "not clearly
  informed" that projects would default to Turbo build machines, or that
  automatic Git deployments would be billed at the Turbo rate. He had 84
  projects, all defaulted to Turbo. He then moved every project to Standard,
  disabled on-demand concurrency, set the team default build machine to
  Standard, and set Spend Management to $30 with pause-on-limit.
- Consensus: one reply pointing him at the billing case route.
- Why it matters: the surprise is a **default he never chose**.

`[COMMUNITY]` https://community.vercel.com/t/unexpected-billing-spike-from-ai-scraper-on-vercel-development-deployment/31813
- 2026-01-22, 118 views, 0 likes, 2 posts.
- Paraphrase: roughly $1,900 of unexpected Function Duration charges in one
  month caused by an "aggressive AI scraper" hitting a staging build on a
  `.vercel.app` URL, on a project whose prior usage was near $0. The Spend
  Management on-demand budget of $200 did not stop it and no notification
  arrived.

`[SEARCH]` Reddit, not fetchable, snippet only:
- "$3152 in unexpected Vercel Sandbox charges from a project we never created"
  - https://www.reddit.com/r/vercel/comments/1xbjrlk/3152_in_unexpected_vercel_sandbox_charges_from_a/3152_in_unexpected_vercel_sandbox_charges_from_a/
- "Vercel now charging only for used CPU cycles. how does it change decisions on
  where to host your services?" - r/nextjs. The clearest public signal that the
  Active-CPU-only billing model confuses people on its own, without a bug.
- A dedicated "Sandbox Pricing Calculator - Vercel vs. Freestyle" thread.

### (b) Failed deploys with no clear error

Six separate community threads with the same shape - "the build succeeded, the
deployment failed with an unexpected error" - which makes this a **recurring,
named failure class**, not a one-off `[COMMUNITY]` (URLs confirmed; the bodies
of these are search-snippet only):

- https://community.vercel.com/t/deployment-fails-with-internal-vercel-error-after-successful-next-js-build/50615
- https://community.vercel.com/t/preview-fails-with-internal-vercel-error-after-successful-build/50586
- https://community.vercel.com/t/build-fails-with-error-debug-failure-immediately-after-successful-vite-build/43893
- https://community.vercel.com/t/build-succeeds-but-deployment-fails-with-enoent-export-detail-json-error-next-js-app-router/45172
- https://community.vercel.com/t/next-js-16-deployment-fails-with-unexpected-error-despite-successful-build/42019

The official troubleshooting page has a section literally titled **"Build Logs
not available"** `[DOC]`
https://vercel.com/docs/deployments/troubleshoot-a-build - the platform
sometimes cannot show the log that would explain the failure.

**The sharpest complaint for Stratum, on GitHub, open with 0 comments and no
Vercel response** `[COMMUNITY]`:
- https://github.com/vercel/sandbox/issues/546 - resuming a stopped sandbox
  whose snapshot has **expired** hangs for about 300 seconds, and each retry
  repeats the delay. Snapshot expiry surfaces to the user as a **hang**, not as
  a clear error.
- https://github.com/vercel/sandbox/issues/338 - `getCommand` gives no
  information about stopped sessions.
- https://github.com/vercel/sandbox/issues/363 - a network error or 5xx can make
  `runCommand` execute twice; there is no idempotency key.
- https://github.com/vercel/sandbox/issues/518 - `runCommand` without
  `detached` fails to retry a 429.

`NO COMPLAINT FOUND` for "OOM during build" as a user complaint. The behaviour
is documented (`vercel.com/docs/deployments/troubleshoot-a-build`) but no forum
thread complains about it. It is not asserted as a complaint.

### (c) Blue/green and preview-versus-production confusion

`[COMMUNITY]` https://community.vercel.com/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599
- The dashboard/API status string reported is READY / PROMOTED. The complaint is
  that a **preview** deployment came back classified as production.

`[COMMUNITY]` https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885
- Status reported: ERROR. Same class of complaint: a branch deployment landed in
  the wrong target.

### (d) Environment-variable editing UX - the big one

`[COMMUNITY]` https://community.vercel.com/t/poor-ux-of-environment-variable-creation-form/50124
- 2026-10-02, 0 likes, 0 votes, 1 post, no replies, no Vercel staff response.
- Paraphrase: the new environment variable form is "completely unusable".
  Four specific complaints: (1) environments and git branches are mixed
  together under a single dropdown; (2) the branch selector's search filter
  "DO NOT WORK at all", so you must manually scan the list, and the text
  overflows the dropdown; (3) you must select a preview branch and then go back
  and manually disable the inapplicable environments - "a waste of effort";
  (4) the dropdown design itself is "atrocious and confusing".
- Consensus: none. Zero replies, zero likes, no staff response.
- This is the exact failure mode the current UI has: one dropdown mixing
  environments and branches, with a non-functioning filter.

`[COMMUNITY]` https://community.vercel.com/t/ux-issue-adding-environment-variables/2053
- 2024-11-18, 159 views, 0 likes, 6 posts.
- Paraphrase: adding multiple environment variables became unreliable. After
  entering the first variable he selected "Add more", entered the second, then
  "Add more" again for the third. All three appeared in the UI but **the build
  used only the first two**; he had to create a fourth field for all three to
  become available.
- Consensus: Vercel staff called the behaviour "strange" and asked for a
  screencast.
- Why it matters: the form showed three values and the build saw two. A UI
  that shows more than the backend applied is worse than no UI.

### (e) No real local terminal or browser access

- `vc shell` **does not exist**: `vercel.com/docs/cli/shell` is HTTP 404 and
  there is no `shell` command in the CLI list `[DOC]`. The closest documented
  thing is `sandbox connect`, and that is Sandbox only, not Functions.
- **No SSH for serverless functions at all.** Staff declined the request in
  2020 with the reason that is worth remembering:
  "there might be multiple instances of it, or zero instances in the case of
  zero traffic" `[COMMUNITY]` https://github.com/vercel/vercel/discussions/5188
- There is **no documented web terminal in the browser** for a sandbox. The
  local story is CLI-first: `sandbox connect` and `sandbox domain`, not a
  browser-based SSH.

### (f) Dashboard IA complexity

- Sandboxes is reachable three ways (account, project, Project Settings) while
  Deployments is one. A user hunting for "the sandbox I made" has to know which
  level they are at.
- "Environment Variables" is a top-level account item but "Environments" is
  not a top-level project item. The same concept is split across two levels
  and two names.
- Marketplace is top-level nowhere, yet reachable by two different routes.
- There is no "Teams" item, so the concept that scopes half the nav is behind
  a switcher.

### (g) Errors and support

`[SEARCH]` https://community.vercel.com/t/urgent-vercel-account-security-breach-and-5-500-in-unauthorized-transactions/46813
- An account-level security breach report (body not read). It is the likely
  cause of the "$3152 in unexpected Sandbox charges" complaint in (a), which is
  worth stating as a hypothesis rather than a fact.

## 4.5 Patterns worth adopting

1. **Promote is a separate, named act from deploy.** "Deploy to preview" and
   "promote to production" are two buttons with two meanings, never one
   ambiguous "deploy".
2. **Instant Rollback as a first-class action**, with the release candidate
   visible while it is being decided.
3. **Rolling releases as a traffic fraction**, not a binary switch: 5% now,
   100% later, rollback from the candidate.
4. **Serialise promotions and rollbacks.** One at a time, so two people cannot
   fight over production.
5. **Bind logs to the artefact.** The log lives on the deployment tile, not in a
   separate log browser.
6. **Detect and default.** Never make the user configure what can be detected.
7. **Exposed ports as a named, listable, revocable per-machine resource** with a
   cap you can see and change one at a time.
8. **Separate "what persists" from "what is ephemeral", and name the stores.**
   Snapshot, Drive, Container Image, Postgres, Blob - each with a stated
   lifetime.
9. **Snapshot expiry as a date, and a stopped machine as a status.** A stopped
   sandbox's public URL returns HTTP 410; the failure mode to avoid is the
   300-second hang of issue #546.
10. **Prefill a form from a link, never save from a link.**
11. **Make "you must redeploy" part of the change, not a footnote.**

## 4.6 Mapping onto Stratum concepts

| Stratum | Vercel analogue | Note |
|---|---|---|
| machine | a Sandbox (a microVM you create, run a command in, and throw away) | Sandbox is a machine with a session lifetime, not a service |
| origin | none - Vercel is its own origin | Stratum's origin plugins are the generalisation |
| component | a deployed project (a framework app), an integration, a Marketplace provider | Vercel has no "install an app onto a host" step; it has "deploy a project" |
| set | a team, or a project holding several services | a set is a named group of machines, which Vercel has no word for |
| client link | `sandbox connect` plus `--publish-port` and `sandbox domain` | the closest thing any of the five products has to Stratum's client link, and it is CLI-first, not browser-first |
| snapshot | a Sandbox snapshot (automatic on stop, 30-day expiry) and a Drive | snapshots outlive the sandbox, which is exactly the "named store with a stated lifetime" model |

Mapping note: the "component" axis is the one Vercel does not have. Vercel
deploys a project; it does not install an app onto a host you already have.
Stratum's home layer (apps installed on machines) has no Vercel analogue and
must be designed from Railway's Templates and Fly's `fly launch` instead.

## 4.7 Backend change or pure UI

- `sandbox connect` -> **pure UI**, if Stratum's client link already carries a
  terminal session to a machine. `config/origins/README.md:35` defines the
  origin verb `ssh-config <name>` ("print a `~/.ssh/config` Host block"), so
  the primitive exists. Same primitive, different name.
- `--publish-port` / `sandbox domain` -> the **UI half is pure UI** if Stratum
  can already proxy a port and hand back a URL. The **semantics need backend**:
  Vercel makes the exposed port set a per-machine resource with a cap that you
  can list and revoke one at a time. That is the piece worth copying.
- snapshot list and delete -> Stratum's origin verbs already cover save and
  list (`internal/apply/snapshot.go`). The gap is **backend** for snapshot
  **parent** metadata (to support a tree) and for **fork** (start a new machine
  from a snapshot), plus a TTL surfaced as a date.
- session timeout, and HTTP 410 on a stopped machine -> **backend** (a
  lifecycle state plus a status the client link can render as "this machine is
  gone").
- The "named stores with stated lifetimes" split (running now vs named things
  that persist) -> **pure UI** if the report envelope already carries both;
  **backend** if the per-store lifetimes have to be fetched.

---

# 5. Supabase

Source file for this section: `research/supabase.md` (read in full).

**Evidence caveat.** WebFetch is blocked for reddit.com and old.reddit.com
from this environment, so **every Reddit item below is `[SEARCH]` tier**:
title and URL exact, body a search-engine rendering, **vote counts not
visible**. GitHub issues and discussions marked `[COMMUNITY]` were opened and
read in full.

**A note on the nav list.** The Supabase docs never enumerate the dashboard
navigation - the whole doc index (https://supabase.com/docs/llms.txt, 1048
lines) has no page that lists it. The list below comes from the open-source
Studio source, which is authoritative for the label strings.

## 5.1 Actual top-level navigation

`[DOC]` From `apps/studio/components/layouts/Navigation/NavigationBar/NavigationBar.utils.tsx`
in supabase/supabase master, exact label strings:

- Table Editor
- Explorer (feature-preview gated; replaces the old SQL editor)
- SQL Editor (shown when the Explorer preview flag is off)
- Database
- Authentication
- Storage
- Edge Functions
- Compute (marked `isNew: true`, feature-flag gated, private alpha)
- Realtime
- Issues (labelled "Advisors" when the issues-inbox feature flag is off)
- Observability (the Reports / Usage surface)
- Logs
- Integrations
- Project Settings

`[DOC]` **Two labels that do NOT exist**: there is no "Add features" step in
the project wizard, and there is no "SQL (new)" nav item. Any comparison that
lists them is comparing against a product that is not shipped.

`[DOC]` The **environment/branch switcher lives in the global header**, not in
the sidebar. The sidebar lists products only.

## 5.2 What works well

- **Per-step workflow status with named terminal states.** `[DOC]`
  https://supabase.com/docs/guides/deployment/branching/troubleshooting: the
  branching workflow has named steps (clone, pull, health, configure,
  migrate, seed, deploy) and each gets one of CREATED ("The step hasn't
  started."), RUNNING ("The step is in progress."), EXITED ("The step
  succeeded."), PAUSED ("The step finished with a warning, or was skipped on
  purpose. Later steps still run."), DEAD ("The step failed. Steps that
  depend on it don't run."). "A DEAD migrate step stops the seed and deploy
  steps." "A failed health check is a warning." This is the cleanest status
  model of the five products.
- **Logs are one click away from the failed step.** `[DOC]` Dashboard ->
  "Manage Branches" -> select branch -> "View logs".
- **Advisors are deterministic checks that ship with the platform**, not
  AI guesses: "health, security, and performance issues in your project",
  including "elevated error rates, misconfigured RLS policies, or missing
  indexes", split into three surfaces (health, security, performance), each
  finding carrying a severity, description, consequence, background and
  corrective steps. Reachable from the dashboard, MCP (`get_advisors`), the
  CLI (`supabase db advisors`) and the Management API.
- **One symbol for the mental model of credentials.** `[DOC]` Two key types,
  both prefixed `sb_`: `sb_publishable_...` and `sb_secret_...`. The
  publishable key is "Safe to expose online", the secret key "bypassing Row
  Level Security" and "Policies never apply to a secret key". The guide's own
  analogy: the publishable key "is taped to the front door, and it only opens
  the lobby".
- **Price at the point of choice.** `[DOC]` Every compute size shows both the
  hourly and the monthly price next to it, so the choice is priced as it is
  made.
- **A new project is never an empty page.** `[DOC]` The home screen offers
  runnable example projects for the stack you are about to write (Svelte
  kanban, Next.js Realtime chat, Expo starter, NestJS example, Flutter chat,
  and more).
- **One-click branch creation.** `[DOC]` https://supabase.com/blog/branching-2-0:
  "You can now create branches with Git, without Git, or a combination of
  both." Available from the dashboard, the CLI, or the Management API.
- **A free-tier lifecycle you can see.** `[DOC]` Free-plan projects auto-pause
  after 7 days of low activity and are restorable for 1 year
  (https://supabase.com/docs/guides/platform/free-project-pausing).

## 5.3 Supabase Compute (private alpha, announced 2026-10-27): the closest analogue, and a warning

Sources: https://supabase.com/blog/supabase-compute-private-alpha ,
https://supabase.com/compute (waitlist),
https://supabase.com/docs/guides/ai-tools/compute-private-alpha.md ,
https://github.com/orgs/supabase/discussions/52403 ,
and the marketing source in the repo at
`apps/www/app/(products)/compute/_components/WorkloadsSection.tsx`.

**The three-way terminology split is the finding.** Three first-party surfaces
describe the same product with three different vocabularies:

1. **Marketing** (product page and `WorkloadsSection.tsx`): two workload
   shapes. "Sandboxes" - "Isolated environments for agent code", "Execute code
   in a secure, isolated environment - one per task, per session, or per
   agent", "Provision programmatically via the API or MCP server", "Suspend and
   resume with state preserved". "Services" - "Always-on backends in any
   language", "Auto-scaling for traffic surges", "No wall-clock limits on
   execution". Headline: "Scale to zero: idle sandboxes and services suspend
   automatically and resume in under a second."
2. **The alpha blog** contradicts it: "Sandboxes for AI agents aren't part of
   the alpha". "Public services suspend when idle. Private services keep
   running." "There's no autoscaling, GPU, or persistent disk". "Every service
   gets all of your project's secrets."
3. **The agent guide** uses a third noun entirely: "compute instance" means
   "one named service, packaged from a directory". Interaction is "via the
   CLI, `supabase logs`, or the Management REST API" - no dashboard surface is
   documented. Public services get
   `https://<project-ref>.supabase.co/compute/v1/<name>`; private ones are
   "not reachable over HTTP". They are stateless - "they can be replaced at
   any time". The boot message is "compute instance <name> is starting", and
   the service must accept connections on `$PORT` within 50 seconds.

**Naming collision, reported as a bug risk.** "Compute instance" collides with
the legacy **database compute add-ons** (Nano, Small, Medium, Large, 2X, 4X,
8X, 16XL). A user reading "compute instance" in a Supabase dashboard in 2026
could be looking at either. And the marketing name "Sandboxes" describes
something that is explicitly not in the alpha.

**What this means for Stratum:** one noun per concept, and the noun in the
API is the noun in the UI. If Stratum has "machine", "origin", "component",
"set", "client link" and "snapshot", those six words must not mean different
things on different screens, and none of them may collide with a legacy term.

## 5.4 What does not work well (community complaints)

### (a) Pricing surprises - COMPLAINT FOUND

All Reddit, all `[SEARCH]`, **vote counts not visible**:

- "So much for the Spend Cap" (Aug 2024)
  (https://www.reddit.com/r/Supabase/comments/1ejaetg/so_much_for_the_spend_cap/).
  Paraphrase: the poster was billed for 2,687 compute hours and found the
  spend cap did not cover the overage they expected it to. Consensus: the
  spend cap is not a hard ceiling on compute.
- "$10 by project" (https://www.reddit.com/r/Supabase/comments/1h3uh3i/10_by_project/).
  Cost scales with the number of projects, each roughly $10/month of compute
  at the default size. Consensus: multi-project setups are where the bill
  surprises people.
- "Has anyone else been caught out by a surprise Supabase bill?"
  (https://www.reddit.com/r/Supabase/comments/1uzajr3/has_anyone_else_been_caught_out_by_a_surprise/).
- "Charging for Idle Time?"
  (https://www.reddit.com/r/Supabase/comments/1jt2qhb/charging_for_idle_time) -
  directly on-topic for idle branches.
- "Supabase cost +140% for Vibecoder"
  (https://www.reddit.com/r/Supabase/comments/1uincqh/supabase_cost_140_for_vibecoder/).
- "Misleading Pricing and Tactics"
  (https://www.reddit.com/r/Supabase/comments/1sppz9k/misleading_pricing_and_tactics/).
- "More than 2 projects"
  (https://www.reddit.com/r/Supabase/comments/1q53eyd/more_than_2_projects) -
  the free-plan project-count limit.
- "WATCH OUT: Supabase Pro Experience (2/5)"
  (https://www.reddit.com/r/boltnewbuilders/comments/1m38o40/watch_out_supabase_pro_experience_25).
- `[SEARCH]` GitHub discussion "Pricing needs to be a bit clearer"
  (https://github.com/orgs/supabase/discussions/17150).

`[DOC]` Corroboration: "Branches are not covered by the Spend Cap." and "There
is no fixed fee for a Preview branch. You only pay for the usage it incurs."

`NO COMPLAINT FOUND` for "pausing branches to avoid quota charges" as a named
user behaviour - branch pausing in Supabase is a manual admin action, not a
cost-saving workflow people describe.

### (b) Failed deploys, failed migrations, branching failures - COMPLAINT FOUND

- `[COMMUNITY]` https://github.com/supabase/supabase/issues/23211 "Loss of
  data configuration when updating branches on Supabase" (closed, labels
  branching + bug). Paraphrase: Auth config such as Site URL and the Google
  OAuth provider was **silently reset** on a branch update. The dashboard
  still displayed the correct value while API responses returned "localhost";
  the workaround was to press save again, and Google provider settings had to
  be toggled off and on after every update. Fixed on the platform side.
  **Consensus: a real class of bug where the UI and the actual config
  disagree.** This is the single most transferable complaint in this section -
  the screen said one thing and the machine did another.
- `[COMMUNITY]` https://github.com/orgs/supabase/discussions/14598 "Local
  development workflow is painfully slow". Paraphrase: applying one SQL change
  needs `supabase db reset`, which stalls at "Restarting containers..." for 21
  seconds; the poster asks "Perhaps I'm doing it all wrong, or is this everyone
  else's DX as well?" Replies are community workarounds only (psql iteration,
  Sqitch, Studio/DBeaver editing, and the `--db-url postgresql://postgres:postgres@<LAN IP>:54322/postgres`
  trick, because "localhost" triggers the slow container-restart path while a
  non-localhost URL "will consider it a remote database and only reset the
  database which is nearly instant"). A later commenter (May 2025) reports db
  reset takes "about 90 seconds". **No Supabase maintainer response in the
  thread.**
- `[SEARCH]` "Branch reset doesn't work on persistent branches?"
  (https://www.reddit.com/r/Supabase/comments/1t5w4s8/branch_reset_doesnt_work_on_persistent_branches_i/).
- `[SEARCH]` "Is There a Way to Reset a Branch Database in Supabase (Remote),
  Especially After Manual Edits?"
  (https://www.reddit.com/r/Supabase/comments/1l277n3/is_there_a_way_to_reset_a_branch_database_in/).
- `[SEARCH]` "Branch deleted without any warning"
  (https://www.reddit.com/r/Supabase/comments/1fyx6qy/branch_deleted_without_any_warning)
  - the auto-delete-on-PR-close behaviour biting someone who expected
  persistence. **This is the cost of the ephemeral-by-default model: when it
  fires on someone who did not know, it reads as data loss.**
- `[SEARCH]` "Strange behavior with branches"
  (https://www.reddit.com/r/Supabase/comments/1qrj9ld/strange_behavior_with_branches/),
  "Why branching is so bad?"
  (https://www.reddit.com/r/Supabase/comments/1lr1ecp/why_branching_is_so_bad/),
  "Branch reset doesn't work on persistent branches?" (above).

### (c) Environment vocabulary and env var editing UX - COMPLAINT FOUND

- `[COMMUNITY]` https://github.com/orgs/supabase/discussions/44505 "Dashboard
  Bug: Cannot Edit/Delete Edge Function Secrets". Paraphrase: in Dashboard >
  Project Settings > Edge Functions > Secrets the user can view secrets but
  cannot edit or delete them; "Delete attempts fail (no change after
  confirming)" and "There's no reliable way to edit/update existing values in
  the UI." Blast radius: blocked from updating SUPABASE_ANON_KEY,
  CORS_ALLOWED_ORIGINS and APP_BASE_URL, causing "401 Unauthorized / 'Invalid
  JWT'" errors, CORS preflight failures and a "resolveRole: DB query timeout"
  that left the dashboard stuck on "Pending". The ask was a non-CLI workaround.
  **Status: unresolved, 0 replies.**
- `[SEARCH]` "Environment Variables edit location missing"
  (https://www.reddit.com/r/Supabase/comments/1lllpyz/environment_variables_edit_location_missing/).
- `[SEARCH]` "How do you manage environments?"
  (https://www.reddit.com/r/Supabase/comments/1l79o7d/how_do_you_manage_environments/),
  "environments"
  (https://www.reddit.com/r/Supabase/comments/1jl0xcw/environments/),
  "Dev and prod environment options"
  (https://www.reddit.com/r/Supabase/comments/1ldvhvn/dev_and_prod_environment_options/).
- `[DOC]` The root cause is vocabulary, not the widget: **the same object is
  called a "branch", a "preview branch", a "persistent branch", a "preview
  environment" and a "branching environment" across five different doc
  pages.** "Managing Environments" (docs/guides/deployment/managing-environments)
  does not use the word ephemeral at all - it describes only Git branches mapped
  to local/staging/production projects.
- `[DOC]` And the rules are per-context, which the docs state plainly:
  "Secrets set for one branch are not automatically available in other
  branches." "Local development and production load secrets differently, so set
  them in both."
- `NO COMPLAINT FOUND` for service_role key exposure as a UI complaint - the
  docs are explicit about it and nobody posted about it.

### (d) No real local terminal, and local dev pain - COMPLAINT FOUND

- `[COMMUNITY]` https://github.com/supabase/cli/issues/1980 "Add `supabase db
  shell` command to inspect databases". **Closed as not planned by a stale bot
  after 45 days, with no maintainer decision.** This is the canonical "I want
  a real shell" complaint, and the way it was closed is part of the finding.
- `[COMMUNITY]` https://github.com/supabase/cli/issues/2724 "Starting supabase
  services with `supabase start` on clean environment is slow". Paraphrase:
  "Starting containers with `supabase start` takes around 2-3 minutes on Github
  Actions CI." Two causes: "A lot of that time comes from downloading the
  images sequentially", and excluded services still get downloaded - "I
  excluded realtime and it still downloaded it (although it did not start it)".
  Log evidence in the issue shows the Postgres image pull alone taking ~1m35s
  with registry rate-limit retries ("Retrying after 4s"). Consensus: cold
  start is dominated by sequential image pulls, and it hurts CI worst.
- `[SEARCH]` "Improve local development UX to reduce reliance on production"
  (https://github.com/supabase/cli/issues/4244).
- `[SEARCH]` "WSL - Insane memory & disk usage running local"
  (https://www.reddit.com/r/Supabase/comments/1fy6hjq/wsl_insane_memory_disk_usage_running_local),
  "Supabase local development using significant energy. Can I just use the
  necessary containers?"
  (https://www.reddit.com/r/Supabase/comments/1gwxpm6/supabase_local_development_using_significant/),
  "Is it just me or local dev on supabase is really hard and frustrating?"
  (https://www.reddit.com/r/Supabase/comments/1m1c9r8/is_it_just_me_or_local_dev_on_supabase_is_really/),
  "Supabase local dev environment"
  (https://www.reddit.com/r/Supabase/comments/1p9yxod/supabase_local_dev_environment/),
  "multiple local project"
  (https://reddit.com/r/Supabase/comments/1qrxcc9/multiple_local_project).
- `[SEARCH]` https://github.com/swyxio/swyxdotio/issues/496 "What to do when
  `supabase start` doesn't work - Bind for 0.0.0.0:54322 failed: port is
  already allocated" - direct evidence of the port collision.
- `[DOC]` "Two local projects that both request port `54321` can't run at the
  same time." And the native runtime's "Native processes share the host's
  process table and file locks", so native projects are "less isolated from
  each other than containers are".
- `NO COMPLAINT FOUND` for a request framed as "a browser terminal into a
  hosted branch". The demand for a shell exists, but nobody framed it that
  way.

### (e) Dashboard IA overload - COMPLAINT FOUND

- `[COMMUNITY]` https://github.com/orgs/supabase/discussions/33670 "Upcoming
  breaking change to Dashboard Navigation" (announced by maintainer MildTomato;
  "now been fully rolled out"). What changed: "Navigation will focus on 1
  Organization at a time"; separate sidebars for Projects and Organizations;
  the account dropdown moved to the top right, "always visible"; auto-redirect
  to the last active org; a new `/organizations` page; account settings moved
  out of org context; consolidated per-org notification banners; opt-out via
  feature previews. **Real user feedback in-thread**: keneasson reported both
  accounts "100% borked" with an empty overview and unselectable projects in
  Chrome while Firefox worked (resolved by restarting Chrome); CyntiBinti hit
  "a constant loading `Your Organisations` screen" in Chrome (same fix);
  kanertuncel asked "Hover transition on navigation could be optional";
  marcelscruz asked to "switch to a project in a different org directly in the
  projects dropdown" while keeping the current tab (e.g. Table editor) - the
  maintainer replied they have "a prototype of this."
- `[SEARCH]` "Project menu disappeared. Does anybody have the same..."
  (https://www.reddit.com/r/Supabase/comments/1tn24p9/project_menu_disappeared_does_anybody_have_the/),
  "How are the dashboards so frequently broken???"
  (https://www.reddit.com/r/Supabase/comments/1kskdos/how_are_the_dashboards_so_frequently_broken),
  "Github conflicts - Dashboard error"
  (https://www.reddit.com/r/Supabase/comments/1jvau1m/github_conflicts_dashboard_error/),
  "Why is supabase dev experience so terrible?"
  (https://www.reddit.com/r/Supabase/comments/120oh2p/why_is_supabase_dev_experience_so_terrible/).
- `[DOC]` The changelog entry for the same change:
  https://supabase.com/changelog/33670-upcoming-breaking-change-to-dashboard-navigation

### (f) Things people complained about that do not exist - reported so nobody chases them

`NO COMPLAINT FOUND` for the "SQL (new)" nav label (the label does not exist
in the product), and `NO COMPLAINT FOUND` for a complaint about the literal
"Add features" step (there is no such step). Also `NO COMPLAINT FOUND` for
any complaint about Supabase Compute state loss, about the alpha nav item, or
about the "compute instance" naming collision - Compute is new enough that
nobody has filed against it yet. **That absence is itself the argument for
getting the vocabulary right before launch.**

## 5.5 Patterns worth adopting

1. **A preview environment is an ephemeral clone, auto-deleted, hourly billed,
   and not covered by the spend cap.** The decision to keep it alive is pushed
   into the moment the change is finished, and the cost of keeping it is on
   the same screen. The warning to carry: Supabase had to document "Branches
   are not covered by the Spend Cap", so if Stratum offers a spend cap it must
   cover preview sets or it will generate the same surprise-bill complaints.
2. **The environment switcher lives in the global header, not the sidebar.**
   One dropdown, identical for every product, always in the same place; the
   sidebar lists products only. This separates "which environment am I in"
   from "where am I going" and stops every product page re-implementing
   context switching.
3. **Per-step status with named terminal states and logs one click away.**
   CREATED / RUNNING / EXITED / PAUSED / DEAD, where DEAD blocks dependents
   and PAUSED is a warning that continues. It separates "this step warned"
   from "this step failed", and makes "skipped on purpose" visible instead of
   guessed.
4. **Auto-generated credentials with a one-symbol mental model**, plus a
   ready-to-paste snippet in the user's language.
5. **The ephemeral/runtime workload is an HTTP service, not a login-able
   machine.** Supabase's Compute instances are stateless, are reached over a
   URL, and "can be replaced at any time". That is a legitimate shape for
   Stratum's component surface, but it must be a *different* concept from
   "machine", not a variation of it.
6. **Advisors as deterministic checks** - a small set of named, severity-tagged
   findings with corrective steps, not an opaque score.

## 5.6 Mapping onto Stratum concepts

| Stratum | Supabase analogue | Note |
|---|---|---|
| machine | a **Compute instance** ("one named service, packaged from a directory"), or a branch's project instance | the alpha's noun, not the marketing noun |
| origin | none - Supabase is its own origin | no provider-plugin concept |
| component | a compute instance, an Edge Function, an integration, an example project | Supabase installs by choosing a template, not by attaching a package to a host you already have |
| set | a **branch** (preview or persistent) | a branch is a full environment, and the same object is called five different things in the docs |
| client link | **none for hosted branches**; local-only `supabase start` (Studio on 54323, API on 54321, Postgres on 54322) | Supabase has no shell into a hosted branch at all |
| snapshot | **none** - a branch reset "reruns all migrations in sequential order and drops existing data on the branch" | the closest thing is a branch reset, which is a rebuild, not a capture |

Mapping note: Supabase's "set" concept is the best of the five at naming the
ephemeral/persistent distinction (preview vs persistent branch) and the worst
at keeping one name for it. Stratum's `set` needs one name, one lifecycle, one
billing story, and a "this will be destroyed" warning before the delete.

## 5.7 Backend change or pure UI

- **Preview twin of a set, auto-torn-down on merge**: **backend**. Needs a
  lifecycle (create from snapshot, teardown on merge, hourly metering, and an
  exemption or inclusion rule in the spend cap) plus a real reset defined as
  "rebuild from snapshot, discard drift". The last sentence is a **UI**
  requirement: the loss must be stated in the action, not discovered after it.
- **Environment switcher in the global header**: **pure UI**, provided client
  link and set already exist as addressable objects.
- **Per-step status and per-step log links**: **backend** for the status model
  (state, error detail, log pointer per step); the rendering is UI.
- **Advisors**: **backend** - the checks have to run somewhere and their
  findings have to be stored.
- **Auto-generated credentials**: **backend** (generation and the one-time
  reveal), **UI** for the snippet and the mental model.
- **A local terminal into a hosted branch**: **backend** and not optional.
  Supabase's `supabase db shell` was closed as not planned by a stale bot, and
  that is why people build psql-container workarounds. Stratum's `ssh-config`
  origin verb and `origin exec` are the primitive that avoids that outcome.
- **Compute-style stateless HTTP components**: **backend**, and it should be a
  separate concept from "machine" so that "component" and "machine" do not
  blur in the UI.
- **No snapshot for a hosted environment**: **backend** if Stratum wants the
  Railway checkpoint model. Supabase's absence is not a model to copy - it is
  the gap Stratum already closed with `origin_settings.snapshot` and
  `internal/apply/snapshot.go`.

---

# 6. Cross-cutting findings across all five products

These are the findings that only show up when the five are read side by side.
They are the ones to design against.

## 6.1 Three of the five now ship Stratum's exact shape: a machine you create, run, snapshot and throw away

The brief's premise was that these are all "deploy-a-service" products. That
is now out of date for three of them.

- **Railway Sandboxes** (`[DOC]`): create -> configure -> checkpoint ->
  create/fork -> verify -> destroy. A checkpoint is a **named disk snapshot
  stored server-side in the environment**. CLI verbs:
  `railway sandbox create|fork|exec|ssh|forward|destroy`. Browser-based SSH.
  `railway sandbox forward 3000` for a local port. `destroyAfterIdleMinutes`
  5 or 30; `sleepAfterIdleMinutes` preserves the disk. Max 10 public routes
  per sandbox. 1,000 / 5,000 / 10,000 checkpoints per environment by plan.
- **Vercel Sandbox** (`[DOC]`): a Firecracker microVM with its own kernel,
  filesystem and network namespace. **Session-based, not continuous**: default
  5-minute session, extendable to 45 min on Hobby and 24 h on Pro/Enterprise.
  **Persistence is the default**; `persistent: false` discards the filesystem
  and "Not restored on resume". Snapshot-on-stop, and **snapshots expire 30
  days after last use**. A stopped sandbox's public URL returns **HTTP 410**.
  64 GB NVMe. Hobby: 4 vCPU / 8 GB and 10 concurrent sandboxes; Pro: 10,000.
  Billing splits **Active CPU vs provisioned memory**. Tags, drives, lifecycle
  webhooks, and a per-project `/sandboxes` page.
- **Supabase Compute** (`[DOC]`, private alpha): "compute instance" = "one
  named service, packaged from a directory". Stateless - "they can be
  replaced at any time". Public URL
  `https://<project-ref>.supabase.co/compute/v1/<name>`. No persistent disk, no
  autoscaling, no GPU. Sandboxes for AI agents are explicitly **not** in the
  alpha.
- **Render Sandboxes** (`[DOC]`): ephemeral, suspend-on-idle, snapshot scoped
  to a sandbox group, restoring "files, installed packages, and running
  processes". "Termination permanently deletes the sandbox's local
  filesystem." No SSH, no public URLs.
- **Fly Machines** (`[DOC]`): the counter-example. The rootfs is "a blank
  slate on every startup" and persistence requires attaching a Volume.
  `fly machine clone` gives "the same config and image" with "a new empty
  volume" - a clone is **not** a snapshot. A stopped machine still costs
  $0.15/GB/30 days for the rootfs, and a Volume bills whether attached or not.

**What this means.** Stratum's "machine" is not a novel idea; it is the shape
the whole category converged on. The design question is therefore not "should
we have machines" but "which of the four lifecycle answers do we adopt":
- Railway: **named checkpoints per environment, destroy on idle**.
- Vercel: **session-based with a stated timeout, snapshot on stop, 30-day
  snapshot expiry, 410 on a dead URL**.
- Render: **suspend on idle, snapshot restores running processes**.
- Fly: **blank slate, persistence is an explicit attachment that bills
  separately**.

Stratum's existing model (`internal/apply/snapshot.go`: "Restore is
deliberately absent: creating a machine from a snapshot stays declarative
through `origin_settings.snapshot`") is closest to Railway's. The gap in all
four is the same gap: **the moment you need to restore, is the store
reachable?** See 6.5.

## 6.2 The local-terminal matrix - the single clearest table in this research

| Product | Terminal into a running machine | Where | Port forwarding |
|---|---|---|---|
| Railway | Yes - `railway sandbox ssh`, browser-based SSH | CLI + browser | Yes - `railway sandbox forward 3000` |
| Vercel | Yes - `sandbox connect`, `sandbox sh`, `sandbox exec --interactive` | **CLI only** (there is no `vc shell`; it 404s) | Yes - `--publish-port` / `sandbox domain` |
| Fly | Yes - `fly ssh console` (flyctl **is** the SSH client), `fly proxy` | CLI only; the browser terminal was removed | Yes - `fly proxy` |
| Render | **Paid only** - dashboard shell + direct SSH, per instance | Dashboard + SSH | **No** - not supported anywhere |
| Supabase | **None** for hosted branches | - | - |

**The finding that flips the brief's premise.** The brief assumed that most
of these have no real local terminal story. The truth is the opposite: the
products with a **machine or agent product** (Railway Sandboxes, Vercel
Sandbox, Fly Machines) all have a real local terminal; the products that are
pure **deploy-a-service** (Render free tier and static sites, Supabase
entirely) do not. Having a client link is a consequence of having a
first-class machine, not a separate feature.

**Three concrete, borrowable mechanics:**
1. **Railway's `ssh-config`-equivalent + a copyable forward command** is the
   cheap, honest fallback. Stratum already has the primitive: the origin verb
   `ssh-config <name>` "print a `~/.ssh/config` Host block"
   (config/origins/README.md:35).
2. **Vercel makes the exposed port set a resource you can list and revoke one
   at a time** (`sandbox config ports`). That is better than a free-text
   port field.
3. **Render's matrix is explicit in the docs, so users can find out before
   they fail.** Stratum should publish a capability matrix per origin, the way
   `config/origins/README.md` already labels snapshot as an "optional
   capability".

## 6.3 Five different models for "configure the thing you installed"

| Product | Where the app is installed | Where it is configured | The rule that bites |
|---|---|---|---|
| Railway | service deploy | Variables: service-scoped, shared, reference, sealed | **sealed** variables are write-only; four scopes is four places to look |
| Render | dashboard deploy, or `blueprint.yaml` / `render.yaml` import | dashboard, or the same file | **three apply modes** (Save+rebuild+deploy / Save+deploy / Save only) plus `sync: true/false`; a `sync: false` group does not prompt for its variables at deploy time |
| Fly | `fly launch` writes `fly.toml` | `fly.toml` `[env]` **and** `fly secrets` | "Secrets take precedence over env variables with the same name" - two stores, one winner, and it is not the obvious one |
| Vercel | deploy a project | Project Settings > Environment Variables, with **targets** (Production / Preview / Development) and **branch overrides** | the target model is the part users get wrong |
| Supabase | dashboard sections, or an example project, or a Compute instance | Dashboard > Project Settings > <product> | secrets are **per branch** and are not shared; "Local development and production load secrets differently, so set them in both" |

**The transferable idea is not the mechanism, it is the naming of the
consequence before the click.** Render names three apply modes; Supabase names
five kinds of environment; Vercel names three targets. All three force the
user to pick a *semantic*, not a value.

**Stratum's position.** The prototype's provider-key screen already commits
to the strongest version of this: "The value is never shown again and never
kept", and "A provider with no key cannot be chosen for a new machine, and the
create button says why instead of failing quietly." That is Railway's
"sealed", done better: the value is never stored at all, so there is no
"show" affordance to get wrong and no scope to mis-set. Stratum should not
adopt Render's three apply modes, Fly's two stores, or Vercel's three
targets - they exist because those products must reconcile a config file with
a dashboard. Stratum's declarative model does not.

## 6.4 "Blue/green" is not one thing, and the word hides the trade-off

| Product | What it actually ships | The constraint nobody sees on the button |
|---|---|---|
| Fly | deploy strategies: rolling, immediate, canary, bluegreen | **canary and bluegreen "can't use attached volumes"**; zero downtime needs **at least 2 Machines** plus health checks |
| Render | a rolling overlap - 2 instances during replacement, 60s SIGTERM grace, SIGKILL after | a persistent disk **"prevents zero-downtime deploys"**; real blue/green needs Cloudflare weights + SuperPlane, doubles cost, and needs backward-compatible migrations |
| Vercel | Rolling Releases - 5% traffic then 100%; Instant Rollback; Promote to Production | a Rollback is a re-point, so the two mechanisms answer different questions |
| Railway | **Instant Rollback** that restores the image *and* the variables | there is no traffic split at all - rollback is a switch, not a rollout; images are retained 24h / 72h / 120h / 360h by plan |
| Supabase | branching *is* the rollout - preview branch, merge, production | the preview branch bills hourly and is not spend-capped |

**The finding.** Four of the five let you persist state on the machine, and
every one of them then quietly drops its zero-downtime guarantee. Render says
it in a sentence; Fly says it in a constraint on a strategy name. A Stratum
user attaching a disk or a volume to a machine is making the same trade, so
**the UI must name the cost at the moment of attachment**, not in a
comparison table nobody reads.

**Naming recommendation:** Stratum should not use "blue/green" for anything.
Name the mechanism - "swap", "roll", "replace", "instant restore" - the way
Railway names its rollback as an *instant* action and Render names its
overlap a *rolling deploy*.

## 6.5 The recurring failure mode: the store that is supposed to save you is unreachable exactly when you need it

Every one of the five has this bug, in a different costume:

- **Vercel**: expired-snapshot resume hangs ~300s
  (https://github.com/vercel/sandbox/issues/546).
- **Fly**: in the LHR hardware-failure thread, volume snapshots **could not be
  listed while the machine was down** - the recovery UI depended on the same
  broken substrate as the thing it was recovering.
- **Supabase**: the dashboard **displayed the correct value** (Site URL, OAuth
  provider) while the API returned "localhost" - the screen and the machine
  disagreed, and the UI was the wrong one (issue 23211).
- **Render**: a rollback **does not restore disk state**, so the recovery path
  silently drops the thing you most wanted back.
- **Railway**: image retention windows (24h / 72h / 120h / 360h) mean the
  rollback target may simply not exist yet.

**Design rule this produces for Stratum:** a recovery affordance must be
tested against the failure it is for. Specifically: (a) the snapshot store
must be readable independently of the machine it came from; (b) a "restore"
action must state what it does *not* restore; (c) the UI must never display a
value it has not confirmed with the machine. The third is the Supabase
lesson and the cheapest to get right - Stratum's `status --live` verb
(`internal/status/report.go`) is exactly the tool that prevents it.

## 6.6 Where the five put the "install an app" / "configure an app" seam

One line each, as the brief asked:

- **Railway**: a **service deploy** creates the app; **Variables** (four
  scopes) configure it. The seam is the deploy, not a page.
- **Render**: **blueprint.yaml / render.yaml** is the source of truth, and the
  dashboard can import it (with a diff preview) or generate it (with env
  values stripped and `sync: false`). The seam is a **file that round-trips**.
- **Fly**: **`fly.toml`** is the config, **`fly secrets`** is the other store,
  and secrets win on name collision. The seam is a **file plus a precedence
  rule**.
- **Vercel**: **project settings** and **environment variables with targets**
  are the only configuration surfaces; there is no "install an app onto a host"
  concept at all. The seam is **a project, configured by target**.
- **Supabase**: **dashboard sections** (Table Editor, Database, Auth, Storage,
  Edge Functions, Realtime, Compute) are the whole model; the wizard has no
  "add features" step. The seam is **sections of one project**.

**The Stratum read.** Stratum's prototype already makes the same separation
explicitly: the Apps screen's "+ Add" is the whole install flow and "stays
separate from applying it, because declaring and applying are two different
acts and the surface says so". None of the five products has a "declared but
not applied" state that the user can see. That is a genuine differentiator and
it should not be smoothed away into a one-click apply.

## 6.7 The three decisions this research says to make, ranked

1. **Pick one lifecycle answer for "machine" and write it down**: create ->
   configure -> snapshot -> restore -> destroy, with the idle behaviour, the
   retention, and the billing named. Railway, Vercel, Render and Fly each
   answered this differently and each answer has a complaint thread attached.
2. **Publish a capability matrix per origin** (terminal? port forward?
   snapshot? persistent disk?) instead of letting the user discover the
   gaps by failing. Render documents its matrix; Stratum's `config/origins/README.md`
   already labels `snapshot` an "optional capability" - formalise that.
3. **Make the cost of persistence visible at the moment of attachment**,
   because every product that lets you attach state has a documented
   zero-downtime caveat and nobody surfaces it before the click.

---

# 7. Every URL used

Full per-product URL lists, with the evidence tier for each, are in the four
source files next to this one: `research/render.md`, `research/flyio.md`,
`research/vercel.md`, `research/supabase.md`. The Railway research was done
directly into this file (section 1), so its URLs are inlined there and
repeated in 7.1 below. The merged list below is every URL opened or cited in
this report.

## 7.1 Railway
- https://docs.railway.com/ - first-party docs root
- https://docs.railway.com/quick-start.md
- https://docs.railway.com/overview/the-basics.md
- https://docs.railway.com/platform/express-release - the Express-release dashboard
- https://docs.railway.com/platform/the-basics.md
- https://docs.railway.com/platform/sandboxes.md - Railway Sandboxes
- https://docs.railway.com/sandboxes.md - sandbox lifecycle, checkpoints, forks
- https://docs.railway.com/sandboxes/quickstart
- https://docs.railway.com/guides/sandboxes
- https://docs.railway.com/build-deploy/sandboxes.md
- https://docs.railway.com/cli/sandbox.md - railway sandbox create|fork|exec|ssh|forward|destroy
- https://docs.railway.com/cli/ssh
- https://docs.railway.com/cli.md
- https://docs.railway.com/cli/usage
- https://docs.railway.com/environments
- https://docs.railway.com/guides/environments
- https://docs.railway.com/guides/isolate-staging-production
- https://docs.railway.com/variables
- https://docs.railway.com/variables/reference - shared, reference, sealed variables
- https://docs.railway.com/guides/deployments
- https://docs.railway.com/reference/deployments - DeploymentStatus enum
- https://docs.railway.com/guides/roll-back-bad-deploy - instant Rollback
- https://docs.railway.com/deployments/deployment-actions
- https://docs.railway.com/deployments/deployment-teardown
- https://docs.railway.com/deployments/reference
- https://docs.railway.com/guides/dashboard - the project canvas
- https://docs.railway.com/guides/projects
- https://docs.railway.com/projects.md
- https://docs.railway.com/reference/projects
- https://docs.railway.com/guides/templates
- https://docs.railway.com/templates.md
- https://docs.railway.com/guides/ship-on-merge-pr-canaries
- https://docs.railway.com/pricing.md
- https://docs.railway.com/pricing/plans
- https://docs.railway.com/pricing/cost-control - usage limits
- https://docs.railway.com/pricing/understanding-your-bill
- https://docs.railway.com/guides/optimize-usage
- https://docs.railway.com/ai/cloud-agents.md
- https://docs.railway.com/ai/cloud-agents/terminal-sessions.md - Railway CA terminal
- https://docs.railway.com/ai/agent-connectors.md
- https://docs.railway.com/ai/agent-skills.md
- https://docs.railway.com/agents.md
- https://docs.railway.com/build-deploy.md
- https://docs.railway.com/data-storage.md
- https://docs.railway.com/access.md
- https://docs.railway.com/enterprise.md
- https://docs.railway.com/community.md
- https://docs.railway.com/reference/cli-api
- https://docs.railway.com/api/llms-docs.md
- https://blog.railway.com/
- https://github.com/railwayapp/cli/issues/1190
- https://github.com/railwayapp/cli/issues/462
- https://github.com/railwayapp/templates
- https://github.com/railwayapp/create-railway
- https://station.railway.com/questions/15-failed-deployments-with-no-error-log-eebf457b - failed deploy, no error log
- https://station.railway.com/questions/deployment-fail-without-any-error-messag-17e5395e
- https://station.railway.com/questions/deployment-fail-without-error-47e10bf5
- https://station.railway.com/questions/i-dont-know-why-it-says-deployment-faile-8ebaf65b
- https://station.railway.com/questions/can-t-deploy-and-logs-don-t-show-anythin-6c48dce8
- https://station.railway.com/questions/deployment-failing-on-free-plan-with-no-921ccfbf
- https://station.railway.com/questions/stale-deployment-failed-to-build-warni-712dffec
- https://station.railway.com/questions/deployment-activation-fails-after-succes-cf75ffa0
- https://station.railway.com/questions/deployment-error-from-infrastructure-iss-2dadc13b
- https://station.railway.com/questions/deployment-repeatedly-fails-healthcheck-a8e4446d
- https://station.railway.com/questions/deploy-environment-wrong-branch-fa97c40b
- https://station.railway.com/questions/railway-up-e-production-deploys-to-st-63742d28
- https://station.railway.com/questions/staging-production-confusion-8f5e5a02
- https://station.railway.com/questions/deploys-to-production-switches-the-datab-82af4ac1
- https://station.railway.com/questions/charges-400-more-than-expected-5edbdf40
- https://station.railway.com/questions/ram-allocation-exceeding-plan-and-overch-909fafa3
- https://station.railway.com/questions/hobby-plan-749964fb
- https://station.railway.com/questions/billing-ee15a3aa
- https://station.railway.com/questions/understanding-shared-and-referenced-vari-4c423f93
- https://station.railway.com/questions/variable-set-to-reference-variable-value-breaks-on-deploy-8418e77c
- https://station.railway.com/questions/ux-bug-on-editing-variables-selecting-204942c4
- https://station.railway.com/questions/dashboard-rollback-exact-image-configu-e7d7ac8c
- https://station.railway.com/questions/deployment-image-retention-reuse-and-r-a816ebd1
- https://station.railway.com/questions/no-shell-access-after-upgrading-to-pro-fc07e824
- https://station.railway.com/questions/onboarding-entirely-broken-bc829c1a
- https://station.railway.com/questions/canvas-messing-up-86e2fc21
- https://station.railway.com/questions/inconveniences-handling-of-growing-monor-0b890578
- https://station.railway.com/feedback/i-m-quite-confused-by-the-new-railway-da-7908f05f
- https://old.reddit.com/r/Backend/comments/1xyxhkq/i_got_scammed_by_railways_5_hobby_plan_5_isnt_a/ - pricing complaint
- https://costbrake.com/guides/railway-usage-limits - third-party limits explainer
- https://primingo.com/railway-deployment-failed/ - third-party
- https://docs.railway.app/cli/ssh - legacy docs host, redirect
- https://designrevision.com/blog/render-vs-railway - third-party IA comparison
- https://fly.io/learn/fly-vs-railway - third-party
- https://launchbuff.com/blog/railway-vs-render-founders-2026 - third-party
- https://enterprisedna.co/resources/blog/practitioner-render-vs-railway - third-party

## 7.2 Render
- https://render.com/docs/render-dashboard.md - dashboard nav, workspaces, search
- https://render.com/docs/infrastructure-as-code.md - blueprint import and export
- https://render.com/docs/blueprint-spec.md - blueprint defaults, sync, generateValue
- https://render.com/docs/deploys.md - deploy lifecycle, status enum
- https://render.com/docs/rollbacks.md - what rollback does and does not restore
- https://render.com/docs/health-checks.md - health check timeouts
- https://render.com/docs/ssh.md - shell and SSH availability matrix
- https://render.com/docs/logging.md - log filters and levels
- https://render.com/docs/disks.md - persistent disks and zero-downtime
- https://render.com/docs/sandboxes.md - Render Sandboxes
- https://render.com/docs/sandboxes-executing.md - sandbox exec semantics
- https://render.com/docs/maintenance-mode.md - maintenance mode
- https://render.com/docs/troubleshooting-deploys.md - troubleshooting order
- https://render.com/docs/configure-environment-variables.md - three apply modes
- https://render.com/docs/free.md - free tier lifecycle
- https://render.com/docs/cronjobs.md - cron job semantics
- https://render.com/docs/one-off-jobs.md - one-off job semantics
- https://render.com/docs/background-workers.md - background worker semantics
- https://render.com/docs/service-types.md - service type taxonomy
- https://render.com/docs/your-first-deploy.md - new service wizard
- https://render.com/docs/web-services.md - web service fields
- https://render.com/docs/community.md - forum sunset, Discord migration
- https://render.com/articles/how-render-handles-zero-downtime-deploys.md
- https://render.com/articles/render-sandboxes-vs-vercel-sandboxes.md
- https://render.com/blog/deploys-page - the Live badge
- https://render.com/blog/blue-green-deployments-on-render-with-canary-traffic-splitting
- https://render.com/blog/introducing-renders-new-cli-and-refreshed-dashboard
- https://render.com/changelog/see-your-service-s-deploys-on-a-new-page
- https://render.com/pricing - Hobby free hours, no spend cap
- https://render.com/templates - one-click templates
- https://api-docs.render.com/openapi/render-public-api-1.json - status and trigger enums
- https://feedback.render.com/features/p/ability-to-switch-to-the-old-render-ui
- https://raw.githubusercontent.com/getia-md/getia-md.github.io/main/catalog/render/IA.md - third-party IA catalogue
- https://www.reddit.com/r/webdev/comments/1l9s1u3/rendercom_dont_give_your_credit_card/ - "Free" card wording complaint
- https://www.reddit.com/r/developersIndia/comments/1ajz6bd/rendercom_automatically_charged_me_even_though_im/ - pricing thread
- https://www.reddit.com/r/render_/comments/110ltxg/shell_console_access_on_free_tier/ - Shell / Console Access on Free Tier
- https://community.render.com/t/deploy-failed-without-a-reason/6691 - failed deploy, no reason
- https://community.render.com/t/deployment-failing-without-reason-or-logs/5257
- https://community.render.com/t/build-successful-but-stuck-on-deploying-and-fails/1898
- https://community.render.com/t/build-is-successful-but-taking-too-long-to-deploy/22011
- https://community.render.com/t/web-service-deployment-is-stuck-on-build-successful/22884
- https://community.render.com/t/deploy-gets-stuck-and-never-finishes/1396
- https://community.render.com/t/i-have-this-problem-where-it-failed-the-deployment-without-an-obvious-reason-or-any-errors-during-the-deployment-using-render/19769
- https://community.render.com/t/zero-downtime-deploys/6980 - blue/green confusion
- https://community.render.com/t/automatically-rollback-on-failed-deploy/8470
- https://community.render.com/t/unable-to-rollback/38829
- https://community.render.com/t/how-to-stop-a-deploy-without-suspending-the-whole-service/17135
- https://community.render.com/t/rollback-deployment-on-metric-threshold/18937
- https://community.render.com/t/nicer-ux-for-adding-environment-variables/54
- https://community.render.com/t/slightly-wider-env-group-key-inputs/20817 - env group key field too narrow
- https://community.render.com/t/if-i-declare-a-render-yaml-blueprint-can-i-specify-env-vars-through-the-web-admin/17190 - file vs dashboard ownership
- https://community.render.com/t/secrets-in-secret-file-env-automatically-makes-environment-variables/3598
- https://community.render.com/t/what-point-are-environment-variables-created/1386
- https://community.render.com/t/how-can-i-download-my-render-yml/7460 - no export back to file
- https://community.render.com/t/make-it-more-obvious-you-have-unsaved-env-changes/15237
- https://community.render.com/t/environment-groups-in-yaml-with-sync-false-does-not-ask-for-variables-on-deployment/915
- https://community.render.com/t/pr-version-of-envvargroup-is-missing-keys-that-have-sync-false/1727
- https://community.render.com/t/environment-variable-changes-arent-picked-up-on-new-deployments/14786
- https://community.render.com/t/runtime-only-environment-variables/4569
- https://community.render.com/t/how-to-export-environment-variables/8804
- https://community.render.com/t/does-render-support-port-forwarding/13161 - no port forwarding
- https://community.render.com/t/access-to-render-with-ssh/22698
- https://community.render.com/t/ssh-connect-for-service-hosted-on-free-tier-render-instances/22550
- https://community.render.com/t/ssh-with-multiple-instances/10936
- https://community.render.com/t/disable-shell-access-to-my-service/218
- https://community.render.com/t/new-render-ui-is-ugly/22410
- https://community.render.com/t/grouping-services-in-dashboard/16767
- https://community.render.com/t/missing-projects-postgres-sql-and-billing-history-on-render-dashboard-seeking-urgent-assistance/35949
- https://community.render.com/t/dashboard-is-blank/18130
- https://community.render.com/t/hobby-plan-yet-i-was-charged-7-usd/39418 - surprise charge
- https://community.render.com/t/is-there-any-way-to-set-up-billing-limits-or-alarms/9258 - no spend cap
- https://community.render.com/t/automatic-billing-on-free-tier/38371
- https://community.render.com/t/unbilled-charges/15477
- https://community.render.com/t/confused-about-billing-on-pipeline-minutes-and-instance-hour/36641
- https://community.render.com/t/new-logs-are-worse/39459 - log UI complaints
- https://community.render.com/t/some-irritations-with-logging-in/8646
- https://community.render.com/t/view-logs-via-ssh/6231
- https://feedback.render.com/features/p/revert-log-style
- https://www.reddit.com/r/AskProgramming/comments/1ajgkaf/can_you_have_zero_downtime_deploys_while_using/ - blue/green question

## 7.3 Fly.io
- https://docs.fly.io/machines/overview.md - Machines overview
- https://docs.fly.io/machines/api/ - Machines API
- https://docs.fly.io/machines/api/machines-resource.md
- https://docs.fly.io/machines/machine-states.md - machine state list
- https://docs.fly.io/machines/guides-examples/machines-app-using-flyctl.md
- https://docs.fly.io/machines/guides-examples/machine-placement/
- https://docs.fly.io/launch/ - fly launch topology sentence
- https://docs.fly.io/launch/create.md
- https://docs.fly.io/flyctl/cmd/fly_launch
- https://docs.fly.io/flyctl/cmd/fly_machine_update - diff then confirm
- https://docs.fly.io/flyctl/cmd/fly_machine_clone.md - clone is not a snapshot
- https://docs.fly.io/flyctl/cmd/fly_machine_run
- https://docs.fly.io/flyctl/cmd/fly_machine_list
- https://docs.fly.io/flyctl/cmd/fly_machine_status.md
- https://docs.fly.io/flyctl/cmd/fly_ssh_console - flyctl is the SSH client
- https://docs.fly.io/flyctl/cmd/fly_ssh
- https://docs.fly.io/flyctl/cmd/fly_proxy
- https://docs.fly.io/flyctl/cmd/fly_console
- https://docs.fly.io/flyctl/cmd/fly_wireguard
- https://docs.fly.io/flyctl/cmd/fly_deployments_diagnose.md - Markdown failure brief
- https://docs.fly.io/flyctl/cmd/fly_setup_agent
- https://docs.fly.io/flyctl/cmd/fly_apps_errors.md
- https://docs.fly.io/reference/configuration/ - fly.toml
- https://docs.fly.io/reference/secrets/ - secrets precedence over env
- https://docs.fly.io/reference/suspend-resume.md
- https://docs.fly.io/volumes/ - Volumes vs ephemeral rootfs
- https://docs.fly.io/volumes/snapshots/
- https://docs.fly.io/volumes/volume-manage/
- https://docs.fly.io/blueprints/
- https://docs.fly.io/blueprints/rollback-guide.md
- https://docs.fly.io/model-context-protocol/setup-agent.md - hosted MCP
- https://docs.fly.io/llms.txt
- https://fly.io/agents.md - agent-facing docs
- https://fly.io/changelog/dashboard-app-launch-redesign.md - 2026 IA change
- https://fly.io/changelog/dashboard-app-settings.md
- https://fly.io/changelog.md
- https://mcp.fly.io - hosted MCP endpoint
- https://community.fly.io/t/hardware-failure-in-lhr-two-of-my-dbs-down-for-24-days-as-a-result/20029 - snapshots unlistable while the machine was down
- https://community.fly.io/t/fly-machine-snapshot-restore/8818
- https://community.fly.io/t/ephemeral-fly-machine/6965
- https://community.fly.io/t/difference-between-apps-and-machines/9390
- https://community.fly.io/t/a-new-deployment-strategy-beyond-bluegreen/28132
- https://community.fly.io/t/blue-green-deployment-always-deploy-instantly/27642
- https://community.fly.io/t/deploy-failing-with-no-logs/28064
- https://community.fly.io/t/deployments-and-releases-are-both-activities-now/26510
- https://community.fly.io/t/fly-secrets-deploy-sometimes-fails-or-doesn-t-update-after-scaling-machines/27294
- https://community.fly.io/t/automatically-delete-volume-when-machine-stops/22191
- https://community.fly.io/t/bandwidth-pricing-is-confusing/12021
- https://community.fly.io/t/clarify-data-transfer-pricing/20359
- https://community.fly.io/t/free-tier-is-dead/20651
- https://community.fly.io/t/capacity-issues-in-sydney-region/29288
- https://community.fly.io/t/app-machine-can-t-start-in-gru-no-capacity-available-in-gru/28882
- https://community.fly.io/t/deployment-error-no-capacity-available/16470
- https://community.fly.io/t/fly-ssh-console-s-not-showing-vms/7406
- https://community.fly.io/t/fly-ssh-console-c-cmd-fails/11555
- https://community.fly.io/t/fly-ssh-fails-with-error-tunnel-unavailable-timed-out/28154
- https://community.fly.io/t/fly-ssh-hangs-partway-through-output/13516
- https://community.fly.io/t/cant-find-web-cli/17092
- https://community.fly.io/t/a-new-way-to-rootfs/19196
- https://community.fly.io/t/apr-22-2025-failed-to-deploy-no-capacity-available-in-region-bom-india/24662
- https://community.fly.io/t/feature-improved-app-page/5213
- https://community.fly.io/t/how-do-i-eliminate-the-20s-downtime-when-running-flyctl-deploy-strategy-bluegreen/3053
- https://community.fly.io/t/introducing-fly-io-terminal/10464
- https://community.fly.io/t/lost-trust-in-fly-io-exteremely-unreliable-platform/28682
- https://community.fly.io/t/machines-first-impressions/5571
- https://community.fly.io/t/machine-start-error-insufficient-memory-available-to-fulfill-request-in-ams-region/29000
- https://community.fly.io/t/no-capacity-available-in-sjc/25183
- https://community.fly.io/t/rolling-update-always-causes-downtime-proxy-errors-in-log/24133
- https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553
- https://community.fly.io/t/unexpected-and-unexplained-increase-in-costs/22890
- https://community.fly.io/t/why-is-fly-secrets-list-not-showing-the-values/7192
- https://docs.fly.io/about/pricing - stop vs destroy billing
- https://docs.fly.io/blueprints/seamless-deployments - rolling is the default
- https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent.md
- https://github.com/superfly/flyctl/issues/4886
- https://www.reddit.com/r/fly_io/comments/1ga932z/flyio_lost_my_trust_what_do_you_think_about_it/

## 7.4 Vercel
- https://vercel.com/docs/sandbox - Vercel Sandbox
- https://vercel.com/docs/sandbox/concepts/snapshots - snapshot-on-stop, 30-day expiry
- https://vercel.com/docs/sandbox/concepts/persistent-sandboxes - persistence is the default
- https://vercel.com/docs/sandbox/concepts/lifecycle-webhooks
- https://vercel.com/changelog/vercel-sandbox-increases-concurrency-and-port-limits
- https://vercel.com/docs/environment-variables
- https://vercel.com/docs/environment-variables/managing-environment-variables - targets and branch overrides
- https://vercel.com/docs/environment-variables/sensitive-environment-variables - write-only values
- https://vercel.com/docs/deployments - status vocabulary
- https://vercel.com/docs/deployments/environments - Production / Preview / Development
- https://vercel.com/docs/deployments/logs - Build Logs on the deployment tile
- https://vercel.com/docs/deployments/managing-deployments
- https://vercel.com/docs/deployments/promoting-a-deployment
- https://vercel.com/docs/deployments/promote-preview-to-production
- https://vercel.com/docs/deployments/troubleshoot-a-build
- https://vercel.com/docs/instant-rollback
- https://vercel.com/docs/rolling-releases - traffic fraction rollout
- https://vercel.com/docs/cli/shell - no shell for functions
- https://vercel.com/docs/cli/promote
- https://vercel.com/docs/cli/rollback
- https://vercel.com/docs/cli/storage
- https://vercel.com/docs/project-configuration/project-settings
- https://vercel.com/docs/projects
- https://vercel.com/docs/logs/runtime
- https://vercel.com/docs/fluid-compute - Active CPU vs provisioned memory
- https://vercel.com/docs/frameworks
- https://vercel.com/docs/marketplace
- https://vercel.com/docs/git/vercel-for-github
- https://vercel.com/docs/getting-started-with-vercel
- https://vercel.com/docs/builds/configure-a-build
- https://vercel.com/docs/activity-log
- https://vercel.com/changelog/dashboard-navigation-redesign-rollout
- https://vercel.com/docs/llms.txt
- https://github.com/vercel/sandbox/issues/546 - expired-snapshot resume hangs ~300s
- https://github.com/vercel/sandbox/issues/338 - getCommand gives no info on stopped sessions
- https://github.com/vercel/sandbox/issues/363 - runCommand can execute twice
- https://github.com/vercel/sandbox/issues/518 - runCommand does not retry a 429
- https://github.com/vercel/vercel/discussions/5188 - "Can you guys add online terminal" (staff: no SSH, not planned)
- https://community.vercel.com/t/build-failing-without-clear-error/15516
- https://community.vercel.com/t/build-fails-with-error-debug-failure-immediately-after-successful-vite-build/43893
- https://community.vercel.com/t/build-succeeds-but-deployment-fails-with-enoent-export-detail-json-error-next-js-app-router/45172
- https://community.vercel.com/t/deployment-fails-with-internal-vercel-error-after-successful-next-js-build/50615
- https://community.vercel.com/t/next-js-16-deployment-fails-with-unexpected-error-despite-successful-build/42019
- https://community.vercel.com/t/environment-variable-value-does-not-update-in-dashboard/45886
- https://community.vercel.com/t/erratic-behavior-with-environment-variables-in-production-on-vercel/2698
- https://community.vercel.com/t/help-v0-team-env-variables-block-development-work/11296
- https://community.vercel.com/t/first-deployment-with-target-preview-was-recorded-as-production/50903
- https://community.vercel.com/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599
- https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885
- https://community.vercel.com/t/does-environmentpreview-strictly-prevent-production-deployments-in-vercel-cli-6910-native/1000000963
- https://community.vercel.com/t/main-branch-pushes-stop-triggering-deployments-auto-promotion-to-production-breaks-hobby-plan/49081
- https://community.vercel.com/t/hobby-team-still-paused-months-after-usage-returned-within-limits/49601
- https://community.vercel.com/t/184-84-unexpected-build-minutes-charge-turbo-default-invoice-d1daa0bb-0011/39429 - unexpected build minutes charge
- https://community.vercel.com/t/feedback-on-dashboard-layout/35367
- https://community.vercel.com/t/group-projects-in-the-console-with-a-tag-or-logical-group/45947
- https://community.vercel.com/t/how-to-organize-vercel-projects-into-folders-for-dashboard-management/36311
- https://community.vercel.com/t/poor-ux-of-environment-variable-creation-form/50124 - env var form unusable
- https://community.vercel.com/t/ux-issue-adding-environment-variables/2053 - form showed 3 vars, build saw 2
- https://community.vercel.com/t/preview-fails-with-internal-vercel-error-after-successful-build/50586
- https://community.vercel.com/t/unexpected-billing-spike-from-ai-scraper-on-vercel-development-deployment/31813
- https://community.vercel.com/t/urgent-vercel-account-security-breach-and-5-500-in-unauthorized-transactions/46813
- https://community.vercel.com/t/request-to-unpause-hobby-team-jykim0048s-projects/51823 - Hobby team paused, no appeal path
- https://www.reddit.com/r/vercel/comments/1xbjrlk/3152_in_unexpected_vercel_sandbox_charges_from_a/3152_in_unexpected_vercel_sandbox_charges_from_a/

## 7.5 Supabase
- https://supabase.com/docs/llms.txt - full docs index, 1048 lines
- https://supabase.com/docs/guides/deployment/branching - preview vs persistent branches
- https://supabase.com/docs/guides/deployment/branching/troubleshooting - step status enum
- https://supabase.com/docs/guides/deployment/branching/pricing - branches not spend-capped
- https://supabase.com/docs/guides/deployment/branching/configuration
- https://supabase.com/docs/guides/deployment/managing-environments - does not use "ephemeral"
- https://supabase.com/docs/guides/getting-started/api-keys - publishable vs secret key
- https://supabase.com/docs/guides/observability/advisors - deterministic checks
- https://supabase.com/docs/guides/observability/logs
- https://supabase.com/docs/guides/local-development/cli/getting-started - supabase start, ports
- https://supabase.com/docs/guides/local-development/docker-and-native-runtimes
- https://supabase.com/docs/guides/platform/free-project-pausing - 7-day auto pause
- https://supabase.com/docs/reference-beta/cli/branches-pause.md - pause semantics
- https://supabase.com/docs/guides/ai-tools/compute-private-alpha.md - "compute instance"
- https://supabase.com/blog/supabase-compute-private-alpha - alpha blog, sandboxes not in alpha
- https://supabase.com/blog/branching-2-0 - create branches without Git
- https://supabase.com/compute - marketing page, waitlist
- https://supabase.com/changelog/33670-upcoming-breaking-change-to-dashboard-navigation
- https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/Navigation/NavigationBar/NavigationBar.utils.tsx - nav labels
- https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/ProjectCreation/ - wizard fields and defaults
- https://raw.githubusercontent.com/supabase/supabase/master/apps/www/app/(products)/compute/_components/WorkloadsSection.tsx - marketing copy
- https://github.com/supabase/supabase/issues/23211 - branch update wiped Auth config
- https://github.com/supabase/cli/issues/1980 - supabase db shell, closed not planned
- https://github.com/supabase/cli/issues/2724 - supabase start 2-3 min on CI
- https://github.com/supabase/cli/issues/4244 - local dev UX
- https://github.com/orgs/supabase/discussions/33670 - dashboard nav breaking change
- https://github.com/orgs/supabase/discussions/14598 - local dev painfully slow
- https://github.com/orgs/supabase/discussions/44505 - cannot edit/delete Edge Function secrets
- https://github.com/orgs/supabase/discussions/37791 - support response times, 24h outage
- https://github.com/orgs/supabase/discussions/52403 - Compute private alpha
- https://github.com/orgs/supabase/discussions/17150 - pricing clarity
- https://github.com/swyxio/swyxdotio/issues/496 - port 54322 already allocated
- https://www.reddit.com/r/Supabase/comments/1ejaetg/so_much_for_the_spend_cap/
- https://www.reddit.com/r/Supabase/comments/1h3uh3i/10_by_project/
- https://www.reddit.com/r/Supabase/comments/1uzajr3/has_anyone_else_been_caught_out_by_a_surprise/
- https://www.reddit.com/r/Supabase/comments/1jt2qhb/charging_for_idle_time
- https://www.reddit.com/r/Supabase/comments/1uincqh/supabase_cost_140_for_vibecoder/
- https://www.reddit.com/r/Supabase/comments/1sppz9k/misleading_pricing_and_tactics/
- https://www.reddit.com/r/Supabase/comments/1q53eyd/more_than_2_projects
- https://www.reddit.com/r/Supabase/comments/1fyx6qy/branch_deleted_without_any_warning
- https://www.reddit.com/r/Supabase/comments/1qrj9ld/strange_behavior_with_branches/
- https://www.reddit.com/r/Supabase/comments/1lr1ecp/why_branching_is_so_bad/
- https://www.reddit.com/r/Supabase/comments/1t5w4s8/branch_reset_doesnt_work_on_persistent_branches_i/
- https://www.reddit.com/r/Supabase/comments/1l277n3/is_there_a_way_to_reset_a_branch_database_in/
- https://www.reddit.com/r/Supabase/comments/1lllpyz/environment_variables_edit_location_missing/
- https://www.reddit.com/r/Supabase/comments/1l79o7d/how_do_you_manage_environments/
- https://www.reddit.com/r/Supabase/comments/1jl0xcw/environments/
- https://www.reddit.com/r/Supabase/comments/1ldvhvn/dev_and_prod_environment_options/
- https://www.reddit.com/r/Supabase/comments/1tn24p9/project_menu_disappeared_does_anybody_have_the/
- https://www.reddit.com/r/Supabase/comments/1kskdos/how_are_the_dashboards_so_frequently_broken
- https://www.reddit.com/r/Supabase/comments/1jvau1m/github_conflicts_dashboard_error/
- https://www.reddit.com/r/Supabase/comments/120oh2p/why_is_supabase_dev_experience_so_terrible/
- https://www.reddit.com/r/Supabase/comments/1fy6hjq/wsl_insane_memory_disk_usage_running_local
- https://www.reddit.com/r/Supabase/comments/1gwxpm6/supabase_local_development_using_significant/
- https://www.reddit.com/r/Supabase/comments/1m1c9r8/is_it_just_me_or_local_dev_on_supabase_is_really/
- https://www.reddit.com/r/Supabase/comments/1p9yxod/supabase_local_dev_environment/
- https://reddit.com/r/Supabase/comments/1qrxcc9/multiple_local_project
- https://www.reddit.com/r/boltnewbuilders/comments/1m38o40/watch_out_supabase_pro_experience_25

## 7.6 Stratum repository files cited as grounding
- config/origins/README.md:26-38 - canonical origin verb table, `ssh-config <name>`
- config/schema/origin.schema.json:30 - origin verb list including `exec`, `snapshot`
- internal/status/report.go - Report envelope, StateOK/Drift/Blocked/Missing/Skipped/Failed, ClientLinkState
- internal/apply/snapshot.go - snapshot save/list, restore deliberately absent
- prototypes/web-ui/README.md - prototype vocabulary and the provider-key decision
