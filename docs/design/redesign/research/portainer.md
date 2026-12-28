# Portainer UX research evidence (competitive teardown)

Scope: Portainer container management UI, Community Edition (CE) and Business Edition (BE).
Evidence basis: first-party docs (docs.portainer.io), first-party product pages, and the
first-party source repo github.com/portainer/portainer (default branch release/2.45, last
push 2026-12-22) plus github.com/portainer/portainer-docs (branch 2.45).

Terms used below:
- "react nav" = the new React sidebar in app/react/sidebar/*.tsx in portainer/portainer.
- "2.45" = the current release branch of portainer/portainer.

-------------------------------------------------------------------------------
## 1. ACTUAL TOP-LEVEL NAVIGATION ITEMS

Source of truth: app/react/sidebar/Sidebar.tsx:64-84 (the single <ul> of top-level
SidebarItems), plus the per-platform sidebars it renders.

Top level, in render order (app/react/sidebar/Sidebar.tsx:65-82):
- Home                    (Sidebar.tsx:65-70, to portainer.home)
- (Environment block)     (Sidebar.tsx:72 -> EnvironmentSidebar.tsx)
- (App Delivery block)    (Sidebar.tsx:74 -> AppDeliverySidebar.tsx)
- (Edge compute block)    (Sidebar.tsx:76, admins only -> EdgeComputeSidebar.tsx)
- (Administration block)  (Sidebar.tsx:78 -> SettingsSidebar.tsx)

App Delivery section title, exactly as labeled (app/react/sidebar/AppDeliverySidebar.tsx:8-22):
- Workflows               (to portainer.gitops.workflows)
- Sources                 (to portainer.gitops.sources)

Edge compute section title, exactly as labeled (app/react/sidebar/EdgeComputeSidebar.tsx:21-62):
- Edge Groups
- Edge Stacks
- Edge Jobs
- Edge Configurations      (BE only, EdgeComputeSidebar.tsx:40-47)
- Waiting Room            (BE only, and only when TrustOnFirstConnect is off, lines 48-55)
- Edge Templates          (parent menu)

Administration section title "Administration" (app/react/sidebar/SettingsSidebar.tsx:38),
with these labeled parents and items:
- User-related            (SettingsSidebar.tsx:41)
  - Users                 (:50)
  - Teams                 (:56)
  - Roles                 (:64, isPureAdmin only, BE RBAC_ROLES)
- Environment-related     (SettingsSidebar.tsx:74)
  - Environments          (:88)
  - Groups                (:97)
  - Tags                  (:103)
  - Update & Rollback     (:238, BE + Edge Compute only)
- Registries              (:111)
- Licenses                (:120, BE only)
- Logs                    (:127)
  - Authentication        (:137)
  - Activity              (:144, BE ACTIVITY_AUDIT)
- Notifications           (:166)
- Settings                (:172)
  - General               (:179)
  - Authentication        (:191)
  - Shared Credentials    (:199)
  - Edge Compute          (:207)

Environment-scoped sidebar for Docker/Swarm/Podman (app/react/sidebar/DockerSidebar.tsx):
- Dashboard               (:72-76, DashboardLink)
- Templates               (:77-100, parent)
  - Application           (:86)
  - Custom                (:94)
- Stacks                  (:102-110, hidden for non-admin unless allowStackManagementForRegularUsers)
- Services                (:112-120, Swarm manager only)
- Containers              (:122-128)
- Images                  (:130-136)
- Networks                (:138-144)
- Volumes                 (:146-152)
- Configs                 (:154-162, Swarm manager and Docker API >= 1.3)
- Secrets                 (:164-172, Swarm manager and Docker API >= 1.25)
- Events                  (:174-182, non-Swarm and environment admin only)
- Host                    (:184-200; label switches to "Swarm" when the target is a Swarm manager, :49-61)

Environment-scoped sidebar for Kubernetes (app/react/sidebar/KubernetesSidebar/KubernetesSidebar.tsx):
- Dashboard, Custom Templates (:40-43), Namespaces (:48-51), Applications (:56-60),
- Networking (parent) -> Services (:74-76), Ingresses (:82-84)
- ConfigMaps & Secrets (:91-94)
- Volumes (:99-102)
- More Resources (parent) -> Cron Jobs & Jobs (:123-125), Service Accounts (:135-137),
  Cluster Roles (:142-144), Roles (:149-150)
- Cluster (parent) -> Details (:167-176), Setup (:183-189), Security constraints,
  Registries

Azure environment sidebar (app/react/sidebar/AzureSidebar/AzureSidebar.tsx:21-24):
- Container instances

Community Edition vs Business Edition differences visible in the nav itself:
- CE users see an "Upgrade to Business Edition" banner at the top of the sidebar
  (app/react/sidebar/Sidebar.tsx:46, UpgradeBEBannerWrapper). This is the single most
  reacted-to complaint in the tracker: issue 8452 (221 reactions, 129 comments).
- Licenses, Edge Configurations, Waiting Room, Roles, Activity log, Update & Rollback are
  BE-only items rendered conditionally.

Edition gating is driven by one table, app/react/portainer/feature-flags/feature-flags.service.ts
(init() builds a Record<FeatureId, Edition>, then selectShow() returns VISIBLE, LIMITED_BE
or HIDDEN). BE-only flags observed: K8S_RESOURCE_POOL_LB_QUOTA, K8S_RESOURCE_POOL_STORAGE_QUOTA,
K8S_CREATE_FROM_KUBECONFIG, KAAS_PROVISIONING, K8SINSTALL, KUBESOLO, ACTIVITY_AUDIT,
EXTERNAL_AUTH_LDAP, HIDE_INTERNAL_AUTH, HIDE_INTERNAL_AUTHENTICATION_PROMPT, K8S_SETUP_DEFAULT,
RBAC_ROLES, REGISTRY_MANAGEMENT, S3_BACKUP_SETTING, S3_RESTORE, TEAM_MEMBERSHIP,
FORCE_REDEPLOYMENT, HIDE_AUTO_UPDATE_WINDOW, IMAGE_UP_TO_DATE_INDICATOR, STACK_PULL_IMAGE,
STACK_WEBHOOK, CONTAINER_WEBHOOK, POD_SECURITY_POLICY_CONSTRAINT, HIDE_DOCKER_HUB_ANONYMOUS,
CUSTOM_LOGIN_BANNER, K8S_EDIT_YAML, ENFORCE_DEPLOYMENT_OPTIONS, K8S_ADM_ONLY_USR_INGRESS_DEPLY,
K8S_ADM_ONLY_SECRETS, K8S_ROLLING_RESTART, K8S_ANNOTATIONS, CA_FILE,
K8S_REQUIRE_NOTE_ON_APPLICATIONS.

-------------------------------------------------------------------------------
## 2. NAVIGATION STRUCTURE / IA

Two-level model: fleet level (Home + administration) and environment level (per-platform
resource pages). There is no separate "Environments" index page in the sidebar other than
the admin list at SettingsSidebar.tsx:88.

Home (docs.portainer.io/user/home, source portainer-docs user/home/README.md):
- "The Home page is the first page you will see after logging into Portainer."
- Grouped, card-based view of environments with at-a-glance health and performance metrics.
- Header bar above the list shows a live fleet breakdown by health, calling out
  unassigned environments; clicking a segment filters the list.
- Sort by Age (default), filter by Group, Platform or Health; search by name.
- Each environment is a card showing: Containers count (Docker), Nodes count (K8s/Swarm),
  GPU usage (K8s), CPU and memory usage (all), and a Status badge that shows
  "Up/Down" for standard agents and "Heartbeat/Down" for Edge agents.
- Click a card to open the environment; pencil icon edits connection config; cog goes to
  that environment's settings page.
- Kubeconfig can be downloaded as a combined file from this panel.

Environment selector (app/react/sidebar/EnvironmentSidebar.tsx):
- Lives in the sidebar as a titled block "Environment:" (EnvironmentSidebar.tsx:43-49).
- Empty state is explicit: "Environment: / None selected" (lines 43-49).
- When an environment is active the block shows the environment name and a
  "Clear environment" control (title attribute, EnvironmentSidebar.tsx:149).
- The same component then renders the platform sidebar (Docker / Kubernetes / Azure),
  so "which platform am I in" and "which environment am I in" are one control.
- Environment admin actions live on the card (pencil = connection config, cog = env settings).

Where things belong:
- Templates (Application / Custom) and Stacks sit at the same level as Containers and
  Images, i.e. inside one environment.
- Template = the install shape (what to run, with pre-filled values). Stack = a live
  deployed group of services. Container = a runnable instance of an image. The UI does
  not group Templates and Stacks under a single "Apps" heading; "Application" is only the
  name of one sub-tab of Templates.
- Administration owns cross-environment concerns: Environments, Groups, Tags, Registries,
  Licenses, Logs, Notifications, Settings.

Terminology drift is visible in the code, not just the copy:
- The UI label is "Environments" (SettingsSidebar.tsx:88) but every route and query
  parameter is still endpoint-based: to="portainer.endpoints", includePaths
  ['portainer.wizard.endpoints'], and params={{ endpointId: environmentId }} throughout
  DockerSidebar.tsx, KubernetesSidebar.tsx, AzureSidebar.tsx.

-------------------------------------------------------------------------------
## 3. ONBOARDING

First run: create the admin account, then Home is the first page after login
(portainer-docs user/home/README.md line 4).

Adding an environment (docs.portainer.io/admin/environments/add):
- "Connect to existing": Docker Standalone, Docker Swarm, Podman, Kubernetes, Azure ACI.
- "Set up new": "KubeSolo (Edge)" and "Create a Kubernetes cluster".
- "Also available": add via Portainer API.

Docker Standalone connection methods (portainer-docs admin/environments/add/docker/README.md):
- "you can install the Portainer Agent on the Docker Standalone host and connect via the
  agent, you can connect directly to the Docker API or the Docker socket, or you can
  deploy the Portainer Edge Agent in standard or async mode."
- Requirements: latest Docker installed and working; sudo, root or Administrator access;
  Docker running as root on Linux or Administrator on Windows; rootless Docker has
  limitations and needs extra configuration.

Socket wizard (portainer-docs admin/environments/add/docker/socket.md):
- Step 1: select Docker Standalone, then "Start Wizard".
- Step 2: "Under More options, select the Socket option and your platform."
- Step 3: "Connect" (green button), then "Continue" to the environment overview.
- Step 4: "Close" the wizard.
- Advanced options are hidden behind "More options"; the default is the local socket.

Agent wizard (portainer-docs admin/environments/add/docker/agent.md):
- Same shape: environment name, agent IP, port 9001, "Connect" then "Continue" then "Close".
- Requirements: port 9001 reachable from the Portainer Server; the agent "does not support
  connecting to the Docker engine via TCP"; SELinux must be disabled or --privileged used;
  the agent assumes no custom AGENT_SECRET unless you set the same value on server and agent.
- The doc labels the traditional agent a legacy option: "Installing Portainer Agent on
  Docker Standalone is a legacy option that does not support edge features or policy
  management. For most use cases, the Edge Agent is recommended."

Kubernetes (portainer-docs admin/environments/add/kubernetes/README.md):
- Options are in-cluster, agent-based, and edge-agent based, each with its own wizard.

Terminology the product uses for the wizard:
- The current docs use "environment" everywhere, "Portainer Agent" and "Portainer Edge
  Agent" for the two agent flavours, and "local environment" for the socket case.
- "endpoint" is legacy. It survives in the UI in one visible place, the route names
  portainer.endpoints and portainer.wizard.endpoints, and in the legacy API
  (/api/endpoints). Docs mention it only in older pages.
- "edge agent" is used in the API and settings (EnableEdgeComputeFeatures,
  TrustOnFirstConnect) and in the upgrade path doc "Upgrading Agent-only deployments".

How many steps / defaults:
- The wizard is 4 screens for Docker (select type -> configure -> connect -> overview/close).
- Defaults Portainer supplies: the local Docker socket path for "Local environment";
  TLS off by default for the API path; "By default, all configured registries are used"
  for stack deployment; "Force redeployment" off by default for Git stacks; the server
  listens on 9443 (HTTPS) by default since CE 2.9 / BE 2.10.
- Defaults Portainer does NOT supply: the environment name, the stack name, the image tag,
  the choice of connection method, and the choice of app/template. The user must type a
  name for the environment before the wizard will proceed.

Edge agent onboarding (BE + Edge Compute):
- Edge Agent connects outbound to the Portainer Server, so no inbound port is needed.
- TrustOnFirstConnect (BE) removes the manual trust step. When it is off, BE surfaces a
  "Waiting Room" screen where an admin approves a device before it is managed
  (EdgeComputeSidebar.tsx:48-55).

-------------------------------------------------------------------------------
## 4. GLOSSARY OF THE PRODUCT'S OWN WORDS

- Environment: a Docker/Swarm/Podman/Kubernetes/Azure target managed by one Portainer
  Server. Legacy API name: endpoint. Admin list lives at portainer.endpoints.
- Portainer Agent: container on the target host, port 9001, that lets the Portainer
  Server see the node's resources. The traditional agent is server-initiated, so each
  agent must expose a listening port reachable by the server. Docs now label it a
  legacy option that "does not support edge features or policy management".
- Portainer Edge Agent: same image family, but the agent dials out to the server. Unlocks
  Edge Stacks, Edge Jobs, Edge Configurations, agent updates and policy management.
  Ships in "Standard" and "Async" modes.
- Edge Compute: the feature set (Edge Groups, Edge Stacks, Edge Jobs, Edge
  Configurations, Edge Templates) gated by the EnableEdgeComputeFeatures setting.
- Edge Stack: a stack deployed through an Edge environment, i.e. the edge variant of a
  stack, managed from Edge Stacks rather than Stacks.
- Stack: "a collection of services, usually related to one application or usage."
  The WordPress example (nginx + MySQL) is the doc's own. Source enum
  app/react/common/stacks/types.ts:13-24: StackType.DockerSwarm = 1, DockerCompose = 2,
  Kubernetes = 3.
- Custom template: user-authored template. Fields per
  portainer-docs user/docker/templates/custom.md: Title, Description, Note, Logo (URL),
  Platform (Linux | Windows), Type (Standalone / Podman | Swarm), then a build method:
  web editor, upload a docker-compose.yml, or pull from a Git repository.
- App template / Application template: "a preset for deploying a container or a 'stack of
  containers' using predefined configuration" that "still allows you to customize the
  configuration (for example, environment variables)". Portainer ships a pre-built set and
  lets you replace it with your own.
- Container: "a runnable instance of an image."
- Image, Volume, Network, Config, Secret: Docker primitives, each with a dedicated
  sidebar item and list view.
- Resource control: Portainer's own name for the RBAC record that attaches users, teams
  or roles to a Docker/Kubernetes resource so access can be granted or denied.
  Source: pkg/authorization/access_control.go, app/react/portainer/access-control/types.ts
  (ResourceControlResponse is imported into the stack types).
- "Pull and redeploy": the Git-stack action that pulls the latest commit and redeploys.
  Paired toggle: "Re-pull image and redeploy" forces Docker to pull fresh images even if a
  local copy exists. The docs warn the update "may result in service interruption".
  Note this is BE-gated in the UI (FeatureId.STACK_PULL_IMAGE).
- "Force redeployment": a Git-stack toggle that overrides local changes "even if there has
  been no update to the stack in Git". BE-gated (FeatureId.FORCE_REDEPLOYMENT).
- "Recreate": container-level action that rebuilds a container from its stored config.
  Stack-level equivalent is "Update the stack" / "Pull and redeploy".
- "Update image" / image up-to-date indicator: per-container and per-stack column that
  compares local images with the registry. Green tick = up to date, orange cross = newer
  registry image exists, grey hyphen = Portainer could not determine. BE-gated
  (FeatureId.IMAGE_UP_TO_DATE_INDICATOR).
- Webhook: a generated URL per stack or per container that triggers a redeploy on an
  inbound call. BE-gated (FeatureId.STACK_WEBHOOK, FeatureId.CONTAINER_WEBHOOK).
- Workflow (BE, App Delivery): "a single view of all Docker, Edge, and Kubernetes
  workloads deployed from a Git repository".
- Source (BE, App Delivery): a configured Git repository with credentials.
- CE vs BE feature gates: a single table of FeatureId -> Edition in
  app/react/portainer/feature-flags/feature-flags.service.ts. selectShow() returns
  VISIBLE, LIMITED_BE (show but locked) or HIDDEN. There is no third concept of "trial".

-------------------------------------------------------------------------------
## 5. SEPARATING "INSTALL AN APP" FROM "CONFIGURE AN APP"

Install (pick something pre-shaped):
- Templates > Application: the shipped catalog plus any templates you published.
  Supports both single containers and stacks of containers
  (portainer-docs user/docker/templates/application.md).
- Templates > Custom: your own saved templates. Same shape, but authored by you.

Configure (bring your own definition):
- Stacks. Four add paths (portainer-docs user/docker/stacks/add.md):
  1. Web editor: type Docker Compose inline.
  2. Upload: upload a stack.yml / Compose file.
  3. Git repository: point at a Compose file in Git.
  4. Custom template: deploy from a previously created custom stack template.
- Stack form fields: stack name, optional stack webhook, environment variables (typed one
  by one or via "Load variables from .env file"), registry selection ("By default, all
  configured registries are used"). Compose references vars as environment: VAR: ${VAR} or
  via env_file: stack.env (stack.env is not supported on Swarm).
- Git stack extras: pick a preconfigured source or create one, repository reference,
  compose path, additional paths (multiple -f), GitOps updates by Polling (with fetch
  interval) or Webhook (generated URL), "Re-pull image", "Force redeployment",
  "Enable relative path volumes" (BE only).

Env vars live in three different places, which is the main source of confusion:
- Per container: on the container create/edit form.
- Per stack: the "Environment variables" section of the stack Editor tab, and on the
  Git stack "Edit stack settings" page.
- Per template: on the template form, applied at deploy time.
- There is a dedicated FAQ for .env vs stack.env behaviour
  (portainer-docs faqs/troubleshooting/stacks-deployments-and-updates/
  environment-variable-management-in-docker-.env-vs.-stack.env.md).

Creating a template from a live stack (portainer-docs user/docker/stacks/template.md):
"From the menu select Stacks, select the already-deployed stack, then click Create
template from stack." This is the install -> configure -> re-install loop.

Edge stacks: a separate top-level concept under Edge compute > Edge Stacks. Deploys to
Edge environments, supports the same Git-origin idea plus edge-specific async behaviour.
Known issue documented: "edge stacks do not support authenticating to deploy applications
from private registries" (faqs/known-issues).

Settings / Backup: administration-level, BE only. The feature flags S3_BACKUP_SETTING and
S3_RESTORE gate it, and the docs say to "take a backup of your Portainer instance before
updating" (docs.portainer.io/start/upgrade). Backup is instance-wide, not per app.

GitOps (BE) vs manual stack edit:
- GitOps in Portainer BE has two surfaces.
  1. Per stack: the Git stack form itself. The stack is bound to a repo; Portainer pulls
     the compose file, and can poll or receive a webhook. "Edit stack settings" edits the
     repo binding, the GitOps options and env vars. The Editor tab is NOT available for
     Git stacks.
  2. Fleet level: App Delivery > Sources and App Delivery > Workflows. Sources hold Git
     repo credentials; Workflows aggregate every Docker, Edge and Kubernetes workload
     deployed from Git into one list with a status vocabulary: Error, Syncing, Healthy,
     Paused, Unknown. "When in error state, a reason for the error will be displayed in
     the workflow card."
- The manual path is the stack Web Editor tab. It is mutually exclusive with Git: docs
  offer "Detach from Git", which "lets you edit the stack directly in Portainer, but
  permanently removes Git updates" and "cannot be reversed". Detaching downloads only the
  main compose file; additional compose files and .env files are not downloaded.
- GitOps sync status is visible only in the Workflows view (BE). A plain Docker stack
  list does not show a sync state per row.
- Known bug: issue 13258, "2.44.0: stacks API accepts AutoUpdate.Interval but never writes
  Source.Interval - GitOps polling silently disabled while responses show it configured"
  (open). The UI shows polling as configured while polling never runs.

-------------------------------------------------------------------------------
## 6. PERSISTENT VS TEMPORARY / EPHEMERAL

- Containers: transient runnable instances of an image. They are the only object in
  Portainer with an explicitly temporary character, and Portainer still gives them a
  durable config record (you can edit, duplicate, recreate, inspect them after exit).
- Stacks: persistent objects with a lifecycle. Source
  app/react/common/stacks/types.ts:28-33: enum StackStatus { Active = 1, Inactive,
  Deploying, Error }. A stack that is "Inactive" still exists in the list with its env
  vars, its webhook and its version history.
- Apps (templates): templates are persistent reusable definitions; the deployed result is
  a container or a stack. Creating a template from a deployed stack is the mechanism that
  turns a running thing into a re-usable install shape.
- Volumes: first-class sidebar item, and "Browse a volume" lets you see the contents
  (portainer-docs user/docker/volumes). Bind mounts appear on the container form and
  under "Attach a volume to a container".
- Persistent data surfacing rules:
  - Named volumes are listed under Volumes; the container form offers "Attach a volume
    to a container".
  - Bind mounts are paths on the host; there is no inventory of "which volumes are used
    by what" beyond per-container inspection.
  - "Enable relative path volumes" is a BE-only Git-stack option that makes relative
    bind mounts resolve to a local filesystem path (Standalone/Podman) or a network
    filesystem path (Swarm), with the path required to be writable on all Swarm nodes.
    That is the closest Portainer comes to a persistent-data contract.
  - Stack teardown can orphan data: deleting an environment leaves "orphaned stacks"
    that must be re-associated (portainer-docs user/docker/stacks/README.md, and the
    FAQ how-do-i-recover-orphaned-stacks-from-a-previously-deleted-environment).
- NOT FOUND: Portainer has no ephemeral / preview / scratch / throwaway / dry-run
  concept. There is no "preview environment", no one-shot container, no temporary
  workspace. The nearest adjacent concepts are "External stack" (a stack Portainer does
  not manage but can display) and orphaned stacks (stacks whose environment was deleted).
  The stack "Version" dropdown is a history of compose file versions, not a preview.

-------------------------------------------------------------------------------
## 7. OPERATIONAL STATUS AND FAILED INSTALLS

Status data model (app/react/common/stacks/types.ts:28-37):
  enum StackStatus { Active = 1, Inactive, Deploying, Error }
  interface StackDeploymentStatus { Status: StackStatus; Time: number; Message?: string; }
The Message field exists, so a failure reason can be carried by the API.

Stacks list (app/react/docker/stacks/ListView/StacksDatatable/columns/name.tsx):
- Filter menu titled "Filter by activity" with options "Active Stacks", "Inactive Stacks"
  and more.
- Columns include "Images up to date" with a three-state icon (green tick / orange cross /
  grey hyphen) and a "Reload image indicators" bulk action plus a per-stack refresh
  (portainer-docs user/docker/stacks/README.md).
- A stack row links to docker.stacks.stack and carries name, id, type, regular, orphaned,
  orphanedRunning params.

Where the operational surfaces live:
- Container logs: container view "View container logs".
- Container stats: "View container statistics".
- Container console: "Access a container's console".
- Events: Docker sidebar "Events" (non-Swarm, environment admin only). Swarms use the
  Services views.
- Instance-level logs: Administration > Logs > Authentication, and (BE) Activity.
- Stack logs: the stack Editor tab is the place where the compose file and its
  environment variables live; there is no separate "deployment log" tab documented for
  Docker stacks in the 2.45 docs (there is no user/docker/stacks/logs.md page in the
  portainer-docs repo).

Pull / redeploy / retry / rollback:
- "Pull and redeploy" (Git stacks): pulls the latest commit and redeploys.
- "Re-pull image and redeploy": forces fresh image pulls.
- "Update the stack" (web editor stacks): re-applies the compose file.
- "Prune services" checkbox: available when you removed services from the compose file.
- Rollback: there is no true rollback. The Editor tab has a "Version" dropdown listing
  prior compose file versions; selecting one replaces the editor contents, so rollback is
  "re-deploy an old file". Git stacks get the same via Git history, but the docs warn
  "Detach from Git ... cannot be reversed".
- Version history is per stack: StackDeploymentInfo carries Version, FileVersion and
  ConfigHash (app/react/common/stacks/types.ts:40-55).

GitOps sync status (BE):
- Workflows view statuses: Error (last deploy failed, reason shown on the card), Syncing
  (pulling, deploying or rolling back), Healthy, Paused (stack or Edge Stack inactive or
  paused), Unknown.
- Sources manage the repositories; a source has a polling interval or a webhook.
- Bug: 13258 (AutoUpdate.Interval never persisted -> polling silently disabled).

Webhook health:
- Webhooks are exposed as a generated URL per stack and per container. There is no
  documented webhook delivery-health or last-delivery view.

What a user sees when a stack deploy fails - the honest answer:
- The UI shows a generic failure. Issue 7768, "Why are deployment errors not shown
  through the UI?" (open): "Many times when deploying a container through the UI, a
  failure is just reported as a: Failure / Request failed with status code 500. The
  response is shown in the Network tab of the browser as JSON but not on the UI. Why is
  that? Can it not be shown in the error popup that appears? Took me a while to
  understand that an actual error appeared, I could not find relevant info on portainer
  docs and other people on reddit had the same issue."
- Related: issue 919, "See progress & outcome of actions in portainer (such as pulling
  images)" (36 reactions, 17 comments): "Currently, there is no way to see the progress
  of asynchronous tasks in Portainer, in the case of pulling or uploading images this can
  take a long time. If you browse off to another view you can miss the error messages
  quite easily." Requested a dashboard of async tasks and their outcomes, accessible from
  any view.
- The docs themselves confirm the async gap: redeploys run in the background, so a
  successful response only means the request was accepted, not that the deployment
  finished (portainer-docs user/docker/stacks/edit.md).
- Stack deploys are also slow for an unrelated reason that surfaces as a hang:
  portainer-docs faqs/troubleshooting/stacks-deployments-and-updates/
  why-are-stack-deployment-times-slow.md - the server authenticates against every
  configured registry before deploying and waits for each timeout.

-------------------------------------------------------------------------------
## 8. REDUCING DECISIONS

Where Portainer reduces decisions for you:
- Template catalog with pre-filled values: "a preset for deploying a container or a 'stack
  of containers' ... with a set of predetermined configuration values", with env vars still
  editable.
- "Create template from stack" converts a live deployment into a re-usable install shape
  in one action.
- Custom templates capture the whole compose file plus metadata (Title, Description,
  Note, Logo, Platform, Type) so the next deploy is a form, not a paste.
- "Load variables from .env file" button instead of hand-typing env vars.
- "More options" hides TLS, port and other knobs behind a toggle on the add-environment
  wizard.
- "By default, all configured registries are used" - the user does not have to pick a
  registry for a normal stack.
- "Force redeployment" defaults to off, so GitOps only fires when Git actually changed.
- "Enable relative path volumes" defaults to off.
- Advanced env var options are behind an "Advanced mode" toggle.
- Stack Editor highlights invisible characters, and the same editor gives you a version
  dropdown so you never have to reconstruct a previous file from memory.
- Edge TrustOnFirstConnect removes the manual device-approval step; when it is off the
  Waiting Room takes over that decision explicitly.
- Home shows a fleet health breakdown so you do not have to visit each environment to
  find the broken one.

Where Portainer refuses to decide for you (and this is where friction lives):
- Which connection method to use: Edge Agent Standard, Edge Agent Async, legacy Agent,
  Docker socket, or Docker API over TCP/TLS. Five paths, and the docs call one of them
  legacy but do not make any of them the default.
- Names: environment name and stack name are typed by the user every time. There is no
  auto-generated naming convention, no slug suggestion, no "generate from repo name"
  helper for Git stacks in the documented flow.
- Image tag: templates can pin one, but Portainer does not resolve "latest" into a digest
  for the user.
- Which template/app to use: the Application tab lists everything; there is no
  recommendation or filter by platform in the documented flow.
- Whether to prune, force-redeploy, or re-pull: three independent checkboxes that
  materially change the outcome, each defaulting to off but each presented with equal
  weight.
- Cluster vs standalone: the Home card shows Nodes count for K8s/Swarm, but the add
  environment flow still requires the user to pick Docker Standalone vs Docker Swarm vs
  Podman vs Kubernetes before anything else.

-------------------------------------------------------------------------------
## 9. WHAT WORKS WELL (each tied to a source)

- A fleet-level health overview that needs no per-environment drilling. Home groups
  environments into cards, filters by Group / Platform / Health, and the health segments
  double as filters. portainer-docs user/home/README.md
- An honest empty state for the environment context: "Environment: / None selected",
  plus a "Clear environment" control. app/react/sidebar/EnvironmentSidebar.tsx:43-49,149
- One switcher concept rather than several. The same sidebar block that shows the current
  environment also renders the platform-specific navigation, so the answer to "where am
  I" is in one place.
- A three-state image-update indicator (tick = current, cross = newer available, hyphen =
  could not determine) plus bulk and per-row refresh. Honest about the unknown case
  instead of guessing. portainer-docs user/docker/stacks/README.md
- A status vocabulary reused across Docker, Edge and Kubernetes: Error / Syncing /
  Healthy / Paused / Unknown, with the failure reason rendered on the card.
  portainer-docs user/app-delivery/workflows/README.md
- A reverse-connection Edge Agent that needs no inbound firewall port on remote nodes.
  portainer-docs faqs/getting-started/why-do-we-recommend-using-the-edge-agent-instead-of-the-traditional-agent.md
- Upgrades are documented in a direction that is actually true: "Portainer Server is able to
  talk to older versions of the Agent", so the server can be upgraded first.
  docs.portainer.io/start/upgrade
- Soft, reversible defaults on Git stacks: force redeploy off, re-pull off, "all
  configured registries are used". portainer-docs user/docker/stacks/add.md
- A one-click escape from a bad stack definition: "Create template from stack" turns the
  thing that just worked into a template you can redeploy.
  portainer-docs user/docker/stacks/template.md
- Edge stack support for private registries is documented as a known issue rather than
  silently failing. portainer-docs faqs/known-issues
- Version history as a first-class part of the stack editor instead of a rollback button
  that would need its own model. portainer-docs user/docker/stacks/edit.md

-------------------------------------------------------------------------------
## 10. WHAT DOES NOT WORK WELL

(a) ONBOARDING / FIRST-RUN / CONNECT WIZARD FRICTION
NOT FOUND: no dedicated community thread (Reddit, HN, GitHub) about first-run or
connect-wizard friction was retrievable. Reddit blocks automated fetches (403 on
www.reddit.com and old.reddit.com), so only titles were visible in search results and
their bodies were not read. GitHub issue search for "first run wizard environment setup"
and "add environment wizard steps confusing" returned zero results.
Nearest first-party evidence that the choice burden is real:
- The docs present five connection methods for one platform (Edge Agent Standard, Edge
  Agent Async, legacy Agent, socket, Docker API) and never mark one as the default.
  portainer-docs admin/environments/add/docker/README.md
- "Installing Portainer Agent on Docker Standalone is a legacy option that does not
  support edge features or policy management", yet it is still a first-class card in
  the wizard. portainer-docs admin/environments/add/docker/agent.md
- Closest tracker item: issue 2850, "End point switcher in menu/GUI + clickable
  favourites" (2019, closed, 3 comments): switching environment required three clicks
  ("click on home, click on the end point, click on the desired page"), the author wanted
  one, and wanted favourites because some users have a huge number of environments.
  https://github.com/portainer/portainer/issues/2850

(b) AGENT / EDGE AGENT SETUP AND VERSION SKEW
- First-party documentation confirms exact version matching is required for agent-only
  deployments: "Both Portainer Community Edition and Portainer Business Edition use the
  same Portainer Agent container image to run", and for CE->BE "just ensure they are on
  the same version" (example: server 2.45.6 -> agent 2.45.6).
  docs.portainer.io/start/upgrade/tobe/agent
- First-party FAQ exists because agents break on upgrade: "Why have my agents stopped
  working after upgrading Portainer?" - the answer is that a custom AGENT_SECRET set on
  the server must be set identically on every agent, and this applies to both the
  standard and the Edge Agent from BE 2.10 onwards.
  docs.portainer.io/faqs/upgrading/why-have-my-agents-stopped-working-after-upgrading-portainer
- Issue 3279, "Agent won't start after upgrade to the latest version (last 2 versions)"
  (closed, 2 comments): after container upgrades the agent refuses to start with
  "Unable to retrieve local agent IP address error: unable to retrieve the address on
  which the agent can advertise. Check your network settings." The reporter's compose
  file had not changed and only rolling back to portainer/agent:dev fixed it.
  https://github.com/portainer/portainer/issues/3279
- Edge agent connection troubleshooting is itself a documented FAQ area:
  portainer-docs faqs/troubleshooting/agents-and-environment-management/troubleshooting-edge-agent-connection-issues.md
- Reddit thread "Version Matching Question" exists at
  https://www.reddit.com/r/portainer/comments/1norltj/version_matching_question/
  (URL seen in search results; body not retrievable, comment count not visible).

(c) LICENSING, BE FEATURE GATING, NODE LIMITS
- Issue 8452, "There is no option to hide the 'Upgrade to Business Edition' obnoxious
  yellow banner" (2023, closed): "Running the Community Edition 2.17.0 version of
  Portainer, a distracting yellow banner will appear." Expected: "At least some option to
  hide it or make it less obnoxious eg. same background color as the rest of the page".
  Consensus: 221 reactions, 129 comments - the most reacted-to UI complaint in the
  tracker. https://github.com/portainer/portainer/issues/8452
- Feature gating is pervasive and enforced in one table, so the same workflow is
  available in CE and BE but with different capability. BE-only flags include
  IMAGE_UP_TO_DATE_INDICATOR, STACK_PULL_IMAGE, STACK_WEBHOOK, CONTAINER_WEBHOOK,
  FORCE_REDEPLOYMENT, ACTIVITY_AUDIT, RBAC_ROLES, REGISTRY_MANAGEMENT, S3_BACKUP_SETTING,
  S3_RESTORE, KUBESOLO, EXTERNAL_AUTH_LDAP.
  app/react/portainer/feature-flags/feature-flags.service.ts
- Node accounting is a licensing trap the docs are careful about: "For Docker, we
  consider anything that runs Portainer, whether that be Portainer Server or Portainer
  Agent, as a node", and on Swarm every agent counts, so "if you are managing a Swarm
  cluster without using the Portainer Agent, those nodes will still count toward your
  number of licensed nodes". Node types also change the price.
  docs.portainer.io/faqs/licensing/what-is-a-node-for-licensing-purposes
- Pricing that a company can hit: Starter from $105/month or $1045/year for 5, 10 or 15
  node options, max 16 vCPUs per node; Home and Student $155/year, max 15 nodes,
  restricted to non-commercial use.
  docs.portainer.io/faqs/licensing/what-is-the-pricing-for-business-edition
- Community threads about a company dropping or changing BE (URLs seen in search results,
  bodies not retrievable because Reddit returns 403 to automated fetches, so consensus
  counts are not visible):
  - "Portainer 5 Nodes EE no longer free" - https://www.reddit.com/r/selfhosted/comments/1dvxrji/portainer_5_nodes_ee_no_longer_free
  - "Update from portainer regarding new pricing" - https://reddit.com/r/selfhosted/comments/1dxcy9p/update_from_portainer_regarding_new_pricing
  - "Portainer Business Edition 5 free nodes plan will change to 3 ..." - https://www.reddit.com/r/selfhosted/comments/14szy74/portainer_business_edition_5_free_nodes_plan_will/
  - "Hey Portainer home users.. we are going to offer a 'not for commercial use' paid subscription for Portainer Business very soon.. likely to be 10 nodes for $240 per year" - https://www.reddit.com/r/portainer/comments/w88di4/hey_portainer_home_users_we_are_going_to_offer_a/
  - Vendor-side counterpart (first-party, not community): https://www.portainer.io/blog/changes-to-our-5nf-license-agreement-at-renewal
- One community criticism seen in a Hacker News thread: a commenter described Portainer as
  an "aweful UX experience" with "all good features" inside the paid version, while
  another user counter-pointed that 3 years of use was "pretty decent" and praised
  onboarding, cluster visibility, stacks, scaling, logs and webhook-based redeploys.
  https://news.ycombinator.com/item?id=34434977 (points and comment counts not visible
  in the fetched page).

(d) UPGRADE PATH: CE <-> BE, BREAKING UPGRADES, DATABASE MIGRATIONS
- Issue 12822, "Upgrade from portainer-ee:2.31.0-alpine to portainer-ee:2.33.0-alpine
  failed with bbold goroutine error" (open, 30 comments): a point upgrade inside BE left
  the server broken. https://github.com/portainer/portainer/issues/12822
- Issue 12925, "Failed Loading Environment" (open, 327 reactions, 439 comments): after
  Docker Engine 29.0.0 the Portainer UI could not load the environment at all. The
  thread is full of users on different distributions hitting the same thing, including
  one comment with 95 thumbs up. This is a version-skew failure between the Docker API
  and Portainer that users experience as a dead product.
  https://github.com/portainer/portainer/issues/12925
- Upgrading CE to BE has a permissions side effect the docs call out: "Why do my users
  no longer have access after upgrading to BE from CE?" - user groups and teams have to
  be remapped because the BE authentication model differs.
  docs.portainer.io/faqs/upgrading/why-do-my-users-no-longer-have-access-after-upgrading-to-be-from-ce
- Downgrade CE <- BE is answered in the docs but is a one-way door in practice.
  docs.portainer.io/faqs/upgrading/can-i-downgrade-from-portainer-business-to-portainer-ce
  and docs.portainer.io/faqs/upgrading/can-i-upgrade-from-portainer-community-edition-to-portainer-business-edition
- In-app update exists only for BE: "Updating from within Portainer to STS versions (or
  within STS versions) is currently not available", and CE has no in-app update at all,
  so CE users must follow manual per-platform instructions.
  docs.portainer.io/start/upgrade
- Rollback guidance is thin: docs.portainer.io/faqs/upgrading/how-can-i-roll-back-to-a-previous-version-of-portainer
- Backup/restore exists but is BE-only (S3_BACKUP_SETTING, S3_RESTORE) and the docs
  recommend taking a backup before updating, so CE users have no equivalent.
  docs.portainer.io/faqs/getting-started/what-does-portainers-backup-include

(e) GENERAL UX CONFUSION / TERMINOLOGY (ENDPOINT VS ENVIRONMENT)
- Issue 2416, "Endpoints confusion" (2018, closed, 1 comment): "Current endpoint is not
  specified into the url path. In a first measure it is already embarrassing not being
  able to access it directly. When working on multiple tabs, this becomes unmanageable."
  The suggested fix was to put the endpoint in the URL path.
  https://github.com/portainer/portainer/issues/2416
- Issue 2850, "End point switcher in menu/GUI + clickable favourites" (2019, closed,
  3 comments): three clicks to switch environment, wanted one, wanted favourites.
  https://github.com/portainer/portainer/issues/2850
- The rename is still half-done in the product itself. The UI says "Environments"
  (app/react/sidebar/SettingsSidebar.tsx:88) but the routes are portainer.endpoints and
  portainer.wizard.endpoints, every environment-scoped route takes params={{ endpointId:
  environmentId }}, and the API is /api/endpoints. Both words are visible to an
  advanced user at once.
- Issue 11787, "Stack deployed on wrong endpoint" (open, 7 comments): the ambiguity has
  operational consequences, not just cosmetic ones.
  https://github.com/portainer/portainer/issues/11787

(f) FAILED INSTALLS SHOW A GENERIC ERROR
- Issue 7768 (open): UI shows "Failure / Request failed with status code 500" instead of
  the real error, which is only in the browser Network tab; the reporter could not find
  anything in the docs about it and said "other people on reddit had the same issue".
  https://github.com/portainer/portainer/issues/7768

(g) NO FEEDBACK FOR LONG-RUNNING ACTIONS
- Issue 919 (36 reactions, 17 comments): no visibility of async task progress, and
  "If you browse off to another view you can miss the error messages quite easily". The
  original report says pulling an image on a Raspberry Pi over a slow link took more
  than 5 minutes and the user went back to the shell to run docker pull instead.
  https://github.com/portainer/portainer/issues/919

(h) NO FIRST-CLASS MANUAL CONTAINER UPDATE
- Issue 3434, "Feature Request: Container updating (auto and manual)" (180 reactions,
  23 comments): "Currently there is no container updating functionality within
  Portainer, so I use a WatchTower container to keep my containers up to date instead.
  It's good, but also a little bit quirky to use, i.e. for manually updating a single
  container."
  https://github.com/portainer/portainer/issues/3434

(i) GITOPS SYNC STATUS CAN LIE
- Issue 13258 (open): the API accepts AutoUpdate.Interval but never writes
  Source.Interval, so "GitOps polling silently disabled while responses show it
  configured". https://github.com/portainer/portainer/issues/13258

(j) THE ORPHANED-STACK TRAP
- Deleting an environment leaves stacks orphaned, and they are hidden by default; the
  user must know to open the three-dot menu and choose "Show all orphaned stacks", then
  re-associate them. portainer-docs user/docker/stacks/README.md

-------------------------------------------------------------------------------
## 11. INTERACTION PATTERNS WORTH ADOPTING

1. One persistent environment switcher pinned at the top of the navigation, with an
   explicit empty state ("None selected") and an explicit "Clear environment" action,
   and with the platform-specific menu rendered underneath it. One place answers "which
   machine am I on and what can I do to it".
   app/react/sidebar/EnvironmentSidebar.tsx
2. Fleet cards with a segmented health bar whose segments are click-to-filter filters,
   so "show me what is broken" is one click, and sort/filter/search by Group, Platform
   and Health without leaving the page. portainer-docs user/home/README.md
3. A three-state indicator that distinguishes "known good", "known stale" and "could not
   determine", with a per-row refresh plus a bulk refresh. Grey is a real answer.
   portainer-docs user/docker/stacks/README.md
4. One template catalogue split into Application (curated) and Custom (yours), plus the
   "Create template from stack" round-trip that turns a working deployment into a
   re-usable install shape.
   portainer-docs user/docker/templates/custom.md, user/docker/stacks/template.md
5. "Load variables from .env file" instead of hand-typed key/value rows.
   portainer-docs user/docker/stacks/add.md
6. Advanced knobs behind a single "More options" disclosure (wizard) and "Advanced
   mode" (env vars), so the default path stays short.
   portainer-docs admin/environments/add/docker/socket.md
7. One action for the common update: "Pull and redeploy", with "Re-pull image and
   redeploy" as a separate, explicit force toggle, and a copyable webhook URL as the
   automation path. portainer-docs user/docker/stacks/edit.md
8. Destructive-by-default flags off: "Force redeployment" off means GitOps only acts on a
   detected Git change.
9. A single status vocabulary reused across Docker, Edge and Kubernetes (Error /
   Syncing / Healthy / Paused / Unknown) with the failure reason on the card.
   portainer-docs user/app-delivery/workflows/README.md
10. Version history instead of a rollback button: the "Version" dropdown in the stack
    editor restores any prior compose file as a one-click replace.
11. Explicit "detach from Git" with a stated irreversible consequence, rather than
    silently freezing a Git-managed stack.
12. Defaults that pick the safe option without hiding the knob: all configured
    registries used; relative path volumes off; trust-on-first-connect available to
    remove the device-approval step.

-------------------------------------------------------------------------------
## 12. WHAT NEEDS A BACKEND CHANGE vs WHAT IS PURE UI

Backend change required:
- Surfacing real deploy errors to the UI. The compose/docker error text is not returned
  to the client; only a 500 reaches the popup. Needs the backend to capture and return
  the underlying error string. Issue 7768.
- Async task progress and outcome. No API for long-running job progress exists; pull /
  deploy / rollback need a task id plus a status endpoint, and the UI needs a task
  surface. Issue 919.
- Per-environment stack deployment message. StackDeploymentStatus.Message exists in the
  type, but there is no documented per-stack deployment log surface for Docker stacks
  (no user/docker/stacks/logs.md page). Needs an endpoint that stores the deploy output.
- GitOps sync truth. AutoUpdate.Interval is accepted but not persisted (issue 13258);
  Workflow status aggregation, error reasons and rollback all need backend support.
- Webhook delivery health. Webhook URLs are generated but there is no last-delivery /
  failure view; needs delivery records.
- Agent version reporting plus a compatibility matrix so the UI can warn "this agent is
  2.43.1, server expects 2.45.6" before the environment goes down, instead of the
  after-the-fact FAQ. Issue 3279 and the agents-stopped-working FAQ.
- Image up-to-date comparison against registries (BE flag IMAGE_UP_TO_DATE_INDICATOR)
  and stack pull-on-redeploy (STACK_PULL_IMAGE) - these are server capabilities, not UI.
- Edge: async endpoints, heartbeat/health status, TrustOnFirstConnect, waiting room
  approval, agent update scheduling and rollback (Update & Rollback is BE only).
- Backup and restore to S3 for CE parity (S3_BACKUP_SETTING / S3_RESTORE are BE only),
  or a documented CE backup story before upgrades.
- Activity audit log for CE (BE ACTIVITY_AUDIT) if deployments need traceability.
- External auth (EXTERNAL_AUTH_LDAP), RBAC roles (RBAC_ROLES) and registry management
  (REGISTRY_MANAGEMENT) if multi-tenant use is in scope.

Pure UI / copy / IA change:
- Finish the endpoint -> environment rename. The UI already says "Environments"; the
  remaining work is the route names, query parameters and the /api/endpoints surface,
  plus any lingering "endpoint" copy in the UI. Changing the API is a breaking change
  for scripts, so the UI can at minimum stop mixing both words.
- Give the environment switcher a first-class position and a one-click path, and make
  favourites possible, as asked for in issue 2850.
- Make the add-environment wizard recommend one method per platform and push the legacy
  Agent behind "More options" so the default path is a single obvious choice.
- Add an "Add environment" quick action on the Home page (currently Home is read-only
  apart from filters and card actions).
- Consolidate "Templates" naming: Application vs Custom vs Stacks vs Apps is not
  self-explanatory; a single "Apps" concept with sub-tabs, or clearer labels, would
  remove the install-vs-configure ambiguity.
- Show an explicit empty state on Stacks, Containers and Templates ("no stacks in this
  environment, create one from a template or a compose file"), which is what the
  install-vs-configure split needs.
- Surface orphaned stacks with a persistent banner rather than a hidden three-dot
  menu option.
- Copy changes for stack failure: show the stack status ("Error"), the deployment
  message and a "retry" button in the stack row rather than only a generic toast.
- Move "Images up to date" and webhooks out of their BE-only hiding and into a
  consistent place, and rename "Images up to date" to something closer to "Image status"
  so the grey hyphen is self-explanatory.
- Show "Environment: None selected" whenever the platform sidebar is visible but no
  environment is active, and prevent navigating to environment-scoped pages in that
  state.
- Add a naming convention helper for environments and stacks (suggest a slug from the
  host or repo name) so users stop typing names by hand.
- Group the three toggle-heavy deploy options (prune, force redeploy, re-pull image)
  under one "Deployment options" disclosure with the safe default preselected.

-------------------------------------------------------------------------------
## EVERY URL USED

Docs (first-party):
- https://docs.portainer.io/user
- https://docs.portainer.io/user/docker
- https://docs.portainer.io/user/docker/dashboard
- https://docs.portainer.io/user/docker/stacks
- https://docs.portainer.io/user/docker/stacks/add
- https://docs.portainer.io/user/docker/stacks/edit
- https://docs.portainer.io/user/docker/templates
- https://docs.portainer.io/user/docker/containers
- https://docs.portainer.io/admin/environments/add
- https://docs.portainer.io/admin/environments/add/docker/socket
- https://docs.portainer.io/admin/environments/add/docker/agent
- https://docs.portainer.io/admin/environments/add/kubernetes
- https://docs.portainer.io/start/upgrade
- https://docs.portainer.io/start/upgrade/tobe/agent
- https://docs.portainer.io/faqs/upgrading/why-have-my-agents-stopped-working-after-upgrading-portainer
- https://docs.portainer.io/faqs/licensing/what-is-the-pricing-for-business-edition
- https://docs.portainer.io/faqs/licensing/what-is-a-node-for-licensing-purposes
- https://docs.portainer.io/faqs/upgrading/can-i-downgrade-from-portainer-business-to-portainer-ce
- https://docs.portainer.io/faqs/upgrading/can-i-upgrade-from-portainer-community-edition-to-portainer-business-edition
- https://docs.portainer.io/faqs/upgrading/why-do-my-users-no-longer-have-access-after-upgrading-to-be-from-ce
- https://docs.portainer.io/faqs/upgrading/how-can-i-roll-back-to-a-previous-version-of-portainer
- https://docs.portainer.io/faqs/getting-started/what-does-portainers-backup-include
- https://docs.portainer.io/faqs/troubleshooting/ui-and-features/why-is-a-feature-only-available-in-portainer-business-edition
- https://docs.portainer.io/faqs/troubleshooting/stacks-deployments-and-updates/why-are-stack-deployment-times-slow
- https://docs.portainer.io/faqs/troubleshooting/agents-and-environment-management/troubleshooting-edge-agent-connection-issues
- https://docs.portainer.io/faqs/getting-started/why-do-we-recommend-using-the-edge-agent-instead-of-the-traditional-agent

Docs source repo (first-party, branch 2.45), read via the GitHub API:
- https://github.com/portainer/portainer-docs/blob/2.45/user/home/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/stacks/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/stacks/add.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/stacks/edit.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/stacks/template.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/stacks/webhooks.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/templates/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/templates/application.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/docker/templates/custom.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/app-delivery/workflows/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/app-delivery/workflows/add-a-new-workflow.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/app-delivery/workflows/manage-a-workflow.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/app-delivery/sources/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/user/app-delivery/sources/git.md
- https://github.com/portainer/portainer-docs/blob/2.45/admin/environments/add/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/admin/environments/add/docker/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/admin/environments/add/docker/socket.md
- https://github.com/portainer/portainer-docs/blob/2.45/admin/environments/add/docker/agent.md
- https://github.com/portainer/portainer-docs/blob/2.45/admin/environments/add/kubernetes/README.md
- https://github.com/portainer/portainer-docs/blob/2.45/admin/environments/environments.md
- https://github.com/portainer/portainer-docs/blob/2.45/start/agent.md
- https://github.com/portainer/portainer-docs/blob/2.45/faqs/known-issues/edge-stacks-do-not-support-authenticating-to-deploy-applications-from-private-registries.md
- https://github.com/portainer/portainer-docs/blob/2.45/faqs/troubleshooting/stacks-deployments-and-updates/environment-variable-management-in-docker-.env-vs.-stack.env.md
- https://github.com/portainer/portainer-docs/blob/2.45/faqs/troubleshooting/stacks-deployments-and-updates/how-do-automatic-updates-for-stacks-applications-work.md

Source repo (first-party, branch release/2.45):
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/Sidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/EnvironmentSidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/DockerSidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/KubernetesSidebar/KubernetesSidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/AzureSidebar/AzureSidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/SettingsSidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/EdgeComputeSidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/AppDeliverySidebar.tsx
- https://github.com/portainer/portainer/blob/release/2.45/app/react/portainer/feature-flags/feature-flags.service.ts
- https://github.com/portainer/portainer/blob/release/2.45/app/react/common/stacks/types.ts
- https://github.com/portainer/portainer/blob/release/2.45/app/react/docker/stacks/ListView/StacksDatatable/columns/name.tsx
- https://github.com/portainer/portainer/blob/release/2.45/pkg/authorization/access_control.go

GitHub issues (community complaints):
- https://github.com/portainer/portainer/issues/2416
- https://github.com/portainer/portainer/issues/2850
- https://github.com/portainer/portainer/issues/919
- https://github.com/portainer/portainer/issues/3279
- https://github.com/portainer/portainer/issues/3434
- https://github.com/portainer/portainer/issues/7768
- https://github.com/portainer/portainer/issues/8452
- https://github.com/portainer/portainer/issues/11787
- https://github.com/portainer/portainer/issues/12822
- https://github.com/portainer/portainer/issues/12925
- https://github.com/portainer/portainer/issues/13258
- https://github.com/portainer/portainer/issues/12939
- https://github.com/portainer/portainer/issues/13356
- https://github.com/portainer/portainer/issues/7131
- https://github.com/portainer/portainer/issues/8531

Community threads:
- https://news.ycombinator.com/item?id=34434977
- https://news.ycombinator.com/item?id=12862195
- https://news.ycombinator.com/item?id=37521492
- https://news.ycombinator.com/item?id=42222645
- https://www.reddit.com/r/selfhosted/comments/1jbiv2x/portainer_yea_or_nay/ (body not retrievable, 403)
- https://www.reddit.com/r/selfhosted/comments/1m7eai1/whats_wrong_with_portainer/ (body not retrievable, 403)
- https://www.reddit.com/r/selfhosted/comments/1dvxrji/portainer_5_nodes_ee_no_longer_free (body not retrievable, 403)
- https://reddit.com/r/selfhosted/comments/1dxcy9p/update_from_portainer_regarding_new_pricing (body not retrievable, 403)
- https://www.reddit.com/r/selfhosted/comments/14szy74/portainer_business_edition_5_free_nodes_plan_will/ (body not retrievable, 403)
- https://www.reddit.com/r/portainer/comments/w88di4/hey_portainer_home_users_we_are_going_to_offer_a/ (body not retrievable, 403)
- https://www.reddit.com/r/portainer/comments/1norltj/version_matching_question (body not retrievable, 403)
- https://www.reddit.com/r/portainer/comments/173cyed/portainer_with_docker_standalone_hosts_run_agent/ (body not retrievable, 403)
- https://www.reddit.com/r/portainer/comments/1f35e9w/setup_portainer_homelab/ (body not retrievable, 403)
- https://www.reddit.com/r/selfhosted/comments/1chl95o/problems_with_portainer_stack/ (body not retrievable, 403)
- https://www.reddit.com/r/selfhosted/comments/1f5785u/portainer_container_upgrade/ (body not retrievable, 403)
- https://www.reddit.com/r/portainer/comments/1oatm5w/homepage_dashboard_issue_making_portainer_agent (body not retrievable, 403)
- https://www.reddit.com/r/selfhosted/comments/1oatm5w/homepage_dashboard_issue_making_portainer_agent (body not retrievable, 403)
- https://www.reddit.com/r/docker/comments/zqep7j/portainer_ce_vs_portainer_be_whats_the_difference/ (body not retrievable, 403)

Vendor product pages (first-party, factual only, not used as complaint evidence):
- https://www.portainer.io/pricing
- https://www.portainer.io/plans/starter-plan-5-nodes-yearly
- https://www.portainer.io/blog/changes-to-our-5nf-license-agreement-at-renewal
- https://www.portainer.io/blog/portainer-versions-why-were-matching-the-agent-with-the-portainer-release
- https://www.portainer.io/blog/portainer-community-edition-ce-vs-portainer-business-edition-be-which-should-you-install
- https://learn.portainer.io/module-6
