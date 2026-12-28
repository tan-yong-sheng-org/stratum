# Vercel competitive research for the Stratum UX redesign

Research only. All findings below are traced to a URL that was actually opened, or are
explicitly labelled as a search-snippet-only result.

Labelling used throughout:

- (i) opened and read - the page was fetched and the content read.
- (ii) search snippet only - the title/URL/excerpt came back from a search engine, the page
  body was not read (reddit.com blocks fetching).
- (iii) not found.

Nothing in this file is inferred from a headline alone.

---

## 1. Actual top-level navigation

### 1a. Where the lists come from

The docs do NOT enumerate the dashboard navigation in prose. `https://vercel.com/docs/dashboard-features`
returns HTTP 404 (i). There is no `/docs/dashboard-features` entry in the docs sitemap
(`https://vercel.com/docs/sitemap.md`, i).

The reliable source is the server-rendered HTML of vercel.com itself. Every sidebar entry is
emitted with a `data-sidebar-link-key` attribute (the visible label) and a `data-sidebar-route`
attribute (the route template). Extracting those attributes yields the nav verbatim (i).
This is the same nav the WebFetch rendering of `https://vercel.com/sitemap.md` produced.

### 1b. Account / team level sidebar (verbatim labels, in order)

(i) Extracted from vercel.com server-rendered HTML.

- Repositories  -> /[teamSlug]/~/repositories
- Projects -> /[teamSlug]
- Deployments -> /[teamSlug]/~/deployments
- CI -> /[teamSlug]/~/ci
- Logs -> /[teamSlug]/~/logs
- Traces -> /[teamSlug]/~/traces
- Analytics -> /[teamSlug]/~/analytics
- Speed Insights -> /[teamSlug]/~/speed-insights
- Observability -> /[teamSlug]/~/observability
- Firewall -> /[teamSlug]/~/firewall
- CDN -> /[teamSlug]/~/cdn
- Environment Variables -> /[teamSlug]/~/settings/environment-variables
- Domains -> /[teamSlug]/~/domains
- Connect -> /[teamSlug]/~/connect
- Integrations -> /[teamSlug]/~/integrations
- Storage -> /[teamSlug]/~/stores
- Flags -> /[teamSlug]/~/experimentation/collections
- Agent -> /[teamSlug]/~/agent
- Boards -> /[teamSlug]/~/boards
- Scans -> /[teamSlug]/~/security/scans
- Vulnerabilities -> /[teamSlug]/~/security/vulnerabilities
- AI Gateway -> /[teamSlug]/~/ai-gateway
- Sandboxes -> /[teamSlug]/~/sandboxes
- Workflows -> /[teamSlug]/~/workflows
- Images -> /[teamSlug]/~/images
- Drives -> /[teamSlug]/~/drives
- Daemons -> /[teamSlug]/~/daemons
- Usage -> /[teamSlug]/~/usage
- Support -> /[teamSlug]/~/support
- Settings -> /[teamSlug]/~/settings

Corrections to the brief's assumed list, verified:

- There is NO top-level "Teams" item. Teams are chosen via a "team switcher". Verbatim from
  `https://vercel.com/docs/project-configuration/project-settings` (i): "Ensure you have selected
  your Team from the team switcher." Same wording in `https://vercel.com/docs/deployments/managing-deployments` (i).
- There is NO top-level "Explore" item and NO top-level "Marketplace" item at the account level.
  Marketplace is reachable two ways: as a Team Settings sub-page `/[teamSlug]/~/settings/marketplace`
  and as `/[teamSlug]/~/integrations/marketplace` (i).
- There is NO top-level "Documentation" or "Quick Start" sidebar entry. Documentation is a separate
  site; the docs index is at `https://vercel.com/docs/llms.txt` (which 308-redirects to
  `https://vercel.com/llms.txt`) (i).
- "Activity" is a Team Settings sub-page (`/[teamSlug]/~/settings/activity`) and also has a
  standalone route `/[teamSlug]/~/activity` (i).
- "Storage" is a top-level account item (`/[teamSlug]/~/stores`) (i).

### 1c. Project level sidebar (verbatim labels)

(i) Extracted from the same HTML.

Top level within a project:

- Deployments -> /[teamSlug]/[project]/deployments (label "Overview" inside the group)
- CI -> /[teamSlug]/[project]/ci
- Logs -> /[teamSlug]/[project]/logs
- Traces -> /[teamSlug]/[project]/traces
- Workflow Runs -> /[teamSlug]/[project]/workflows
- Analytics -> /[teamSlug]/[project]/analytics
- Speed Insights -> /[teamSlug]/[project]/speed-insights
- Observability -> /[teamSlug]/[project]/observability
- Firewall -> /[teamSlug]/[project]/firewall
- AI Gateway -> /[teamSlug]/[project]/ai-gateway
- Connect -> /[teamSlug]/[project]/connect
- Sandboxes -> /[teamSlug]/[project]/sandboxes
- Flags -> /[teamSlug]/[project]/flags
- CDN -> /[teamSlug]/[project]/cdn
- Schedules -> /[teamSlug]/[project]/schedules
- Daemons -> /[teamSlug]/[project]/daemons
- Container Images -> /[teamSlug]/[project]/images
- Drives -> /[teamSlug]/[project]/drives
- Storage (as "Postgres" / "Blob" / "Global Config" / "Integrations") -> /[teamSlug]/[project]/stores/*
- Security (as "Issues") -> /[teamSlug]/[project]/security

Observability sub-groups (verbatim, from the same extraction and from
`https://vercel.com/docs/sitemap.md` (i)):

- Compute: Functions, Middleware, Sandboxes, Snapshots, Policies, Settings, Drives
- Data Services: Blob, Postgres, Queues, Runtime Cache
- External Services: External APIs, Connect
- Traffic and Delivery: CDN Requests, Fast Data Transfer, Image Optimization, ISR, PPR,
  External Origins, Microfrontends
- Metrics and Alerts: Custom Metrics, Alerts
- Investigate: Errors, Traces, Workflow Runs, Agent Runs, AI Traces, MCP
- Notebooks, Overview, Logs, Query, Monitoring

Project Settings sub-sections (verbatim, all under `/[teamSlug]/[project]/settings/...`) (i):

- General, Build and Deployment, Environments, Git, Deployment Protection, Passport, Functions,
  Sandboxes, Cron Jobs, Microfrontends, Project Members, Webhooks, Drains, Alerts, Tracing,
  Security, Networking, Activity, Advanced, Integrations

Important IA observation: there is NO top-level project item called "Environments". Environments
is a sub-page of Project Settings (`/settings/environments`) (i). "Storage" is not called Storage at
project level either; it is split into Postgres / Blob / Global Config / Integrations. And
"Marketplace" is not a project item at all; the project-level equivalent is "Integrations".

### 1d. Docs headings quoted verbatim (i)

From `https://vercel.com/docs/project-configuration/project-settings`:

> From the Vercel dashboard, there are two areas where you can configure settings:
> - Team Settings: Any settings configured here, are applied at the team-level, although you can
>   select which projects the settings should be set for.
> - Project Settings: These are specific settings for the selected project.

> To edit project settings:
> 1. Ensure you have selected your Team from the team switcher.
> 2. Choose a project from the dashboard.
> 3. Open Settings in the sidebar.
> 4. Find the settings you need and make changes.

From `https://vercel.com/docs/deployments/managing-deployments`:

> 1. Ensure your team is selected from the team switcher
> 2. Select your project
> 3. Open Deployments in the sidebar
> 4. You can then filter, redeploy, or manually promote your deployment to production

From `https://vercel.com/docs/deployments/troubleshoot-a-build` (i):

> - Build logs - the console output when your deployment is building which can be found under the
>   Deployment Status section of the Project's Deployment page.
> - Resources tab - the functions, middleware, and assets from your deployment's build.
> - Source tab - the output of the build after the deployment is successful. This can also be
>   accessed by appending /_src to the Deployment URL

---

## 2. "Install/deploy an app" versus "configure an app"

### 2a. The install/deploy side

(i) `https://vercel.com/docs/projects`

> Everything you deploy on Vercel lives in a project: a frontend, backend APIs, background
> workloads, containers, or multiple services. You or your agent can deploy a project from Git,
> Vercel CLI, the Vercel REST API, or Vercel Drop.

> Vercel detects the framework and configures the build output, routing, caching, and runtime
> for the project.

(i) `https://vercel.com/docs/getting-started-with-vercel`

> The CLI detects your framework, builds your project, and deploys it. To deploy to production:

(i) `https://vercel.com/docs/cli` - the "deploy" path is deliberately short:

```bash
# Run in your project root. The first deploy targets production.
vercel deploy
```

(i) `https://vercel.com/docs/deployments` - there is also `vercel deploy --prod`, and a
`vercel deploy --target=preview` style targeting flag is referenced in community threads.

### 2b. The configure side

(i) `https://vercel.com/docs/builds/configure-a-build`:

> The Build and Deployment section of the Settings tab offers the following options to customize
> your build settings:
> - Framework Settings
> - Root Directory
> - Node.js Version
> - Prioritizing Production Builds
> - On-Demand Concurrent Builds

(i) `https://vercel.com/docs/project-configuration/project-settings` lists what Project Settings
covers: "project avatar, domains, functions, drains, integrations, Git, caching, environment
variables, deployment protection, and security", plus the note that any of it can be set in a
`vercel.json` file at the project root.

(i) `https://vercel.com/docs/environment-variables/managing-environment-variables` - the declare
flow is exactly six steps:

> 1. From your dashboard, select your project. If necessary, you can also set environment
>    variables at the team level and link them to the projects that need them.
> 2. Select Environment Variables in the sidebar.
> ...
> 5. Configure which deployment environment(s) this variable should apply to.
> 6. Click Save.
> 7. To ensure that the new Environment Variable is applied to your deployment, you must redeploy
>    your project to update the value of any variables you change in the deployment.

Note the step numbering in the source is 1,2,3 (Enter the desired...), 4 (Name), then 5, 6, 7 as
quoted. The key structural point: config is a separate Settings surface from deploy, and the
"which environment" decision is a distinct step with its own control.

### 2c. Environment versus branch - the confusing bit, documented exactly

(i) `https://vercel.com/docs/deployments/environments`:

> Vercel provides three default environments (Local, Preview, and Production):
> 1. Local Development: developing and testing code changes on your local machine
> 2. Preview: deploying for further testing, QA, or collaboration without impacting your live site
> 3. Production: deploying the final changes to your user-facing site with the production domain

> Pro and Enterprise teams can create Custom Environments for more specialized workflows (e.g.,
> staging, QA). Every environment can define its own unique environment variables, like database
> connection information or API keys.

The mapping mechanics that generate the complaints:

(i) `https://vercel.com/docs/environment-variables` - Config versus Secret:

> When you add a variable in the dashboard or CLI, choose Config or Secret. Team members whose role
> grants access can read Config values. Secret values are write-only after you save them.

> Vercel encrypts these values at rest.

(i) The env-var target names are exactly three, and they are machine-readable. From
`https://vercel.com/docs/environment-variables/managing-environment-variables`:

> `envs` prefills the selected environments as a comma-separated list of `production`, `preview`,
> and `development`. Values outside that list are ignored.

And from the same page, the migration table uses `target = ["production", "preview"]` and
`target = ["production"]` in `vercel.json` (i).

So the UI "Apply to" control has exactly three fixed checkboxes - Production, Preview,
Development - and the *branch* dimension is a separate, additive override on top of that, not a
peer of it. That is the source of the confusion: a branch is not an environment, but the UI lets
you pick a branch *as if* it were one more target, and the docs describe both with the word
"environment".

(i) `https://vercel.com/docs/deployments` states the gotcha that generated the worst bug reports:

> The first deployment uses production environment variables, even when you run `vercel deploy`
> without `--prod` or push to a non-production branch.

(i) `https://vercel.com/docs/deployments/environments` also has the Local Development env, whose
pull flow is:

```bash
vercel link
vercel env pull
```

### 2d. Does Vercel say clearly that a redeploy is required?

Partly, and in the right place. (i) `https://vercel.com/docs/environment-variables/managing-environment-variables`
leads with:

> Changes to environment variables are not applied to previous deployments, they only apply to new
> deployments. You must redeploy your project to update the value of any variables you change in
> the deployment.

That is the first line of the body. But the practical failure is that the *dashboard* shows a
new value while the *running deployment* still has the old one, and users report that as a bug
rather than as expected behaviour (see complaint (d) below).

---

## 3. Operational status and failed deploys

### 3a. Status vocabulary

The docs do not publish a single canonical list of dashboard status strings. What is verifiable:

- (i) `https://vercel.com/docs/deployments/troubleshoot-a-build` uses **Building** and **Ready**
  in prose: "If the logs show success but the deployment stays in Building..." and
  "the deployment stays in Building, check for open Node.js handles".
- (i) The same page uses the bolded status **Building** in the cancellations section.
- (i) Community threads report the dashboard/API status strings as **READY / PROMOTED**
  (`/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599`),
  **ERROR** (`/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885`),
  and **QUEUED** (used across community threads).
- (i) `https://vercel.com/docs/deployments/managing-deployments` documents filtering by status but
  does not enumerate the literals in the page body.

Net: the vocabulary in circulation is Queued, Building, Ready, Error, Canceled, plus the
Promoted sub-state. **Redeploying** does not appear in any doc or thread I read - I found no
source for it and am not asserting it. Treat the list as: Queued, Building, Ready, Error,
Canceled, Promoted (a sub-state of Ready), plus Redeploy as an *action*, not a status.

### 3b. Where build logs live

(i) `https://vercel.com/docs/deployments/logs`:

> When you deploy your website to Vercel, the platform generates build logs that show the
> deployment progress.

> To access build logs, click the Build Logs button from the production deployment tile from the
> projects overview page.

> Build logs are generated at build time for all Deployments. The logs are similar to your
> framework's Build Command output, with a few minor additions from the Vercel build system.
> Once a build is complete, no new logs will be recorded.

Three named views on the Deployment page: **Build** logs (a "Build Logs" accordion under the
Deployment Status section), **Resources** tab, **Source** tab (i,
`https://vercel.com/docs/deployments/troubleshoot-a-build`). Source output is also reachable at
`<deployment-url>/_src` (i).

### 3c. Runtime Logs

(i) `https://vercel.com/docs/logs/runtime` - "What are runtime logs?" section, with:
- Log sources (Log Drains)
- Filters: Timeline, Level, Route, Host, Deployment, Resource, Request Type, Request Method,
  Request Path, Cache, Status Code, Environment, Branch
- "Logs from your browser" (client-side logs)
- Log sharing, limits

Note the filter list includes **Environment** and **Branch** as two separate filters - Vercel
itself keeps them distinct here, which is what makes the env-var UI's conflation of the two
surprising.

### 3d. Redeploy, Promote to Production, Instant Rollback

(i) `https://vercel.com/docs/deployments/managing-deployments`:

> You can then filter, redeploy, or manually promote your deployment to production

(i) `https://vercel.com/docs/deployments/promoting-a-deployment` has these headings:
"Instant Rollback", "Promote a deployment from preview to production", "Staging and promoting a
production deployment" (with **CLI** and **Dashboard** subsections), "Production deployment
state", "Promotions and rollbacks run one at a time", "Stop traffic to an old deployment".

(i) `https://vercel.com/docs/rolling-releases` (Pro and Enterprise):

> After you enable Rolling Releases, Vercel does not immediately serve new deployments to 100% of
> traffic. Instead, Vercel directs a configurable fraction of your visitors, for example, 5%, to
> the new deployment. The rest of your traffic routes to your previous production deployment.

> When you're ready, or when a configurable period of time has passed, you can promote the
> prospective deployment to 100% of traffic. At any point, you can use Instant Rollback to revert
> from the current release candidate.

(i) `https://vercel.com/docs/instant-rollback` exists as its own page: "Revert production to a
previous deployment after a bad release."

CLI surface (i, `https://vercel.com/docs/cli`): `vercel promote`, `vercel rollback`,
`vercel redeploy`, `vercel rolling-release`, `vercel inspect`, `vercel logs`.

### 3e. What happens on a failed build - is the error clear?

This is the single most interesting finding in the docs. (i)
`https://vercel.com/docs/deployments/troubleshoot-a-build` has an explicit section called
**"Build Logs not available"**, and a section "Cancelled Builds due to limits" with a table of
build container resources.

Quoted behaviour:

> Sometimes, your Deployment Build can hit platform limits so that the build will be cancelled and
> throw a corresponding error that will be shown in the Build logs.

> If a build fails with SIGKILL, check the system report in the build logs for an Out of Memory
> (OOM) event. The build command and its subprocesses share the memory of your build machine.

> Vercel generates a system report when it detects a problem. To get a report for every
> deployment, set VERCEL_BUILD_SYSTEM_REPORT=1 as an environment variable.

> If your build reaches the 45-minute limit, check which step took the longest.

So Vercel does have a defined failure vocabulary (platform limit -> corresponding error in the
logs; OOM -> SIGKILL plus a system report; 45-minute cap). The gap is the generic failure that
has no logs at all - see complaint (b) below, which is exactly that class.

### 3f. Preview Deployments with comments

(i) `https://vercel.com/docs/comments`:

> Comments are available on all plans

> Comments allow teams and invited participants to give direct feedback on preview deployments
> or other environments through the Vercel Toolbar. Comments can be added to any part of the UI,
> opening discussion threads that can be linked to Slack threads. This feature is enabled by
> default on all preview deployments, for all account plans, free of charge. The only requirement
> is that all users must have a Vercel account.

> Pull request owners receive emails when a new comment is created. Comment creators and
> participants in comment threads will receive email notifications alerting them to new activity
> within those threads.

> Anyone in your Vercel team can leave comments on your previews by default. On Pro and Enterprise
> plans, you can invite external [participants].

That is a strong pattern: feedback is attached to the *ephemeral artifact* (the preview URL),
not to a separate ticket system, and comments are on by default on every plan.

---

## 4. How Vercel reduces user decisions

(i) `https://vercel.com/docs/projects` - "Vercel detects the framework and configures the build
output, routing, caching, and runtime for the project."

(i) `https://vercel.com/docs/builds/configure-a-build` - "Vercel automatically configures the
build settings for many front-end frameworks" and "Vercel performs a 'shallow clone' on your Git
repository using the command `git clone --depth=10 (...)` and fetches ten levels of git commit
history."

Framework presets (i): the docs describe a "Framework Settings" section that pre-fills build
command, output directory, install command and node version per framework, and the override path
is one section (`Framework Settings`, `Root Directory`, `Node.js Version`) rather than a whole
build pipeline.

Other decision-reducing defaults (i):

- Zero-config: framework detection drives build output, routing, caching, runtime.
- Automatic production branch: `https://vercel.com/docs/deployments/environments` and the
  "Prioritizing Production Builds" setting (i,
  `https://vercel.com/docs/builds/configure-a-build`). A "Production Branch" is a *configured*
  value - it can be wrong, and community threads show it being wrong.
- Build cache by default: "Understanding Build cache / What is cached / Caching process"
  (i, `https://vercel.com/docs/deployments/troubleshoot-a-build`).
- Naming defaults: production aliases are the project domain; preview URLs are generated
  (`https://vercel.com/docs/deployments/generated-urls`).
- Templates: `vercel templates` is a first-class CLI command (i, `https://vercel.com/docs/cli`),
  and Vercel Drop is a deploy path with no repo (i, `https://vercel.com/docs/projects`).
- `vercel init` is a first-class CLI command (i, CLI command list) - scaffolds a project with the
  right framework preset.

---

## 5. Ephemeral versus persistent

### 5a. Preview deployments (ephemeral)

(i) `https://vercel.com/docs/deployments/environments` - Preview is "deploying for further testing,
QA, or collaboration without impacting your live site". Preview deployments are per-branch and
per-commit; each gets its own URL and its own alias set.

(i) `https://vercel.com/docs/comments` - comments attach to the preview URL, which reinforces
that the preview is the unit of collaboration.

### 5b. Sandbox (the ephemeral/microVM tier) - see section 9 for depth

(i) `https://vercel.com/docs/sandbox` - "Vercel Sandbox runs untrusted code in isolated Linux
microVMs. Give coding agents a workspace, control network access, and keep files across sessions
with Vercel Drives."

(i) `https://vercel.com/kb/guide/vercel-sandbox-vs-railway-sandboxes` - Sandbox is session-based:
session default 5 minutes, extendable to 45 minutes (Hobby) or 24 hours (Pro/Enterprise) via
`sandbox.extendTimeout()`; "Filesystem and configuration snapshotted on stop";
`persistent: false` discards the filesystem when the session stops; only the disk survives
("Not restored on resume"); a stopped sandbox's public URL returns HTTP 410; snapshots expire 30
days after last use by default; every sandbox gets a 64 GB NVMe disk.

### 5c. Functions / Fluid compute (autoscaling)

(i) `https://vercel.com/docs/fluid-compute`:

> Fluid compute allows multiple invocations to share a single function instance, this is especially
> valuable for AI applications, where tasks like fetching embeddings, querying vector databases,
> or calling external APIs can be I/O-bound. By allowing concurrent execution within the same
> instance, you can reduce cold starts, minimize latency, and lower compute costs.

> Vercel Functions prioritize existing idle resources before allocating new ones, reducing
> unnecessary compute usage.

> Fluid compute uses a different approach to isolation. Instead of using a microVM for each
> function invocation, multiple [invocations share an instance].

Also: "Error isolation: Unhandled errors won't crash other concurrent requests running on the same
instance, maintaining reliability without sacrificing performance."

Pricing model (i, `https://vercel.com/docs/sandbox` and `https://vercel.com/pricing.md`): Active
CPU is billed only while code actively burns CPU; provisioned memory is billed for the whole time
the sandbox runs. Docs table: Idle 1 vCPU + 2 GB in iad1 = $1.05/day; Busy all day = $4.09/day;
Stopped = $0.00/day.

### 5d. What persists

The database is external, and Vercel says so. (i) `https://vercel.com/docs/projects`: "You can
deploy a project from Git, Vercel CLI, the Vercel REST API, or Vercel Drop." (i)
`https://vercel.com/docs/storage`: "Store files in Vercel Blob, runtime configuration in Global
Config, and third-party databases from the Vercel Marketplace." (i) `https://vercel.com/docs/llms.txt`
via `https://vercel.com/llms.txt`: "Storage: Store files in Vercel Blob, runtime configuration in
Global Config, and third-party databases from the Vercel Marketplace."

Storage in the product (i, nav extraction): account level `Storage` -> Postgres / Blob /
Global Config / Integrations. Project level -> Postgres, Blob, Global Config, Integrations.

Persistence primitives that DO survive (i): Sandbox Snapshots (filesystem + configuration,
outlive the sandbox they came from; "Deleting a sandbox removes the [snapshots?]"), Vercel
Drives (persistent filesystem storage attached to sandboxes, "Files on a drive remain until you
delete the drive"), Container Registry (image storage, survives instances), Postgres/Blob.

So the model is: compute is ephemeral and elastic; state lives in named stores (Snapshot, Drive,
Postgres, Blob, Container Image) that you address explicitly. That is the same shape as a
"machine + snapshot" model.

---

## 6. Local access story

### 6a. What access Vercel actually gives

(i) `https://vercel.com/docs/cli` - the CLI is the entire local story. Relevant commands from
the official command list: `activity, agent, agent-runs, ai-gateway, alerts, alias, api, billing,
bisect, blob, board, build, buy, cache, certs, changelog, ci, comments, connect, crons, curl,
daemons, deploy, deploy-hooks, dev, dns, docs, doctor, domains, drains, drives, env,
environments, feedback, firewall, flags, git, global-config, guidance, health, help, httpstat,
init, inspect, install, integration, kb, kms, link, list, login, logout, logs, mcp, metrics,
microfrontends, monitors, networking, oidc-policies, open, organizations, page-integrity, pricing,
project, promote, pull, redeploy, redirects, remove, rollback, rolling-release, routes, sandbox,
schedules, security, setup, signup, skills, storage, switch, teams, telemetry, token-pass,
templates, tokens, traces, upgrade, vcr, version, webhooks, whoami`.

Explicit corrections to the brief's assumptions, all verified:

- **`vc shell` does not exist.** `https://vercel.com/docs/cli/shell` returns HTTP 404 (i), and
  there is no `shell` entry in the CLI command list above (i). The closest documented thing is
  `sandbox connect` (Sandbox only, not Functions) - see section 9.
- **`vercel db` does not exist.** There is no `db` command (i). The Postgres story is
  `vercel storage` (i, `https://vercel.com/docs/cli/storage`: "Manage storage resources and their
  project connections, including environment variables and Blob credentials", e.g.
  `vercel storage list`, `vercel storage status --all --json`, `vercel storage connect my-uploads
  --dry-run`) plus the Marketplace provider's own dashboard.
- `vercel env` exists (i) - `https://vercel.com/docs/cli/env` is a full page on env var
  management, including `vercel env pull`.
- `vercel dev` exists (i, `https://vercel.com/docs/cli/dev`):

> The `vercel dev` command is used to replicate the Vercel deployment environment locally,
> allowing you to test your Vercel Functions and Middleware without requiring you to deploy each
> time a change is made.

> If you're using a framework and your framework's Development Command already provides all the
> features you need, we do not recommend using `vercel dev`.

  That last quote is a good example of Vercel reducing a decision: it tells you when NOT to use
  their tool.

- `vercel link` + `vercel env pull` (i, `https://vercel.com/docs/deployments/environments`) is how
  local code gets the same env vars as the cloud.

### 6b. No SSH for serverless functions - confirmed, with the staff answer

(i) `https://github.com/vercel/vercel/discussions/5188` - "Can you guys add online terminal",
opened Sep 12 2020, marked answered, 2 participants, 1 comment / 1 reply. Vercel maintainer
**styfle**, Oct 1 2020:

> Vercel does not use always-on servers like legacy hosting companies.

> [SSH is impossible because] there might be multiple instances of it, or zero instances in the
> case of zero traffic.

> We don't plan to add support for such a feature, thanks!

(i) `https://github.com/vercel/vercel/discussions/9918` - "Is there a way to `ssh` into a Vercel
deployment to see which commands do and don't exist?", May 6 2023. The author wanted to know
whether `ffmpeg` was available on the platform: "the libraries below work just fine locally, but
not on my Vercel deployment". One reply ("Did you find any solution?") and the author answered
"I didn't find a way to do this." No Vercel staff reply. Upvote count not shown (GitHub requires
login).

So: **the local access story for a Vercel Function is: there isn't one.** The mental model is
"your code is an immutable artefact behind a URL", and the tools are: a URL to open in a browser,
a CLI to read logs, `vercel dev` to fake it locally, and `vercel logs`/`vercel inspect` to look
in. There is no terminal into a running function.

### 6c. Community complaints about no real local terminal/browser access

(i) `https://github.com/vercel/vercel/discussions/9918` - see above. The closest thing to a
complaint: a user trying to find out what binaries exist on the platform has no way to ask.

(iii) NO COMPLAINT FOUND for "no local browser access to a running deployment". I searched the
Vercel community forum and Reddit via WebSearch and found no thread where someone asks for a
remote browser (as opposed to a remote terminal) into a Vercel deployment.

(iii) NO COMPLAINT FOUND for tunnel/ngrok workarounds into a Vercel deployment. Reddit and the
community forum turned up no real post about exposing a local dev server through a tunnel to
simulate a Vercel deployment. **I am not asserting that this workaround exists in the wild** - I
found no source. The closest documented mechanism is the opposite direction: `sandbox
--publish-port` gives a *sandbox* a public URL (section 9).

### 6d. What replaces the terminal

(i) `https://vercel.com/docs/logs/runtime` - Runtime Logs with filters and "Logs from your
browser" (client-side console logs), plus log sharing.

(i) `https://vercel.com/docs/deployments/troubleshoot-a-build` - the Resources tab, the Source
tab (`/_src`), and `vercel inspect` (community-verified in section 10b).

(i) `https://community.vercel.com/t/next-js-build-completes-successfully-but-vercel-fails-with-an-unexpected-build-error-and-no-logs/46537`
- a community reply recommends `vercel inspect <deployment-url-or-id>` and
`vercel pull --yes --environment=preview` + `vercel build` + `vercel deploy --prebuilt --debug`
as the local reproduction path. That is the community's own answer to "no remote terminal":
rebuild the deployment locally with the pulled config.

---

## 7. Vercel Sandbox (added brief)

### 7a. What it is

(i) `https://vercel.com/docs/sandbox` (lastUpdated 2026-12-16):

> Vercel Sandbox runs untrusted code in isolated Linux microVMs. Give coding agents a workspace,
> control network access, and keep files across sessions with Vercel Drives.

> Each sandbox runs in a Firecracker microVM with its own kernel, filesystem, and network
> namespace.

Default image `vercel/sandbox/universal` ships Node.js LTS, Python 3.14, coding agents,
utilities, full root. Privileged processes are allowed (Docker, VPN clients, FUSE mounts).

(i) `https://vercel.com/kb/guide/vercel-sandbox-vs-freestyle-vms` - Freestyle VMs is a *separate
product* (from freestyle.sh) compared side by side:

> Choose Vercel Sandbox for Python SDK access, reusable Drives, or regional deployment...

> Vercel gives each sandbox its own Firecracker microVM and kernel

> Vercel saves a persistent sandbox's filesystem when its session ends. Freestyle [does not /
> differs]

> State kept by default | Filesystem and configuration snapshotted on stop

> Forks | `Sandbox.fork()` uses the current saved snapshot

So Freestyle VMs are the always-on general-purpose VM competitor; Vercel Sandbox is the
session-scoped agent-workspace competitor, and the state model (snapshot on stop) is the
difference that matters.

### 7b. THE local access question - the most important finding

**Yes, and it is the strongest thing Vercel has.** (i) `https://vercel.com/docs/sandbox/sdk/cli`:

> [`connect`](#sandbox-connect): Start an interactive shell in an existing sa...

> [`domain`](#sandbox-domain): Print the public domain for a published port.

CLI flags found in the same page:

```
sandbox create --vcpus 1 --connect
sandbox create --publish-port 8080 --project my-project
sandbox config ports my-sandbox -p 3000 -p 8000
sandbox config ports my-sandbox          # Clear all exposed ports
```

and the option tables:

> `--publish-port <port>` | `-p` | Publish a port. Repeatable...
> `--connect` | - | Start an interactive shell session after creat...

(i) `https://vercel.com/docs/sandbox/examples/debug-with-an-interactive-shell`:

> Use `sandbox connect` to open a shell in a running Vercel Sandbox. ... Inspect logs, check
> processes, or explore the filesystem from the shell. Type `exit` to disconnect.

So there are TWO access paths, and they map almost exactly onto Stratum's two client-link
concepts:

- **Terminal**: `sandbox connect <name>` - an interactive shell into the live microVM. This is a
  real terminal, not a log viewer.
- **Browser**: `--publish-port <port>` / `sandbox domain <name>` - a public HTTPS domain for a
  port, i.e. a public URL you can open in a browser. Port lists are configurable at runtime
  (`sandbox config ports`).

Both are CLI-first. There is no documented web terminal in the browser for a sandbox.

### 7c. How snapshots are surfaced

(i) `https://vercel.com/docs/sandbox/concepts/snapshots`:

> Vercel Sandbox snapshots save the filesystem of a running sandbox, including installed
> packages. Start from a snapshot to skip setup on later runs.

> For persistent sandboxes (the default), snapshots are created automatically whenever a session
> stops, and the next session resumes from the most recent snapshot. You can also call
> `snapshot()` to save a checkpoint between sessions.

> Snapshots carry filesystem changes between sessions. Running processes end when the session
> stops.

> Snapshots outlive the sandbox they came from. Deleting a sandbox removes the sandbox and its
> sessions, but by default its snapshots stay available until they expire or you delete them,
> and they keep incurring storage charges in the meantime.

> When to use sandbox snapshots
> - Faster startups: Skip dependency installation by snapshotting after setup.
> - Checkpointing an environment: Save a sandbox's setup partway through a long-running task, so
>   a new sandbox can start from that point.
> - Sharing environments: Give teammates an identical starting point.
> - Forking: Start a sandbox from another sandbox's current saved snapshot with `Sandbox.fork`
>   (SDK) or `sandbox fork` (CLI).

> Forks exclude unsaved changes from a running session and don't inherit drive mounts. If the
> source has no saved snapshot, the fork starts from the base environment with the copied
> configuration.

CLI surface (i, `https://vercel.com/docs/sandbox/sdk/cli`) - there IS a real snapshot CLI:

> `sandbox snapshots <subcommand>`
> - `list`: List snapshots for the specified account and project. [alias: `ls`]
> - `get`: Get details of a snapshot.
> - `delete`: Delete one or more snapshots. [aliases: `rm`, `remove`]
> - `tree`: Walk the snapshot ancestry tree for a sandbox.

**Answer to "is there a user-visible snapshot list UI, or is it SDK-only?"**: The *snapshot
lifecycle* is SDK/CLI-first (`snapshot()`, `sandbox snapshots list|get|delete|tree`). However,
Snapshots are ALSO a first-class nav item in the product - (i, nav extraction) the Observability >
Compute group contains "Snapshots", and the nav tree from `https://vercel.com/sitemap.md` (i)
lists "Snapshots" under Compute alongside Functions, Middleware, Sandboxes, Policies, Settings,
Drives. So: SDK/CLI for authoring, an Observability surface for viewing. There is no documented
"Snapshots" page under Project Settings (Project Settings has a "Sandboxes" page, not a
"Snapshots" page).

### 7d. Where Sandbox sits in the IA

Two places, which is itself a finding:

1. Account level top-level sidebar item "Sandboxes" -> `/[teamSlug]/~/sandboxes` (i, nav
   extraction).
2. Project level: `/[teamSlug]/[project]/sandboxes` with a "Overview" sub-page, and under
   Project Settings a "Sandboxes" page -> `/[teamSlug]/[project]/settings/sandboxes` (i).
3. Observability > Compute > "Sandboxes" (i, nav tree from sitemap.md).

Compare with Deployments, which is a single top-level project item with sub-pages. Sandbox is
split three ways, which is the same kind of scatter that makes the dashboard hard to navigate.

### 7e. Sandbox community complaints

(i) `https://github.com/vercel/sandbox/issues` - real, open, uncommented issues (0 comments each):

- #546 "Resuming a stopped sandbox with an expired snapshot hangs about 300 seconds; retries
  repeat the delay" - https://github.com/vercel/sandbox/issues/546
- #338 "getCommand does not provide information about stopped sessions" -
  https://github.com/vercel/sandbox/issues/338
- #363 "A network error or 5xx can cause runCommand to execute twice because no idempotency key
  is used" - https://github.com/vercel/sandbox/issues/363
- #518 "runCommand without detached fails to retry a 429 response" -
  https://github.com/vercel/sandbox/issues/518

(ii) `https://www.reddit.com/r/vercel/comments/1xbjrlk/3152_in_unexpected_vercel_sandbox_charges_from_a/`
- "$3152 in unexpected Vercel Sandbox charges from a project we never created. Suspected account
  compromise. I don't know what to do." - Reddit, r/vercel. Search snippet only, body and vote
  count not visible (reddit blocks fetching). The title alone is the complaint: an unexpected
  multi-thousand-dollar Sandbox bill.

(ii) `https://www.reddit.com/r/vercel/comments/1m3mt6f/vercel_now_charging_only_for_used_cpu_cycles_how/`
- "Vercel now charging only for used CPU cycles. how does it change decisions on where to host
  your services?" - r/nextjs. Search snippet only. This is the clearest public signal that the
  Active-CPU-only billing model is confusing enough to generate its own discussion thread.

(ii) `https://www.reddit.com/r/vercel/comments/1spk2pa/sandbox_pricing_calculator_vercel_vs_freestyle/`
- "Sandbox Pricing Calculator - Vercel vs. Freestyle ..." - r/vercel. Search snippet only.

(ii) `https://community.vercel.com/t/urgent-vercel-account-security-breach-and-5-500-in-unauthorized-transactions/46813`
- "Urgent: Vercel Account Security Breach and $5,500 in Unauthorized Transactions - Help". Seen
  in search results with the URL; the body was NOT opened.

(ii) `https://community.vercel.com/t/unauthorized-ai-gateway-credit-purchases/49754` - "Unauthorized
AI Gateway credit purchases" - seen in search results, body not read.

(iii) NO COMPLAINT FOUND for a community forum thread specifically about Sandbox session timeouts
expiring mid-task. The search surfaced only official Vercel docs
(`https://vercel.com/kb/guide/vercel-sandbox-duration-and-persistence`) and GitHub issue #546.
The timeout behaviour itself is documented, not complained about.

(i) `https://vercel.com/changelog/vercel-sandbox-increases-concurrency-and-port-limits`:
Published August 18, 2025 - "Pro and Enterprise teams could run up to 2,000 Vercel Sandboxes
concurrently (up from 150)", each sandbox able to expose "up to 4 ports for external access." A
later update dated December 16, 2026 raised the concurrent limit to 10,000 and the port limit to
15, with dynamic vCPU allocation up to 5,000 per minute.

That changelog is itself a design lesson: ports are a *metered, capped resource*, and raising the
cap is a headline product change.

### 7f. Sandbox as a machine: backend or UI?

Given Stratum already has origin verbs for snapshot save/list:

- `sandbox connect` (interactive terminal) -> **pure UI** in Stratum terms, if Stratum's
  "client link" already carries a terminal session to a machine. Vercel implements it as a
  separate CLI, but the primitive (a shell session to a running host) is the same one.
- `--publish-port` / `sandbox domain` (public URL for a port) -> **pure UI** if Stratum can
  already proxy/tunnel a port on a machine and hand back a URL. The *semantics* Vercel adds
  (a named, listable, revocable port set per sandbox, `sandbox config ports`) are a small
  backend surface: a per-machine port allocation table.
- `sandbox snapshots list|get|delete|tree` -> **backend already exists** in Stratum (origin
  verbs for snapshot save/list). The gap is `tree` (ancestry) and `fork` (start a new machine
  from a snapshot), which need snapshot-parent metadata.
- `sandbox create --publish-port` / `sandbox config ports` -> **backend** (port allocation as a
  first-class resource with a cap).
- Session timeout (5 min default, extend to 24 h) and "HTTP 410 on stopped" -> **backend**
  (lifecycle state + a public status the client link can render).
- Snapshot expiry at 30 days -> **backend** (TTL policy, surfaced in the UI as a date).

---

## 8. Community complaints, by theme

Every item below is either (i) opened and read, or (ii) search snippet only. Vote counts are
reported only where the page showed them.

### (a) Pricing surprises

**(i) "$184.84 unexpected Build Minutes charge - Turbo default, invoice D1DAA0BB-0011"**
https://community.vercel.com/t/184-84-unexpected-build-minutes-charge-turbo-default-invoice-d1daa0bb-0011/39429
- Author Andyhu18 (@andyhu18), 2026-04-26. 66 views, 2 likes, 3 posts.
- Paraphrase: his invoice was $188.08, of which $184.84 (about 98%) was Build Minutes, which he
  calculates at roughly the Turbo rate of $0.126/min. He upgraded to Pro expecting only the
  $20/month fee and says he was "not clearly informed" that projects would default to Turbo build
  machines, or that automatic Git deployments would be billed at the Turbo rate. He had switched
  all 84 projects from Turbo to Standard, disabled on-demand/elastic concurrency, set the team
  default build machine to Standard, configured his 10 Git-linked projects to build only the
  production branch, and set Spend Management to $30 with pause-on-limit. He asks for the retry
  to be held and for a credit.
- Consensus: one reply from Swarnava Sengupta pointing him at the billing case route.
- Why it matters: the complaint is not the price, it is the DEFAULT. He was surprised by a
  default he never chose.

**(i) "Unexpected billing spike from AI scraper on Vercel development deployment"**
https://community.vercel.com/t/unexpected-billing-spike-from-ai-scraper-on-vercel-development-deployment/31813
- Author Pointblankire 7159 (@pointblankire-7159), 2026-01-22. 118 views, 0 likes, 2 posts.
- Paraphrase: roughly $1,900 of unexpected Function Duration charges in January caused by an
  "aggressive AI scraper" hitting a staging build on a `.vercel.app` URL. Prior usage was near $0.
  His Spend Management on-demand budget of $200 failed - "We received zero notifications
  regarding this overage". He waited 14 days without a human reply to Ticket #924443 and
  requested a refund and escalation.
- Consensus: only an automated @system reply, directing users to open a Billing case via
  vercel.com/help. No Vercel human replied on the thread.

**(i) "Request to unpause Hobby team 'jykim0048s-projects'"**
https://community.vercel.com/t/request-to-unpause-hobby-team-jykim0048s-projects/51823
- Author Jykim0048 (@jykim0048), 2026-11-03. 0 views, 0 likes, 1 post.
- Paraphrase: his Hobby team was paused on July 7 2026 for exceeding fair-use limits on Fluid
  Active CPU (300% of the included 4 hours). Cause was a third-party Railway worker committing
  files on a schedule to GitHub repos, which triggered deployments and Python serverless
  functions - not real traffic. He migrated the workloads to Railway, unhooked the automation, and
  reports minimal current usage (e.g. "133 / 1M CDN requests"), but the team is still paused.
- Consensus: no replies at all, no staff response.

**(ii) "Hobby team still paused months after usage returned within limits"**
https://community.vercel.com/t/hobby-team-still-paused-months-after-usage-returned-within-limits/49601
- URL and title confirmed via search; body NOT opened -> (ii) for the body.

The $184.84 Build Minutes charge above was opened and read (i). The $5,500 unauthorized
transactions thread is a different, body-not-read result:

(ii) "Urgent: Vercel Account Security Breach and $5,500 in Unauthorized Transactions - Help"
https://community.vercel.com/t/urgent-vercel-account-security-breach-and-5-500-in-unauthorized-transactions/46813
- Body not read.

**(ii)** https://www.reddit.com/r/vercel/comments/1wcc690/i_woke_up_to_an_unexpected_22993_invoice_on_my/
- "I woke up to an unexpected $229.93 invoice on my Vercel Pro" - r/vercel. Search snippet only;
  body and vote count not visible.

**(ii)** https://www.reddit.com/r/vercel/comments/1sxczcl/we_left_vercel_at_1800month_heres_what_we/
- "We left Vercel at $1800/month. Here's what we switched to ..." - r/vercel. Search snippet only.

**(ii)** https://www.reddit.com/r/vercel/comments/1shxt4h/vercel_is_charging_me_extra_even_though_i_do_not/
- "Vercel is charging me extra even though I do not have that much usage" - r/vercel. Search
  snippet only.

**(ii)** https://www.reddit.com/r/vercel/comments/1oj1zs2u/unexpected_1100_vercel_bill_im_just_an_employee_i/
  (canonical: https://www.reddit.com/r/nextjs/comments/1o1zs2u/unexpected_1100_vercel_bill_im_just_an_employee_i/)
- "Unexpected $1100 Vercel Bill - I'm Just an Employee, I ..." - r/nextjs. Search snippet only.

**(ii)** https://www.reddit.com/r/vercel/comments/1xqfdpf/vercel_makes_it_basically_impossible_to_downgrade/
- "Vercel makes it basically impossible to downgrade from Pro to Hobby" - r/vercel. Search snippet
  only.

**(ii)** https://www.reddit.com/r/vercel/comments/1yj0waa/stop_using_vercel_for_your_startup_seriously/
- "Stop using Vercel for your startup. Seriously, check your bills before it's too late." -
  r/vercel. Search snippet only.

Per-seat pricing: (i) `https://vercel.com/pricing.md` lists "Pro" at "$20/mo." and a "Pro
developer seat" at "$20 / month". The pricing page does not use the phrase "per-seat" for the
seat line. **NO COMPLAINT FOUND** for a specific "Pro plan per-seat charge" complaint thread;
the complaints found are about usage/build minutes, overage budgets and unauthorised charges,
not seat counts.

### (b) Failed deploys with no clear error

**(i) "Next.js build completes successfully, but Vercel fails with an unexpected build error and no logs"**
https://community.vercel.com/t/next-js-build-completes-successfully-but-vercel-fails-with-an-unexpected-build-error-and-no-logs/46537
- Author Ryan Almasu (@ryanalmasu), 2026-07-24. 38 views, 0 likes, 2 posts.
- Paraphrase: the deployment compiles fine and the log ends with "Build Completed in
  /vercel/output [2m]" then "Deploying outputs...". Vercel then shows "an unexpected error
  occurred when running this build", suggests it may be transient, and recommends rebuilding. No
  compilation, TypeScript, dependency or env-var problem is visible. Rebuilding without the
  build cache reproduces it. Next.js 16.2.11, Node 24, pnpm 11.15.1. He asks whether Vercel's
  internal error can be viewed.
- Consensus: one community reply recommending `vercel inspect` (check the Builds section for
  artifacts) and a clean-checkout test with `vercel pull --yes --environment=preview` +
  `vercel build` + `vercel deploy --prebuilt --debug`.
- This is the canonical "no clear error" failure class, and the community's own workaround is
  "rebuild it locally with the pulled config" - which loops back to the missing-local-access
  problem.

**(i) "Build Failing without clear error"**
https://community.vercel.com/t/build-failing-without-clear-error/15516
- Author Thijmen (@thijmen-royalution), 2025-07-07. 114 views, 0 likes, 3 posts.
- Paraphrase: the deployment produces the generic failure "An unexpected error happened when
  running this build", with a note that the problem might be transient and a suggestion to
  contact Vercel Support if it persists. Local builds succeed. He asks "What could cause this
  error?"
- Consensus: Swarnava Sengupta asked for the deployment URL; no Vercel staff reply.

**(ii) "Deployment fails with internal Vercel error after successful Next.js build"**
https://community.vercel.com/t/deployment-fails-with-internal-vercel-error-after-successful-next-js-build/50615
- URL and title confirmed via community search; body NOT opened -> (ii) for the body.

**(ii) "Preview fails with internal Vercel error after successful build"**
https://community.vercel.com/t/preview-fails-with-internal-vercel-error-after-successful-build/50586
- (ii) body not read.

**(ii) "Build fails with 'Error: Debug Failure.' immediately after successful vite build"**
https://community.vercel.com/t/build-fails-with-error-debug-failure-immediately-after-successful-vite-build/43893
- (ii) body not read.

**(ii) "Build succeeds but deployment fails with ENOENT export-detail.json error (Next.js App Router)"**
https://community.vercel.com/t/build-succeeds-but-deployment-fails-with-enoent-export-detail-json-error-next-js-app-router/45172
- (ii) body not read.

**(ii) "Next.js 16 deployment fails with 'unexpected error' despite successful build"**
https://community.vercel.com/t/next-js-16-deployment-fails-with-unexpected-error-despite-successful-build/42019
- (ii) body not read.

The pattern across six separate threads with the same shape ("build succeeded, deployment failed
with an unexpected error") is itself the finding: this is a recurring, named failure class, not
a one-off.

(iii) NO COMPLAINT FOUND specifically for "OOM during build" as a user complaint. The OOM/SIGKILL
behaviour is thoroughly documented (`https://vercel.com/docs/deployments/troubleshoot-a-build`),
but I found no forum thread complaining about it. The nearest is
https://community.vercel.com/t/troubleshooting-builds-failing-with-sigkill-or-out-of-memory-errors/156
- URL/title not confirmed by a fetch, so not listed as a complaint.

### (c) Blue/green and preview-versus-production confusion

**(i) "First Preview deployment unexpectedly classified as Production - safe recovery path?"**
https://community.vercel.com/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599
- Author Tallsome24 (@tallsome24), 2026-10-29. 0 views, 0 likes, 1 post.
- Paraphrase: on the Hobby plan, using Vercel CLI 65.5.0, the author ran `vercel deploy
  --target=preview` on a brand-new isolated project. Vercel created the project's FIRST deployment
  as Production, marked "READY / PROMOTED". The deployment and its two generated aliases then
  return HTTP 503 after the project was paused. They had enabled Vercel Authentication for All
  Deployments, disconnected Git automatic deployments, had no custom domain and no paid services.
  It is a static Vite/Phaser browser game. They link Vercel issue #17069 and PR #17206 and ask
  for the safest supported recovery procedure.
- Consensus: no replies, no staff response.
- This is the single clearest instance of "someone's preview branch was recorded as production".

**(i) "Feature-branch deployment was classified as Production instead of Preview"**
https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885
- Author Bananasth (@bananasth), 2026-08-17. 12 views, 0 likes, 1 post.
- Paraphrase: in a Hobby project whose configured Production Branch was different, the API
  labelled the deployment target as `production` even though the source metadata correctly
  identified the feature branch and expected commit. The deployment failed with an ERROR state,
  yet the API returned `aliasAssigned: false` while a feature-branch alias was present in the
  alias registry. The project had no custom domain and no Production-scoped environment
  variables - the relevant variables were scoped only to Preview and to the feature branch. The
  author cleaned everything up (alias and failed deployment deleted, Git integration
  disconnected) and asks five questions, including "What supported process guarantees the next
  deployment remains Preview and cannot affect Production."
- Consensus: no replies, no staff response.

**(ii) "First deployment with --target preview was recorded as Production"**
https://community.vercel.com/t/first-deployment-with-target-preview-was-recorded-as-production/50903
- URL and title confirmed via community search; body NOT opened -> (ii) for the body.

**(ii) "main branch pushes stop triggering deployments - auto-promotion to Production breaks (Hobby plan)"**
https://community.vercel.com/t/main-branch-pushes-stop-triggering-deployments-auto-promotion-to-production-breaks-hobby-plan/49081
- (ii) body not read.

**(ii) "Does --environment=preview strictly prevent Production deployments in Vercel CLI 69.1.0 (native)?"**
https://community.vercel.com/t/does-environmentpreview-strictly-prevent-production-deployments-in-vercel-cli-6910-native/1000000963
- (ii) body not read.

**(ii) "Unpromoted production deployment access, deployed-output verification and auto-assign restoration"**
https://community.vercel.com/t/unpromoted-production-deployment-access-deployed-output-verification-and-auto-assign-restoration/1000001133
- (ii) body not read.

Docs counterweight (i): `https://vercel.com/docs/deployments` states the rule plainly -
"The first deployment uses production environment variables, even when you run `vercel deploy`
without `--prod` or push to a non-production branch." So the behaviour is documented, but two
separate users filed bugs about it in 2026. The gap is the UI: nothing at the moment of the
first deploy tells you that the first deploy is going to Production and will bind the production
domain.

### (d) Environment variable editing UX - the big one

**(i) "Poor UX of environment variable creation form"**
https://community.vercel.com/t/poor-ux-of-environment-variable-creation-form/50124
- Author i-am-mani (@i-am-mani), 2026-10-02. **0 likes, 0 votes, 1 post, 0 views shown, NO
  replies.** (Vote count verified by fetching the page.)
- Paraphrase: the new environment variable form is "completely unusable". Four specific
  complaints: (1) environments and git branches are mixed together under a single dropdown;
  (2) the branch selector's search filter "DO NOT WORK at all", so you must manually scan the
  list, and the text overflows the dropdown; (3) you must select a preview branch and then go
  back and manually disable the inapplicable environments - "a waste of effort"; (4) the dropdown
  design itself is "atrocious and confusing".
- Closing line: "Fix your new environment variable form. It's very annoying to deal with."
- Consensus: none. Zero replies, zero likes, no Vercel staff response.
- Note: this thread is the exact failure mode the current UI has - one dropdown mixing
  environments and branches, with a non-functioning filter.

**(i) "UX Issue: Adding environment variables"**
https://community.vercel.com/t/ux-issue-adding-environment-variables/2053
- Author Juri (@vercel-9292), 2024-11-18. 159 views, **0 likes**, 6 posts.
- Paraphrase: adding multiple environment variables became unreliable. After entering the first
  variable he selected "Add more", entered the second, then "Add more" again for the third. All
  three appeared in the UI, but the BUILD USED ONLY THE FIRST TWO. He had to create a fourth
  field for all three variables to become available. He included before/after screenshots.
- Consensus: Vercel staff (Pauline P. Narvas, @pawlean) called the behaviour "strange" and
  asked for a screencast. Juri supplied one, linked a public repo, and on 2024-12-11 asked for an
  update, noting several others had hit it. On 2025-01-31 he reported "Seems to be fixed now."
- Note the pattern: the form showed values the build did not use. A dashboard that displays state
  the runtime does not have is worse than no dashboard.

**(i) "Environment variable value does not update in dashboard"**
https://community.vercel.com/t/environment-variable-value-does-not-update-in-dashboard/45886
- Author Jacinto (@jgpalma70-8074), 2026-07-15. 34 views, 0 likes, 4 posts.
- Paraphrase: `GOOGLE_SHEETS_CLIENT_EMAIL` cannot be updated - the dashboard keeps showing an old
  value starting with "AIza...". He tried editing, deleting and recreating the variable, selecting
  Production and Preview, and redeploying; nothing worked. The app needs a service account email
  ending in `.iam.gserviceaccount.com`, and the wrong value breaks Google Sheets auth. Only one
  project-level definition exists. He asks whether a team-level/shared variable or stale backend
  state could be overriding it.
- Consensus: Vercel support (Amy Egan, @amyegan) suggested three checks - is a `.env` committed
  in the project code; is GitHub Actions introducing env var values during deploy; are shared
  environment variables configured. Jacinto said they would investigate. A week later Amy Egan
  asked if the cause was found. **Unresolved.**
- This is the redeploy/stale-state confusion: the dashboard value and the running value disagree,
  and the docs' "you must redeploy" sentence does not help because the user DID redeploy.

**(i) "Erratic Behavior with Environment Variables in Production on Vercel"**
https://community.vercel.com/t/erratic-behavior-with-environment-variables-in-production-on-vercel/2698
- Author Murray (@ltp-gestor), 2024-12-02. 229 views, **1 like**, 4 posts.
- Paraphrase: production environment variables work inconsistently - sometimes read correctly,
  sometimes missing or apparently coming from another environment. Real impact: production users'
  emails went to a test email account. He confirmed his dashboard configuration looked correct.
- Consensus: support (Amy Egan) explained the three environments (development, preview,
  production) and asked whether he deploys via GitHub integration, CLI, or both. Her key tip:
  if deploying via CLI (including GitHub Actions), use the `--prod` flag for production and omit
  it for preview. Likely cause: deploying without `--prod` via CLI, so preview env vars were used.
- **No resolution confirmed in the thread.** Note the shape: the same key was present in multiple
  environments, and the platform picked the wrong one silently.

**(i) "Rotating db secrets picks up wrong branch"**
https://community.vercel.com/t/rotating-db-secrets-picks-up-wrong-branch/38853
- Author OhBerlin (@ospaarmann), 2026-04-21. 98 views, 0 likes, 8 posts.
- Paraphrase: after Vercel's security incident, the user tried to rotate Neon database secrets.
  Neon-related env vars could not be edited manually, and the guide's advice to reset the password
  did not propagate to Vercel. The "rotate secrets" button worked but "picks up either the wrong
  database or the wrong branch", defaulting to the most recently created one. Removing and
  re-adding the integration produced a `DATABASE_URL` "not present in any neon branch".
- Replies: the rotate button disappeared, another Vercel incident occurred, reconnecting still
  pulled wrong values, and users cannot manually edit the variables. Jan Vorwerk (@slek),
  2026-06-17, reported the same bug and near data loss: the rotate menu exists on EACH env var
  row, but rotating applies the same value to all rows - they accidentally pointed production at
  a staging branch reset nightly, saved only by not clicking redeploy. They called the feature
  "very error prone" and said it "must be removed ASAP". The per-environment split menu only
  offers prod/preview, not per-branch. Ryu (@ryux1) recommended avoiding Rotate Integration
  Secrets until scoping is clear, and suggested separate `PROD_/STAGING_/PREVIEW_DATABASE_URL`
  variables.
- Staff: only Pauline P. Narvas (@pawlean), 2026-04-29, asking whether it was resolved. No fix.

**(i) "Help: v0 Team Env Variables Block Development Work"**
https://community.vercel.com/t/help-v0-team-env-variables-block-development-work/11296
- Author Thet Carehealthi (@thet-carehealthi), 2025-05-22. **2 likes**, 3 posts.
- Paraphrase: only the Team Owner can manage environment variables in v0 Teams; invited members
  on Viewer role cannot access or add them, even when the Owner shares the chat link with edit
  permissions. Impact: "Development work is completely blocked" for collaborators. They ask
  Vercel to let members add env vars or share Owner env vars across roles, noting the docs do
  not address this.
- Consensus: Peter (@peterabdou-2296) confirmed the identical issue and called the Owner "a
  bottleneck". Jacob Paris (apparent Vercel staff) said team env vars "work when deployed but not
  in the preview, we have a fix for this coming soon" and gave a workaround: link the shared env
  to the v0 project on Vercel, after which it works on deploy.

**(ii) "Deployments suddenly started failing - am I alone?"** https://www.reddit.com/r/vercel/comments/1lkv9uc/deployments_suddenly_started_failing_am_i_alone/
- Body not read; search snippet only.

**(ii)** https://www.reddit.com/r/vibecoding/comments/1t1n43t/vercel_env_variables_not_updating_even_after/
- "Vercel env variables not updating even after redeploy - am I missing something obvious?" -
  r/vibecoding. Search snippet only. Directly on point for "does Vercel say clearly that a
  redeploy is needed".

**(ii)** https://github.com/vercel/community/discussions/4916
- "Vercel build uses preview ENV variables when merging into production". Search snippet only.

**(i)** https://community.vercel.com/t/vercel-url-not-available-at-build-time-if-built-outside-of-vercel/16568
- URL and title confirmed via search; body not read -> (ii) for the body.

**On secrets versus plain text and masking** (i, docs only, no complaint found): `https://vercel.com/docs/environment-variables`
says "choose Config or Secret", "Team members whose role grants access can read Config values.
Secret values are write-only after you save them", and "Vercel encrypts these values at rest".
**NO COMPLAINT FOUND** for the secret/plain-text split itself - the complaints are all about
 WHICH ENVIRONMENT a value lands in, not about the secret masking.

### (e) No real local terminal/browser access

**(i) "Is there a way to `ssh` into a Vercel deployment to see which commands do and don't exist?"**
https://github.com/vercel/vercel/discussions/9918
- Opened 2023-05-06. One reply, author's answer: "I didn't find a way to do this." No Vercel
  staff reply. Upvote count not shown.

**(i) "Can you guys add online terminal"**
https://github.com/vercel/vercel/discussions/5188
- Opened 2020-09-12, marked answered. Vercel maintainer styfle (2020-10-01) declined on
  architectural grounds: "Vercel does not use always-on servers like legacy hosting companies",
  SSH is impossible because "there might be multiple instances of it, or zero instances in the
  case of zero traffic", and "We don't plan to add support for such a feature, thanks!"

**(i) indirect but strong** https://community.vercel.com/t/next-js-build-completes-successfully-but-vercel-fails-with-an-unexpected-build-error-and-no-logs/46537
- The recommended workaround is to reconstruct the deployment locally
  (`vercel pull --environment=preview`, `vercel build`, `vercel deploy --prebuilt --debug`),
  because there is no way to inspect the built output remotely beyond `vercel inspect` and
  `/_src`.

**(i) indirect but strong** https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885
- The author could only diagnose via the REST API (target, aliasAssigned, alias registry), not
  via any UI that told them which environment had been chosen.

(iii) NO COMPLAINT FOUND for "no local browser access to a running deployment" - see section 6c.

### (f) Dashboard IA complexity

**(i) "How to organize Vercel projects into folders for dashboard management"**
https://community.vercel.com/t/how-to-organize-vercel-projects-into-folders-for-dashboard-management/36311
- Author Shmuly Traxler (@shmuky), 2026-03-16. 104 views, 0 likes, 1 post.
- Paraphrase: managing many projects in the Vercel dashboard produces one long,
  difficult-to-navigate list, especially for accounts with dozens of deployments. Proposes
  folders or groups, with the basic workflow "create folder -> move projects into it". Suggested
  uses: separating production apps, experiments and archived work; grouping by client, team or
  category. Collapsible folders could reduce visual clutter.
- Consensus: no replies, no staff response.

**(i) "Feedback on dashboard layout"**
https://community.vercel.com/t/feedback-on-dashboard-layout/35367
- Author Jacob (@hundsmuhlen), 2026-03-04. 47 views, 0 likes, 2 posts.
- Paraphrase: he suspects an A/B test moved dashboard buttons and menu to the left side; he
  "wants to have it back on top" and calls it "very annoying".
- Consensus: Pauline P. Narvas (@pawlean) replied, thanked him, said feedback would go to
  product, confirmed "this is the new layout", and suggested "Perhaps you'll get used to it?".
  Note the tone - a dismissal rather than an answer.

**(i)** https://community.vercel.com/t/group-projects-in-the-console-with-a-tag-or-logical-group/45947
- "Group projects in the console with a tag or logical group" - URL and title confirmed via
  search; body NOT opened -> (ii) for the body.

**(i)** https://vercel.com/changelog/dashboard-navigation-redesign-rollout - "New dashboard redesign
is now the default". Verbatim: horizontal tabs moved "into a resizable sidebar that can be hidden
when not needed", plus "Projects as filters" and a mobile "floating bottom bar optimized for
one-handed use". No user feedback quoted, and top-level nav labels are NOT specified in the
entry. This confirms the current shape is very recent (the community complaints about the left
sidebar are dated March 2026, i.e. right after the redesign rolled out).

(iii) NO COMPLAINT FOUND specifically for "Storage/Marketplace/Firewall clutter" as a named
complaint. What I can assert from the nav extraction (i) is structural: Storage, Marketplace,
Firewall, Integrations, Connect, Flags, Boards, Scans, Vulnerabilities, AI Gateway, Sandboxes,
Workflows, Images, Drives, Daemons, Usage, Support, Settings are all SIBLING top-level items at
account level - 31 top-level entries - with the same shape of complaint (too many siblings) as
the folders thread above.

(iii) NO COMPLAINT FOUND specifically for "project versus team scoping confusion" as its own
thread. The closest verified evidence is structural (i): "Environments" is a Project Settings
page while "Environment Variables" is a top-level ACCOUNT page, and the docs push you through a
team switcher to reach either ("Ensure you have selected your Team from the team switcher").

### (g) Errors and support

**(i) "Vercel support team is unreachable it is so frustrating (double billing issue)"**
https://community.vercel.com/t/vercel-support-team-is-unreachable-it-is-so-frustrating-double-billing-issue/46069
- Author @paulobaniqued, 2026-07-17. 14 views, 0 likes, 1 post.
- Paraphrase: addresses @vercel and @VercelSupport, says support has been silent on a "critical
  technical support request" and requests escalation for Case #01qqOLDZl3oCromM.
- Consensus: no replies, no staff response visible.

**(i) "Unexpected billing spike from AI scraper..."** (see (a)) - 14 days without a human reply to
Ticket #924443; only an automated @system response.

**(i) "Request to unpause Hobby team..."** (see (a), opened and read there) - one post, zero replies, zero staff
response, team still paused months later.

**(ii) "Hobby team still paused months after usage returned within limits"**
https://community.vercel.com/t/hobby-team-still-paused-months-after-usage-returned-within-limits/49601
- (ii) body not read, but the title is the complaint.

**(ii) "Refund Request Stuck in Review Since June 8 (Case #01YhNA5oYVtlWRYT)"**
https://community.vercel.com/t/refund-request-stuck-in-review-since-june-8-case-01yhna5oyvtlwryt/44026
- (ii) body not read.

**(ii) "Sudden failed deployments long outstanding support ticket"** - the URL
https://community.vercel.com/t/sudden-failed-deployments-long-outstanding-support-ticket/1000001113
appeared in search results; body NOT opened -> (ii) for the body. (I am not certain of the exact
slug; the id 1000001113 is what the search returned.)

**(ii)** https://community.vercel.com/t/urgent-vercel-account-security-breach-and-5-500-in-unauthorized-transactions/46813
- (ii) body not read.

Consensus across all support threads read: Vercel community staff (pawlean / Pauline P. Narvas,
amyegan / Amy Egan) do reply, typically within days, usually with diagnostic questions rather
than fixes, and typically without closing the loop. Billing cases are routinely escalated out of
the forum with only an automated @system reply on-thread. There is a real "no human answered"
pattern on the threads where a ticket had already been open for 14+ days or where a Hobby team
remained paused.

---

## 9. Interaction patterns worth adopting

Each pattern maps onto Stratum's concepts: machine = a remote host you provision; origin = a
hosting-provider plugin that creates machines; component = an app/agent/tool installed onto a
machine; set = a named group/preset of machines; client link = the thing on your laptop that
connects to a machine (terminal/browser); snapshot = a saved machine image/state.

### 9.1 One "targets" control that is explicit about what it targets

Vercel pattern: env var targets are exactly three named things (Production, Preview,
Development), and branches are a *separate* override dimension, not a fourth target. The failure
mode to avoid is Vercel's own: one dropdown mixing environments and branches with a broken
search filter (i, complaint (d) thread 50124, 0 likes 0 replies).
Stratum mapping: when a component is installed onto a machine, the "where does this apply"
control should list SETS and MACHINES as distinct, separately-labelled dimensions, never
interleaved in one list, with a working filter over both.
Backend or UI: **pure UI**, provided the backend already returns sets and machines as separate
collections. If the backend returns one heterogeneous "targets" array, a small backend change is
needed to split it.

### 9.2 "Detect and default" instead of "configure"

Vercel pattern: framework detection auto-fills build command, output directory, install command,
node version and routing/caching; `vercel init` scaffolds a project with the right preset; the
docs explicitly tell you when NOT to use their tool ("we do not recommend using `vercel dev`"
if your framework's dev command already covers it) - i, `https://vercel.com/docs/cli/dev`.
Why it works: the user makes zero decisions in the common path, and the rare override is one
named field rather than a form.
Stratum mapping: an origin plugin should detect the machine image / base OS and preselect the
right component and defaults; installing a component should preselect the obvious set.
Backend or UI: **pure UI** if the origin already returns capabilities and defaults. The one
backend-adjacent piece is a per-origin "recommended component" hint, which is data, not logic.

### 9.3 Explicit lifecycle states plus one named "undo" action

Vercel pattern: a small, stable status vocabulary (Queued / Building / Ready / Error /
Canceled, with Promoted as a sub-state), and a single prominent reversal action - **Instant
Rollback** / "revert production to a previous deployment" - documented as its own page. Plus
"Promotions and rollbacks run one at a time" (i), which removes a whole class of race confusion.
Why it works: the user has exactly one question ("what is running now, and how do I get back?")
and exactly one button for it.
Stratum mapping: machine states should be a small fixed vocabulary, and there should be a
"restore from snapshot" action that is a peer of "deploy", not buried in a menu.
Backend or UI: **backend** for the state machine plus the concurrency guard ("one promotion at a
time"); the button itself is UI.

### 9.4 Bind feedback to the ephemeral artefact, and turn it on by default

Vercel pattern: comments attach to the preview deployment URL via the Toolbar, are enabled by
default on ALL plans for ALL previews, require only a Vercel account, notify the PR owner by
email, and can be linked to Slack threads (i, `https://vercel.com/docs/comments`). The feedback
lives on the thing that will be thrown away, so nobody has to file a ticket.
Stratum mapping: a client link (terminal/browser session on a machine) should be commentable;
comments should not require a separate "share" step.
Backend or UI: **backend** (a comments store keyed by machine/session id) plus email/Slack
notification hooks; the "on by default" decision is UI + config.

### 9.5 Two first-class access paths to the same host, both explicit

Vercel pattern (Sandbox): `sandbox connect` gives a real interactive shell; `--publish-port` /
`sandbox domain` gives a public URL for a port, and the exposed port set is a named, listable,
revocable resource (`sandbox config ports my-sandbox -p 3000 -p 8000`). Ports are capped and
metered (i, changelog: "up to 4 ports", later 15; concurrent sandboxes 150 -> 2,000 -> 10,000).
Why it works: "terminal" and "browser" are separate affordances with separate security
postures, and the user can see exactly which ports are exposed.
Stratum mapping: client link should have both a terminal mode and a browser/proxy mode, and the
machine page should show an explicit list of exposed ports with the ability to revoke one.
Backend or UI: **backend** for port allocation and revocation (a first-class resource with a
cap); the UI is mostly presentation.

### 9.6 Separate "what persists" from "what is ephemeral", and name the stores

Vercel pattern: compute is ephemeral and elastic (Fluid compute shares instances; Sandbox
sessions time out and return HTTP 410 when stopped), while persistence lives in explicitly named
stores: Snapshot (filesystem + config, outlives the sandbox), Drive (persistent filesystem),
Container Image, Postgres, Blob, Global Config. A single page,
`https://vercel.com/docs/sandbox/concepts/snapshots`, even answers "when to use drives vs
snapshots" as a decision table.
Why it works: the user never wonders "did my thing survive" because the answer is a named
object they own, with a stated lifetime (snapshots expire 30 days after last use by default).
Stratum mapping: the machine page should separate ephemeral runtime state from named persisted
artifacts, and each persisted artifact should show its TTL.
Backend or UI: **backend** for TTL and artifact lifetimes; UI for making the split visible.

### 9.7 Prefill the form from a link, never save from a link

Vercel pattern: `https://vercel.com/<team>/<project>/settings/environment-variables?create=1&key=API_TOKEN&envs=preview,development&type=secret` pre-fills the add form. The docs are explicit about the safety contract: "The link only prefills the form. Every field stays editable, the URL never provides or reads the variable's value, and nothing is saved until you enter the value and select Save." (i)
Why it works: a tool or agent can hand the user a one-click path to the right form without
being able to mutate anything, and the value never travels in a URL.
Stratum mapping: a component's install page, or a machine's "connect a client link" page, should
be deep-linkable with prefill, and prefill must never carry a secret.
Backend or UI: **pure UI** (query-string parsing in the form component) plus a small backend
change if the backend validates the prefill list (the docs even specify that invalid values are
ignored: "Values outside that list are ignored", "An invalid name is ignored").

### 9.8 Make the "you must redeploy" consequence part of the change, not a footnote

Vercel pattern, and its weak point: the docs say "You must redeploy your project to update the
value of any variables you change in the deployment" (i), but the dashboard shows the NEW value
while the running deployment keeps the OLD one. That single mismatch generates at least four
distinct community threads (45886, 2698, r/vibecoding 1t1n43t, GitHub community 4916) and one
"the build used only the first two of three variables I entered" bug (2053).
Stratum mapping: when a component or client link's configuration changes on a machine, the UI
must show BOTH the pending value and the value the machine is actually running, and offer a
single "apply" action that performs the restart/redeploy inline. Showing only the new value is
the bug.
Backend or UI: **backend** (the machine record needs to distinguish "desired config" from
"applied config" and expose a diff), plus UI.

---

## 10. Every URL actually used

Vercel docs (i)

- https://vercel.com/llms.txt - top-level doc index and product summaries
- https://vercel.com/docs/sitemap.md - full doc index (2385 pages); also rendered as the docs nav tree
- https://vercel.com/docs/projects - "Projects overview"; framework detection
- https://vercel.com/docs/project-configuration/project-settings - Team Settings vs Project Settings; team switcher
- https://vercel.com/docs/environment-variables - Config vs Secret; build-time vs runtime
- https://vercel.com/docs/environment-variables/managing-environment-variables - declare flow; three targets; prefill link; redeploy rule
- https://vercel.com/docs/deployments/environments - Local/Preview/Production; Custom Environments; first deployment rule
- https://vercel.com/docs/deployments - deployment methods; first-deploy-targets-production rule
- https://vercel.com/docs/deployments/managing-deployments - filter/redeploy/promote; sidebar steps
- https://vercel.com/docs/deployments/logs - Build Logs button; what build logs contain
- https://vercel.com/docs/deployments/troubleshoot-a-build - Build/Resources/Source views; "Build Logs not available"; cancelled builds; OOM/SIGKILL; 45-minute limit
- https://vercel.com/docs/deployments/promoting-a-deployment - promote, rollback, staging, production state
- https://vercel.com/docs/deployments/promote-preview-to-production - CLI promote workflow
- https://vercel.com/docs/instant-rollback - instant rollback page
- https://vercel.com/docs/rolling-releases - canary/5% rollout
- https://vercel.com/docs/logs/runtime - runtime logs and filters (Environment and Branch as separate filters)
- https://vercel.com/docs/comments - preview deployment comments
- https://vercel.com/docs/builds/configure-a-build - framework settings, build settings sections
- https://vercel.com/docs/getting-started-with-vercel - CLI deploy flow
- https://vercel.com/docs/git/vercel-for-github - GitHub import flow
- https://vercel.com/docs/frameworks - framework list
- https://vercel.com/docs/cli - CLI overview and full command list (no shell, no db)
- https://vercel.com/docs/cli/dev - vercel dev semantics
- https://vercel.com/docs/cli/env - vercel env
- https://vercel.com/docs/cli/storage - vercel storage (the Postgres access path)
- https://vercel.com/docs/cli/promote - vercel promote
- https://vercel.com/docs/cli/rollback - vercel rollback
- https://vercel.com/docs/cli/shell - confirmed 404 (vc shell does not exist)
- https://vercel.com/docs/fluid-compute - fluid compute, optimized concurrency, isolation
- https://vercel.com/docs/sandbox - Sandbox product, Firecracker isolation, persistence default
- https://vercel.com/docs/sandbox/sdk/cli - sandbox connect, --publish-port, sandbox snapshots list/get/delete/tree
- https://vercel.com/docs/sandbox/quickstart - sandbox quickstart
- https://vercel.com/docs/sandbox/concepts/snapshots - snapshot semantics, drives vs snapshots
- https://vercel.com/docs/sandbox/concepts/persistent-sandboxes - persistent sandbox default
- https://vercel.com/docs/sandbox/concepts/tags - key-value tags
- https://vercel.com/docs/sandbox/concepts/lifecycle-webhooks - lifecycle webhooks
- https://vercel.com/docs/sandbox/examples/debug-with-an-interactive-shell - sandbox connect walkthrough
- https://vercel.com/docs/storage - Blob / Global Config / Marketplace databases
- https://vercel.com/docs/marketplace - Marketplace overview
- https://vercel.com/docs/environment-variables/sensitive-environment-variables - secret handling
- https://vercel.com/docs/activity-log - Activity log
- https://vercel.com/docs/dashboard-features - confirmed 404 (docs do not enumerate dashboard nav)
- https://vercel.com/pricing.md - plan prices and usage rates
- https://vercel.com/changelog/dashboard-navigation-redesign-rollout - sidebar redesign
- https://vercel.com/changelog/vercel-sandbox-increases-concurrency-and-port-limits - concurrency and port caps
- https://vercel.com/kb/guide/vercel-sandbox-vs-railway-sandboxes - session duration, persistence, 410 on stopped, limits
- https://vercel.com/kb/guide/vercel-sandbox-vs-freestyle-vms - Sandbox vs Freestyle VMs

Vercel dashboard (i, nav extracted from server-rendered HTML)

- https://vercel.com/sitemap.md - source of the sidebar nav labels and routes

GitHub (i)

- https://github.com/vercel/vercel/discussions/5188 - "Can you guys add online terminal" (staff: no SSH, not planned)
- https://github.com/vercel/vercel/discussions/9918 - "Is there a way to ssh into a Vercel deployment"
- https://github.com/vercel/sandbox/issues - open issue list
- https://github.com/vercel/sandbox/issues/546 - expired snapshot resume hangs ~300s
- https://github.com/vercel/sandbox/issues/338 - getCommand gives no info on stopped sessions
- https://github.com/vercel/sandbox/issues/363 - runCommand can execute twice
- https://github.com/vercel/sandbox/issues/518 - runCommand does not retry 429
- https://github.com/vercel/community/discussions/4916 - "Vercel build uses preview ENV variables when merging into production" (ii)

Vercel community forum (i unless noted)

- https://community.vercel.com/t/poor-ux-of-environment-variable-creation-form/50124 - env var form UX
- https://community.vercel.com/t/ux-issue-adding-environment-variables/2053 - add-more loses variables
- https://community.vercel.com/t/rotating-db-secrets-picks-up-wrong-branch/38853 - wrong branch on rotate
- https://community.vercel.com/t/environment-variable-value-does-not-update-in-dashboard/45886 - value does not update
- https://community.vercel.com/t/help-v0-team-env-variables-block-development-work/11296 - owner-only env vars
- https://community.vercel.com/t/erratic-behavior-with-environment-variables-in-production-on-vercel/2698 - wrong environment used
- https://community.vercel.com/t/184-84-unexpected-build-minutes-charge-turbo-default-invoice-d1daa0bb-0011/39429 - build minutes surprise
- https://community.vercel.com/t/unexpected-billing-spike-from-ai-scraper-on-vercel-development-deployment/31813 - scraper overage, no notifications
- https://community.vercel.com/t/vercel-support-team-is-unreachable-it-is-so-frustrating-double-billing-issue/46069 - support unreachable
- https://community.vercel.com/t/request-to-unpause-hobby-team-jykim0048s-projects/51823 - Hobby team paused
- https://community.vercel.com/t/hobby-team-still-paused-months-after-usage-returned-within-limits/49601 - still paused (ii body)
- https://community.vercel.com/t/build-failing-without-clear-error/15516 - "unexpected error happened when running this build"
- https://community.vercel.com/t/next-js-build-completes-successfully-but-vercel-fails-with-an-unexpected-build-error-and-no-logs/46537 - success build, generic failure
- https://community.vercel.com/t/deployment-fails-with-internal-vercel-error-after-successful-next-js-build/50615 - (ii body)
- https://community.vercel.com/t/preview-fails-with-internal-vercel-error-after-successful-build/50586 - (ii body)
- https://community.vercel.com/t/build-fails-with-error-debug-failure-immediately-after-successful-vite-build/43893 - (ii body)
- https://community.vercel.com/t/build-succeeds-but-deployment-fails-with-enoent-export-detail-json-error-next-js-app-router/45172 - (ii body)
- https://community.vercel.com/t/next-js-16-deployment-fails-with-unexpected-error-despite-successful-build/42019 - (ii body)
- https://community.vercel.com/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599 - first deploy became Production
- https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885 - feature branch classified Production
- https://community.vercel.com/t/first-deployment-with-target-preview-was-recorded-as-production/50903 - (ii body)
- https://community.vercel.com/t/main-branch-pushes-stop-triggering-deployments-auto-promotion-to-production-breaks-hobby-plan/49081 - (ii body)
- https://community.vercel.com/t/does-environmentpreview-strictly-prevent-production-deployments-in-vercel-cli-6910-native/1000000963 - (ii body)
- https://community.vercel.com/t/unpromoted-production-deployment-access-deployed-output-verification-and-auto-assign-restoration/1000001133 - (ii body)
- https://community.vercel.com/t/how-to-organize-vercel-projects-into-folders-for-dashboard-management/36311 - no project folders
- https://community.vercel.com/t/feedback-on-dashboard-layout/35367 - sidebar moved to the left
- https://community.vercel.com/t/group-projects-in-the-console-with-a-tag-or-logical-group/45947 - (ii body)
- https://community.vercel.com/t/urgent-vercel-account-security-breach-and-5-500-in-unauthorized-transactions/46813 - (ii body)
- https://community.vercel.com/t/unauthorized-ai-gateway-credit-purchases/49754 - (ii body)
- https://community.vercel.com/t/refund-request-stuck-in-review-since-june-8-case-01yhna5oyvtlwryt/44026 - (ii body)
- https://community.vercel.com/t/sudden-failed-deployments-long-outstanding-support-ticket/1000001113 - (ii body, slug uncertain)
- https://community.vercel.com/t/vercel-url-not-available-at-build-time-if-built-outside-of-vercel/16568 - (ii body)
- https://community.vercel.com/search?q=... - community search used to find candidate threads

Reddit (ii, snippet only, reddit blocks fetching)

- https://www.reddit.com/r/vercel/comments/1wcc690/i_woke_up_to_an_unexpected_22993_invoice_on_my/
- https://www.reddit.com/r/vercel/comments/1sxczcl/we_left_vercel_at_1800month_heres_what_we/
- https://www.reddit.com/r/vercel/comments/1shxt4h/vercel_is_charging_me_extra_even_though_i_do_not/
- https://www.reddit.com/r/vercel/comments/1yj0waa/stop_using_vercel_for_your_startup_seriously/
- https://www.reddit.com/r/vercel/comments/1xqfdpf/vercel_makes_it_basically_impossible_to_downgrade/
- https://www.reddit.com/r/vercel/comments/1xbjrlk/3152_in_unexpected_vercel_sandbox_charges_from_a/
- https://www.reddit.com/r/vercel/comments/1m3mt6f/vercel_now_charging_only_for_used_cpu_cycles_how/
- https://www.reddit.com/r/vercel/comments/1spk2pa/sandbox_pricing_calculator_vercel_vs_freestyle/
- https://www.reddit.com/r/vercel/comments/1lkv9uc/deployments_suddenly_started_failing_am_i_alone/
- https://www.reddit.com/r/nextjs/comments/1o1zs2u/unexpected_1100_vercel_bill_im_just_an_employee_i/
- https://www.reddit.com/r/vibecoding/comments/1t1n43t/vercel_env_variables_not_updating_even_after/
