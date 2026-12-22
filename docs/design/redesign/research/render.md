# Render (render.com) - competitive product research for a UX redesign

Research date: 2026-12-23. No code was modified; this file is the only artifact written.

## 0. Method, evidence tiers, and one important caveat

Evidence is labelled throughout:

- [A] VERIFIED - I opened and read the page myself (render.com docs fetched directly, or the Reddit thread loaded in a real browser).
- [B] SEARCH INDEX - the page was read through the search engine's index because a direct fetch failed. Titles and URLs are exact; body text is the search engine's rendering of the page, so quotes may be paraphrased by the indexer. I did not open these pages.
- [C] NOT FOUND - I looked and did not find it. I say so rather than filling the gap.

CAVEAT ABOUT THE COMMUNITY FORUM (important, affects every [B] item):
Render's Discourse forum at community.render.com now 301-redirects to render.discourse.group. That hostname does not resolve from this environment (DNS_PROBE_POSSIBLE / "no such host" from three independent fetchers: WebFetch, the magpie web fetcher, and a real headless browser). Render's own docs at https://render.com/docs/community.md state: "Render's community discussions have moved from the community forum to Discord." and "The community forum was sunset on March 24, 2026." So the forum is archived/migrating, and I could not open forum threads directly. Every community.render.com citation below is [B].

Consequence for vote counts: I could not see vote counts on ANY community.render.com thread. Where a search summary mentioned a count, it was a view count or reply count, not a vote count. I mark forum vote counts as "not visible". Reddit vote counts I could see directly and report exactly.

Reddit note: WebFetch is 403-blocked for reddit.com (and the magpie fetcher gets a login wall on old.reddit.com), but a real headless browser loads reddit fine. All [A] reddit items below were opened in a real browser.

---

## 1. Top-level navigation of the Render dashboard

### 1.1 What the docs state verbatim [A]

Source: https://render.com/docs/render-dashboard.md

The docs do NOT publish a full ordered sidebar list. They explicitly name only three left-pane destinations, quoted verbatim:

- "Blueprints"
- "Environment Groups"
- "Billing", located under "Workspace"

Other verbatim dashboard facts from the same page:

- "The Projects page shows projects plus services that are not assigned to a project."
- "Project pages contain their services; service pages expose details, logs, and settings."
- "A workspace-switching dropdown appears at the top of the left pane."
- "Press `[` to collapse or expand that pane."
- "Workspace-wide search opens with `cmd+K` or `CTRL+K`; arrow keys select resources."
- "Breadcrumbs allow movement among services, environments, and projects."
- "The top-right "+ New" button starts service creation."
- "The account menu provides theme access and "Account settings.""

Workspace structure, verbatim:

- "A workspace contains projects and any ungrouped services."
- "Projects organize services."
- "A workspace also encompasses members, billing, included usage allowances, and optional avatars."
- "Administrators alone can change the workspace avatar."

Billing page contents, verbatim labels: plan changes, payment-method changes, current-month accrued charges, historical invoices, and included-usage tracking for "Free instance hours", outbound bandwidth, and build pipeline minutes.

Appearance: light / dark / system themes, high-contrast variants, an independent log-explorer theme.

### 1.2 What a third-party IA catalogue says [B, but sourced from a public GitHub file I fetched directly [A]]

Source: https://raw.githubusercontent.com/getia-md/getia-md.github.io/main/catalog/render/IA.md

Sidebar: "Services", "Env Groups", "Blueprints". Account utilities: "Account", "Team", "Billing", "Notifications". Creation entry point: "New +". Service detail pages use type-specific URL prefixes: "/web/", "/static/", "/pserv/", "/worker/", "/cron/", "/d/", "/redis/".

### 1.3 Reconciled nav list (this is my synthesis, clearly flagged)

- Workspace switcher (dropdown, top of left pane)
- Projects (the landing page - the docs call it "The Projects page"; there is NO documented item literally labelled "Dashboard" in the left pane)
- Services (per the third-party IA catalogue; services not in a project appear on the Projects page)
- Blueprints
- Environment Groups
- Billing (grouped under "Workspace" in the docs)
- Workspace-wide search (cmd+K / CTRL+K)
- "+ New" (top right)
- Account menu (theme, Account settings)

I could NOT find a first-party doc listing "Notifications", "Members", "Audit Logs" or "Workspace Settings" as left-pane items. The third-party catalogue lists "Notifications". Treat workspace-member/audit-log pages as unconfirmed in the nav.

## 2. Service page tabs / sections

### 2.1 Labels confirmed by first-party sources [A]

- "Deploys" - the service's deploy history page. Verbatim from the changelog: "Your service's deploy history, without a date cutoff." and "Status of in-progress deploys." and "A banner flagging when auto-deploys are disabled." Cron jobs get "Builds" and "Runs" pages instead. (https://render.com/changelog/see-your-service-s-deploys-on-a-new-page)
- "Events" - "Your service's *Events* page in the Render Dashboard can help you view issue patterns across multiple deploys." It shows "deploy failures, instance restarts, and maintenance." (https://render.com/docs/troubleshooting-deploys.md). The blog https://render.com/blog/deploys-page lists the page nav as "Deploys", "Events", "Monitoring".
- "Logs" - "View, search, and filter your service's runtime logs from its Logs page in the Render Dashboard". (https://render.com/docs/logging.md)
- "Environment" - "Select the service, then open "Environment"." (https://render.com/docs/configure-environment-variables.md)
- "Settings" - "Open the service's Settings, find Maintenance Mode, toggle it on". (https://render.com/docs/maintenance-mode.md). Also "Dashboard Settings -> Health Checks -> Edit" (health-checks.md) and a per-service "Notifications" section inside settings (notifications.md).
- "Shell" - "the Dashboard's Shell page" (https://render.com/docs/ssh.md)
- "Previews" - "Choose the service in the Dashboard and open its "Previews" page." (https://render.com/docs/service-previews.md)
- "One-Off Jobs" - tracked on the base service's "One-Off Jobs" page. (https://render.com/docs/one-off-jobs.md)
- "Runs" - cron job runs page, with a "Trigger Run" button. (https://render.com/docs/cronjobs.md)
- "Metrics" - "Application Metrics" and "Network Metrics" sections; "Metrics across a project or environment". (https://render.com/docs/service-metrics.md)

### 2.2 Tab list per a third-party IA catalogue [B]

Web service tabs: "Events", "Deploys", "Logs", "Env", "Metrics", "Shell", "Scaling", "Settings". Web service additional views: "Deploy history", "Deploy log", "Persistent disks", "PR preview environments". Database tabs: "Info", "Backups", "Metrics", "Settings".

### 2.3 The "Overview" tab - NOT FOUND as a documented label

No first-party Render source I fetched contains the string "Overview" as a service-page tab. The consistent first-party description is that the Deploys page IS the service landing page: "Deploys (default landing page for a service)" (third-party IA summary) and the Deploys page "retains deployment history regardless of age: 'The page carries your last 30 deploys regardless of age.'" (render.com/blog/deploys-page). Do not assume an Overview tab exists; the closest thing is the Deploys page + Events page pair.

Also note: Render refreshed the dashboard and deliberately made the service page context-aware - https://render.com/blog/introducing-renders-new-cli-and-refreshed-dashboard describes "Added a left-side menu acting as 'the dashboard's cabinets and drawers', with context-aware items; for a web service it surfaces Logs, Metrics, and Settings" plus "a navigation header to show 'exactly where you are', including production vs. staging, plus breadcrumbs to jump between resources" and global search. Their own line: "Nothing's been removed, just restructured to make more sense."

---

## 3. "Install/deploy an app" vs "configure an app": blueprint.yaml (IaC) vs the dashboard

Note on naming: Render's docs use the file name `render.yaml`, NOT `blueprint.yaml`. The word "Blueprint" is the product concept; the file is `render.yaml`. The dashboard's Blueprint Path field lets you point at any path.

### 3.1 The docs' own wording [A] (https://render.com/docs/infrastructure-as-code.md)

- Blueprints are "Render's infrastructure-as-code (IaC) model for defining, deploying, and managing multiple resources with a single YAML file" and a "single source of truth for configuring an interconnected set of services, databases, and environment groups."
- "Whenever you update a Blueprint, Render automatically redeploys any affected services to apply the new configuration" (this can be turned off - "Disabling automatic sync" is a documented section).
- "Blueprints help you manage your infrastructure as it grows and changes over time."

The docs do NOT say "use one instead of the other". They document three creation paths (Dashboard, CLI, MCP coding agent) and explicitly say you can still "make changes to a Blueprint-managed resource via other mechanisms (the Render Dashboard, the Render CLI, and so on)."

### 3.2 Can the dashboard IMPORT a blueprint? YES [A]

Flow, verbatim: create/push the YAML, then in the Dashboard choose *New > Blueprint*, "Click *Connect* next to the repo that contains your Blueprint," pick a name and branch, then set the path - "specify a custom file path to your Blueprint's YAML file in the *Blueprint Path* field," because "By default, Render looks for `render.yaml` at your repo's root, but you can use any file path." Then the page previews changes ("Review the list of the changes that Render will apply based on the linked Blueprint"), shows errors if the file is invalid, and deploys on *Deploy*.

### 3.3 Can the dashboard GENERATE a blueprint? YES [A]

Same page, verbatim:

- "You can generate a `render.yaml` file using any combination of your existing Render services."
- "This is useful if you want to start managing those exact resources with a Blueprint" "or if you want to replicate those resources"
- "In the Render Dashboard, select any number of your services, then click *Generate Blueprint* at the bottom of the page:"
- "This opens a page where you can download or copy the generated `render.yaml` file."
- "The page provides additional instructions for creating a Blueprint from that file."

Security behaviour of the generated file, verbatim:

- "*The generated `render.yaml` file does _not_ include environment variable values.*" "This is a security precaution." "the generated file sets `sync: false` for all environment variables"
- "If you use this `render.yaml` file to create a Blueprint with _new_ services (instead of your existing ones)" "you'll need to provide values for these environment variables."
- For an already-managed service: "Render accepts values for `sync: false` variables only when it first [adopts the blueprint]".

### 3.4 The round-trip story [A]

Round trip works in both directions and the docs spell out the seam:

- Dashboard -> artifact: "Generate Blueprint" (section "Generating a Blueprint from existing services").
- Artifact -> dashboard: "New > Blueprint" (section "Setup").
- Artifact -> new copy elsewhere: "Replicating a Blueprint" is a documented section.
- The catch, verbatim: "if any such changes conflict with Blueprint-defined configuration, the next Blueprint sync _overwrites_ them." So dashboard edits to Blueprint-managed resources are temporary - the next sync wins.
- Adoption guidance: "Make sure to include all configuration options that are currently set for the resource in the Render Dashboard."
- Hard rule: "Do not manage a resource with more than one Blueprint."
- Blueprint status enum (from the public OpenAPI spec): created, paused, in_sync, syncing, error.

### 3.5 Blueprint spec defaults [A] (https://render.com/docs/blueprint-spec.md + OpenAPI)

Top-level keys: `services`, `databases`, `envVarGroups`, `projects`, `ungrouped`, `previews.generation`, `previews.expireAfterDays`.
Service `type`: `web`, `pserv`, `worker`, `cron`, `keyvalue`, `workflow` ("`redis` is a deprecated alias for `keyvalue`").
Documented defaults: new web/private/worker/cron plan "0.5c-512mb"; Key Value "256mb"; Postgres "0.1c-256mb"; region "oregon"; `numInstances` "1"; `autoDeployTrigger` "commit"; `maxShutdownDelaySeconds` "30"; disk `sizeGB` "10"; `dockerfilePath` "./Dockerfile"; Docker uses the Dockerfile "CMD" if `dockerCommand` omitted.

Blueprint spec merge semantics worth copying: omitted fields usually "Render retains the current value"; env vars are preserved "even if you omit them"; omitted `readReplicas` preserves, an empty list destroys; `buildFilter` "fully replaces" settings and omitting it clears to empty lists; `sync: false` is prompted only at initial Blueprint creation and is ignored on later updates; no variable interpolation.

---

## 4. Operational status, failed deploys, rollbacks, health checks, maintenance, previews

### 4.1 Deploy status and trigger enums [A - from the public OpenAPI spec at https://api-docs.render.com/openapi/render-public-api-1.json]

deployStatus: created, queued, build_in_progress, update_in_progress, live, deactivated, build_failed, update_failed, canceled, pre_deploy_in_progress, pre_deploy_failed.

deploy.trigger: api, blueprint_sync, deploy_hook, deployed_by_render, manual, other, new_commit, rollback, service_resumed, service_updated.

Note `rollback` is a first-class trigger and `pre_deploy_in_progress` / `pre_deploy_failed` are separate states - the pre-deploy step is modelled as its own phase, not folded into the build.

### 4.2 Deploy progress UI [A]

- The "Deploys" page is the service landing page. Verbatim: "Your service's deploy history, without a date cutoff." / "Status of in-progress deploys." / "A banner flagging when auto-deploys are disabled." (changelog)
- "The page carries your last 30 deploys regardless of age." (blog)
- A "Live" badge: "A *Live* badge marks the deploy serving traffic right now" and crucially "If a later deploy failed or is still building, the badge stays on the deploy actually serving traffic." This separates "what is running" from "what happened" - the single best idea in Render's ops UI.
- A "Notices" panel on the Deploys page surfaces plain-language failure text, e.g. "Exited with status 1 while building your code", plus health-check-never-passed failures.
- A banner appears on both Deploys and Events when auto-deploy is off: "auto-deploy is going off." Rollback and "deploy a specific commit" both disable auto-deploy.

### 4.3 Build / deploy logs [A]

- Live logs: the "Logs" page, with filters "Time range / Live tail" (default "Last hour"), `level`, `instance`, `method`, `status_code`, `host`. Levels: debug, info, notice, warning, error, critical, alert, emergency. Columns: Level, Timestamp, Service, Instance, Message.
- Deploy logs: "you can view logs for any recent deploy or one-off job."
- HTTP request logs for web services require "a Pro workspace or higher".
- Build/deploy command logs live on the deploy itself.

### 4.4 Deploy lifecycle [A] (https://render.com/docs/deploys.md)

"With each deploy, Render proceeds through the following commands for your service:" Build -> optional pre-deploy -> start. "If any command fails or times out, the entire deploy fails." The service keeps running its latest successful version with no interruption.

- Build: 120-minute timeout, consumes pipeline minutes. Docker services cannot define a build command.
- Pre-deploy: runs "after your service's build finishes" and "_before_ that build is deployed", separately from the running service, for things like DB migrations. "Filesystem changes are not included in the deployed service, and the attached persistent disk is inaccessible." Paid web services, private services and background workers only. 30-minute timeout, consumes pipeline minutes.
- Headings also include: "Managing deploys", "Handling overlapping deploys", "Canceling a deploy", "Restarting a service", "Rolling back a deploy", "Ephemeral filesystem", "Zero-downtime deploys", "Graceful shutdown", "Setting a shutdown delay".

### 4.5 Zero-downtime sequence [A] (https://render.com/articles/how-render-handles-zero-downtime-deploys.md)

Verbatim, the deploy sequence:
1. "Build the new artifact."
2. "Run pre-deploy commands (if configured) in a separate, temporary environment."
3. "Boot the new instance alongside the active one."
4. "Gate on health checks (or port binding) before routing traffic."
5. "Switch traffic to the new instance."
6. "After 60 seconds, send SIGTERM to the old instance."
7. "If the old instance doesn't exit within the shutdown delay, send SIGKILL."

"Render does not send traffic to the new instance until it is considered ready." Without a configured health-check path, port binding is the readiness fallback. Shutdown delay default 30 seconds, extendable to 300 via `maxShutdownDelaySeconds`.

### 4.6 Health checks [A] (https://render.com/docs/health-checks.md)

- Default: TCP socket probes every few seconds; HTTP GET configurable at Settings -> Health Checks -> Edit (or `healthCheckPath` in render.yaml).
- Success: TCP accepted within 5 seconds; HTTP 2xx or 3xx within 5 seconds.
- New deploy: new instances receive traffic only after ALL of them pass simultaneously; if that does not happen within 15 minutes, Render cancels the deployment and keeps using the existing instances.
- Running service: 15 seconds of consecutive failures removes the instance from traffic rotation; 60 seconds of consecutive failures restarts it.
- "Render performs health checks as part of the deploy process" and "as part of the ongoing operation of a live service"; "repeated health check failures trigger an automatic restart."

### 4.7 Rollback - a redeploy, NOT instant [A] (https://render.com/docs/rollbacks.md)

- A rollback "creates a **new deploy**, reusing an earlier deploy's build artifact and some configuration"; the article calls it "a special kind of deploy". It is "not described as instant" - it skips rebuilding, which allows it to "complete faster than building and deploying a new service version."
- The deploy trigger enum confirms it: `rollback`.
- Eligibility: the target deploy must have status `deactivated`.
- What is NOT rolled back: instance count, autoscaling, persistent-disk state, compute plan, domains, redirects, rewrites, static-site headers, and platform behaviour that changed since the target deploy. "Rollback does not permanently restore saved configuration. The next normal deployment may reintroduce it."
- Docker rollback needs the recorded image digest to still be pullable, else the rollback fails.
- A deleted environment group referenced by the target is silently omitted.
- "What happens if a rollback fails?" -> the preceding successful deployment keeps running.
- Render API surface has a dedicated `POST /services/{serviceId}/rollback`.

### 4.8 "Deploy failed" error surfacing [A]

- Status enum has distinct `build_failed`, `update_failed`, `pre_deploy_failed` and `canceled` - a failure reason is a state, not free text.
- The "Notices" panel carries the human-readable reason.
- Webhook event vocabulary (https://render.com/docs/webhooks.md): deploy_started, deploy_ended (status is "One of `succeeded`, `failed`, or `canceled`"), build_started, build_ended, pre_deploy_started, pre_deploy_ended, image_pull_failed, server_failed, server_hardware_failure, server_restarted, pipeline_minutes_exhausted, branch_deleted, commit_ignored, cron_job_run_started/ended, disk_created/updated, autoscaling_started/ended.
- Notifications (https://render.com/docs/notifications.md) fire on: "A service build or deploy fails.", "A Docker image pull fails.", "A cron job execution fails.", "A running service becomes unhealthy.", "A service's persistent disk usage exceeds 80%...", "A Blueprint sync fails.", "Render suspends a service that repeatedly fails to start and become healthy over a 24-hour period.", "A one-off job's execution fails.", "A deploy successfully goes live.", "An unhealthy service becomes healthy.". Channels Email + Slack; failed one-off jobs are Slack only. Workspace defaults: "Notification Destination", "Default Service Notifications", "Preview Notifications", "Connect Slack"; levels "Only failure notifications." / "All notifications." / "None."; per-service "Notification Overrides".

### 4.9 Maintenance mode [A] (https://render.com/docs/maintenance-mode.md)

- "A web service in maintenance mode remains up and running, but it's unreachable from the public internet."
- "Render immediately enables maintenance mode for the service." - instant, no redeploy.
- Every request gets "a `503 Service Unavailable` status code and your specified *maintenance page*". Default Render page unless a custom `uri` is set (the custom URL must not point at the service itself; Render recommends a static site).
- "Maintenance mode is available only for paid web services." Private-network and SSH access remain available.
- Dashboard: service Settings -> Maintenance Mode toggle. Blueprint: `maintenanceMode` with `enabled: true` / `enabled: false`.

### 4.10 Troubleshooting order Render itself teaches [A] (https://render.com/docs/troubleshooting-deploys.md)

Headings: "First three steps" -> "1. Check the logs", "2. Check the metrics", "3. Check the event history". Then "Build issues", "Runtime issues", "Common error messages", "Exit codes", "HTTP error codes", "When to contact support". This is a good default: logs -> metrics -> events.

### 4.11 Previews: two different things, easily confused [A]

Service Previews (https://render.com/docs/service-previews.md):
- "test out proposed changes to a web service or static site before you deploy those changes to production."
- Each preview is "a separate, temporary instance of your service with its own `onrender.com` URL", "served over HTTP/2 with full TLS", and returns "X-Robots-Tag: noindex".
- "Service previews only replicate the service with proposed changes." Multi-service / datastore previews need Preview Environments.
- Modes: Manual or Automatic, on the service's "Previews" page -> "Pull Request Previews" -> "Edit". Manual triggers: the "render-preview" label (GitHub/GitLab) or "[render preview]" in the PR title. Automatic: every PR against the linked branch, stacked PRs included (GitHub only for stacked).
- Skip strings: "[skip preview]", "[preview skip]" (preview only) and "[skip render]", "[render skip]" (also suppress the merged service's auto-deploy).
- Image-backed previews: `POST https://api.render.com/v1/services/{serviceId}/preview`.

Preview Environments (https://render.com/docs/preview-environments.md):
- "automatically creating a fresh copy of your production environment" "with every pull request", including services, datastores and environment groups.
- Automatic: "Render creates a preview environment for every PR against your Blueprint's linked branch." Manual: PR title must contain "[render preview]".
- "automatically destroys them when the original pull request is merged or closed." Optional inactivity expiry, "The expiration time is reset with every push to the preview environment."
- Has "Placeholder environment variables", "Preview environment initialization", "Preview environment billing".

---

## 5. How Render reduces user decisions

### 5.1 Templates [A] (https://render.com/templates)
One-click templates grouped by tag: AI / agents (ai, ai-agent, llm, rag, chatbot, vector-database), voice, infrastructure (database, message-queue, object-storage, networking, cluster), observability, web frameworks (backend, full-stack, ssr, static-site, websockets), content/CMS, automation/integrations, MCP servers, Render Workflows examples. Each template links to a pre-built repo under github.com/render-examples and deploys via a Blueprint: the Langfuse template notes secrets such as SALT and ENCRYPTION_KEY are "generated and injected automatically on the first Blueprint sync." The template detail page's own copy: "one-click deploy templates for Render."

### 5.2 Blueprint spec defaults [A]
See 3.5. Everything has a documented default so a minimal manifest is valid: plan 0.5c-512mb, region oregon, 1 instance, disk 10 GB, dockerfilePath ./Dockerfile, docker CMD default.

### 5.3 The "new service" wizard [A] (https://render.com/docs/your-first-deploy.md, https://render.com/docs/web-services.md)

Flow: "+ New" (top-right) -> pick a service type -> pick the repo -> "Connect" -> fill the form -> "Deploy" (which "creates your service and kicks off your first deploy").

Fields for a web service: Branch, Root Directory, Language, Build Command, Start Command, Compute (Free is the default), Environment Variables ("available at both build time and runtime"). The docs pre-fill examples rather than requiring knowledge: Build Command "e.g. `npm install`, `pip install -r requirements.txt`, `bundle install`"; Start Command "e.g. `npm start`, `gunicorn`, `./bin/rails server`". Language is a dropdown with Dockerfile as a fallback option. An "Advanced" section holds env vars/secrets, persistent disk, and "health check path".

Static site variant: Branch, Root Directory, Build Command, Publish Directory (e.g. "build", "out", "_site"), env vars at build time only.

Service type names are plain-English, grouped by the docs as "For running code" (Web service, Static site, Private service, Background worker, Cron job, Workflow) and "For storing data" (Render Postgres, Render Key Value).

### 5.4 Sensible naming
- Services are auto-named from the repo and the docs expect you to rename ("Name" is a form field); a name collision is a hard error.
- "All of a workspace's services must have unique names - even services that belong to different project environments." (projects.md)
- Blueprint-managed names are the join key: "adding an existing `name` means Render 'attempts to apply the Blueprint's configuration'".
- Generated secrets need no naming thought: `generateValue: true` produces "a random base64-encoded, 256-bit secret".

### 5.5 A decision-reducing convention for env changes [A]
The three apply modes are the clearest example of Render naming what will happen to the running thing before you click:
- "Save, rebuild, and deploy" - a fresh build and deploy.
- "Save and deploy" - deploy the existing build with the new config.
- "Save only" - stored, but the service receives them only during a later deployment.

---

## 6. Ephemeral vs persistent

### 6.1 Default is ephemeral [A] (https://render.com/docs/disks.md)
- "By default, Render services have an *ephemeral filesystem*." "any changes you make to a service's local files are lost every time the service redeploys or restarts."
- "You can attach a *persistent disk* to a paid Render web service, private service, or background worker." It "enables you to preserve local filesystem changes across deploys and restarts."
- "Only filesystem changes under this path are preserved across deploys and restarts!" "The rest of your service's filesystem remains ephemeral."
- "A persistent disk is accessible by only a single service instance, and only at runtime" - not during build or pre-deploy, and not to one-off jobs.
- "Adding a disk to a service prevents *zero-downtime deploys*" - Render stops the old instance before starting the new one.
- Disk size can be increased but not decreased. "Pick the smallest value that currently works for your service."
- Also: "Transferring files" via SCP and Magic-Wormhole, and "Disk snapshots".

### 6.2 Background worker [A] (https://render.com/docs/background-workers.md, service-types.md)
"Continuously consumes queued work without accepting incoming requests." The error message Render shows for a service with no bound port says exactly this: "Port scan timeout reached, no open ports detected. Bind your service to at least one port. If you don't need to receive traffic on any port, create a background worker instead".

### 6.3 Cron jobs [A] (https://render.com/docs/cronjobs.md)
- "Cron jobs on Render that run periodically on a schedule you define", created in the dashboard "just like you create any other service type", from a Git repo or a "prebuilt Docker image from an external registry".
- Schedule is "defined as a cron expression", all times UTC.
- "Cron jobs can't provision or access a persistent disk." Docker images "does not retain pulled images between runs." Env var changes apply "until the cron job's next successful deploy."
- "Render guarantees that at most one run of a given cron job is active at a given time." A new run "delays the next scheduled run until the active run finishes." Manual trigger during an active run "first cancels the active run." "Render stops an active run after 12 hours."
- Billing: "a minimum monthly charge of $1 per cron job service". Dashboard: "Runs" page, "Trigger Run" button.

### 6.4 One-off jobs [A] (https://render.com/docs/one-off-jobs.md)
- "A one-off job uses the same build artifact and configuration as one of your existing Render services" and "cannot access its base service's persistent disk."
- Created via API only: `POST https://render.com/v1/services/YOUR_SERVICE_ID/jobs`. No dashboard create button documented.
- Tracked on the base service's "One-Off Jobs" page; logs also flow into the workspace log stream.
- "terminates whenever its specified startCommand exits"; "If a one-off job hasn't exited after 30 days, Render automatically terminates it."

### 6.5 Sandboxes - the ephemeral-with-snapshot model [A] (https://render.com/docs/sandboxes.md)
- "Render Sandboxes provides managed, ephemeral environments for executing untrusted code." An "isolated OS environment" for agents, interpreters, builds and tests.
- "Termination permanently deletes the sandbox's local filesystem."
- "Suspend when idle" and resume on demand; admins can "disable timeouts" so they "run indefinitely".
- Provisioned via "the Render CLI or SDK" (`render sandboxes create --timeout=300 --wait`), stopped with `render sandboxes stop sbx-abc123 --confirm` or SDK `terminate`.
- Snapshots: "Capture sandbox state to reuse a prepared filesystem or resume a process in a new sandbox." Restored sandboxes "reuse files, installed packages, and running processes in new sandboxes." Snapshots belong to a sandbox group and "can be used only by sandboxes in that group."
- Egress allowlists. Public beta: "APIs, defaults, and limits might change during the beta period."

### 6.6 Pricing of the ephemeral/persistent split [A] (https://render.com/pricing)
"You are only billed for compute when these services are actively running your workload." Suspended sandboxes incur no compute charge. Cron jobs bill per-minute from "$0.00016/minute"; Workflows at "$0.20 / active CPU hour"; Sandboxes at "$0.12 / active CPU hour" plus hourly memory.

### 6.7 Free tier lifecycle [A] (https://render.com/docs/free.md)
- "750 Free instance hours" per workspace per calendar month; spun-down services do not consume them.
- "spins down a Free web service that goes 15 minutes without receiving any inbound traffic"; spins back up on the next HTTP request, taking about one minute.
- If free instance hours are exhausted, "Render suspends all of your Free web services until the start of the next month". If bandwidth is exhausted without a payment method, same.
- "Free Render Postgres databases expire 30 days after creation"; after a 14-day grace period, Render deletes the database and data.
- "Local files lost on redeploy"; 1 GB limit; single-instance limit.

---

## 7. The local access story (SSH / shell / terminal)

### 7.1 What it actually is [A] (https://render.com/docs/ssh.md)
Render provides "an interactive command shell hosted on a Render service instance." Three access paths: the Dashboard's Shell page, the Render CLI, or standard SSH.

- Local terminal client: yes. "Your computer runs the terminal/SSH client."
- Local shell environment: no. "Commands, files, environment, and processes run on the Render instance."
- Scaled services: you can target a specific running instance via the Dashboard dropdown or its five-character instance slug.
- Terminal SSH requires an account-attached public key; the private key stays on your machine. Key families: Ed25519, ECDSA, RSA, and FIDO-backed `ed25519-sk` / `ecdsa-sk`.

### 7.2 The availability matrix (verbatim from the docs) [A]

| Service type | Dashboard shell | Direct SSH |
| --- | --- | --- |
| "Paid web service" | Yes | Yes |
| "Private service" | Yes | Yes |
| "Background worker" | Yes | Yes |
| "Cron job" | Yes, with special behavior | No |
| "Free web service" | No | No |
| "Other service types (static sites, datastores)" | No | No |

### 7.3 Limits [A]
- An ephemeral shell additionally requires "a compatible service running on a paid compute plan with at least one successful deploy". It normally inherits the base service's plan, but the CLI can request another (CLI v2.20.0+). Older CLI versions used one shared instance limited to "0.25 CPU and 256 MB RAM."
- PORT FORWARDING: the ssh.md page does not mention port forwarding at all. It does not exist as a documented feature. (See 8e for the community thread.)
- Maintenance mode keeps SSH available even while public traffic is blocked.

### 7.4 Sandboxes have no interactive terminal at all [A]
https://render.com/docs/sandboxes-executing.md documents only CLI/SDK execution:
- `render sandboxes exec sbx-abc123 -- echo hello`
- TS: `const events = await sandboxes.exec(sandboxId, 'echo hello')`; Python: `sandboxes.exec(sandbox_id, "echo hello")`.
- "Each command starts in a fresh shell." "Environment variables inherited at creation remain available, but directory and shell-variable changes do not persist between commands."
- "A nonzero command exit does not itself raise an SDK error; applications must inspect `exit_code`."
- No SSH, no VS Code / IDE extension, no browser-based access documented.

And https://render.com/articles/render-sandboxes-vs-vercel-sandboxes.md states flatly: "Sandboxes can't reach your other Render services over the private network, and they have no public URLs or SSH access." with "Render's roadmap includes private networking, more regions, SSH and public URLs, and CPU and memory bursting."

DOC INCONSISTENCY TO FLAG: render.com/docs/sandboxes.md says "Expose ports at unique public HTTPS URLs" while the comparison article says sandboxes "have no public URLs or SSH access". The comparison article is the newer, more specific statement (roadmap wording), so treat public sandbox URLs as not yet available. Do not design against public sandbox URLs.

### 7.5 Bottom line on the local story
Render does give paid users a genuine local terminal (your SSH client -> a real shell on the instance, with per-instance targeting). It does NOT give: free-tier shell, port forwarding, a browser-based IDE into a running service, or a persistent SSH session model. The two other products in this category (Render Sandboxes, Render Workflows) are CLI/SDK-first and explicitly SSH-less today.

---

## 8. Community complaints

Reminder: forum items are [B] because community.render.com 301s to render.discourse.group, which does not resolve from this environment (see section 0). Reddit items marked [A] were opened in a real browser.

### (a) Pricing surprises - COMPLAINT FOUND

A1. Reddit r/webdev - "Render.com (don't give your credit card)" [A - opened and read]
URL: https://www.reddit.com/r/webdev/comments/1l9s1u3/rendercom_dont_give_your_credit_card/
Author Medium-Repair8114, posted ~2 years ago. IMPORTANT VERIFICATION DETAIL: the post body has been removed by Reddit's filters ("Sorry, this post was removed by Reddit's filters."). The post shows 0 upvotes and 10 comments. The complaint is therefore readable only through the comment thread.
Comment thread, paraphrased in ASCII:
- armahillo (5 votes visible): asks what was actually charged, says Render will give a line-item invoice.
- ZinbaluPrime (4 votes visible): "Why did you think they're going to use that credit for?"
- waifuwave (vote count not visible): "they say its just for verification..."
- ClassicPart (vote count not visible): "User discovers the importance of actually understanding what they're doing before giving out payment information."
- Ishtiaque_51, 5 months ago (vote count not visible): "Yeah this happened with me today ."
- BoredPudding (vote count not visible): "Putting the actual price in small letters is super shady though. A user might think they won't have 'compute costs', because to a newer developer it might be unclear what that is. They could've just said 'Pay as you go' or something instead of Free. Clearly a dark pattern."
- _jetrun (edited, vote count not visible): pushes back - "This isn't shady at all. They list it right there in the price guide for their service tiers... By the way they also have free compute tiers as well: https://render.com/pricing#compute - did OP not select any of those? OP has to take some responsibility for only skimming the pricing page."
- BoredPudding replies: "Of course, there's some responsibility, but that does not mean there's no responsibility on the website. It says 'plus compute costs', then you scroll down and at 'compute' you see..."
Consensus: SPLIT, and that split is the finding. The complaint is not "we were overcharged", it is "the word Free is doing dishonest work". The pro-Render side says the pricing page and FAQ are explicit and free compute tiers exist; the anti-Render side says "plus compute costs" in small print on a card labelled "Free" is a dark pattern. Both sides agree the card wording is the problem.

A2. Reddit r/developersIndia - "Render.com automatically charged me, even though I'm using their free tier and haven't even deployed anything" [A - opened and read]
URL: https://www.reddit.com/r/developersIndia/comments/1ajz6bd/rendercom_automatically_charged_me_even_though_im/
VERIFICATION DETAIL: the post body was deleted by its author ("Sorry, this post was deleted by the person who originally posted it.") and the post is archived ("Archived post. New comments cannot be posted and votes cannot be cast."). The title is verifiable and the comment thread survives; the body is not readable. Post score not visible in the loaded page.

A3. Community thread - "Hobby plan yet I was charged 7 USD" [B]
URL: https://community.render.com/t/hobby-plan-yet-i-was-charged-7-usd/39418 (Dec 12, 2025). Per the search index: the poster is on the Hobby plan with minimal usage but was charged $7, and Render staff (John_B) replied that the Hobby plan itself is $0 but paid resources (services, Postgres, Key Value) bill separately. Vote count NOT VISIBLE.

A4. Community thread - "Is there any way to set up billing limits, or alarms?" [B]
URL: https://community.render.com/t/is-there-any-way-to-set-up-billing-limits-or-alarms/9258. A direct ask for spend caps. Vote count NOT VISIBLE. Confirmed against first-party: the current https://render.com/pricing page still states no spend limit or billing-cap policy anywhere. So this gap is still open.

A5. Other billing threads (titles only, [B], vote counts not visible):
- https://community.render.com/t/automatic-billing-on-free-tier/38371
- https://community.render.com/t/question-regarding-card-charges-and-free-hosting-on-render-com/26566
- https://community.render.com/t/confused-about-billing-on-pipeline-minutes-and-instance-hour/36641
- https://community.render.com/t/clarification-on-free-instance-hours/39631
- https://community.render.com/t/unbilled-charges/15477
- https://community.render.com/t/disk-usage-time-and-payment-price/15770
- Reddit [B, title only]: https://www.reddit.com/r/webdev/comments/1xjq73z/how_do_you_prevent_a_render_freetier_web_service/ (free-tier service sleeping; needs an external pinger)

A6. Reddit r/webdev - "Render.com users, beware: render.com permanently suspends some free-tier apps that connect to APIs, issues no guidelines for developers" [A - opened and read, title + body opening]
URL: https://www.reddit.com/r/webdev/comments/1dhp7qo/rendercom_users_beware_rendercom_permanently/
OP body opening: "I've used render.com to host a web app that connects to an API a few times a minute. It seems that..." (truncated in my capture). The complaint is that free-tier apps that make outbound API calls get permanently suspended with no published policy. This corroborates the first-party docs: https://render.com/docs/free.md has a "Service-initiated traffic threshold" section, and notifications fire when "Render suspends a service that repeatedly fails to start and become healthy over a 24-hour period."

FIRST-PARTY FACTS that make the pricing complaint concrete (https://render.com/pricing, https://render.com/docs/free.md):
- Hobby is "$0/month + compute", Pro "$25/month + compute", Scale "$499/month + compute", Enterprise "Custom pricing".
- "Compute plans are set at a per-service basis, and billing is prorated to the second."
- Cron jobs bill per-minute from "$0.00016/minute"; Workflows "$0.20 / active CPU hour"; Sandboxes "$0.12 / active CPU hour" plus hourly memory.
- 750 free instance hours per workspace per calendar month; exceeding them suspends all free web services until the next month.
- Free web service spins down after 15 minutes of no inbound traffic; free Postgres dies at 30 days + 14 day grace.
- No spend cap, no billing alert feature, no per-service cap.

### (b) Failed deploys with no clear error message - COMPLAINT FOUND

Real, and there are MANY of them. All [B] (search index), vote counts NOT VISIBLE:
- https://community.render.com/t/deploy-failed-without-a-reason/6691 - and the staff reply is literally at /6691/4 by John_B: https://community.render.com/t/deploy-failed-without-a-reason/6691/4
- https://community.render.com/t/deployment-failing-without-reason-or-logs/5257
- https://community.render.com/t/build-successful-but-stuck-on-deploying-and-fails/1898
- https://community.render.com/t/build-is-successful-but-taking-too-long-to-deploy/22011
- https://community.render.com/t/web-service-deployment-is-stuck-on-build-successful/22884
- https://community.render.com/t/deploy-gets-stuck-and-never-finishes/1396
- https://community.render.com/t/build-stuck-on-deploying-manual-auto-deploy/15686
- https://community.render.com/t/why-does-it-get-stuck-and-unable-to-continue-executing-after-build-successful/22965
- https://community.render.com/t/i-have-this-problem-where-it-failed-the-deployment-without-an-obvious-reason-or-any-errors-during-the-deployment-using-render/19769
- Reddit [B]: https://www.reddit.com/r/webdev/comments/1b7ej83/rendercom_issues_with_deployment/

Consensus: the recurring shape of these complaints is "build says successful, then the deploy hangs or fails with nothing in the log". The most-cited sub-pattern is a deploy stuck between "build successful" and "live" with no error line.

IMPORTANT COUNTER-EVIDENCE (first-party, and it changes the read): Render has since shipped a "Notices" panel on the Deploys page that states the failure in plain language (e.g. "Exited with status 1 while building your code", plus health-check-never-passed), a dedicated troubleshooting doc with a "Common error messages" section, and separate status values for build_failed / update_failed / pre_deploy_failed. So this complaint describes a historical failure mode that the platform has since partially addressed with UI. The lesson for the redesign is not "add an error page" - it is that a failure state must be a first-class, enumerated, labelled state that the UI can name.

### (c) Deploy / blue-green / rollout confusion - COMPLAINT FOUND

Community threads [B], vote counts NOT VISIBLE:
- https://community.render.com/t/zero-downtime-deploys/6980
- https://community.render.com/t/automatically-rollback-on-failed-deploy/8470
- https://community.render.com/t/how-to-stop-a-deploy-without-suspending-the-whole-service/17135
- https://community.render.com/t/stopping-a-background-worker-before-deploy/3136
- https://community.render.com/t/rollback-deployment-on-metric-threshold/18937
- https://community.render.com/t/unable-to-rollback/38829
- Reddit [B]: https://www.reddit.com/r/AskProgramming/comments/1ajgkaf/can_you_have_zero_downtime_deploys_while_using/

The STRONGEST evidence for (c) and (g) is Render's own blog, not a forum thread. https://render.com/blog/blue-green-deployments-on-render-with-canary-traffic-splitting says Render's "zero-downtime deployment model already implements the core blue/green property at the single-service level", but true blue/green needs an external traffic router: Cloudflare "routes traffic between blue and green with configurable weights", the pipeline deploys to the idle environment, "shifts 30% of traffic", verifies, then promotes or rolls back, orchestrated by SuperPlane. Limitations Render itself names: shared databases require backward-compatible migrations, running two copies doubles infrastructure cost, and smoke tests miss what real traffic reveals. Conclusion: Render has single-service blue/green (boot new, gate on health, shift traffic) and multi-service blue/green only via third-party orchestration. Treat "Render has no blue/green" as inaccurate; treat "Render has no multi-service blue/green without external tooling" as accurate.

One more concrete trap for the redesign: attaching a persistent disk "prevents zero-downtime deploys" (disks.md). Users discover this only at deploy time.

### (d) Environment variable editing UX - COMPLAINT FOUND

Community threads [B], vote counts NOT VISIBLE:
- https://community.render.com/t/nicer-ux-for-adding-environment-variables/54
- https://community.render.com/t/make-it-more-obvious-you-have-unsaved-env-changes/15237
- https://community.render.com/t/how-to-export-environment-variables/8804
- https://community.render.com/t/slightly-wider-env-group-key-inputs/20817
- https://community.render.com/t/if-i-declare-a-render-yaml-blueprint-can-i-specify-env-vars-through-the-web-admin/17190
- https://community.render.com/t/environment-groups-in-yaml-with-sync-false-does-not-ask-for-variables-on-deployment/915
- https://community.render.com/t/pr-version-of-envvargroup-is-missing-keys-that-have-sync-false/1727
- https://community.render.com/t/environment-variable-changes-arent-picked-up-on-new-deployments/14786
- https://community.render.com/t/secrets-in-secret-file-env-automatically-makes-environment-variables/3598
- https://community.render.com/t/what-point-are-environment-variables-created/1386
- https://community.render.com/t/runtime-only-environment-variables/4569
- https://community.render.com/t/how-can-i-download-my-render-yml/7460

What the threads actually complain about, in paraphrase: adding variables one at a time is tedious; there is no obvious indicator that you have unsaved env changes; there is no "export env vars" from the dashboard; secret files silently create environment variables (surprising); `sync: false` variables in a Blueprint do not prompt you for values at deploy time, so deploys fail on missing secrets; a PR/preview environment's env-var group can be missing the `sync: false` keys; env var changes do not reach running services unless you pick the right save mode.

FIRST-PARTY model that causes the confusion (https://render.com/docs/configure-environment-variables.md):
- Dashboard path: service -> "Environment" -> "Environment Variables" -> "Edit" -> "Add variable"; "Import from .env" for bulk.
- Three apply modes: "Save, rebuild, and deploy", "Save and deploy", "Save only" (the last: "stores the changes, but the service receives them only during a later deployment").
- Blueprint `envVars` patterns: `value`, `generateValue: true`, `fromDatabase`, `fromService`, `fromGroup`, `sync: false`. The doc says "For security, provide STRIPE_API_KEY in the Render Dashboard".
- Secret files: "These are plaintext files that usually contain one or more secret credentials, such as a private key."
- The docs do NOT define separate plain-text vs secret variable types, and do NOT document `sync: true`. So the sync model is only half-documented.
- Environment Groups (top-level `envVarGroups` in the Blueprint spec, a left-pane item "Environment Groups") attach shared variables to services; blueprint spec says a deleted env group referenced by a rollback target is silently omitted.

Verdict on (d): the model is genuinely confusing, and the confusing part is the SEMANTICS (three apply modes, sync true/false, groups vs per-service, secret files that become vars), not the widget. A redesign should not just make the form nicer - it should collapse to one question: "when should this change take effect?"

### (e) No real local terminal / browser access - COMPLAINT FOUND

E1. Reddit r/render_ - "Shell / Console Access on Free Tier?" [A - opened and read]
URL: https://www.reddit.com/r/render_/comments/110ltxg/shell_console_access_on_free_tier/
Author RealEnerG, ~4 years ago. OP's own words (paraphrased from the loaded page): they are moving from Heroku to Render for dev and low-activity web apps, built a Ruby/Rails test app and launched it successfully, and have a couple of models they want to test against the running service rather than locally - "however, I can't find a way to access the console with th[e service]... I've tried SSH, and I tried the Shell [tab]". So: on the free tier there is no console and no SSH, and the user cannot inspect or mutate live data.
Vote count for the post: not visible in the loaded snapshot. Comment votes: not captured.

E2. Community thread - "Does render support port forwarding?" [B]
URL: https://community.render.com/t/does-render-support-port-forwarding/13161. Per the search index, a Render staff reply says port forwarding is not supported. Vote count NOT VISIBLE. This corroborates the docs (ssh.md never mentions port forwarding).

E3. Other related community threads [B], vote counts NOT VISIBLE:
- https://community.render.com/t/access-to-render-with-ssh/22698
- https://community.render.com/t/ssh-connect-for-service-hosted-on-free-tier-render-instances/22550
- https://community.render.com/t/ssh-with-multiple-instances/10936
- https://community.render.com/t/disable-shell-access-to-my-service/218
- https://community.render.com/t/remote-connect-from-ssh-to-mongodb-private-service/23585
- https://community.render.com/t/connecting-from-webservice-to-private-service-via-ssh/12382
- https://community.render.com/t/view-logs-via-ssh/6231
- Feature request: https://feedback.render.com/features/p/ability-to-ssh-into-instances

E4. The browser-access gap is first-party, not a complaint: Render Sandboxes have "no public URLs or SSH access" and no IDE/browser attach; roadmap includes "SSH and public URLs". Render's paid services expose public HTTPS URLs (that IS the browser access story) - it is the SSH-into-a-local-machine story that is missing.

Verdict on (e): COMPLAINT FOUND and accurately characterised as (i) free tier has no shell and no SSH, (ii) no port forwarding anywhere, (iii) no browser-IDE attach for the ephemeral sandbox product. The counter-evidence is that paid web/private/worker services DO give a genuine local SSH terminal with per-instance targeting.

### (f) Dashboard IA confusion - COMPLAINT FOUND, but not as one canonical thread

I did NOT find a single high-visibility thread whose title is "Render's dashboard is confusing vs Railway/Fly". What I found is a PATTERN of IA churn and complaints, which is arguably stronger evidence:

Community threads [B], vote counts NOT VISIBLE:
- https://community.render.com/t/new-render-ui-is-ugly/22410 - per the search index, June 2024, ~14 replies, ~3.2k views (VIEW count, not votes). OP complains the redesign destroyed Render's legibility - the index quotes "typography so thin now? Everything is..." and the thread title itself is "New Render UI is ugly".
- https://community.render.com/t/grouping-services-in-dashboard/16767
- https://community.render.com/t/missing-projects-postgres-sql-and-billing-history-on-render-dashboard-seeking-urgent-assistance/35949
- https://community.render.com/t/project-missing-from-dashboard/39469
- https://community.render.com/t/dashboard-is-blank/18130
- https://community.render.com/t/unable-to-access-render-dashboard-receiving-500-error/39413
- https://community.render.com/t/solved-infinite-loading-for-all-of-our-services-in-frankfurt-region-from-nigeria/4626
- https://community.render.com/t/accessing-user-and-service-id-on-the-ui/34686
- https://community.render.com/t/new-logs-are-worse/39459
- https://community.render.com/t/dashboard-dark-theme-ui/5485
- https://community.render.com/t/some-irritations-with-logging-in/8646
- https://community.render.com/t/app-breaking-issue-during-rails-app-deployment-time/19699

Render's own public feature-request board [B] is the smoking gun for IA churn (these are Render's own requests, so their existence is proof Render felt the demand):
- https://feedback.render.com/features/p/ability-to-switch-to-the-old-render-ui - users wanted the OLD UI back after the redesign.
- https://feedback.render.com/features/p/make-the-sidebar-collapsible
- https://feedback.render.com/features/p/the-new-dashboard-ui-has-some-quirks
- https://feedback.render.com/features/p/redesign-services-page
- https://feedback.render.com/features/p/expand-all-services-in-projects-in-the-top-view
- https://feedback.render.com/features/p/revert-log-style

Reddit [B], titles only: https://www.reddit.com/r/webdev/comments/1h1v6t3/what_are_things_that_really_frustate_or_annoy_you/ and https://www.reddit.com/r/Supabase/comments/1cz79su/thoughts_on_render/

Also relevant: Render itself ran a dashboard redesign (https://render.com/blog/introducing-renders-new-cli-and-refreshed-dashboard, headings "Keep everyday tools closest", "Understand your surroundings", "Minimize steps", "Let's get cooking") and then had to add an opt-out for the old UI. Their own claim: "Nothing's been removed, just restructured to make more sense."

Verdict on (f): COMPLAINT FOUND. The confusion is about ORIENTATION (where am I, what is this resource, what state is it in) and about PROJECT vs SERVICE vs ENVIRONMENT vs WORKSPACE naming. Render's own docs describe four overlapping containers (workspace > project > environment > service) and their own changelog/blog admits a restructure. Note also the second-order effect: services can live outside projects ("The Projects page shows projects plus services that are not assigned to a project") which splits a user's mental map.

### (g) Rollback complaints and "no real blue/green" - COMPLAINT FOUND

Rollback-specific community threads [B], vote counts NOT VISIBLE:
- https://community.render.com/t/automatically-rollback-on-failed-deploy/8470 and /8470/2 - users want rollback to happen automatically when a deploy fails.
- https://community.render.com/t/unable-to-rollback/38829 - rollback refused/failed for some users.
- https://community.render.com/t/rollback-deployment-on-metric-threshold/18937 - users want rollback driven by a metric, not a human.
- https://community.render.com/t/free-plan-webservice-backup/37556 - related to disk/backup expectations.

First-party facts that explain the complaints (https://render.com/docs/rollbacks.md):
- Rollback is a NEW DEPLOY, not instant. It reuses the build artifact and "some configuration" and skips rebuilding.
- It does NOT restore: instance count, autoscaling, persistent-disk state, compute plan, domains, redirects, rewrites, static-site headers, or saved configuration (which the next normal deploy reintroduces).
- The target must have status `deactivated`; Docker rollback needs the image digest to still be pullable; a deleted env group is silently omitted.
- Failure of a rollback leaves the previous good deploy running (that part is good).

"Render doesn't have real blue/green": partially true and Render says so itself. Single-service blue/green is native (boot new -> health gate -> switch traffic -> SIGTERM old after 60s). Multi-service / traffic-splitting blue/green requires Cloudflare plus an orchestrator such as SuperPlane (https://render.com/blog/blue-green-deployments-on-render-with-canary-traffic-splitting). Adding a persistent disk removes zero-downtime guarantees entirely.

---

## 9. Interaction patterns worth adopting (mapped to machine / origin / component / set / client link / snapshot)

PATTERN 1 - Declare and generate in both directions, with a documented seam.
What: Render's config artifact is a single YAML (render.yaml) that is BOTH importable (New > Blueprint -> Connect -> Blueprint Path -> review changes -> Deploy) AND generatable from live resources (select services -> "Generate Blueprint" -> download or copy). The docs say the generated file omits env var VALUES and marks them `sync: false`, and that dashboard edits to Blueprint-managed resources are overwritten by the next sync.
Why it works: the artifact is reviewable and git-able, the dashboard is the fast path, and the seam is documented rather than hidden - you always know which side wins. The "Generate" direction is the underrated half: it lets a user adopt IaC without hand-writing YAML.
Mapping: our "component" (app/agent/tool installed onto a machine) is the unit a manifest would declare; our "origin" (provider plugin that creates machines) is the resource the manifest declares; our "set" (named group/preset of machines) maps to Render's project + environment + envVarGroup combination. Ship a set-manifest with a "generate manifest from current fleet" button, a "sync" operation, and an explicit winner rule.
Backend change: YES. Needs a manifest schema, an exporter, a diff/preview step, and an apply operation.

PATTERN 2 - A closed status enum plus a "Live" badge that means "what is serving traffic right now", plus a Notices panel.
What: deploys have a small closed enum (created, queued, build_in_progress, pre_deploy_in_progress, update_in_progress, live, deactivated, build_failed, update_failed, canceled). The Deploys page is the landing page, shows "your last 30 deploys regardless of age", marks the serving deploy with a "Live" badge, and - the key move - "If a later deploy failed or is still building, the badge stays on the deploy actually serving traffic." A separate Notices panel states the failure in a sentence ("Exited with status 1 while building your code").
Why it works: it decouples "current reality" from "latest attempt". The status enum makes failure a state you can name and filter, not free text. Notices keeps the reason visible without making the user read raw logs.
Mapping: a "machine" needs an explicit lifecycle enum (provisioning, ready, busy, degraded, terminated, failed) and a separate "last known good" marker. A "snapshot" needs its own state machine (capturing, ready, restoring, failed) with its own enum. "Origin" provisioning should have distinct phase states (creating, installing component, starting, ready) so a slow install is not a failure.
Backend change: PARTLY. The status enums and a per-resource event stream must exist server-side; the badge, the notices panel and the "last known good" marker are pure UI.

PATTERN 3 - Ephemeral by default; persistence is an explicit attachment that changes the deployment guarantees.
What: "By default, Render services have an ephemeral filesystem." A persistent disk is attached at a mount path, is available only at runtime (not during build or pre-deploy, not to one-off jobs), and - critically - "Adding a disk to a service prevents zero-downtime deploys." Sandboxes are explicitly ephemeral ("Termination permanently deletes the sandbox's local filesystem") with snapshots as the opt-in to keep state.
Why it works: the cheap default is disposable, and the moment you add persistence you have also changed the availability contract - Render says so in the docs instead of letting users discover it during an incident.
Mapping: our "component" install is ephemeral on a "machine" by default; a "snapshot" is the explicit persistence and belongs at the "set" level (a snapshot of a set, not of a component). The UI must state, at attach time, that adding a snapshot changes the set's rollout guarantee.
Backend change: YES. The runtime must mount/attach, must enforce "not available during provisioning/build", and must change the rollout path when a snapshot is attached.

PATTERN 4 - Local access as a first-class, explicitly matrixed capability, with a non-interactive exec path.
What: Render publishes a matrix of exactly which service types get the Dashboard shell and which get direct SSH (paid web/private/worker = yes/yes; cron = dashboard only; free web = no/no; static sites and datastores = no/no). Terminal SSH requires an account-attached public key. For the ephemeral sandbox product there is no SSH at all, only `render sandboxes exec <id> -- cmd` with the explicit rule "Each command starts in a fresh shell" and "A nonzero command exit does not itself raise an SDK error; applications must inspect exit_code".
Why it works: the matrix removes the "why can't I SSH into my service?" question, and the exec path gives a scriptable way in even where interactive terminal is not offered.
Mapping: our "client link" (terminal/browser on your laptop) should be a first-class object with an explicit capability matrix by origin and component type: interactive terminal, one-shot exec, browser attach, or none. Mirror the exec contract (fresh shell per invocation, caller inspects exit code, no shell state persists).
Backend change: YES for the exec endpoint and key management; UI-only for rendering the capability matrix.
Caveat to carry over: do NOT promise local port forwarding. Render does not have it, and users ask for it anyway.

PATTERN 5 - Reduce decisions at creation time with typed options and pre-filled defaults, and keep the defaults visible in the artifact.
What: "+ New" -> service type -> repo -> "Connect" -> a form with Branch, Root Directory, Language, Build Command, Start Command, Compute, Environment Variables, where the docs pre-fill real examples (npm install / npm start / gunicorn) and Free is the default plan; plus one-click templates that ship a whole working render.yaml with generated secrets ("generated and injected automatically on the first Blueprint sync"); plus a documented default for every blueprint field (plan 0.5c-512mb, region oregon, numInstances 1, disk 10 GB).
Why it works: the user confirms a small sensible default set instead of authoring config, and the same defaults are published so nothing is hidden - the artifact and the wizard never disagree.
Mapping: an "origin" should expose a "recommended install" preset per provider, a "component" should expose a "recommended component" per origin, and a "set" should have a default topology so creating a set is one click, not a form. Same rule: the preset must be expressed identically in the UI and in whatever manifest we emit.
Backend change: PARTLY. The default plans/regions/versions are backend config; the wizard, the pre-filled form and the preset picker are UI.

BONUS PATTERN (short) - an explicit "I am taking this offline" switch.
Maintenance mode is instant, returns 503 with a custom or default page, keeps private-network and SSH access alive, and is available only on paid web services. Mapped to our model: a "pause/drain" toggle on a set that is instant, visibly changes the status, and does not destroy anything. Mostly UI plus a small backend flag. This is a genuinely good pattern because it separates "offline on purpose" from "broken".

---

## 10. Every URL actually used

### Render documentation (fetched directly, [A])
https://render.com/docs/llms.txt - doc index
https://render.com/docs/render-dashboard.md - dashboard / left pane
https://render.com/docs/service-types.md - service types
https://render.com/docs/infrastructure-as-code.md - Blueprints, generate + import, round trip
https://render.com/docs/blueprint-spec.md - render.yaml spec and defaults
https://render.com/docs/deploys.md - deploy lifecycle, steps, statuses
https://render.com/docs/rollbacks.md - rollback semantics
https://render.com/docs/ssh.md - SSH / shell matrix and limits
https://render.com/docs/configure-environment-variables.md - env vars, save modes, secret files
https://render.com/docs/projects.md - projects and environments
https://render.com/docs/logging.md - Logs page, filters
https://render.com/docs/maintenance-mode.md - maintenance mode
https://render.com/docs/service-metrics.md - metrics sections and retention
https://render.com/docs/your-first-deploy.md - new-service wizard
https://render.com/docs/web-services.md - web service creation flow
https://render.com/docs/health-checks.md - health checks and failure windows
https://render.com/docs/disks.md - persistent disks, ephemeral filesystem
https://render.com/docs/one-off-jobs.md - one-off jobs
https://render.com/docs/cronjobs.md - cron jobs
https://render.com/docs/service-previews.md - Service Previews
https://render.com/docs/preview-environments.md - Preview Environments
https://render.com/docs/sandboxes.md - Sandboxes and snapshots
https://render.com/docs/sandboxes-executing.md - sandbox exec contract
https://render.com/docs/free.md - free tier limits and lifecycle
https://render.com/docs/notifications.md - notification events and settings
https://render.com/docs/webhooks.md - event vocabulary
https://render.com/docs/troubleshooting-deploys.md - troubleshooting order
https://render.com/docs/community.md - forum sunset 2026-03-24, moved to Discord
https://render.com/api/agent/docs-search?query=preview%20deploy%20service%20preview - docs search
https://render.com/api/agent/docs-search?query=environment%20groups%20shared%20variables - docs search
https://render.com/api/agent/docs-search?query=service%20metrics%20cpu%20memory%20monitoring - docs search
https://api-docs.render.com/openapi/render-public-api-1.json - public OpenAPI spec (deploy + blueprint enums)
https://render.com/pricing - plans and billing
https://render.com/templates - template catalogue

### Render first-party blog / changelog / articles
https://render.com/changelog/see-your-service-s-deploys-on-a-new-page - Deploys page contents
https://render.com/blog/deploys-page - Deploys page, Live badge, Notices, Events, Monitoring
https://render.com/blog/introducing-renders-new-cli-and-refreshed-dashboard - dashboard restructure
https://render.com/articles/how-render-handles-deploy-failures.md - deploy failure handling
https://render.com/articles/how-render-handles-zero-downtime-deploys.md - zero-downtime sequence
https://render.com/blog/blue-green-deployments-on-render-with-canary-traffic-splitting - blue/green and canary limits
https://render.com/articles/render-sandboxes-vs-vercel-sandboxes.md - sandbox SSH / public URL limits

### Third-party
https://raw.githubusercontent.com/getia-md/getia-md.github.io/main/catalog/render/IA.md - Render IA catalogue (nav + tabs)

### Reddit - opened and read in a real browser, [A]
https://www.reddit.com/r/webdev/comments/1l9s1u3/rendercom_dont_give_your_credit_card/ - pricing card "Free" wording
https://www.reddit.com/r/render_/comments/110ltxg/shell_console_access_on_free_tier/ - no shell on free tier
https://www.reddit.com/r/developersIndia/comments/1ajz6bd/rendercom_automatically_charged_me_even_though_im/ - auto-charge complaint (body deleted)
https://www.reddit.com/r/webdev/comments/1dhp7qo/rendercom_users_beware_rendercom_permanently/ - free-tier suspension of API-connected apps

### Reddit - titles/snippets only via search, [B]
https://www.reddit.com/r/webdev/comments/1xjq73z/how_do_you_prevent_a_render_freetier_web_service/
https://www.reddit.com/r/webdev/comments/1b7ej83/rendercom_issues_with_deployment/
https://www.reddit.com/r/AskProgramming/comments/1ajgkaf/can_you_have_zero_downtime_deploys_while_using/
https://www.reddit.com/r/webdev/comments/1h1v6t3/what_are_things_that_really_frustate_or_annoy_you/
https://www.reddit.com/r/Supabase/comments/1cz79su/thoughts_on_render/

### Render community forum - unreachable directly (301 to render.discourse.group, DNS fails), read via search index, [B]
https://community.render.com/t/hobby-plan-yet-i-was-charged-7-usd/39418
https://community.render.com/t/is-there-any-way-to-set-up-billing-limits-or-alarms/9258
https://community.render.com/t/automatic-billing-on-free-tier/38371
https://community.render.com/t/question-regarding-card-charges-and-free-hosting-on-render-com/26566
https://community.render.com/t/confused-about-billing-on-pipeline-minutes-and-instance-hour/36641
https://community.render.com/t/clarification-on-free-instance-hours/39631
https://community.render.com/t/unbilled-charges/15477
https://community.render.com/t/disk-usage-time-and-payment-price/15770
https://community.render.com/t/deploy-failed-without-a-reason/6691
https://community.render.com/t/deploy-failed-without-a-reason/6691/4
https://community.render.com/t/deployment-failing-without-reason-or-logs/5257
https://community.render.com/t/build-successful-but-stuck-on-deploying-and-fails/1898
https://community.render.com/t/build-is-successful-but-taking-too-long-to-deploy/22011
https://community.render.com/t/web-service-deployment-is-stuck-on-build-successful/22884
https://community.render.com/t/deploy-gets-stuck-and-never-finishes/1396
https://community.render.com/t/build-stuck-on-deploying-manual-auto-deploy/15686
https://community.render.com/t/why-does-it-get-stuck-and-unable-to-continue-executing-after-build-successful/22965
https://community.render.com/t/i-have-this-problem-where-it-failed-the-deployment-without-an-obvious-reason-or-any-errors-during-the-deployment-using-render/19769
https://community.render.com/t/zero-downtime-deploys/6980
https://community.render.com/t/automatically-rollback-on-failed-deploy/8470
https://community.render.com/t/automatically-rollback-on-failed-deploy/8470/2
https://community.render.com/t/how-to-stop-a-deploy-without-suspending-the-whole-service/17135
https://community.render.com/t/stopping-a-background-worker-before-deploy/3136
https://community.render.com/t/rollback-deployment-on-metric-threshold/18937
https://community.render.com/t/unable-to-rollback/38829
https://community.render.com/t/free-plan-webservice-backup/37556
https://community.render.com/t/new-render-ui-is-ugly/22410
https://community.render.com/t/grouping-services-in-dashboard/16767
https://community.render.com/t/missing-projects-postgres-sql-and-billing-history-on-render-dashboard-seeking-urgent-assistance/35949
https://community.render.com/t/project-missing-from-dashboard/39469
https://community.render.com/t/dashboard-is-blank/18130
https://community.render.com/t/unable-to-access-render-dashboard-receiving-500-error/39413
https://community.render.com/t/solved-infinite-loading-for-all-of-our-services-in-frankfurt-region-from-nigeria/4626
https://community.render.com/t/accessing-user-and-service-id-on-the-ui/34686
https://community.render.com/t/new-logs-are-worse/39459
https://community.render.com/t/dashboard-dark-theme-ui/5485
https://community.render.com/t/some-irritations-with-logging-in/8646
https://community.render.com/t/app-breaking-issue-during-rails-app-deployment-time/19699
https://community.render.com/t/nicer-ux-for-adding-environment-variables/54
https://community.render.com/t/make-it-more-obvious-you-have-unsaved-env-changes/15237
https://community.render.com/t/how-to-export-environment-variables/8804
https://community.render.com/t/slightly-wider-env-group-key-inputs/20817
https://community.render.com/t/if-i-declare-a-render-yaml-blueprint-can-i-specify-env-vars-through-the-web-admin/17190
https://community.render.com/t/environment-groups-in-yaml-with-sync-false-does-not-ask-for-variables-on-deployment/915
https://community.render.com/t/pr-version-of-envvargroup-is-missing-keys-that-have-sync-false/1727
https://community.render.com/t/environment-variable-changes-arent-picked-up-on-new-deployments/14786
https://community.render.com/t/secrets-in-secret-file-env-automatically-makes-environment-variables/3598
https://community.render.com/t/what-point-are-environment-variables-created/1386
https://community.render.com/t/runtime-only-environment-variables/4569
https://community.render.com/t/how-can-i-download-my-render-yml/7460
https://community.render.com/t/does-render-support-port-forwarding/13161
https://community.render.com/t/access-to-render-with-ssh/22698
https://community.render.com/t/ssh-connect-for-service-hosted-on-free-tier-render-instances/22550
https://community.render.com/t/ssh-with-multiple-instances/10936
https://community.render.com/t/disable-shell-access-to-my-service/218
https://community.render.com/t/remote-connect-from-ssh-to-mongodb-private-service/23585
https://community.render.com/t/connecting-from-webservice-to-private-service-via-ssh/12382
https://community.render.com/t/view-logs-via-ssh/6231

### Render public feature-request board (titles via search, [B])
https://feedback.render.com/features/p/credit-card-required-for-free-plan
https://feedback.render.com/features/p/ability-to-ssh-into-instances
https://feedback.render.com/features/p/ability-to-switch-to-the-old-render-ui
https://feedback.render.com/features/p/make-the-sidebar-collapsible
https://feedback.render.com/features/p/the-new-dashboard-ui-has-some-quirks
https://feedback.render.com/features/p/redesign-services-page
https://feedback.render.com/features/p/expand-all-services-in-projects-in-the-top-view
https://feedback.render.com/features/p/revert-log-style

### Things I looked for and did NOT find
- A first-party doc page enumerating the service-page tabs in one list (the tab labels above are assembled from many pages).
- A first-party doc naming an "Overview" service-page tab (the Deploys page is the documented landing page).
- A first-party doc listing left-pane items "Notifications", "Members", "Audit Logs" or "Workspace Settings".
- A forum/reddit complaint titled specifically "Render's dashboard is confusing compared to Railway/Fly" with a visible vote count.
- Any Render documentation of local port forwarding (none exists).
- Any Render documentation of a browser/IDE attach into a running service or sandbox.
- A community.render.com thread reached with a visible vote count (the whole forum is unreachable from this environment).
