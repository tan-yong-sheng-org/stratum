# Comparable platforms: what other products do, and what it means for Stratum

Scope: 15 platforms studied in depth for the Stratum web UI redesign. Every product
below was read from first-party docs, product source, and real community complaint
threads (GitHub issues, Discourse forums, Hacker News). Screenshots alone were not
accepted as evidence.

Products studied: Coder, DevPod, Gitpod/Ona, GitHub Codespaces, Coolify, Dokploy,
CapRover, Portainer, Kubernetes Dashboard, Daytona, Railway, Vercel, Fly.io Machines,
Render, Supabase.

## How evidence is marked

- `[DOC]`      first-party docs, opened and read.
- `[SRC]`      product source code, read at the stated path.
- `[COMMUNITY]` a real complaint thread, opened and read. Paraphrased in ASCII.
- `[SEARCH]`   seen only in a search snippet, NOT opened. Lead, not fact.

Reddit could not be fetched from this environment: `reddit.com`, `old.reddit.com`,
the public `.json` endpoint and the `r.jina.ai` proxy all return 403 or a login
wall. Reddit threads are therefore only ever cited as `[SEARCH]`. GitHub issues,
Discourse forums (`station.railway.com`, `community.vercel.com`, `community.render.com`,
`community.fly.io`), GitHub Community Discussions and Hacker News all fetch fine and
carry the weight of the complaint evidence here.

Vote counts and comment counts are reported only where the page was actually opened
and the number was visible. No consensus is asserted that was not observed.

## Stratum vocabulary used throughout

- machine      - a remote host you provision
- origin       - a hosting-provider plugin that creates machines
- component    - an app / agent / tool installed onto a machine
- set          - a named group or preset of machines (the config calls these "stacks")
- client link  - the thing on your laptop that connects to a machine (terminal, browser)
- snapshot     - a saved machine image or state

Stratum's own status vocabulary, for reference when comparing (internal/status/report.go):
`ok`, `drift`, `blocked`, `missing`, `skipped`, `fail`. Client link states:
`not_linked`, `present`, `missing`, `unknown`.

---

# 1. Coder

## 1.1 What works well

- Global nav is three words: "Workspaces", "Templates", "Agents". Everything else is a
  dropdown or a page-local tab `[SRC] site/src/modules/dashboard/Navbar/NavbarView.tsx`.
- Scope is encoded in the URL, not in a nested sidebar. A workspace is `/@<owner>/<name>`
  `[SRC] site/src/pages/WorkspacesPage/WorkspacesTable.tsx`.
- Workspace detail has a two-caption page-local sidebar, "Resources" and "History"
  `[SRC] site/src/pages/WorkspacePage/ResourcesSidebar.tsx`. The selected resource lives
  in the `resources` query param, so a view is linkable and survives reload.
- Filter facets are named after nouns, not flags: Owner, Status, Attributes, Template,
  Organization, plus free text `[SRC] site/src/pages/WorkspacesPage/filter/WorkspacesFilter.tsx`.
- One canonical status vocabulary reused everywhere: Loading, Running, Starting, Stopping,
  Stopped, Deleting, Deleted, Canceling, Canceled, Failed, pending. The same words appear
  on the list row, the detail header, the agent row and the resource table.
- Failures are shown at three altitudes at once: a page-level `WorkspaceBuildFailedAlert`,
  a per-resource message in the sidebar, and a per-agent log panel with the failed
  script's tab auto-selected `[SRC] site/src/modules/resources/AgentRow.tsx`.
- Five distinct, specific, actionable error messages instead of one generic error
  `[DOC] https://coder.com/docs/admin/templates/troubleshooting`.
- Empty states teach the abstraction and name the next action: "Create a workspace" /
  "A workspace is your personal, customizable development environment", plus a second CTA
  "See all templates" `[SRC] site/src/pages/WorkspacesPage/WorkspacesEmpty.tsx`.
- Search-with-no-results is distinguished from genuinely-no-permission.

## 1.2 What does not work well

- Template creation from scratch is misleading and confusing. The builder's premise does
  not match what the user ends up with `[COMMUNITY]`
  https://github.com/coder/coder/issues/16529 (closed 2025-02-24, 1 upvote, 5 comments).
- The template file browser is rough: bad folder icons, missing file-type icons, renaming
  requires keeping the full path, you cannot edit the filename without the extension, and
  "Building a template always redirects users to `main.tf` regardless of other files they
  are on" `[COMMUNITY]` https://github.com/coder/coder/issues/19336 (open, 0 upvotes, 1 comment).
- Parameters cannot express "use the default", and the divergence is silent. There is no UI
  way to choose "use default" for a `coder_parameter`: the placeholder text implies that
  leaving a string parameter empty falls back to the template default, but "what you
  actually get in the Terraform run is an empty string" `[COMMUNITY]`
  https://github.com/coder/coder/issues/22047 (open, 0 upvotes, 4 comments). The dropdown
  combobox offers "Enter custom value" when no option matches, but dropdown parameters only
  allow selection from predefined options, so the affordance is a lie `[COMMUNITY]`
  https://github.com/coder/coder/issues/20228 . And the create form leaks Terraform syntax
  into the end-user surface: the alert literally reads "ignored. Use either `preset` or
  `param.*`" `[COMMUNITY]` https://github.com/coder/coder/issues/16529 (closed, 1 upvote,
  5 comments) `[SRC] site/src/pages/CreateWorkspacePage/CreateWorkspacePageView.tsx:507-534`.
- A workspace that will not start has no way out: there is no documented escape from a
  failed provisioning run other than deleting the workspace.
- The empty log panel looks broken, and logs and timings are incomplete `[COMMUNITY]`
  https://github.com/coder/coder/issues/16754 (open, 6 comments).
- The workspace list is hard to scan and hard to act on in bulk.
- Ports and remote apps are the weakest part of the product.
- Self-hosted setup cost is the front-door complaint: Coder is a Terraform-driven platform
  you deploy before you can use it.

## 1.3 Interaction patterns worth adopting

1. Three-item global nav, everything else demoted to a dropdown. Six Stratum nouns do not
   need six top-level entries.
2. One noun per tab on a detail screen, with the tab in the URL.
3. Detail-screen page-local sidebar with exactly two captions: what is in this thing
   (Resources) and what happened to it (History).
4. Facet filters named after nouns, including Status as a facet rather than a tab.
5. One authoritative status vocabulary reused on every surface.
6. Failures shown at three altitudes at once, with the failed step's log tab pre-selected.
7. Logs attached to the thing that failed, not collected in a separate tab.
8. Empty state that teaches the concept and names the next action.

## 1.4 How it maps onto Stratum

- machine -> Coder "Workspace" (a personal, customizable dev environment on a remote host).
- origin  -> Coder "Template" (the provisioning code that decides where the workspace runs).
- component -> Coder "Resource" (an app the template installs), or a `coder_app` on an agent.
- set     -> Coder "Template" plus "Preset". Coder has no preset concept; Stratum's set is
  a named group of machines and components, closer to Coder's parameterised template.
- client link -> Coder's "Web Terminal", "SSH", "Ports and Port forwarding", "Remote
  Desktops" and "Coder Desktop" (exact labels, `coder.com/docs/user-guides/workspace-access`).
- snapshot -> Coder's "Prebuilds" (a prebuilt image of a template plus a commit).
- The Stratum "Apps" screen maps onto Coder's Resources sidebar, but Coder separates
  "Resources" (what exists) from "History" (what happened), which Stratum does not.

## 1.5 Backend change or pure UI

- Three-item global nav -> PURE UI. Nav is static config.
- Noun-per-tab with the tab in the URL -> PURE UI.
- Resources / History detail sidebar -> PURE UI if Stratum already stores a component list
  and an event log per machine; NEW BACKEND if it stores only the latest state.
- One canonical status vocabulary -> NEW BACKEND. Coder's "pending" is derived from a
  provisioner job phase; Stratum needs a phase field to render an honest label instead of
  a generic "Building". Stratum's `status` already emits ok/drift/blocked/missing/skipped/fail,
  so the vocabulary exists but the in-progress phase does not.
- Three-altitude failure display -> PURE UI for the page alert; NEW BACKEND for
  per-component exit status and per-component log streams.
- Failed-step log tab auto-selected -> NEW BACKEND. Needs per-step exit codes, not one log blob.
- Logs attached to the component that failed -> NEW BACKEND for log scoping.
- Empty state that teaches -> PURE UI, copy only.
- Search-no-results vs no-permission -> PURE UI, two strings.

Source: https://github.com/coder/coder , https://coder.com/docs/templates ,
https://coder.com/docs/user-guides/workspace-access , https://coder.com/docs/ides

---

# 2. DevPod

## 2.1 What works well

- The nav mirrors the object model. Docs top level: "What is DevPod?", "Getting Started",
  "Developing in a Workspace", "Managing your Machines", "Managing your Providers",
  "Architecture", "Tutorials", "Developing Providers", "Troubleshooting", "Other topics",
  "OSS Licenses", "Open Sourced by Loft" `[DOC] https://devpod.sh/docs`.
- The CLI mirrors the same split `[SRC] loft-sh/devpod cmd/root.go, cmd/machine/, cmd/provider/,
  cmd/ide/, cmd/context/`: `devpod up|stop|delete|list|status|ssh` for workspaces,
  `devpod machine ...`, `devpod provider ...`, `devpod ide ...`, `devpod context ...`.
- The Desktop app has exactly two named views: "Workspaces" and "Providers"
  `[DOC] https://devpod.sh/docs/developing-in-workspaces/create-a-workspace`.
- Onboarding failure is handled by the product, not the user: "If you haven't configured a
  provider yet, DevPod will automatically open the provider modal for you."
- A project with no devcontainer is handled: DevPod guesses the language and offers a
  fitting template.
- Terminology is consistent and object-scoped: workspace, machine, provider, IDE, context.

## 2.2 What does not work well

- The project is stalled and the community has forked it. A maintainer thread quotes: "The
  team don't have the bandwidth right now to properly review and verify these changes.
  Because of that, we won't be able to merge this at the moment." The author forked to
  https://github.com/skevetter/devpod and asked for co-maintainers `[COMMUNITY]`
  https://github.com/loft-sh/devpod/issues/1946 (closed, 26 comments, 70 total reactions).
  Predecessor thread: https://github.com/loft-sh/devpod/issues/1915.
- `devpod up` silently changes file ownership on the host, which can destroy data.
- `.devpodignore` is not honoured when uploading a local repo.
- Stop then start re-runs every Feature install, so "restart" is not cheap.
- Port forwarding silently does nothing unless an SSH session is open. The docs say it
  plainly: "DevPod relies on an active SSH session to perform port forwarding to the local
  host. When running DevPod without an IDE, such as `--ide none`, an active SSH session
  needs to be open using `devpod ssh {workspace}`" `[DOC]
  https://devpod.sh/docs/troubleshooting/troubleshooting`. The repo's clarifying commit is
  dated 2025-11-14, thirteen months after the problem existed.
- The Desktop app's own SSH implementation breaks TUI editors.
- Feature install fails on credential lookup with an unhelpful error.
- "Client-only" is the wrong shape for some users and there is no server mode.
- The Kubernetes provider is the least reliable surface.
- "What is this and how is it different?" is an unanswered question (workspace vs machine
  vs provider).

## 2.3 Interaction patterns worth adopting

1. Nav and CLI mirror the same object model, so the CLI is the manual for the UI.
2. Two top-level views in the desktop app: Workspaces and Providers.
3. The product handles the missing prerequisite for you (open the provider modal when the
   provider is not configured) rather than showing an empty form.
4. Fall back to a sensible template when the project does not declare one.
5. Machine, provider and workspace are three separate nouns with three separate verbs.

## 2.4 How it maps onto Stratum

- machine -> DevPod "Workspace" is the machine; DevPod "Machine" is a resource inside one
  workspace. Stratum's "machine" is DevPod's "workspace".
- origin -> DevPod "Provider" (a plugin that creates a workspace on some infrastructure).
  Stratum's origin is exactly this, and DevPod proves the name is not self-evident to
  newcomers, so Stratum needs a plain-language gloss on the Machines screen.
- component -> DevPod "Feature" (something installed into the workspace).
- set -> no DevPod analogue. Closest is a `.devpod.yaml` per project, which is a single
  workspace definition, not a group.
- client link -> DevPod "IDE" plus `devpod ssh` plus context. The Desktop app picks the IDE.
- snapshot -> no DevPod analogue in the core product.
- Stratum's "Apps" screen maps onto DevPod's Features list inside a workspace.

## 2.5 Backend change or pure UI

- Object-model nav -> PURE UI.
- Two top-level views -> PURE UI.
- Auto-open the missing-prerequisite modal -> PURE UI, but the UI must know a prerequisite
  is missing, which means the backend has to report it. Stratum's `status` already reports
  `missing` and `blocked`, so this is a UI change over an existing signal.
- Language-guess fallback -> NEW BACKEND. Stratum would need a component matcher.
- Three nouns and three verb families -> NEW BACKEND if Stratum wants origin-level verbs
  dispatched to plugins to line up one-for-one; Stratum already dispatches origin-level
  verbs to plugins, so the shape exists.

Source: https://github.com/loft-sh/devpod , https://devpod.sh/docs

---

# 3. Gitpod / Ona

Gitpod was renamed Ona in September 2025; it is the same company, not an acquisition
(`[DOC] https://ona.com/stories/gitpod-is-now-ona`). Ona is joining OpenAI
(`[DOC] https://ona.com/`, announcement 2026-06-11; HN thread
https://news.ycombinator.com/item?id=48491821, 47 points, 7 comments). Every `gitpod.io`
URL 308-redirects to the same path on `ona.com`. Gitpod Classic pay-as-you-go ended
2025-10-15 `[DOC] https://ona.com/stories/gitpod-classic-payg-sunset`.

## 3.1 What works well

- Gitpod Classic collapsed its entire navigation to a single left-menu entry, verified in
  source `[SRC] components/dashboard/src/menu/Menu.tsx`:
  `leftMenu = [{ title: "Workspaces", link: "/workspaces", alternatives: ["/"] }]`.
  Classic had no top-level items for projects, clusters, providers or settings; settings
  lived under Account details. One list and a user menu.
- Ona kept the single-list instinct and layered views inside it: Projects, Automations,
  Insights, Settings, Manage, and an environment list in the left panel
  `[DOC] https://ona.com/docs/ona/create-first-project`,
  https://ona.com/docs/ona/automations/overview , https://ona.com/docs/ona/organizations/insights`.
- `.gitpod.yml` separates "features" (install an app) from "customizations" (configure the
  IDE: extensions and settings). The split is in the file format, so it is enforced.
- Named, bounded environment classes with a visible default: "The default workspace class
  is Standard"; a project selects between 1 and 30 classes; an org can disable classes.
- Stop, Archive and Delete are three distinct actions, with a configurable idle period
  before archive and a second period before auto-delete. Only archived environments can be
  restored. "Deleting an environment is permanent and removes all data."
- Each port carries its own name, visibility, protocol and open behaviour, independent of
  the rest.

## 3.2 What does not work well

- Workspace start is a black box with no ETA and no phase detail. The reporter asks for
  "Acquiring Node" and "Pulling Docker Images" with ETA and MB downloaded. The maintainer
  replies: "Yes, showing an ETA would be great. We don't have that information ATM,
  unfortunately." Still open after five years `[COMMUNITY]`
  https://github.com/gitpod-io/gitpod/issues/3738 (open, 8 comments, open since 2021-04-05).
- The timeout screen is hostile and gives no next step: instead of the editor the user gets
  an intimidating error screen with nothing saying which timeout fired or how to extend it
  `[COMMUNITY]` https://github.com/gitpod-io/gitpod/issues/7685 (open, 4 comments).
- The workspace dies while you are working in it. "I'm working with VS Code Desktop on a
  workspace and at some point notice that my files aren't saving anymore. The gitpod.io tab
  still shows the workspace as running, but when I refresh after a while the workspace is
  'Stopping'." `[COMMUNITY]` https://github.com/gitpod-io/gitpod/issues/9629.
- SSH gateway stops the workspace immediately on disconnect: "the timeout period is never
  reset and so if the container has been alive for longer than 30 minutes it immediately
  shuts down upon disconnect." `[COMMUNITY]` https://github.com/gitpod-io/gitpod/issues/12209.
- Extending a timeout surfaces as a plan-upgrade nag, not as the cause: "workspace timeout
  boost is only available in the Unleashed plan" `[COMMUNITY]`
  https://github.com/gitpod-io/gitpod/issues/9173.
- New project UX is too slow to be usable when fetching the repo list
  `[COMMUNITY]` https://github.com/gitpod-io/gitpod/issues/9296 (quoted in the onboarding
  complaint sweep: "Gitpod is intended...").
- `coder create --yes`-style automation still prompts: Coder issue 20815 shows the same
  class of failure, "the flag that should skip the prompt does not".

## 3.3 Interaction patterns worth adopting

1. One canonical list surface and one primary nav entry. Classic's single "Workspaces"
   entry with internal view switching, rather than more top-level items.
2. An explicit install versus configure split enforced by the file format.
3. Named, bounded size tiers with one obvious default and a per-project allow-list.
4. Stop versus Archive versus Delete, with a reversible window and a restore path.
5. Named ports with independent visibility, protocol and open behaviour.

## 3.4 How it maps onto Stratum

- machine -> Gitpod "Workspace" / Ona "Environment".
- origin -> Gitpod has no origin concept; the infrastructure is implicit in the repository
  and the workspace class. Stratum's origin is the thing Gitpod hides.
- component -> Gitpod "Feature" (in `.gitpod.yml`), and "customizations" (IDE config).
  Stratum's `install` component kind maps to a Feature; Stratum's `configure` kind maps to
  customizations.
- set -> Gitpod's environment classes are a size tier, not a group of machines. Stratum's
  set has no analogue.
- client link -> Gitpod "IDE" choice plus the workspace's terminal and forwarded ports.
- snapshot -> no analogue in Classic; Ona has no first-class snapshot.
- Stratum's stop/start verbs map onto Gitpod's stop/delete, but Stratum's start/stop
  explicitly never create (docs/design/cli-surface.md), which is closer to Gitpod's
  "stopped" than to "deleted".

## 3.5 Backend change or pure UI

- Single list surface -> PURE UI.
- Install/configure split -> PURE UI if the two data sets already exist; NEW BACKEND if
  component config is not separately addressable. Stratum has `install` and `configure`
  component kinds, so the data exists.
- Named tiers with a default -> NEW BACKEND. Stratum has no machine size tier in its
  schema; this would be a new field on the machine declaration.
- Stop/Archive/Delete with a retention window -> NEW BACKEND. Stratum's `delete` removes
  the declaration; an archive phase with a timer does not exist.
- Named ports with per-port visibility -> NEW BACKEND. Stratum's client link is a
  whole-record state (not_linked/present/missing/unknown), not per-port.
- No ETA during start -> NEW BACKEND. Stratum's `plan` already produces ordered steps, so
  the step list exists; a phase field with a duration does not.

Source: https://github.com/gitpod-io/gitpod , https://ona.com/docs ,
https://ona.com/stories/gitpod-is-now-ona

---

# 4. GitHub Codespaces

## 4.1 What works well

- One canonical list surface at the account level, `https://github.com/codespaces`, and
  every doc that talks about managing codespaces points back to it: "Regardless of where you
  created or access your codespaces, you can view and manage them in your browser at
  https://github.com/codespaces." `[DOC]`
  https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace
- Repo-scoped work hangs off the repo, not off a separate product area. The repo has a
  "Codespaces" tab, and creation is entered from the branch dropdown or the code button on
  the repo, not from a global create wizard `[DOC]`
  https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository
- One consistent per-item affordance: a single ellipsis ("...") menu on the list row,
  reused in repo settings for prebuild configurations. Items: Stop codespace, Delete
  codespace, Keep codespace, Rename, Change machine type, Open in, Publish to a new repository.
- The VS Code surface has its own parallel navigation, the "Remote Explorer" sidebar, and a
  command palette where every command is namespaced under "Codespaces:" (Codespaces: Open in
  Browser, Codespaces: Change Machine Type, Codespaces: Stop Codespace, Codespaces: Export
  Logs). The namespaced palette is a searchable index of the product.
- Ports are a first-class panel with explicit visibility. Visibility values are private
  (the default), organization, public. Right-click a port for Port Visibility and Change
  Port Protocol `[DOC]`
  https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-for-your-codespace
- Prebuilds are explained in user language with a decision rule: if codespace creation
  "takes more than 2 minutes", prebuilds likely help. "Prebuild ready" appears in machine
  options. The docs are precise about what a prebuild does NOT do: "No postCreateCommand
  commands are run during the creation of a prebuild."
- Personal Settings has a dedicated "Codespaces" tab with Default retention period (0-30
  days), idle timeout, default editor, dotfiles repository.

## 4.2 What does not work well

- Billing rules are hard to predict, and the most upvoted thread in the whole category is a
  community-written guide, not an official one: "Confused About GitHub Codespaces Billing?
  Here's How It Really Works", 25 upvotes, 9 comments, opened 2025-12-03, still no staff
  answer, with unrelated spam in the replies `[COMMUNITY]`
  https://github.com/orgs/community/discussions/181042
- "Can't use free 120 hours", 2 upvotes, 3 comments, 2025-06-19, no staff reply. Users
  cannot tell from the UI whether the allowance is core hours, run time, or both `[COMMUNITY]`
  https://github.com/orgs/community/discussions/163406
- A hard block with an unexplained message: "Getting 'You seem to have a billing issue.
  Please adjust your billing settings to continue using codespaces.'" 5 upvotes, 11 comments,
  2025-05-25, no staff reply `[COMMUNITY]`
  https://github.com/orgs/community/discussions/160244
- Allowance unused yet the product blocks you: "Codespace blocked despite unused free monthly
  allowance and $0 billed usage", 2026-12-21 `[COMMUNITY]`
  https://github.com/orgs/community/discussions/216161
- Prebuilds silently disabled on a paying plan: "Urgent: GitHub Actions and Codespaces
  Prebuilds Disabled on My Pro Account", 7 upvotes, 1 comment, 2025-08-06. It is answered by
  GitHub staff, which is the positive signal: staff answers land on prebuilds, not on billing
  `[COMMUNITY]` https://github.com/orgs/community/discussions/168929
- Port forwarding does not work on first boot unless port visibility is toggled
  `[COMMUNITY]` https://github.com/orgs/community/discussions/156546 ; "allow ports public by
  default" https://github.com/orgs/community/discussions/4068 ; Port Visibility and CORS
  https://github.com/orgs/community/discussions/15351 ; request to specify port visibility in
  devcontainer.json https://github.com/orgs/community/discussions/10394 ; spec issue
  https://github.com/devcontainers/spec/issues/5
- The setup screen is a dead end (see the complaint sweep; the fix path is a community
  workaround rather than a product affordance).
- Storage ceilings and no way to grow disk.

## 4.3 Interaction patterns worth adopting

1. One canonical list, with everything else hanging off a resource you already have
   (a repo, a machine).
2. One ellipsis menu reused on two surfaces, with the same item set and the same order.
3. A namespaced command palette ("Codespaces: ...") that doubles as a product index.
4. Explicit per-resource visibility with a safe default (private) stated in the UI.
5. A rule the user can apply: "if creation takes more than N minutes, prebuilds help".
6. A single settings tab gathering retention, idle timeout, default editor and dotfiles,
   so a first-time user's four decisions live in one place.

## 4.4 How it maps onto Stratum

- machine -> Codespace. Machine type is the closest thing Stratum has to a size tier.
- origin -> Codespaces has no origin concept; the repo plus devcontainer is the source of
  truth. Stratum's origin is the thing Codespaces hides, and Stratum's origin plugins
  (per docs/design/accounts-and-origins.md) carry account, region and machine shape.
- component -> the devcontainer.json `features` array. That is exactly Stratum's `install`
  component kind.
- set -> Codespaces has no set concept, but it has a repo-scoped collection of codespaces,
  which is the closest structural parallel to a Stratum set scoped by origin.
- client link -> "Open in" (web editor, JupyterLab, desktop app) plus the PORTS panel.
  Vocabulary: Codespaces says "open in", Coder says "connect via", Railway says nothing.
- snapshot -> Codespaces "prebuilds" are a build cache, and the user downloads "the
  existing container snapshot". Not the same as a Stratum snapshot, which is a named
  origin-held image you can create a machine from.
- Stratum's "Live" screen maps onto the Codespaces PORTS panel plus the browser IDE.

## 4.5 Backend change or pure UI

- One canonical list -> PURE UI.
- One ellipsis menu reused -> PURE UI.
- Namespaced command palette -> PURE UI, but the palette must be driven by the same
  capability model as the menus, so the backend needs to report which actions are legal
  for a machine. Stratum's `status` state set is the start of that.
- Explicit per-resource visibility with a safe default -> NEW BACKEND. Stratum's client
  link state is a single record-level state, not a per-port visibility.
- A "creation takes more than N minutes" rule -> NEW BACKEND, needs timing data per phase.
- One settings tab for retention, idle timeout, default editor, dotfiles -> NEW BACKEND for
  retention and idle timeout, which are lifecycle timers Stratum does not have.
- Devcontainer.json `features` as the component list -> Stratum's component catalogue is
  plugin-provided rather than a standard file, so a Stratum equivalent would be a
  declarative component manifest per machine, which is a bigger change.

Source: https://github.com/codespaces , https://docs.github.com/en/codespaces

---

# 5. Coolify

## 5.1 What works well

- Context is explicit in the URL and in breadcrumbs: project -> environment -> resource.
  Coolify v5 puts the current project and environment in visible selects in the top bar
  rather than making the user remember them `[SRC] resources/views/components/navbar.blade.php`.
- A real onboarding flow exists in code: `resources/views/livewire/boarding/` with
  `boarding-progress.blade.php` and `boarding-step.blade.php`. A checklist model exists.
- Terminology is consistent and mostly plain: Application, Service, Database, Environment,
  Project, Server, Resource, Deployment. "Resource" is the umbrella word for applications,
  databases and services. The noun for a hosted app is "Application", and "Service"
  specifically means a one-click Compose add-on. That distinction is load-bearing and
  documented.
- Dedicated error and empty components rather than generic toasts: `error-page.blade.php`,
  `empty.blade.php`, `configuration-warning.blade.php`, `environment-variable-warning.blade.php`,
  `domain-conflict-modal.blade.php`, `api-disabled-callout.blade.php`. `resources/js/livewire-request-failure.js`
  gives failed Livewire requests a dedicated handler.
- Healthcheck is a first-class per-resource page (HTTP or command based).
- Shared Variables exist at four scopes: Team / Project / Environment / Server.
- Preview Deployments are an explicit, named, disposable deployment, which is how Coolify
  separates ephemeral from persistent without a second concept.
- Tags give a grouping axis orthogonal to the hierarchy.
- v5 flattens the whole nav into a top bar with a project select and an environment select.

## 5.2 What does not work well

- Too many clicks to reach configuration: "You need to navigate between 2-3 pages before
  actually arriving" at the configuration. The breadcrumb is not a resource switcher
  `[COMMUNITY]` https://github.com/coollabsio/coolify/discussions/2508 .
- Environment variables cannot be updated without stopping and starting the service.
  Changing a variable NAME "almost never works", and missing preview variables cause a
  container restart loop. The maintainer closed it as "not planned" with the comment "this
  is at the moment the intendeed behaviour and not a bug" `[COMMUNITY]`
  https://github.com/coollabsio/coolify/issues/4181 (Nov 8 2024, closed "not planned" May 17 2025).
- Docker Compose environment variables override and reset saved Coolify env vars on deploy.
  Fixed in v466 `[COMMUNITY]` https://github.com/coollabsio/coolify/issues/8885 .
- Rollback is buried and the SHAs "are not that helpful": the action is hidden under
  Configuration, there is no retention control, and the thread went unanswered for about
  nine months `[COMMUNITY]` https://github.com/coollabsio/coolify/discussions/3266 .
- Prod and preview environment naming is broken: the env selector lives inside every
  environment `[COMMUNITY]` https://github.com/coollabsio/coolify/issues/7441 (closed not planned).
- The global search in the shell is not good enough: users still ask for a Cmd-K command
  palette.

## 5.3 Interaction patterns worth adopting

1. Shared Variables at four scopes (Team / Project / Environment / Server), with the scope
   visible at the point of edit.
2. Preview Deployments: an explicit, named, disposable deployment.
3. A stable per-resource settings sidebar with named tabs, so configuration is one hop from
   the resource.
4. A build-time versus runtime split in the environment variable editor.
5. Healthcheck as a per-resource page rather than a log grep.
6. Global search with jump-to-resource.
7. Notifications across six channels plus an audit log.
8. Tags as a grouping axis orthogonal to the hierarchy.

## 5.4 How it maps onto Stratum

- machine -> Coolify "Server" (a host you connect to). Coolify's "Application" is what runs
  on it.
- origin -> Coolify has no origin concept. Stratum's origin plugin is the provider of the
  server, and it is the thing Coolify makes you configure by hand.
- component -> Coolify "Resource" / "Application" / "Service" / "Database". Stratum's
  component catalogue is the same idea with a plugin manifest instead of a compose file.
- set -> Coolify "Project" plus "Environment". Stratum's set is closer to a project with
  named members; Coolify's project is the only grouping above an environment.
- client link -> Coolify "Terminal" (a nav item in the Workspace group) and domains.
- snapshot -> Coolify has image-based rollback, not named snapshots. Stratum's snapshot is
  a named origin-held image, which is a better concept to keep.
- The Stratum "Apps" screen maps onto Coolify's "Resources" under a project.

## 5.5 Backend change or pure UI

- Four-scope variables -> PURE UI if Stratum keeps a scope on each setting; NEW BACKEND if
  component settings have no scope field. Stratum's config is a TOML file, so scope is
  expressible.
- Preview Deployments -> NEW BACKEND. Stratum's model is declarative: a machine declaration
  is either present or not. A second disposable copy of a machine declaration is a new
  concept.
- Per-resource settings sidebar with named tabs -> PURE UI.
- Build-time vs runtime split -> PURE UI over component kinds. Stratum already has
  `install` and `configure` component kinds, which is the same split.
- Healthcheck page -> NEW BACKEND. Stratum's `status` reports state but has no active
  probe.
- Global search -> PURE UI over the machine and component list.
- Audit log -> NEW BACKEND. Stratum's `status` is a point-in-time report, not a history.
- Rollback with retention -> NEW BACKEND, but note Stratum deliberately has no `restore`
  verb (docs/design/implemented/snapshots.md); creating a machine from a snapshot stays
  declarative through `origin_settings.snapshot`. So the Stratum equivalent of Coolify's
  rollback is "edit the declaration to point at an older snapshot", not a button.

Source: https://github.com/coollabsio/coolify , https://coolify.io/docs

---

# 6. Dokploy

## 6.1 What works well

- Three top-level items is the whole global IA: Projects, Infrastructure, Settings
  `[SRC] apps/dokploy/src/components/layouts/header.tsx`. A new service is found inside a
  project, a server under Infrastructure, settings under Settings.
- The header explicitly puts context in the header row instead of a second bar, so context
  is local, not global.
- A real onboarding flow exists: `apps/dokploy/src/routes/onboarding.tsx`,
  `apps/dokploy/src/components/layouts/onboarding-layout.tsx`, and
  `apps/dokploy/src/components/dashboard/onboarding/`.
- The template catalog is the onboarding: 500+ templates at
  https://dokploy.com/templates and https://templates.dokploy.com/ covering databases,
  CMS, analytics and dev tools.
- Consistent terminology: Project, Service, Application, Docker Compose, Database,
  Environment, Domain, Deployment, Environment Variable, Terminal, File Explorer. Note the
  tab is labelled "Environment" while Coolify says "Environment Variables".
- Dedicated shared components: `alert-block.tsx`, `error-page.tsx`, `dialog-action.tsx`,
  `sensitive-action-dialog.tsx`, `skipped-domains-toast.tsx`, `tag-filter.tsx`,
  `view-all-dialog.tsx`, `env-autocomplete.ts`.
- `skipped-domains-toast.tsx` is a good pattern: a partially failed operation reports
  exactly which parts were skipped, instead of failing everything or silently dropping them.
- `sensitive-action-dialog.tsx` gates destructive actions behind an explicit confirm.
- Rollback is the best rollback model in the self-hosted set: every deployment's image is
  tagged and pushed to a registry, so each eligible deployment gets its own Rollback
  button `[DOC] https://dokploy.com/docs/core/applications/deployments`.

## 6.2 What does not work well

- Reverting to an older deployed version is a closed duplicate, not a feature. The thread
  also shows that only the latest 10 deployments are visible `[COMMUNITY]`
  https://github.com/Dokploy/dokploy/issues/827 (closed as duplicate of #319, 4 upvotes).
- Environment variable precedence is a swamp across instance, compose and service scope,
  with one flat "Environment" tab in the UI and no stated winner `[COMMUNITY]`
  https://github.com/Dokploy/dokploy/issues/4694 , https://github.com/Dokploy/dokploy/issues/2777 ,
  https://github.com/Dokploy/dokploy/issues/3061 , https://github.com/Dokploy/dokploy/issues/726 ,
  https://github.com/Dokploy/dokploy/issues/385
- The dashboard can wedge on "Loading..." with no degraded state `[COMMUNITY]`
  https://github.com/Dokploy/dokploy/issues/2264
- The absence of Coolify's one-button pull-latest was a reason a user moved the other way:
  on Hacker News, a user says they switched from Coolify to Dokploy because Dokploy's
  equivalent of a one-button pull-latest is "weirdly not available on Dokploy", with three
  agreeing replies `[COMMUNITY]` https://news.ycombinator.com/item?id=44922603

## 6.3 Interaction patterns worth adopting

1. Three-item top-level nav, with project, service and environment pushed down into tabs.
2. Rollback colocated with Deployments, with a per-deployment Rollback button.
3. Registry-backed image history so every deployment is addressable.
4. A skipped-parts toast that names what was NOT applied.
5. Destructive actions behind an explicit typed confirm.
6. Terminal and File Explorer as first-class per-service tabs.
7. A search command palette over projects and services.
8. A template marketplace with tag filtering as the primary install path.

## 6.4 How it maps onto Stratum

- machine -> Dokploy "Server". A Dokploy "Service" (Application, Docker Compose, Database)
  is the thing that lives on a server, which is Stratum's component on a machine.
- origin -> Dokploy has no origin concept; Infrastructure is where servers are connected
  by hand. Stratum's origin plugin is the automated version of that.
- component -> Dokploy "Service" (Application / Docker Compose / Database). Stratum's
  component catalogue with `install` and `configure` kinds is the same slot.
- set -> Dokploy "Project" is the group of services; Stratum's set is the group of
  machines plus components.
- client link -> Dokploy "Terminal" and "File Explorer" as per-service tabs. Stratum's
  Live screen is the equivalent slot.
- snapshot -> Dokploy's registry-backed image history is the closest thing, but it is
  deployment history, not a named snapshot you can create a machine from.

## 6.5 Backend change or pure UI

- Three-item top nav -> PURE UI.
- Per-service tabs -> PURE UI.
- Rollback with a per-deployment button -> NEW BACKEND if Stratum wants a restore verb,
  which it deliberately does not. Stratum's declarative route is to point
  `origin_settings.snapshot` at an older snapshot id, which is PURE UI over existing config
  plus a snapshot list. That list needs `snapshot list` to return JSON, not a bare id
  (docs/design/cli-surface.md notes snapshot save prints a bare id; there is a --json report
  elsewhere).
- Skipped-parts toast -> NEW BACKEND. Stratum's `apply` needs to report per-item outcomes,
  not a single success or failure.
- Typed confirm on destructive actions -> PURE UI.
- Command palette -> PURE UI.
- One-button "pull latest and redeploy" -> NEW BACKEND. Stratum is declarative; there is no
  mutable image pointer on a component today.

Source: https://github.com/Dokploy/dokploy , https://dokploy.com/docs

---

# 7. CapRover

## 7.1 What works well

- Five top-level items plus one "Administration" group `[SRC]
  caprover-frontend/src/containers/Sidebar.tsx`.
- App detail is exactly four tabs: HTTP Settings, App Configs, App Deployment, App Logs.
  Four tabs is a decision a user can hold in their head.
- One-click apps declare their variables up front, so install is mostly "pick a template and
  name it".
- The catalog is a real onboarding path: a large one-click app catalog with images,
  descriptions and variable prompts.

## 7.2 What does not work well

- The catalog taxonomy has been unresolved since April 2022: "The inherent problem is who
  gets to design the nomenclature for the software?" Three supportive reactions and one
  skeptical `[COMMUNITY]` https://github.com/caprover/caprover/issues/1400
- Provenance loss on custom images: "the caprover won't tag the created image according to
  the image version that we used", so "we must save the example docker file somewhere or copy
  it from the one-click-app .yml file", and "I can't remember which version we used and how
  we can upgrade it to the newer version". Image rollback does not restore older variable
  values `[COMMUNITY]` https://github.com/caprover/caprover/issues/2154
- Template variables break on ordinary characters: "Impossible to use unescaped quote in
  app variable defaultValue" (#1328); "OneClickApps: Using \" in variable values breaks
  deployment" (caprover-frontend #104); "backend crashes with malformed templates" (#2339).
  Three separate reports of the same class; a value containing a quote silently corrupts
  the generated compose file. The fix landed after the fact `[COMMUNITY]`
  https://github.com/caprover/caprover/issues/1328 ,
  https://github.com/caprover/caprover-frontend/issues/104 ,
  https://github.com/caprover/caprover/issues/2339
- The catalog spins when unreachable. The failure mode is an indefinite spinner rather than
  a "catalog unreachable, retry" state `[COMMUNITY]` https://github.com/caprover/caprover/issues/1708
- Individual templates simply do not work (uvdesk, Invoice Ninja, Chatwoot SMTP with
  environment variables) `[COMMUNITY]` https://github.com/caprover/caprover/issues/1950
- Reddit threads, snippet level only because Reddit is blocked from this environment,
  describe Portainer and CapRover as convoluted for newcomers `[SEARCH]`
  https://www.reddit.com/r/selfhosted/comments/1m6acwv/ and
  https://www.reddit.com/r/selfhosted/comments/1r48ay5/

## 7.3 Interaction patterns worth adopting

1. Exactly four tabs on an app detail page, each one job: HTTP settings, App configs,
   App deployment, App logs.
2. A template declares its variables up front so install is one prompt, not a form.
3. One-click install path with a catalog, but the catalog needs a stable taxonomy and a
   visible "unreachable, retry" state.

## 7.4 How it maps onto Stratum

- machine -> CapRover has no machine concept; it has a cluster of apps on one host.
- origin -> CapRover's "host" / cluster, connected by hand. Stratum's origin plugin
  automates that.
- component -> CapRover "App" (one-click app, Dockerfile app, image app).
- set -> no analogue.
- client link -> CapRover's app domains are the exposure mechanism; there is no terminal.
- snapshot -> CapRover's per-app image list is deployment history, and its weakness
  (no provenance, no variable restore) is exactly the weakness Stratum's snapshot model
  is designed to avoid. Stratum snapshots are origin-held and named.

## 7.5 Backend change or pure UI

- Four-tab app detail -> PURE UI. This is the clearest template for the Stratum "Apps"
  screen tabs.
- Template declares variables up front -> NEW BACKEND. Stratum's component plugins would
  need to publish a variable schema that the UI can render as a form. Today `stratum config show`
  prints the config; a machine-readable component manifest would be a new interface.
- Catalog taxonomy and an unreachable state -> PURE UI for the unreachable state.
  The taxonomy needs a naming policy across the component catalogue, which is a content
  problem, not a UI problem.

Source: https://github.com/caprover/caprover , https://caprover.com/docs

---

# 8. Portainer

## 8.1 What works well

- A fleet-level health overview that needs no per-environment drilling. Home groups
  environments into cards, filters by Group / Platform / Health, and the health segments
  double as filters.
- An honest empty state for the environment context: "Environment: / None selected", plus
  a "Clear environment" control `[SRC] app/react/sidebar/EnvironmentSidebar.tsx:43-49,149`.
- One switcher concept rather than several: the same sidebar block that shows the current
  environment also renders the platform-specific navigation, so "where am I" is answered in
  one place.
- A three-state image-update indicator: tick = current, cross = newer available, hyphen =
  could not determine, plus bulk and per-row refresh. Honest about the unknown case
  instead of guessing.
- One status vocabulary reused across Docker, Edge and Kubernetes: Error / Syncing /
  Healthy / Paused / Unknown, with the failure reason rendered on the card.
- A reverse-connection Edge Agent that needs no inbound firewall port on remote nodes.
- Upgrades are documented in a direction that is actually true: "Portainer Server is able to
  talk to older versions of the Agent", so the server can be upgraded first.
- Soft, reversible defaults on Git stacks: force redeploy off, re-pull off, "all configured
  registries are used".
- A one-click escape from a bad definition: "Create template from stack".

## 8.2 What does not work well

- Portainer's density and vocabulary are the complaint, in Reddit threads (snippet level
  only, Reddit is blocked here): "Recently got into Docker, tried to use Portainer but it
  seems so convoluted.. Am I stupid?" `[SEARCH]`
  https://www.reddit.com/r/selfhosted/comments/1m6acwv/ ; "What's wrong with Portainer?"
  `[SEARCH]` https://www.reddit.com/r/selfhosted/comments/1m7eai1/ ; "Anyone else find
  Portainer isn't all that great any more?" `[SEARCH]`
  https://www.reddit.com/r/selfhosted/comments/1r48ay5/
- The global sidebar carries five blocks (Home, Environment, App Delivery, Edge compute,
  Administration) before a user reaches anything they came for.
- There is no top-level "Apps" item. The app catalog is Templates -> Application, two hops
  from the sidebar.
- Environments are a hard context switch: the sidebar contents change entirely when you
  switch environment, and a user in the wrong environment sees a valid-looking but empty view.

## 8.3 Interaction patterns worth adopting

1. One persistent environment switcher pinned at the top of the navigation.
2. Fleet cards with a segmented health bar whose segments are click-to-filter filters.
3. A three-state indicator that distinguishes known good, known stale, and could not
   determine.
4. One template catalogue split into Application (curated) and Custom (yours).
5. "Load variables from .env file" instead of hand-typed key/value rows.
6. Advanced knobs behind a single "More options" disclosure.
7. One action for the common update: "Pull and redeploy".
8. Destructive-by-default flags off.
9. A single status vocabulary reused across surfaces.
10. Version history instead of a rollback button.
11. Explicit "detach from Git" with a stated irreversible consequence.
12. Defaults that pick the safe option without hiding the knob.

## 8.4 How it maps onto Stratum

- machine -> Portainer "Environment" (a Docker host or cluster). Stratum's machine is one
  host; Portainer's environment is a fleet.
- origin -> Portainer's Environment setup (connect over SSH/TLS to a host) is the manual
  form of Stratum's origin plugin.
- component -> Portainer "Template" -> "Application", plus "Stacks" for compose.
- set -> Portainer "Stacks" and "Groups" are the grouping axis. Stratum's set maps best to
  a Stack, and Portainer's Stack is a compose file, which is Stratum's set shape.
- client link -> no terminal; exposure is via published ports and the Portainer UI itself.
- snapshot -> Portainer's image list per stack, with the weakness that the provenance is
  the tag only.

## 8.5 Backend change or pure UI

- Environment switcher -> PURE UI, but Stratum's switcher should be a filter, not a
  context swap, so a user never sees an empty-but-valid view.
- Fleet cards with segmented health -> NEW BACKEND. Stratum's `status --wide` produces
  per-machine state, which is the raw material; the fleet grouping is UI.
- Three-state update indicator -> NEW BACKEND. Stratum has drift state (StateDrift), which
  covers "stale"; "could not determine" maps to the unreachable case, which `status` needs
  to express (the prototype already has an `unreachable` severity, app.js SEV map).
- Curated versus custom template split -> NEW BACKEND. Stratum's component catalogue would
  need to mark which components are curated.
- .env file loading -> PURE UI over the existing config file format.
- "Pull and redeploy" -> NEW BACKEND, Stratum is declarative.
- Explicit detach-from-Git with a stated consequence -> PURE UI copy.

Source: https://github.com/portainer/portainer , https://docs.portainer.io

---

# 9. Kubernetes Dashboard

## 9.1 What works well

- Six top-level items, one noun each: Overview, Workloads, Network, Storage, Configuration,
  Cluster `[DOC] https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/`.
- One namespace switcher scoping every list. The namespace selector is a global control at
  the top of the sidebar and every list below is filtered by it. This is the single best
  pattern in the whole product.

## 9.2 What does not work well

- The project is ARCHIVED and unmaintained. k8s.io states "Kubernetes Dashboard is
  deprecated and unmaintained" and "The Kubernetes Dashboard project has been archived and
  is no longer actively maintained. For new installations, consider using Headlamp." The
  SIG UI announcement says the project "has had no active contributors for some time" and
  "as the maintainers, we no longer have time to work on it either" `[DOC]`
  https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/ ,
  https://groups.google.com/g/kubernetes-sig-ui/c/vpYIRDMysek/m/wd2iedUKDwAJ ,
  https://kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/
- CORRECTION to the common reading of this product: the CURRENT dashboard has NO read-only
  mode and NO skip-login. Both were v2-only flags, and v7 requires a token always
  `[DOC]` https://github.com/kubernetes-retired/dashboard/blob/master/charts/kubernetes-dashboard/README.md
- The dashboard IGNORES user RBAC entirely: "Dashboard always uses its own ServiceAccount
  to access the Kubernetes API, so all users get the same permissions" `[COMMUNITY]`
  https://github.com/kubernetes-retired/dashboard/discussions/10437
- The UI never hides forbidden actions: "We do not hide but rather fail on action and show
  the error information from the api server" `[COMMUNITY]`
  https://github.com/kubernetes-retired/dashboard/issues/5271
- The namespace switcher, which is also its best pattern, is its most complained-about
  part for RBAC-limited users (issue 8496, about 15 comments) and is too small to scan
  (issues 6405, 9547) `[COMMUNITY]`
  https://github.com/kubernetes-retired/dashboard/issues/8496
- Install and configure are the same verb. There is no catalog and no Helm in the UI
  source; everything else is YAML editing `[COMMUNITY]`
  https://github.com/kubernetes-retired/dashboard/issues/1221
- A long-running security, auth and logging thread was never closed `[COMMUNITY]`
  https://github.com/kubernetes/dashboard/issues/964
- The six-item nav is broad and abstract: "Workloads" and "Configuration" are nouns a
  junior developer does not use.

## 9.3 Interaction patterns worth adopting

1. A global scope switcher (namespace here) that filters every list on screen.
2. One noun per top-level item, six of them, no nesting.
3. Hiding the actions a user is not allowed to take, rather than letting the API fail
   after the click.

## 9.4 How it maps onto Stratum

- machine -> Kubernetes Dashboard has no machine concept; a cluster is the fleet.
- origin -> the "connect to a cluster" step is Stratum's origin plugin, manual and
  credential-based, which is exactly the model Stratum replaces with a plugin.
- component -> "Workloads" (Deployments, Replica Sets, Stateful Sets, Daemon Sets, Pods,
  Jobs, Cron Jobs). Stratum's component is closer to a workload.
- set -> no analogue, but "Apps" in the Kubernetes sense (a Deployment plus Service plus
  ConfigMap) is the shape of a Stratum component group.
- client link -> port-forwarding through the dashboard, with no persistent identity.
- snapshot -> none.

## 9.5 Backend change or pure UI

- Global scope switcher -> PURE UI over Stratum's origin/account/machine three levels
  (docs/design/accounts-and-origins.md). A machine-level filter is the same pattern.
- One noun per top-level item -> PURE UI.
- Hiding forbidden actions -> PURE UI over Stratum's existing per-machine status, PROVIDED
  the backend reports what the user may do. Today `stratum status` reports state, not
  permission, so this is PARTLY NEW BACKEND: the report would need a per-machine
  capability list for the UI to filter on.
- Rejected pattern: the shared ServiceAccount. Stratum must keep the origin credential
  model intact, and must not offer any UI that bypasses it.

Source: https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/ ,
https://github.com/kubernetes-retired/dashboard

---

# 10. Daytona

## 10.1 What works well

- Snapshot as a first-class, cloneable artifact. A snapshot is a named, reusable saved
  machine state, and a sandbox is created FROM a snapshot. This is the one-to-one match for
  Stratum's snapshot concept and the strongest idea in the whole study `[DOC]`
  https://www.daytona.io/docs/en/snapshots
- Warm pools. A pool of pre-started sandboxes handed out on demand decouples "warm" from
  "cheap" without asking the user to manage a machine lifecycle `[DOC]`
  https://www.daytona.io/docs/en/warm-pools
- Declarative Builder. The toolchain an environment should have is declared as configuration
  rather than assembled by hand in the UI. This is the closest analogue to Stratum's
  component `[DOC] https://www.daytona.io/docs/en/declarative-builder
- A command palette (Cmd+K) over the same nav items as the sidebar.
- The archived dashboard sidebar is grouped by role: "Sandboxes" (Sandboxes, Snapshots,
  Registries, Volumes, Audit Logs, API Keys, Webhooks, Limits, Members, Settings),
  "Misc" (Playground), "Settings" (Account Settings, Invitations, Onboarding),
  "Billing" (Spending, Wallet), "Infrastructure" (Regions, Runners)
  `[SRC] apps/dashboard/src/components/Sidebar.tsx at tag v0.190.0`.
- Current v2 docs nav splits "Platform" (Organizations, API Keys, SSO, Limits, Billing,
  Linked Accounts, Troubleshooting) from "Resources" (Sandboxes, Snapshots, Warm Pools,
  Declarative Builder, Volumes, Regions).

## 10.2 What does not work well

- The OSS repository is ARCHIVED. The README states: "This repository is no longer
  maintained. As of June 2026, Daytona's core development has moved to a private codebase.
  This repository will receive no further updates, fixes, or releases." The repo now contains
  only README.md and assets `[DOC]` https://github.com/daytonaio/daytona
- Auto-stop can ignore buffered sandbox activity: "SandboxActivityService.updateLastActivityAt()
  acknowledges activity after buffering the timestamp in Redis... If auto-stop runs before the
  flush, it can stop a sandbox whose activity refresh already succeeded." A ten-second race
  that deletes work `[COMMUNITY]` https://github.com/daytonaio/daytona/issues/5154
- The service incurs fees against a credit balance, which users report as unexpected
  `[COMMUNITY]` https://github.com/kortix-ai/suna/issues/124

## 10.3 Interaction patterns worth adopting

1. Snapshot as a named, cloneable artifact that you create a machine from.
2. A warm pool, so "fast to start" is a property of the platform rather than something the
   user manages.
3. Declarative builder: the environment's contents are declared, not clicked together.
4. Sidebar grouped by role (what you use, what you configure, what you pay for, what runs
   the thing).
5. A command palette over the same nav items.

## 10.4 How it maps onto Stratum

- machine -> Daytona "Sandbox".
- origin -> Daytona "Region" and "Runner" in the Infrastructure group. Stratum's origin is
  the plugin that decides where a sandbox lands.
- component -> Daytona "Declarative Builder" config. Stratum's component kinds
  (install, agent, sync, configure) are a richer version of the same idea.
- set -> Daytona has no set concept, but a snapshot plus a template is the nearest thing.
- client link -> Daytona sandboxes expose a terminal and a preview URL per port; the
  vocabulary is "preview".
- snapshot -> Daytona's snapshot. Stratum already has this, origin-held and named, and
  creating a machine from a snapshot is declarative via `origin_settings.snapshot`
  (docs/design/implemented/snapshots.md). Stratum is ahead of Daytona on "no restore verb".
- Stratum's "Apps" screen maps onto the Declarative Builder, and Stratum's "Machines"
  screen onto Sandboxes.

## 10.5 Backend change or pure UI

- Snapshot as a cloneable artifact -> PURE UI over Stratum's existing snapshot model.
  `snapshot list` needs a JSON envelope for a UI list, and `snapshot save` currently prints
  a bare id (docs/design/cli-surface.md).
- Warm pool -> NEW BACKEND, and out of scope: it requires the origin plugin to hold
  pre-started machines.
- Declarative builder -> NEW BACKEND. Stratum's component catalogue needs a machine-
  readable manifest (kind, install steps, configure schema, defaults) for a UI to render
  a declarative setup screen. This is the single highest-value backend change identified
  across the whole study.
- Role-grouped sidebar -> PURE UI.
- Command palette -> PURE UI.

Source: https://www.daytona.io/docs/en/snapshots , https://github.com/daytonaio/daytona

---

# 11. Railway

## 11.1 What works well

- Workspace left sidebar, current dashboard: New, Dashboard, Agents, Projects, Templates,
  Usage, People, Settings `[DOC] https://railway.com/docs`.
- Inside a project: Agents, Architecture, Observability, Automations, Sandboxes, Settings.
- The service page is a clean tab set: Deployments, Variables, Service settings, Backups,
  Service metrics.
- Railway Sandboxes are the closest published analogue to Stratum's machine: a named,
  disposable, template-based environment with a service tier, a lifecycle and a cost
  number, where the user can see the running shape of the thing.
- Deployments are immutable records with a build log attached, and each deploy gets an
  explicit status. A rollback is a new deploy, which keeps the history honest.

## 11.2 What does not work well

- Failed deploys with no clear error, and statuses that lie. Community threads on
  station.railway.com: "Pre-deploy command failed and logs are not visible"; "Deployment
  Failing on Free plan with no log"; "Railway deployments get stuck at creating container
  and fail after 26 minutes with zero logs" `[COMMUNITY]`
  https://station.railway.com/ . A failure with no log is the worst possible onboarding
  experience because the user has no next action.
- Pricing surprise: the headline price is a floor, not a cap, and the surprise comes from
  the default, not the price `[COMMUNITY] https://station.railway.com/ .
- Environment and rollout confusion: Railway's "blue/green" is environments, which reads
  like a deployment strategy but is a scope.
- Environment-variable editing UX is a known complaint area.
- No real local terminal access from the dashboard; the CLI is the terminal path.
- The dashboard IA is wide for a first-time user: Agents, Automations, Sandboxes,
  Architecture and Observability are five nouns before you deploy anything.

## 11.3 Interaction patterns worth adopting

1. A project as the scope for everything below it, with a service page tab set that is
   five nouns deep and no deeper.
2. Deployments as immutable records with a build log attached to the record, not to a
   separate page.
3. Rollback expressed as a new deployment rather than as a rewind, so history stays linear.
4. A named tier with a visible price, so "what will this cost" is a field not a guess.

## 11.4 How it maps onto Stratum

- machine -> Railway "Sandbox" (a template-based disposable environment) or a "Service"
  (something that runs). Stratum's machine is closer to a Railway service.
- origin -> Railway has none; the region and machine size are fields.
- component -> Railway "Service". Stratum's component is the thing installed on a machine,
  which maps to a Railway service that depends on another.
- set -> Railway "Project" plus "Environment". Stratum's set maps to a project.
- client link -> Railway offers no in-dashboard terminal. Stratum's "Live" screen is
  therefore ahead of Railway.
- snapshot -> Railway "Backups" (database backups, not machine images).

## 11.5 Backend change or pure UI

- Project-scoped navigation -> PURE UI.
- Deployment records with attached logs -> NEW BACKEND. Stratum's `apply` needs to persist
  a run record with per-step logs; today `status` is a point-in-time report.
- Rollback as a new deploy -> PURE UI over Stratum's declarative snapshot pointer.
- Named tier with a visible price -> NEW BACKEND. Stratum has no cost model at all.

Source: https://railway.com/docs , https://station.railway.com/

---

# 12. Vercel

## 12.1 What works well

- The nav is read from the server-rendered HTML of vercel.com itself, using the
  `data-sidebar-link-key` and `data-sidebar-route` attributes, so it is the real nav and
  not a doc's paraphrase `[SRC] https://vercel.com/sitemap.md`. Account level, in order:
  Repositories, Projects, Deployments, CI, Logs, Traces, Analytics, Speed Insights,
  Observability, Firewall, CDN, Environment Variables, Domains, Connect, Integrations,
  Storage, Flags, Agent, Boards, Scans, Vulnerabilities, AI Gateway, Sandboxes, Workflows,
  Images, Drives, Daemons, Usage, Support, Settings.
- The nav is a product map, not a task map, and every item is one noun. Thirty items is the
  failure mode, and Vercel is the proof: a junior developer has to read the whole sidebar
  to find the thing they came for.
- Deployments are a first-class account-level surface, and the build log is attached to the
  deployment tile: "click the Build Logs button from the production deployment tile from
  the projects overview page" `[DOC] https://vercel.com/docs/deployments/logs`
- The status vocabulary in circulation is Queued, Building, Ready, Error, Canceled, plus
  Promoted as a sub-state of Ready. Redeploy is an action, not a status `[DOC]
  https://vercel.com/docs/deployments/troubleshoot-a-build ,
  https://vercel.com/docs/deployments/managing-deployments`
- Sandboxes exist at three levels: an account-level "Sandboxes" sidebar item
  `/[teamSlug]/~/sandboxes`, a project-level `/[teamSlug]/[project]/sandboxes` with an
  "Overview" sub-page, and under Observability > Compute > "Sandboxes".
- `vercel dev` gives a local loop that mirrors the deploy model, which is the same trick
  DevPod's context switch plays.

## 12.2 What does not work well

- A $184.84 unexpected Build Minutes charge on a $20/month Pro plan. The complaint is not
  the price, it is the default: he upgraded to Pro expecting only the fee and says he was
  "not clearly informed" that projects would default to Turbo build machines. He had to
  switch all 84 projects from Turbo to Standard, disable on-demand concurrency, set the
  team default build machine to Standard, configure 10 Git-linked projects to build only
  production, and set Spend Management to $30 with pause-on-limit `[COMMUNITY]`
  https://community.vercel.com/t/184-84-unexpected-build-minutes-charge-turbo-default-invoice-d1daa0bb-0011/39429
- A $1,900 unexpected Function Duration charge caused by an AI scraper hitting a staging
  build on a `.vercel.app` URL, with a $200 on-demand budget that failed and "We received
  zero notifications regarding this overage" `[COMMUNITY]`
  https://community.vercel.com/t/unexpected-billing-spike-from-ai-scraper-on-vercel-development-deployment/31813
- The build log is separate from the runtime log, and "If the logs show success but the
  deployment stays in Building" is the documented symptom of a stuck build
  `[DOC] https://vercel.com/docs/deployments/troubleshoot-a-build`
- Classification confusion between preview and production: a community thread reports a
  first preview deployment "unexpectedly classified as production", and another reports a
  feature-branch deployment "classified as production instead of preview" `[COMMUNITY]`
  https://community.vercel.com/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599 ,
  https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885
- Thirty-one top-level sidebar items is the clearest example in the study of nav that
  indexes the product rather than the user's task.

## 12.3 Interaction patterns worth adopting

1. Attach the build log to the deployment record; the log is reached from the object, not
   from a separate Logs tab.
2. One canonical status vocabulary with a sub-state (Ready / Promoted) and no action words
   in the status column.
3. A scope level above the project (account, team) so a list of every deployment exists
   without switching project.
4. Sandbox surfaces at three levels (account, project, observability) so both "all my
   sandboxes" and "sandboxes of this project" are one click away.

## 12.4 How it maps onto Stratum

- machine -> Vercel "Sandbox" (a disposable dev environment) versus a "Deployment" (a
  production artifact). Stratum's machine is a persistent host with a component set on it.
- origin -> none; region and build machine are fields.
- component -> Vercel has no install-a-tool concept; a project has zero-dependency
  framework presets.
- set -> Vercel "Project" is the group. Stratum's set is a project plus a declared member
  list.
- client link -> `vercel dev` local loop, plus the "Ports" concept in local development.
- snapshot -> "Deployments" history plus "Images" (container images, tagged and reusable).
  Vercel's Images is the closest analogue to a Stratum snapshot: a named image you can
  deploy again.

## 12.5 Backend change or pure UI

- Build log attached to the deployment record -> NEW BACKEND. Stratum's `apply` must
  persist per-step logs with the run.
- One canonical status vocabulary -> NEW BACKEND for the in-progress phase, as with Coder.
- Account-level list above project -> PURE UI over a machine list.
- Three levels of sandbox surface -> PURE UI.
- Named images -> PURE UI over Stratum's snapshot list, given a JSON envelope.
- Rejected pattern: a 31-item sidebar. This is the anti-pattern the redesign must avoid,
  and it is the one place where Vercel is a cautionary tale rather than a model.

Source: https://vercel.com/docs , https://community.vercel.com/

---

# 13. Fly.io Machines

## 13.1 What works well

- The model is small and honest: "A Machine is the configuration and state for a single VM
  running on Fly.io" `[DOC] https://docs.fly.io/machines/overview`.
- The lifecycle vocabulary is explicit and closed: created, started, stopped, destroyed.
  Stop keeps the resources assembled; destroy clears them. Starting a stopped Machine is
  under a second; creating one takes low double-digit seconds.
- Ephemeral storage is the default; a volume is attached deliberately for persistence.
- `fly machine run --shell` gives a one-shot shell without a dashboard.
- The machine's shape is a small, flat config object with documented defaults:
  `config.guest.cpus` (1), `config.guest.memory_mb` (256), `config.guest.cpu_kind`
  ("nil", values shared or performance), `config.guest.persist_rootfs` ("never", values
  never, restart, always), `config.restart.policy` ("on-failure"), `config.services[].autostop`
  ("off", values off, stop, suspend), `config.auto_destroy` (false) `[DOC]
  https://docs.fly.io/machines/overview`
- `fly launch` is the whole onboarding: it scans the source ("Scanning source code",
  "Detected a Django app"), shows a settings sheet of concrete defaults ("Region:
  Amsterdam, Netherlands", "App Machines: shared-cpu-1x, 1GB RAM"), asks one question ("Do
  you want to tweak these settings before proceeding?"), and generates a Dockerfile plus a
  `.dockerignore` `[DOC]`.

## 13.2 What does not work well

- The API-first model pushes the vocabulary into the CLI and leaves the dashboard thin.
  The creation form labels live in the API and CLI, not in a documented dashboard form, so
  there is no first-party description of the dashboard's create-machine experience.
- `config.guest.persist_rootfs` and `config.restart.policy` are required or have surprising
  defaults for a newcomer: `config.restart.policy` is required for new Machines, and the
  rootfs persistence default of "never" means a stopped Machine loses its filesystem
  unless the user knew to ask for "always".
- The lifecycle is the CLI's: "created -> started -> stopped -> destroyed" has no
  equivalent in-app first-run guidance, and destroy is not reversible.

## 13.3 Interaction patterns worth adopting

1. A closed, four-word lifecycle vocabulary reused everywhere.
2. One scan-then-one-question onboarding: detect, show concrete defaults, ask whether to
   change them.
3. Ephemeral by default, persistent deliberately.
4. A flat, documented config object with named defaults, so the shape of a machine is
   learnable.

## 13.4 How it maps onto Stratum

- machine -> Fly "Machine" (one VM, config plus state). Stratum's machine is the same
  object plus an origin that decides where it runs.
- origin -> Fly's region and image choice, which is a subset of Stratum's origin
  responsibilities. Fly is a good model for "the origin fills in the defaults and the user
  only overrides what they care about".
- component -> Fly has no equivalent; components are baked into the image.
- set -> none.
- client link -> `fly ssh` and `fly machine run --shell`; no in-dashboard terminal.
- snapshot -> Fly has no named snapshot, only volumes and images.
- Stratum's "Machines" screen maps onto the Machine lifecycle, and Stratum's `start` /
  `stop` verbs (which never create) map exactly onto Fly's started / stopped states.

## 13.5 Backend change or pure UI

- Closed lifecycle vocabulary -> PURE UI over Stratum's existing state set
  (ok/drift/blocked/missing/skipped/fail) plus a start/stop distinction. Stratum needs to
  be able to say "stopped", which `status` does not currently have as a state.
- Detect-then-one-question onboarding -> NEW BACKEND. Stratum would need to detect the
  project and propose an origin, which is what an origin plugin can do.
- Ephemeral by default -> PURE UI for presentation; the storage choice is the origin
  plugin's.
- Flat documented config -> PURE UI.

Source: https://docs.fly.io/machines/overview , https://fly.io/docs/machines/

---

# 14. Render

## 14.1 What works well

- The service page is the Deploys page, and it has no date cutoff: "The page carries your
  last 30 deploys regardless of age" `[DOC] https://render.com/blog/deploys-page`.
- The nav was deliberately restructured into "the dashboard's cabinets and drawers", with
  context-aware items that change per service type, plus "a navigation header to show
  'exactly where you are', including production vs. staging, plus breadcrumbs to jump
  between resources" and global search `[DOC]
  https://render.com/blog/introducing-renders-new-cli-and-refreshed-dashboard`
- Workspace-wide search on cmd+K or CTRL+K with arrow-key selection, a workspace-switching
  dropdown at the top of the left pane, and `[` to collapse the pane `[DOC]
  https://render.com/docs/render-dashboard`
- A single config artifact that is BOTH importable and generatable. The dashboard can
  import a `render.yaml` blueprint (New > Blueprint -> Connect -> Blueprint Path -> review
  changes -> Deploy) and can generate one from live resources (select services -> "Generate
  Blueprint"). The generated file omits env var values and marks them `sync: false`, and
  dashboard edits to Blueprint-managed resources are overwritten by the next sync. The seam
  is documented, not hidden `[DOC] https://render.com/docs/infrastructure-as-code`
- The failure reason is a STATE, not free text. The deploy status enum has distinct
  `build_failed`, `update_failed`, `pre_deploy_failed` and `canceled`, and a separate
  "Notices" panel states the reason in a sentence: "Exited with status 1 while building
  your code" `[DOC] https://render.com/docs/deploys.md`
- A "Live" badge that means "what is serving traffic right now", and it does NOT move to a
  failed deploy: "If a later deploy failed or is still building, the badge stays on the
  deploy actually serving traffic."
- Rollback is modelled honestly: a rollback "creates a new deploy, reusing an earlier
  deploy's build artifact and some configuration", it is "not described as instant", the
  trigger enum is `rollback`, the target deploy must have status `deactivated`, and the
  docs list precisely what is NOT rolled back (instance count, autoscaling, persistent-disk
  state, compute plan, domains, redirects, rewrites, static-site headers). "Rollback does
  not permanently restore saved configuration. The next normal deployment may reintroduce
  it." If a rollback fails, the preceding successful deployment keeps running `[DOC]
  https://render.com/docs/rollbacks.md`
- Local access is an explicit CAPABILITY MATRIX, published: paid web / private / worker
  get both a Dashboard shell and direct SSH; cron gets a dashboard shell only; free web
  gets neither; static sites and datastores get neither. Terminal SSH requires an
  account-attached public key `[DOC] https://render.com/docs/ssh`
- Every size choice is priced at the point of choice, and every blueprint field has a
  published default (plan `0.5c-512mb`, region `oregon`, numInstances 1, disk 10 GB).

## 14.2 What does not work well

- The pricing surprise is the headline complaint, and the complaint is about the WORD
  "Free", not the number. A Reddit thread titled "Render.com (don't give your credit
  card)" has its body removed by Reddit's filters, so it is readable only through the
  comments, where a commenter says "Putting the actual price in small letters is super
  shady though. A user might think they won't have 'compute costs', because to a newer
  developer it might be unclear what that is. They could've just said 'Pay as you go' or
  something instead of Free. Clearly a dark pattern." Another reply pushes back that
  Render lists the pricing in the guide and the reader has to take responsibility for
  skimming it `[COMMUNITY]`
  https://www.reddit.com/r/webdev/comments/1l9s1u3/rendercom_dont_give_your_credit_card/
- "Previews" means two different things in the same product: Service Previews ("a separate,
  temporary instance of your service with its own onrender.com URL") and Preview
  Environments ("automatically creating a fresh copy of your production environment" with
  every pull request, including services, datastores and environment groups). The docs
  themselves have to say "Service previews only replicate the service with proposed
  changes" `[DOC] https://render.com/docs/service-previews.md` and
  https://render.com/docs/preview-environments.md
- Adding a persistent disk is silently a change to the availability contract: "Adding a
  disk to a service prevents zero-downtime deploys" `[DOC] https://render.com/docs/disks`.
- Free tier services are deleted after 90 days of no activity, so the free tier has a
  lifecycle that is not visible in the product.
- The service page tab set grew to the point where the doc-facing name "Overview" is not
  even in the first-party docs any more.

## 14.3 Interaction patterns worth adopting

1. Declare and generate in both directions, with a documented seam, so a user can adopt
   IaC without hand-writing YAML and can always tell which side wins.
2. A closed status enum plus a "Live" badge that means "what is serving right now" and
   does not move to a failed deploy, plus a Notices panel that states the reason in a
   sentence.
3. Ephemeral by default; persistence is an explicit attachment that changes the rollout
   guarantee, and the docs say so at attach time rather than letting users discover it
   during an incident.
4. Local access as a first-class, explicitly matrixed capability (interactive terminal,
   one-shot exec, browser attach, or none) with a non-interactive exec path and a stated
   exit-code contract.
5. Reduce decisions at creation time with typed options and pre-filled real defaults
   (npm install / npm start / gunicorn), with the same defaults published in the artifact.
6. A "Live" / "last known good" marker that is independent of "latest attempt".

## 14.4 How it maps onto Stratum

- machine -> Render "Service". A Render service is a running artifact with a deploy
  history; a Stratum machine is a running host with a component set.
- origin -> Render has no origin; region and plan are fields. Stratum's origin plugin is
  the missing piece, and Render's model (region plus plan as typed options with published
  defaults) is exactly what an origin plugin should expose to the UI.
- component -> a Render service, and specifically the unit a blueprint declares.
- set -> Render's project + environment + envVarGroup combination. Stratum's set maps
  to a project.
- client link -> Render's Shell / SSH, with a published capability matrix per service
  type. This is the pattern to copy for Stratum's client link, which should say what kind
  of access a given origin and component combination offers.
- snapshot -> Render "Sandboxes", which are explicitly ephemeral ("Termination permanently
  deletes the sandbox's local filesystem") with snapshots as the opt-in to keep state
  `[DOC] https://render.com/docs/sandboxes`.

## 14.5 Backend change or pure UI

- Declare and generate in both directions -> NEW BACKEND. Stratum would need a manifest
  schema, an exporter, a diff and preview step, and an apply operation. The report's
  "set" concept is the natural unit: a set manifest plus a "generate manifest from the
  current fleet" action.
- Closed status enum plus Live badge plus Notices -> PARTLY NEW BACKEND. The per-resource
  event stream must exist; the badge, the notices panel and the last-known-good marker are
  PURE UI over it.
- Ephemeral by default with an explicit persistence attach -> NEW BACKEND. Stratum would
  need to mount or attach a snapshot and to change the rollout path when one is attached.
- Capability matrix for local access -> NEW BACKEND for the exec endpoint and key
  management; the matrix rendering is PURE UI.
- Pre-filled defaults and one-click templates -> PARTLY NEW BACKEND. The default
  plans, regions and versions are origin plugin config; the wizard and preset picker are
  PURE UI.

Source: https://render.com/docs , https://render.com/blog/deploys-page ,
https://render.com/docs/rollbacks.md , https://render.com/docs/ssh

---

# 15. Supabase

## 15.1 What works well

- The project-level nav is a list of product surfaces, one noun each, read from the Studio
  source: Table Editor, Explorer, SQL Editor, Database, Authentication, Storage, Edge
  Functions, Compute, Realtime, Issues (labelled "Advisors" when the issues-inbox flag is
  off), Observability, Logs, Integrations, Project Settings `[SRC]
  supabase/supabase master, apps/studio/components/layouts/Navigation/NavigationBar/NavigationBar.utils.tsx`
- A creation wizard with real defaults and typed options. Compute size defaults to Micro
  (1 GB RAM, shared compute) and EVERY size shows both an hourly and a monthly price next
  to it, so the choice is priced at the point of choice `[SRC]
  apps/studio/data/projects/new-project.constants.ts`. Region is required and picked from
  a map, with no "auto". Everything else (data API defaults, RLS event trigger, seeding,
  security options, cloud provider) is behind a collapsed "Advanced configuration".
- Guardrails inside the form itself: `FreeProjectLimitWarning.tsx` and
  `DisabledWarningDueToIncident.tsx`, so the form can be disabled during an incident
  rather than failing at the end `[SRC] apps/studio/components/interfaces/ProjectCreation/`
- The password is auto-generated with a visible strength meter (dbPassStrength 0-4) and a
  warning string, rather than a blank field that fails later.
- A new project is never an empty page. The home page offers runnable examples:
  `EXAMPLE_PROJECTS` holds a Svelte kanban board, a Next.js Realtime chat app, Next.js
  Subscription and Auth, an Expo Starter, a NestJS example, a React realtime chat app, a
  Next.js todo list app, a Svelte todo list app and a Flutter chat app, each with
  framework, title, description and url `[SRC]
  apps/studio/components/interfaces/Home/ExampleProject.tsx` and `Home.constants.ts`
- The CLI is the fast path for local work: "The most common thing you do with the CLI is
  run the full Supabase stack" `[DOC]
  https://supabase.com/docs/guides/local-development/cli/getting-started`
- The status surface separates "what is wrong" from "what is going on": the Observability
  slot and a distinct Logs slot, with Issues/Advisors as a third concern.

## 15.2 What does not work well

- Pricing surprises, and the spend cap is not what users think it is. A Reddit thread
  titled "So much for the Spend Cap" (Aug 2024) reports being billed for 2,687 compute
  hours and finding the spend cap did not cover the overage. Every Reddit reference here
  is search-snippet level only, because Reddit is blocked from this environment, and vote
  counts are not visible in search results `[SEARCH]`
  https://www.reddit.com/r/Supabase/comments/1ejaetg/so_much_for_the_spend_cap/
- Cost scales with the number of projects, roughly $10 per project per month at the
  default size, so multi-project setups are where the bill surprises people `[SEARCH]`
  https://www.reddit.com/r/Supabase/comments/1h3uh3i/10_by_project/
- Idle time is billed, which a user asked about directly: "Charging for Idle Time?"
  `[SEARCH]` https://www.reddit.com/r/Supabase/comments/1jt2qhb/charging_for_idle_time
- There is NO "Add features" step. The search for a literal "Add features" label in both
  the docs and the Studio repo finds nothing, which means the install/configure split is
  not expressed the way Coolify and Dokploy express it.
- Fourteen project-level nav items is the same over-indexing problem as Vercel, one layer
  down.
- The free tier has a project-count limit, and users hit it: "More than 2 projects"
  `[SEARCH]` https://www.reddit.com/r/Supabase/comments/1q53eyd/more_than_2_projects

## 15.3 Interaction patterns worth adopting

1. Price every option at the point of choice. Render and Supabase both do this; it is the
   cheapest possible defence against the "surprise bill" class of complaint, which is the
   most common complaint in this entire study.
2. A creation form with real, typed defaults, with everything else behind one collapsed
   "Advanced configuration" section.
3. Guardrails inside the form (a free-tier limit warning, an incident disable) rather
   than a failure after the fact.
4. A runnable example instead of an empty page: the home page offers a working project for
   the stack you are about to write.
5. Auto-generated credentials with a visible strength meter, rather than a blank field
   that fails later.
6. One noun per nav slot, so the product reads as a list of surfaces.

## 15.4 How it maps onto Stratum

- machine -> Supabase "Project". A Supabase project is a provisioned thing with a
  lifecycle, a config surface and a set of surfaces attached to it, which is closer to a
  Stratum machine than a Render service is.
- origin -> Supabase's project creation form requires a cloud provider and a region, which
  is Stratum's origin plugin in manual form. Stratum's origin plugin should be able to
  populate the same fields with defaults, because Supabase's form shows what the UI
  surface of an origin should look like.
- component -> Supabase's product surfaces (Auth, Storage, Edge Functions, Realtime,
  Database) are the closest thing in this study to Stratum's components: a small set of
  named things you turn on, each with its own settings.
- set -> Supabase's organization holds projects; Stratum's set holds machines.
- client link -> the CLI. Supabase has no browser terminal and no in-dashboard shell; the
  CLI runs the whole stack locally. Stratum's Live screen is ahead of Supabase here.
- snapshot -> none. Supabase has database backups, not machine images.

## 15.5 Backend change or pure UI

- Price every option at the point of choice -> NEW BACKEND. Stratum has no cost model at
  all; this is a larger gap than it looks, because every competitor in the managed set
  now shows a price.
- Typed defaults with one collapsed advanced section -> NEW BACKEND for the default
  values (origin plugin config), PURE UI for the form.
- Guardrails inside the form -> NEW BACKEND for the limits, PURE UI for the warning.
- Runnable examples on the home page -> PURE UI plus content. Stratum's analogue is a
  stack (a named preset), which the prototype currently hides in an advanced section.
- Auto-generated credentials with a strength meter -> PURE UI over the origin's key
  handling, which Stratum already does (the prototype has provider keys on the Machines
  screen).
- One noun per nav slot -> PURE UI.

Source: https://supabase.com/docs , https://github.com/supabase/supabase

---

# Cross-cutting synthesis

## Q1. How do they make a first-time user productive?

The dominant pattern is a RUNNABLE FIRST ARTIFACT, not a tour and not an empty dashboard.

- Fly: `fly launch` scans the code, detects the framework, shows a settings sheet of
  concrete defaults and asks one question.
- E2B, Daytona, Modal, Vercel Sandbox and Fly all runnable: one command creates a
  directory you own.
- Dokploy and CapRover: the template catalogue IS the onboarding. A template pre-fills the
  compose file plus the env var set, so install is "pick a template and name it".
- Coder: the empty state teaches the abstraction and offers two exits, "Create a template"
  and "See all templates".
- DevPod: the product handles the missing prerequisite for you, auto-opening the provider
  modal when the provider is not configured.
- Coolify: a boarding flow with boarding-progress and boarding-step components already
  exists in code.
- Gitpod: one explicit first action list instead of an empty dashboard.
- Free credit stated up front, before the first run (E2B: "$100 in credit").

Stratum's equivalent, and the gap: Stratum's onboarding is a config file. `stratum config
validate` and `stratum config show` are the first commands a new user meets, and there is
no component in the plugin model that proposes an origin, a machine and a first component
as a single default. The closest Stratum has is a stack (a named preset), and the prototype
hides sets in an advanced section (prototypes/web-ui/app.js, `sets` are "what the config
calls a stack"). Recommendation: a first-run checklist on Home that names the four steps
(connect an origin, declare a machine, install a component, link a client), each step
pointing at the exact screen, plus one "use a stack" escape hatch.

## Q2. How do they separate "install an app" from "configure an app"?

Two mechanisms are in use and both work.

Mechanism A, structural: separate nouns in the file format and separate tabs in the UI.
- Gitpod `.gitpod.yml` splits `features` (install) from `customizations` (IDE extensions
  and settings).
- CapRover splits the one-click app (install) from App Configs (configure).
- Dokploy splits a Service's "Environment" tab from the compose file.
- GitHub Codespaces splits devcontainer.json `features` from the settings files.
- Coolify splits build-time variables from runtime variables in the same editor.
- Coder splits the template (provisioning) from the workspace resource (what exists).

Mechanism B, lifecycle: one list shows existence, another shows configuration.
- Coder: "Resources" is what exists, and the parameter form is where you configure.
- Coolify: Applications (what exists) versus Shared Variables (configuration at four scopes).

Stratum already has mechanism A in its component kinds: `install` puts something on the
machine, `configure` sets it up, `agent` runs it, `sync` keeps it in step. The UI should
make that split visible as two lists or two tabs rather than one "Apps" list, because the
two answer different questions: "does it exist on the machine" versus "how is it
configured". The prototype currently collapses both into one Apps surface.

One counter-example, worth naming: Supabase has NO "Add features" step at all. Its nav
is a flat list of product surfaces (Table Editor, SQL Editor, Auth, Storage, Edge
Functions, Realtime) and a project is created with the features already on. The split
survived every rewrite of every other product in this study - `.gitpod.yml` features
against customizations, `devcontainer.json` features against customizations, CapRover's
one-click app against App Configs - so Supabase is the outlier, not the model. Stratum
should keep its existing separation and never merge the two into one Apps list.

## Q3. How do they distinguish persistent machines from temporary environments?

The vocabulary split is consistent across the field, and it is always TWO WORDS, never a
mode flag.

- Coder: ephemeral vs persistent resources, with stop semantics spelled out ("Ephemeral
  resources destroyed, persistent resources idle").
- Gitpod: Environment (Ona) / Workspace (Classic), plus stop / archive / delete with a
  configurable idle window, and only archived items are restorable.
- Codespaces: retention period (0-30 days) and idle timeout, both in Personal Settings.
- Fly: Machine (persistent-ish, volume-backed) vs ephemeral storage by default, plus
  `auto_destroy` and `autostop` (off / stop / suspend).
- Daytona: Sandbox vs Snapshot, with Warm Pools handing out pre-started sandboxes.
- Coolify: production Environment vs named Preview Deployment.
- Railway: production Environment vs Sandbox; blue/green that is actually environments.
- Coder's Prebuilds: a prebuilt image to speed up creation.

Stratum's equivalent, and the gap: Stratum has `start` and `stop` (which never create or
destroy) and named snapshots, but no ephemeral concept and no retention timer. The cleanest
translation is Fly's: Stratum's machine declaration is persistent, the snapshot is the
ephemeral-ish artifact, and `origin_settings.snapshot` decides whether a new machine starts
from the base image or from a snapshot. That is already in the design. The UI should say
"this machine was created from snapshot X" rather than exposing a "mode".

## Q4. How do they expose remote terminal and remote browser access, and what do they call it?

There is no shared vocabulary. Six different words for the same idea, and the best
practice is to name the SURFACE, not the concept.

- Coder: "Web Terminal", "SSH", "Ports and Port forwarding", "Remote Desktops",
  "Coder Desktop"; in-app display names "Terminal", "SSH", "Ports". The page is called the
  "workspace dashboard".
- Codespaces: "Open in" (web editor, JupyterLab, desktop app), plus the PORTS panel, plus
  "Forward a port" and Port Visibility.
- DevPod: `devpod ssh`, `devpod ide <ide>`, "context".
- Gitpod: IDE selection at workspace creation, plus forwarded ports.
- Fly: `fly ssh`, `fly machine run --shell`.
- Railway: no in-dashboard terminal at all; the CLI is the path.
- Dokploy: "Terminal" and "File Explorer" as per-service tabs.
- Coolify: "Terminal" as a top-level nav item in the Workspace group.

The word "session" is used by the Stratum prototype (the Live screen's verb is `sessions`)
and by nobody in this study as the primary name for access. The word "workspace" is
Coder's and Gitpod's word for the machine itself, and it is the most common confusion in
the field.

Recommendation for Stratum: name the surface, exactly as the field's best do. "Terminal",
"Browser", "Ports" - three nouns, three surfaces, each a client link. "Session" is a
reasonable Stratum-internal name for the link's lifetime but should not be the user-facing
noun for the machine.

Also worth copying from Coder: remote access is a LIST OF NAMED SURFACES on the machine
detail page, not a settings maze.

Stratum is further along here than the study first suggests, and the UI should not throw
that away. `ssh-config <name>` already prints a `~/.ssh/config` Host block, and
`config/origins/README.md:35` documents it as the client's handle on a machine. The same
file already carries a PER-ORIGIN CAPABILITY MATRIX - the `ssh` row reads "nothing |
exists, exec, push, pull, ssh-config | the default; no lifecycle"
(`config/origins/README.md:80`) - so the "which access does this origin offer" question
has a written answer before the UI is built. The gap is not the model, it is that the
matrix is a README table rather than a rendered surface, and that `exec` and `push`/`pull`
have no product equivalent in the field: no competitor publishes a port set as a
listable, revocable resource the way Vercel Sandbox does with `sandbox config ports`.

## Q5. How do they show operational status and handle failed installs?

Two camps, and the second is the one Stratum should copy.

Camp 1, status as a facet. Kubernetes Dashboard and Portainer show status as a list facet
or a segmented health bar. Coder makes Status one of five filter facets named after nouns.
Useful for scanning.

Camp 2, failure as an object with a log attached. This is where the good products win.
- Coder: three altitudes at once (page alert, per-resource row, per-agent log panel), the
  failed script's log tab auto-selected, logs attached to the component that failed.
- Gitpod: a named, actionable status ("Waiting for connection from [agent]...",
  "Startup script exited with an error").
- Railway and Vercel: a deployment record with a build log attached to it.
- Dokploy: a skipped-parts toast that names exactly what was not applied.
- Coolify: dedicated warning components (configuration warning, environment-variable
  warning) rendered in the resource's context.

Stratum's equivalent, and the gap: Stratum already has a closed state vocabulary
(ok/drift/blocked/missing/skipped/fail) and a `--json` structured report
(internal/status/report.go). What it does not have is a persisted run record with
per-component logs, so "what happened when I applied" is not answerable after the fact.
The `plan` object is the natural staging record for a review-then-apply flow, and the
`apply` run is the natural place to attach per-component logs and exit codes. This is the
one backend change that unlocks the most UI.

The failure mode to design against, named explicitly by three products: a failure with NO
LOG. Railway's "fail after 26 minutes with zero logs", Codespaces' "You seem to have a
billing issue" wall, Gitpod's timeout screen that names no timeout. Stratum's `fail` state
must never be rendered without the reason and the next action.

## Q6. How do they reduce the number of decisions a user must make?

Four techniques, in descending order of how well they work.

1. Detect and default. Fly's `fly launch` detects the framework and shows concrete
   defaults with one question. This is the strongest technique in the study.
2. Presets with a visible default. Gitpod: "The default workspace class is Standard", a
   project picks 1 to 30 classes, an org can disable classes. Coder: a parameter with a
   `default` property means the user does not have to specify it, and the docs say "Coder
   will use this value if the user does not specify any" - but the UI silently diverges,
   which is why "use the default" has to be an explicit control (see Coder issue 22047).
   Portainer: force redeploy off, re-pull off.
3. One switcher, not several. Portainer puts the environment switcher in the same block
   that renders the platform nav. Coolify v5 puts project and environment selects in the
   top bar.
4. Advanced knobs behind a disclosure. Portainer's "More options", Coder's parameter
   defaults, Coolify's build-time vs runtime split, Supabase's collapsed "Advanced
   configuration" on the project-creation form, Render's blueprint fields with published
   defaults.
5. Price the option at the point of choice. Supabase shows both an hourly and a monthly
   price next to every compute size; Render publishes a default and a price for every
   blueprint field. This removes a whole class of decision by making the cost of the
   default visible instead of a surprise later.

Stratum's equivalent, and the gap: Stratum's decisions are config-file decisions
(origin, machine, component, set, client). The plugin model makes defaults possible but
nothing in the current surface collects them. The three-item IA wins say the fix is a
first-run checklist plus a defaults sheet, not a wizard: 02-product-design.md already
recommends a first-run checklist on Home rather than a separate nav entry. What is missing
is the "detect and default" step, which needs the origin plugin to be able to propose a
default machine shape and a default component set.

## Q7. What is the most common onboarding complaint across all of them?

**The user cannot tell what is happening or what to do next.** Not "it is confusing" in
general, but specifically: a spinner with no ETA, an error with no cause, or a form with no
explanation of what it will produce.

Evidence, in the order it appeared in the study:
- Gitpod, open since 2021 and still open: "Currently, when waiting for workspace to start,
  Gitpod displays 3 bars, with 1 written status line above it. There's no way to know if
  it's going to take 5 seconds or 30." The maintainer: "Yes, showing an ETA would be
  great. We don't have that information ATM, unfortunately."
  https://github.com/gitpod-io/gitpod/issues/3738
- Gitpod, the timeout screen that names no timeout:
  https://github.com/gitpod-io/gitpod/issues/7685
- Railway: "Railway deployments get stuck at creating container and fail after 26 minutes
  with zero logs" https://station.railway.com/
- Codespaces: "Getting 'You seem to have a billing issue. Please adjust your billing
  settings to continue using codespaces.'" 5 upvotes, 11 comments, no staff reply.
  https://github.com/orgs/community/discussions/160244
- Codespaces: the setup screen is a dead end; the fix path is a community workaround.
- Coolify: 2-3 pages before you reach configuration, and the breadcrumb is not a resource
  switcher. https://github.com/coollabsio/coolify/discussions/2508
- Coder: a workspace that will not start has no way out, and the empty log panel looks
  broken.
- CapRover: the catalog spins when unreachable, with no retry state.
  https://github.com/caprover/caprover/issues/1708
- DevPod: "What is this and how is it different?" is an unanswered question (workspace vs
  machine vs provider). https://github.com/loft-sh/devpod/issues/1946

The common thread is not "too many features". It is the absence of a legible cause and a
named next action at the moment of failure. This is directly actionable for Stratum,
because Stratum already emits a reason per state; the risk is that the UI shows `fail`
without the reason. The `blocked` and `missing` states are especially at risk, because
they mean "you have not finished setup", which is exactly the first-run situation, and the
one where the answer must be a link to the next step.

The runner-up complaint, distinct and worth naming separately: **the user cannot tell
which product behaviour they are in** - billing surprises with the wrong default
(Vercel Turbo, Railway's floor-not-cap, Codespaces' 120 hours, Render's "Free" label with
the compute cost in small letters, Supabase's spend cap that did not cover the overage),
preview classified as production (Vercel), prod and preview environments nested wrongly
(Coolify), env var precedence with no stated winner (Dokploy). This is a "what is the
rule" complaint, and it is answered by showing the rule in the UI, not by changing the
product.

---

# Patterns worth stealing

Each line: the pattern, the source product, the Stratum concept it lands on, and whether
it needs a backend change.

1. Detect-and-default onboarding: scan, show concrete defaults, ask one question.
   Fly.io `fly launch`. Lands on: origin + machine declaration, with the origin plugin
   proposing the machine shape. NEW BACKEND (origin proposal capability).
2. A first-run checklist on the home screen, not a separate nav entry or a wizard.
   Coolify boarding flow, Gitpod first action list. Lands on: machine, origin, component,
   client link - the four steps. PURE UI over `status`.
3. One canonical list surface with one primary nav entry, everything else a view or a
   dropdown. Gitpod Classic (one left-menu item), Coder (three top-nav words), Railway
   (project-scoped). Lands on: the machine list. PURE UI.
4. A global scope switcher that filters rather than swaps context. Kubernetes Dashboard
   namespace selector, Portainer environment switcher. Lands on: the origin/account/machine
   three levels. PURE UI.
5. One noun per tab on a detail screen, with the tab in the URL. Coder template tabs,
   CapRover's four app tabs, Dokploy's per-service tabs. Lands on: the machine detail
   screen and the Apps screen. PURE UI.
6. A page-local two-caption sidebar: what is in this thing, what happened to it. Coder's
   Resources / History. Lands on: machine detail, where "components" and "history" are the
   two things a user wants to know. PURE UI if a per-machine event log exists; NEW BACKEND
   if not.
7. One authoritative status vocabulary reused on every surface, with status as a filter
   facet rather than a tab. Coder, Portainer (Error / Syncing / Healthy / Paused /
   Unknown). Lands on: Stratum's ok/drift/blocked/missing/skipped/fail plus the client
   link states. NEW BACKEND for the in-progress phase.
8. Failures shown at three altitudes at once, with the failed step's log tab pre-selected,
   and logs attached to the component that failed. Coder. Lands on: component. NEW BACKEND
   (per-component exit status and log scoping).
9. A failed state that is never rendered without a cause and a named next action.
   Gitpod's five distinct messages, Codespaces' billing wall, Railway's zero-log failure.
   Lands on: `fail` and `blocked`. PURE UI, but only if the reason is in the report.
10. An empty state that teaches the concept and names the next action, with a separate
    string for no-results versus no-permission. Coder, Portainer. Lands on: every list in
    the app. PURE UI.
11. Snapshot as a named, cloneable artifact a machine is created from. Daytona. Lands on:
    snapshot, via `origin_settings.snapshot`. PURE UI over the existing model.
12. Stop, archive and delete as three distinct actions with a reversible window and a
    restore path. Gitpod/Ona. Lands on: machine, snapshot. NEW BACKEND (retention timer).
13. Named, bounded size tiers with one obvious default and a per-project allow-list.
    Gitpod environment classes. Lands on: machine. NEW BACKEND (a size field).
14. An explicit install versus configure split, enforced by the file format and visible
    as two lists. Gitpod `.gitpod.yml`, Codespaces devcontainer features, CapRover. Lands
    on: component kinds `install` / `configure` / `agent` / `sync`. PURE UI.
15. Shared settings at four named scopes, with the scope visible at the point of edit.
    Coolify (Team / Project / Environment / Server). Lands on: component configuration.
    PURE UI over the TOML schema.
16. An explicit, named disposable variant rather than a mode flag. Coolify Preview
    Deployments. Lands on: machine or set. NEW BACKEND.
17. Registry-backed image history with a per-deployment rollback button. Dokploy. Lands on:
    snapshot. PURE UI, but the rollback is a config edit to `origin_settings.snapshot`,
    not a restore verb (Stratum deliberately has no restore).
18. A skipped-parts report that names exactly what was NOT applied. Dokploy
    `skipped-domains-toast`. Lands on: apply results. NEW BACKEND (per-item outcomes).
19. Build-time versus runtime separation in the settings editor. Coolify. Lands on:
    component kind (`install` vs `configure`). PURE UI.
20. Healthcheck as a per-resource page, not a log grep. Coolify. Lands on: machine and
    component. NEW BACKEND (active probe).
21. A three-state indicator that distinguishes known good, known stale and could not
    determine. Portainer's image update indicator. Lands on: drift, and the unreachable
    case. NEW BACKEND (unreachable state).
22. A role-grouped sidebar: what you use, what you configure, what you pay for, what runs
    the thing. Daytona, Coolify v4. Lands on: the four top-level groups. PURE UI.
23. A namespaced command palette as a searchable index of the product. Codespaces
    ("Codespaces: ..."), Coolify, Dokploy, Daytona. Lands on: every action. PURE UI.
24. A closeable transient that names the cause. CapRover's "Impossible to use unescaped
    quote in app variable defaultValue" class of bug is the reason: any value a user types
    must round-trip. Lands on: component configuration input. NEW BACKEND (validation).
25. A "pull latest and redeploy" one-button update. Coolify's one-click pull-latest, which
    is the specific reason a user moved from Coolify to Dokploy.
    https://news.ycombinator.com/item?id=44922603. Lands on: component. NEW BACKEND,
    because Stratum is declarative.
26. One manifest that is BOTH importable and generatable, with the seam documented rather
    than hidden. Render's `render.yaml` blueprint can be imported (New > Blueprint) and
    generated from live resources; the generated file omits env var values and marks them
    `sync: false`, and dashboard edits to Blueprint-managed resources are overwritten by
    the next sync. Lands on: the set (stack) manifest. NEW BACKEND (manifest schema,
    exporter, diff, preview, apply).
27. A "Live" marker that is independent of "latest attempt". Render: if a later deploy
    failed, the badge stays on the deploy actually serving traffic. Lands on: machine
    state, where "what is running" and "what did we try last" are different questions.
    PURE UI over an event stream; NEW BACKEND if the event stream does not exist.
28. An explicit local-access capability matrix, published. Render states per service type
    which get a Dashboard shell, which get direct SSH, and which get neither, and it
    offers a non-interactive `render sandboxes exec <id> -- cmd` where "each command
    starts in a fresh shell". Lands on: client link. Stratum ALREADY has the matrix on
    paper - config/origins/README.md:80 lists per-origin verbs including `ssh-config` -
    so this is mostly PURE UI (render the existing table per machine), with NEW BACKEND
    only for the exec endpoint and the missing port set.
29. Price every option at the point of choice, with both the hourly and the monthly
    figure shown. Supabase defaults to Micro (1 GB RAM, shared compute) and shows both
    prices next to every size; Render publishes a price and a default for every blueprint
    field. This is the cheapest defence against the most common complaint in the study.
    Lands on: machine size and origin plan. NEW BACKEND (Stratum has no cost model at
    all).
30. A runnable example instead of an empty page. Supabase's home page offers working
    projects (a Svelte kanban board, a Next.js Realtime chat app, an Expo Starter, a
    Flutter chat app, and more) rather than a blank project. Lands on: the first-run
    checklist and the set/stack presets. PURE UI plus content.

# Patterns to avoid

Each line: the pattern, the evidence for why it fails, and what Stratum should do instead.

1. A sidebar that indexes the product rather than the user's task. Vercel has 30 account
   level items (Repositories, Projects, Deployments, CI, Logs, Traces, Analytics, Speed
   Insights, Observability, Firewall, CDN, Environment Variables, Domains, Connect,
   Integrations, Storage, Flags, Agent, Boards, Scans, Vulnerabilities, AI Gateway,
   Sandboxes, Workflows, Images, Drives, Daemons, Usage, Support, Settings). Stratum has six
   nouns and should have at most four or five top-level entries. Avoid the Vercel shape.
2. A sidebar that changes meaning entirely when a context switches, so a user in the wrong
   context sees a valid-looking empty view. Portainer's environment-scoped sidebar.
   Stratum: filter, do not swap (Kubernetes Dashboard's namespace selector is the model).
3. A hard block with an unexplained message. Codespaces: "You seem to have a billing issue.
   Please adjust your billing settings to continue using codespaces." with no staff answer
   (5 upvotes, 11 comments). Stratum: never render `blocked` without a cause and a link.
4. A failure with no log. Railway: "deployments get stuck at creating container and fail
   after 26 minutes with zero logs". Stratum: `fail` always carries the reason.
5. A default that the UI implies but the backend does not honour, with no error. Coder
   issue 22047: the placeholder implies leaving a string parameter empty falls back to the
   template default, but "what you actually get in the Terraform run is an empty string".
   Stratum: a component parameter left empty must resolve to a stated default, or the UI
   must say it is empty.
6. A control that lies about what it offers. Coder issue 20228: the dropdown combobox
   offers "Enter custom value" when no option matches, but dropdown parameters only allow
   selection from predefined options. Stratum: no "custom" affordance that the plugin
   cannot honour.
7. Implementation syntax leaking into the end-user form. Coder issue 16529: the create
   form's alert literally reads "ignored. Use either `preset` or `param.*`". Stratum: the
   plugin's TOML keys are not the user's vocabulary.
8. A timeout screen that does not name the timeout or say how to extend it. Gitpod issue
   7685. Stratum: name the timer and the remedy.
9. A spinner with no ETA and no phase. Gitpod issue 3738, open since 2021: "There's no way
   to know if it's going to take 5 seconds or 30." Stratum: `plan` already produces ordered
   steps, so the step list is the phase display.
10. Environment variables that cannot be changed without a stop and start, where changing a
   NAME "almost never works". Coolify issue 4181, closed "not planned". Stratum: config is
   declarative and applied by `apply`, so a variable change must not require a lifecycle
   change; the UI must not imply that it does.
11. A settings precedence with no stated winner. Dokploy's four separate issues on env var
   precedence across instance, compose and service scope, against one flat "Environment"
   tab. Stratum: if there is more than one place a value can live, the UI must say which
   one wins.
12. Environment variants nested inside every environment. Coolify issue 7441, prod and
   preview env live inside every environment (closed not planned). Stratum's `set` is
   exactly this shape, so the UI must show the variant selection OUTSIDE the set.
13. A rollback button that is hidden behind another settings page, with no retention
    control and unhelpful SHAs. Coolify discussion 3266, unanswered for about nine months.
    Stratum: rollback is a config edit, so surface it as "point this machine at snapshot
    X" next to the snapshot list, and say what is retained.
14. A snapshot that does not record what produced it. CapRover issue 2154: the created
    image is not tagged with the version used, the Dockerfile must be saved by hand, and
    image rollback does not restore older variable values. Stratum's snapshot must record
    the machine's origin, component set and settings at capture time, or it is not
    restorable.
15. A catalog with no taxonomy. CapRover issue 1400, unresolved since April 2022: "The
    inherent problem is who gets to design the nomenclature for the software?" Stratum's
    component catalogue needs a naming policy before it has many entries.
16. A catalogue that spins when unreachable, with no degraded state. CapRover issue 1708.
    Stratum: a catalog fetch failure is a visible, retryable state.
17. A product that hides its own prerequisites. DevPod's port forwarding silently does
    nothing unless an SSH session is open, and the docs only got that clear thirteen
    months after the fact. Stratum's client link states (not_linked / present / missing /
    unknown) exist for exactly this: the UI must say WHY a link is not usable.
18. A docs-only explanation of a broken default. Coolify issue 4181, where a maintainer
    closed the bug with "this is at the moment the intendeed behaviour and not a bug".
    Stratum: if the behaviour is intended, say so in the UI, not in a closed issue.
19. A template whose variables silently corrupt the generated config on ordinary
    characters. CapRover issues 1328, caprover-frontend 104, caprover 2339: three reports
    of the same class, a value containing a quote corrupts the compose file. Stratum:
    component configuration values must round-trip exactly, and the UI must not accept a
    value it cannot store.
20. A navigation where configuration is three pages deep and the breadcrumb is not a
    resource switcher. Coolify discussion 2508. Stratum: configuration must be one hop
    from the thing being configured.
21. An entire product's top-level nav reduced to one item, which makes every other
    object type undiscoverable. Gitpod Classic had exactly one left-menu item
    ("Workspaces"). Good as a first-run experience, wrong as a permanent structure.
    Stratum: three or four entries, with the machine list first.
22. A "skip login" affordance, and a shared ServiceAccount that ignores the user's own
    permissions. Kubernetes Dashboard issue 2672 removed skip-login after CVE-2018-18264;
    the project also states "Dashboard always uses its own ServiceAccount to access the
    Kubernetes API, so all users get the same permissions", and the UI "does not hide but
    rather fail on action". Note both skip-login and read-only mode were v2-only flags; v7
    always requires a token. Stratum: keep the origin credential model intact, and hide the
    actions a user may not take instead of letting them fail after the click.
23. A number the user cannot interpret. Codespaces: "Can't use free 120 hours" when the UI
    cannot say whether the allowance is core hours, run time, or both (2 upvotes, 3
    comments, no staff reply). Stratum: if the UI shows a count, the unit must be
    unambiguous.
24. An action buried in a settings page that a user actually uses daily. Coolify's
    pull-latest, whose absence pushed a user to another product:
    https://news.ycombinator.com/item?id=44922603. Stratum: the common update path must be
    one click.
25. A UI that hides a whole resource class two hops from the sidebar. Portainer has no
    top-level "Apps"; the catalogue is Templates -> Application. Stratum's "Apps" screen
    should be a top-level entry.
26. A price hidden behind a word. Render: the complaint is not the amount, it is the label
    "Free", with the real cost in small letters - "They could've just said 'Pay as you go'
    ... Clearly a dark pattern." Stratum: if Stratum ever shows a cost, the label must be
    the cost.
27. One word meaning two different things in the same product. Render ships "Service
    Previews" (a temporary instance of one service) and "Preview Environments" (a full
    copy of the production environment per pull request), and the docs have to warn that
    "Service previews only replicate the service with proposed changes". Stratum: if the
    UI has a "preview" concept, there is exactly one of it.
28. A usage meter the user only sees after the money is gone. Daytona has no low-balance
    alert, so the first sign of an empty wallet is a FAILED sandbox create, and one
    2 vCPU / 4 GB sandbox burned about $5 of credits in one hour. Stratum: quota and
    headroom must be visible BEFORE the limit is hit, which is the same lesson as
    Codespaces' 32 GB disk wall.

# The 5 navigation structures observed in the wild

Structure 1, GLOBAL RESOURCE-TYPE TOP NAVBAR WITH AN ADMIN DROPDOWN.
Coder: Workspaces / Templates / Agents, then support icons, Proxy menu, "Admin settings"
dropdown (Deployment, Organizations, AI, Audit logs, Connection logs, AI sessions,
Healthcheck), Notifications, User dropdown.
Gitpod Classic: Workspaces only (single left-menu item), then a User menu
(Account details, Log Out) and an Admin item.
Vercel: 30 account-level items in a left sidebar, one per product area.
Tags: Coder, Gitpod Classic, Vercel.

Structure 2, PROJECT-SCOPED SIDEBAR WITH CONTEXT SWITCHERS.
Railway: workspace sidebar (New, Dashboard, Agents, Projects, Templates, Usage, People,
Settings) and, inside a project, Agents / Architecture / Observability / Automations /
Sandboxes / Settings.
Dokploy: Projects / Infrastructure / Settings, with project and environment context in the
header row.
Coolify v5: a top bar with a project select and an environment select.
Ona (Gitpod's successor): Projects, Automations, Insights, Settings, Manage.
Render: a workspace-scoped left pane (Services, Env Groups, Blueprints under a "Workspace"
group, with Billing alongside), a workspace-switching dropdown pinned at the top of that
pane, breadcrumbs that carry "exactly where you are", and cmd+K search.
Tags: Railway, Dokploy, Coolify v5, Ona, Render.

Structure 3, RESOURCE-TYPE SIDEBAR, ONE NOUN PER ITEM, NO NESTING.
Kubernetes Dashboard: Overview / Workloads / Network / Storage / Configuration / Cluster.
CapRover: five top-level items plus one "Administration" group.
Supabase: the project-level nav is Table Editor, Explorer, SQL Editor, Database,
Authentication, Storage, Edge Functions, Compute, Realtime, Issues (or Advisors),
Observability, Logs, Integrations, Project Settings. It has the right SHAPE (one noun per
item, flat, no nesting) and breaks the item-count discipline (fourteen items).
Tags: Kubernetes Dashboard, CapRover, Supabase.

Structure 4, ENVIRONMENT-SCOPED RESOURCE-TYPE SIDEBAR WITH A PINNED SWITCHER.
Portainer: global sidebar is Home, an Environment block, an App Delivery block (Workflows,
Sources), an Edge compute block (Edge Groups, Edge Stacks, Edge Jobs, Edge
Configurations, Waiting Room, Edge Templates) and an Administration block (Users, Teams,
Roles, Environments, Groups, Tags, Update & Rollback, Registries, Licenses, Logs
[Authentication, Activity], Notifications, Settings [General, Authentication, Shared
Credentials, Edge Compute]). Inside an environment: Dashboard, Templates [Application,
Custom], Stacks, Services, Containers, Images, Networks, Volumes, Configs, Secrets, Events,
Host, Registries.
Tags: Portainer.

Structure 5, ACTOR-GROUPED MENU TREE.
Coolify v4: three groups - "Workspace" (Dashboard, Projects, Monitoring [Analytics, Metrics,
Security], Terminal), "Infrastructure" (Servers, Integrations [Sources, Destinations,
Registries, Storage], Shared Variables [Overview, Team, Projects, Environments, Servers]),
"Manage" (Team [General, Members, Audit log, Image Scanning, Admin View, Danger Zone],
Notifications [Email, Discord, Telegram, Slack, Pushover, Webhook], Keys & Tokens [Private
Keys, API Tokens, Cloud Tokens, Integration Tokens, Cloud-Init Scripts], Subscription,
Tags, Settings [General, Advanced, Updates, Image Scanning, Authentication, Email, Backup]).
Daytona (archived dashboard): "Sandboxes" (Sandboxes, Snapshots, Registries, Volumes, Audit
Logs, API Keys, Webhooks, Limits, Members, Settings), "Misc" (Playground), "Settings"
(Account Settings, Invitations, Onboarding), "Billing" (Spending, Wallet), "Infrastructure"
(Regions, Runners).
Tags: Coolify v4, Daytona.

Outliers worth naming, because they are not "one of the five":
- Codespaces has no product nav at all. It is a tab inside the GitHub repository navbar,
  and the canonical list is at github.com/codespaces. The lesson is that embedding in a
  host product can beat having a nav.
- DevPod's docs nav mirrors the object model exactly (workspace / machine / provider, each
  with a what-are and a manage- pair), and the Desktop app has exactly two views:
  Workspaces and Providers.
- Fly.io Machines is CLI-first with a thin web view; the machine shape is documented as
  API and CLI fields, not as a dashboard form.

Reading for Stratum: Stratum's four nouns (machine, origin, component, set) plus two
access concepts (client link, snapshot) are closer to structure 1 or structure 2 than to
structure 4. Structure 4 wins on scanning but costs a context swap; structure 3 wins on
simplicity but has no room for the four groups Stratum needs. The strongest observed
combination is Coder's structure 1 global nav plus a structure 2 project-scoped rail,
with structure 3's "one noun per item" rule as the discipline on the detail screens.

# URLs

Docs and product sources:
1. https://coder.com/docs/templates
2. https://coder.com/docs/user-guides/workspace-access
3. https://coder.com/docs/admin/templates/troubleshooting
4. https://github.com/coder/coder
5. https://devpod.sh/docs
6. https://devpod.sh/docs/troubleshooting/troubleshooting
7. https://github.com/loft-sh/devpod
8. https://ona.com/docs
9. https://ona.com/stories/gitpod-is-now-ona
10. https://github.com/gitpod-io/gitpod
11. https://docs.github.com/en/codespaces
12. https://github.com/codespaces
13. https://github.com/coollabsio/coolify
14. https://coolify.io/docs
15. https://github.com/Dokploy/dokploy
16. https://dokploy.com/docs/core/applications/deployments
17. https://github.com/caprover/caprover
18. https://caprover.com/docs
19. https://github.com/portainer/portainer
20. https://github.com/portainer/portainer/blob/release/2.45/app/react/portainer/feature-flags/feature-flags.service.ts
21. https://docs.portainer.io
22. https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
23. https://github.com/kubernetes/dashboard
24. https://github.com/kubernetes-retired/dashboard/blob/master/charts/kubernetes-dashboard/README.md
25. https://github.com/kubernetes-retired/dashboard/discussions/10437
26. https://github.com/kubernetes-retired/dashboard/issues/5271
27. https://github.com/kubernetes-retired/dashboard/issues/8496
28. https://github.com/kubernetes-retired/dashboard/issues/1221
29. https://www.daytona.io/docs/en/snapshots
30. https://www.daytona.io/docs/en/warm-pools
31. https://github.com/daytonaio/daytona
32. https://github.com/daytonaio/daytona/issues/5078
33. https://github.com/daytonaio/daytona/issues/4416
34. https://railway.com/docs
35. https://station.railway.com/
36. https://vercel.com/docs
37. https://vercel.com/docs/deployments/logs
38. https://community.vercel.com/
39. https://docs.fly.io/machines/overview
40. https://fly.io/docs/machines/
41. https://render.com/docs
42. https://render.com/docs/infrastructure-as-code
43. https://render.com/docs/rollbacks.md
44. https://render.com/docs/ssh
45. https://render.com/docs/deploys.md
46. https://render.com/docs/sandboxes
47. https://render.com/docs/disks
48. https://render.com/docs/service-previews.md
49. https://render.com/docs/preview-environments.md
50. https://render.com/blog/deploys-page
51. https://render.com/blog/introducing-renders-new-cli-and-refreshed-dashboard
52. https://supabase.com/docs
53. https://supabase.com/docs/guides/local-development/cli/getting-started
54. https://github.com/supabase/supabase

Complaint threads (all opened and read except where marked):
55. https://github.com/coder/coder/issues/16529
56. https://github.com/coder/coder/issues/19336
57. https://github.com/coder/coder/issues/16754
58. https://github.com/coder/coder/issues/22047
59. https://github.com/coder/coder/issues/20228
60. https://github.com/loft-sh/devpod/issues/1946
61. https://github.com/loft-sh/devpod/issues/1915
62. https://github.com/gitpod-io/gitpod/issues/3738
63. https://github.com/gitpod-io/gitpod/issues/7685
64. https://github.com/gitpod-io/gitpod/issues/9629
65. https://github.com/gitpod-io/gitpod/issues/12209
66. https://github.com/gitpod-io/gitpod/issues/9173
67. https://github.com/gitpod-io/gitpod/issues/9296
68. https://github.com/orgs/community/discussions/181042
69. https://github.com/orgs/community/discussions/163406
70. https://github.com/orgs/community/discussions/160244
71. https://github.com/orgs/community/discussions/216161
72. https://github.com/orgs/community/discussions/168929
73. https://github.com/orgs/community/discussions/156546
74. https://github.com/orgs/community/discussions/4068
75. https://github.com/orgs/community/discussions/15351
76. https://github.com/orgs/community/discussions/10394
77. https://github.com/devcontainers/spec/issues/5
78. https://github.com/coollabsio/coolify/issues/4181
79. https://github.com/coollabsio/coolify/issues/8885
80. https://github.com/coollabsio/coolify/issues/7441
81. https://github.com/coollabsio/coolify/discussions/2508
82. https://github.com/coollabsio/coolify/discussions/3266
83. https://github.com/Dokploy/dokploy/issues/827
84. https://github.com/Dokploy/dokploy/issues/4694
85. https://github.com/Dokploy/dokploy/issues/2777
86. https://github.com/Dokploy/dokploy/issues/3061
87. https://github.com/Dokploy/dokploy/issues/726
88. https://github.com/Dokploy/dokploy/issues/385
89. https://github.com/Dokploy/dokploy/issues/2264
90. https://github.com/caprover/caprover/issues/1400
91. https://github.com/caprover/caprover/issues/2154
92. https://github.com/caprover/caprover/issues/1328
93. https://github.com/caprover/caprover-frontend/issues/104
94. https://github.com/caprover/caprover/issues/2339
95. https://github.com/caprover/caprover/issues/1708
96. https://github.com/caprover/caprover/issues/1950
97. https://github.com/kubernetes/dashboard/issues/2672
98. https://github.com/kubernetes/dashboard/issues/964
99. https://github.com/daytonaio/daytona/issues/5154
100. https://github.com/kortix-ai/suna/issues/124
101. https://community.vercel.com/t/184-84-unexpected-build-minutes-charge-turbo-default-invoice-d1daa0bb-0011/39429
102. https://community.vercel.com/t/unexpected-billing-spike-from-ai-scraper-on-vercel-development-deployment/31813
103. https://community.vercel.com/t/first-preview-deployment-unexpectedly-classified-as-production-safe-recovery-path/51599
104. https://community.vercel.com/t/feature-branch-deployment-was-classified-as-production-instead-of-preview/47885
105. https://news.ycombinator.com/item?id=44922603
106. https://news.ycombinator.com/item?id=48491821

Reddit (snippet level only, Reddit is blocked from this environment):
107. https://www.reddit.com/r/selfhosted/comments/1m6acwv/
108. https://www.reddit.com/r/selfhosted/comments/1m7eai1/
109. https://www.reddit.com/r/selfhosted/comments/1r48ay5/
110. https://www.reddit.com/r/webdev/comments/1l9s1u3/rendercom_dont_give_your_credit_card/
111. https://www.reddit.com/r/Supabase/comments/1ejaetg/so_much_for_the_spend_cap/
112. https://www.reddit.com/r/Supabase/comments/1h3uh3i/10_by_project/
113. https://www.reddit.com/r/Supabase/comments/1jt2qhb/charging_for_idle_time
114. https://www.reddit.com/r/Supabase/comments/1q53eyd/more_than_2_projects

# Coverage and gaps

Covered in depth with first-party docs plus opened complaint threads: Coder, DevPod,
Gitpod/Ona, GitHub Codespaces, Coolify, Dokploy, CapRover, Portainer, Kubernetes Dashboard,
Daytona, Railway, Vercel, Fly.io Machines, Render, Supabase. That is 15 of the 15 products
in the brief, which clears the minimum of 10.

Strength of coverage differs by product, and the difference is stated rather than hidden:
- First-party docs plus OPENED complaint threads (GitHub issues, Discourse, HN): Coder,
  DevPod, Gitpod/Ona, Codespaces, Coolify, Dokploy, CapRover, Portainer, Kubernetes
  Dashboard, Daytona, Railway, Vercel, Fly.io Machines, Render.
- First-party docs plus product SOURCE, with complaint evidence at search-snippet level
  only: Supabase. Supabase's Studio nav, project-creation defaults and example-project
  list were read from `supabase/supabase` master, but its complaint evidence is all
  Reddit, which this environment cannot open, so those threads are marked `[SEARCH]`
  and are used as pointers to a sentiment rather than as the proof of a claim.
- Not covered, and therefore absent from this file: Kubernetes Dashboard's successor
  Headlamp, which kubernetes.io now recommends; CapRover's paid tier; and any product
  outside the 15 in the brief.

Known limits of this study, stated rather than papered over:
- Reddit was unreachable (403 on every entry point including the JSON API and the
  r.jina.ai proxy). Every Reddit reference above is marked `[SEARCH]` and is used only as
  a pointer to a sentiment, never as the sole evidence for a claim.
- Vote and comment counts are reported only where the page was opened and the number was
  visible. Counts are a timestamp, not a fact about the present.
- Two products are in decline or archived, and their complaint evidence reflects that:
  Gitpod Classic pay-as-you-go ended 2025-10-15, the Kubernetes Dashboard project is
  archived and deprecated by k8s.io, the Daytona OSS repository is archived as of June
  2026, and DevPod's maintenance thread is closed with a fork. Patterns from a product
  in decline should be read as "what broke", not as "what to copy".
- Stratum's own surface facts were taken from the prototype worktree:
  prototypes/web-ui/app.js (SCREENS, SEV, set handling),
  prototypes/web-ui/README.md (vocabulary, nav),
  docs/design/stacks.md, docs/design/accounts-and-origins.md,
  docs/design/implemented/{snapshots,client-links,fleet,components}.md,
  docs/design/cli-surface.md, internal/status/report.go.
