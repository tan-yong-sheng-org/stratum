# Competitive research: Coder (coder.com)

Date: 2026-12-23. Scope: UX and IA patterns only, for the stratum redesign.
Target concepts: machine, origin, component, set, client link, snapshot.

## How this was researched, and what could not be read

- First-party: product docs (coder.com/docs), the coder/coder GitHub repo, and the
  actual frontend source read via the GitHub API (not screenshots). Every UI label
  quoted below was read out of the source file named next to it.
- Community: GitHub issues and discussions read directly via `gh api` (state,
  reaction count and comment count all fetched, not estimated). Two independent
  hands-on blog reviews fetched in full. Hacker News thread fetched in full.
- **Reddit could not be fetched from this environment.** Verified failures:
  WebFetch on www.reddit.com and reddit.com ("unable to fetch"), `curl` on the
  .json API (HTTP 403), magpie web_fetch on old.reddit.com (login wall). Reddit
  URLs below are therefore marked "snippet only" and come from search-engine
  summaries of the threads, not from the threads themselves. Nothing in this file
  claims a Reddit quote that was not read.
- Repo metadata fetched live: coder/coder, AGPL-3.0, 17,708 stars, 1,731 forks,
  747 open issues, last push 2026-12-22.
- Where no community complaint could be found for a sub-question, the file says
  so plainly rather than substituting marketing copy.

---

# 0. Raw material for the IA comparison

## 0.1 Actual top-level navigation of the Coder web UI

Coder does **not** use a left sidebar for global navigation. The shell is a
sticky top navbar (`site/src/modules/dashboard/Navbar/NavbarView.tsx`). Read out
of source, in order, left to right:

- Product logo -> links to `/workspaces`
- "Workspaces" -> `/workspaces`
- "Templates" -> `/templates`
- "Agents" -> `/agents` (rendered only when `canCreateChat` is true)
- Support links (per-deployment configured, rendered as icon buttons)
- Proxy menu ("Proxy settings", `ProxyMenu.tsx` - per-workspace proxy configuration)
- "Admin settings" dropdown button (`DeploymentDropdown.tsx`, `AdminSettings.tsx`)
- Notifications inbox (`NotificationsInbox`)
- User dropdown (avatar menu: "Account" -> `/settings/account`, "Install CLI" ->
  `/install`, "Install Coder Desktop", "Sign out"; `UserDropdownContent.tsx`)

"Admin settings" dropdown items, exactly as labelled, with the permission that
gates each (`site/src/modules/dashboard/Navbar/AdminSettings.tsx`):

- "Deployment" -> `/deployment`
- "Organizations" -> `/organizations` (always available; the rest are gated)
- "AI" -> `/ai/settings`
- "Audit logs" -> `/audit`
- "Connection logs" -> `/connectionlog`
- "AI sessions" -> `/ai-gateway/sessions`
- "Healthcheck" -> `/health`

A **left sidebar** does exist, but it is a *page-local* sidebar, not global nav:

- On the workspace detail page the sidebar has exactly two captions:
  "Resources" and "History" (`site/src/pages/WorkspacePage/ResourcesSidebar.tsx`,
  `HistorySidebar.tsx`).
- On the template detail page the navigation is a horizontal tab strip:
  "Docs", "Files", "Resources", "Versions", "Embed", "Insights", "Prebuilds"
  (`site/src/pages/TemplatePage/TemplateLayout.tsx`; "Insights" is gated on
  `canUpdateTemplate || canReadInsights`, "Prebuilds" is behind a feature flag).

Docs-site sidebar (coder.com/docs), for reference only - this is the docs
navigation, not the app: "Home", "Get started", "Install", "Templates",
"Workspaces", "Coder Agents", "AI Governance", "Agent Relay", "MCP server",
"Administration", "Reference", "Support".

Marketing site pillars (coder.com/product): "Coder Workspaces", "Templates",
"Lifecycle and cost", "Identity and access", "Networking", "Infrastructure",
"Developer access", "Coder Agents", "Coder AI Governance", "Self-hosted and
open source".

## 0.2 Persistent vs temporary / ephemeral environments

Coder does not have a separate "ephemeral workspace" object. Persistence is a
property of the **resource** inside a Terraform template, and the lifecycle
knobs live on the template plus a per-workspace schedule.

Lifecycle states, exact labels (`coder.com/docs/user-guides/workspace-lifecycle`):
- "Running" - started and ready for connections
- "Stopped" - ephemeral resources destroyed, persistent resources idle
- "Deleted" - all resources destroyed, record and build history kept
- "Failed" - failure during provisioning, no resource consumption
- "Unhealthy" - resources provisioned but the agent cannot facilitate connections

Runtime status labels read out of `site/src/utils/workspace.tsx`
(`getDisplayWorkspaceStatus`): "Loading", "Running", "Starting", "Stopping",
"Stopped", "Deleting", "Deleted", "Canceling", "Canceled", "Failed", and a
`pending` state whose label is computed from the provisioner job
(`getPendingStatusLabel`). Status indicator variants map to: active->pending,
inactive->inactive, success->success, error->failed, danger->warning,
warning->warning. The indicator prefixes the text with a screen-reader-only
"Workspace status:".

Schedule vocabulary (`docs/templates/managing-templates/schedule.md`,
`docs/workspaces/workspace-scheduling.md`):
- "Schedule" section on the template, with subsections "Default autostop",
  "Autostop requirement", "Allow users scheduling", "Failure cleanup",
  "Dormancy threshold", "Dormancy auto-deletion", "User quiet hours"
- Per-workspace: "Stop after", "Auto-stop", "Auto-start", and the term
  "autostop deadline"
- "Activity detection" and "What counts as workspace activity"; the workspace
  header can show when and why the autostop deadline last changed
- "Keep a workspace running without a connection"
- Templated defaults are `default_ttl` and `activity_bump` (field names used in
  the issue tracker and Terraform)

Template versions: templates are versioned; each version is a Terraform run
against a version id. The template page has a "Versions" tab
(`TemplateVersionsPage`, `VersionsTable`, `VersionRow`). Build reasons are
labelled per initiator (`utils/workspace.tsx`): "API", "Dashboard", "CLI",
"SSH connection", "VSCode connection", "JetBrains connection", "Autostart",
"Autostop", "Dormancy", "Autodelete", "Task resume".

Ephemeral **parameters** are a separate, smaller concept: `ephemeral = true`
parameters are settable when creating, starting, updating or restarting a
workspace but "do not persist after the workspace is stopped"
(`coder.com/docs/admin/templates/parameters`).

## 0.3 "Install an app" vs "configure an app"

Coder's split is **resource vs parameter**, and it is enforced by Terraform.

Install (a resource): modules and providers are pulled in by the template
author. `docs/templates/extending-templates/modules.md` has sections "Coder
modules", "AI agent modules", "Module caching", "Offline installations". The
template "Resources" tab renders the *result* of the install - the
`TemplateResourcesTable`, filtered to resources whose
`workspace_transition === "start"` (`TemplateResourcesPageView.tsx`). So the
admin sees the installed components as a table, not as editable form fields.

Configure (a parameter): `docs/templates/extending-templates/parameters/index.md`
has sections "Define a parameter", "Coder provider version", "How Coder
evaluates parameters", "Types", "Options", "Option changes across template
versions", "Required and optional parameters", "Mutability", "Ephemeral
parameters", "Autofill parameters from a URL". Parameters have form types
(`docs/templates/extending-templates/parameters/form-types.md`), so the create
workspace form renders them as typed form fields.

The create-workspace screen is where the two meet. `CreateWorkspacePageView.tsx`
has the h1 "New workspace", section headings "General" and "Parameters", a
"Preset" field with placeholder "Select a preset", an alert "This template uses
deprecated parameters", and an `EphemeralParametersDialog` for ephemeral
parameters.

Coder also has a newer, more productised "template builder" that walks a user
through "selecting base infrastructure, adding modules, and configuring your
template without writing Terraform" (coder.com/docs/templates), reachable at
`/templates/new/builder` (the empty-state CTA in `WorkspacesEmpty.tsx`).

Devcontainer-like features exist as a template extension
(`docs/templates/extending-templates/devcontainers.md`) and as a separate
"Dev Container" concept in the UI, but they are one implementation of a
`coder_agent`, not a general install mechanism.

## 0.4 Remote terminal and remote browser access - exact vocabulary

Connection surfaces, exact labels (`coder.com/docs/user-guides/workspace-access`,
`coder.com/docs/ides`): "Web Terminal", "SSH", "Visual Studio Code", "Cursor",
"Devin Desktop", "Antigravity", "Claude Desktop", "JetBrains IDEs", "code-server",
"Other Web IDEs", "Coder Desktop", "Ports and Port forwarding", "Remote
Desktops". Workspace-dashboard buttons: "Install CLI", "Connect via SSH",
"Open Ports".

In-app display names for the built-in apps
(`site/src/modules/resources/AppLink/AppLink.tsx`, `DisplayAppNameMap`):
- `web_terminal` -> "Terminal"
- `ssh_helper` -> "SSH"
- `port_forwarding_helper` -> "Ports"
- `vscode` -> "VS Code Desktop"
- `vscode_insiders` -> "VS Code Insiders"

"code-server" is described as "running VS Code in the web browser"
(coder.com/docs/ides). It is a `coder_app` defined in the template, so its
button label comes from the template author, not the platform.

The dashboard is called the **"workspace dashboard"**
(coder.com/docs/user-guides/workspace-access). There is no "Applications" tab
and no "Ports" tab in the current UI; both are surfaces rendered from the
resource/app model:
- Terminal is a link, not a screen: `TerminalLink.tsx` builds a URL from
  username/workspace/agent/container and opens it in a new window
- Ports are behind a button with aria-label "Open ports"
  (`PortForwardButton.tsx`), which opens a dialog with fields "Protocol"
  (HTTP/HTTPS), "Port", and "Sharing level" ("Authenticated" /
  "Organization"), plus a list of already-shared ports with per-port protocol and
  sharing-level selects and a "Delete shared port N" action
- Web IDEs are embedded in an iframe: `WorkspaceAppFrame.tsx` renders
  `<WorkspaceIframe src={link.href} title={link.label} />`

CLI vocabulary (the "client link" surface): `coder login <accessURL>`,
`coder config-ssh`, `coder ssh my-workspace`, `coder port-forward`. After
`config-ssh` the host form is `ssh <workspace_name>.coder`, or
`ssh <agent>.<workspace_name>.<owner>.coder` for multi-agent workspaces.
Coder Desktop is a native app with a VPN tunnel, "Automatic port forwarding",
"SSH access" and "File sync".

## 0.5 Operational status, failed installs, logs, retry, rollback

Build/provision progress on the workspace page (`site/src/pages/WorkspacePage/`):
- `WorkspaceBuildProgress.tsx` - progress display
- `WorkspaceBuildLogsSection.tsx` and `modules/workspaces/WorkspaceBuildLogs/` -
  build log streaming, with `useWorkspaceBuildLogs` and a "Download logs" dialog
  (`WorkspaceMoreActions/DownloadLogsDialog.tsx`)
- `WorkspaceBuildFailedAlert.tsx` - the failure banner
- `WorkspaceBuildCancelDialog.tsx` - cancel a running build
- `WorkspaceActions/RetryButton.tsx` and `DebugButton.tsx` - retry and debug
- `WorkspaceActions/BuildParametersPopover.tsx` - "Restart with build parameters"
- `modules/workspaces/ErrorDialog/WorkspaceErrorDialog.tsx` - error detail dialog

Per-agent resource state and logs (`site/src/modules/resources/`):
- `AgentRow.tsx` renders one row per `coder_agent` resource, with an
  `AgentLogs` panel, a "Copy selected logs" button
  (`DownloadSelectedAgentLogsButton`), and per-script failure detection
  ("A script is considered failed if it exited with a non-zero code, or if its
  last command failed")
- `AgentRowPreview.tsx` shows three labelled rows: "Agent:", "OS:", "Apps:"
- `AgentStatus` colour coding includes a `starting` state
  (`starting: "border-border-pending"`)
- `WorkspaceStatusIndicator.tsx` overrides the status to a warning variant when
  `workspace.health.healthy` is false and shows the tooltip "One or more
  workspace agents need attention. Expand an agent's logs for details."

Template page also has "Insights" (usage charts) and "Prebuilds".

The documented failure messages an end user can hit
(coder.com/docs/admin/templates/troubleshooting):
- "Waiting for connection from [agent]..."
- "Unable to access workspace, startup script is still running"
- "Your workspace may be incomplete"
- "Session was started before the startup script finished"
- "Startup script exited with an error"
- Agent log files on the remote host: `/tmp/coder-agent.log`,
  `/tmp/coder-startup-script.log`, `/tmp/coder-shutdown-script.log`

Rollback: there is no user-facing "rollback" button in the workspace UI. The
equivalent is "Update and restart" (stop workspace and restart it with the
latest template version) plus `WorkspaceMoreActions/ChangeWorkspaceVersionDialog.tsx`
and `useWorkspaceDuplication.ts` (duplicate a workspace to a new template
version). Template failure cleanup is a template-level setting ("Failure
cleanup" in the schedule docs), not a workspace-level rollback.

---

# 1. WHAT WORKS WELL

## 1.1 Navigation structure

- **Global nav is only three words.** "Workspaces", "Templates", "Agents"
  (`site/src/modules/dashboard/Navbar/NavbarView.tsx`, `NavItems`). Everything
  else is a dropdown or a page-local tab. This is the cleanest part of the
  product.
- **Scope is encoded in the URL, not in a nested sidebar.** `/workspaces`,
  `/templates`, `/agents`, `/deployment`, `/organizations`, `/audit`,
  `/connectionlog`, `/health` (`AdminSettings.tsx`). A workspace is addressed as
  `/@<owner>/<name>` (`WorkspacesTable.tsx`: `const workspacePageLink =
  `/@${workspace.owner_name}/${workspace.name}`;`).
- **Template detail uses tabs, not nested menus**: "Docs", "Files", "Resources",
  "Versions", "Embed", "Insights", "Prebuilds"
  (`TemplateLayout.tsx`). Each tab is one noun. Easy to learn, easy to predict.
- **Workspace detail uses a two-item left sidebar**: "Resources" and "History"
  (`ResourcesSidebar.tsx`, `HistorySidebar.tsx`). Resource selection is stored
  in the URL query param `resources` (`useResourcesNav.ts`, key `resources`),
  so a selected resource is linkable and survives reload.
- **Filter facets are named after nouns, not after flags** ("Owner", "Status",
  "Attributes", "Template", "Organization", plus a free-text query)
  (`site/src/pages/WorkspacesPage/filter/WorkspacesFilter.tsx`).
- Source: https://github.com/coder/coder (paths above), and
  https://coder.com/docs/user-guides/workspace-access for the "workspace
  dashboard" naming.

## 1.2 Onboarding

- The product doc leads with one sentence and one diagram, then a numbered
  template flow: "templates are written in Terraform and define the underlying
  infrastructure that all Coder workspaces run on", with "Template parameters"
  for "disk size, instance type, or region", "Image management", "Adding IDEs and
  features", "Template hardening" and "Permissions and Policies"
  (https://coder.com/docs/templates).
- The template builder removes Terraform as a prerequisite for the common case:
  it "guides you through selecting base infrastructure, adding modules, and
  configuring your template without writing Terraform", with starter templates
  for "AWS, Kubernetes, Docker" (https://coder.com/docs/templates).
- On the workspace side, the access page groups every connection method into
  one list of named surfaces rather than a settings maze, and offers a CLI
  install path ("Install CLI", "Connect via SSH")
  (https://coder.com/docs/user-guides/workspace-access).
- The empty state teaches the concept and names the next action. `WorkspacesEmpty.tsx`
  ships title "Create a workspace" with description "A workspace is your
  personal, customizable development environment.", and distinguishes the
  no-permission case with "No workspaces" plus "You don't have permission to
  create workspaces. Contact your administrator if you need workspace access.",
  and offers a second CTA "See all templates" alongside "Create a template"
  (-> `/templates/new/builder`).
- Docs also ship a hands-on performance guide so a new admin is not left
  guessing: https://coder.com/docs/workspaces/speed-up-templates

## 1.3 Terminology

- One word for the artifact: **workspace**. Not "environment", not "project", not
  "dev box". The marketing page reduces the whole model to "One template.
  Every developer, every agent." and "Templates are Terraform" where one version
  defines "the compute, the Coder agent, the repo, the editors"
  (https://coder.com/product).
- Template terminology is consistent and load-bearing: template -> version ->
  parameters -> resources -> workspace. "Templates", "Versions", "Resources",
  "Parameters", "Preset" each mean exactly one thing
  (`TemplateLayout.tsx`, `CreateWorkspacePageView.tsx`).
- The distinction between *who did it* and *what happened* is preserved in the
  build reason labels ("Autostart", "Autostop", "Dormancy", "Autodelete",
  "Dashboard", "CLI", "SSH connection") so the user can always tell whether
  something they did or the platform did it (`utils/workspace.tsx`).
- The user-facing connection vocabulary is short and consistent: "Terminal",
  "SSH", "Ports", "VS Code Desktop" (`AppLink.tsx`, `DisplayAppNameMap`).
- The doc style guide is itself part of the product discipline:
  `docs/.style/style-guide/` contains "word-choice.md", "capitalization-and-punctuation.md",
  "voice-and-tone.md" in the repo (https://github.com/coder/coder).

## 1.4 Error handling

- Error states are named, specific, and actionable rather than generic. The
  troubleshooting doc enumerates five distinct user-visible messages with
  distinct causes: "Waiting for connection from [agent]...", "Unable to access
  workspace, startup script is still running", "Your workspace may be
  incomplete", "Session was started before the startup script finished",
  "Startup script exited with an error"
  (https://coder.com/docs/admin/templates/troubleshooting).
- The UI surfaces the failure at three levels: a page-level
  `WorkspaceBuildFailedAlert`, a per-resource message in the sidebar ("Your
  workspace build failed, so the necessary resources couldn't be created.",
  `ResourcesSidebar.tsx`), and a health-driven warning tooltip ("One or more
  workspace agents need attention. Expand an agent's logs for details.",
  `WorkspaceStatusIndicator.tsx`).
- Logs are attached where the failure happened, not in a separate tab: the
  resource sidebar selects a resource, and each agent row carries its own logs
  panel plus a "Copy selected logs" button
  (`site/src/modules/resources/AgentRow.tsx`).
- Scripts are classified as failed by exit code and the failed script's log tab
  is auto-selected (`AgentRow.tsx`).
- A "Failed" workspace is a first-class documented state with a defined meaning
  ("Failure during provisioning, no resource consumption"), not a crash
  (https://coder.com/docs/user-guides/workspace-lifecycle).

## 1.5 Empty states

- The workspace empty state teaches the abstraction ("A workspace is your
  personal, customizable development environment.") and offers the two exits a
  user actually needs: "Create a template" and "See all templates"
  (`WorkspacesEmpty.tsx`).
- Search-with-no-results is distinguished from genuinely-no-access:
  "No workspaces match your search." vs "No workspaces" + permission message
  (`WorkspacesEmpty.tsx`). That distinction is worth copying.
- The resource skeleton is a real loading shape, not a spinner: 8 placeholder
  sidebar items while resources load (`ResourcesSidebar.tsx`).
- Template "Resources" tab loads with a `Loader` and only redirects to "Docs"
  for the legacy `#readme` anchor, so old links keep working
  (`TemplateResourcesPageView.tsx`).

---

# 2. WHAT DOES NOT WORK WELL

Each item: which screen/flow, the complaint paraphrased in plain ASCII, the URL,
and the measured community signal (upvote / comment / star counts fetched with
`gh api`, plus state and whether a maintainer replied).

## 2.1 Template creation is misleading and slow (the "install/configure" flow)

- **Screen/flow:** Create template (template builder), and the template file
  editor.
- **Complaint:** "Creating a template from scratch is misleading/confusing."
  The builder's own premise does not match what the user ends up with.
  - URL: https://github.com/coder/coder/issues/16529
  - Signal: closed 2025-02-24, 1 upvote, 5 comments.
- **Complaint:** the template file browser is rough. Folders are represented
  badly (the icon is confusing), common file-type icons are missing, renaming
  is a pain because "if a file is in a folder, you have to keep the full path
  when renaming" and "you can't just edit the filename without the extension",
  and worst: "Building a template always redirects users to `main.tf` regardless
  of other files they are on". Deleting folders/files often errors.
  - URL: https://github.com/coder/coder/issues/19336
  - Signal: OPEN, 0 upvotes, 1 comment.
- **Complaint:** the templates list page has several usability limitations.
  - URL: https://github.com/coder/coder/issues/23518
  - Signal: closed 2026-04-27, 0 upvotes, 1 comment.
- **Complaint:** "Most UI elements for templates cannot handle long text."
  - URL: https://github.com/coder/coder/issues/14007
  - Signal: closed 2024-07-27, 0 upvotes, 1 comment.
- **Complaint:** the template builder freezes during template builds.
  - URL: https://github.com/coder/coder/issues/16754
  - Signal: OPEN, 6 comments.
- **Complaint (feature gap):** users want reusable custom modules in the
  Template Builder, i.e. the builder has no equivalent of "install a component
  from a catalogue".
  - URL: https://github.com/coder/coder/discussions/32707
  - Signal: discussion opened 2026-11-24; the list of 40 most recent discussions
    shows it is recent and unresolved.
- **No community complaint found** about the template "Resources" table itself
  or about template "Versions". For versions, the only high-signal thread is an
  older bug: "Template version job hasn't completed!" - the CLI would hang on
  required variables that are "scoped to the template, and not viewable after
  being set" (https://github.com/coder/coder/issues/7930, closed 2023-07-06,
  0 upvotes, 28 comments).

## 2.2 Parameters do not let you say "use the default"

- **Screen/flow:** New workspace -> Parameters; also the create-workspace form
  generally.
- **Complaint:** there is no UI way to choose "use default" for a
  `coder_parameter`. The placeholder text implies that leaving a string
  parameter empty falls back to the template default, but "what you actually get
  in the Terraform run is an empty string". The silent divergence between what
  the UI implies and what Terraform receives is the bug.
  - URL: https://github.com/coder/coder/issues/22047
  - Signal: OPEN, 0 upvotes, 4 comments.
- **Complaint:** the dropdown parameter combobox offers "Enter custom value"
  when no option matches, but dropdown parameters only allow selection from
  predefined options. The affordance is a lie.
  - URL: https://github.com/coder/coder/issues/20228
  - Signal: closed 2026-11-16, 0 upvotes, 1 comment.
- **Complaint:** the create form mixes deprecated-parameter alerts with the
  general flow, and users must choose between `preset` and `param.*` in raw
  Terraform syntax (the alert literally reads "ignored. Use either `preset` or
  `param.*`") - Terraform syntax leaking into the end-user form.
  - URL: https://github.com/coder/coder/issues/16529 (the same flow) and source
    `site/src/pages/CreateWorkspacePage/CreateWorkspacePageView.tsx` lines
    507-534.
  - Signal: closed, 1 upvote, 5 comments.
- **No community complaint found** about preset selection itself.

## 2.3 A workspace that will not start has no way out

- **Screen/flow:** workspace detail page, during build.
- **Complaint:** a workspace stuck in "Starting" for 7+ days gives the user
  nothing to act on: "As a workspace user, I do not have any option in the UI
  to cancel, stop, or recover the workspace while it remains in this state."
  The reporter explicitly asks only for a GUI action to cancel or force-stop a
  workspace that looks stuck.
  - URL: https://github.com/coder/coder/issues/28708
  - Signal: closed 2026-09-29, 0 upvotes, 3 comments. Closed, but the specific
    UI action requested is worth checking against current build.
- **Complaint:** 10-20% of workspaces from the same template get stuck in
  starting, and "There's no logs explaining what is going on exactly, besides
  audit log for create action and there is no progress unless I cancel the build
  and wait for 5 minutes until the following message appears".
  - URL: https://github.com/coder/coder/issues/18571
  - Signal: closed 2026-11-16, 1 upvote, 3 comments, label `needs-triage`.
- **Complaint (older, still the same shape):** "Coder workspace stuck in
  'starting'".
  - URL: https://github.com/coder/coder/issues/12579
  - Signal: closed 2024-04-04, 0 upvotes, 7 comments.
- **Complaint:** agent connection failures are not diagnosable from the UI.
  Agents fail to connect for DNS, firewall, missing `CAP_NET_ADMIN`, OS/arch
  mismatch or missing download tooling, and "there's limited guidance in the UI
  to help users diagnose and resolve these issues effectively, leading to delays
  in troubleshooting". The issue wants the UI to name the detected cause
  (network restriction, permissions, arch mismatch, missing tools) instead of
  showing a generic failure.
  - URL: https://github.com/coder/coder/issues/15423
  - Signal: **OPEN**, 8 upvotes, 8 comments, label `onboarding-improvement`.
    This is the highest-signal open UX complaint found in the whole repo.

## 2.4 Logs and timings are incomplete, and the empty log panel looks broken

- **Screen/flow:** workspace detail, agent Logs panel.
- **Complaint:** "On the workspace page, expanding Logs for an agent that has
  produced zero log lines shows a loading spinner forever. There's no empty
  state, so it looks like logs are stuck loading even though the agent is
  healthy."
  - URL: https://github.com/coder/coder/issues/33119
  - Signal: closed 2026-12-21, 0 upvotes, 2 comments. Fixed recently - but it
    shows the pattern Coder had.
- **Complaint:** the provisioning timings panel is missing the two slowest
  parts of the user-visible wait: "compute instance boot time and agent
  download time - both of which could add seconds or even minutes to my
  workspace startup time, meaning as a user my experience is worse than what is
  being measured."
  - URL: https://github.com/coder/coder/issues/16535
  - Signal: OPEN, 2 upvotes, 4 comments.
- **Complaint:** dev container logs overflow in the UI (streaming logs twitch,
  and the extracted error state overflows).
  - URL: https://github.com/coder/coder/issues/20824
  - Signal: OPEN, 0 upvotes, 1 comment.
- **Complaint (older, structural):** "Add startup logs to build log UI".
  - URL: https://github.com/coder/coder/issues/2957
  - Signal: closed, 0 upvotes, 19 comments.
- **Complaint (scale):** the workspace detail page leaked memory badly enough
  to be tracked: "UI memory leak on a workspace detail page".
  - URL: https://github.com/coder/coder/issues/15921
  - Signal: closed, 0 upvotes, 49 comments.
- **No community complaint found** about the workspace "History" sidebar or the
  template "Insights" tab.

## 2.5 Scheduling is a trap for admins and users

- **Screen/flow:** template Schedule settings, and the workspace header's
  autostop deadline.
- **Complaint:** admins change `default_ttl` or `activity_bump` and existing
  running workspaces keep their old deadlines. The reported failure mode is
  vivid: admin disables autostop expecting workspaces to run indefinitely, also
  disables activity bump, and "Workspaces autostop when their old deadline
  passes, despite the admin believing a [different thing]". The issue asks for
  a warning to template admins, not a behaviour change.
  - URL: https://github.com/coder/coder/issues/21688
  - Signal: OPEN, 0 upvotes, 1 comment.
- **Complaint:** the user cannot get a new autostop deadline without a full
  restart. "This is an unfortunate UX" - the proposal is to set the autostop
  deadline to now+ttl instead.
  - URL: https://github.com/coder/coder/issues/14242
  - Signal: OPEN, **5 upvotes**, 5 comments. The most upvoted open complaint in
    this set.
- **No community complaint found** about dormancy, dormancy auto-deletion, or
  the autostop requirement.

## 2.6 The workspace list is hard to scan and hard to act on in bulk

- **Screen/flow:** Workspaces list (table), inline row actions, batch actions.
- **Complaint:** inline actions are ambiguous depending on workspace state:
  "Workspace inline actions are confusing when the workspace is running".
  - URL: https://github.com/coder/coder/issues/19556
  - Signal: closed 2026-11-16, 1 upvote, 1 comment.
- **Complaint:** the batch-update UI is confusing and has destructive race
  conditions - a bulk "update" that can be applied against a stale view.
  - URL: https://github.com/coder/coder/issues/18879
  - Signal: closed 2025-09-18, 0 upvotes, 0 comments.
- **Complaint:** selecting checkboxes is lost when you navigate into a
  workspace and come back, so bulk operations have to be re-scoped from
  scratch.
  - URL: https://github.com/coder/coder/discussions/33686
  - Signal: discussion opened 2026-12-16, recent and unresolved in the 40 most
    recent discussions.
- **Complaint:** users want grouped views and mid-headings in the list, i.e.
  grouping machines by owner or set rather than one flat table.
  - URL: https://github.com/coder/coder/issues/21542
  - Signal: OPEN, 0 upvotes, 0 comments.
- **Complaint:** sorting of workspaces and templates is requested.
  - URL: https://github.com/coder/coder/issues/17894
  - Signal: OPEN, 2 comments.
- **Complaint:** "Individual workspaces design polish" - the workspace detail
  page had a batch of polish complaints.
  - URL: https://github.com/coder/coder/issues/15399
  - Signal: closed 2026-08-05, 0 upvotes, 5 comments.

## 2.7 Ports and remote apps are the weakest part of the product

- **Screen/flow:** the Ports dialog and workspace applications.
- **Complaint (hands-on review, fetched in full):** getting workspace ports
  externally reachable "was painful" across two attempts; the author only
  succeeded on the third attempt by bolting nginx-proxy-manager in front.
  - URL: https://nrdblg.de/posts/coding/remote-development-with-coder/
    (28 Jan 2025, "Remote Development with Coder - Third Time's the Charm?")
- **Complaint (same review):** "the first impression for everyone trying a
  workspace was _slow_", and the team "never adopted it" - the onboarding
  experience, not the feature set, is what killed adoption.
  - URL: https://nrdblg.de/posts/coding/remote-development-with-coder/
- **Complaint (same review):** JetBrains Gateway "was rough at the start" and
  still had gaps that "you'd bump into those gaps at random moments".
  - URL: https://nrdblg.de/posts/coding/remote-development-with-coder/
- **Complaint (backend, but it is what users see):** "Workspace applications
  CORS handling prevents external requests to apps".
  - URL: https://github.com/coder/coder/issues/15096
  - Signal: closed, 0 upvotes, **46 comments**.
- **Complaint:** "CORS is not permitted between multiple subdomain workspace
  apps".
  - URL: https://github.com/coder/coder/issues/5706
  - Signal: closed, 0 upvotes, 19 comments.
- **Complaint:** the dashboard had no way to open a port directly - "Add link to
  open any port in dashboard".
  - URL: https://github.com/coder/coder/issues/1624
  - Signal: closed, 0 upvotes, **33 comments**.
- **Complaint:** sharing a port with specific people was missing - "Feature:
  Sharable ports".
  - URL: https://github.com/coder/coder/issues/11486
  - Signal: closed, 0 upvotes, 21 comments.
- **Complaint:** SSH connections stall.
  - URL: https://github.com/coder/coder/issues/7388
  - Signal: closed, 0 upvotes, 28 comments.
- **No community complaint found** about the Terminal button itself or about
  Coder Desktop.

## 2.8 The self-hosted setup cost is the front door complaint

- **Complaint (hands-on review, fetched in full):** deployment was fine except
  for "one caveat: configuring the Access URL"; the Dockerfile-based workspace
  flow was painful ("The process of modifying the Dockerfile is time-consuming",
  "the experience was not great" - he gave up on it); and overall "Many features
  are not there by default and I would need to invest some time to configure
  it." Verdict: "easy to use (after it is configured)" but "too much
  maintenance for hobby projects".
  - URL: https://maciejgaleja.com/2025/12/06/exploring-coder-self-hosted-workspace-manager/
    (6 Dec 2025)
- **Complaint (same review):** Docker workspaces are deleted on stop, so "if I
  install some tools in the OS, they will be gone next time I start the
  workspace"; and init scripts only run on start, "not 'created'", which he calls
  "not optimal" when there are many dependencies.
  - URL: https://maciejgaleja.com/2025/12/06/exploring-coder-self-hosted-workspace-manager/
- **Complaint (same review):** instance size cannot be changed after creation
  without risking "drift in Terraform", and the EBS volume could not be resized
  by default - "it all takes time".
  - URL: https://maciejgaleja.com/2025/12/06/exploring-coder-self-hosted-workspace-manager/
- **Complaint (hands-on review):** Docker-in-Docker "either wasn't there yet
  or wasn't stable and performant enough"; the working answer was Sysbox via
  one line of Terraform.
  - URL: https://nrdblg.de/posts/coding/remote-development-with-coder/
- **Complaint (Hacker News, fetched in full):** the economic objection. One
  commenter: "I've always struggled to understand how remote development can
  compete with a modern laptop in terms of price to performance", estimating
  "$2400/y for an 8-core machine as powerful as my M1 MacBook"; another calls one
  VM per developer "prohibitively expensive".
  - URL: https://news.ycombinator.com/item?id=32417258 ("Show HN: Coder - Remote
    development environments provisioned with Terraform")
  - Signal: 15 points, 4 comments. Low volume - treat as a sentiment sample,
    not a consensus.

## 2.9 Reddit (snippet only - could not be fetched)

These URLs appeared verbatim in search results and the threads exist, but no
fetch of Reddit content succeeded from this environment, so no Reddit quote is
asserted here. Use them as pointers to verify by hand.

- r/devops "Experieces with coder.com / remote workspaces" - search summary
  reports the thread is archived with only 1 comment.
  https://www.reddit.com/r/devops/comments/u7snim/experieces_with_codercom_remote_workspaces
- r/selfhosted "Is Coder a good foundation for a self-hosted Replit-style
  platform?"
  https://www.reddit.com/r/selfhosted/comments/1rg1l7z/is_coder_a_good_foundation_for_a_selfhosted/
- r/devops "Coder vs Gitpod vs Codespaces vs 'just SSH into EC2 instance' - am I
  overcomplicating this?"
  https://www.reddit.com/r/devops/comments/1qu68wh/coder_vs_gitpod_vs_codespaces_vs_just_ssh_into/
  (cross-posted at
  https://www.reddit.com/r/sysadmin/comments/1qu7iq8/coder_vs_gitpod_vs_codespaces_vs_just_ssh_into)
- r/dotnet - a user stuck in a "Microsoft account sign in loop for C# Dev Kit"
  when trying to set up a self-hosted Codespaces with Coder.
  https://www.reddit.com/r/dotnet/comments/1vz6q5t/has_anyone_successfully_set_up_a_selfhosted
- r/programming - GitHub's engineering team moving to Codespaces (context only).
  https://www.reddit.com/r/programming/comments/p2ggf2/githubs_engineering_team_has_moved_to_codespaces/

## 2.10 No evidence found

Stated plainly so the redesign does not invent a reason to change these areas:
- No complaint found about Coder's global top-level navigation (3 items).
- No complaint found about template "Versions" as a concept (only the old CLI
  hang in #7930).
- No complaint found about the workspace "History" sidebar.
- No complaint found about template "Insights" or "Prebuilds".
- No complaint found about preset selection.
- No complaint found about the Terminal button or Coder Desktop.
- No complaint found about the docs themselves beyond one wide restructure PR
  (#13434, 22 comments, closed).

---

# 3. INTERACTION PATTERNS WORTH ADOPTING

1. **Three-item global nav with everything else demoted to a dropdown.**
   Coder's "Workspaces / Templates / Agents" top bar is the cheapest possible
   IA for a product with six nouns. The six stratum concepts do not need six
   top-level entries.
2. **One noun per tab on the detail screen, and the selected tab lives in the
   URL.** "Docs / Files / Resources / Versions / Embed / Insights / Prebuilds"
   plus a `?resources=` query param for the selected resource. Linkable,
   reload-safe, deep-linkable.
3. **A page-local left sidebar on the detail screen for "what is in this
   thing" (Resources) and "what happened to it" (History).** Two captions only.
   This is the pattern that keeps a detail screen from becoming a tab explosion.
4. **Facet filters named after nouns (Owner / Status / Attributes / Template /
   Organization) plus a free-text query.** Status is a facet, not a tab.
5. **One authoritative status vocabulary, reused everywhere.** The same eleven
   labels (Loading, Running, Starting, Stopping, Stopped, Deleting, Deleted,
   Canceling, Canceled, Failed, pending) appear on the list row, the detail
   header, the agent row, and the resource table. No screen invents its own
   wording.
6. **A screen-reader-only "Workspace status:" prefix plus a health override.**
   The status text is always preceded by a label, and an unhealthy agent
   downgrades the status to a warning with a tooltip that points at the fix
   ("Expand an agent's logs for details").
7. **Failures are shown at three altitudes at once**: a page-level alert, a
   per-resource row, and a per-agent log panel - and the failed script's log
   tab is auto-selected.
8. **Logs are attached to the thing that failed, not collected in a separate
   tab.** The resource sidebar selects a resource; the agent row carries its own
   logs, a "Copy selected logs" button, and a download-logs dialog.
9. **Empty states that teach the concept and name the next action, with
   permission failure separated from search failure.** "Create a workspace" +
   "A workspace is your personal, customizable development environment." vs
   "No workspaces match your search." vs "No workspaces" + "You don't have
   permission to create workspaces..."
10. **Destructive and irreversible actions are confirmed with a named
    consequence**, and batch actions have their own confirmation components
    (`BatchDeleteConfirmation`, `BatchStopConfirmation`, `BatchUpdateModalForm`).
11. **Two independent access paths to the same workspace** (CLI and dashboard),
    and the CLI path is discoverable from the dashboard ("Install CLI",
    "Connect via SSH"). The same object is reachable two ways without two
    different vocabularies.
12. **The "install vs configure" split is enforced by the data model, not by
    the UI.** The template "Resources" tab is a read-only table of installed
    components; parameters are typed form fields rendered from
    `form_type`. The admin sees what is installed; the user fills in what to
    configure.
13. **Per-scope schedule with an explicit "who changed this and when" tooltip.**
    The workspace header can show when and why the autostop deadline last
    changed, and who started the build.

Patterns to deliberately NOT copy:
- Raw Terraform syntax leaking into end-user forms (the "Use either `preset`
  or `param.*`" alert).
- A silent fallback where an empty form field means "empty string" rather
  than "default" (#22047).
- A spinner with no empty state in the Logs panel (#33119).
- No cancel/stop affordance on a stuck build (#28708).
- Long-lived admin settings changes that do not reach running instances with no
  warning (#21688).

---

# 4. MAPPING THE PATTERNS ONTO THE SIX CONCEPTS

Legend: NEW BACKEND = needs a new backend capability. PURE UI = existing data,
new presentation.

## 4.1 machine (a remote host you provision)

- Coder: a **workspace** (the instance) and a **resource** (the `coder_agent`
  plus its cloud resources) inside it.
- Status vocabulary from 1.5/1.6 -> machine list row and machine detail header.
  PURE UI for the vocabulary itself. NEW BACKEND only if the stratum backend
  does not already expose a single canonical status enum with a "pending"
  sub-state; Coder's "pending" label is derived from the provisioner job, so
  stratum needs a job phase (e.g. "Queued", "Provisioning", "Applying") to
  render "pending" honestly. NEW BACKEND.
- Two captions on the machine detail sidebar: "Resources" (what is installed on
  it) and "History" (what happened to it). PURE UI if stratum already has a
  component list and an event list per machine; NEW BACKEND if it does not.
- Stop / Start / Restart / Update-and-restart / Cancel as named topbar
  buttons, with a "Restart with build parameters" popover.
  PURE UI for the buttons; NEW BACKEND for "restart with different parameters
  without changing the machine's identity" and for "update machine to latest
  definition" if not present.
- The "Favorite / Unfavorite" toggle. PURE UI plus a per-user flag.
  NEW BACKEND for the flag.
- Cross-machine bulk actions (select -> Stop / Delete / Update) with
  confirmation modals. PURE UI plus a bulk endpoint. NEW BACKEND for bulk.

## 4.2 origin (a hosting-provider plugin that creates machines)

- Coder: the **Terraform provider** (`coder` provider) plus the cloud provider
  (`aws`, `kubernetes`, `docker`, `azure`, `gcp`). Coder has no "origin" UI
  object at all - origins are invisible to the user, they only appear inside
  the template's Terraform.
- Implication for stratum: if origin should be user-visible (it is a stratum
  concept), it needs a real object. Coder offers no precedent for exposing
  it, so this is a place where stratum is ahead. NEW BACKEND for the origin
  registry and the "which origins can this set use" relationship.
- PURE UI part: showing the origin badge next to a machine and in the machine
  detail, and letting the user filter the machine list by origin.
- The closest Coder precedent for origin-like metadata is **workspace tags**
  (`docs/templates/extending-templates/workspace-tags.md`) and the
  `Attributes` filter facet - a free-form key/value filter that also covers
  origin. If stratum wants a cheap first cut, an `Attributes` facet on the
  machine list is PURE UI over existing metadata.

## 4.3 component (an app/agent/tool installed onto a machine)

- Coder: a **resource** in Terraform (`coder_agent`, `coder_app`, `coder_script`,
  `coder_metadata`, `coder_parameter`) and a **module** in the template
  (`docs/templates/extending-templates/modules.md`: "Coder modules", "AI agent
  modules", "Module caching", "Offline installations").
- The read-only **"Resources" tab on the template** (`TemplateResourcesTable`,
  filtered to `workspace_transition === "start"`) is the pattern to copy: the
  installed component set is a table, not a form. PURE UI over an existing
  component list.
- Per-component state on the machine: the agent row carries "Agent:", "OS:",
  "Apps:" metadata plus its own logs and a "Copy selected logs" button
  (`AgentRowPreview.tsx`, `AgentRow.tsx`). PURE UI if component state and logs
  exist. NEW BACKEND for per-component log streaming if stratum only has
  machine-level logs.
- Component install failures must be per-component, with the failed script's
  log tab auto-selected. NEW BACKEND for per-component exit status.
- **The install/configure split.** Coder's "Resources" tab (installed) vs the
  "Parameters" section of the New workspace form (configured) is the exact
  pattern. In stratum terms: a component is installed by the set; the machine
  form configures it. PURE UI to render two distinct surfaces over two
  distinct data sets; NEW BACKEND only if stratum currently stores component
  configuration in one blob with no schema.

## 4.4 set (a named group/preset of machines)

- Coder: the **template** plus the **preset**
  (`docs/templates/extending-templates/parameters/index.md` "Option changes
  across template versions"; preset appears in the New workspace form as the
  "Preset" field with placeholder "Select a preset",
  `CreateWorkspacePageView.tsx`).
- A **template version** is a frozen, named definition; **preset** is a saved
  parameter bundle inside it. The "Versions" tab lists them
  (`VersionsTable`, `VersionRow`).
- Adopt: a set has (a) a current definition and (b) an ordered list of
  versions, and creating a machine from a set can pick a named preset.
  NEW BACKEND for version immutability and preset storage if stratum's sets are
  currently mutable-only.
- Adopt: the template "Docs" tab. Coder lets a template carry its own
  documentation and renders it as the first tab. A set in stratum should
  carry a short "how to use this set" doc. PURE UI plus a blob field.
  NEW BACKEND for the field.
- The template "Files" tab (Terraform/HCL files) is a template-authoring
  surface. If stratum sets are declarative rather than code, this tab has no
  analogue and should be dropped - see the complaints in 2.1.
- The template "Insights" tab (usage charts: active users over time) is a
  good pattern for set-level telemetry. NEW BACKEND for the aggregation.

## 4.5 client link (the thing on your laptop that connects to a machine)

- Coder: the **Coder CLI** (`coder login <accessURL>`, `coder config-ssh`,
  `coder ssh my-workspace`, `coder port-forward`), the **Coder Desktop**
  native app, SSH config, and the in-app surfaces (Terminal web app, SSH
  helper, VS Code Desktop helper, Ports helper).
- The exact display names to copy: "Terminal", "SSH", "Ports", "VS Code
  Desktop" (`AppLink.tsx`, `DisplayAppNameMap`).
- Two paths to the same machine, one vocabulary. The dashboard offers
  "Install CLI" and "Connect via SSH"
  (coder.com/docs/user-guides/workspace-access). PURE UI for the buttons;
  NEW BACKEND for a CLI install link and for `coder login`-style token
  issuance if stratum has no CLI.
- The Terminal is a **link that opens a new window**, not a tab in the SPA
  (`TerminalLink.tsx` -> `openAppInNewWindow`). Cheap and it keeps the
  terminal's own scrollback, selection and resize behaviour intact.
  PURE UI.
- Ports: one dialog with Protocol (HTTP/HTTPS), Port, and Sharing level
  ("Authenticated" / "Organization"), plus a list of already-shared ports with
  per-port protocol and sharing-level selects and a delete action
  (`PortForwardButton.tsx`). The sharing-level concept (who can reach this
  port) is worth copying onto stratum's client link. NEW BACKEND for
  per-port sharing ACLs.
- The Coder Desktop model (a VPN tunnel plus "Automatic port forwarding",
  "SSH access", "File sync") is the pattern for a first-class local client.
  NEW BACKEND if stratum has no client binary.

## 4.6 snapshot (a saved machine image/state)

- Coder has **no first-class user-visible snapshot**. The nearest things:
  - **Prebuilds** (`TemplatePrebuildsPage`, template tab "Prebuilds",
    `docs/templates/extending-templates/prebuilt-workspaces.md`) - a
    pre-warmed stopped workspace from a template version that a user adopts
    instead of creating cold.
  - **Template versions** - a saved definition, not a saved instance.
  - **Workspace duplication** (`useWorkspaceDuplication.ts`) - copies a
    workspace's configuration onto a new one.
  - **Dormancy** - a stopped workspace that keeps its resources idle
    ("Stopped" = "ephemeral resources destroyed, persistent resources idle",
    https://coder.com/docs/user-guides/workspace-lifecycle).
- So: Coder offers strong precedent for a **saved machine definition**
  (template version) and for a **stopped-but-retained machine** (persistent
  resources / dormancy), and weak-to-none for a **saved machine image**
  (prebuilds is the closest, and it is a per-template product feature, not a
  general snapshot).
- Implication for stratum: a snapshot concept needs a genuine new backend
  capability if it means an image. If a snapshot means "a saved machine
  configuration that can be re-launched", that maps onto Coder's template
  version + preset + workspace duplication and needs NEW BACKEND for the saved
  blob, PURE UI for the list and restore UI.

---

# 5. BACKEND OR PURE UI, PATTERN BY PATTERN

Plain list, one pattern per line, format: pattern -> verdict -> why.

- Three-item global nav -> PURE UI -> nav is a static config; no data needed.
- Noun-per-tab on detail screen plus tab in URL -> PURE UI -> route/query-param only.
- Detail sidebar "Resources" / "History" -> PURE UI *if* stratum already stores a component list and an event log per machine; NEW BACKEND if it stores only the latest state -> the pattern is layout; the data is the question.
- Facet filters (Owner / Status / Attributes / Origin) plus query -> PURE UI over existing fields; NEW BACKEND if attributes are not indexed server-side -> Coder does this with a single Filter component (site/src/components/Filter/).
- One canonical status vocabulary -> NEW BACKEND -> Coder's "pending" text is derived from a provisioner job phase; stratum needs a phase field to render an honest label rather than a generic "Building".
- Screen-reader "status:" prefix plus health downgrade -> PURE UI -> presentation only.
- Three-altitude failure display (page alert / per-resource / per-agent logs) -> PURE UI *if* failure detail is already scoped per component; NEW BACKEND for per-component exit status and per-component log streams -> Coder's agent row carries per-script failure classification that stratum has no equivalent of.
- Failed-script log tab auto-selected -> NEW BACKEND -> needs per-script exit codes, not just a log blob.
- Logs attached to the component that failed -> PURE UI plus NEW BACKEND for the log scoping itself -> Coder's agent row owns the logs; stratum currently tends to have one machine-level log.
- Empty state that teaches and names the next action -> PURE UI -> copy only.
- Separate "no search results" from "no permission" -> PURE UI -> two strings.
- Install/configure split (set page table vs machine form) -> PURE UI if the two data sets already exist; NEW BACKEND if component config is stored undifferentiated -> this is the highest-value IA decision in the Coder model.
- Versioned set definition -> NEW BACKEND -> immutable versions, "which version is current", and "which version does this machine use".
- Preset (saved parameter bundle per version) -> NEW BACKEND -> named parameter bundles.
- Per-scope schedule plus "who changed the deadline and when" tooltip -> NEW BACKEND for the change attribution; the schedule form itself is PURE UI over existing fields -> Coder's #21688 shows the failure mode when the backend does not tell the UI what applies to a running instance.
- Warning when a set change does not reach running instances -> NEW BACKEND -> needs the backend to compute "this change affects N running machines, none of them yet".
- Restart/Update without losing machine identity -> NEW BACKEND -> restart-with-parameters and update-to-latest-definition are server operations.
- Cancel/force-stop a stuck build -> NEW BACKEND (small) -> Coder's #28708 asks for exactly this affordance.
- Bulk select plus bulk stop/delete/update with confirmation -> NEW BACKEND for a bulk endpoint; PURE UI for the selection model and confirmations -> Coder's #18879 warns that the bulk UI must be non-destructive under race.
- Preserve selection across navigation -> PURE UI -> client-side state; Coder's discussion #33686.
- Two access paths (dashboard plus CLI) with one vocabulary -> PURE UI for the buttons; NEW BACKEND for CLI install link and token issuance -> Coder's `coder login` / `coder config-ssh`.
- Ports / client link with sharing level -> NEW BACKEND for per-port sharing ACLs and the URL that reaches the port -> Coder's dialog already models Authenticated vs Organization.
- Prebuilds / warm-start -> NEW BACKEND -> Coder implements this as a per-template product feature.
- Snapshot -> NEW BACKEND -> no user-visible equivalent in Coder; the closest (prebuilds, dormant persistence) is backend-heavy.

Short version of the split: the **navigation, filters, empty states, status
vocabulary, three-altitude failure display, and install-vs-configure split are
pure UI**. The **versioned set, presets, per-component logs and exit codes,
schedule attribution, bulk endpoints, port sharing ACLs, and anything
snapshot-shaped need backend work**.

---

# 6. EVERY URL ACTUALLY USED

First-party product docs:
- https://coder.com/docs - docs site nav, top-level product concepts
- https://coder.com/docs/templates - what a template is, template builder, parameters
- https://coder.com/docs/ides - IDE/terminal/port vocabulary, code-server, CLI commands
- https://coder.com/docs/user-guides/workspace-access - workspace dashboard, connection methods
- https://coder.com/docs/user-guides/workspace-lifecycle - Running/Stopped/Deleted/Failed/Unhealthy
- https://coder.com/docs/admin/users - admin docs sidebar and admin doc structure
- https://coder.com/docs/admin/templates/parameters - mutable/ephemeral parameters, option changes across versions
- https://coder.com/docs/admin/templates/troubleshooting - agent connection issues, startup script messages
- https://coder.com/docs/workspaces/speed-up-templates - onboarding/perf guidance
- https://coder.com/product - marketing pillars and terminology

First-party source, read via `gh api repos/coder/coder/contents/...` on main:
- site/src/modules/dashboard/Navbar/NavbarView.tsx - global nav items
- site/src/modules/dashboard/Navbar/AdminSettings.tsx - "Admin settings" menu items
- site/src/modules/dashboard/Navbar/DeploymentDropdown.tsx - the "Admin settings" dropdown
- site/src/modules/dashboard/Navbar/UserDropdown/UserDropdownContent.tsx - user menu
- site/src/pages/WorkspacesPage/WorkspacesPageView.tsx - workspaces page shell
- site/src/pages/WorkspacesPage/WorkspacesTable.tsx - table columns, inline actions
- site/src/pages/WorkspacesPage/WorkspacesEmpty.tsx - empty states copy
- site/src/pages/WorkspacesPage/filter/WorkspacesFilter.tsx - filter facets
- site/src/pages/WorkspacePage/Workspace.tsx - detail page shell
- site/src/pages/WorkspacePage/WorkspaceTopbar.tsx - topbar
- site/src/pages/WorkspacePage/WorkspaceReadyPage.tsx - running workspace screen
- site/src/pages/WorkspacePage/ResourcesSidebar.tsx - "Resources" caption and failure copy
- site/src/pages/WorkspacePage/HistorySidebar.tsx - "History" caption
- site/src/pages/WorkspacePage/useResourcesNav.ts - resources selection in URL
- site/src/pages/WorkspacePage/AppStatuses.tsx - app statuses
- site/src/pages/WorkspacePage/WorkspaceBuildProgress.tsx - build progress
- site/src/pages/WorkspacePage/WorkspaceBuildFailedAlert.tsx - failure alert
- site/src/pages/WorkspacePage/WorkspaceBuildLogsSection.tsx - build log section
- site/src/pages/WorkspacePage/WorkspaceActions/Buttons.tsx - Start/Stop/Restart/Update/Cancel/Favorite labels
- site/src/pages/WorkspacePage/WorkspaceActions/BuildParametersPopover.tsx - "Restart with build parameters"
- site/src/pages/WorkspacePage/WorkspaceActions/RetryButton.tsx - retry
- site/src/pages/WorkspacePage/WorkspaceActions/DebugButton.tsx - debug
- site/src/modules/workspaces/WorkspaceStatus/WorkspaceStatus.tsx - status + last used
- site/src/modules/workspaces/WorkspaceStatusIndicator/WorkspaceStatusIndicator.tsx - status variants, health tooltip
- site/src/modules/workspaces/WorkspaceMoreActions/ChangeWorkspaceVersionDialog.tsx - version change
- site/src/modules/workspaces/WorkspaceMoreActions/useWorkspaceDuplication.ts - workspace duplication
- site/src/utils/workspace.tsx - getDisplayWorkspaceStatus, build reason labels
- site/src/pages/TemplatePage/TemplateLayout.tsx - template tabs
- site/src/pages/TemplatePage/TemplateResourcesPage/TemplateResourcesPageView.tsx - resources tab filtering
- site/src/pages/TemplatePage/TemplateVersionsPage/ - versions tab
- site/src/pages/CreateWorkspacePage/CreateWorkspacePageView.tsx - New workspace form, "General"/"Parameters"/"Preset"
- site/src/modules/resources/AgentRow.tsx - per-agent logs, script failure, log tabs
- site/src/modules/resources/AgentRowPreview.tsx - "Agent:"/"OS:"/"Apps:" rows
- site/src/modules/resources/AppLink/AppLink.tsx - DisplayAppNameMap
- site/src/modules/resources/PortForwardButton.tsx - Open ports dialog, sharing level
- site/src/modules/resources/TerminalLink/TerminalLink.tsx - terminal URL + new-window behaviour
- site/src/modules/apps/WorkspaceAppFrame.tsx - web IDE iframe
- site/src/modules/templates/TemplateResourcesTable/TemplateResourcesTable.tsx - installed resources table
- site/src/modules/dashboard/Navbar/ProxyMenu.tsx - "Proxy settings" menu
- docs/templates/managing-templates/schedule.md - schedule, dormancy, quiet hours
- docs/workspaces/workspace-scheduling.md - autostart/autostop/activity/deadline
- docs/templates/extending-templates/parameters/index.md - parameter model
- docs/templates/extending-templates/modules.md - modules, caching, offline install
- docs/templates/extending-templates/prebuilt-workspaces.md - prebuilds
- docs/templates/extending-templates/workspace-tags.md - tags (metadata filter precedent)

GitHub repository and issues (all read via `gh api`; state/upvotes/comments fetched):
- https://github.com/coder/coder - repo, README, AGPL-3.0, 17,708 stars
- https://github.com/coder/coder/issues/16529 - creating template from scratch misleading (closed, 1 up, 5 c)
- https://github.com/coder/coder/issues/19336 - template editor file browsing bugs (open, 0 up, 1 c)
- https://github.com/coder/coder/issues/23518 - templates page usability limitations (closed, 0 up, 1 c)
- https://github.com/coder/coder/issues/14007 - UI cannot handle long text (closed, 0 up, 1 c)
- https://github.com/coder/coder/issues/16754 - UI freezing when building template (open, 6 c)
- https://github.com/coder/coder/issues/22047 - no UI way to choose "use default" (open, 0 up, 4 c)
- https://github.com/coder/coder/issues/20228 - "Enter custom value" in dropdown combobox (closed, 0 up, 1 c)
- https://github.com/coder/coder/issues/28708 - stuck Starting, no cancel/stop (closed, 0 up, 3 c)
- https://github.com/coder/coder/issues/18571 - workspaces stuck in starting (closed, 1 up, 3 c)
- https://github.com/coder/coder/issues/12579 - workspace stuck in starting (closed, 0 up, 7 c)
- https://github.com/coder/coder/issues/15423 - improve agent connection troubleshooting (OPEN, 8 up, 8 c)
- https://github.com/coder/coder/issues/15447 - improve template/workspace build diagnostic
- https://github.com/coder/coder/issues/15048 - improve UX with no corresponding provisioner
- https://github.com/coder/coder/issues/16535 - workspace timings incomplete (open, 2 up, 4 c)
- https://github.com/coder/coder/issues/33119 - logs panel spins forever, no empty state (closed, 0 up, 2 c)
- https://github.com/coder/coder/issues/20824 - dev container logs overflow (open, 0 up, 1 c)
- https://github.com/coder/coder/issues/2957 - add startup logs to build log UI (closed, 19 c)
- https://github.com/coder/coder/issues/15921 - UI memory leak on workspace detail page (closed, 49 c)
- https://github.com/coder/coder/issues/14242 - autostop setting needs restart (OPEN, 5 up, 5 c)
- https://github.com/coder/coder/issues/21688 - warn admins autostop changes do not affect running workspaces (open, 0 up, 1 c)
- https://github.com/coder/coder/issues/19556 - inline actions confusing when running (closed, 1 up, 1 c)
- https://github.com/coder/coder/issues/18879 - batch update UI confusing, destructive races (closed, 0 up, 0 c)
- https://github.com/coder/coder/issues/21542 - grouped views and mid-headings (open, 0 c)
- https://github.com/coder/coder/issues/17894 - sorting workspaces/templates (open, 2 c)
- https://github.com/coder/coder/issues/15399 - individual workspaces design polish (closed, 0 up, 5 c)
- https://github.com/coder/coder/issues/5804 - template list needs a per-row create button (closed, 0 up, 2 c)
- https://github.com/coder/coder/issues/1753 - CLI-created template needs dashboard refresh (closed, 0 up, 2 c)
- https://github.com/coder/coder/issues/7930 - template version job hasn't completed (closed, 0 up, 28 c)
- https://github.com/coder/coder/issues/15096 - app CORS prevents external requests (closed, 46 c)
- https://github.com/coder/coder/issues/5706 - CORS between subdomain workspace apps (closed, 19 c)
- https://github.com/coder/coder/issues/1624 - add link to open any port in dashboard (closed, 33 c)
- https://github.com/coder/coder/issues/11486 - feature sharable ports (closed, 21 c)
- https://github.com/coder/coder/issues/7388 - connection stalls with coder ssh (closed, 28 c)
- https://github.com/coder/coder/issues/14881 - coder pods running out of memory (closed, 83 c)
- https://github.com/coder/coder/discussions/32707 - custom modules in the template builder
- https://github.com/coder/coder/discussions/33686 - keep checkbox selection across navigation
- https://github.com/coder/coder/discussions/30104 - workspace sharing read-only support
- https://github.com/coder/internal/issues/22 - identify sources of workspace startup latency

Independent hands-on reviews (fetched in full):
- https://nrdblg.de/posts/coding/remote-development-with-coder/ - three attempts, ports painful, slow first impression, team never adopted
- https://maciejgaleja.com/2025/12/06/exploring-coder-self-hosted-workspace-manager/ - Access URL friction, Dockerfile workflow, tools lost on stop, "too much maintenance for hobby projects"

Hacker News:
- https://news.ycombinator.com/item?id=32417258 - Show HN thread, 15 points, 4 comments, cost objection

Reddit (snippet only - fetch blocked from this environment):
- https://www.reddit.com/r/devops/comments/u7snim/experieces_with_codercom_remote_workspaces
- https://www.reddit.com/r/selfhosted/comments/1rg1l7z/is_coder_a_good_foundation_for_a_selfhosted/
- https://www.reddit.com/r/devops/comments/1qu68wh/coder_vs_gitpod_vs_codespaces_vs_just_ssh_into/
- https://www.reddit.com/r/sysadmin/comments/1qu7iq8/coder_vs_gitpod_vs_codespaces_vs_just_ssh_into
- https://www.reddit.com/r/dotnet/comments/1vz6q5t/has_anyone_successfully_set_up_a_selfhosted
- https://www.reddit.com/r/programming/comments/p2ggf2/githubs_engineering_team_has_moved_to_codespaces/

Fetch failures worth recording:
- https://www.answeroverflow.com/m/1336062330139840602 - HTTP 429, not retrieved
- https://coder.com/docs/getting-started - HTTP 404
- reddit.com, www.reddit.com, old.reddit.com, and reddit .json - blocked / login wall / 403
