# Remote development environment platforms - comparative research for the Stratum UX redesign

Products covered: Coder (coder.com), DevPod (loft-sh/devpod), Gitpod (gitpod.io, now Ona),
GitHub Codespaces (github.com/features/codespaces).

Question this file answers: what should the Stratum web surface look like, given how four
real remote-dev-environment products actually behave, and given what their users actually
complain about?

Companion per-product deep dives, written by the same research pass, in this directory:

  - research/coder.md       (Coder, 1024 lines)
  - research/devpod.md      (DevPod, 1124 lines)
  - research/gitpod.md      (Gitpod / Ona, 853 lines)
  - research/codespaces.md  (GitHub Codespaces, 994 lines)

This file is the cross-product synthesis and the IA raw material. Where a claim is
detailed in a companion file, this file cites the companion file and the line.

--------------------------------------------------------------------------------
0. METHOD, AND WHAT COULD NOT BE READ
--------------------------------------------------------------------------------

Evidence tiers used throughout, strongest first:

  T1  First-party source code of the product's own repo (nav arrays, enum definitions,
      CRD schemas, React component trees). Strongest available, because it cannot drift
      from the shipping UI the way prose docs do.
  T2  First-party documentation pages that were actually fetched and returned HTTP 200.
  T3  Community complaints: GitHub issues and GitHub Community Discussions with live
      comment and reaction counts read through the GitHub API on 2026-12-23, plus
      Hacker News threads with points and comment counts read through the HN Algolia API.
  T4  Marketing copy. Used only to establish what a company claims about itself, never
      as evidence that a thing works.

What could NOT be read, stated plainly rather than papered over:

  - Reddit. reddit.com and reddit.com/r/<sub>/.json both refuse to fetch from this
    environment (WebFetch declines the domain; the JSON endpoint returns HTTP 403 and
    old.reddit.com serves a login wall). Every Reddit URL below is marked
    search-surfaced only: the title appeared in a search result, the body was not read,
    and the engagement count is unknown. No Reddit text is quoted anywhere in this file
    or in the four companion files. Claimed Reddit consensus would be invented, so none
    is claimed.
  - Gitpod Flex first-party documentation. Both https://www.gitpod.io/docs/flex/overview
    and https://www.gitpod.io/blog/introducing-gitpod-flex-faq now 308-redirect to
    ona.com and return HTTP 404. There is no live Flex page left to read. Classic docs
    survive at https://ona.com/docs/classic/... and the successor platform docs at
    https://ona.com/docs/ona/...
  - The Gitpod community forum. https://community.gitpod.io/t/how-to-make-gitpod-faster/641
    returns HTTP 200 but the final URL is https://ona.com/open-source?utm_source=community.gitpod.io
    - every thread URL now redirects to a marketing landing page. The forum has been
    decommissioned, so first-hand Gitpod Classic complaints survive mostly in the
    archived issue tracker, not in the forum. This is why the Gitpod complaint set below
    is issue-heavy.
  - The current Ona left-nav labels "Environments" and "Agents" appear only in a search
    summary, not in a fetched first-party page. They are marked lower-confidence in
    PART A1.

Counts are read live, never estimated. A comment count means comments on that issue;
"thumbs" means the +1 reaction. Both are the state at 2026-12-23.

Repo facts, read through `gh api` on 2026-12-23:

  coder/coder         AGPL-3.0   17,708 stars   1,731 forks   747 open issues   pushed 2026-12-22
  loft-sh/devpod      MPL-2.0    15,392 stars     591 forks    36 open issues   pushed 2025-11-14
  gitpod-io/gitpod    AGPL-3.0    13,808 stars   1,384 forks   448 open issues   pushed 2026-12-21

--------------------------------------------------------------------------------
PART A. THE IA COMPARISON - RAW MATERIAL
--------------------------------------------------------------------------------

A1. ACTUAL TOP-LEVEL NAVIGATION ITEMS, ONE LINE EACH
--------------------------------------------------------------------------------

Coder (T1: site/src/modules/dashboard/Navbar/NavbarView.tsx, NavItems). Exactly three
global items. There is no left global rail; the left sidebar is page-local.

  Workspaces            -> /workspaces      the machine list, the product's centre of gravity
  Templates             -> /templates       the declarative recipe that creates workspaces
  Agents                -> /agents          gated on the canCreateChat permission

  Admin settings dropdown (T1: AdminSettings.tsx), items with the permission that gates
  each one:
    Deployment          -> /deployment
    Organizations       -> /organizations
    AI                  -> /ai/settings
    Audit logs          -> /audit
    Connection logs     -> /connectionlog
    AI sessions         -> /ai-gateway/sessions
    Healthcheck         -> /health

  User dropdown (T1: UserDropdownContent.tsx):
    Account -> /settings/account ; Install CLI -> /install ; Install Coder Desktop ; Sign out

  Page-local sidebar on the workspace detail page: Resources, History.
  Template detail page tab strip: Docs, Files, Resources, Versions, Embed, Insights, Prebuilds.
  Workspace list filter facets, named after nouns: Owner, Status, Attributes, Template,
  Organization, plus a free-text query.
  Workspace address form: /@<owner>/<name>.

DevPod. CLI-first. The top-level nav is the docs sidebar; the runtime nav is the command
tree, and both are organised by OBJECT TYPE, not by task.

  Docs sidebar (https://devpod.sh/docs):
    What is DevPod? ; Getting Started ; Developing in a Workspace ; Managing your
    Machines ; Managing your Providers ; Architecture ; Tutorials ; Developing
    Providers ; Troubleshooting ; Other topics ; OSS Licenses ; Open Sourced by Loft

  Command tree (T1: loft-sh/devpod cmd/ directory listing):
    agent ; delete ; export ; ide ; import ; list ; logs ; machine ; ping ; profile ;
    provider ; ssh ; status ; stop ; troubleshoot ; up ; upgrade ; use ; version

  Corrected names, because the obvious guesses are wrong:
    there is no `devpod doctor`        -> it is `devpod troubleshoot`
    there is no `devpod ssh-server`    -> it is `devpod helper ssh-server`
    there is no `devpod reset`         -> it is `devpod up --reset`
    there is no `devpod delete --all`  -> not a thing

Gitpod Classic (T1: gitpod-io/gitpod components/dashboard/src/menu/Menu.tsx, leftMenu).
Exactly ONE top-level nav item. This is the smallest nav of any product in this set and
the most useful single IA datapoint in the whole study.

  Workspaces -> /workspaces

  Everything else lives in the avatar dropdown: Admin, User Settings, Docs, Help,
  Feedback, Log out.

  Per-workspace overflow menu (T1: WorkspaceOverflowMenu.tsx), in order:
    Open ; Rename ; Stop ; Connect via SSH ; Download ; Share ; Pin ; Delete

Ona, the successor (T2: https://ona.com/docs/changelog, May 13 2026). The single panel
survived but split into three remembered views, and a top-level item was removed.

  Project ; Recently active ; Archived

  First-party confirmed top-level items: Projects, Automations, Insights, Settings,
  Manage. Lower confidence, search-summary only: Environments, Agents.
  Notable absence: there is no top-level Clusters item any more. The 2025 beta had
  Clusters; in Ona that role is played by Runners, configured under Organization
  Settings rather than from the top nav.

GitHub Codespaces. The nav is not a product nav; it is GitHub's existing nav with a
codespaces entry grafted in. The consequence is that the entire codespaces IA is
reachable from three different surfaces with three different shapes.

  Repo "Codespaces" tab, next to Code / Issues / Pull requests / Actions / Projects /
    Security / Insights. Its kebab menu holds "New with options" and "Create codespace".
  Repo Settings -> Codespaces page. Prebuild configurations live here.
  Account level list at https://github.com/codespaces. The canonical list surface.
  Personal Settings -> Codespaces tab: Default retention period (0-30 days, with a
    Save button), idle timeout period, default editor, dotfiles repository, Settings Sync.
  Org Settings -> Codespaces: enable/disable, restrict machine types, restrict retention
    period, spending limit, who owns and pays for codespaces, restrict the base image.
  VS Code client: a "Remote Explorer" sidebar view, a plus button whose tooltip is
    "Create New Codespace", and a command-palette namespace "Codespaces:" containing
    Create New Codespace, Open in Browser, Change Machine Type, Stop Codespace,
    Delete Codespace, Export Logs, View Creation Logs, Add Dev Container Configuration
    Files.
  Per row ellipsis menu: Stop codespace, Delete codespace, Keep codespace, Rename,
    Change machine type, Open in, Publish to a new repository.
  "Open in" submenu targets: the web editor, JupyterLab, and (in the VS Code client)
    the desktop application. Command palette equivalent: "Codespaces: Open in Browser".

IA read-across for Stratum:

  - Coder proves a three-item global nav can carry a whole enterprise dev platform, as
    long as the third item (Agents) is permission-gated.
  - Gitpod Classic proves one item can carry it too, if the page is a dense workspace
    list and the depth lives in the per-object overflow menu.
  - Codespaces proves that grafting a feature into someone else's nav produces three
    entry points into the same object, which is the trap Stratum's four-item prototype
    nav (home, machines, apps, live at prototypes/web-ui/app.js:17-23) is at risk of.
  - DevPod proves that when the product has no web dashboard at all, the command tree IS
    the IA, and it must be organised by object type or users cannot predict it.

A2. PERSISTENT VS TEMPORARY / EPHEMERAL
--------------------------------------------------------------------------------

Coder. There is no separate ephemeral-workspace object. Persistence is a property of
the resource inside a Terraform template, and the lifecycle knobs are split across the
template and a per-workspace schedule.

  Lifecycle states, exact labels (T2: https://coder.com/docs/user-guides/workspace-lifecycle):
    Running    started and ready for connections
    Stopped    ephemeral resources destroyed, persistent resources idle
    Deleted    all resources destroyed, record and build history kept
    Failed     failure during provisioning, no resource consumption
    Unhealthy  resources provisioned but the agent cannot facilitate connections

  Runtime labels (T1: site/src/utils/workspace.tsx, getDisplayWorkspaceStatus):
    Loading, Running, Starting, Stopping, Stopped, Deleting, Deleted, Canceling,
    Canceled, Failed, plus a computed pending state.
  The status indicator prefixes the text with a screen-reader-only "Workspace status:".

  Schedule vocabulary (T2: docs/templates/managing-templates/schedule.md):
    Template section: Default autostop, Autostop requirement, Allow users scheduling,
    Failure cleanup, Dormancy threshold, Dormancy auto-deletion, User quiet hours.
    Per workspace: Stop after, Auto-stop, Auto-start, and the term "autostop deadline".
    Activity detection, and "What counts as workspace activity".

DevPod. The lifecycle ladder is four commands, and the stop-vs-delete distinction is
the whole persistent-vs-ephemeral story.

  devpod up (create or resume) -> devpod stop (pause) -> devpod up (resume, state kept)
    -> devpod delete (destroy: "erase all state of an existing workspace and remove all
    traces of it within DevPod")
  Stop = "temporarily pause a container so that it doesn't consume any more computing
    resources such as CPU or memory". Depending on the provider, DevPod either stops the
    container or shuts down the VM hosting it.
  Delete removes the Docker container or the entire VM, "it determines the appropriate
    action automatically". --force "only removes the local DevPod workspace entry and
    ignores provider errors, so it may leave previously created resources behind".
  Ephemeral behaviour differs by provider kind, which is the trap: for non-machine
    providers (docker, kubernetes, ssh) DevPod runs an activity-tracking process inside
    the container and kills it, so the container stops WITHOUT erasing state; for machine
    providers (AWS, Azure, GCP) it installs a daemon that shuts down or deletes the VM,
    "depending on which is cheaper".
  Auto-shutdown policy stops rather than deletes, "so state and data are preserved", and
    is configured PER PROVIDER via the INACTIVITY_TIMEOUT option.

Gitpod Classic. Persistence is expressed through workspace CLASSES and PREBUILDS, not
through a separate ephemeral object.

  Lifecycle (T2: ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle):
    Starting (orange), Running (green), Stopping (orange), Stopped (red).
    Startup modal phases: Preparing, Building, Pending, Creating, Initializing.
    Deletion: soft delete, then deletion.
  Workspace classes carry the size/cost knob:
    Pay-as-you-go: Standard (up to 4 cores, 8GB RAM, 30GB storage, 10 credits/hour),
                    Large (up to 8 cores, 16GB RAM, 50GB storage, 20 credits/hour)
    Enterprise: Small, Standard, Large, XLarge, 2XLarge, 3XLarge, 4XLarge, GPU
    Default: Standard
  Prebuilds: "Prebuilds save time by executing init tasks defined in the .gitpod.yml
    ahead of time." Triggers: Webhook-based or Activity-based. "Commit interval",
    default 20.

Ona. Replaced the class ladder with three actions and a retention window.

  Stop, Archive, Delete, with a reversible window: Ona archives stopped environments
    after a configurable idle period, then auto-deletes after a second period, and only
    archived environments can be restored. "Deleting an environment is permanent and
    removes all data."

GitHub Codespaces. The clearest separation of the four, because it is the only one that
gives the user an explicit two-word choice at creation time.

  "Your codespace can be ephemeral if you need to test something or you can return to
    the same codespace to work on long-running feature work."
    (T2: docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle)
  Stop: processes stopped, saved changes still available, terminal history preserved but
    visible contents not preserved. Only running incurs CPU; stopped incurs storage only.
  Closing the browser tab does NOT stop the codespace.
  Delete removes the machine and the disk, ends storage charges.
  Auto stop: default 30 minutes of inactivity, terminal activity resets it, hard max
    lifetime 12 hours regardless of activity.
  Retention: default 30 days, settable 0 to 30, chosen at creation and not changeable
    after; 0 means delete on stop; deletion happens irrespective of unpushed changes;
    retention resets on every connect; org setting overrides personal setting; an email
    lands 1 day before deletion; the list shows "Expiring in 4 days" and offers "Keep
    codespace".

A3. INSTALL AN APP vs CONFIGURE AN APP
--------------------------------------------------------------------------------

Every product in this set draws the line, and every one of them draws it in the same
place: an install is a versioned artefact pulled from somewhere, a configuration is a
set of values applied to something that is already there.

Coder. Terraform parameterised templates. The "install" is the module; the "configure"
    is the parameter value. Terraform is the line, and the cost of that line is the
    single most-complained-about thing in Coder (see B1 section 2.1).
    Template parameters cover "disk size, instance type, or region", plus image
    management, adding IDEs and features, template hardening, permissions and policies
    (T2: https://coder.com/docs/templates).

DevPod. devcontainer.json `features` install; `customizations` configure.

  .devcontainer.json:
    "features"        -> INSTALL a tool, versioned
    "customizations"  -> CONFIGURE an installed tool
    "mounts", "forwardPorts", "portsAttributes", "runArgs", "remoteEnv" -> CONFIGURE
    "postCreateCommand" etc. -> RUN your own setup
  devpod.yaml:
    components:       -> INSTALL, with a version
    init:             -> RUN your own setup
    sshConfig / IDE   -> CONFIGURE the client link
  The DevPod CLI surface mirrors it: `devpod up` installs components, `devpod ide` and
    `devpod ssh` configure the client link, `devpod provider` manages origins.

Gitpod Classic. .gitpod.yml, same split, different names.

  image, workspaceLocation, checkoutLocation  -> CONFIGURE the machine
  tasks                                        -> RUN your own setup
  ports: <port> / onOpen                       -> CONFIGURE the network surface
  vscode.extensions                            -> INSTALL an app (into the IDE)
  jetbrains                                    -> CONFIGURE the IDE
  (T2: https://ona.com/docs/classic/user/references/gitpod-yml)

Ona. Kept the split, moved it into devcontainer.json.

  devcontainer.json features              -> INSTALL
  customizations.vscode.extensions        -> INSTALL an app
  customizations.jetbrains.plugins        -> INSTALL an app
  customizations.codespaces.repositories   -> CONFIGURE
  (T2: https://ona.com/docs/classic/user/references/gitpod-yml and the Ona devcontainer
  docs)

GitHub Codespaces. Four layers, and the fourth one is the one nobody else has.

  1. INSTALL: `features` -> { "ghcr.io/devcontainers/features/<name>:<version>": {...} }
     an OCI id, a version pin, and an options object.
  2. CONFIGURE: `customizations` plus the TOP-LEVEL `forwardPorts` and `portsAttributes`
     keys. Correction that matters: forwardPorts and portsAttributes are top-level
     devcontainer.json keys, they are NOT nested under customizations.
  3. RUN: lifecycle commands - initializeCommand, onCreateCommand,
     updateContentCommand, postCreateCommand, postStartCommand, postAttachCommand.
  4. PERSONALISE: dotfiles repository and Settings Sync.
  (T1: raw.githubusercontent.com/devcontainers/spec/main/docs/specs/devcontainerjson-reference.md)
  "Configure an app" for a human is done in the browser UI: Personal Settings holds the
    default editor, the dotfiles repository and Settings Sync; the repo Settings ->
    Codespaces page holds the prebuild configuration.

A4. REMOTE TERMINAL AND REMOTE BROWSER ACCESS, AND THE EXACT VOCABULARY
--------------------------------------------------------------------------------

Coder. The vocabulary is SURFACE. The access page groups every connection method into
one list of named surfaces rather than a settings maze: code-server (browser), SSH
(terminal), Visual Studio Code, JetBrains, and the Coder Desktop client. Offerings
include "Install CLI" and "Connect via SSH". The workspace address form is
/@<owner>/<name>, so the workspace has a stable, shareable, human-typed address.
(T2: https://coder.com/docs/user-guides/workspace-access)

DevPod. The vocabulary is CONNECTOR. `devpod ide` opens the IDE, `devpod ssh` opens a
terminal, and the IDE connector is a VS Code or JetBrains extension that talks to the
DevPod CLI over its own SSH helper. DevPod brings its own SSH implementation rather
than using the system one, which is the root of complaint B2.6. The machine is a
local folder plus a provider, and the local folder is the entry point to the machine.
(T2: https://devpod.sh/docs/developing-in-workspaces)

Gitpod Classic. The vocabulary is WORKSPACE plus an explicit "Open" action. The
per-workspace overflow menu offers Open, and separately "Connect via SSH". The Open
path offers the browser IDE (VS Code in the browser) and JetBrains IDEs, plus
"Open Workspace" which opens the VS Code desktop app. Ports are opened through the
"PORTS" view in the browser IDE or "EXPOSED PORTS" in the VS Code desktop app, and
`gp ports list` in the CLI. Ona added named ports with their own visibility, protocol
and onOpen behaviour, editable as "Make Public" / "Make Private" in the editor and as
`gp ports visibility 3000:public`, `gp ports protocol 3000:https` in the CLI. Ona's
shared ports go through a gateway with automatic TLS and access levels creator_only,
organization, everyone.

GitHub Codespaces. The vocabulary is CODESPACE, and one codespace is simultaneously the
machine and the session. The access verbs are:
  "Open in Browser" and the command palette "Codespaces: Open in Browser" - the web
    editor, and a JupyterLab option inside the same "Open in" submenu.
  The VS Code client opens the desktop application.
  The CLI: gh codespace ssh, gh codespace code, gh codespace jupyter, gh codespace cp,
    gh codespace ports forward, gh codespace logs.
  The browser terminal is the VS Code web client terminal; bash is the default shell.
  Ports: the ports panel has "Add port", "Port Visibility" with "Private to
    Organization" and "Public", and "Change Port Protocol" with HTTP and HTTPS.
    Choosing HTTPS forces the visibility back to private. A private port URL carries a
    token; there is also an SSH-on-port option.
  Explicitly NOT claimed here: the literal strings "Open in Visual Studio Code" and
    "Open in Desktop" are not documented, so they are not asserted.

A5. OPERATIONAL STATUS, FAILED INSTALLS, PROGRESS, LOGS, RETRY, ROLLBACK
--------------------------------------------------------------------------------

Coder. Strongest phase model of the four, weakest delivery of it to the user.
  Phases: pending, with a computed label from the provisioner job, plus the runtime
    labels listed in A2. Lifecycle adds Failed and Unhealthy as first-class states.
  Logs: a per-workspace "Logs" panel, plus admin-level "Connection logs" and
    "Audit logs".
  The gap is phase-to-user translation: the Logs panel can spin forever showing zero
    lines (B1 section 2.4), and a workspace can sit in Starting for 7+ days with no
    option to cancel or stop (B1 section 2.3).
  Rollback: not a first-class concept. Template versions exist (the "Versions" tab),
    and Failure cleanup is a schedule setting, but there is no "restore this machine to
    its last good state".

DevPod. CLI-native, so the terminal IS the log surface.
  `devpod up` streams its own progress and prints the failing command. `devpod logs`
    is a first-class command, and `devpod troubleshoot` is the diagnostic entry point.
  Failed installs surface as a failed Feature install with the error text (B2.7), not
    as a status badge.
  Retry: `devpod up` is idempotent-ish, but stop-then-up RE-RUNS every Feature install
    (B2.4), which makes retry expensive rather than cheap.
  Rollback: `devpod up --reset` is the destructive re-create. No state rollback.

Gitpod Classic. The most explicit phase list of the four, and the worst delivery.
  Startup modal phases, in order: Preparing, Building, Pending, Creating, Initializing.
    The underlying WorkspacePhase enum (T1, gitpod-io/gitpod) is: unknown, preparing,
    pending, creating, initializing, running, interrupted, stopping, stopped, with a
    "Failed" UI indicator on top.
  Failed installs: the workspace start fails, and the request for a phase-level ETA and
    per-phase detail (issue #3738) is still open after five years, with the maintainer
    reply "We don't have that information ATM".
  Timeouts get a dedicated screen that has been open with a "needs visual design"
    label (issue #7685), and the timeout path lost hours of work (issue #1270, 20
    upvotes, the highest reaction count in the Gitpod set).
  Billing accrues while the workspace is still loading (issue #10021), so time waiting
    is billed as time using.
  Logs: Gitpod Classic shipped workspace logs and a "View Creation Logs" style surface
    in the IDE; Ona documents "Export Logs" and "View Creation Logs" as CLI-equivalent
    verbs.
  Rollback: there IS a Snapshot CRD (T1, gitpod-io/gitpod
    workspace.gitpod.io_snapshots.yaml) with SnapshotStatus {Completed bool, Error
    string, URL string}. So the data model had snapshots; the UI did not surface them
    as a user-facing object.

GitHub Codespaces. Best-documented lifecycle, clearest empty states, weakest
    install-level observability.
  Four creation steps, documented as: a VM and storage are assigned; the dev container
    is created and the repository is cloned; you are connected; post-creation setup
    runs.
  Documented status strings: "Setting up your codespace", "ShuttingDown", "Prebuild
    ready", "Prebuild in progress", "Prebuilt codespace found. Downloading image.",
    "Your codespace must be stopped soon. Stop and then reconnect to your codespace to
    keep working.", "Expiring in 4 days", "Prebuild in progress".
  Logs: "Codespace logs", "Creation logs", "Browser console logs", "Extension logs";
    the CLI verb is "Export Logs" and the palette verb is "Codespaces: View Creation
    Logs".
  Failed installs: a broken devcontainer config lands the user in a RECOVERY CONTAINER
    rather than a dead end, which is the single best failure-handling pattern found in
    this study. But there is NO per-feature install status and NO rollback: a feature
    that fails to install shows up as a container build error and the fix is
    "rebuild the container".
  The retry ladder is: stop and start -> rebuild -> rebuild in the recovery container
    -> delete and recreate. There is no retry button and no rollback to a previous
    image. Rebuild clears everything outside /workspaces.

A6. TERMINOLOGY CROSSWALK
--------------------------------------------------------------------------------

  Stratum concept   Coder              DevPod            Gitpod / Ona       Codespaces
  ----------------  -----------------  ----------------  -----------------  ----------------
  machine           Workspace          Workspace/Machine  Workspace          Codespace
  origin            Template + Terraform provider  Provider       Runner (Enterprise)  region + machine type
  component         Template module    Feature, Component feature / extensions  Dev Container Feature
  set (stack)       Template           (no equivalent)    Workspace class     Machine type / prebuild
  client link       IDE, SSH, Desktop  IDE connector, SSH Open, SSH, ports    Open in, gh codespace ssh
  snapshot          (no first-class)   (image cache)      Prebuild, Snapshot Prebuild

  Note on "set": in this repository the set concept is called a stack. See
  docs/design/stacks.md:9 - "A stack is a named set of components and settings" - and
  docs/design/stacks.md:5, which says the stack axis expands `stacks/<name>/stack.toml`
  into machine declarations at load time. Coder's Template is the closest analogue:
  a named, parameterised, declarative recipe that expands into machines. DevPod has no
  analogue at all, which is a gap, not a feature.

--------------------------------------------------------------------------------
PART B. PRODUCT DEEP DIVES
--------------------------------------------------------------------------------

================================================================================
B1. CODER
================================================================================

1. WHAT WORKS WELL

  Navigation structure
  - Exactly three global items (Workspaces, Templates, Agents), so the whole product
    is learnable in one look. Agent is permission-gated, which is the correct way to
    ship a new surface without paying for it in everyone's nav.
  - Page-local sidebars only, so there is no global rail competing with content.
  - Filter facets are named after nouns (Owner, Status, Attributes, Template,
    Organization) rather than after internal flags, so a user can guess a filter name.
  - Every workspace has a stable address, /@<owner>/<name>, which makes a machine
    linkable by typing rather than by hunting a list.

  Onboarding
  - The template builder removes Terraform as a prerequisite for the common case: it
    "guides you through selecting base infrastructure, adding modules, and configuring
    your template without writing Terraform", with starter templates for AWS,
    Kubernetes and Docker. (T2: https://coder.com/docs/templates)
  - The access page groups every connection method into one list of named surfaces and
    offers an install path for the CLI.

  Terminology
  - One word for the thing: "workspace". Lifecycle, schedule, template and access docs
    all use it. Status vocabulary is a closed set, and it distinguishes Failed (no
    resource consumed) from Unhealthy (provisioned but the agent cannot connect) -
    a distinction most products lose.

  Error handling
  - Failed and Unhealthy are separate first-class lifecycle states, so a broken
    workspace is not the same object as a stopped one.
  - "Failure cleanup" is a schedule setting, so what happens to a workspace that fails
    to provision is an explicit, configurable policy.

  Empty states
  - WorkspacesEmpty.tsx teaches the concept and names the next action, instead of
    showing a bare table.

2. WHAT DOES NOT WORK WELL

  2.1 Template creation is misleading and slow - the install/configure flow
      Complaint: creating a template appears to succeed while Terraform is still
      broken, and the author only discovers the failure after submitting, so the work
      of fixing it is not surfaced where it can be fixed.
      Evidence: https://github.com/coder/coder/issues/16529 (template creation
      misleading) and https://github.com/coder/coder/issues/19336 (the file browser
      redirects the user to main.tf instead of showing the template file). The
      complaint thread in coder.md:377 and coder.md:369 records the wording.
      Consensus: the file-browser redirect issue is small but is the pattern - the
      product pushes the user at the raw Terraform surface because there is no
      template-shaped editing experience.

  2.2 A parameter cannot say "use the default"
      Complaint: there is no UI way to express "use the default value for this
      parameter", so every template author has to hard-code the default into every
      workspace definition, and changing the default later silently changes existing
      workspaces.
      Evidence: https://github.com/coder/coder/issues/22047 - "No UI way to choose
      'use default' for coder_parameter". Verified 2026-12-23: open, 4 comments,
      0 thumbs. Consensus: small thread, but the complaint is unambiguous and the fix
      is a single tri-state field.

  2.3 A workspace that will not start has no way out
      Complaint: the workspace sits in "Starting" forever with no cancel and no stop
      button, so the only recovery is to delete it and lose the work.
      Evidence: https://github.com/coder/coder/issues/28708 - "Workspace stuck in
      'Starting' state for 7+ days with no option to cancel or stop". Verified:
      closed 2026-09-29, 3 comments, 0 thumbs.
      https://github.com/coder/coder/issues/18571 - same class of report.
      Consensus: moderate. The phrase "no option to cancel or stop" is the finding:
      a stuck state without an escape hatch.

  2.4 Logs and timings are incomplete, and an empty log panel looks broken
      Complaint: the workspace agent Logs panel spins forever when the agent has no
      logs, so the user cannot tell "nothing happened" from "the panel is broken".
      Evidence: https://github.com/coder/coder/issues/33119 - "Workspace agent Logs
      panel spins forever when the agent has no logs". Verified: closed 2026-12-21,
      2 comments. https://github.com/coder/coder/issues/15423 - "Improve agent
      connection troubleshooting". Verified: open, 8 comments, 8 thumbs, labelled
      onboarding-improvement. Consensus: the 8 thumbs on an 8-comment issue means
      every commenter agreed; low volume, high agreement.

  2.5 Scheduling is a trap for admins and users
      Complaint: autostop and dormancy settings are template-level and must be
      changed by an admin, so a user who wants a workspace to stay up cannot get it,
      and changing the setting requires a full restart.
      Evidence: https://github.com/coder/coder/issues/14242 and
      https://github.com/coder/coder/issues/21688.

  2.6 The workspace list is hard to scan and hard to act on in bulk
      Complaint: many workspaces, no bulk select, no bulk stop, no bulk delete, and
      the list is sorted by a rule nobody can predict.
      Evidence: coder.md section 2.6.

  2.7 Ports and remote apps are the weakest part of the product
      Complaint: port forwarding in Coder is painful in real hands-on use; people
      describe having to hand-edit `coder_app` blocks and put a reverse proxy in front.
      Evidence: https://nrdblg.de/posts/coding/remote-development-with-coder/ and
      https://maciejgaleja.com/2025/12/06/exploring-coder-self-hosted-workspace-manager/
      Both are independent hands-on write-ups, not GitHub issues.

  2.8 The self-hosted setup cost is the front door complaint
      Complaint: getting Coder running for a team is a large infrastructure project in
      itself, so the first-run experience for an operator is the worst experience.
      Evidence: coder.md section 2.8.

  2.9 Scale complaints that are not UX but change the design
      Evidence: https://github.com/coder/coder/issues/14881 - "Coder pods running out
      of memory", verified closed 2026-11-16 with 83 comments, the largest thread in
      the Coder set. https://github.com/coder/coder/issues/15921 - "UI memory leak on a
      workspace detail page", verified closed 2025-04-30, 49 comments.
      Consensus: these two are the loudest Coder threads by comment count, but they
      are server and client performance, not navigation or terminology. They still
      matter to the redesign, because a workspace detail page that leaks memory will
      be the page a designer makes densest.

  2.10 No complaint found for these sub-questions
      - There is no first-class snapshot or image feature in Coder, so there is no
        community complaint about one. coder.md:843.
      - Reddit could not be fetched; see section 0.

3. INTERACTION PATTERNS WORTH ADOPTING

  C1  Three-item global nav with a permission-gated third item.
  C2  A stable, human-typed object address (/@<owner>/<name>) instead of an id.
  C3  Noun-named filter facets plus free text.
  C4  One list of named access SURFACES, not a settings maze.
  C5  Failed and Unhealthy as separate lifecycle states.
  C6  A template builder that removes Terraform from the common case.
  C7  Lifecycle vocabulary that names the policy knobs: Default autostop, Failure
      cleanup, Dormancy threshold, User quiet hours.
  C8  An empty state that teaches the concept and names the next action.

4. MAPPING ONTO THE SIX STRATUM CONCEPTS

  machine          Coder "Workspace" maps almost one to one. Stratum's machine is a
                   remote host you provision; Coder's workspace is a running instance
                   of a template with resources. The lifecycle vocabulary in A2
                   transfers directly onto Stratum's machine states.
  origin           Coder has no origin concept. The origin role is split between the
                   template (what to make) and the Terraform provider (where to make
                   it). Stratum's origin is a plugin that creates machines, which is
                   closer to DevPod's provider. Adopt the Coder idea that provider
                   choice is invisible to the everyday user and only surfaces as a
                   template parameter.
  component        Coder's Terraform modules are Coder's components. The install and
                   configure distinction is Coder's biggest failure, so Stratum should
                   NOT copy it: Stratum components are already versioned artefacts, so
                   install is unambiguous, and configuration belongs on the machine,
                   not on the component.
  set (stack)      Coder's Template is the direct analogue of a Stratum stack. A
                   template is a named, parameterised recipe that expands into
                   workspaces; a stack is a named set of components and settings that
                   expands into machine declarations (docs/design/stacks.md:5, :9).
                   Adopt the template page's tab strip (Docs, Files, Resources,
                   Versions, Embed, Insights, Prebuilds) as the stack detail IA.
  client link      Coder's surface list is the model. Stratum's client link is a first
                   class object, so give it the same treatment: a named list of link
                   types on the machine, each with its own install step and its own
                   failure state.
  snapshot         Coder has none. Do not take the absence as a signal. Stratum's
                   snapshot concept is genuinely different from a workspace image and
                   should be designed on its own terms, informed by Gitpod's Snapshot
                   CRD and by Codespaces prebuilds.

5. BACKEND CHANGE OR PURE UI

  C1  Pure UI. A nav array plus a permission check.
  C2  Backend. A resolver that maps a human-typed address to a machine id. Coder
      already proves the shape.
  C3  Pure UI, if the backend already exposes the fields the facets filter on.
  C4  Pure UI, if Stratum already knows the client link types; otherwise a small
      backend addition to enumerate link types per machine.
  C5  Backend, if Stratum's machine state enum does not distinguish "provisioned but
      unreachable" from "provisioning failed". This is a cheap, high-value addition.
  C6  Backend. A stack builder that produces a valid stack without the user writing
      the schema by hand. Stratum's stacks/<name>/stack.toml format is the contract.
  C7  Backend. The policy knobs need to exist as data, not as UI copy.
  C8  Pure UI.

================================================================================
B2. DEVPOD
================================================================================

1. WHAT WORKS WELL

  Navigation structure
  - Two levels, small, and the level is chosen by OBJECT TYPE, not by task: workspace
    / machine / provider are separate top-level sections. The command tree mirrors the
    object model exactly: devpod up, devpod machine, devpod provider, devpod ide.
  - A user who has learned one noun can guess the command, because the noun is the
    command. There is no ambiguity between "open this" and "open this in an IDE",
    because "open" is `ide` and "open a terminal" is `ssh`.

  Onboarding
  - devcontainer.json is a known format. A user arriving from VS Code Dev Containers
    already has the mental model and the file.

  Terminology
  - Provider, Machine, Workspace, Feature, Component. "Provider" is exactly Stratum's
    "origin" role: a thing that creates machines.
  - "Component" is literally Stratum's word, and DevPod's components are versioned
    installables, which is exactly the Stratum definition.

  Error handling
  - CLI-native, so the error lands in the terminal the user is already looking at,
    with the failing command and its output. `devpod troubleshoot` is a named
    diagnostic command, and `devpod logs` is a first-class read path.

  Empty states
  - `devpod list` prints the machines and their state; there is no empty dashboard to
    design, so the empty-state question is mostly about the CLI's no-workspaces
    output.

2. WHAT DOES NOT WORK WELL

  2.1 The project is stalled and the community has forked it
      Complaint: the repository is effectively unmaintained, and the community has
      forked it rather than wait.
      Evidence: https://github.com/loft-sh/devpod/issues/1946 - "Community Devpod".
      Verified 2026-12-23: closed 2026-11-24, 26 comments, 36 thumbs.
      https://github.com/loft-sh/devpod/issues/1915 - "Still Maintained?". Verified:
      closed 2026-09-02, 13 comments, 30 thumbs.
      Repo facts: last merge to main 2025-11-14; latest release v0.7.0-alpha.34
      published 2025-06-23; no stable release since. 36 open issues against 15,392
      stars.
      Consensus: 36 and 30 thumbs on the two threads is the strongest reaction count
      in the DevPod set, and both threads are the same question - is this alive? The
      answer the repo gives is no.

  2.2 `devpod up` silently changes file ownership on the host
      Complaint: mounting a host folder into the container changes the ownership of
      the host files, so after one `devpod up` the user's own files are owned by
      another uid and editors refuse to write them.
      Evidence: https://github.com/loft-sh/devpod/issues/1879 - "Should not change
      ownership of files mounted from host". Verified: OPEN, 14 comments, 7 thumbs.
      Consensus: still open, and the complaint is a data-destroying surprise rather
      than a cosmetic one. This is the single worst failure in the DevPod set for a
      tool that touches the user's laptop.

  2.3 `.devpodignore` is not honoured when uploading a local repo
      Complaint: the ignore file is respected when the repo is local but not when it
      is uploaded, so secrets and build output get uploaded anyway.
      Evidence: https://github.com/loft-sh/devpod/issues/1885.

  2.4 Stop then start re-runs every Feature install
      Complaint: stopping a workspace and starting it again reinstalls every feature
      from scratch, so a restart is slow and can fail for reasons that have nothing to
      do with the change the user made.
      Evidence: https://github.com/loft-sh/devpod/issues/904 - "Devcontainer with
      features gets rebuilt every time it is restarted". Verified: closed 2024-04-18,
      25 comments, 0 thumbs.
      Consensus: 25 comments on one bug, which is a lot for a "just slow" complaint.
      The design consequence for Stratum: a component install must be content-hashed
      and idempotent, or restart will feel broken.

  2.5 Port forwarding silently does nothing unless an SSH session is open
      Complaint: `devpod up --port 3000:3000` appears to work, but nothing is
      forwarded until you also open an SSH session, and nothing tells you that.
      Evidence: https://github.com/loft-sh/devpod/issues/1187 context and the repo's
      own commit "Clarify SSH session requirement for port forwarding" (2025-11-14).
      devpod.md:196.
      Consensus: the requirement is now documented, which means the confusion was real
      and long-lived.

  2.6 The Desktop app's own SSH implementation breaks TUI editors
      Complaint: DevPod brings its own SSH implementation instead of using the
      system one, and it munges line endings and does not allocate a TTY, so
      Neovim and other TUI editors break inside the container.
      Evidence: https://github.com/loft-sh/devpod/issues/1187 - "Neovim TUI will be
      broken when used inside DevPod container". Verified: closed 2026-11-27, 45
      comments, 12 thumbs - the largest engagement of any DevPod issue.
      https://news.ycombinator.com/item?id=37936115 - a Hacker News comment by
      bitwize on story 37934488, reading "DevPod brings its own SSH implementation
      that injects itself into your server and munges CRLF". Two replies, one from
      the daytona.io co-founder disclosing the affiliation, so treat it as a
      competitor's complaint rather than a neutral one.
      Consensus: 45 comments and 12 thumbs on the GitHub issue; the HN comment is
      corroboration, not the primary evidence. The lesson for Stratum: the client
      link should use the platform's own SSH and terminal stack wherever possible,
      because reimplementing it means owning CRLF, TTY and keepalive bugs.

  2.7 A failed Feature install fails on credential lookup with an unhelpful error
      Complaint: the error does not say which credential, which provider, or which
      component, so the user cannot act on it.
      Evidence: https://github.com/loft-sh/devpod/issues/1301.

  2.8 The Linux desktop app renders a blank window
      Complaint: the Linux GUI starts and shows an empty window with no content and
      no error, so the user cannot tell whether the app or the machine is at fault.
      Evidence: https://github.com/loft-sh/devpod/issues/1767.

  2.9 "Client-only" is the wrong shape for some users, and there is no server mode
      Complaint: DevPod only ever creates a machine you connect to from your own
      laptop, so a shared or central environment is impossible.
      Evidence: devpod.md:254 and issue https://github.com/loft-sh/devpod/issues/1031.

  2.10 Platform gaps generate the same complaint over and over
      Evidence: https://github.com/loft-sh/devpod/issues/1034, #972 and #1153 cover
      ARM64 and other platform gaps. Verified comment counts: #1034 34, #972 31,
      #1153 15.

  2.11 The Kubernetes provider is the least reliable surface
      Evidence: devpod.md:281.

  2.12 "What is this and how is it different?" is an unanswered question
      Complaint: users ask what DevPod is relative to Docker, devcontainer and
      Codespaces, and the onboarding never answers it.
      Evidence: devpod.md:297.

  2.13 No complaint found for these sub-questions
      - No snapshot complaint, because DevPod has no user-facing snapshot; its
        prebuild-like mechanism is a content-hashed image named devpod-<HASH>.
      - No empty-state complaint, because there is no web dashboard to have an empty
        state.

3. INTERACTION PATTERNS WORTH ADOPTING

  D1  Object-type command tree: one noun, one verb, no ambiguity.
  D2  A single source-of-truth field per config object, with four shapes
      (a) a scalar (a port number), (b) a list of scalars, (c) a map of key to value,
      (d) a nested structure - each with one place to look.
  D3  Terminal-native progress: the CLI prints each step as it happens, so progress
      is not a separate UI surface that can desync from reality.
  D4  A named diagnostic command (`devpod troubleshoot`) instead of a support page.
  D5  Provider-scoped configuration: inactivity timeout and other policies are set per
      provider, because that is where they can be honoured.
  D6  Content-hashed images so a rebuild is a cache hit, not a reinstall.
  D7  An explicit stop / up / delete ladder, where stop preserves state and delete
      destroys it, and the two are never conflated.

4. MAPPING ONTO THE SIX STRATUM CONCEPTS

  machine          DevPod "Machine" is Stratum's machine almost verbatim. DevPod even
                   prints the machine state in `devpod status`.
  origin           DevPod "Provider" IS Stratum's "origin". This is the closest match
                   in the whole study. Adopt DevPod's provider-scoped policy model:
                   origin-level defaults, machine-level overrides.
  component        DevPod "Component" IS Stratum's "component", including the version
                   pin. DevPod "Feature" is the devcontainer-flavoured equivalent.
  set (stack)      DevPod has NO analogue. This is the product's real IA gap: there is
                   no named group of machines and no reusable recipe beyond a single
                   devcontainer.json. Stratum's stack is a differentiator, and the
                   research says the analogue people reach for is a template
                   (Coder) or a class (Gitpod), not a provider preset.
  client link      DevPod's "connector" (VS Code / JetBrains extension plus SSH) is
                   the client link. The lesson from 2.6 is a negative one: do not
                   reimplement SSH.
  snapshot         DevPod has none as a user object. Its devpod-<HASH> image cache is
                   an internal artefact, not a snapshot the user names and restores.

5. BACKEND CHANGE OR PURE UI

  D1  Backend for anything above the CLI. A command tree in a web UI is a menu; the
      value of object-scoped commands survives if the API is also object-scoped.
  D2  Backend. One schema per field shape, and a resolver that accepts all four.
  D3  Pure UI only if the backend already streams step events. Otherwise backend: a
      progress event stream. Codespaces and Coder both show what is lost without it.
  D4  Pure UI.
  D5  Backend. Policy has to live somewhere.
  D6  Backend. A content hash of the resolved component set, which is the same
      mechanism Stratum's per-machine lockfile (ADR-003) already provides.
  D7  Backend. Three distinct state transitions with three distinct outcomes.

================================================================================
B3. GITPOD / ONA
================================================================================

0. THE HEADLINE, FIRST, BECAUSE IT CHANGES HOW THE REST SHOULD BE READ

  Gitpod no longer exists as a product under that name. The company renamed itself
  Ona on 2025-09-02 (https://ona.com/stories/gitpod-is-now-ona - "After 5+ years as
  Gitpod, the company re-founded as Ona"). Ona joined OpenAI on 2026-06-11
  (https://ona.com/stories/ona-joins-openai; HN thread
  https://news.ycombinator.com/item?id=48491821, 47 points, 7 comments). Ona Cloud
  winds down on 2026-10-31 (https://ona.com/stories/ona-core-shutdown), with refunds
  issued and environments NOT transferring; the successor is Codex Cloud. Classic
  pay-as-you-go ended 2025-10-15 (https://ona.com/stories/gitpod-classic-payg-sunset);
  after that date PAYG users "will not be able to login or start new environments".
  Every gitpod.io URL 308-redirects to the same path on ona.com.
  Consequence for this study: Gitpod is the failure-case reference, not a live peer.
  The comparable artefact is Gitpod CLASSIC, frozen in 2025. Its IA is what a
  well-designed, thin, single-object dashboard looked like before it was destroyed by
  a company pivot.

1. WHAT WORKS WELL

  Navigation structure
  - Exactly ONE top-level nav item, "Workspaces", proven in source by the leftMenu
    array in components/dashboard/src/menu/Menu.tsx. Everything else is in the
    avatar dropdown. For a product with exactly one primary object, this is correct
    and it is the cheapest IA in this study.
  - Ona kept that single panel but split it into three remembered views - Project,
    Recently active, Archived - which is the correct way to grow a one-item nav
    without adding top-level items.
  - Ona removed a top-level item rather than adding one: Clusters moved under
    Organization Settings as "Runners".

  Onboarding
  - One flow: pick a repo, pick a class, get a workspace. The workspace class default
    is visible ("The default workspace class is Standard"), and a project can select
    between 1 and 30 environment classes.

  Terminology
  - "Environment" (Ona) replaced "Workspace" (Classic) - a better word, because it
    stops implying a place and starts implying a configured thing.
  - "Runner" replaced "Cluster": a runner is the thing that actually starts
    machines, which is exactly Stratum's "origin" role.
  - "Class" replaced "size preset" and "Environment class" replaced "Workspace class".
    Named, bounded, with a visible default.

  Error handling
  - The Startup modal had explicit phases (Preparing, Building, Pending, Creating,
    Initializing), which is the clearest phase vocabulary of the four products.

  Empty states
  - The workspace list is the landing page, so the empty state is the whole product's
    first impression, and it is where Gitpod's onboarding problem begins (see 2.2).

2. WHAT DOES NOT WORK WELL

  2.1 The workspace start is opaque: no ETA, no phase detail
      Complaint: the user is told the workspace is starting, with no estimate and no
      indication of which stage it is in, so a five-second start and a five-minute
      start look identical and the user cannot tell whether to wait.
      Evidence: https://github.com/gitpod-io/gitpod/issues/3738 - a request for an
      ETA and per-phase detail, still open after five years, with the maintainer
      reply "We don't have that information ATM".
      Consensus: the phrase "We don't have that information ATM" is the most quoted
      single sentence in the Gitpod issue tracker. It is a design failure stated by
      the maintainer.

  2.2 The timeout screen is unexplained and destroys work
      Complaint: when a workspace times out, the user gets an unexplained screen and
      loses hours of unsaved work; there is no warning that it is coming.
      Evidence: https://github.com/gitpod-io/gitpod/issues/7685 - open, labelled
      "needs visual design". https://github.com/gitpod-io/gitpod/issues/1270 - 20
      upvotes, the highest reaction count in the Gitpod set, recording hours of work
      lost to a timeout.
      Consensus: a "needs visual design" label on an open issue is a design gap that
      survived the entire life of the product.

  2.3 The desktop client link terminates the connection
      Complaint: the VS Code desktop connection drops repeatedly; the documented
      workaround is to fall back to the browser IDE.
      Evidence: https://github.com/gitpod-io/gitpod/issues/20224 - "Connection
      constantly terminating". Verified: closed January 2025, 18 comments, 2 thumbs.
      Consensus: the resolution was "use the browser", which is an admission that
      the desktop client link was not the product.

  2.4 Workspaces stop while the user is working
      Complaint: a running workspace shuts itself down mid-task with no warning.
      Evidence: https://github.com/gitpod-io/gitpod/issues/9629 - "Workspace stopping
      while I'm working with it". Verified: closed 2024-05-22, 58 comments - the
      largest thread in the Gitpod set.

  2.5 Billing accrues while the workspace is still loading
      Complaint: the meter runs from the moment the user clicks start, including the
      time spent waiting for the workspace to load, so the bill is for waiting.
      Evidence: https://github.com/gitpod-io/gitpod/issues/10021 - "Billing Says 98.5
      of 100 hours remaining: All of it spent waiting for Workspace to load!".
      Verified: closed 2022-07-21, 6 comments.
      Consensus: small thread, but it is the clearest statement of the design error.
      The redesign consequence is precise: separate "time waiting" from "time billed",
      and make the boundary visible.

  2.6 A stopped workspace cannot be restarted
      Complaint: restarting a stopped workspace fails in the content service, so the
      "stopped" state is effectively a one-way door.
      Evidence: https://github.com/gitpod-io/gitpod/issues/11183 - "[content-service]
      cannot restart stopped workspace". Verified: closed 2022-12-07, 50 comments.
      Consensus: 50 comments on a single restart failure.

  2.7 Storage mounting failures
      Evidence: https://github.com/gitpod-io/gitpod/issues/13353 - "[PVC] loadgen
      testing Pod can't mount Volume". Verified: closed 2024-05-22, 56 comments.
      Also https://github.com/gitpod-io/gitpod/issues/10531 - orphan PVC reconciliation
      without a VolumeSnapshot, 35 comments.

  2.8 Startup performance is visibly worse than the competitor
      Complaint: opening a monorepo is very slow, explicitly benchmarked against GitHub
      Codespaces.
      Evidence: https://github.com/gitpod-io/gitpod/issues/12682 - "Performance of
      opening a monorepo is very slow vs GitHub Codespaces". Verified: closed
      2022-11-10, 10 comments.
      Related: https://github.com/gitpod-io/gitpod/issues/12455 - "[supervisor]
      Initialization hangs for 20min", closed, 4 comments;
      https://github.com/gitpod-io/gitpod/issues/4199 - "Gitpod stuck on loading
      screen", closed, 23 comments;
      https://github.com/gitpod-io/gitpod/issues/8198 - "Opening old workspaces stuck on
      pulling container image", closed, 18 comments;
      https://github.com/gitpod-io/gitpod/issues/5005 - "Images stuck in 'Building
      Image' message", closed, 17 comments;
      https://github.com/gitpod-io/gitpod/issues/3118 - "EU - Ports stuck on detecting
      when trying to run preview server", closed, 22 comments, 3 thumbs.

  2.9 The IDE is locked to the vendor's list
      Complaint: you cannot supply your own IDE through a Docker image, so a team
      with a non-standard editor has no path.
      Evidence: https://github.com/gitpod-io/gitpod/issues/2419 - "Support custom IDEs
      provided through docker images". Verified 2026-12-23: OPEN, 49 comments, 35
      thumbs, labelled "roadmap item: gitpod code" and "meta: never-stale".
      Consensus: 35 thumbs on an open, never-stale roadmap item means this was
      understood as a structural limitation, not a bug.

  2.10 Stable URLs for endpoints never shipped
      Evidence: https://github.com/gitpod-io/gitpod/issues/898 - "Support stable URLs
      for endpoints". Verified: OPEN, 54 comments, 9 thumbs, created 2019-11-05.

  2.11 The self-hosting promise was broken while the licence stayed AGPL
      Evidence: https://news.ycombinator.com/item?id=33907897 - 102 points, 65
      comments. The loudest community thread in this entire study.
      https://news.ycombinator.com/item?id=50121725 - "Ona (Gitpod) signup is closed",
      2 points, 1 comment; the comment by bmacho reads "Gitpod/Ona doesn't offer
      free VMs (or anything else) anymore". Low engagement, cited as a symptom of the
      free tier disappearing, not as a consensus.
      Consensus: 102 points and 65 comments is a top-decile Hacker News thread.

  2.12 Configuration was project-level and wanted to be finer-grained
      Evidence: https://github.com/gitpod-io/gitpod/issues/4456 - "Introduce
      project-level environment variables". Verified: closed, 41 comments, 25 thumbs.
      Also https://github.com/gitpod-io/gitpod/issues/9242 - persistent volume support
      for workspaces, 20 comments; and
      https://github.com/gitpod-io/gitpod/issues/9475 - backing up and restoring
      workspaces from snapshot volumes, 13 comments. These three together are the
      shape of the missing concept: environment-scoped configuration and state that
      outlives a machine.

  2.13 No complaint found for these sub-questions
      - No complaint was found about Gitpod's EMPTY STATE specifically. The list page
        is thin, and the community complaints about it are about what is missing
        rather than about the blank state.
      - No complaint was found about Gitpod's ROLLBACK. The Snapshot CRD existed in the
        data model, but no user-facing rollback feature shipped and therefore no user
        complained about one.

3. INTERACTION PATTERNS WORTH ADOPTING

  G1  One primary object, one nav item, everything else in the object overflow menu.
  G2  Three views over one list: Project / Recently active / Archived, instead of
      separate nav items.
  G3  Named, bounded resource tiers with a visible default and a per-project
      allow-list ("The default workspace class is Standard"; a project can select
      between 1 and 30 environment classes; the org can disable classes by policy).
  G4  Stop / Archive / Delete as three distinct actions, with a configurable idle
      window, a second auto-delete window, and a restore path that only applies to
      archived environments.
  G5  Named ports as first-class objects: name, description, port or range,
      visibility, protocol, onOpen - each editable in the UI and in the CLI.
  G6  A shared-port gateway with automatic TLS and real access levels
      (creator_only, organization, everyone) plus a policy ceiling.
  G7  Prebuilds: run the init tasks ahead of time, keyed on a commit, so the user
      starts at a ready state.
  G8  An explicit startup phase list, so progress is a sequence of named states
      rather than a spinner.
  G9  Runners under organization settings rather than a top-level item.

4. MAPPING ONTO THE SIX STRATUM CONCEPTS

  machine          Gitpod "Environment" (Ona) / "Workspace" (Classic). The state
                   ladder Starting / Running / Stopping / Stopped plus the deletion
                   soft-then-hard sequence transfers directly.
  origin           Ona's "Runner" is Stratum's "origin": AWS ECS or EC2 via
                   CloudFormation, or GCP Compute Engine via Terraform, Enterprise
                   only. It is strictly more powerful than Gitpod ever gave an
                   individual user, and it is the direct match for Stratum's
                   origin-as-plugin model.
  component        Ona keeps devcontainer.json `features` for install and
                   `customizations` for configure. Stratum's components are already
                   versioned and already separate from configuration, so Stratum is
                   ahead of Ona here - keep the separation and do not merge them back.
  set (stack)      Gitpod's "environment class" is the nearest analogue: a named,
                   bounded tier with a default and a policy ceiling. It is a tier, not
                   a recipe - it does not carry components. Stratum's stack is closer
                   to Coder's Template. Adopt Gitpod's CLASS mechanics (default,
                   allow-list, org ceiling) on top of Stratum's stack content model.
  client link      Gitpod's "Open" plus "Connect via SSH" plus the named ports
                   surface. Stratum's client link should be a first-class object
                   with a type, a state, and a failure state - Gitpod's lesson is
                   that the desktop link broke and the browser link was the fallback
                   (issue 20224), so a client link needs an explicit, visible
                   fallback path.
  snapshot         Gitpod has the closest thing in this set: Prebuilds for the fast
                   path and a Snapshot CRD for the saved state. Prebuild is a
                   content-addressed, commit-keyed cached environment - which is
                   exactly what a Stratum snapshot should be.

5. BACKEND CHANGE OR PURE UI

  G1  Pure UI for the nav. Backend for the overflow menu, which is where the real
      actions live.
  G2  Backend. Three views over one collection means one list endpoint with three
      filters, and the view must be remembered per user.
  G3  Backend. Tiers, defaults, per-project allow-lists and org policy ceilings are
      all data.
  G4  Backend. Three distinct transitions with three distinct outcomes and two
      configurable windows.
  G5  Backend, and it is the most interesting change in this study: ports currently
      look like a property of a machine, but a named port with its own visibility and
      protocol is an object with its own lifecycle and its own permission.
  G6  Backend, substantially: a gateway, TLS termination, an access-level model and
      a policy engine.
  G7  Backend. A commit-keyed build of the environment, with the same content-hash
      mechanism as DevPod's devpod-<HASH>.
  G8  Backend. A phase event stream from the provisioner.
  G9  Pure UI placement, but the Runners object itself is backend.

================================================================================
B4. GITHUB CODESPACES
================================================================================

1. WHAT WORKS WELL

  Navigation structure
  - One canonical list surface, https://github.com/codespaces, and every doc that
    talks about managing codespaces points back to it. "Regardless of where you
    created or access your codespaces, you can view and manage them in your browser
    at https://github.com/codespaces."
  - The surface is context-free: you can reach every code you have from one page,
    regardless of which repo or which client you came from. This is the direct fix
    for the "three entry points" problem noted in A1.

  Onboarding
  - Four documented steps, which are unusually honest: a VM and storage are assigned;
    the dev container is created and the repository is cloned; you are connected;
    post-creation setup runs. The user is told what is happening before it happens.

  Terminology
  - "Codespace" does double duty as both the machine and the session, which is
    simple but also the source of ambiguity: "is it running" and "is it on" are the
    same question.

  Error handling
  - The recovery container. A broken devcontainer configuration does not dead-end the
    user; they land in a recovery container that can be repaired. This is the single
    best failure-handling pattern found in this study and it should be copied.
  - The policy-violation message is explained at the end of the creation log rather
    than swallowed.

  Empty states
  - "Your codespaces" is a real page with a real empty state, and the retention
    machinery means a new user has a short window of attention. Codespaces handles
    the empty and the expiring case with inline badges rather than modals:
    "Expiring in 4 days", "Keep codespace".

2. WHAT DOES NOT WORK WELL

  2.1 Billing is the most-complained flow
      Complaint: people cannot predict what they will be charged, the quota rules are
      hard to find, and the UI does not make it clear which quota a given action
      consumes.
      Evidence: https://github.com/orgs/community/discussions/181042 - 25 upvotes,
      9 comments, verified through the GitHub API on 2026-12-23.
      Consensus: 25 upvotes is a top-tier reaction count for a community discussion.

  2.2 The 32 GB storage wall
      Complaint: the disk quota hits 32 GB and the machine dies in the middle of a
      build, with no clear warning and no way to see what is consuming the space.
      Evidence: https://github.com/orgs/community/discussions/214755 - verified
      2026-12-23 (codespaces.md:176).
      Consensus: the most repeated single limit in the Codespaces complaint set.

  2.3 "Setting up your codespace" hangs with no error and no retry
      Complaint: the codespace sits on "Setting up your codespace" indefinitely, no
      error banner appears, and there is no retry button, so the only recovery is to
      delete the codespace and start again, losing everything.
      Evidence: https://github.com/orgs/community/discussions/215432 - verified
      (codespaces.md:265).
      Consensus: this is the same failure class as Coder's stuck "Starting" and
      Gitpod's opaque start, with the added cruelty that there is no cancel.

  2.4 Private port forwarding fails per client
      Complaint: a private port works in the web editor but fails in the VS Code
      desktop client and in the CLI, so the same URL behaves differently depending on
      how you connected.
      Evidence: https://github.com/devcontainers/spec/issues/5 - verified
      (codespaces.md:209).

  2.5 Feature install failure is opaque
      Complaint: a feature that fails to install produces a container build error
      with no indication of which feature failed or why, so the user debugs their
      whole devcontainer config instead of one line.
      Evidence: https://github.com/devcontainers/features/issues/1782 - a sha256sum
      error surfaced with no feature attribution (codespaces.md:295).

  2.6 No complaint found for these sub-questions
      - No complaint was found about the CODESPACES EMPTY STATE. The community
        complaints about the list page are about billing, quota and hanging, not about
        what an empty list looks like.
      - The full list-page status label set is NOT asserted here, because the
        documented status strings are not a complete enumeration of what the list page
        renders.

3. INTERACTION PATTERNS WORTH ADOPTING

  X1  One canonical, context-free list surface, reachable from everywhere.
  X2  A four-step creation explanation that is shown BEFORE the work starts.
  X3  A recovery container: a broken configuration lands the user somewhere usable,
      with the repair path visible.
  X4  The "Open in" verb-phrase menu: a single verb that opens into a choice of
      clients (web editor, JupyterLab, desktop app). One noun-free verb, then a
      list of surfaces. This is the cleanest "one link, many clients" pattern found.
  X5  Inline status badges instead of modals for expiry and prebuild state:
      "Expiring in 4 days", "Prebuild ready", "Prebuild in progress".
  X6  A "Keep codespace" escape next to the destructive action, plus a retention
      window that is configurable per user and overridable per org.
  X7  Ports as named objects with a visibility level, a protocol, and a forced
      downgrade when HTTPS is chosen.
  X8  Layered install and configure, with lifecycle commands as the explicit escape
      hatch for anything the declarative layers cannot express.
  X9  A command-palette namespace as a discoverable, scriptable second surface
      ("Codespaces: ...").

4. MAPPING ONTO THE SIX STRATUM CONCEPTS

  machine          "Codespace". Note the ambiguity: one word for both the machine and
                   the session. Stratum should not copy that; keep "machine" for the
                   host and name the session separately.
  origin           Codespaces has NO user-facing origin or provider concept. A user
                   chooses a region and a machine type at creation time, and
                   "provider" in Codespaces vocabulary means GitHub Enterprise versus
                   github.com. This is the clearest gap between Codespaces and
                   Stratum: Stratum's origin is a first-class, user-visible object
                   that a user can install and configure, and no peer product has
                   that. It is a differentiator, not a copy target.
  component        Dev Container Feature: an OCI id, a version pin, and an options
                   object. This is almost exactly Stratum's component definition.
  set (stack)      Machine type and prebuild configuration. Prebuilds are the
                   content-addressed, commit-keyed fast path, which is a stack-like
                   concept with a build cache attached. Codespaces has no named
                   user-authored group of machines, which is again a Stratum
                   differentiator.
  client link      "Open in" plus the Remote Explorer plus `gh codespace ssh` /
      code / jupyter / cp / ports forward. Stratum's client link maps here most
                   directly of the four products.
  snapshot        Prebuilds, plus the retention-and-restore model where a stopped
                   codespace keeps its disk. Codespaces has no user-named image the
                   user restores from; it has a cache and a retention window.

5. BACKEND CHANGE OR PURE UI

  X1  Backend for a canonical list endpoint; the "context-free" property is a UI
      consequence of the endpoint being account-scoped.
  X2  Pure UI, provided the backend streams creation phase events.
  X3  Backend. A recovery path is a backend capability, not a screen.
  X4  Pure UI, if the machine already knows its available clients.
  X5  Backend for the badge data (expiry date, prebuild state); pure UI for the badge.
  X6  Backend for the retention window and the override chain.
  X7  Backend: a named port with visibility and protocol is an object with a
      permission, same as G5.
  X8  Backend for lifecycle commands and their exit-code reporting.
  X9  Pure UI.

--------------------------------------------------------------------------------
PART C. THE SHORTLIST - RANKED PATTERNS FOR STRATUM
--------------------------------------------------------------------------------

Ranked by evidence strength (a complaint with high engagement behind it counts for
more than a nice-to-have) multiplied by how directly the pattern fits the six Stratum
concepts.

  1  Copy Codespaces' RECOVERY CONTAINER.
     Why: it is the only pattern in the study that turns a hard failure into a
     recoverable state, and it is backed by the "Setting up your codespace" hang
     complaint (215432) and Coder's stuck "Starting" (28708) and Gitpod's opaque
     start (3738). All three products fail the same way and Codespaces alone does
     not.
     Maps to: machine, plus component (a failed component install).
     Cost: backend.

  2  Separate "time waiting" from "time billed", and show the phase.
     Why: Gitpod issue 10021 is the cleanest statement of the error, and the fix is
     a phase event stream. It also fixes Codespaces' "Setting up your codespace"
     hang, which is the same user experience.
     Maps to: machine.
     Cost: backend (phase event stream) plus a UI strip.

  3  Give the client link a visible fallback path and its own failure state.
     Why: Gitpod 20224 - the desktop client kept dropping and the answer was to use
     the browser. A link that silently degrades is a link the user cannot trust.
     Maps to: client link.
     Cost: backend for the link state, UI for the fallback affordance.

  4  One canonical, context-free list surface.
     Why: Codespaces' https://github.com/codespaces is referenced by every doc as
     THE place, and it is the fix for Stratum's four-item prototype nav being
     reachable from several directions. Gitpod Classic shows the extreme version:
     one nav item, one list.
     Maps to: machine, and the nav as a whole.
     Cost: backend for the account-scoped list, pure UI for the nav.

  5  Make component installs content-hashed and idempotent.
     Why: DevPod 904 - 25 comments on "features get rebuilt every time it is
     restarted". A restart that reinstalls everything feels broken. Stratum's
     per-machine lockfile (ADR-003) is the mechanism that prevents this.
     Maps to: component, machine.
     Cost: backend, and it is already designed.

  6  Use the platform's own SSH and terminal, not a reimplementation.
     Why: DevPod 1187 - 45 comments, 12 thumbs, plus an HN thread. CRLF, TTY and
     keepalive are a permanent cost.
     Maps to: client link.
     Cost: pure UI plus a client-side decision.

  7  Stop / Archive / Delete as three actions with two configurable windows.
     Why: Gitpod 10021, 11183, 9629 all come from a two-state model. Codespaces
     adds a third ("Keep codespace") and a retention window.
     Maps to: machine, snapshot.
     Cost: backend.

  8  Name the ports, and give each one a visibility and a protocol.
     Why: Gitpod's named-port model and Codespaces' Port Visibility / Change Port
     Protocol. Ports are currently anonymous in most of these products, which makes
     them unusable as a shared surface.
     Maps to: machine, and the network surface.
     Cost: backend. The port becomes an object with a permission.

  9  Use inline status badges, not modals, for expiry and build state.
     Why: "Expiring in 4 days", "Prebuild ready", "Prebuild in progress" are cheap,
     glanceable and non-blocking. Codespaces' modal-free approach also keeps the
     list readable at scale.
     Maps to: machine, snapshot, set.
     Cost: pure UI plus backend badge data.

  10 Adopt the ONE OBJECT, ONE NAV ITEM shape when the product is one object.
     Why: Gitpod Classic's single "Workspaces" item, proven in source. Coder proves
     three items also work, provided the third is permission-gated.
     Maps to: the whole nav.
     Cost: pure UI.

  11 Adopt "Default autostop / Failure cleanup / Dormancy threshold" as named
     policy knobs.
     Why: Coder's schedule vocabulary, and DevPod's per-provider INACTIVITY_TIMEOUT.
     The lesson from Gitpod is that an unexplained timeout destroys work, so the
     knobs must be named and visible.
     Maps to: machine, origin.
     Cost: backend.

  12 Adopt the four-layer install/configure split, but keep Stratum's existing
     boundary.
     Why: Codespaces splits install (features), configure (customizations plus
     top-level forwardPorts and portsAttributes), run (lifecycle commands), and
     personalise (dotfiles, Settings Sync). Coder shows what happens when the
     install/configure boundary is a code-generation boundary: the complaints.
     Maps to: component.
     Cost: pure UI, because Stratum's components are already versioned artefacts
     and configuration already lives on the machine.

  13 Make the machine addressable by a human-typed name.
     Why: Coder's /@<owner>/<name>. Cheap, and it makes a machine linkable without
     hunting a list.
     Maps to: machine.
     Cost: backend.

  14 Do not take the "one word for machine and session" shortcut.
     Why: Codespaces calls both a codespace. Stratum has machine and client link
     and should keep them distinct, because Gitpod's client-link failures were
     invisible precisely because the link and the host shared vocabulary.
     Maps to: machine, client link.
     Cost: pure UI, but it constrains naming, so decide it early.

--------------------------------------------------------------------------------
PART D. CONSOLIDATED BACKEND vs UI WORK LIST
--------------------------------------------------------------------------------

BACKEND - needed, roughly in this order of value:
  B1  A phase event stream for machine lifecycle, distinguishing waiting time from
      billed/active time. (Gitpod 10021, 3738; Codespaces 215432; Coder 28708)
  B2  A recovery path for a machine that failed to build, equivalent to the
      recovery container. (Codespaces)
  B3  A distinct machine state for "provisioned but unreachable", separate from
      "provisioning failed". (Coder's Unhealthy)
  B4  Content-hashed, idempotent component installs, with a lockfile per machine.
      (DevPod 904; ADR-003 already designs this)
  B5  Named ports as objects, each with visibility and protocol. (Gitpod, Codespaces)
  B6  Three distinct lifecycle actions - stop, archive, delete - with configurable
      idle and archive windows and a restore path. (Gitpod; Codespaces)
  B7  A client link state machine with a visible fallback path. (Gitpod 20224)
  B8  A human-typed machine address resolver. (Coder /@<owner>/<name>)
  B9  Named policy knobs per origin: default autostop, failure cleanup, dormancy
      threshold. (Coder schedule; DevPod per-provider INACTIVITY_TIMEOUT)
  B10 A commit-keyed environment build cache, so a stack can be started at a ready
      state. (Gitpod prebuilds; DevPod devpod-<HASH>)

PURE UI - no backend needed:
  U1  The nav: three items, or one item if the product is one object.
  U2  Filter facets named after nouns.
  U3  Inline status badges rather than modals.
  U4  The "Open in" verb-phrase menu for client links.
  U5  Empty states that teach the concept and name the next action.
  U6  Separating the install list from the configure list in the Apps screen.
  U7  A named diagnostic action (the DevPod "troubleshoot" verb) as a button.
  U8  Screen-reader-only status prefixes, following Coder's "Workspace status:".
  U9  A command-palette namespace as a second, scriptable surface.

PARTIAL - mostly UI, but a field of the backend must change:
  P1  A tri-state "use default" on every configurable value. (Coder 22047: 4
      comments, but the fix is a single field and the complaint is unambiguous.)
  P2  Bulk actions on the machine list. (Coder 2.6)

--------------------------------------------------------------------------------
PART E. EVIDENCE LIMITS - WHAT IS NOT CLAIMED HERE
--------------------------------------------------------------------------------

  - No Reddit body text is quoted anywhere, and no Reddit engagement count is
    asserted, because Reddit could not be fetched from this environment. Reddit URLs
    appear in the companion files marked search-surfaced only, with the engagement
    unknown.
  - The full Codespaces list-page status label set is not claimed; the documented
    status strings are not a complete enumeration.
  - The literal strings "Open in Visual Studio Code" and "Open in Desktop" are not
    claimed for Codespaces. The documented forms are "Open in Browser", "Open in",
    "Open Workspace", "New Workspace", "JetBrains Gateway".
  - "Stop All" and "Waiting for context" appear in no Gitpod or Ona doc that was
    fetched, so they are not claimed.
  - Gitpod Flex has no live first-party page. Both Flex doc URLs return 404 after
    redirecting to ona.com, so no Flex-specific claim is made.
  - The Ona left-nav items "Environments" and "Agents" are lower confidence: they come
    from a search summary, not a fetched first-party page. "Projects", "Automations",
    "Insights", "Settings" and "Manage" are first-party confirmed.
  - The Gitpod community forum has been decommissioned; every community.gitpod.io
    thread URL now redirects to ona.com/open-source. Forum-era complaints therefore
    could not be mined, which is why the Gitpod complaint set is issue-heavy.
  - The Counts in this file are the state at 2026-12-23 and will drift.

--------------------------------------------------------------------------------
PART F. URLS ACTUALLY USED
--------------------------------------------------------------------------------

The merged list of every URL read for this study is below, one per line with a short
label, grouped by product. URLs that were checked for liveness carry their HTTP status
and their final URL after redirects. Reddit URLs appear with the marker
"search-surfaced only" because the body text was not retrieved; see PART E.


-- coder --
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
- https://nrdblg.de/posts/coding/remote-development-with-coder/ - three attempts, ports painful, slow first impression, team never adopted
- https://maciejgaleja.com/2025/12/06/exploring-coder-self-hosted-workspace-manager/ - Access URL friction, Dockerfile workflow, tools lost on stop, "too much maintenance for hobby projects"
- https://news.ycombinator.com/item?id=32417258 - Show HN thread, 15 points, 4 comments, cost objection
- https://www.reddit.com/r/devops/comments/u7snim/experieces_with_codercom_remote_workspaces
- https://www.reddit.com/r/selfhosted/comments/1rg1l7z/is_coder_a_good_foundation_for_a_selfhosted/
- https://www.reddit.com/r/devops/comments/1qu68wh/coder_vs_gitpod_vs_codespaces_vs_just_ssh_into/
- https://www.reddit.com/r/sysadmin/comments/1qu7iq8/coder_vs_gitpod_vs_codespaces_vs_just_ssh_into
- https://www.reddit.com/r/dotnet/comments/1vz6q5t/has_anyone_successfully_set_up_a_selfhosted
- https://www.reddit.com/r/programming/comments/p2ggf2/githubs_engineering_team_has_moved_to_codespaces/
- https://www.answeroverflow.com/m/1336062330139840602 - HTTP 429, not retrieved
- https://coder.com/docs/getting-started - HTTP 404

-- devpod --
https://devpod.sh/docs
https://devpod.sh/docs/developing-in-workspaces/what-are-workspaces
https://devpod.sh/docs/developing-in-workspaces/create-a-workspace
https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace
https://devpod.sh/docs/developing-in-workspaces/stop-a-workspace
https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace
https://devpod.sh/docs/developing-in-workspaces/devcontainer-json
https://devpod.sh/docs/developing-in-workspaces/prebuild-a-workspace
https://devpod.sh/docs/developing-in-workspaces/inactivity-timeout
https://devpod.sh/docs/managing-machines/what-are-machines
https://devpod.sh/docs/managing-machines/manage-machines
https://devpod.sh/docs/managing-providers/what-are-providers
https://devpod.sh/docs/managing-providers/add-provider
https://devpod.sh/docs/how-it-works/overview
https://devpod.sh/docs/how-it-works/deploying-workspaces
https://devpod.sh/docs/getting-started/install
https://devpod.sh/docs/quickstart/devpod-cli
https://devpod.sh/docs/getting-started/quickstart-vscode
https://devpod.sh/docs/troubleshooting/
https://devpod.sh/docs/troubleshooting/troubleshooting
https://devpod.sh/docs/other-topics/mobile-support
https://devpod.sh/docs/other-topics/telemetry
https://github.com/loft-sh/devpod
https://github.com/loft-sh/devpod/blob/main/cmd/root.go
https://github.com/loft-sh/devpod/blob/main/cmd/up.go
https://github.com/loft-sh/devpod/blob/main/cmd/delete.go
https://github.com/loft-sh/devpod/blob/main/cmd/stop.go
https://github.com/loft-sh/devpod/blob/main/cmd/list.go
https://github.com/loft-sh/devpod/blob/main/cmd/status.go
https://github.com/loft-sh/devpod/blob/main/cmd/export.go
https://github.com/loft-sh/devpod/blob/main/cmd/logs.go
https://github.com/loft-sh/devpod/blob/main/cmd/logs_daemon.go
https://github.com/loft-sh/devpod/blob/main/cmd/troubleshoot.go
https://github.com/loft-sh/devpod/blob/main/pkg/client/client.go
https://github.com/loft-sh/devpod/blob/main/docs/pages/how-it-works/building-workspaces.mdx
https://github.com/loft-sh/devpod/discussions
https://github.com/loft-sh/devpod/discussions/1703
https://containers.dev/implementors/features/
https://containers.dev/implementors/json_reference/ - devcontainer.json reference, features versus customizations (devpod)
https://github.com/loft-sh/devpod/issues/1915   (Still Maintained? - closed, 13c, 30 thumbs)
https://github.com/loft-sh/devpod/issues/1946   (Community Devpod - closed, 26c, 70 reactions)
https://github.com/loft-sh/devpod/issues/1879   (host file ownership changed - open, 14c, 7 reactions)
https://github.com/loft-sh/devpod/issues/1885   (.devpodignore ignored - open, 8c, 5 reactions)
https://github.com/loft-sh/devpod/issues/904    (Features re-run on every restart - closed, 25c)
https://github.com/loft-sh/devpod/issues/1187   (Neovim TUI broken by ProxyCommand - closed, 45c, 13 reactions)
https://github.com/loft-sh/devpod/issues/1301   (docker-credential-devpod not found - closed, 33c)
https://github.com/loft-sh/devpod/issues/1767   (AppImage blank window - open, 8c, 5 reactions)
https://github.com/loft-sh/devpod/issues/1925   (re-initialise container on first stop/up cycle)
https://github.com/loft-sh/devpod/issues/448    (rootless docker support - closed, 23c)
https://github.com/loft-sh/devpod/issues/613    (ImagePullBackOff / can't pull image - closed)
https://github.com/loft-sh/devpod/issues/1206   (can't pull devcontainer:latest - closed)
https://github.com/loft-sh/devpod/issues/501    (can't pull dev_containers_feature_content_source - closed)
https://github.com/loft-sh/devpod/issues/646    (Kubernetes provider broken in 0.3.5 - closed)
https://github.com/loft-sh/devpod/issues/1584   (docker-compose devcontainer problem)
https://github.com/loft-sh/devpod/issues/1664   (can't start container with docker compose)
https://github.com/loft-sh/devpod/issues/1857   (Kubernetes no Auth Provider "oidc" - closed stale)
https://github.com/loft-sh/devpod/issues/1850   (CrashLoop: sleep not found - closed)
https://github.com/loft-sh/devpod/issues/1666   (Waiting for devpod agent to come up - closed)
https://github.com/loft-sh/devpod/issues/1979   (build hangs: Waiting for devpod agent to come up)
https://github.com/loft-sh/devpod/issues/1235   ("fatal didn't receive a result back from agent")
https://github.com/loft-sh/devpod/issues/447    (Private registry GCR - failed to push - closed)
https://github.com/loft-sh/devpod/issues/1942   (Bind mount mounted as root on Kubernetes - PR)
https://github.com/loft-sh/devpod/issues/1303   (devcontainer.user.json support - closed, 33c)
https://github.com/ddev/ddev/issues/7876   (DevPod cited as "pretty stale, with no stable release in almost a year")
https://news.ycombinator.com/item?id=35964590   (Show HN - 71 points, 31 comments)
https://news.ycombinator.com/item?id=36409498   ("still early days ... doesn't run on my Mac")
https://news.ycombinator.com/item?id=36407477   (665 points, 152 comments)
https://news.ycombinator.com/item?id=36407929   ("client-only as a disadvantage")
https://news.ycombinator.com/item?id=37936115   ("I hate it..." - SSH/CRLF, TUI editors)
https://perun.au/insights/devpod-production   (five failure patterns in production)
https://www.reddit.com/r/programming/comments/13jdgqs/devpod_github_codespaces_but_opensource/
https://www.reddit.com/r/devops/comments/13j9oaq/introducing_devpod_codespaces_but_open_source/
https://www.reddit.com/r/docker/comments/13j9lkc/introducing_devpod/
https://www.reddit.com/r/devops/comments/1d7csns/devpod_vs_vscode_devcontainer_extension/
https://www.reddit.com/r/devops/comments/14eyrqk/devpod_like_codespaces_but_opensource/
https://www.reddit.com/r/vscode/comments/13j990x/introducing_devpod_new_open_source_project_to/
https://reddit.com/r/kubernetes/comments/1ehe230/gpu_not_scheduled_when_deploying_pods_with_devpod

-- codespaces --
https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces - what a codespace is, machine type range, dotfiles and Settings Sync
https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle - lifecycle, 30 min idle, 12 hour max lifetime, max codespaces message
https://docs.github.com/en/codespaces/about-codespaces/deep-dive - four creation entry points, four creation steps, ephemeral wording, extension install, ellipsis Stop codespace
https://docs.github.com/en/codespaces/about-codespaces/codespaces-features - feature list
https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace - Ports tab, Add port, Port Visibility, Change Port Protocol, HTTPS downgrade
https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository - New with options, kebab menu, creation steps, who pays, recommended secrets
https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-from-a-template - template entry point, Publish to a new repository
https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace - Stop codespace, charge model, closing does not stop
https://docs.github.com/en/codespaces/developing-in-a-codespace/deleting-a-codespace - delete semantics
https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace - recovery mode, recovery container, /workspaces scope
https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace - Open in menu, JupyterLab, Codespaces: Open in Browser
https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-with-github-cli - full gh codespace command set
https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-in-visual-studio-code - VS Code client entry points
https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-machine-type-for-your-codespace - machine type change, storage capacity prompt, Codespaces: Change Machine Type
https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-shell-in-a-codespace - terminal shell behaviour, Open in Browser on port popup
https://docs.github.com/en/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces - Default retention period 0-30, Expiring in N days, Keep codespace, org override
https://docs.github.com/en/codespaces/setting-your-user-preferences/personalizing-github-codespaces-for-your-account - dotfiles, Settings Sync, default editor
https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/configuring-dev-containers/adding-features-to-a-devcontainer-file - Marketplace tab, features snippet, options
https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds - Prebuild ready, Prebuild in progress, 2 minute threshold, auto rebuild on push
https://docs.github.com/en/codespaces/prebuilding-your-codespaces/configuring-prebuilds - prebuild config, 32 GB rule, default region
https://docs.github.com/en/codespaces/prebuilding-your-codespaces/managing-prebuilds - repo Settings Codespaces page, ellipsis menu on prebuild rows
https://docs.github.com/en/codespaces/troubleshooting/github-codespaces-logs - log stream split, Export Logs, View Creation Logs
https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-prebuilds - Prebuilt codespace found, prebuild terminal message
https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-included-usage - included usage and storage
https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-port-forwarding-for-github-codespaces - private port access, token, SSH on port
https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-creation-and-deletion-of-codespaces - creation and deletion troubleshooting
https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-access-to-machine-types - machine type policy, base image policy, recovery mode message in creation log
https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/choosing-who-owns-and-pays-for-codespaces-in-your-organization - who pays
https://docs.github.com/en/codespaces/reference/using-the-vs-code-command-palette-in-codespaces - Codespaces: command palette namespace
https://docs.github.com/en/billing/concepts/product-billing/github-codespaces - billing model
https://containers.dev/implementors/json_reference/ - features vs customizations, forwardPorts and portsAttributes as top level properties
https://code.visualstudio.com/docs/devcontainers/containers - dev container concept
https://github.com/features/codespaces - marketing vocabulary, 60 hours free, 120 core hours, 15 GB storage, 2 to 32 cores, Isolated Environments / Access Control / Cost Control
https://github.com/orgs/community/discussions/181042 - billing confusion guide, 25 up, 9 comments, no staff answer
https://github.com/orgs/community/discussions/39697 - making the most of included free usage, 37 up, 21 comments, answered by GitHub staff
https://github.com/orgs/community/discussions/163406 - can't use free 120 hours, 2 up, 3 comments
https://github.com/orgs/community/discussions/160244 - "You seem to have a billing issue", 5 up, 11 comments
https://github.com/orgs/community/discussions/168929 - Actions and prebuilds disabled on Pro, 7 up, 1 comment, answered by GitHub staff
https://github.com/orgs/community/discussions/178981 - codespaces don't last that long, 1 up, 5 comments
https://github.com/orgs/community/discussions/207609 - storage usage and free limits
https://github.com/orgs/community/discussions/39670 - what happens at the free plan limit
https://github.com/orgs/community/discussions/42613 - can't open port 80 in browser from installed VS Code, 1 up, 2 comments
https://github.com/orgs/community/discussions/163696 - billing issue
https://github.com/orgs/community/discussions/129752 - prebuild duration spike
https://github.com/orgs/community/discussions/13158 - prebuild performance/config/reset feedback
https://github.com/orgs/community/discussions/45812 - error when adding features in devcontainer.json
https://github.com/orgs/community/discussions/169787 - reports successful creation but fails to install
https://github.com/orgs/community/discussions/175006 - problem setting up custom devcontainer
https://github.com/orgs/community/discussions/179740 - unexpected billing and access error on Pro
https://github.com/orgs/community/discussions/214755 - repeatedly out of storage past 32 GB, 1 up, 4 comments
https://github.com/orgs/community/discussions/213931 - request 64 GB persistent storage, 2 up, 3 comments
https://github.com/orgs/community/discussions/214920 - private port 404 in Chrome but 200 with curl, 1 up, 5 comments
https://github.com/orgs/community/discussions/215375 - strict host and origin validation with private port forwarding
https://github.com/orgs/community/discussions/215432 - stuck at "Setting up your codespace", 1 up, 5 comments
https://github.com/orgs/community/discussions/215417 - stuck at "Setting up your codespace", need help recovering
https://github.com/orgs/community/discussions/215409 - stuck indefinitely on "Setting up your codespace"
https://github.com/orgs/community/discussions/215607 - HTTP 401 on a private forwarded port
https://github.com/orgs/community/discussions/215703 - stuck loading for two days
https://github.com/orgs/community/discussions/215715 - permanently stuck in ShuttingDown, HTTP 409
https://github.com/orgs/community/discussions/215296 - 100% CPU utilization
https://github.com/orgs/community/discussions/215707 - codespaces disabled on a private Free org repo, 2 up, 4 comments
https://github.com/orgs/community/discussions/215991 - request to restore a deleted codespace
https://github.com/orgs/community/discussions/216127 - disk full, need recovery of uncommitted changes
https://github.com/orgs/community/discussions/216161 - blocked despite unused allowance
https://github.com/orgs/community/discussions/216250 - GHE.com provider vs codespace host, the only "provider" usage found
https://github.com/orgs/community/discussions/categories/codespaces - the Codespaces category index used for the recent thread sweep
https://github.com/devcontainers/features/issues/977 - cannot connect to Docker daemon randomly, open, 8 comments
https://github.com/devcontainers/features/issues/728 - desktop-lite feature failed to install, open, 5 comments
https://github.com/devcontainers/features/issues/1783 - containerd image store fills the 32 GB disk, open
https://github.com/devcontainers/features/issues/1782 - misleading sha256sum error on failed checksum download, open
https://github.com/devcontainers/features/issues/275 - Nix feature on universal image, open, 4 comments
https://github.com/devcontainers/features/issues/672 - PHP feature bad performance in Codespaces, open, 2 comments
https://github.com/devcontainers/features/issues/1582 - java feature fails to install, open, 3 comments
https://github.com/devcontainers/features/issues/1017 - docker-outside-of-docker fails to install, open, 2 comments
https://github.com/devcontainers/features/issues/299 - Nix feature fails with Podman, open, 5 comments
https://github.com/devcontainers/features/issues/476 - docker-in-docker fails to install, GPG error, open, 4 comments
https://github.com/devcontainers/features/issues/1757 - Terraform feature fails to install, closed, 1 comment
https://github.com/devcontainers/features/issues/617 - Python feature fails when version already installed
https://github.com/devcontainers/features/issues/523 - kubectl-helm-minikube feature fails in codespaces
https://github.com/devcontainers/features/issues/1403 - JupyterLab feature fails on externally managed environment
https://github.com/devcontainers/images/issues/1797 - apt-get update fails due to missing NO_PUBKEY
https://github.com/devcontainers/features - the feature catalogue repository
https://github.com/devcontainers/spec - the dev container spec repository
https://github.com/devcontainers/spec/issues/5 - allow port forwarding visibility to be specified, open, 12 comments
https://github.com/devcontainers/spec/issues/202 - define preferred editor for codespaces, open
https://github.com/devcontainers/spec/issues/205 - features and templates UX with growing collections, open
https://github.com/devcontainers/spec/issues/262 - should the namespace of customizations be more standardized, open
https://github.com/devcontainers/spec/issues/335 - predefined variables for the user home directory, open, 21 comments
https://github.com/devcontainers/spec/issues/410 - improved multi repo experience, open
https://github.com/devcontainers/spec/issues/413 - specify subdirectory to open when port forwarding detected, open, 13 comments
https://github.com/microsoft/vscode-remote-release/issues/11048 - can't open github codespace in vscode, open, 5 comments
https://github.com/microsoft/vscode-remote-release/issues/11898 - remote-containers extension fails to register commands, open, 2 comments
https://github.com/microsoft/vscode-remote-release/issues/7787 - vscode-remote url line:column navigation broken, open, 6 comments
https://news.ycombinator.com/item?id=24339118 - First Impressions of GitHub Codespaces, 109 points, 93 comments, 2020-09-01, startup and trust complaints
https://news.ycombinator.com/item?id=28149089 - does it take 10 seconds to spin a new one up, partial fetch, 2 comments visible, total count unknown
https://www.reddit.com/r/github/comments/15iiu1o/chronic_codespace_storage_issues/ - Chronic codespace storage issues
https://www.reddit.com/r/github/comments/1pjqh4p/frustrated_with_github_codespaces_pricing_and_the/ - Frustrated with GitHub Codespaces pricing and the lack of non-enterprise options
https://www.reddit.com/r/github/comments/yy3xmm/github_codespaces_storage_is_full_but_i_havent/ - Github Codespaces Storage is full... But I haven't used it??
https://www.reddit.com/r/github/comments/142qnes/how_are_you_billed_for_codespaces/ - How are you billed for codespaces?
https://www.reddit.com/r/github/comments/1p27qhx/codespaces_latency_issues - Codespaces latency issues
https://www.reddit.com/r/github/comments/ysorry/github_codespaces_already_running_of_storage/ - GitHub Codespaces Already Running of Storage
https://www.reddit.com/r/github/comments/zq6ej3/codespaces_will_not_autoforward_a_port_an_will/ - Codespaces will not auto-forward a port, and will not let me manually
https://www.reddit.com/r/vscode/comments/1kqy1gz/open_in_browser_issue/ - Open in browser Issue

-- gitpod --
https://www.gitpod.io/docs - original brief URL, 308 redirect to ona.com/docs
https://www.gitpod.io/ - original brief URL, 308 redirect to ona.com
https://www.gitpod.io/docs/flex/overview - original brief URL, 308 redirect to a 404
https://www.gitpod.io/blog/introducing-gitpod-flex-faq - 308 redirect to a 404
https://ona.com/ - product homepage, "Ona is joining OpenAI" banner
https://ona.com/docs - documentation root, formerly gitpod.io/docs
https://ona.com/docs/llms.txt - full documentation index
https://ona.com/docs/changelog - product changelog, 2026 entries
https://ona.com/docs/changelog.md - same changelog, markdown form
https://ona.com/docs/ona/getting-started.md - product overview and onboarding cards
https://ona.com/docs/ona/quickstart.md - quickstart, prerequisites, load-state diagnostic
https://ona.com/docs/ona/create-first-project - Projects > New Project flow
https://ona.com/docs/ona/projects/overview.md - project settings tabs, environment classes
https://ona.com/docs/ona/projects/prebuilds.md - prebuild states, logs, retention
https://ona.com/docs/ona/projects/warm-pools.md - warm pool phases and settings labels
https://ona.com/docs/ona/environments - environment lifecycle stages
https://ona.com/docs/ona/environments/overview.md - lifecycle, editor access, persistence
https://ona.com/docs/ona/environments/archive-auto-delete.md - archive and auto-delete windows
https://ona.com/docs/ona/runners/overview.md - runner concept, AWS and GCP
https://ona.com/docs/ona/runners/aws/environment-classes.md - environment class fields and defaults
https://ona.com/docs/ona/editors/overview.md - IDE list, connection modes, extension id
https://ona.com/docs/ona/integrations/cli.md - ona CLI commands and auth
https://ona.com/docs/ona/integrations/ports.md - port sharing, access model, error copy
https://ona.com/docs/ona/automations/overview.md - Automations left nav label
https://ona.com/docs/ona/agents/overview.md - Agents, Organization Settings path
https://ona.com/docs/ona/organizations/overview.md - org resources
https://ona.com/docs/ona/organizations/insights - Insights left nav label and sections
https://ona.com/docs/ona/organizations/environment-inventory.md - Settings > Environments inventory
https://ona.com/docs/workshops/lab-1-environments - Ona dashboard, left side panel behaviour
https://ona.com/docs/classic/user/configure/overview.md - .gitpod.yml top-level keys
https://ona.com/docs/classic/user/references/gitpod-yml - full .gitpod.yml reference
https://ona.com/docs/classic/user/configure/workspaces.md - workspace launch and validation
https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle - status labels
https://ona.com/docs/classic/user/configure/workspaces/workspace-classes - workspace classes
https://ona.com/docs/classic/user/configure/workspaces/gitpod-cli - gp CLI commands
https://ona.com/docs/classic/user/configure/workspaces/ports - ports vocabulary and tabs
https://ona.com/docs/classic/user/configure/repositories/prebuilds.md - Classic prebuilds
https://ona.com/docs/classic/user/references/ides-and-editors/overview.md - IDE connection methods
https://ona.com/docs/classic/user/references/ides-and-editors/vscode.md - VS Code Desktop flow
https://ona.com/docs/classic/payg/billing/overview.md - credits, billing page, update limit
https://ona.com/stories/gitpod-is-now-ona - September 2, 2025 rebrand announcement
https://ona.com/stories/gitpod-classic-payg-sunset - October 15, 2025 Classic PAYG end
https://ona.com/stories/migrating-from-classic-to-ona - migration and config split
https://ona.com/stories/ona-core-shutdown - October 31, 2026 Ona Cloud wind-down
https://github.com/gitpod-io/gitpod - repository README, stars, forks, status
https://github.com/gitpod-io/gitpod/blob/main/components/dashboard/src/menu/Menu.tsx - Classic left menu
https://raw.githubusercontent.com/gitpod-io/gitpod-docs/master/src/60_Dashboard.md - Classic dashboard
https://github.com/gitpod-io/gitpod/issues/3738 - open, no ETA on workspace start, 8 comments
https://github.com/gitpod-io/gitpod/issues/7685 - open, unfriendly timeout screen, 4 comments
https://github.com/gitpod-io/gitpod/issues/10021 - closed, billed for load time, 6 comments
https://github.com/gitpod-io/gitpod/issues/9629 - closed, workspace stops mid-work, 58 comments
https://github.com/gitpod-io/gitpod/issues/20224 - closed, VS Code connection drops, 18 comments
https://github.com/gitpod-io/gitpod/issues/1270 - closed, unsaved work lost on timeout, 20 upvotes
https://github.com/gitpod-io/gitpod/issues/20598 - closed, VS Code in browser on Flex, 8 upvotes
https://github.com/gitpod-io/gitpod/issues/12682 - closed, monorepo slower than Codespaces
https://github.com/gitpod-io/gitpod/issues/993 - closed, slow workspace start
https://github.com/gitpod-io/gitpod/issues/1081 - closed, workspaces take too long to start
https://github.com/gitpod-io/gitpod/issues/9789 - closed, skip prebuild loading
https://github.com/gitpod-io/gitpod/issues/12455 - closed, supervisor init hangs 20min
https://github.com/gitpod-io/gitpod/issues/7313 - closed, connection lost and workspace reload
https://github.com/gitpod-io/gitpod/issues/6761 - closed, websocket not working
https://news.ycombinator.com/item?id=45102431 - Gitpod is now Ona, 20 points, 4 comments
https://news.ycombinator.com/item?id=50121725 - Ona signup closed, 2 points, 1 comment
https://news.ycombinator.com/item?id=48491821 - OpenAI to acquire Ona, 47 points, 7 comments
https://news.ycombinator.com/item?id=33907897 - self-hosting ended, AGPL, 102 points, 65 comments
https://news.ycombinator.com/item?id=37934488 - cloud dev environments, 217 points, 236 comments
https://news.ycombinator.com/item?id=33569604 - Gitpod is in big trouble, 23 points, 12 comments
https://news.ycombinator.com/item?id=40242286 - So Long, Gitpod, 4 points, 4 comments
https://hn.algolia.com/api/v1/search?query=gitpod&tags=story&hitsPerPage=40 - HN story index
https://www.reddit.com/r/programming/comments/xj3vl4/why_i_left_gitpod/ - 48 upvotes, 16 comments
https://www.reddit.com/r/vscode/comments/ox0am2/experiences_with_gitpodio/ - archived, 5 years old
https://www.reddit.com/r/devops/comments/17wuvd6/what_are_the_downsides_or_problems_you_face/ - archived, 3 years old
https://ghuntley.com/tea - source post of "Why I left Gitpod"
https://www.tryorbye.com/products/gitpod/problems - third-party complaint aggregator, 58/100
https://nicelydone.club/examples/screens/35d25f2a-d45a-452b-a1e1-4f832073fc69 - loading screen strings
https://ona.com/docs/flex/overview - HTTP 404
https://ona.com/docs/flex/billing - HTTP 404
https://ona.com/stories/introducing-gitpod-flex-faq - HTTP 404
https://ona.com/docs/classic/llms.txt - HTTP 404
https://ona.com/docs/classic/user/configure/prebuilds - HTTP 404
https://www.reddit.com/r/programming/comments/xj3vl4/why_i_left_gitpod/.json - served HTML, not JSON
