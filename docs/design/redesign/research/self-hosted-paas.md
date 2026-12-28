# Competitive research: self-hosted PaaS (Coolify, Dokploy, CapRover)

Date: 2026-12-23. Scope: UX and IA patterns only, for the stratum redesign.
Target concepts: machine, origin, component, set, client link, snapshot.

## How this was researched, and what could not be read

- First-party: product docs, docs site navigation trees, and the actual frontend
  source of each product, read via the GitHub API (not just screenshots).
- Community: GitHub issues and discussions, read directly. Reddit and Hacker News
  threads were found via web search, but **Reddit blocks fetching from this
  environment** (403 on reddit.com, old.reddit.com, the .json API, and the
  r.jina.ai text proxy). Every Reddit quotation below therefore comes from a
  search-engine summary of the thread, not from the thread itself. Reddit URLs are
  listed at the end but are marked "snippet only". Where no complaint could be
  found for a sub-question, it says so.
- Scores: GitHub reactions and upvotes are given where visible. "score not
  visible" is stated where the page did not expose a number.

Grounding for the concept mapping is the repo's own design docs:
`docs/design/accounts-and-origins.md`, `docs/design/stacks.md`,
`docs/design/implemented/client-links.md`, `docs/design/implemented/snapshots.md`,
`docs/design/implemented/components.md`, `docs/design/implemented/fleet.md`.

---

# 1. Coolify

## 1.0 Top-level navigation (raw material for IA comparison)

Source of truth is the source file, not a screenshot:
`resources/views/components/navbar.blade.php` on `main` (the v4/v5 shell). The
menu is three labelled groups, each entry a `['label', 'icon', 'href', 'active']`
row.

Group "Workspace":
- Dashboard
- Projects
- Monitoring (submenu: Analytics, Metrics, Security)
- Terminal

Group "Infrastructure":
- Servers
- Integrations (submenu: Sources, Destinations, Registries, Storage)
- Shared Variables (submenu: Overview, Team, Projects, Environments, Servers)

Group "Manage":
- Team (submenu: General, Members, Audit log, Image Scanning, Admin View, Danger Zone)
- Notifications (submenu: Email, Discord, Telegram, Slack, Pushover, Webhook)
- Keys & Tokens (submenu: Private Keys, API Tokens, Cloud Tokens, Integration Tokens, Cloud-Init Scripts)
- Subscription
- Tags
- Settings (submenu: General, Advanced, Updates, Image Scanning, Authentication, Email, Backup, and further entries)

Notes for the IA comparison:
- The groups are about *actor and surface*, not about *what you manage*. A
  "machine" (their "Server") lives under Infrastructure; an app lives under
  Projects; a shared config lives under Shared Variables. There is no single
  place that lists "everything running".
- v5 (in the repo at `docs/v5/ui/resources/js/v5/components/app-navbar.tsx`)
  flattens this to a top bar with a project `<Select>` and an environment
  `<Select>`, plus a Dashboard link. That is a move from menu-tree to
  context-switchers.
- Per-application settings is a *third* nav layer, a right-hand settings
  sidebar, not a route.

## 1.1 What works well

Navigation structure
- Context is explicit in the URL and in breadcrumbs: project -> environment ->
  resource. The v5 top bar makes the current project and environment visible as
  selects rather than making the user remember them.
- A global search exists in the shell (`hasPageSearch` in
  `resources/views/components/navbar.blade.php`); users still ask for a Cmd-K
  command palette, which means the existing search is not good enough.

Onboarding
- There is a real onboarding flow in the code: `resources/views/livewire/boarding/`
  with `boarding-progress.blade.php` and `boarding-step.blade.php` components.
  A checklist/progress model exists.
- `docs/screenshots` lists 15 named screens, and the first four are the mental
  model: Dashboard, Applications, One-click databases, One-click services.

Terminology
- Consistent and mostly plain: Application, Service, Database, Environment,
  Project, Server, Resource, Deployment. "Resource" is the umbrella word for
  applications, databases and services.
- The noun for a hosted app is "Application", not "app" and not "service".
  "Service" specifically means a one-click Compose-based add-on. That
  distinction is load-bearing and is documented.

Error handling and empty states
- `resources/views/components/error-page.blade.php`, `empty.blade.php`,
  `configuration-warning.blade.php`, `environment-variable-warning.blade.php`,
  `domain-conflict-modal.blade.php`, `api-disabled-callout.blade.php` are
  dedicated components. Warnings are surfaced as components in the resource
  context rather than as generic toasts.
- `resources/js/livewire-request-failure.js` exists, so failed Livewire
  requests have a dedicated handler rather than a silent no-op.
- Healthcheck is a first-class per-resource page (HTTP or command based), so
  "is this actually up" is a product concept, not a log grep.

Install vs configure (explicit ask)
- Install: the creation screen is a *source chooser*. From the docs screenshots
  and the apps docs, the options are one-click service, one-click database,
  public repository (Dockerfile or Compose), Dockerfile, Docker Compose file.
  The choice of what you are installing is the creation decision.
- Configure: after creation, a stable right-hand settings sidebar with named
  tabs: General, Domains, Advanced, Swarm, Environment Variables, Persistent
  Storage, Deployment Logs, Runtime Logs, Git Source, Servers, Scheduled Tasks,
  Webhooks, Preview Deployments, Healthcheck, Rollback, Resource Limits,
  Resource Operations, Metrics.
- Environment variables are split three ways, and the split is the most
  important thing Coolify does for the designer: build-time vs runtime
  (advanced toggle), production vs preview (per environment), and a
  "Developer view" vs "Deployment view" toggle so the same variable list is
  readable two ways (discussion #12313 asks for this split).

Persistent vs temporary (explicit ask)
- Yes, Coolify has a real ephemeral model: **Preview Deployments**. A PR
  webhook queues a preview deployment that runs as a *separate container* named
  `<uuid>-pr-<id>`, so it is disposed of with the PR. See
  `docs/applications/deployments/preview-deployments`.
- It also has environment branching (an environment can be cloned), which is the
  second axis of the same idea.
- Separately, "Persistent Storage" is about data durability (volumes, dirs,
  files) rather than environment lifetime. The two meanings of "persistent" are
  NOT the same and Coolify keeps them in separate UI places.

Operational status (explicit ask)
- Dashboard shows recent deployments. Per resource: Deployment Logs (historical
  release activity and build output), Runtime Logs (live container output),
  Healthcheck, Rollback, Metrics.
- Notifications fan out to six channels (Email, Discord, Telegram, Slack,
  Pushover, Webhook). Audit log exists under Team.
- A `deploying-indicator` component exists in the shell.

Decision reduction (explicit ask)
- One-click service catalog and one-click database catalog (Compose templates
  and DB images with sane defaults).
- **Shared Variables** is the strongest idea in any of the three products: one
  variable can be scoped to Team, a Project, an Environment, or a Server, and
  is defined once. It is exactly a "set" applied to machines.
- Tags group resources; Canvas view gives a graphical layout.

## 1.2 What does not work well (with evidence)

A. Too many clicks to reach configuration.
- Complaint, verbatim: "You need to navigate between 2-3 pages before actually
  arriving at the configuration for any given service." Also: "The dashboard
  barely displays any information" and there are no service-level
  start/stop/restart actions on it.
- URL: https://github.com/coollabsio/coolify/discussions/2508
- Consensus: strong. The original post has ~64 reactions (34 thumbs up, 24
  heart, 6 rocket; the numeric score is not exposed by the fetch). Individual
  comment reactions: 6 for "sort by", 4 for server stats, 4 for "I have to
  click three times before I get to the instance screen", 4 for a Cmd-K
  palette, 2 for quick-switch, 1 for service status on the dashboard.
  Maintainer replied that it was "more of a feature request for the maintainers"
  and had no time to contribute. Maintainers never responded in the thread.

B. Breadcrumbs are not a resource switcher.
- Complaint: the breadcrumb dropdown is confusing; the project switch is
  useless; the third breadcrumb is resource-specific and does not act as a
  resource switcher.
- URL: https://github.com/coollabsio/coolify/discussions/2508 (2 reactions)
- Consensus: mild but specific and actionable.

C. Small text and low contrast.
- Complaint, v4.3 thread: page size stuck at 10 and description/caption text
  "really hard to read", especially in dark mode. "texts are 11px it's like
  very small. 13px min would be better." Wants configurable font size.
  Another: texts "pretty small and hard to read." After the redesign shipped:
  "not enough contrast so all the elements kind of just blend together."
- URL: https://github.com/coollabsio/coolify/discussions/11195
- Consensus: the most common theme in the thread. The 11px comment has 8
  upvotes; the contrast complaint has 4 reactions; two more users report
  unreadable text. Maintainer added a page-size option in v4.3.6, but did not
  address font size.

D. Pagination hides the fleet.
- Complaint: default page size 10 means "where are my resources?!"; a grid view
  showing 10 items at 4 per row looks odd; users want "show them all".
- URL: https://github.com/coollabsio/coolify/discussions/11195
- Consensus: several independent comments. Partially fixed in v4.3.6.

E. Environment variable model is genuinely confusing and the docs do not fix it.
- Complaint: the confusion is between a project environment and a resource's
  production vs preview environment variables. Preview variables "never pulled /
  set the environment variables that I defined under the preview deployment
  environment variables", so the app had no env and the container restart-looped
  on a failed healthcheck. Moving them to production fixed it.
- Maintainer answer, verbatim: "The env tab naming has nothing to do with the
  project environment naming" and "inside each environment will be prod and
  preview env for normal deployment and pr deployment".
- URL: https://github.com/coollabsio/coolify/issues/7441
- Consensus: issue closed **not planned** on 2025-12-06. 1 eye reaction on the
  issue, 1 thumbs up on the explanatory comment. The complaint is that the
  naming itself is the bug, and the fix proposed by users was documentation,
  which the maintainers argued already existed.
- Related: https://github.com/coollabsio/coolify/discussions/12313 asks to keep
  build/runtime settings in a Developer view so copy/paste carries them over.

F. Rollback is buried, unidentified, and unretentioned.
- Complaint, verbatim: rollback shows only SHAs, and "the SHA is not that
  helpful"; there is no way to prune old images in one click; "'Rollback'
  actions are currently under 'Configuration' tab, yet there is no rollback
  config there at all"; no control for how many images to keep for instant
  rollback.
- URL: https://github.com/coollabsio/coolify/discussions/3266
- Consensus: 7 upvotes on the original request, 3 on the follow-up, 2 on the
  second follow-up. The author noted in June 2025 that "Looks like no one has
  looked at this issue" after ~9 months. It was called "Very UI simple fix,
  imho. But big UX improvement."
- Corroborating: users ask on Reddit "How do you rollback?" meaning they
  cannot find it. https://www.reddit.com/r/coolify/comments/1sllsjx/how_do_you_rollback
  (snippet only; score not visible).

G. Compose services are missing standard actions.
- Complaint: Docker Compose services have no "Redeploy" button; only
  restart / pull-latest / stop remain, and Redeploy hides inside an Actions
  dropdown. Another user could not find the Deployment tab.
- URL: https://github.com/coollabsio/coolify/discussions/11195
- Consensus: two independent reports, no maintainer objection.

H. Ambiguous action naming.
- Complaint: "Redeploy all" under tags is ambiguous, "it means restart? or
  redeploy".
- URL: https://github.com/coollabsio/coolify/discussions/11195

I. Volume lifecycle can silently destroy data.
- Complaints: "Persistent Storage rebuilding creating a new volume everytime it
  restarts causing loss in data"; "Volumes get delete when stopping a service if
  'Delete Unused Volumes' is activated"; "Database volumes deleted during
  container restart when Docker cleanup is enabled"; a compose app whose
  `coolify.json` "plans destructive deletion of Compose-parsed volumes and bind
  mounts on every push".
- URLs: https://github.com/coollabsio/coolify/issues/5099,
  https://github.com/coollabsio/coolify/issues/6112,
  https://github.com/coollabsio/coolify/issues/6316,
  https://github.com/coollabsio/coolify/issues/5343,
  https://github.com/coollabsio/coolify/issues/9796,
  https://github.com/coollabsio/coolify/issues/12852
- Consensus: several independent reports of the same class of failure. The UX
  lesson is that a volume-lifetime policy is invisible until it destroys data.

J. Chasing the latest image is a real product requirement.
- Complaint about Dokploy, credited as the reason to switch away: the deciding
  feature was Coolify's "force 'pull latest images' button", a "convenient way
  to update any app", which "was weirdly not available on Dokploy".
- URL: https://news.ycombinator.com/item?id=44922603
- Consensus: one comment plus two replies agreeing on the one-button redeploy.

## 1.3 Interaction patterns worth adopting

1. **Shared Variables at four scopes (Team / Project / Environment / Server).**
   One value, one definition, applied by scope. This is the model for a `set`.
2. **Preview Deployments.** An explicit, named, disposable deployment of the
   same app, addressed by a deterministic name (`<uuid>-pr-<id>`). The
   ephemeral case is a first-class citizen with its own lifecycle, not a
   checkbox.
3. **Stable per-resource settings sidebar with named tabs.** The creation
   screen decides *what to install*; the settings sidebar decides *how to
   configure it*. The two never mix.
4. **Build-time vs runtime split in the env var editor**, plus a Developer /
   Deployment view toggle.
5. **Healthcheck as a per-resource page**, not a log grep.
6. **Global search / command palette** over everything, with jump-to-resource.
7. **Notifications with six channels** and an audit log for changes.
8. **Tags** as a lightweight grouping axis that is orthogonal to the hierarchy.
9. **Explicit, named retention on rollback**, and rollback placed next to
   deployments rather than under Configuration (the fix to complaint F).

## 1.4 Mapping onto stratum concepts

| stratum concept | Coolify analogue | Mapping |
|---|---|---|
| machine | Server (under Infrastructure) | 1:1. Coolify's server is the SSH target that runs workloads. |
| origin | Servers + Integrations/Sources + Destinations | Closest: Coolify has "Sources" (Git) and "Destinations" (registry, storage, S3). A stratum origin is a *hosting provider* that *creates* machines; Coolify has no such concept - it only connects to servers you already have. This is a gap Coolify does not cover, so there is no Coolify pattern to copy for provisioning. |
| component | Application / Service / Database (all "Resources") | 1:1 with a resource. Coolify calls it a resource and a service is a subtype. Note Coolify's "Service" means a Compose-template add-on, not a stratum component. |
| set | Shared Variables (scoped Team/Project/Environment/Server) + Tags + one-click service templates | Closest match in all three products. Coolify scopes *config* to a set; stratum's `set`/`stack` scopes *membership*. Coolify has no membership-preset. |
| client link | Terminal (top-level nav item) + per-resource Webhooks | Coolify's Terminal is a server-level browser terminal. stratum's client link is a registered client record on a machine, and `status` already renders a LINKS column. Coolify has no link health concept; Dokploy and CapRover do not either. |
| snapshot | Rollback (previous images) + Preview Deployments (throwaway) | Rollback is a *previous state of a workload*, not a *machine image*. Coolify has no machine snapshot. Preview Deployments are the closest thing to ephemeral and they are app-scoped, not machine-scoped. |

## 1.5 Backend change or pure UI

- Shared Variables at four scopes -> **backend**. Needs a scoped-variable
  store and a resolution order per machine. Note that stratum already has
  component defaults < `components/<name>/config.toml` < machine `overrides`;
  a set level would slot in as another layer in that merge chain. `docs/design/implemented/fleet.md` documents the current merge order.
- Preview Deployments / ephemeral -> **backend**. Needs machine create-from-snapshot, teardown, and a lifecycle label. `docs/design/implemented/snapshots.md` records that `restore` is absent on purpose and that creating a machine from a snapshot stays declarative through `origin_settings.snapshot`, and that `status --wide` exposes `origin_caps` so snapshot-capable origins are visible.
- Settings sidebar with named tabs -> **pure UI**, given the existing APIs.
- Build-time vs runtime env split -> **backend** if the two sets are stored
  separately; **pure UI** if it is a filter over one store with a type flag.
- Healthcheck page -> **backend** (needs a stored check plus a polled result
  per machine or component). `status --wide` already has the shape of this.
- Command palette -> **pure UI** (client-side search over existing list APIs).
- Notifications -> **backend** (sender). Audit log -> **backend** (store).
- Tags -> **backend** (tag store on machine and component). Already partially
  present in stratum.
- Rollback retention + placement -> **backend** for retention counting;
  **pure UI** for placement.

---

# 2. Dokploy

## 2.0 Top-level navigation (raw material for IA comparison)

Source: `apps/dokploy/src/components/layouts/header.tsx` on `canary` (the v2
UI). The primary nav is a three-item array:

- Projects
- Infrastructure
- Settings

Plus, in the same header: a search button (`aria-label="Search"`, backed by
`apps/dokploy/src/components/dashboard/search-command.tsx`), an organization
switcher ("Organizations", with a default-org star), and an account menu.
Routes in `apps/dokploy/src/routes/_app/`: `deployments.tsx`, `infrastructure/`,
`project/`, `projects.tsx`, `settings/`.

Notes:
- This is the smallest top-level nav of the three products. Everything else is
  reached through a project, and within a service through tabs.
- Older Dokploy had a wider sidebar (Dashboard, Projects, Templates,
  Monitoring, Docker, Settings). The v2 rewrite collapsed it. I did not read
  the v1 sidebar source directly, so treat the old list as unverified.

## 2.1 What works well

Navigation structure
- Three top-level items is the whole global IA. A new service is found inside a
  project; a server is found under Infrastructure; settings under Settings.
- The header explicitly notes "Pages put their own context (breadcrumb, view
  tabs) in the header row instead of a second bar", i.e. context is local,
  not global.

Onboarding
- `apps/dokploy/src/routes/onboarding.tsx` and
  `apps/dokploy/src/components/layouts/onboarding-layout.tsx` exist, plus
  `apps/dokploy/src/components/dashboard/onboarding/`.
- The template catalog is the onboarding: 500+ templates at
  https://dokploy.com/templates and https://templates.dokploy.com/, covering
  databases, CMS, analytics and dev tools.

Terminology
- Consistent: Project, Service, Application, Docker Compose, Database,
  Environment, Domain, Deployment, Environment Variable, Terminal, File
  Explorer. Note the env tab is labelled "Environment", not "Environment
  Variables" (Coolify says Environment Variables; Dokploy says Environment).

Error handling and empty states
- `apps/dokploy/src/components/shared/` contains `alert-block.tsx`,
  `error-page.tsx`, `dialog-action.tsx`, `sensitive-action-dialog.tsx`,
  `skipped-domains-toast.tsx`, `tag-filter.tsx`, `view-all-dialog.tsx`,
  `env-autocomplete.ts`.
- `skipped-domains-toast.tsx` is a good pattern: a partially failed operation
  reports exactly which parts were skipped, instead of failing the whole thing
  or silently dropping them.
- `sensitive-action-dialog.tsx` gates destructive actions behind an explicit
  confirm.
- `service-type-icon.tsx` gives every service type a distinct glyph.

Install vs configure (explicit ask)
- Install: a service is created from a template, or as an Application, a Docker
  Compose, or a Database. Templates pre-fill the compose file plus the env var
  set, so "install" is mostly "pick a template and name it".
- Configure: a per-service tab set, exact labels from
  `docs.dokploy.com/docs/core/applications`: General, Environment, Domains,
  Deployments, Logs, Monitoring, Advanced Settings, plus Patches and File
  Explorer.
- Environment variables are one flat editable list with autocomplete
  (`env-autocomplete.ts`) and visibility toggles (`toggle-visibility.tsx`).
  The env editor is the same surface for build and runtime, which is a
  simplification over Coolify and the source of several bugs (below).

Persistent vs temporary (explicit ask)
- Effectively **no**. Every Dokploy service is a long-lived deployment. There is
  no per-PR or per-branch ephemeral environment, and compose services are
  permanent. The closest thing listed in the docs navigation is "Sandboxes"
  under Examples, which I did not verify in detail and would not call an
  ephemeral-environment feature without reading it.
- Persistence is handled at the volume level (volume backups, listed under
  Examples > Volume Backups), not at the environment level.

Operational status (explicit ask)
- Deployments tab (build and deploy logs), Logs tab, Monitoring, and a
  Rollback Settings section inside Deployments.
- Rollback is the best-implemented rollback of the three: enable it under
  Deployments -> Rollback Settings, pick a registry, Save; then every eligible
  deployment in the list gets a "Rollback" button. Each deployment's built
  image is tagged and pushed to the registry, so **any** retained deployment can
  be restored, not just the previous one. Automatic Swarm rollback is separate
  and requires a /health endpoint plus `curl` in the container.
- Terminal and File Explorer are first-class tabs, not bolt-ons.

Decision reduction (explicit ask)
- 500+ template marketplace, templates.dokploy.com, filters by tag.
- Organization switching with a default org.
- Search command palette.

## 2.2 What does not work well (with evidence)

A. Ergonomics gap: no one-click "pull latest images".
- Complaint, verbatim: "Dokploy ergonomics I found just a bit lacking, and
  switched to Coolify instead." Deciding feature: Coolify's force "pull latest
  images" button, a "convenient way to update any app", which "was weirdly not
  available on Dokploy."
- URL: https://news.ycombinator.com/item?id=44922603
- Consensus: the comment's own score is not visible on the page; it has 3
  replies, two of which agree with the one-button redeploy point
  ("you have to literally press just one button to redeploy using the latest
  version of your app", "Or no button auto deploy from main"). Later, Dokploy
  shipped a pull-latest toggle for Compose
  (https://www.bitdoze.com/dokploy-update-docker-compose/), which confirms the
  gap was real and worth closing.

B. Environment variables are the single biggest defect class.
- Complaints, verbatim: "Critical issue with environment variables"
  (#4694); "Environment Variables Not Loaded in Docker Compose (Raw Mode)"
  (#2777); "Dokploy instance env variables override compose env" (#3061);
  "Compose service ignores environment variables" (#726); "Environment
  variables not being set in container" (#385).
- URLs: https://github.com/Dokploy/dokploy/issues/4694,
  https://github.com/Dokploy/dokploy/issues/2777,
  https://github.com/Dokploy/dokploy/issues/3061,
  https://github.com/Dokploy/dokploy/issues/726,
  https://github.com/Dokploy/dokploy/issues/385
- Consensus: five distinct issues on the same subject, with several from
  different users. The root cause is visible in the code: instance-level env,
  compose-level env, and service-level env all exist, and the UI gives one
  flat "Environment" tab with no statement of which one wins. This is the
  single most instructive failure across all three products.

C. Terminal and file management are incomplete for compose.
- Complaints: "Terminal does not show services for Stack/Swarm compose
  deployments" (#2448); "docker terminal dropdown not showing containers for
  application of type 'docker-compose'" (#2683); "Proposal: Improving the
  Terminal Experience" (discussion #3366); "Support browsing and managing files
  in application folders" (#1627); "Feature Request: Integrated File Explorer
  for Easy Container and Volume File Management" (discussion #1260).
- URLs: https://github.com/Dokploy/dokploy/issues/2448,
  https://github.com/Dokploy/dokploy/issues/2683,
  https://github.com/Dokploy/dokploy/discussions/3366,
  https://github.com/Dokploy/dokploy/issues/1627,
  https://github.com/Dokploy/dokploy/discussions/1260
- Consensus: file explorer and terminal were requested repeatedly and are now
  shipped (the repo has `apps/dokploy/src/components/dashboard/file-system/`
  and `shared/terminal-window.tsx`), which is evidence the request was
  consensus and that the gap was real.

D. Templates do not fully configure the service.
- Complaint: "Domains for services created via template" - a template deploys
  without the domains you expected.
- URL: https://github.com/Dokploy/dokploy/issues/216

E. The whole dashboard can wedge into a permanent loading state.
- Complaint, title: "Entire Dokploy dashboard stuck on 'Loading...'".
- URL: https://github.com/Dokploy/dokploy/issues/2264
- Note: no reaction count observed. This is the clearest example of a missing
  degraded/empty state: the UI has no representation for "I cannot load", so it
  spins forever.

F. Rollback was missing for a long time and is opt-in and registry-dependent.
- Complaints: "ability to rollback to a previous deployment" (#2771); "Ability
  to Revert to Older Versions of Deployed Apps in Dokploy" (#827). Both are
  older than the shipped Rollback Settings page, which confirms the gap.
- URLs: https://github.com/Dokploy/dokploy/issues/2771,
  https://github.com/Dokploy/dokploy/issues/827
- Also relevant: rollback requires a registry with credentials, which is a
  hidden prerequisite a user only discovers at the point of need.

G. Cross-product comparisons seen by users (Reddit, snippet only).
- Thread "Dokploy vs Coolify in Production" (r/selfhosted, 1wapo2r), thread
  "Alternatives to Vercel: Coolify, Dokploy, or CapRover?" (1dbmv4d), "Any
  Dokploy or Coolify success stories?" (1l2sszz), "Coolify vs. Dokploy" (r/coolify,
  1rd8cc6), "Coolify vs. Dokploy (or others?)" (1q2wegr).
- I could not read the comment bodies (Reddit blocks this environment), so I
  will not paraphrase them. The search summaries consistently surface the same
  axes: one-click deploy vs compose, env var handling, and rollback.

## 2.3 Interaction patterns worth adopting

1. **Three-item top-level nav.** Context (project, service) is pushed down into
   the page. Smallest IA of the three.
2. **Rollback Settings colocated with Deployments**, with a per-deployment
   Rollback button on every eligible row, and the ability to restore any
   retained deployment, not just the previous one.
3. **Registry-backed image history.** Every deployment's image is tagged and
   pushed, so history survives container replacement.
4. **skipped-domains toast**: report what was *not* applied, by name, when
   part of an operation is rejected.
5. **sensitive-action-dialog**: destructive actions get an explicit typed
   confirm.
6. **Terminal and File Explorer as first-class per-service tabs**, with the
   caveat that they must work for compose stacks, not just single containers.
7. **Search command palette** over projects and services.
8. **Template marketplace with tag filtering** as the primary install path.

## 2.4 Mapping onto stratum concepts

| stratum concept | Dokploy analogue | Mapping |
|---|---|---|
| machine | Infrastructure -> Servers (Dokploy has "Remote Servers", "Deploy Server", "Build Server" as distinct roles) | Dokploy separates **build server** from **deploy server** from **remote server**. That is a real distinction worth stealing: the machine that builds is not the machine that runs. |
| origin | none | Dokploy has no provider plugin that creates servers. Gap. |
| component | Application / Docker Compose / Database (each a "service") | 1:1. Dokploy's "service" is the umbrella word; stratum's "component" is the unit that installs. |
| set | Project (a named group of services) + Templates | Dokploy's Project is a membership set, exactly like stratum's set/stack. Its Templates are the *content* preset. Stack note: `docs/design/stacks.md` already defines `stacks/<name>/stack.toml` with `origin`, `members`, `components` and per-member overrides, and records that today "a preset today is a human repeating component names across N [machines.*] blocks". |
| client link | Terminal (per-service tab) + File Explorer | Terminal is the client-link surface. Dokploy has no link *health* model; stratum already has one (`not_linked`, `present`, `missing`, `unknown` in `docs/design/implemented/client-links.md`) and Dokploy is the product that shows what happens without it. |
| snapshot | Rollback via registry-tagged images | Rollback restores a *workload* image, not a machine image. Dokploy's rollback requires a registry and credentials - a hidden prerequisite. |

## 2.5 Backend change or pure UI

- Three-item top nav -> **pure UI**.
- Rollback under Deployments with per-deployment button -> **backend** for the
  retention store and the image-tag write; **pure UI** for the placement and
  the button.
- Registry-backed history -> **backend**.
- Skipped-parts toast -> **pure UI** if the apply result already reports
  per-item outcomes; **backend** if the apply plan does not.
- Sensitive-action confirm -> **pure UI**.
- Terminal / File Explorer per machine -> **backend** (needs a session proxy to
  the machine). This is the stratum "client link" surface, and stratum already
  writes the record that proves the link exists.
- Build server vs deploy server vs remote server split -> **backend** (role on
  the machine record) plus **pure UI**.
- Template marketplace -> **backend** (a catalog registry) plus UI.
- Env var precedence fix -> **backend**. This is the one place where Dokploy's
  failure is a direct instruction: the UI must state the effective value and
  its source, and the resolver must have one documented order. stratum already
  has a merge order for component config (`docs/design/implemented/fleet.md`),
  so the env equivalent should mirror it rather than invent a second one.

---

# 3. CapRover

## 3.0 Top-level navigation (raw material for IA comparison)

Source: `src/containers/Sidebar.tsx` in `caprover/caprover-frontend`. The
sidebar is built from `navigationItem(key, label, Icon)` calls:

- Setup (only rendered while `showSetup` is true)
- Overview
- Apps
- Monitoring
- Administration (submenu: Infrastructure, Maintenance, Settings)

Notes:
- Smallest and flattest of the three. "Administration" is the only group.
- `src/containers/apps/appDetails/AppDetails.tsx` defines the per-app tabs:
  HTTP Settings, App Configs, App Deployment, App Logs (localization keys
  `apps.http_settings_tab`, `apps.app_configs_tab`, `apps.app_deployment_tab`,
  `apps.app_logs_tab`).
- `src/containers/apps/CreateNewApp.tsx` shows the create modal: "Create New
  App" with an "Empty App" option and other source options, and an app-name
  field with placeholder "my-amazing-app".

## 3.1 What works well

Navigation structure
- Five sidebar items, one group. Apps is the only thing most users touch.
- The per-app tab set is exactly four and they are the right four: HTTP
  settings (routing), App Configs (env vars + persistent dirs), App Deployment
  (build/deploy output + version), App Logs (runtime output).

Onboarding
- `caprover serversetup` from the CLI, then the dashboard. The setup step is a
  single script.
- The create-app modal has an "Empty App" path and a first-party one-click
  catalog path, so a beginner has a fast route and an expert has a fast route.

Terminology
- Plain and stable: Apps, Overview, Monitoring, Administration, One-Click Apps,
  Captain Definition, Persistent Directories, "Has Persistent Data".
- "Captain Definition" is a genuinely good name for "the JSON file that fully
  declares this app".

Error handling and empty states
- `src/containers/apps/DeleteAppConfirm.tsx` exists and the docs tell users to
  "Back up any Docker volumes, bind mounts, or external data first" before
  deletion. Warning is at the destructive point.
- The docs warn that "An image rollback does not restore older variable values."
  That is a stated limitation, not a hidden one.
- Known gap: the one-click catalog can fail to load and the UI just spins
  (issue #1708).

Install vs configure (explicit ask)
- Install: create the app from a one-click template, or from an image name, a
  Dockerfile, a git repo, or a Captain Definition. The one-click template
  pre-fills image, ports, env vars and volumes.
- Configure: the four app tabs. Environment variables live under App Configs,
  together with persistent directories. HTTP settings hold the default domain,
  Container HTTP Port, HTTP Basic Authentication, redirect domains, and public
  TCP/UDP ports.

Persistent vs temporary (explicit ask)
- **No ephemeral environments.** CapRover has no preview or per-PR deployment.
- It does have a persistence flag at the app level: "Has Persistent Data", plus
  a "Persistent Directories" section with "volume name", "container path",
  "host path". The docs state "Only configured mount paths survive container
  replacement", "The persistent-app flag alone does not save arbitrary container
  files", "Named volumes and bind mounts are typically node-local", and
  "Identical directory names on different nodes do not imply shared content".
- This is the clearest statement in any of the three products of what
  "persistent" actually guarantees, and what it does not.

Operational status (explicit ask)
- App Deployment tab: build and deploy output plus a version hash.
  App Logs tab: runtime output. Monitoring: container resources.
- Known defect: "CapRover resets to port 80 on Save & Restart, does not update
  version hash (though deployed)" - the version hash that is supposed to be
  the identity of what is running can drift from reality.

Decision reduction (explicit ask)
- **Captain Definition**: one JSON blob that fully declares an app
  (`{"schemaVersion": 2, "imageName": "nginx:stable-alpine"}`), and the CLI
  `caprover deploy --captain-definition`. A new environment can be created by
  copying one file. This is the highest decision-reduction-per-line in any of
  the three products.
- One-click apps are git-repo-backed and community maintained, so the template
  source is inspectable.
- A CLI-first path (`npm install -g caprover`, `caprover serversetup`,
  `caprover apps deploy`).

## 3.2 What does not work well (with evidence)

A. The one-click catalog has no usable taxonomy, and nobody can agree on who
   should set it.
- Complaint, verbatim, issue title: "On the web frontend, why not put all the
  one-click-apps into category ?" Requester: "tags are fine. For instance,
  wordpress should be tagged as blogging. Joplin should be tagged as
  note-taking."
- Counter-argument, verbatim: "The inherent problem is who gets to design the
  nomenclature for the software?" and "'blogging' misrepresents WordPress's
  breadth". Another: apps like Odoo fit multiple categories, so tagging
  "would require... the option of providing multiple tags", and admins should
  be able to "add additional tags, or overwrite the tags based on their systems
  needs".
- Compromise proposed: tag all the apps and give a simple interface to pick
  and group the tags, e.g. "Communication", "Productivity", "Administration".
  Another contributor offered YunoHost's category set (communication, dev,
  games, iot, multimedia, office, productivity_and_management, publishing,
  reading, small_utilities, social_media, synchronization, system_tools).
- URL: https://github.com/caprover/caprover/issues/1400
- Consensus: **low and unresolved.** 1 visible thumbs-up reaction. 3
  commenters support or engage constructively, 1 is explicitly skeptical, 1
  offers inspiration. Opened 2022-04-27 and still open.
- Design lesson: for a template/component catalog, do not impose a central
  taxonomy. Ship user-defined tags with multi-tag support and let admins
  curate. The one attempt to impose a taxonomy has been open for four years.

B. The catalog can fail to load at all, with no error state.
- Complaint, verbatim: "when I press One Click Apps, it does not finish loading
  and does not show the list." Observed: "/api/v2/user/oneclick/template/list
  has a 504 gateway timeout." Root cause from the maintainer: the
  "captain-captain container needs to connect to https://oneclickapps.caprover.com
  to fetch the one click apps. Tailscale is somehow blocking this."
- URL: https://github.com/caprover/caprover/issues/1708
- Consensus: closed as a question; no reactions visible. The UX defect is that
  the failure mode is an indefinite spinner rather than a "catalog unreachable,
  retry" state.

C. What version am I actually running? Custom images lose their provenance.
- Complaint, verbatim: "the caprover won't tag the created image according to
  the image version that we used", so "we must save the example docker file
  somewhere or copy it from the one-click-app .yml file", and "I can't remember
  which version we used and how we can upgrade it to the newer version".
  Requested fix: allow changing the image tag used by "Deploy plain
  Dockerfile", and repopulate that Dockerfile from the originally used
  one-click app.
- URL: https://github.com/caprover/caprover/issues/2154
- Consensus: no comments or reactions visible. The defect is architectural: a
  snapshot that does not record *what produced it* is not restorable in a
  trustworthy way.

D. Template variables break on ordinary characters.
- Complaints: "Impossible to use unescaped quote in app variable defaultValue"
  (#1328); "OneClickApps: Using \" in variable values breaks deployment"
  (caprover-frontend #104); "backend crashes with malformed templates" (#2339).
- URLs: https://github.com/caprover/caprover/issues/1328,
  https://github.com/caprover/caprover-frontend/issues/104,
  https://github.com/caprover/caprover/issues/2339
- Consensus: three separate reports of the same class - a variable whose value
  contains a quote silently corrupts the generated compose file. The fix
  ("Escape one-click variable values before inserting them into the template",
  PR #2549) landed after the fact.

E. Individual templates simply do not work.
- Complaint: "uvdesk one-click-app based on template ... not working" (#1950);
  "App issue: Invoice Ninja" (one-click-apps #1047); "Chatwoot - SMTP email
  does not work with environment variables" (one-click-apps #180).
- URLs: https://github.com/caprover/caprover/issues/1950,
  https://github.com/caprover/one-click-apps/issues/1047,
  https://github.com/caprover/one-click-apps/issues/180

F. Editing a running app has broken affordances.
- Complaints: "Bulk Edit toggle in Apps Config doesn't work" (#878);
  "CapRover resets to port 80 on Save & Restart, does not update version hash
  (though deployed)" (discussion #2460); "Compose yaml files are no longer
  interpolated with the contents of .env" (a related Portainer-style class);
  "Persistent 'npm ERR! signal SIGTERM' error" (#1441).
- URLs: https://github.com/caprover/caprover/issues/878,
  https://github.com/caprover/caprover/discussions/2460,
  https://github.com/caprover/caprover/issues/1441

G. No way to build a one-click deploy from an existing image or app.
- Complaint, issue title: "Feature Suggestion: Build one-click deploy from
  image/app".
- URL: https://github.com/caprover/caprover/issues/1183

H. The one-click catalog is a hard external dependency (a network egress to
   oneclickapps.caprover.com from inside the captain container). Any egress
   restriction silently removes the primary install path. This is a structural
   risk, not just the Tailscale incident in B.

I. Community sentiment on CapRover vs Coolify (Reddit, snippet only): threads
   "CapRover or Coolify - Which PaaS is the Best and Why?" (1dti6vx) and "Is
   there a more actively maintained alternative to Caprover?" (yc57ve). The
   recurring theme in the search summaries is that CapRover is simpler and
   lighter but that maintenance is slow and the one-click catalog is thin.
   I could not read the comment bodies, so I do not paraphrase them further.

## 3.3 Interaction patterns worth adopting

1. **Captain Definition**: one declarative file that fully describes an app,
   used by both the UI and the CLI. A new environment is one file copy.
2. **Four-tab app detail**: HTTP settings / App configs / App deployment / App
   logs. Nothing else. Env vars and persistent directories live together under
   App Configs because they are both "the app's own configuration".
3. **Template variables declared up front.** The one-click template states the
   variables it needs; the user fills a form, not a compose file.
4. **Explicit persistence semantics.** "Has Persistent Data" plus "Persistent
   Directories" plus documentation of exactly what survives a container
   replacement and what does not.
5. **CLI parity.** Every UI action has a CLI equivalent that takes the same
   file, so power users are not forced through the UI.
6. **Community-owned, inspectable template catalog** in a git repo, rather
   than a closed vendor list.

## 3.4 Mapping onto stratum concepts

| stratum concept | CapRover analogue | Mapping |
|---|---|---|
| machine | a CapRover node in the Docker Swarm cluster | 1:1. But note CapRover's own warning that volumes are "typically node-local" and that identical directory names on different nodes are not shared - a direct warning for a tool that provisions machines across providers. |
| origin | none | Gap. CapRover never creates a machine. |
| component | an App (image + config + volumes) | Partial. A CapRover app is one container plus its config; a stratum component is an install.sh that installs a tool onto a machine. CapRover has no notion of "install a tool onto an existing machine". |
| set | none | Gap. CapRover has no named group of machines. The closest thing is a set of Apps you maintain yourself. |
| client link | none | Gap. CapRover has no client-link concept; the captain container is always on the server side. |
| snapshot | image rollback for official images + "Has Persistent Data" | CapRover's rollback exists only where the image is versioned by the upstream project, and it explicitly does not restore older variable values. A stratum snapshot must record both the image and the configuration that produced it, or it will reproduce CapRover's "which version am I running" problem verbatim (issue #2154). |

## 3.5 Backend change or pure UI

- Captain Definition style manifest -> **backend** (a manifest schema for a
  machine or a set) plus **pure UI**. This is the natural shape for
  `docs/design/stacks.md`'s `stack.toml`, which already has `origin`,
  `members`, `components` and per-member overrides.
- Four-tab app detail -> **pure UI**.
- Template variables declared up front -> **backend** (the component manifest
  must declare its inputs and their types) plus UI. This is what prevents the
  CapRover quoting bug class: a declared, typed, escaped value.
- Persistence semantics -> **pure UI** for the flag and the label; **backend**
  for the volume/directory model.
- CLI parity -> **backend** (CLI already exists in stratum; this is a
  consistency requirement, not new work).
- Catalog reachability error state -> **pure UI**, and it is a genuine lesson:
  if the catalog is remote, the empty state must say "catalog unreachable",
  not spin.
- Snapshot provenance -> **backend**. `docs/design/implemented/snapshots.md`
  records that `stratum snapshot save|list --host NAME` already exists and that
  `restore` is deliberately absent so that creating a machine from a snapshot
  stays declarative via `origin_settings.snapshot`. Adding *what produced this
  snapshot* to the record is a backend change, and it is what makes a restore
  trustworthy.

---

# 4. Cross-product synthesis for the stratum redesign

## 4.1 IA: what the three navs actually teach

| | top-level nav | count | shape |
|---|---|---|---|
| Coolify | Workspace (Dashboard, Projects, Monitoring, Terminal) / Infrastructure (Servers, Integrations, Shared Variables) / Manage (Team, Notifications, Keys & Tokens, Subscription, Tags, Settings) | 13 leaves across 3 groups | group-by-actor-and-surface |
| Dokploy | Projects, Infrastructure, Settings | 3 | group-by-task, context pushed into the page |
| CapRover | Setup, Overview, Apps, Monitoring, Administration (Infrastructure, Maintenance, Settings) | 5 top-level, 3 under Administration | group-by-task, minimal |

Three structural lessons:
1. Coolify's 13-item sidebar is the direct cause of complaint A ("2-3 pages
   before arriving at the configuration") and of the breadcrumb-switcher
   complaint (B). Grouping by *who manages it* rather than *what you do with
   it* creates a deep tree.
2. Dokploy's 3 items push context down into tabs. That is the pattern to copy.
3. CapRover's "Administration" single group with Infrastructure / Maintenance
   / Settings is a good model for a settings area that stays out of the way.
4. All three bury the *operate* verbs (terminal, logs, deploys) in different
   places: Coolify has Terminal at the top level and Logs in the resource
   sidebar; Dokploy has Terminal in the service tab; CapRover has logs in the
   app tab. There is no shared answer, which means the stratum choice is free.

## 4.2 The four rules that come out of the evidence

R1. **State the effective value and where it came from, everywhere.**
   Coolify #7441 (env vars, closed not planned) and Dokploy #4694 / #2777 /
   #3061 / #726 / #385 are the same defect. Fix it by having one documented
   precedence order per setting class and showing the winner plus its source
   in the UI. stratum already has a documented merge order for component
   config; env vars and component overrides should use the same shape.

R2. **Separate "what to install" from "how to configure it", and never mix the
   screens.** All three do this at creation vs config time. Coolify does it
   best because the config surface is a stable named-tab sidebar on the
   resource, so the tab set does not move between resources.

R3. **Version and provenance must be first-class.** Coolify rollback shows
   SHAs that "are not that helpful" (#3266). CapRover cannot tell you which
   version of a custom image is running (#2154). Dokploy's registry-tagged
   images are the only correct model found. A stratum snapshot must record the
   component set and the versions that produced it, not just an opaque id.

R4. **Every external dependency and every destructive edge needs a named
   state.** CapRover's catalog spinner (#1708), Dokploy's "Loading..."
   dashboard (#2264), Coolify's "Delete Unused Volumes" data loss
   (#5099 / #6112 / #6316 / #5343 / #9796 / #12852). These are the failures
   that cost users data or time, and every one of them is a missing state in
   the UI, not a missing feature.

## 4.3 Ephemeral environments: the gap the market does not cover

- Coolify has it, app-scoped: Preview Deployments, PR -> separate container
  named `<uuid>-pr-<id>`.
- Dokploy does not have it (no verified evidence of an ephemeral environment;
  "Sandboxes" appears in the docs nav under Examples but was not read).
- CapRover does not have it.

For stratum, a machine-scoped ephemeral environment (create from a snapshot,
use, tear down) is a differentiator, and it is the natural home for the
snapshot concept. The design must not borrow the *name* "preview
deployments" without borrowing the *lifecycle*: a named, disposable
deployment with its own identity and its own teardown.

## 4.4 The set/stack concept

`docs/design/stacks.md` already records the gap: "No composition unit.
Machine.Components is a flat list; a preset today is a human repeating
component names across N [machines.*] blocks. No artifact to turn on or off."
Coolify's Shared Variables is the only implementation in the three that
scopes a *value* to a set (Team / Project / Environment / Server), and it is
the one users praise most. A stratum `set` should carry both membership
(machines) and content (components plus their config), and both should be
applyable and removable as one unit - which is exactly the two missing gaps
"no composition unit" and "no enable/disable and no provenance" in
`docs/design/stacks.md`.

Vocabulary note, from `docs/design/accounts-and-origins.md`: "The word
'origin' is doing double duty (plugin directory vs. account instance), which
is what makes it feel like a level is missing. A rename to [accounts.<name>]
would say it better, but that is vocabulary, not a new axis." None of the
three products has an origin-like concept at all, so stratum has no precedent
to follow here and the naming decision stays open.

## 4.5 Client link

None of the three products models a client link as a *record with health*.
Coolify has a Terminal page; Dokploy has a Terminal tab and a File Explorer;
CapRover has neither a concept nor a UI for it. stratum already does:
`docs/design/implemented/client-links.md` records states `not_linked`,
`present`, `missing`, `unknown`, a LINKS column on the machine row, and the
rule that "unverifiable is not known to be wrong". That is ahead of all three
products, and it should be surfaced in the UI rather than buried in a detail
line.

## 4.6 Backend vs pure UI, consolidated

Pure UI only (no new server state):
- Three-item top-level nav.
- Named-tab settings sidebar.
- Command palette / global search.
- Sensitive-action confirm dialogs.
- Skipped-parts reporting where the apply result already lists per-item outcomes.
- Explicit persistence flags and labels.
- Catalog-unreachable and other degraded empty states.
- Rollback button placement.

Backend required:
- Env var precedence resolution and per-setting source tracking.
- Component/scoped config resolution for a set (already partly present via
  `overrides` in `docs/design/implemented/fleet.md`).
- Snapshot create/list plus snapshot provenance (the component set and
  versions that produced it).
- Machine create-from-snapshot and teardown for ephemeral environments.
- Origin capability surface in status (already present as `origin_caps` in
  `docs/design/implemented/snapshots.md`).
- Terminal / file session proxy for client links.
- Notification fan-out and an audit log.
- Role split on a machine (build vs deploy vs general), borrowed from Dokploy's
  Remote Servers / Deploy Server / Build Server split.

---

# 5. URL list

## Fetched and read directly

Coolify
- https://coolify.io/docs/core/how-coolify-works - Coolify docs: how Coolify works (project/environment/resource/server model)
- https://coolify.io/docs/applications/configuration/overview - Coolify docs: per-application settings sidebar tab list
- https://coolify.io/docs/screenshots - Coolify docs: named screens (Dashboard, Applications, One-click databases, One-click services, ...)
- https://github.com/coollabsio/coolify/blob/main/resources/views/components/navbar.blade.php - Coolify source: the nav menu array (Workspace / Infrastructure / Manage)
- https://github.com/coollabsio/coolify/discussions/2508 - Coolify discussion: Dashboard Redesign (nav depth, click count, breadcrumb switcher, Cmd-K)
- https://github.com/coollabsio/coolify/discussions/11195 - Coolify discussion: v4.3 new UI feedback (font size, pagination, missing Redeploy, ambiguous actions)
- https://github.com/coollabsio/coolify/issues/7441 - Coolify issue: confusing environment variable configuration (closed not planned)
- https://github.com/coollabsio/coolify/discussions/3266 - Coolify discussion: rollback screen improvements (SHA-only list, misplacement, no retention)
- https://github.com/coollabsio/coolify/issues/5099 - Coolify issue: persistent storage recreating volumes, data loss
- https://github.com/coollabsio/coolify/issues/6112 - Coolify issue: persistent storage recreating every stop/start of PostgreSQL
- https://github.com/coollabsio/coolify/issues/6316 - Coolify issue: volumes deleted on stop when Delete Unused Volumes is on
- https://github.com/coollabsio/coolify/issues/5343 - Coolify issue: database volumes deleted on container restart with Docker cleanup
- https://github.com/coollabsio/coolify/issues/9796 - Coolify issue: file mount creates anonymous volumes, data loss after restart
- https://github.com/coollabsio/coolify/issues/12852 - Coolify issue: coolify.json plans destructive deletion of compose volumes on every push
- https://github.com/coollabsio/coolify/discussions/12313 - Coolify discussion: keep build/runtime env settings in a Developer view (seen as a search title/snippet)
- https://coolify.io/docs/applications/deployments/preview-deployments - Coolify docs: preview deployments, ephemeral PR containers (seen via search summary)
- https://coolify.io/docs/applications/configuration/persistent-storage - Coolify docs: persistent storage (seen via search summary)

Dokploy
- https://docs.dokploy.com/docs/core/interface-overview - Dokploy docs: interface overview (docs nav tree)
- https://docs.dokploy.com/docs/core/applications - Dokploy docs: application tab labels (General, Environment, Domains, Deployments, Logs, Monitoring, Advanced Settings)
- https://docs.dokploy.com/docs/core/applications/rollbacks - Dokploy docs: rollback settings, registry-tagged images, Swarm auto-rollback
- https://github.com/Dokploy/dokploy/blob/canary/apps/dokploy/src/components/layouts/header.tsx - Dokploy source: top-level nav (Projects, Infrastructure, Settings), search, org switcher
- https://github.com/Dokploy/dokploy/issues/4694 - Dokploy issue: critical issue with environment variables
- https://github.com/Dokploy/dokploy/issues/2777 - Dokploy issue: env vars not loaded in Docker Compose raw mode
- https://github.com/Dokploy/dokploy/issues/3061 - Dokploy issue: instance env variables override compose env
- https://github.com/Dokploy/dokploy/issues/726 - Dokploy issue: compose service ignores environment variables
- https://github.com/Dokploy/dokploy/issues/385 - Dokploy issue: environment variables not being set in container
- https://github.com/Dokploy/dokploy/issues/2771 - Dokploy issue: ability to rollback to a previous deployment
- https://github.com/Dokploy/dokploy/issues/827 - Dokploy issue: ability to revert to older versions of deployed apps
- https://github.com/Dokploy/dokploy/discussions/1260 - Dokploy discussion: integrated file explorer feature request
- https://github.com/Dokploy/dokploy/issues/1627 - Dokploy issue: support browsing and managing files in application folders
- https://github.com/Dokploy/dokploy/issues/2448 - Dokploy issue: terminal does not show services for stack/swarm compose
- https://github.com/Dokploy/dokploy/issues/2683 - Dokploy issue: terminal dropdown not showing containers for compose apps
- https://github.com/Dokploy/dokploy/discussions/3366 - Dokploy discussion: improving the terminal experience (seen as a search title/snippet)
- https://github.com/Dokploy/dokploy/issues/2264 - Dokploy issue: entire dashboard stuck on "Loading..."
- https://github.com/Dokploy/dokploy/issues/216 - Dokploy issue: domains for services created via template

CapRover
- https://caprover.com/docs/get-started - CapRover docs: setup, Captain Definition, first app
- https://caprover.com/docs/applications - CapRover docs: application settings, env vars, HTTP settings
- https://caprover.com/docs/one-click-apps - CapRover docs: one-click app catalog and template variables
- https://caprover.com/docs/data-persistence - CapRover docs: persistent directories, Has Persistent Data, what survives
- https://github.com/caprover/caprover-frontend/blob/master/src/containers/Sidebar.tsx - CapRover source: sidebar nav (Setup, Overview, Apps, Monitoring, Administration)
- https://github.com/caprover/caprover-frontend/blob/master/src/containers/apps/appDetails/AppDetails.tsx - CapRover source: app detail tabs (HTTP Settings, App Configs, App Deployment, App Logs)
- https://github.com/caprover/caprover-frontend/blob/master/src/containers/apps/CreateNewApp.tsx - CapRover source: create-app modal labels
- https://github.com/caprover/caprover/issues/1400 - CapRover issue: categorizing one-click apps (taxonomy debate, still open)
- https://github.com/caprover/caprover/issues/1708 - CapRover issue: one-click apps never finish loading (504)
- https://github.com/caprover/caprover/issues/2154 - CapRover issue: app updates, image version tagging, Dockerfile provenance
- https://github.com/caprover/caprover/issues/1328 - CapRover issue: unescaped quote in app variable defaultValue
- https://github.com/caprover/caprover-frontend/issues/104 - CapRover frontend issue: quote in one-click variable value breaks deployment
- https://github.com/caprover/caprover/issues/2339 - CapRover issue: backend crashes with malformed templates (seen as a search title/snippet)
- https://github.com/caprover/caprover/issues/1950 - CapRover issue: uvdesk one-click-app template not working (seen as a search title/snippet)
- https://github.com/caprover/caprover/issues/878 - CapRover issue: Bulk Edit toggle in Apps Config does not work (seen as a search title/snippet)
- https://github.com/caprover/caprover/discussions/2460 - CapRover discussion: resets to port 80 on Save & Restart, version hash not updated (seen as a search title/snippet)
- https://github.com/caprover/caprover/issues/1183 - CapRover issue: build one-click deploy from image/app (seen as a search title/snippet)
- https://github.com/caprover/caprover/issues/1441 - CapRover issue: persistent npm ERR signal SIGTERM (seen as a search title/snippet)
- https://github.com/caprover/one-click-apps/issues/1047 - CapRover one-click-apps issue: Invoice Ninja app issue (seen as a search title/snippet)
- https://github.com/caprover/one-click-apps/issues/180 - CapRover one-click-apps issue: Chatwoot SMTP does not work with env vars (seen as a search title/snippet)

Cross product
- https://news.ycombinator.com/item?id=44922603 - HN: "Dokploy ergonomics I found just a bit lacking, and switched to Coolify instead"
- https://www.bitdoze.com/dokploy-update-docker-compose/ - Dokploy compose pull-latest toggle (later addition, seen via search snippet)

## Seen in search results only, not fetched (Reddit blocks this environment)

- https://www.reddit.com/r/selfhosted/comments/1wapo2r/dokploy_vs_coolify_in_production/ - "Dokploy vs Coolify in Production"
- https://www.reddit.com/r/selfhosted/comments/1dbmv4d/alternatives_to_vercel_coolify_dokploy_or_caprover/ - "Alternatives to Vercel: Coolify, Dokploy, or CapRover?"
- https://www.reddit.com/r/selfhosted/comments/1l2sszz/any_dokploy_or_coolify_success_stories/ - "Any Dokploy or Coolify success stories?"
- https://www.reddit.com/r/selfhosted/comments/1dti6vx/caprover_or_coolify_which_paas_is_the_best_and_why/ - "CapRover or Coolify - Which PaaS is the Best and Why?"
- https://www.reddit.com/r/selfhosted/comments/1q2wegr/coolify_vs_dokploy_or_others/ - "Coolify vs. Dokploy (or others?)"
- https://www.reddit.com/r/selfhosted/comments/yc57ve/is_there_a_more_actively_maintained_alternative/ - "Is there a more actively maintained alternative to Caprover?"
- https://www.reddit.com/r/coolify/comments/1sllsjx/how_do_you_rollback/ - "How do you rollback?" (users cannot find the rollback UI)
- https://www.reddit.com/r/coolify/comments/1rd8cc6/dokploy_vs_coolify/ - "Coolify vs. Dokploy"
- https://www.reddit.com/r/selfhosted/comments/1wtfn2a/what_makes_you_trust_a_selfhosted_deployment_tool/ - "What makes you trust a self-hosted deployment tool with a server?"
- https://www.reddit.com/r/selfhosted/comments/1h8arf0/easypanel_or_coolify/ - "Easypanel or Coolify?"
- https://www.reddit.com/r/selfhosted/comments/1trjqkg/is_there_anything_interesting_that_it_is_useful/ - thread on repetitive self-hosted app choices

## Local files referenced

- /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/accounts-and-origins.md - origin/account axis, "origin" doing double duty
- /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/stacks.md - stack/set manifest, the two missing gaps
- /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/implemented/client-links.md - client link record and health states
- /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/implemented/snapshots.md - snapshot verbs, deliberate absence of restore, origin_caps
- /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/implemented/components.md - component model
- /home/tys203831/Documents/Coding/stratum/.worktrees/ui-redesign/docs/design/implemented/fleet.md - apply, config merge order, per-machine overrides
