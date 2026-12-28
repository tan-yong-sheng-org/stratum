# Supabase - UX and product research for the Stratum UX redesign

Research date: 2026-12-23. Sources are the Supabase docs, the supabase/supabase Studio and
www source tree (master), the Supabase blog and changelog, and community posts.

Labelling used throughout:
- (i) opened and read by me (doc page, source file, GitHub issue or discussion read in full)
- (ii) search snippet only (title and/or body excerpt surfaced by a web search; page not opened)
- (iii) not found

WebFetch is blocked for reddit.com and old.reddit.com (confirmed by trying: the tool returns
"Claude Code is unable to fetch from www.reddit.com"). All reddit items below are therefore (ii).
Reddit vote counts are NOT visible in search results and are reported as "votes not visible".
github.com issue and discussion pages ARE fetchable and were opened where marked (i).

ASCII only by design. No em dashes, no en dashes, no smart quotes, no arrow glyphs, no tables.


================================================================================
1. TOP-LEVEL NAVIGATION OF THE SUPABASE DASHBOARD
================================================================================

HONESTY NOTE FIRST: the Supabase docs do NOT enumerate the dashboard navigation anywhere. I
checked the whole doc index (https://supabase.com/docs/llms.txt, 1048 lines) and no page lists
the dashboard nav items. There is no "dashboard navigation" doc page. The list below is derived
from the open-source Studio source of the dashboard (supabase/supabase, master branch), which is
the authoritative source for the labels.

SOURCE OF THE PROJECT-LEVEL LIST (i):
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/Navigation/NavigationBar/NavigationBar.utils.tsx
Exact label strings, one per line:

  - Table Editor            (key: editor, route /project/$ref/editor)
  - Explorer                (key: explorer, feature-preview gated; replaces the old SQL editor)
  - SQL Editor              (key: sql, route /project/$ref/sql; shown when the Explorer preview
                            flag is off)
  - Database                (key: database)
  - Authentication          (key: auth)
  - Storage                 (key: storage)
  - Edge Functions          (key: functions)
  - Compute                 (PRODUCT_NAME = 'Compute', key: compute, marked isNew: true,
                            feature-flag gated, private alpha)
  - Realtime                (key: realtime)
  - Issues                  (key: issues; this slot is labelled "Issues" when the issues-inbox
                            feature flag is on, otherwise it is labelled "Advisors")
  - Observability           (key: observability; the Reports / Usage surface)
  - Logs                    (key: logs)
  - Integrations            (key: integrations)
  - Project Settings        (key: settings)

SOURCE (i): apps/studio/components/layouts/ProjectLayout/LayoutHeader/MobileMenuContent/mobileProductMenuRegistry.tsx
  Confirms the same section keys in order: HOME, editor, sql, database, auth, storage, functions,
  realtime, advisors, issues, observability, logs, api, integrations, settings.

HEADER ROW (not the sidebar) (i):
  - Home icon (apps/studio/components/layouts/Navigation/LayoutHeader/HomeIcon.tsx)
  - Organization dropdown
  - Project dropdown
  - Branch dropdown (apps/studio/components/layouts/AppLayout/BranchDropdown.tsx) - the branch
    selector lives in the header, not in the sidebar. This is the single most important nav fact
    for this project: the environment switcher is always one click away, in the same place for
    every product.
  - Advisor button, Assistant button, Inline editor button, user avatar (top right)

PROJECT HOME LABEL (i): apps/studio/components/interfaces/Sidebar.tsx contains label
  'Project Overview'.

ORGANIZATION-LEVEL SIDEBAR (i): apps/studio/components/interfaces/Sidebar.tsx
  - Projects              (/org/$slug)
  - Team                  (/org/$slug/team)
  - Integrations          (/org/$slug/integrations)
  - Usage                 (/org/$slug/usage)
  - Billing               (/org/$slug/billing)
  - Organization Settings (/org/$slug/general)

ROUTES THAT EXIST AS TOP-LEVEL PROJECTS (i): apps/studio/routes/project/$ref/*.tsx
  advisors, auth, branches, compute, database, editor, explorer, functions, index (home),
  integrations, issues, logs, merge, observability, realtime, settings, sql, storage.
  Note "branches" and "merge" are routes but not in the sidebar label list; the branch surface
  is reached from the header branch dropdown and the merge surface from the branch.

NO "SQL (new)" LABEL EXISTS. I searched the whole Studio repo for the literal string
"SQL (new)" (gh search code) and got zero hits, and found no Supabase changelog entry with that
title. The successor to the old SQL editor is named "Explorer" (changelog: "Explorer and
Notebooks: investigations your team can rerun"). The old editor still exists and is labelled
"SQL Editor", and the two are separate nav entries - exactly the kind of split worth knowing
about before copying the pattern.


================================================================================
2. HOW SUPABASE SEPARATES "INSTALL AN APP" FROM "CONFIGURE AN APP"
================================================================================

2a. The project creation wizard (i)
SOURCE: apps/studio/components/interfaces/ProjectCreation/ in supabase/supabase master.
Field names and error strings come from ProjectCreation.schema.ts (zod schema, verbatim).

  - organization            required. "Please select an organization"
  - projectName             required. "Please enter a project name." / "Project name must be at
                            least 3 characters long." / "Project name must be no longer than 64
                            characters."
  - postgresVersion         required. "Please enter a Postgres version."
  - dbRegion                required. "Please select a region."
  - cloudProvider           required. "Please select a cloud provider."
  - dbPass                  required. "Please enter a database password." plus a strength meter
                            (dbPassStrength 0-4) and warning text
  - instanceSize            optional, default Micro
  - highAvailability        boolean, default off. When on, defaults are Postgres engine 17,
                            release channel "ga", instance size "large"
                            (ProjectCreation.constants.ts)
  - dataApi, dataApiDefaultPrivileges, enableRlsEventTrigger, useOrioleDb, postgresVersionSelection
  - Everything else is collapsed behind "Advanced configuration": AdvancedConfiguration.tsx,
    DataSeeding.tsx, HighAvailabilityInput.tsx, SecurityOptions.tsx, CloudProviderSelector.tsx,
    ComputeSizeSelector.tsx, PostgresVersionSelector.tsx, RegionSelector.tsx,
    OrganizationSelector.tsx, DatabasePasswordInput.tsx, ProjectNameInput.tsx,
    FreeProjectLimitWarning.tsx, DisabledWarningDueToIncident.tsx

2b. THERE IS NO "ADD FEATURES" STEP. I looked for a literal "Add features" label in the
Supabase docs and in the Studio repo (gh search code "Add features" over supabase/supabase):
zero hits. I am not going to invent wording for it. What actually exists is:

  - A docs CATALOGUE, not a wizard step: https://supabase.com/docs/guides/getting-started/features
    (i). It lists every product area with a one-line description and a maturity badge
    (GA, Beta, Public Alpha, Public Beta). Exact wording:
      "Every project is a full Postgres database."
      Database       - "Fully portable Postgres database"
      Authentication - "User Management out of the box"
      Storage        - "Serverless storage for any media"
      Edge Functions - "Deploy code globally on the edge"
      Compute        - "Sandboxes and backend services"
      Realtime       - "Synchronize and broadcast events"
    The page has filters "Show only self-hosted features", "Filter by tags:", and a counter
    "94 features selected".

  - The features are NOT switched on one at a time. In a hosted project they are all present
    from creation (Auth, Storage, Realtime, Edge Functions, Database) and you CONFIGURE them.
    So the separation is: the creation wizard establishes the identity and size of the
    environment; per-feature pages configure the app's behaviour.

2c. Per-feature configuration pages (i, from the routes tree and the docs index)
  Authentication (all under /auth):
    /auth/users, /auth/providers, /auth/smtp, /auth/url-configuration, /auth/templates,
    /auth/mfa, /auth/passkeys, /auth/sessions, /auth/audit-logs, /auth/hooks,
    /auth/oauth-apps, /auth/oauth-server, /auth/rate-limits, /auth/protection, /auth/third-party,
    /auth/overview, /auth/performance
  Storage: buckets and object explorer under /storage
  Edge Functions: /functions and /functions/secrets
  Database: /database (schemas, tables, extensions, replication, migrations)
  API keys: Settings > API Keys
  Observability: /observability, /logs, /advisors

  Exact secret-management wording (i, docs/guides/functions/secrets):
    "Creating or deleting a production secret requires the Owner or Administrator role."
    Developers may inspect secrets but cannot alter them.
    "Locally, Edge Functions read secrets from `supabase/functions/.env`."
    "Local development and production load secrets differently, so set them in both."
  Exact branch-secrets wording (i, docs/guides/deployment/branching/configuration):
    "Secrets set for one branch are not automatically available in other branches."


================================================================================
3. OPERATIONAL STATUS AND FAILED INSTALLS
================================================================================

3a. SQL access (i)
  Two surfaces: "SQL Editor" (the classic editor) and "Explorer" (new, feature preview).
  The Explorer is described in the blog "Explorer and Notebooks: investigations your team can
  rerun". SQL over logs is documented separately as "Query logs with SQL".

3b. Logs (i, docs/guides/observability/logs)
  The dashboard label is "Logs". "Log Explorer" does NOT appear anywhere in the docs.
  Exact log type labels: "API Gateway", "Postgres", "Auth", "Storage", "PostgREST",
  "Edge Function", "Realtime", "pooler".
  Full selection string: "Select API Gateway, Postgres, Auth, Storage, PostgREST, Edge
  Function, Realtime, or pooler events."
  Defaults: "Without a log type selection, Logs queries Postgres and API Gateway."
  Filter labels: "Log Type", "Level", "Status", "Method", "Pathname", "Event message", "User".
  "Match success, warning, or error." / "Match an HTTP status or Postgres SQLSTATE."
  "Select a row to inspect the event."
  Sidebar control: "Time Range". Events group on the timeline as success, warning, error.

3c. Advisors (i, docs/guides/observability/advisors)
  "deterministic checks that ship with the platform" that identify "health, security, and
  performance issues in your project", including "elevated error rates, misconfigured RLS
  policies, or missing indexes".
  Three dashboard surfaces:
    https://supabase.com/dashboard/project/_/advisors/health
    https://supabase.com/dashboard/project/_/advisors/security
    https://supabase.com/dashboard/project/_/advisors/performance
  Also reachable via MCP get_advisors (type: security | performance), CLI `supabase db advisors`,
  and Management API. Findings carry a severity, description, consequence, background and
  corrective steps.
  Caveat wording: "Some findings may be intentional, so check them against your intended schema
  and access model before you change anything."

3d. How a FAILED MIGRATION or FAILED DEPLOY surfaces (i)
  The branching workflow has named steps: clone, pull, health, configure, migrate, seed, deploy.
  Each step gets a status (docs/guides/deployment/branching/troubleshooting):
    CREATED - "The step hasn't started."
    RUNNING - "The step is in progress."
    EXITED  - "The step succeeded."
    PAUSED  - "The step finished with a warning, or was skipped on purpose. Later steps still run."
    DEAD    - "The step failed. Steps that depend on it don't run."
  "A failed health check is a warning." The health step shows PAUSED and the workflow continues.
  "A DEAD migrate step stops the seed and deploy steps."
  Where to look: Dashboard -> "Manage Branches" -> select branch -> "View logs".
  Typical causes, verbatim: "invalid SQL statements and schema conflicts in migrations" plus
  "errors within your config file".
  Also documented: "a version in the branch's migration history with no matching file fails the
  step." A migration that cannot run transactionally may work with `supabase db push --remote`
  but fail during branching.
  Retry: there is no "retry step" button. The documented recovery is destructive:
    "push the latest changes, then delete the preview branch in Supabase and reopen it."
    "Any additional data changes made on the old preview branch are lost."
  Reset instead: "A reset reruns all migrations in sequential order and drops existing data on
  the branch."
  Status can also be polled: Management API
  https://api.supabase.com/api/v1#tag/environments/post/v1/projects/%7Bref%7D/branches

  For a direct `supabase db push` against a hosted project (i, docs/guides/deployment/database-migrations):
    supabase migration list --remote      (inspect local vs remote)
    supabase db pull --remote             (capture direct remote edits as a migration)
    supabase migration repair --status applied <migration-timestamp> --remote
    supabase migration repair --status reverted <migration-timestamp> --remote
  The docs are explicit that db push fails when the remote schema was changed outside the
  migration history, and that direct remote schema changes bypass migration history.

3e. How branching merges back (i)
  "When you're ready to ship your changes, merge your branch to update your production instance
  with the new changes."
  "Branches can only be merged to main"; preview-to-preview merging is not supported.
  A merge request must be created before preview changes can be merged into production.
  From the Branching 2.0 blog: "you have the option to pull those changes down to your codebase
  or review and merge without leaving the dashboard."
  Caveat in the docs: deleting functions on a branch must be done manually on main.

3f. Status page and per-project health (i)
  Status page: https://status.supabase.com/ (HTTP 200 confirmed). It is an incident.io page.
  In-dashboard banner (apps/studio/components/layouts/AppLayout/StatusBanner.tsx): a global
  banner driven by incident.io items, in priority order incident > in-progress maintenance >
  upcoming maintenance. Copy: "Follow the status page for updates". Override title constant:
  "We are investigating a technical issue".
  Per-project status is a first-class concept with a visible state machine in the Studio source
  (apps/studio/components/layouts/ProjectLayout/):
    UnhealthyState, PausedState, PauseFailedState, PausingState, RestartingState,
    RestoringState, RestoreFailedState, BuildingState, ConnectingState, ResizingState,
    UpgradingState, PauseDisabledState, RetryFailedRestore, RestoreFailedRecovery
  Project list cards carry a status badge/alert: apps/studio/components/interfaces/Home/
  ProjectList/ProjectCardStatus.tsx renders critical/warning resource warnings with a
  RefreshCcwIcon (retry) and PauseCircleIcon.
  The API exposes a project status enum that a community report describes as ACTIVE_HEALTHY
  (see complaint 8g).

3g. Health monitoring for agents (i, docs/guides/observability/automate-with-agents/health)
  The "Health" check inspects "API and Auth server-error rates in the last complete hour"
  against the prior hour, plus "Current Postgres connection pressure". It uses query_logs for
  ClickHouse and read-only execute_sql for Postgres diagnostics via project-scoped Supabase MCP.
  Key rule: an incomplete check is NOT treated as healthy; the agent records "finding, clear, or
  unable to assess". Good pattern for a Stratum health model: the states are finding, clear, and
  unable-to-assess, not a binary up/down.


================================================================================
4. HOW SUPABASE REDUCES USER DECISIONS
================================================================================

4a. Wizard defaults (i)
  - Compute size Micro by default: 1 GB RAM, "Shared compute", priceHourly 0.01344,
    priceMonthly 10 (apps/studio/data/projects/new-project.constants.ts). Every size shows both
    hourly and monthly price next to it, so the choice is priced at the point of choice.
  - Region: required, picked from a country/region map with lat/lon (COUNTRY_LAT_LON in
    ProjectCreation.constants.ts). There is no "auto" region.
  - Postgres version: a selector, defaults to 17 / "ga" release channel when HA is enabled.
  - Everything else (data API defaults, RLS event trigger, seeding, security options) sits
    behind a collapsed "Advanced configuration" section.
  - Free tier guardrail in the form itself: FreeProjectLimitWarning.tsx and
    DisabledWarningDueToIncident.tsx (the form can be disabled during an incident).
  - Password: auto-generated with a visible strength meter and a warning string, rather than a
    blank field that fails later.

4b. Templates / starting points (i)
  apps/studio/components/interfaces/Home/ExampleProject.tsx and Home.constants.ts hold
  EXAMPLE_PROJECTS: Svelte kanban board, Next.js Realtime chat app, Next.js Subscription and
  Auth, Expo Starter, NestJS example, React realtime chat app, Next.js todo list app,
  Svelte todo list app, Flutter chat app. Each entry has framework, title, description, url
  and type ('app' | 'mobile'). The point: a new project is never an empty page; the home page
  offers a runnable example for the stack you are about to write.

4c. Generated URLs and keys (i, docs/guides/getting-started/api-keys)
  Four key types:
    publishable  sb_publishable_...  low privilege, "Safe to expose online: web page, mobile or
                                      desktop app, GitHub actions, CLIs, source code."
    secret       sb_secret_...       elevated, "Only use in backend components of your app" -
                                      servers, Edge Functions, microservices;
                                      "bypassing Row Level Security"
    anon         (JWT, legacy)       "Legacy version of publishable keys."
    service_role (JWT, legacy)       "Legacy version of secret keys."
  "Supabase is deprecating the `anon` and `service_role` keys in early 2027."
  Role mapping, verbatim: publishable + no Auth session -> role `anon`; publishable + signed-in
  user -> `authenticated`; secret key -> `service_role`.
  "Policies never apply to a secret key, because `service_role` has the `BYPASSRLS` attribute."
  Also: "Postgres evaluates table grants first, and only then applies Row Level Security."
  The mental model Supabase teaches, verbatim: the publishable key "is taped to the front door,
  and it only opens the lobby"; the secret key is the master key.
  Local keys are unrelated to hosted keys: `supabase start` prints a local publishable and secret
  key, and "The local secret key takes the place of the local `service_role` key."

4d. "Connect your app" snippet generators (i)
  The Studio has a "Connect" panel (apps/studio/components/interfaces/Connect/ and
  ConnectSheet/). Exact connection type labels from Connect.constants.ts:
    URI, PSQL, Golang, JDBC, .NET, Node.js, PHP, Python, SQLAlchemy
  Each renders a copy-paste snippet with a .env or .sh file title. There is also an MCP URL
  builder (MCP_CLIENT_GROUPS) so the MCP endpoint is generated the same way.
  Docs quickstarts use the same panel: the exact label "Open Connect panel" appears in the
  Next.js quickstart, and the generated env vars are
    NEXT_PUBLIC_SUPABASE_URL=<SUBSTITUTE_SUPABASE_URL>
    NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY=<SUBSTITUTE_SUPABASE_PUBLISHABLE_KEY>

4e. CLI decisions removed (i, docs/guides/local-development/local-and-hosted-projects)
  "Local by default. Pass --remote for the linked project, or --remote=<ref|branch|url>."
  So the same command works locally and against a hosted BRANCH by name or UUID.
  Project resolution order: SUPABASE_PROJECT_ID env var, then the ref saved by
  `supabase link`, then "With neither, a terminal opens the project picker, and any other run
  fails with `ProjectRefNotLinkedError`."
  `supabase init` + `supabase start` is the whole local setup: two commands.


================================================================================
5. EPHEMERAL vs PERSISTENT (highest-value item)
================================================================================

LEAD FACT: a Supabase preview branch is an ephemeral clone that is automatically deleted when
the PR is merged or closed, it is billed per compute-hour from $0.01344/hour, and it is NOT
covered by the spend cap.

5a. Ephemeral vs persistent, exact docs wording (i)
  Source: https://supabase.com/docs/guides/deployment/branching
    "Preview branches are ephemeral and best suited for focused testing."
    "They are automatically deleted when a PR is merged or closed."
    Persistent branches "remain after PR closure and suit staging, QA, or development."
    "Persistent branches will remain active even after the underlying PR is closed."
    "Each branch is a separate environment with its own Supabase instance and API credentials."
    "Branching takes this further, adding isolated preview environments for each pull request."
    "Use branching to safely experiment with changes to your Supabase project."
    "By default, new branches do not start with any data or storage objects from your base
     project." Authentication secrets receive placeholder values rather than production
     credentials.
  Configuration page (i): "your config settings automatically sync to all ephemeral branches"
  through "a one-to-one mapping between your Git and Supabase branches". "For persistent branches
  that need specific settings," use "a `remotes` entry in your config file."

5b. Branching 2.0 (i)
  Blog: https://supabase.com/blog/branching-2-0
    "Branching 2.0 which removes the Git requirement and makes it super simple to spin up new
     branches."
    "You can now create branches with Git, without Git, or a combination of both." Available
    through the dashboard, CLI, or Management API.
    "A Supabase branch is essentially a copy of your Supabase project, minus the data."
    "For those using separate Supabase projects for this, you no longer need to do so."
    "If your branch is a preview branch you can now choose to remove it or keep it open."
    "You, someone in your team, or the Supabase Assistant can then review the changes made via
     the merge page."
  Also: https://supabase.com/blog/branching-without-git-is-now-the-default

5c. HOW A BRANCH IS CREATED (i, docs/guides/deployment/branching/dashboard)
  Select "Create branch" from the branch selector. A new branch "is a clone of your base
  project," inheriting schema, Edge Functions, and configuration.
  With no Git repository, the dashboard applies the base project's migration history; if none
  exists, it creates an initial migration from a schema dump.
  Roles: users with the Developer role may "create, update, and delete preview branches" after
  the one-time Owner/Administrator setup.
  "Include data" toggle: requires the Point-in-Time Recovery add-on and creates a copy of
  production data. Without it: "By default, new branches do not start with any data or storage
  objects from your base project."
  Cost note on the same page (i): "Note: A branch uses a larger disk and matches the compute
  size of your project, which increases its cost."

5d. DIFF, RESET, MERGE, DELETE (i)
  Diff: the branch surface exposes schema diffing through the CLI - `supabase db diff` generates
  migration files; declarative schemas use `supabase db schema declarative sync`. There is no
  documented side-by-side schema diff screen in the branching docs.
  Reset: "A reset reruns all migrations in sequential order and drops existing data on the
  branch."
  Merge: branches "can only be merged to main"; preview-to-preview merging is not supported; a
  merge request must exist first.
  Delete / close: preview branches are "automatically deleted when a PR is merged or closed".
  Manual rollback of a bad migration: "push the latest changes, then delete the preview branch in
  Supabase and reopen it." - with the explicit cost "Any additional data changes made on the old
  preview branch are lost."
  CLI surface (i, https://supabase.com/docs/markdown/reference-beta/cli/branches*.md):
    supabase branches create, delete, get, list, pause, unpause, update
  Note the beta label: these live under docs/markdown/reference-beta/.

5e. COST - exact docs wording (i)
  Source: https://supabase.com/docs/guides/deployment/branching/pricing ("Manage Branching usage")
    "Each Preview branch is a separate environment with all Supabase services (Database, Auth,
     Storage, etc.). You're charged for usage within that environment-such as Compute, Disk Size,
     Egress, and Storage-the same as the project you branched from."
    "Branching charges are the sum of all these items."
    "Compute incurred by Preview branches is shown as "Branching Compute Hours" on your invoice.
     Other usage items are recorded against the branch itself and count toward your organization
     total, but are not listed separately per branch on your invoice."
    "Usage by Preview branches counts toward your subscription plan's quota. Branches are not
     covered by the Spend Cap."
    "Do Compute Credits apply to Branching Compute? No, Compute Credits do not apply to Branching
     Compute."
    "A branch running on the default Micro Compute size starts at $0.01344 per hour."
  Advice in the docs, verbatim: "Merge Preview branches as soon as they are ready" and "Delete
  Preview branches that are no longer in use."
  Dashboard branching page also says a branch uses a larger disk and matches project compute
  size, so "it increases its cost."
  Worked example from the docs: branch "XYZ" running 30 hours -> "Compute Hours Micro Branch
  XYZ" $0.4; "Egress Branch XYZ" $1; "Disk Size Branch XYZ" $0; subtotal $51.4; credits -$10;
  total $41.4.

5f. PAUSING - WHAT THE DOCS ACTUALLY SAY (i). IMPORTANT CORRECTION TO THE BRIEF.
  The brief assumed branches "pause when inactive". THE DOCS DO NOT SAY THAT. There is no
  documented automatic pause-when-inactive for branches. What exists:

  WHAT IS PAUSED (first-party URL):
    https://supabase.com/docs/guides/deployment/branching/troubleshooting
    "Paused branch: If someone paused the branch, it doesn't accept connections. Select Restore
     branch on the Branches page in the Supabase Dashboard, or run `supabase branches unpause
     <branch-name>`, then wait for the branch to come back up"
  So the paused thing is the branch ENVIRONMENT (its database/compute instance stops accepting
  connections). It is a manual action by a human.

  HOW TO PAUSE (first-party URLs):
    https://supabase.com/docs/markdown/reference-beta/cli/branches-pause.md
      "Pause a preview branch", usage `supabase branches pause [name] [flags]`
    https://supabase.com/docs/markdown/reference-beta/cli/branches-unpause.md
      "Unpause a preview branch", usage `supabase branches unpause [name] [flags]`
    Dashboard: "Restore branch" on the Branches page.
  No documented duration, no documented "paused branches cost nothing" rule, and NO automatic
  idle timeout for branches.

  WHAT IS NOT PAUSED, AND A TERMINOLOGY TRAP: the same word means two different things in the
  same product. The workflow STEP status PAUSED is unrelated to the branch-level pause:
    "PAUSED - The step finished with a warning, or was skipped on purpose. Later steps still
     run." (same troubleshooting page, in the workflow-step table).
  Anyone reading "paused" in Supabase docs has to work out which of the two is meant.

  WHAT A PAUSED BRANCH COSTS: NOT DOCUMENTED ANYWHERE. The pricing page says branch charges are
  Compute + Disk Size + Egress + Storage "the same as the project you branched from" and that
  compute shows as "Branching Compute Hours", with no line saying a paused branch stops
  billing. The only documented cost lever is DELETION ("Delete Preview branches that are no
  longer in use."). This is a real gap, not a reading error.

  THE ONLY AUTOMATIC PAUSE IS FREE PROJECTS (i, docs/guides/platform/free-project-pausing):
  "if it does not receive sufficient user database activity over the past week" a free-plan
  project is paused "over a 7-day period"; the project resumes "including data and
  configurations"; "You can restore a paused project for up to 1 year after it was paused"
  "because backups are only retained for a limited period". Paid projects are excluded.
  This free-project pause is the better model to copy for Stratum: it is automatic, it
  preserves data and configuration, and it has a stated 1-year restore window.

5g. Cost of a branch vs a project, for comparison (i)
  A full separate project on Pro is billed at the compute rate for its size, and Micro is
  $0.01344/hour = $10/month (studio source new-project.constants.ts). A branch is the same
  engine minus the data, with no fixed fee. So the economic argument for branches is: same
  unit economics as a project, one billing line instead of N, and the preview ones disappear when
  the PR closes.


================================================================================
6. LOCAL ACCESS STORY
================================================================================

6a. `supabase start` (i, docs/guides/local-development/cli/getting-started)
  "The most common thing you do with the CLI is run the full Supabase stack".
  "That stack runs in Docker containers, so you need a container runtime installed first."
  `supabase init` creates a project-scoped `supabase` directory containing `config.jsonc`; it
  does not sign in or connect to a hosted project.
  Local services: Postgres, Auth, Storage, Realtime, REST, GraphQL, Edge Functions, Studio,
  Mailpit, and an MCP endpoint. "All logs are stored in the local database under the
  `_analytics` schema."
  Exact ports (i):
    Studio      http://127.0.0.1:54323
    Mailpit     http://127.0.0.1:54324
    MCP         http://127.0.0.1:54321/mcp
    API         http://127.0.0.1:54321   (REST /rest/v1, GraphQL /graphql/v1,
                                         Edge Functions /functions/v1)
    Postgres    postgresql://postgres:postgres@127.0.0.1:54322/postgres
  So yes, the local Postgres is on 54322 and the local Studio on 54323.

6b. Native runtime, an alternative to Docker (i, docs/guides/local-development/docker-and-native-runtimes)
  The native runtime "runs each service as a process on your machine, with no container engine".
  Linux and macOS Apple silicon only; "Windows: Not supported. Use Docker." macOS Intel also
  unsupported. Needs tar and network on first start. Data in ~/.supabase/stacks/<id>/, downloads
  in ~/.supabase/cache/stack.
  Isolation caveat, verbatim: "Native processes share the host's process table and file locks",
  so several native projects are "less isolated from each other than containers are".
  Recommendation: "Use Docker" for multiple projects on one machine.
  Runtime selection: Docker, then Podman, then native; "The CLI records the runtime when it
  creates a local project and reuses it on every later start" - you cannot switch an existing
  project. Commands are experimental: "Their flags and output can change between releases."

6c. Port conflicts (i, docs/guides/local-development/running-multiple-local-projects)
  "The CLI assigns ports for each local project from the range 20000 to 32767 and keeps them
  stable across restarts."
  "`supabase init` writes fixed ports into the config file. The CLI treats a port in the file as
  an exact request. Two local projects that both request port `54321` can't run at the same
  time."
  Fix for new apps: run init with the setting turned on (SUPABASE_EXPERIMENTAL_STACK=1
  supabase init) so ports are auto-assigned. For existing projects, delete the port keys under
  api, db, db.pooler, studio, local_smtp, analytics, plus shadow_port, inspector_port,
  smtp_port, pop3_port, vector_port. CLI v2.121.0+ prints each moved endpoint, e.g.
  "api: 54321 -> 26199". Older versions fail with "The saved stack cannot adopt these changes".
  Env vars such as SUPABASE_API_PORT and SUPABASE_DB_PORT are treated as exact requests too.

6d. IS THERE A REAL TERMINAL INTO A HOSTED BRANCH? NO. This is the important negative, and
  the same answer holds for every Supabase product surface, including the new one.

  What exists:
    - A Postgres connection path. The dashboard exposes connection strings, and the CLI can
      target a hosted branch directly: `--remote=<branch>` (by name or UUID) and
      `--remote=<postgres-url>` ("That database, as a `postgres://` or `postgresql://` URL.
      Database commands only."). Commands that work against a hosted branch include db push,
      db dump, db pull, logs.
    - NOT a shell. There is no `supabase db shell`, no interactive psql into a hosted branch, no
      web terminal, no port forwarding, and no exec-into-the-machine anywhere in the Supabase
      docs, the CLI reference, or the Studio source.
    - The gap is acknowledged upstream: https://github.com/supabase/cli/issues/1980 "Add
      `supabase db shell` command to inspect databases" (i), opened Feb 21 2024 by
      @daniel-j-h. Body, verbatim: "When working on the database, every now and then having a
      `psql` shell is crucial e.g. for debugging, for inspecting, and so on." The user listed
      workarounds: for local, `docker exec -it supabase_db_portal psql -U postgres`; for remote,
      a shell script running a `postgres:15-bookworm` container with psql over SSL using the
      pooler host, database cert and `postgres.${PROJECT}` user. Asked for "a command like
      `supabase db shell` (or similar) that drops us into a `psql` shell in a postgres container
      with the matching postgres database version". Status: closed as not planned, label
      stale-closed, closed by a bot after 45 days of inactivity. NO maintainer decision.
    - Related, title only (ii): https://github.com/supabase/supabase/issues/4910 "Add psql
      command to connection strings section in database settings".

  CROSS-CHECK ON SUPABASE COMPUTE (the newest product, verified not assumed): the compute
  product page mentions no terminal, SSH, browser, or exec access at all (verified by fetching
  and grepping the live page). The private alpha blog contains no occurrence of "terminal",
  "SSH", or "exec". The agent guide documents only three interaction surfaces: "via the CLI,
  `supabase logs`, or the Management REST API". So the newest product repeats the same
  position: a URL and a log stream, never a shell.

  Bottom line for Stratum: Supabase gives you a database protocol, an HTTP URL and a log
  stream, never a shell. A "client link" that is only a URL is a weaker primitive than a real
  terminal session. This is the strongest "no local terminal / browser access story" data point
  in the whole competitive set.

6e. Community complaints about the local stack: see section 8e. Headline: "supabase start"
  pulls images sequentially (2-3 minutes on GitHub Actions CI), db reset is 21-90 seconds, WSL
  users report "Insane memory & disk usage running local", and the workarounds are to bypass the
  stack entirely.


================================================================================
7. SUPABASE COMPUTE ADDENDUM (private alpha, announced 2026-10-27)
================================================================================

This is the closest Supabase analogue to the Stratum model, so it is called out separately.

7a. Sources
  Blog (i): https://supabase.com/blog/supabase-compute-private-alpha "Supabase Compute: run your
    agents inside your project"
  Product page (i): https://supabase.com/compute  (waitlist at
    https://supabase.com/compute#waitlist)
  Agent guide (i): https://supabase.com/docs/guides/ai-tools/compute-private-alpha.md
  Marketing source in the repo (i):
    https://raw.githubusercontent.com/supabase/supabase/master/apps/www/app/(products)/compute/_components/WorkloadsSection.tsx
  GitHub discussion (i): https://github.com/orgs/supabase/discussions/52403 "Supabase Compute is
    in private alpha"
  Recap: https://supabase.com/blog/supabase-select-2026-recap

7b. THE THREE-WAY TERMINOLOGY SPLIT - this is a finding in itself
  THREE different vocabularies for the same product, from three first-party surfaces:

  (1) MARKETING (product page + WorkloadsSection.tsx): two workload shapes.
      WorkloadsSection.tsx, verbatim:
        label: 'Sandboxes'
        title: 'Isolated environments for agent code'
        paragraph: 'Execute code in a secure, isolated environment - one per task, per session, or per agent.'
        features: 'Per-session environment for executing code'
                  'Provision programmatically via the API or MCP server'
                  'Suspend and resume with state preserved'
        label: 'Services'
        title: 'Always-on backends in any language'
        paragraph: 'Transcription pipelines, embedding jobs, agent frameworks, and APIs - running as long as the work takes.'
        features: 'Auto-scaling for traffic surges'
                  'No wall-clock limits on execution'
                  'Any runtime, static binary, or Dockerfile'
                  'HTTP services, background jobs, and long-running pipelines'
        section heading: "One runtime, two shapes of work"
      Product page, verbatim:
        "ephemeral sandboxes for untrusted code and always-on HTTP services, on one runtime"
        "Scale to zero: idle sandboxes and services suspend automatically and resume in under a second"
        Agents can "provision and manage sandboxes and services programmatically" through the
        MCP server.

  (2) ALPHA BLOG (what actually shipped): SERVICES ONLY.
        "Sandboxes for AI agents aren't part of the alpha. If you need them, tell us that too."
        "Public services suspend when idle. Private services keep running."
        "A service can be restarted at any time, so save long-running work to Postgres."
        "There's no autoscaling, GPU, or persistent disk."
        "Every service gets all of your project's secrets."
        "It's for evaluation, not production, and it may change or end."
        "Only projects in us-west-2 can use it."
        "Deploy it with `supabase compute push`."
        "A service's settings are a few lines in `config.toml`, so your coding agent can write
         them and deploy the service for you."
        "The Management API also has alpha endpoints to deploy, list, and delete services."
        "Their logs show up on the Compute page in your dashboard."

  (3) AGENT GUIDE (the engineering noun): no "sandbox" noun at all.
        "A compute instance is one named service, packaged from a directory and run as one or
         more instances on the Supabase platform."
        runtimes: `node` / `deno` (default-exported `fetch` handler; "deploys are build-free and
          serve in ~15s") or `dockerfile` (any language; ~1-2 min build).
        spec: `size` = `2gb`|`4gb`, `exposure` = `public`|`private`, `instances` (copies kept
          running), `secrets_scope`.
        "Public: the service listens on `$PORT` (default 8080) and is reachable at
         `https://<project-ref>.supabase.co/compute/v1/<name>`."
        "Private: not reachable over HTTP; the service starts from its `ENTRYPOINT` and runs its
         own loop - consuming a queue, or performing a single task."
        "Treat instances as stateless: they can be replaced at any time. Durable state belongs in
         the user's database or storage."
        "A request during boot answers `compute instance <name> is starting` - retry within a
         few seconds. A 503 with `Retry-After` means the instances are saturated - scale up."
        "A public instance must accept connections on `$PORT` within 50 seconds of starting. One
         that misses that window is stopped and relaunched with a growing backoff."
        "Caution: Supabase Compute is in private alpha. If the CLI answers `Compute is not
         available for project <ref>.`, the project is not enrolled - request enrollment before
         continuing."
        Interaction: "via the CLI, `supabase logs`, or the Management REST API".
        Directory: `supabase/compute/`; `supabase compute push` uploads the directory minus
          `exclude` patterns; `supabase compute new` writes a default exclude list.
        Logs: `supabase logs --remote --service compute --resource <name>` with `--kind` app /
          requests / build output.
        Egress allowlist CIDRs: 44.246.156.159/32, 52.27.88.146/32, 44.237.218.47/32,
          2600:1f14:777:fa00::/56; `supabase network-restrictions update --append`.

  7c. PROMISE vs SHIPPED - the gap, stated plainly
    - "Suspend and resume with state preserved" (marketing, Sandboxes) is NOT in the alpha at
      all: "Sandboxes for AI agents aren't part of the alpha."
    - "idle sandboxes and services suspend automatically and resume in under a second" (marketing)
      is only true of PUBLIC services ("Public services suspend when idle"), and the agent guide
      says instances are stateless and "can be replaced at any time", so there is no documented
      state preservation on resume.
    - "Auto-scaling for traffic surges" (marketing, Services) is contradicted by the alpha blog:
      "There's no autoscaling, GPU, or persistent disk."
    - "Provision programmatically via the API or MCP server" (marketing, Sandboxes) is only
      true of services in the alpha: "The Management API also has alpha endpoints to deploy,
      list, and delete services." The agent guide does NOT document MCP provisioning of Compute
      (i) - it documents the CLI and the Management REST API only.
    - Billing: the product page makes no billing claim at all; the discussion says "It's free
      during the alpha." The blog says "Join the waitlist to try it for free."

  7d. THE NAMING COLLISION (verified) (i)
    "Compute" means two unrelated things at Supabase:
      1. Supabase Compute, the new agents-and-services product (private alpha).
      2. The long-standing DATABASE COMPUTE ADD-ONS - Nano, Micro, Small, Medium, Large, XL, 2XL,
         4XL, up to 16XL - documented at
         https://supabase.com/docs/guides/platform/compute-and-disk
    These have completely different price tables. A third-party migration guide conflates them.
    Third collision: the CLI command `supabase compute` vs the `compute` section in config.toml
    vs the `compute` route in the dashboard. Also worth noting: the internal log stream names
    still use the old "worker" spelling (COMPUTE_LOG_SUBSERVICES = requests: 'worker_ingress_logs',
    output: 'worker_guest_logs', builds: 'worker_api_logs'), with a code comment saying the values
    keep the pre-rename spelling "until the backend renames their log streams too".
    For Stratum: do not reuse a word that already means two things in your own product, and do
    not ship a marketing term (sandbox) that the engineering guide does not use (service).

  7e. LOCAL TERMINAL / BROWSER ACCESS FOR COMPUTE: NO - VERIFIED, NOT ASSUMED.
    Evidence (i):
      - The live product page, fetched and grepped: no mention of terminal, SSH, browser, or
        exec access.
      - The private alpha blog, fetched and grepped: no occurrence of "terminal", "SSH", or
        "exec".
      - The agent guide: interaction is "via the CLI, `supabase logs`, or the Management REST
        API". No shell, no SSH, no exec, no port forwarding, no web console.
    The only reachability is the public HTTPS URL for `exposure: public`; private services have
    no URL at all and are outbound-only. The only introspection surfaces are logs (CLI
    `supabase logs --service compute` and the Compute page in the dashboard). The product page
    mentions only "defining permitted external endpoints and ports per workload" - i.e. egress
    control, not access.
    So: a Supabase Compute instance is an HTTP service, not a machine you can log into.

  7f. Where Compute sits in the dashboard
    Route /project/$ref/compute exists; the nav label is "Compute" (PRODUCT_NAME = 'Compute' in
    apps/studio/lib/constants/compute.ts, CLI_NAME = 'compute'), listed in the PRODUCT group of
    NavigationBar.utils.tsx next to Edge Functions, marked isNew: true and gated by a feature
    flag. It is a top-level product nav item even though the product is private alpha and the
    project may not even be enrolled.
    The alpha failure mode is documented (i): "If the CLI answers `Compute is not available for
    project <ref>.`, the project is not enrolled". Enrolment is via the waitlist; the
    discussion (i) confirms us-west-2 only and "It's free during the alpha."

  7g. Supabase Compute community complaints
    - (i) github discussion 52403 "Supabase Compute is in private alpha" - the thread is an
      announcement, not a complaint thread. Two real feature requests are linked from it:
      "Python support for Edge Functions" and "More CPU time for Edge Functions". No complaints
      in the thread. Vote count not visible / not applicable.
    - (ii) https://www.reddit.com/r/Supabase/comments/1xgx286/where_do_you_run_the_work_that_doesnt_fit_in_an/
      "Where do you run the work that doesn't fit in an Edge Function..." - discussion of Compute
      as the home for long-running work. Title only, votes not visible.
    - (ii) NO COMPLAINT FOUND for "suspend losing state" as a community complaint. The agent
      guide itself tells users not to rely on state, so there is no surprise to complain about.
    - (ii) NO COMPLAINT FOUND for "a private alpha product is already a top-level nav item".
      The condition is real in the source (Compute is a nav item, gated by a flag) but I found no
      post complaining about it.
    - (ii) NO COMPLAINT FOUND for a community complaint specifically about the Compute vs
      database-compute naming collision. The collision is real and documented; only third-party
      write-ups conflate them.
    - (ii) Third-party writeup that conflates the two price tables:
      https://viberaven.dev/supabase-compute-private-alpha


================================================================================
8. COMMUNITY COMPLAINTS
================================================================================

Reminder: reddit pages could not be opened (blocked). Every reddit item is (ii) search snippet
only. Vote counts are not visible in search results and are reported as not visible. GitHub
items marked (i) were opened and read in full.

8a. PRICING SURPRISES
  - (ii) https://www.reddit.com/r/Supabase/comments/1ejaetg/so_much_for_the_spend_cap/
    "So much for the Spend Cap" (Aug 2024). Paraphrase: the poster was billed for 2,687 compute
    hours and found the spend cap did not cover the overage they expected it to. Consensus: the
    spend cap is not a hard ceiling on compute. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1h3uh3i/10_by_project/
    "$10 by project". Paraphrase: cost scales with the number of projects, each roughly
    $10/month of compute at the default size. Consensus: multi-project setups are where the bill
    surprises people. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1uzajr3/has_anyone_else_been_caught_out_by_a_surprise/
    "Has anyone else been caught out by a surprise Supabase bill?" Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1jt2qhb/charging_for_idle_time
    "Charging for Idle Time?" Title only - directly on-topic for idle branch and project cost.
    Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1uincqh/supabase_cost_140_for_vibecoder/
    "Supabase cost +140% for Vibecoder". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1q53eyd/more_than_2_projects
    "More than 2 projects". Title only - the free-plan project-count limit. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1sppz9k/misleading_pricing_and_tactics/
    "Misleading Pricing and Tactics". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/boltnewbuilders/comments/1m38o40/watch_out_supabase_pro_experience_25
    "WATCH OUT: Supabase Pro Experience (2/5)". Title only, different subreddit, aimed at
    vibe-coders discovering the Pro plan costs. Votes not visible.
  - (ii) https://github.com/orgs/supabase/discussions/17150 "Pricing needs to be a bit clearer".
    Title only. Votes not visible.
  - (i) Docs corroboration, not a complaint: "Branches are not covered by the Spend Cap."
    "There is no fixed fee for a Preview branch. You only pay for the usage it incurs."
  - (iii) NO COMPLAINT FOUND for "pausing branches to avoid quota charges" as a named user
    behaviour. Branch pausing in Supabase is a manual admin action, not a cost-saving feature
    people describe as a workflow.

8b. FAILED DEPLOYS, FAILED MIGRATIONS, BRANCHING FAILURES
  - (i) https://github.com/supabase/supabase/issues/23211 "Loss of data configuration when
    updating branches on Supabase" (closed, labels branching + bug, opened Apr 24 2024 by
    @Pierre-Saigot). Paraphrase: Auth config such as Site URL and the Google OAuth provider was
    silently reset on a branch update. The dashboard still displayed the correct value while API
    responses returned "localhost"; the workaround was to press save again, and Google provider
    settings had to be toggled off and on after every update. Fixed on the platform side
    (@sweatybridge, May 3 2024): "This has been fixed on the platform side." Consensus: a real
    class of bug where the UI and the actual config disagree.
  - (i) https://github.com/orgs/supabase/discussions/14598 "Local development workflow is
    painfully slow" (May 25 2023, akutruff). Paraphrase: applying one SQL change needs
    `supabase db reset`, which stalls at "Restarting containers..." for 21 seconds; the poster
    asks "Perhaps I'm doing it all wrong, or is this everyone else's DX as well?" Replies are
    community workarounds only (psql iteration, Sqitch, Studio/DBeaver editing, and the
    `--db-url postgresql://postgres:postgres@<LAN IP>:54322/postgres` trick because "localhost"
    triggers the slow container-restart path while a non-localhost URL "will consider it a remote
    database and only reset the database which is nearly instant"). A later commenter (May 2025)
    reports db reset takes "about 90 seconds". NO SUPABASE MAINTAINER RESPONSE in the thread.
  - (ii) https://www.reddit.com/r/Supabase/comments/1t5w4s8/branch_reset_doesnt_work_on_persistent_branches_i/
    "Branch reset doesn't work on persistent branches? I feel like I am ..." Title only. Votes
    not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1l277n3/is_there_a_way_to_reset_a_branch_database_in/
    "Is There a Way to Reset a Branch Database in Supabase (Remote), Especially After Manual
    Edits?" Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1fyx6qy/branch_deleted_without_any_warning
    "Branch deleted without any warning". Title only. This is the auto-delete-on-PR-close
    behaviour biting someone who expected persistence. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1qrj9ld/strange_behavior_with_branches/
    "Strange behavior with branches". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1lr1ecp/why_branching_is_so_bad/
    "Why branching is so bad?" Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1g5nzkp/this_guy_had_a_problem_with_supabase_when_it/
    "This guy had a problem with Supabase when it wasn't GA yet and now says he'll never use it
    again. How is it Supabase's fault?" Title only - a community member arguing that the platform
    is blamed for issues the poster caused. Votes not visible.
  - (i) Docs corroboration: "A DEAD migrate step stops the seed and deploy steps." and the
    recovery cost "Any additional data changes made on the old preview branch are lost."

8c. BRANCHING vs PREVIEW vs ENVIRONMENT CONFUSION
  - (ii) https://www.reddit.com/r/Supabase/comments/1te9s7b/branching_20_became_the_default_last_week_tried/
    "Branching 2.0 became the default last week. Tried it on production. Two things bit me."
    Title only, but this is the flagship example of the shape the brief asked for. Votes not
    visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1t4jsxw/branching_without_git_is_now_the_defa
    "Branching without Git is now the default on Supabase". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1ldvhvn/dev_and_prod_environment_options/
    "Dev and prod environment options". Title only - the environment-naming confusion. Votes not
    visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1l79o7d/how_do_you_manage_environments/
    "How do you manage environments?" Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1jl0xcw/environments/
    "environments". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1uq0b09/moving_on_from_supabase/
    "Moving on from Supabase". Title only - churn narrative. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1k58f0d/supabase_series_d_ama/
    "Supabase Series D + AMA". Title only - the AMA where environments were discussed. Votes not
    visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1m1feb7/lw15_introducing_branching_20/
    "LW15 - Introducing Branching 2.0". Title only. Votes not visible.
  - (i) Docs corroboration for the confusion: the same object is called a "branch", a "preview
    branch", a "persistent branch", a "preview environment" and a "branching environment"
    across five different doc pages, and "Managing Environments"
    (docs/guides/deployment/managing-environments) does not use the word ephemeral at all - it
    describes only Git branches mapped to local/staging/production projects.

8d. ENV VARS AND SECRETS EDITING UX
  - (i) https://github.com/orgs/supabase/discussions/44505 "Dashboard Bug: Cannot Edit/Delete Edge
    Function Secrets (Project Ref: hbaflbmfptobyfqbudrt)" (opened Apr 3 2026, 0 comments, no
    maintainer response). Paraphrase: in Dashboard > Project Settings > Edge Functions > Secrets
    the user can view secrets but cannot edit or delete them; "Delete attempts fail (no change
    after confirming)" and "There's no reliable way to edit/update existing values in the UI."
    Blast radius described: blocked from updating SUPABASE_ANON_KEY, CORS_ALLOWED_ORIGINS and
    APP_BASE_URL, causing "401 Unauthorized / 'Invalid JWT'" errors, CORS preflight failures and
    a "resolveRole: DB query timeout" that left the dashboard stuck on "Pending". The ask was a
    non-CLI workaround. Status: unresolved, zero replies.
  - (ii) https://www.reddit.com/r/Supabase/comments/1lllpyz/environment_variables_edit_location_missing/
    "Environment Variables edit location missing". Title only. Votes not visible.
  - (ii) https://www.answeroverflow.com/m/1392447356560998555 "how do i add supabase secrets from
    the website?" Title only. Votes not applicable.
  - (ii) https://www.reddit.com/r/Supabase/comments/1i6r8gg/how_to_load_production_supabase_anon_key_and_jwt/
    "How to load production supabase anon key and jwt secret in local setup?" Title only. Votes
    not visible.
  - (i) Docs corroboration: "Secrets set for one branch are not automatically available in other
    branches." and "Local development and production load secrets differently, so set them in
    both."
  - (iii) NO COMPLAINT FOUND for service_role key exposure as a UI complaint. The docs are
    explicit about it ("Only use in backend components of your app", "bypassing Row Level
    Security", "Policies never apply to a secret key") and I found no user post complaining about
    the dashboard exposing it.

8e. LOCAL DEV PAIN, DOCKER CONFLICTS, AND WANTING A SHELL INTO A HOSTED BRANCH
  - (i) https://github.com/supabase/cli/issues/2724 "Starting supabase services with "supabase
    start" on clean environment is slow" (opened Oct 2 2024 by @interstella-5555, closed).
    Paraphrase: "Starting containers with `supabase start` takes around 2-3 minutes on Github
    Actions CI." Two causes: "A lot of that time comes from downloading the images sequentially"
    and excluded services still get downloaded - "I excluded realtime and it still downloaded it
    (although it did not start it)". Requested: pull images in parallel first, and do not
    download images for excluded services. Log evidence in the issue shows the Postgres image
    pull alone taking ~1m35s with registry rate-limit retries ("Retrying after 4s"). Consensus:
    cold start is dominated by sequential image pulls, and it hurts CI worst.
  - (i) https://github.com/supabase/cli/issues/1980 "Add `supabase db shell` command to inspect
    databases" - see section 6d. Closed as not planned by a stale-bot after 45 days, no
    maintainer decision. This is the canonical "I want a real shell" complaint.
  - (ii) https://github.com/supabase/cli/issues/4244 "Improve local development UX to reduce
    reliance on production". Title only.
  - (ii) https://www.reddit.com/r/Supabase/comments/1fy6hjq/wsl_insane_memory_disk_usage_running_local
    "WSL - Insane memory & disk usage running local". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1gwxpm6/supabase_local_development_using_significant/
    "Supabase local development using significant energy. Can I just use the necessary
    containers?" Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1m1c9r8/is_it_just_me_or_local_dev_on_supabase_is_really/
    "Is it just me or local dev on supabase is really hard and frustrating?" Title only. Votes
    not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1p9yxod/supabase_local_dev_environment/
    "Supabase local dev environment". Title only. Votes not visible.
  - (ii) https://reddit.com/r/Supabase/comments/1qrxcc9/multiple_local_project "multiple local
    project". Title only. Votes not visible.
  - (ii) https://github.com/swyxio/swyxdotio/issues/496 "What to do when `supabase start` doesn't
    work - Bind for 0.0.0.0:54322 failed: port is already allocated and ERROR: schema "aut..."
    Title only - direct evidence of the 54322 port collision. Votes not visible.
  - (ii) https://github.com/brunoccalmeida/supabase-app-hardening/issues/155 "Docker best
    practices for the local Supabase stack (stop, resources, cleanup)". Title only.
  - (i) Docs corroboration: "Two local projects that both request port `54321` can't run at the
    same time." and the native runtime's "Native processes share the host's process table and
    file locks".
  - (iii) NO COMPLAINT FOUND for a reddit post specifically asking for a browser-based terminal
    into a hosted branch. The demand for a shell exists (cli issue 1980, and the psql-container
    workarounds people build) but nobody framed it as "browser terminal into a branch".

8f. DASHBOARD IA OVERLOAD
  - (i) https://github.com/orgs/supabase/discussions/33670 "Upcoming breaking change to Dashboard
    Navigation" (announced by maintainer MildTomato; "now been fully rolled out"). What changed:
    "Navigation will focus on 1 Organization at a time"; separate sidebars for Projects and
    Organizations; the account dropdown moved to the top right, "always visible"; auto-redirect
    to the last active org; a new /organizations page; account settings moved out of org
    context; consolidated per-org notification banners; opt-out via feature previews.
    Real user feedback in-thread: keneasson reported both accounts "100% borked" with an empty
    overview and unselectable projects in Chrome while Firefox worked (resolved by restarting
    Chrome); CyntiBinti hit "a constant loading `Your Organisations` screen" in Chrome (same
    fix); kanertuncel asked "Hover transition on navigation could be optional"; marcelscruz asked
    to "switch to a project in a different org directly in the projects dropdown" while keeping
    the current tab (e.g. Table editor) - the maintainer replied they have "a prototype of this."
  - (ii) https://www.reddit.com/r/Supabase/comments/1tn24p9/project_menu_disappeared_does_anybody_have_the/
    "Project menu disappeared. Does anybody have the same..." Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1kskdos/how_are_the_dashboards_so_frequently_broken
    "How are the dashboards so frequently broken???" Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/1jvau1m/github_conflicts_dashboard_error/
    "Github conflicts - Dashboard error". Title only. Votes not visible.
  - (ii) https://www.reddit.com/r/Supabase/comments/120oh2p/why_is_supabase_dev_experience_so_terrible/
    "Why is supabase dev experience so terrible?" Title only. Votes not visible.
  - (i) https://supabase.com/changelog/33670-upcoming-breaking-change-to-dashboard-navigation
    the changelog entry for the same change.
  - (iii) NO COMPLAINT FOUND for a complaint about the literal "SQL (new)" nav label, because
    that label does not exist in the product. The real analogue is the Table Editor / SQL Editor
    / Explorer three-way split, which the sources show exists (Table Editor and SQL Editor are
    separate nav items; Explorer is a third, feature-preview item) but I found no user post
    complaining about that specific split.

8g. SUPPORT AND GITHUB ISSUE RESPONSIVENESS
  - (i) https://github.com/orgs/supabase/discussions/37791 "Concerned about support response
    times" (Aug 8 2025, Pro plan customer gmoralesmot1988). Paraphrase: a failed backup restore
    left the project unusable for more than 24 hours; a ticket was submitted immediately and no
    response came, not even an acknowledgement email. The poster believed "the Pro Plan support
    should respond within 1 business day for all severities." A collaborator replied there was
    no guaranteed response time for Pro and linked the SLA. The poster: "for a backend/server
    service clear and timely communication is key." Supabase's own maintainer tylerfontaine
    (responsible for support) apologised and explained the missing acknowledgement came from "a
    race condition in automatic assignment to the infrastructure team for certain issues,
    including failed restores", adding "That's been resolved." No response-time target was
    confirmed.
  - (ii) https://github.com/supabase/supabase/issues/45479 "Account email change request - lost
    access to current email (Ticket SU-355151, 22 days no response)". Title only. Votes not
    visible.
  - (ii) https://github.com/orgs/supabase/discussions/47200 "Supabase Support's mean time-to-
    response for urgent inquiries when on Pro plan". Title only.
  - (ii) https://github.com/supabase/supabase/issues/51134 "Production DB down 12+ hours in
    us-east-2: Postgres never restarts after compute resize, API reports ACTIVE_HEALTHY,
    restore-to-new-project stuck COMING_UP (no reply on Urgent tickets SU-490754 / SU-490831)".
    Title only, and highly relevant on two counts: no reply on urgent tickets, and the status
    API reporting ACTIVE_HEALTHY while the database was down - a health-signal reliability
    complaint.
  - (ii) https://github.com/orgs/supabase/discussions/43795 "Production Supabase down and nobody
    responding". Title only.
  - (ii) https://www.reddit.com/r/Supabase/comments/1h40khb/supabase_support_is_worst
    "Supabase support is worst". Title only. Votes not visible.
  - (ii) https://reddit.com/r/Supabase/comments/1fzg0kl/environment_down_for_more_than_12_hours_and
    "Environment Down for more than 12 hours and Support from supabase won't help". Title only.
    Votes not visible.
  - (i) A second maintainer-responsiveness data point, already opened above: cli issue 1980 was
    closed by a bot after 45 days of inactivity with no maintainer decision on a request that
    predates the current team structure.
  - (i) Third data point, from discussion 33670: when the new navigation broke accounts in
    Chrome, the resolution was a support ticket and a browser restart, not a product fix.
  - (i) Positive counter-example: when a Supabase engineer owns the problem they fix it fast -
    cli issue 2724 ("supabase start is slow", Oct 2024) is closed, and the fix moved to parallel
    image pulls and skipping excluded services.


================================================================================
9. INTERACTION PATTERNS WORTH ADOPTING (and how they map onto Stratum)
================================================================================

9.1. PREVIEW BRANCH = EPHEMERAL CLONE, AUTO-DELETE, HOURLY BILLED, NOT SPEND-CAPPED.
    Pattern: an environment is created from a base, exists only while the work exists, and
    disappears when the work is merged or abandoned. Billing follows the clock, not a fixed fee.
    Why it works: the decision to keep an environment alive is pushed into the moment the
    change is finished, and the cost of keeping it is visible on the same screen.
    Maps onto "set" (a named group/preset of machines): a set can have a preview twin, created
    from the set's current state, with the SAME name plus a preview marker, torn down when the
    merge lands. The warning to carry over: Supabase had to document "Branches are not covered
    by the Spend Cap", so if Stratum offers a spend cap it must cover preview sets or it will
    generate the same surprise-bill complaints.
    Maps onto "snapshot": a preview set is created from a snapshot of the parent set. Supabase's
    explicit warning applies - "A reset reruns all migrations in sequential order and drops
    existing data on the branch" and "Any additional data changes made on the old preview branch
    are lost". Stratum should make snapshot-loss explicit in the reset action, not discoverable.
    Backend change: YES - needs a lifecycle (create from snapshot, auto-teardown on merge,
    hourly metering, an exemption or inclusion rule in the spend cap) plus a real reset that is
    defined as "rebuild from snapshot, discard drift".

9.2. THE ENVIRONMENT SWITCHER LIVES IN THE GLOBAL HEADER, NOT IN THE SIDEBAR.
    Pattern: one branch/project dropdown in the top bar, identical for every product, always in
    the same place; the sidebar lists products only.
    Why it works: the context (which environment am I in?) is separated from the navigation
    (where am I going?), and no product page has to re-implement context switching.
    Maps onto Stratum: a single "set / machine" selector in the top bar, above and independent
    of the product nav. Pure UI: YES, no backend change, provided client link and set already
    exist as addressable objects.

9.3. PER-STEP WORKFLOW STATUS WITH NAMED TERMINAL STATES, AND LOGS ONE CLICK AWAY.
    Pattern: a pipeline shows per-step states CREATED / RUNNING / EXITED / PAUSED / DEAD, where
    DEAD blocks dependent steps and PAUSED is a warning that continues, plus a "View logs"
    button on the failed step. Recovery is documented per failure class.
    Why it works: it separates "this step warned" from "this step failed", and it makes the
    difference between a skipped step and a broken step visible instead of guessing.
    Maps onto Stratum: same vocabulary for component install and origin provisioning runs, and
    a per-step log link. Also adopt the agent-health rule from 3g: "finding, clear, or unable
    to assess" rather than a binary.
    Backend change: PARTIAL - the status model must be stored per step (state, error detail, log
    pointer); the rendering is UI.

9.4. AUTO-GENERATED CREDENTIALS AND SNIPPETS, WITH A ONE-SYMBOL MENTAL MODEL.
    Pattern: the platform generates the URL and the keys at creation time and hands back a
    ready-to-paste snippet in the user's language, and it teaches one rule for which key goes
    where: the publishable key "is taped to the front door, and it only opens the lobby", the
    secret key is the master key and "Policies never apply to a secret key".
    Why it works: no decision is required to start (the key and the URL already exist), and the
    privilege question is answered once, in words, instead of per product.
    Maps onto Stratum: the client link should carry its own generated credential/URL and the
    dashboard should offer the snippet in the client's language. Also copy the safe-default
    stance: the low-privilege credential is the one that is safe to paste into a browser.
    Backend change: YES for credential issuance (per-link, revocable, scoped); the snippet
    generator is UI.

9.5. THE EPHEMERAL/RUNTIME WORKLOAD IS AN HTTP SERVICE, NOT A LOGIN-ABLE MACHINE.
    Pattern (Supabase Compute): a named service, packaged from a directory, run as one or more
    instances with an explicit exposure choice (public URL vs private, outbound-only), an
    explicit size, an explicit secrets scope, and an explicit statelessness contract - "Treat
    instances as stateless: they can be replaced at any time. Durable state belongs in the
    user's database or storage." Idle public services suspend; private services keep running.
    Why it works (and the gap): the exposure decision is a single named field with an obvious
    consequence, and the state rule is stated once and bluntly. But the marketing page, the
    alpha blog and the engineering guide use three different vocabularies and promise three
    different things (sandbox state preservation, auto-scaling, MCP provisioning) that the alpha
    does not ship.
    Maps onto Stratum: component = a named service with exposure / size / instance-count /
    secret-scope fields, a public URL or a private outbound-only mode, and a stated stateless
    contract. The Stratum "machine" concept is the thing Supabase does NOT have - Supabase has
    no shell, no port forwarding, no exec, on any surface including the brand new one. If
    Stratum keeps a real terminal, that is a genuine differentiator, but it must be a different
    noun and a different mental model from "component", and the Stratum client link (terminal
    or browser) is the access primitive Supabase conspicuously lacks.
    Backend change: YES - service packaging, exposure routing, instance lifecycle, idle
    suspend with a defined state contract, and metering per instance-hour.

9.6. WORTH STEALING AND WORTH AVOIDING - a short list.
    Steal: the branch-in-the-header switcher; the explicit ephemeral-vs-persistent split with
    auto-teardown; the per-step status vocabulary with one-click logs; the priced-at-the-point-
    of-choice compute picker (hourly AND monthly shown next to every size); the free-plan
    auto-pause with a one-year restore window as the model for "pause without losing work";
    the one-line secret rule.
    Avoid: a nav that mixes products and operations (Supabase's 15-item project sidebar, plus
    the flag-driven "Issues or Advisors" slot that renames itself, is the kind of IA that
    produces "Project menu disappeared" posts); shipping a private-alpha product as a
    top-level nav item behind a flag (Compute is exactly this); two near-identical editors
    (SQL Editor and Explorer) side by side; the term "compute" meaning two unrelated things;
    one word meaning two things (branch-level "paused" vs step-level "PAUSED"); calling
    something a "sandbox" in marketing while the docs say "service" and the guide says
    "stateless"; and marketing a suspend/resume-with-state guarantee that the shipped alpha
    does not have.


================================================================================
10. EVERY URL USED
================================================================================

Supabase docs (all fetched, most via the .md variants for exact wording):
  https://supabase.com/docs/llms.txt  - full docs index, 1048 lines, used for IA
  https://supabase.com/docs/guides/deployment/branching
  https://supabase.com/docs/guides/deployment/branching/dashboard
  https://supabase.com/docs/guides/deployment/branching/configuration
  https://supabase.com/docs/guides/deployment/branching/working-with-branches
  https://supabase.com/docs/guides/deployment/branching/troubleshooting
  https://supabase.com/docs/guides/deployment/branching/github-integration
  https://supabase.com/docs/guides/deployment/branching/pricing
  https://supabase.com/docs/guides/deployment/managing-environments
  https://supabase.com/docs/guides/deployment/database-migrations
  https://supabase.com/docs/guides/deployment/going-into-prod
  https://supabase.com/docs/guides/getting-started/features
  https://supabase.com/docs/guides/getting-started/api-keys
  https://supabase.com/docs/guides/getting-started/quickstarts/nextjs
  https://supabase.com/docs/guides/observability/logs
  https://supabase.com/docs/guides/observability/advisors
  https://supabase.com/docs/guides/observability/automate-with-agents/health
  https://supabase.com/docs/guides/functions/secrets
  https://supabase.com/docs/guides/platform/manage-your-usage/branching
  https://supabase.com/docs/guides/platform/free-project-pausing
  https://supabase.com/docs/guides/platform/compute-and-disk - database compute add-ons, naming collision
  https://supabase.com/docs/guides/local-development/cli/getting-started
  https://supabase.com/docs/guides/local-development/docker-and-native-runtimes
  https://supabase.com/docs/guides/local-development/local-and-hosted-projects
  https://supabase.com/docs/guides/local-development/running-multiple-local-projects
  https://supabase.com/docs/guides/ai-tools/compute-private-alpha.md
  https://supabase.com/docs/markdown/reference-beta/cli/branches-pause.md
  https://supabase.com/docs/markdown/reference-beta/cli/branches-unpause.md
  https://supabase.com/docs/markdown/reference-beta/cli/branches-create.md
  https://supabase.com/docs/markdown/reference-beta/cli/branches-list.md
  https://api.supabase.com/api/v1#tag/environments/post/v1/projects/%7Bref%7D/branches - branch status API
  https://supabase.com/docs/guides/cli/local-development/supabase-init - 404, does not exist; the
    live path is guides/local-development/cli/getting-started

Supabase product pages, blog, changelog:
  https://supabase.com/blog/branching-2-0
  https://supabase.com/blog/branching-without-git-is-now-the-default
  https://supabase.com/blog/supabase-compute-private-alpha
  https://supabase.com/compute - compute marketing page, workloads and scale-to-zero claims
  https://supabase.com/compute#waitlist - compute waitlist
  https://status.supabase.com/ - status page, HTTP 200 confirmed
  https://supabase.com/changelog/33670-upcoming-breaking-change-to-dashboard-navigation

Supabase Studio and www source (supabase/supabase, master):
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/Navigation/NavigationBar/NavigationBar.utils.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/ProjectLayout/LayoutHeader/MobileMenuContent/mobileProductMenuRegistry.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/Navigation/LayoutHeader/LayoutHeader.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/AppLayout/BranchDropdown.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/AppLayout/StatusBanner.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/layouts/AppLayout/AppLayoutDropdown.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/Sidebar.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/Home/Home.constants.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/Home/ProjectList/ProjectCardStatus.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/ConnectSheet/Connect.constants.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/ProjectCreation/ProjectCreation.schema.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/components/interfaces/ProjectCreation/ProjectCreation.constants.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/data/projects/new-project.constants.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/lib/constants/compute.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/lib/constants/index.ts
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/routes/project/$ref/editor.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/studio/routes/project/$ref/sql.tsx
  https://raw.githubusercontent.com/supabase/supabase/master/apps/www/app/(products)/compute/_components/WorkloadsSection.tsx - compute marketing copy source
  https://github.com/supabase/supabase/tree/master/apps/studio/routes/project/$ref - route listing

GitHub issues and discussions opened and read:
  https://github.com/supabase/supabase/issues/23211 - loss of data configuration on branch update
  https://github.com/supabase/cli/issues/2724 - supabase start slow on clean environment
  https://github.com/supabase/cli/issues/1980 - add supabase db shell command
  https://github.com/orgs/supabase/discussions/33670 - upcoming breaking change to dashboard navigation
  https://github.com/orgs/supabase/discussions/14598 - local development workflow is painfully slow
  https://github.com/orgs/supabase/discussions/37791 - concerned about support response times
  https://github.com/orgs/supabase/discussions/44505 - cannot edit/delete edge function secrets
  https://github.com/orgs/supabase/discussions/52403 - Supabase Compute is in private alpha

GitHub issues and discussions title only (search snippet):
  https://github.com/supabase/cli/issues/4244 - improve local development UX
  https://github.com/supabase/supabase/issues/45479 - account email change, 22 days no response
  https://github.com/supabase/supabase/issues/4910 - add psql command to connection strings
  https://github.com/supabase/supabase/issues/51134 - production DB down 12+ hours
  https://github.com/orgs/supabase/discussions/43795 - production Supabase down and nobody responding
  https://github.com/orgs/supabase/discussions/47200 - support mean time-to-response for Pro
  https://github.com/orgs/supabase/discussions/17150 - pricing needs to be a bit clearer
  https://github.com/brunoccalmeida/supabase-app-hardening/issues/155 - docker best practices for local stack
  https://github.com/swyxio/swyxdotio/issues/496 - supabase start port 54322 already allocated

Reddit (all search snippet only, WebFetch blocked, votes not visible):
  https://www.reddit.com/r/Supabase/comments/1lr1ecp/why_branching_is_so_bad/
  https://www.reddit.com/r/Supabase/comments/120oh2p/why_is_supabase_dev_experience_so_terrible/
  https://www.reddit.com/r/Supabase/comments/1te9s7b/branching_20_became_the_default_last_week_tried/
  https://www.reddit.com/r/Supabase/comments/1qrj9ld/strange_behavior_with_branches/
  https://www.reddit.com/r/Supabase/comments/1jl0xcw/environments/
  https://www.reddit.com/r/Supabase/comments/1ldvhvn/dev_and_prod_environment_options/
  https://www.reddit.com/r/Supabase/comments/1l79o7d/how_do_you_manage_environments/
  https://www.reddit.com/r/Supabase/comments/1l277n3/is_there_a_way_to_reset_a_branch_database_in/
  https://www.reddit.com/r/Supabase/comments/1t5w4s8/branch_reset_doesnt_work_on_persistent_branches_i/
  https://www.reddit.com/r/Supabase/comments/1fyx6qy/branch_deleted_without_any_warning
  https://www.reddit.com/r/Supabase/comments/1g5nzkp/this_guy_had_a_problem_with_supabase_when_it/
  https://www.reddit.com/r/Supabase/comments/1uq0b09/moving_on_from_supabase/
  https://www.reddit.com/r/Supabase/comments/1k58f0d/supabase_series_d_ama/
  https://www.reddit.com/r/Supabase/comments/1m1feb7/lw15_introducing_branching_20/
  https://www.reddit.com/r/Supabase/comments/1t4jsxw/branching_without_git_is_now_the_defa
  https://www.reddit.com/r/Supabase/comments/1ejaetg/so_much_for_the_spend_cap/
  https://www.reddit.com/r/Supabase/comments/1h3uh3i/10_by_project/
  https://www.reddit.com/r/Supabase/comments/1uzajr3/has_anyone_else_been_caught_out_by_a_surprise/
  https://www.reddit.com/r/Supabase/comments/1jt2qhb/charging_for_idle_time
  https://www.reddit.com/r/Supabase/comments/1uincqh/supabase_cost_140_for_vibecoder/
  https://www.reddit.com/r/Supabase/comments/1q53eyd/more_than_2_projects
  https://www.reddit.com/r/Supabase/comments/1sppz9k/misleading_pricing_and_tactics/
  https://www.reddit.com/r/Supabase/comments/1lllpyz/environment_variables_edit_location_missing/
  https://www.reddit.com/r/Supabase/comments/1i6r8gg/how_to_load_production_supabase_anon_key_and_jwt/
  https://www.reddit.com/r/Supabase/comments/1fy6hjq/wsl_insane_memory_disk_usage_running_local
  https://www.reddit.com/r/Supabase/comments/1gwxpm6/supabase_local_development_using_significant/
  https://www.reddit.com/r/Supabase/comments/1m1c9r8/is_it_just_me_or_local_dev_on_supabase_is_really/
  https://www.reddit.com/r/Supabase/comments/1p9yxod/supabase_local_dev_environment/
  https://reddit.com/r/Supabase/comments/1qrxcc9/multiple_local_project
  https://www.reddit.com/r/Supabase/comments/1tn24p9/project_menu_disappeared_does_anybody_have_the/
  https://www.reddit.com/r/Supabase/comments/1kskdos/how_are_the_dashboards_so_frequently_broken
  https://www.reddit.com/r/Supabase/comments/1jvau1m/github_conflicts_dashboard_error/
  https://www.reddit.com/r/Supabase/comments/1h40khb/supabase_support_is_worst
  https://reddit.com/r/Supabase/comments/1fzg0kl/environment_down_for_more_than_12_hours_and
  https://www.reddit.com/r/Supabase/comments/1xgx286/where_do_you_run_the_work_that_doesnt_fit_in_an/
  https://www.reddit.com/r/boltnewbuilders/comments/1m38o40/watch_out_supabase_pro_experience_25
  https://www.answeroverflow.com/m/1392447356560998555 - how do i add supabase secrets from the website
  https://www.answeroverflow.com/m/1423661934317801632 - ipv4 add-on charges on supabase branches

Third-party:
  https://viberaven.dev/supabase-compute-private-alpha - conflates the two "compute" price tables
  https://supabase.com/blog/select-2026-build-anything - MCP server story, referenced not read
  https://supabase.com/blog/explorer-and-notebooks-investigations-your-team-can-rerun - search result only
