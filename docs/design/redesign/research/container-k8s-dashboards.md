# Competitive UX research: Portainer, Kubernetes Dashboard, Daytona

Research date: 2026-12-23. Target: a UX redesign of stratum (fleet of coding-agent hosts).

METHOD AND EVIDENCE QUALITY

- Navigation labels below were read from FIRST-PARTY source, not marketing: Portainer and Daytona UI
  components on GitHub via the GitHub API, and the k8s.io docs page. Where a label could not be
  confirmed from source it is flagged as unverified.
- Reddit refuses direct fetching (HTTP blocked), so Reddit claims are taken from search-engine
  snippets of those exact threads. Where a vote count was not visible in the snippet the count is
  omitted rather than estimated. Marked as "votes not visible" where relevant.
- GitHub issues and vendor docs were fetched directly.
- Vendor blog posts are used for the vendors own stated policy, and are labelled as vendor claims
  rather than community consensus.
- Every URL actually used is listed at the end.

================================================================================
1. PORTAINER (portainer.io)
================================================================================

1.1 ACTUAL TOP-LEVEL NAVIGATION ITEMS (from source, portainer/portainer)

Global sidebar, app/react/sidebar/Sidebar.tsx (main nav <ul>), in order:
- Home
- [Environment sidebar - appears per selected environment; see below]
- App Delivery (Business Edition only): Workflows, Sources
- Edge Compute (admin only, Business Edition only): Edge Groups, Edge Stacks, Edge Jobs,
  Edge Configurations, Waiting Room, Edge Templates
- Settings (a SidebarSection titled "Administration"): Users, Teams, Roles, Environments, Groups,
  Tags, Registries, Licenses, Logs, Authentication, Activity, Notifications
- Settings (second section): Settings, General, Authentication, Shared Credentials, Edge Compute,
  Update & Rollback
- Get Help

Per-environment, Docker/Podman/Swarm (app/react/sidebar/DockerSidebar.tsx):
- Templates
  - Application
  - Custom
- Stacks
- Services
- Containers
- Images
- Networks
- Volumes
- Configs
- Secrets
- Events
- Host
- [Swarm setup submenu - label set dynamically via setupSubMenuProps.label]
- Registries

Per-environment, Kubernetes (app/react/sidebar/KubernetesSidebar/KubernetesSidebar.tsx):
- Custom Templates
- Namespaces
- Applications
- Networking
  - Services
  - Ingresses
- ConfigMaps & Secrets
- Volumes
- More Resources
  - Cron Jobs & Jobs
  - Service Accounts
  - Cluster Roles
  - Roles
- Cluster
  - Details
  - Setup
- Registries

IA NOTE: there is NO top-level "Apps" item. The app catalog is Templates -> Application. There is
also no top-level "Stacks" outside the environment context - stacks live inside the environment.
The whole product is scoped by an environment selector, not by a global object list.

1.2 WHAT WORKS WELL

- Environment-scoped IA. Everything is anchored to one environment, so the same mental model
  ("my Docker host", "my cluster") applies to containers, stacks, volumes and templates.
  Source: https://github.com/portainer/portainer/tree/release/2.45/app/react/sidebar
- Onboarding has a hard, verifiable first step. The first user must paste a setup_token= value
  printed in the server logs. That removes the "default admin / admin" hole and is a good pattern
  for stratum: bind first-run privilege to a value the operator can read on the host.
  Source: https://docs.portainer.io/start/install-ce/server/setup.md
- Local environment is auto-detected. After the admin is created the Environment Wizard launches
  and configures the local Docker environment automatically; the user chooses "Add Environments" or
  "Get Started". One click to a useful state.
  Source: https://docs.portainer.io/start/install-ce/server/setup.md
- One action covers the most common "my image changed" case: "Pull and redeploy" on a Git-backed
  stack, sitting next to "Edit stack settings" and "Detach from Git" in the stack details view.
  Source: https://docs.portainer.io/user/docker/stacks/edit
- The environment switcher has an explicit empty state instead of a blank panel. With nothing
  selected the panel renders the label "Environment:" and the value "None selected", plus a
  "Clear environment" control.
  Source: app/react/sidebar/EnvironmentSidebar.tsx:43-49,149
  https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/EnvironmentSidebar.tsx
- VERSION CAVEAT: the current Portainer default branch is release/2.45 and the old develop branch
  is archived as archive/develop-2026-10. The vendor has announced 3.x as BE-first with CE staying
  on 2.x. Any "current Portainer nav" claim is version-specific and must be dated.
  Source: https://www.portainer.io/blog/portainer-3-0-is-coming
- Update & Rollback is a first-class Settings item with a real scheduler UI: "Schedule update or
  rollback", a "Rollback" option, a "Version" dropdown of available rollback releases, a list of
  pending and completed schedules showing timing, selected Edge Groups, creation date and
  environment-state counts, and per-environment status with the updater-reported failure reason.
  Failed updates expose a "Retry" action. Caveat: it is beta and limited to Edge Agents in Docker
  Standalone environments, it deploys agent and updater IMAGES rather than restoring a backup or
  database, and "retrying is unavailable for rollbacks".
  Source: https://docs.portainer.io/portainer-documentation/sts/admin/environments/update
- Separately, the 2.45 LTS line carries "security fixes, bug fixes and back-ports of every 3.x
  capability that has a corresponding Docker API". (Vendor claim.) Source:
  https://www.portainer.io/blog/portainer-3-0-is-coming
- The stack editor is a form, not a YAML editor. Stacks have a structured editor for compose files
  and an advanced raw mode. Source: https://docs.portainer.io/user/docker/stacks/edit

1.3 WHAT DOES NOT WORK WELL (community complaints)

A. Licensing: free node allowance cut 5 -> 3, and the renewal was not free.
   Reddit r/selfhosted: "Portainer Business Edition 5 free nodes plan will change to 3 nodes in the
   future." Users on 5 free nodes were told at renewal to switch to a 3-node key. Widely reported
   as a bait-and-switch. Later thread: "5 free node licence about to expire".
   - https://www.reddit.com/r/selfhosted/comments/14szy74/portainer_business_edition_5_free_nodes_plan_will/
   - https://www.reddit.com/r/selfhosted/comments/1ixtmev/5_free_node_licence_about_to_expire/
   - https://www.reddit.com/r/selfhosted/comments/16cmp8r/portainer_free_license_for_3_nodes/
   - Vendor admission: https://www.portainer.io/blog/changes-to-our-5nf-license-agreement-at-renewal
   - GitHub issue "Take5 - or Take3?": https://github.com/portainer/portainer/issues/9199
   Consensus: strong. Multiple independent r/selfhosted threads plus a tracked GitHub issue; the
   vendor had to publish a switch-to-3-nodes page and a renewal-changes blog post.

B. The yellow "Upgrade to Business Edition" banner in CE.
   GitHub issue #8452, title: "There is no option to hide the 'Upgrade to Business Edition' obnoxious
   yellow banner". Body got 217 reactions (thumbs up) and 100+ comments. Top reactions: 93 for
   "disabled-feature giant orange boxes" and 67 for "give an option to disable all Business-only
   callouts". Workarounds people actually used: uBlock, pin CE 2.16.2, a Stylus userscript
   (github.com/adripo/portainer-ce-clean-layout), or a fork (portainer-ce-without-annoying, Yacht).
   Portainer's response was to add a "subtle mode" toggle in 2.17.1 and make it default in 2.18 -
   it never removed the banner, only made it quieter.
   - https://github.com/portainer/portainer/issues/8452
   Consensus: very strong. 217 upvotes is the single highest-signal complaint in this research.
   LESSON: upsell chrome inside the product is the fastest way to turn a free tier into a
   detractor base. Do not put edition badges in the stratum UI at all.

C. Pricing change communication.
   Reddit r/selfhosted thread "Update from portainer regarding new pricing" plus "Portainer 5 Nodes
   EE no longer free" and "Portainer Cuts the Cord Between Its Free and Paid Editions" (also covered
   by It's FOSS and heise). The 2026 announcement: CE stays on the 2.x codebase and will not
   receive 3.x changes, 2.45 LTS is the last 2.x release, and 3.x is free only under the 3 Nodes
   Free program.
   - https://reddit.com/r/selfhosted/comments/1dxcy9p/update_from_portainer_regarding_new_pricing/
   - https://www.reddit.com/r/selfhosted/comments/1dvxrji/portainer_5_nodes_ee_no_longer_free/
   - https://www.reddit.com/r/selfhosted/comments/1wnhg3b/portainer_cuts_the_cord_between_its_free_and_paid_editions/
   - https://itsfoss.com/news/portainer-community-edition-freeze/
   - https://www.heise.de/en/news/Enterprise-Shift-Portainer-Freezes-Community-Edition-11459296.html
   - https://www.portainer.io/blog/portainer-3-0-is-coming
   Consensus: strong and mostly negative; the recurring theme is "you changed the deal after I
   chose you".

D. Agent setup and version skew.
   - Reddit r/portainer: "Agent already paired with another Portainer instance is getting me mad" -
     the agent refuses to pair because the target instance already claimed it, with no in-product
     explanation or unpair path. https://reddit.com/r/portainer/comments/1ocm9ig/agent_already_paired_with_another_portainer/
   - Reddit r/portainer: "Version Matching Question" - agents must match the server version, so an
     upgrade of the server silently breaks every remote agent. https://www.reddit.com/r/portainer/comments/1norltj/version_matching_question/
   - Reddit r/portainer: "Just got Portainer running after 2 days... and then a new version came
     out" - the upgrade landed while onboarding was still in progress.
     https://www.reddit.com/r/portainer/comments/1kdtb7v/just_got_portainer_running_after_2_days_and_then/
   - Vendor acknowledgement: Portainer now publishes "Portainer Versions - Why we're matching the
     Agent with the Portainer Release". https://www.portainer.io/blog/portainer-versions-why-were-matching-the-agent-with-the-portainer-release
   - GitHub: "Portainer agent down after 2.20.1 upgrade" https://github.com/portainer/portainer/issues/11514
   Consensus: strong and recurrent. The pattern that generates it is: the agent is a separately
   installed, separately versioned artifact, so every server upgrade is a fleet-wide breaking
   change.

E. Upgrade path and database migrations.
   - GitHub issue #13117: "Database schema version does not align with the server version" -
     https://github.com/portainer/portainer/issues/13117
   - GitHub issue #11819: upgrading to 2.20.2 surfaces the same error for users already on the
     path - https://github.com/portainer/portainer/issues/11819
   - GitHub issue #13223: 2.42.0 -> 2.43.0 upgrade fails with "failed to migrate stack 19 ... a source
     with this URL and credentials already exists" - the upgrade aborts on a stack it created
     itself. https://github.com/portainer/portainer/issues/13223
   - GitHub issue #10336: "DB migration failure should stop Portainer server upgrade" - the request
     is that a failed migration must abort rather than leave a half-migrated database.
     https://github.com/portainer/portainer/issues/10336
   - Reddit r/portainer: "Docker 29 is currently not compatible with Portainer. If you upgrade ..."
     https://www.reddit.com/r/portainer/comments/1oumupa/docker_29_is_currently_not_compatible_with/
   Consensus: strong. The recurring complaint is not the error text, it is that the failure happens
   during an upgrade, at which point the operator has no safe rollback.

F. Onboarding friction and the environment wizard.
   - Reddit r/portainer: "trying to use add environment wizard for standalone agent" - the wizard
     asks for the agent's port and an admin password in a form that does not explain which
     combination is right. https://www.reddit.com/r/portainer/comments/154quqf/trying_to_use_add_environment_wizard_for/
   - Reddit r/homelab: "Missing 'Get Started' Button in Portainer on Synology" - the wizard's
     terminal state has no visible way forward on some hosts.
     https://www.reddit.com/r/homelab/comments/1j7okb0/missing_get_started_button_in_portainer_on/
   - Reddit r/selfhosted: "What's wrong with Portainer?" - general thread, votes not visible in
     snippet. https://www.reddit.com/r/selfhosted/comments/1m7eai1/whats_wrong_with_portainer/
   - Reddit r/selfhosted: "Anyone else find Portainer isn't all that great any more?"
     https://www.reddit.com/r/selfhosted/comments/1r48ay5/anyone_else_find_portainer_isnt_all_that_great/
   - Reddit r/selfhosted: "Portainer sucks! Give me an alternative"
     https://reddit.com/r/selfhosted/comments/1jhgo1g/portainer_sucks_give_me_an_alternative/
   - Reddit r/selfhosted: "Your favourite docker manager / ui"
     https://reddit.com/r/selfhosted/comments/1r4j1lz/your_favourite_docker_manager_ui/
   Consensus: moderate to strong; the complaint shape is "the wizard is a form with no explanation of
   what to paste where", and the recurring alternative-shopping threads show accumulated fatigue.

G. Documentation freshness.
   - GitHub discussion "Portainer and Docker 29 compatibility" - https://github.com/orgs/portainer/discussions/12928
   Consensus: moderate. Docs lag the Docker/Podman versions they support.

H. ERROR HANDLING - a 500 with no message.
   GitHub issue #7768: a deploy failure surfaces only as "Request failed with status code 500", and
   the real error text is reachable only by opening the browser's Network tab. Still open.
   - https://github.com/portainer/portainer/issues/7768
   Consensus: strong and still live. This is the clearest single piece of evidence for the whole
   report on error handling: no error panel, no error code, no actionable message.

I. NO PROGRESS OR OUTCOME VIEW FOR ASYNC ACTIONS.
   GitHub issue #919: there is no progress or outcome view for async work such as pulling an image,
   and if you navigate away the error is missed entirely. 36 reactions, 17 comments.
   - https://github.com/portainer/portainer/issues/919
   Consensus: moderate-to-strong. Pairs with the docs line "Redeploys run in the background. A
   successful response means the request was accepted, not that deployment finished."
   (https://docs.portainer.io/user/docker/stacks/edit)

J. NO MANUAL CONTAINER UPDATE.
   GitHub issue #3434: there is no way to manually update a running container, so users reach for
   Watchtower instead. 180 reactions, 23 comments.
   - https://github.com/portainer/portainer/issues/3434
   Consensus: strong.

K. POINT UPGRADES BRICKING THE SERVER.
   GitHub issue #12822: a point upgrade of portainer-ee from 2.31 to 2.33 left the server
   unusable. 30 comments, still open.
   - https://github.com/portainer/portainer/issues/12822
   Consensus: moderate. See also the DB migration issues #13117, #11819, #13223, #10336.

L. AGENTS BREAKING ON UPGRADE - the secret must match exactly.
   GitHub issue #3279 "agent broken after upgrade". The vendor documents the mechanism directly:
   after upgrading Portainer the agents stop working because AGENT_SECRET must match the server
   side and the agent version must match exactly.
   - https://github.com/portainer/portainer/issues/3279
   - https://docs.portainer.io/faqs/upgrading/why-have-my-agents-stopped-working-after-upgrading-portainer
   - https://docs.portainer.io/start/upgrade/tobe/agent
   Consensus: strong, and it is a DESIGN lesson, not a bug: the agent carries a secret that is
   pinned to the server version, so a server upgrade silently invalidates every agent. Stratum
   should not pin its client link to a server version.

M. TERMINOLOGY CONFUSION: endpoint vs environment.
   GitHub issues #2416 and #2850 raise the endpoint/environment naming inconsistency directly.
   - https://github.com/portainer/portainer/issues/2416
   - https://github.com/portainer/portainer/issues/2850
   Consensus: moderate. This upgrades the earlier inference from source code to a real complaint.

N. CE <-> BE DOWNGRADE IS A SUPPORTED QUESTION, NOT A SUPPORTED FLOW.
   Vendor FAQ exists for "can I downgrade from Portainer Business to Portainer CE", and for what
   counts as a node: "every Swarm agent counts as a node" for licensing.
   - https://docs.portainer.io/faqs/upgrading/can-i-downgrade-from-portainer-business-to-portainer-ce
   - https://docs.portainer.io/faqs/licensing/what-is-a-node-for-licensing-purposes
   Consensus: not a complaint thread, but it is the licensing model in one line: a node is a
   licence unit, and the agents that manage Swarm count as nodes. For stratum, the analogue is a
   machine, so a per-machine licence unit should be defined before the UI has a billing page.

1.4 TERMINOLOGY (the product's own words)

- ENVIRONMENT vs ENDPOINT: the UI says "environment" (sidebar Settings item "Environments",
  section "Environment-related", onboarding action "Add Environments") while the routing and API
  still say "endpoint" - the sidebar source passes `params={{ endpointId: environmentId }}`. A user
  searching the docs for the UI word finds API paths, and vice versa.
- AGENT: the separately installed remote helper. "Portainer Agent" for Docker Standalone, "Edge
  Agent" for edge environments, with an "Enable Edge Compute features" toggle and "Portainer API
  server URL" at first run.
- STACK: a multi-container app declared by a compose file or a Kubernetes manifest. Not a group of
  hosts.
- TEMPLATE: a reusable deployment definition. "Application" (the built-in app catalog) vs "Custom"
  (yours). "Edge Templates" is the edge variant.
- CONTAINER / IMAGE / VOLUME / NETWORK / CONFIG / SECRET / EVENT: the resource nouns, one nav item
  each.
- SERVICE vs CONTAINER: Services is Docker Swarm mode only; Containers is the standalone one.
- REPOSITORY TERMS: "Environment Wizard", "Add Environments", "Get Started", "Pull and redeploy",
  "Detach from Git", "Update the stack", "Recreate", "Update & Rollback", "3 Nodes Free".
- Two editions with different vocabularies: CE vs BE (Business Edition), plus "Edge Compute",
  "Workflows", "Sources", "GitOps" as BE-only words that appear nowhere in the CE UI.
- The endpoint/environment rename is not only a source-code observation, it is a complaint
  thread: issue #2416 and issue #2850 both raise the endpoint vs environment inconsistency
  directly.
  https://github.com/portainer/portainer/issues/2416
  https://github.com/portainer/portainer/issues/2850

1.5 SEPARATING "INSTALL AN APP" FROM "CONFIGURE AN APP"

- INSTALL a new app: Templates -> Application (catalog of pre-built app templates, BE) or Custom
  templates; Stacks (compose file / manifest) for multi-container apps; Kubernetes "Applications"
  (Helm) for cluster apps. Source: https://docs.portainer.io/user/docker/templates/application.md
- CONFIGURE an existing app: the stack details view (Edit stack settings, Pull and redeploy, Detach
  from Git); per-container "Edit" for env vars, labels, ports, volumes; environment variables
  section; the dedicated Configs / Secrets / Registries items; Settings -> Shared Credentials for
  credentials reused across stacks. Source: https://docs.portainer.io/user/docker/stacks/edit
- KEY SEPARATION: install surfaces are catalog-like and produce a running thing; configure surfaces
  are property editors on an existing thing. The catalog never asks you to configure, and the
  editor never asks you to install. This is the cleanest of the three.
- GitOps (BE) is a third mode: Sources + Workflows push an external repo, so "configure" becomes
  "edit the repo" and the UI becomes a status view. Source:
  https://github.com/portainer/portainer/tree/release/2.45/app/react/sidebar

1.6 PERSISTENT VS TEMPORARY / EPHEMERAL

- The distinction is container vs stack, not machine vs sandbox.
  - Containers: disposable instances of an image. State lives in volumes, not in the container.
  - Stacks: the multi-container application; the stack is the durable unit, containers are members.
  - Volumes: the only first-class persistent artifact (Volumes item in the sidebar).
- There is NO ephemeral/preview concept. Portainer has no "scratch environment that I throw away".
  Everything Portainer creates persists until explicitly deleted.
- Implication for stratum: Portainer gives you a clean split between "the thing you install" and
  "the state that outlives it" (stack vs volume). It gives you nothing on ephemerality.

1.7 OPERATIONAL STATUS AND FAILED INSTALLS

- Container status semantics are surfaced per row (running / stopped / healthy), plus an Events
  stream (Events sidebar item) for the raw event log.
- Failed install surfaces:
  - Stack deploy failures are reported on the stack, not in a global failures list.
  - "Pull and redeploy" is the retry verb for Git-backed stacks; "Recreate" for containers.
  - Webhooks exist for stack lifecycle, with a per-webhook health view:
    https://docs.portainer.io/portainer-documentation/sts/user/docker/stacks/webhooks
- EXACT STACK DETAIL ACTIONS (from the docs): "stop", "delete", "migrate the stack", "create a
  template from the stack"; for Git-backed stacks "Edit stack settings", "Pull and redeploy",
  "Detach from Git" with the pull dialog offering "Re-pull image and redeploy" and "Update";
  "Redeploy" then "Save settings"; for uploaded stacks an "Editor" tab with a "Version" selector,
  an "Environment variables" section, webhook toggle and "Update the stack"; per-container image
  update indicators with "Reload image indicators". Source:
  https://docs.portainer.io/user/docker/stacks/edit
- WEAKNESS, and the most useful single line of evidence for stratum: the stack screen has NO
  progress meter, NO failure display, NO health badge and NO rollback control. The docs state only
  "running" and "stopped" as operating states, and say outright: "Redeploys run in the background.
  A successful response means the request was accepted, not that deployment finished."
  https://docs.portainer.io/user/docker/stacks/edit
  A user therefore cannot tell from the UI whether an apply is still running, succeeded, or half
  failed. This is exactly the hole stratum's `stratum status --live` can fill.
- Health checks live with the resource, not on a dashboard. Docker's own HEALTHCHECK status is shown
  on the container.
- EDITION GATING OF THE OPERATIONAL SURFACE (verified in source). The runtime feature-flag table
  marks these capabilities Business-Edition-only: stack and container webhooks, the
  image-up-to-date indicator, pull-image-on-redeploy, force redeployment, the activity audit log,
  S3 backup and restore, registry management, RBAC roles, "enforce deployment options", the
  Kubernetes resource-pool load-balancer and storage quotas, external LDAP auth and a custom login
  banner.
  Source: app/react/portainer/feature-flags/feature-flags.service.ts:17-46
  https://github.com/portainer/portainer/blob/release/2.45/app/react/portainer/feature-flags/feature-flags.service.ts
  LESSON FOR STRATUM: do not gate the failure-and-recovery surface behind a paid tier. If stratum
  ever sells editions, status vocabulary, failure detail, retry and rollback must be in every
  edition, because those are exactly the features a user needs when something is broken.
- Update & Rollback is a global Settings item, but it is NARROW: it schedules Edge Agent image
  updates and rollbacks for Docker Standalone Edge environments only, it does not restore a
  database or an environment backup, and a failed ROLLBACK cannot be retried (only a failed
  update can). It is the only product in this study with a scheduler UI for fleet-wide rollout
  (pending and completed schedules, timing, selected Edge Groups, per-environment status and
  failure reason), which is directly relevant to stratum's fleet-wide apply.
  Source: https://docs.portainer.io/portainer-documentation/sts/admin/environments/update
- Swarm service rollback exists for Docker Swarm only:
  https://oneuptime.com/blog/post/2026-03-20-portainer-swarm-service-rollback/markdown
- WEAKNESS: there is no single "what is broken right now" surface. The operator has to check the
  stack, then the container, then the events tab, then the webhook, per object.

1.8 HOW IT REDUCES DECISIONS

- Templates ship with preset values; the user edits rather than authors.
- The local environment is auto-detected, so the common case (one local Docker host) requires zero
  configuration.
- The setup token removes the "what do I name the admin" decision by defaulting the username to
  "admin".
- The Edge Compute step during setup is a single toggle plus a URL field, with a Skip button.
- Naming: containers inherit the stack name plus a template-chosen suffix.

1.9 INTERACTION PATTERNS WORTH ADOPTING

- Environment selector as the single global scope control (stratum: origin or "fleet view" toggle).
- setup token on first run instead of a default credential.
- One action that covers "the thing I installed changed": Pull and redeploy, next to Edit and
  Detach, on the detail screen.
- Catalog for install, property editor for configure, and never mixing them.
- Update and Rollback as a named, first-class destination rather than a hidden action.
- Events as a separate top-level item: the raw log is a peer of the object views, not a modal.

1.10 MAPPING ONTO STRATUM CONCEPTS

- machine -> Portainer "environment" is the closest thing, but Portainer has no per-machine
  provisioning. Adopt the scoping idea (everything is viewed in the context of one target) and
  apply it to stratum "machine", which is strictly better than an environment because it is created
  rather than connected.
- origin -> no analogue. Portainer has "provider"-shaped things only in the cloud environment
  types (BE) and in "Registries". Portainer's environment picker is the closest thing to an origin
  picker, and it is a weak model: the origin is chosen once, then forgotten. For stratum, origin
  should be a visible, inspectable object on the machine, not a hidden property of the connection.
- component -> Portainer's closest analogue is a container inside a stack, or a template. There is
  no notion of a component with an install contract. Adopt Portainer's separation of catalog
  (Templates) from instance (the deployed stack) and give stratum a third level: the component
  definition (what the install script is), the component instance on a machine, and the machine's
  status.
- set (a named group/preset of machines) -> Portainer has no analogue at all. Stack is a group of
  CONTAINERS, not a group of hosts. This is a gap stratum fills; Portainer offers no pattern to copy
  here, only the template mechanism to borrow.
- client link -> no analogue at all. Portainer never leaves the server; there is nothing on your
  laptop that connects to a machine. This is stratum's strongest differentiator and Portainer offers
  zero guidance.
- snapshot -> no analogue. Portainer has volumes (persistent state) but no saved machine image.
- PURE UI vs BACKEND: the environment selector, the catalog-vs-editor split, and Pull-and-redeploy
  as a single verb are all pure UI over an existing API. Origin as a first-class object, sets, client
  links and snapshots are all backend changes.

================================================================================
2. KUBERNETES DASHBOARD (kubernetes/dashboard, now kubernetes-retired/dashboard)
================================================================================

2.1 ACTUAL TOP-LEVEL NAVIGATION ITEMS (from k8s.io docs)

- Overview
- Workloads
- Network
- Storage
- Configuration
- Cluster

THE DOCS NAV AND THE SHIPPED NAV DIFFER. The list above is the v2-era nav that the k8s.io page
still shows. The current v7 sidebar in source
(modules/web/src/chrome/nav/template.html:26-273) is:
- Workloads
- Service
- Config and Storage
- Cluster
- Custom Resource Definitions
- Settings
Children in v7: Workloads [Cron Jobs, Daemon Sets, Deployments, Jobs, Pods, Replica Sets,
Replication Controllers, Stateful Sets]; Service [Ingresses, Ingress Classes, Services]; Config and
Storage [Config Maps, Persistent Volume Claims, Secrets, Storage Classes]; Cluster [Cluster Role
Bindings, Cluster Roles, Events, Namespaces, Network Policies, Nodes, Persistent Volumes, Role
Bindings, Roles, Service Accounts]. CRD groups are pinned into the sidebar at runtime. No item is
behind a feature gate.
Source:
https://github.com/kubernetes-retired/dashboard/blob/master/modules/web/src/chrome/nav/template.html
LESSON FOR STRATUM: a docs nav that has drifted from the shipped nav is itself a UX bug. One nav,
defined in code, is what stratum needs.

Sub-navigation, from the source tree (modules/web/src/): Workloads expands to Deployments,
Replica Sets, Stateful Sets, Daemon Sets, Pods, Jobs, Cron Jobs, and (under More Resources)
Service Accounts, Cluster Roles, Roles. Configuration expands to Config Maps and Secrets. Network
expands to Services and Ingresses. Storage expands to Persistent Volumes and Persistent Volume
Claims.

LIFECYCLE: the project is ARCHIVED. k8s.io states: "Kubernetes Dashboard is deprecated and
unmaintained." and "The Kubernetes Dashboard project has been archived and is no longer actively
maintained. For new installations, consider using Headlamp." The SIG UI announcement (Sebastian
Florek, "Kubernetes Dashboard Leads") says the project "will be archived and sunset in the coming
days/weeks" and "has had no active contributors for some time" and "as the maintainers, we no longer
have time to work on it either". Recommended successor: Headlamp.
- https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
- https://groups.google.com/g/kubernetes-sig-ui/c/vpYIRDMysek/m/wd2iedUKDwAJ
- https://kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/
- https://headlamp.dev/blog/2026/05/15/kubernetes-dashboard-migration/
- Repo now at https://github.com/kubernetes-retired/dashboard (was github.com/kubernetes/dashboard)
- https://bex.co/blog/2026/07/27/kubernetes-dashboard-headlamp-transition

2.2 WHAT WORKS WELL

- One namespace switcher scoping every list. The namespace selector is a global control at the top
  of the sidebar; every list below is filtered by it. This is the single best pattern in the whole
  product and it is the one stratum should copy verbatim in spirit.
  Source: https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
- The create-from-image wizard is short and prefilled. Field placeholders read from source
  (modules/web/src/create/from/form/template.html): "App name", "Container image", "Number of
  pods", "Namespace", "Description", "Image Pull Secret", "CPU requirement (cores)", "Memory
  requirement (MiB)", "Run command", "Run command arguments". Advanced fields live behind a
  disclosure.
  Source: https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/create/from/form
- List-level health badge rather than per-field colour, and a row action menu with
  scale / restart / logs / expose.
  Source: https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/workloads
- Deployment editor is a form for the common fields with a YAML view for the rest, so a user can
  edit without writing YAML but can still see it.
  Source: https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/workloads

2.3 WHAT DOES NOT WORK WELL (community complaints)

A. NO PER-USER RBAC. The dashboard's own ServiceAccount does the work, whatever human is logged in.
   - CORRECTION to the widely repeated claim: the CURRENT product has no "read-only mode" and no
     skip-login. Both were v2-only flags (v2.7.0 shipped --enable-skip-login with default false,
     "When enabled, the skip button on the login page will be shown"); v7 removed enableSkipLogin
     and enableInsecureLogin from the chart and a token is always required.
     https://github.com/kubernetes-retired/dashboard/blob/master/charts/kubernetes-dashboard/README.md
   - What is true in every version: the dashboard authenticates with a Bearer Token only and the
     documented sample user holds administrative privileges (the docs say that sample user is
     "intended only for education"). There is no per-resource permission layer for the logged-in
     human; the dashboard's own ServiceAccount is what talks to the API.
     https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
     https://github.com/kubernetes-retired/dashboard/blob/master/docs/user/access-control/creating-sample-user.md
   - The read-only complaint is a v2-era complaint, and it still holds in spirit: read-only was
     all-or-nothing with no per-resource layer.
   - GitHub discussion #10437: "K8s-Dashboard OIDC authentication works, but Dashboard ignores user
     / group RBAC" - the body states "Dashboard always uses its own ServiceAccount to access the
     Kubernetes API, so all users get the same permissions". OIDC login succeeds but the dashboard
     does not honour the user's group bindings, so you cannot scope a human user to a namespace.
     0 replies, 1 reaction.
     https://github.com/kubernetes-retired/dashboard/discussions/10437
   - GitHub issue #1014: "Dashboard authentication and authorization" - the long-running core request.
     https://github.com/kubernetes-retired/dashboard/issues/1014
   - GitHub issue #7152 / commit 4795a8f: "Support custom rules for read-only mode" - read-only is
     all-or-nothing, there is no per-resource read-only.
     https://github.com/kubernetes-retired/dashboard/pull/7152
   - GitHub discussion #9405: "How to deploy the dashboard for a namespace only" - the namespace
     scoping the product already has is not exposed as a deployment-time restriction.
     https://github.com/kubernetes-retired/dashboard/discussions/9405
   - GitHub issue #6489: "Kubernetes dashboard is editable in Read Only mode" - a mode that claims to
     be read-only was not reliably read-only.
     https://github.com/kubernetes-retired/dashboard/issues/6489
   - Reddit r/kubernetes: "Any ways to authenticate Kubernetes dashboard without ..." -
     https://www.reddit.com/r/kubernetes/comments/ersq5h/any_ways_to_authenticate_kubernetes_dashboard
   Consensus: very strong, and it is the defining criticism of the product. The pattern: the
   permission model is one global flag plus the underlying cluster RBAC, with no middle layer.

B. Deprecated / archived / unmaintained.
   - The k8s.io docs page itself now carries "Kubernetes Dashboard is deprecated and unmaintained."
   - The helm repo is gone: Reddit r/kubernetes "kubernetes-dashboard helm repository is gone" -
     https://www.reddit.com/r/kubernetes/comments/1r27o01/kubernetes-dashboard_helm_repository_is_gone
   - Reddit r/kubernetes "Are there any better kubernetes dashboard options?" -
     https://www.reddit.com/r/kubernetes/comments/18oxqe4/are_there_any_better_kubernetes_dashboard_options/
   - Reddit r/kubernetes "K8s Dashboards" -
     https://www.reddit.com/r/kubernetes/comments/1fdi6o7/k8s_dashboards/
   Consensus: unanimous. There is no debate about the dashboard's quality - the debate is only about
   which replacement to use. For stratum: a product that stops shipping is dead regardless of how
   good its UI was.

C. Insecure by default.
   - --enable-skip-login bypasses the login screen and uses "the default administrative privileges";
     the docs themselves say it "is insecure and should not be used in production". The flag was
     v2-only and was removed in v7, so this is a historical complaint rather than a live switch.
     https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
   - GitHub issue #2672: "Remove skip login option" -
     https://github.com/kubernetes/dashboard/issues/2672
   - CVE-2018-18264, missing authentication for a critical function: "Kubernetes Dashboard before
     1.10.1 allows attackers to bypass authentication and use Dashboard's Service Account for
     reading secrets within the cluster."
     https://rapid7.com/db/vulnerabilities/cve-2018-18264
     https://api.osv.dev/v1/vulns/CVE-2018-18264
     Fixed in PR #3400 "Security fix (CVE-2018-18264)" and issue #3289 "Fix for unauthenticated
     secret access" (18 comments; the chosen policy was "allow by default, with a list of specific
     exclusions").
     https://github.com/kubernetes-retired/dashboard/pull/3400
     https://github.com/kubernetes-retired/dashboard/issues/3289
   - NOT FOUND: no vulnerability where a MALICIOUS POD NAME causes code execution. The tracker, the
     CVE records and vendor write-ups were checked; the auth-bypass-to-read-secrets class above is
     the real one. Do not repeat the pod-name-to-RCE story.
   - Heptio, "On Securing the Kubernetes Dashboard" (the canonical write-up of the token/exec
     exposure) - https://blog.heptio.com/on-securing-the-kubernetes-dashboard-16b09b1b7aca
   - Pental, "Kubernetes Dashboard Exposed" (field report of an exposed instance) -
     https://pental.io/findings/kubernetes-dashboard-exposed
   - HackerOne report #1350755, "Tokenless GUI Authentication" -
     https://hackerone.com/reports/1350755
   - Reddit r/kubernetes: "Do you deploy Kubernetes dashboard in production" - the canonical thread;
     consensus is that you either do not, or you put it behind a VPN/SSO proxy.
     https://www.reddit.com/r/kubernetes/comments/1ezjemi/do_you_deploy_kubernetes_dashboard_in_production/
   - KubeDojo, "Module 1.5: GUI Security (Kubernetes Dashboard)" (course module on hardening it) -
     https://kube-dojo.github.io/k8s/cks/part1-cluster-setup/module-1.5-gui-security
   Consensus: strong and long-running. Two distinct failure modes: the product hands out admin
   tokens, and the product offers a flag that removes authentication entirely.

D. Cannot install or update apps.
   - GitHub issue #7751: "add feature to support installing/upgrading helm charts applications on
     dashboard" - a long-standing request; the dashboard never shipped a Helm or app-catalog UI.
     The issue was closed by the lifecycle bot and no maintainer ever reviewed it.
     https://github.com/kubernetes/dashboard/issues/7751
   - GitHub issue #9994: "Cannot edit deployment or Secrets when Crossplane is installed in cluster" -
     https://github.com/kubernetes-retired/dashboard/issues/9994
   Consensus: moderate. The dashboard is a viewer/editor of objects somebody else installed. It has
   no notion of "install an app", so every user must already have a YAML file or a terminal.

E. Resource sprawl and raw YAML as the real interface.
   - Reddit r/kubernetes "Do you deploy Kubernetes dashboard in production" and "K8s Dashboards" -
     threads where the recurring advice is that you need kubectl anyway.
     https://www.reddit.com/r/kubernetes/comments/1fdi6o7/k8s_dashboards/
   - GitHub issue #9675: "I can not install kubernetes-dashboard with helm" -
     https://github.com/kubernetes-retired/dashboard/issues/9675
   Consensus: moderate.

F. The UI shows actions you are not allowed to use; the only signal is a 403 in the network tab.
   - GitHub issue #5271 - a maintainer answers: "We do not hide but rather fail on action and show
     the error information from the api server." 7 comments.
     https://github.com/kubernetes-retired/dashboard/issues/5271
   - GitHub issue #7632 - same class of complaint.
     https://github.com/kubernetes-retired/dashboard/issues/7632
   Consensus: moderate, and this is the design choice that hurts most in a multi-tenant cluster.

G. The namespace switcher, the product's best idea, is broken for exactly the users who need it.
   - GitHub issue #8496 - the dropdown lists every namespace the DASHBOARD can see, not the ones the
     user can, and the requester asks for "a programmatic way to modify the list of namespaces
     returned by /api/v1/namespace endpoint" so RBAC-limited multi-tenant users get a usable
     list. ~15 comments, closed as not planned.
     https://github.com/kubernetes-retired/dashboard/issues/8496
   - GitHub issue #6405 (9 comments) and issue #9547 (12 comments) - the dropdown is too small to
     scan.
     https://github.com/kubernetes-retired/dashboard/issues/6405
     https://github.com/kubernetes-retired/dashboard/issues/9547
   Consensus: high. The same control is the product's strongest idea and its most complained-about
   component.

H. The YAML editor is the real interface, and it is not good.
   - GitHub issue #1221 - 14 comments on the YAML editor's usability; issues #3263, #814, #813 and
     #807 are the same complaint at smaller scale.
     https://github.com/kubernetes-retired/dashboard/issues/1221
     https://github.com/kubernetes-retired/dashboard/issues/3263
   Consensus: moderate.

I. Exec into a pod is unreliable.
   - GitHub issue #7320. https://github.com/kubernetes-retired/dashboard/issues/7320

J. The sample user is bound to cluster-admin, so the documented onboarding path hands out full
   cluster access.
   - The docs' own sample-user page creates a ServiceAccount bound to the cluster-admin ClusterRole
     and says the account "is for educational purposes only".
     https://github.com/kubernetes-retired/dashboard/blob/master/docs/user/access-control/creating-sample-user.md

2.4 TERMINOLOGY (the product's own words)

- The product's noun for the thing you manage is NOT "app". The nav says "Workloads" and the
  children are the Kubernetes controller kinds: Deployments, Replica Sets, Replication
  Controllers, Stateful Sets, Daemon Sets, Jobs, Cron Jobs, Pods. "Workload" is the umbrella term.
- But the create-from-image wizard still asks for "App name" (max 24 chars), next to "Container
  image", "Number of pods", "Namespace", "Description", "Image Pull Secret", "CPU requirement
  (cores)", "Memory requirement (MiB)", "Run command", "Run command arguments". So "app" and
  "workload" coexist inside one product, and the wizard's noun and the nav's noun disagree.
  Source: modules/web/src/create/from/form/template.html
- "Config and Storage" (one nav item) covers Config Maps, Secrets, Persistent Volume Claims and
  Storage Classes - config and storage share a bucket because in Kubernetes they are both
  namespaced objects.
- "Cluster" covers the control-plane nouns: Nodes, Namespaces, Events, Roles, Role Bindings,
  Cluster Roles, Cluster Role Bindings, Service Accounts, Network Policies, Persistent Volumes.
- "Custom Resource Definitions" is a top-level nav item, and CRD groups are pinned into the
  sidebar at runtime. The IA openly admits unknown resource kinds.
- The login screen has exactly one field, "Bearer token" (modules/web/src/login/template.html).
  No kubeconfig picker, no external IdP picker, no X.509 option.
- Namespaces are the unit of scope, and the switcher offers "Select namespace..." and "All
  namespaces" with an optgroup "NAMESPACES".
- There is no product verb for "install an app", "rollback" or "retry". The verbs are Kubernetes
  verbs: create, edit, scale, restart, delete, expose, logs, exec.
- LESSON FOR STRATUM: the vocabulary is borrowed wholesale from the platform API. It is accurate,
  but it leaks the substrate to the user and it creates a naming collision inside a single screen
  ("App name" for a Deployment). stratum should name things by ROLE - machine, origin, component,
  set, client link, snapshot - not by the substrate, and never mix two words for one thing.

2.5 SEPARATING "INSTALL AN APP" FROM "CONFIGURE AN APP"

- INSTALL: Workloads -> (Create from image | Create from file | Create from YAML). There is no
  catalog and no template gallery; you supply an image name or a manifest.
  Source: https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/create
- CONFIGURE: Workloads -> Deployments -> Edit (form + YAML view); Configuration -> Config Maps and
  Secrets (create/edit objects, including the "Create Secret" form at
  modules/web/src/create/from/form/createsecret); More Resources -> Service Accounts, Cluster Roles,
  Roles.
- The separation is CLEAN in principle and WEAK in practice: the create-from-form wizard mixes
  install and configure in one form (name + image + replicas + namespace + resources + command), so
  it is really "create an object", not "install an app".
- KEY LIMITATION for stratum: the dashboard has no second dimension of "what is installed here" vs
  "how it is configured". That dimension exists in Portainer (catalog vs instance) and in Daytona
  (devcontainer vs preferences). Stratum should have it too.

2.6 PERSISTENT VS TEMPORARY / EPHEMERAL

- Pods are ephemeral by definition; Deployments and StatefulSets are the durable unit; Persistent
  Volume Claims are the persistent artifact.
- The dashboard signals a pod that was recreated by showing the pod's age and a "restarted" count in
  the Events column, and by the owner reference on the list row.
- There is no ephemeral environment concept at the workload level; pods come and go but the UI never
  frames that as a feature.

2.7 OPERATIONAL STATUS AND FAILED INSTALLS

- Pod status conditions and container readiness are shown per row; a list-level badge summarises
  (Healthy / Progressing / Warning).
- Failures surface as:
  - Events on the workload (e.g. ReplicaFailure, FailedScheduling, ImagePullBackOff) rendered
    inline in the detail view and in the list.
  - The workload "Details" screen with a conditions block.
  - Row actions: scale, restart, logs, expose, edit.
- Rollback: the dashboard edits a live object. There is NO rollback. Apply is in-place, and the
  previous spec is not kept. This is the sharpest contrast with Portainer (which has a named
  Update & Rollback) and with kubectl (which has rollout undo). GitOps tools add rollback
  because the dashboard does not.
- HEALTH CHECKS: the dashboard shows the pod's readiness probes but does not let you author them.

2.8 HOW IT REDUCES DECISIONS

- The namespace switcher is one control that removes a decision from every screen.
- The create-from-image wizard prefills name, namespace, replicas and image pull policy.
- Advanced fields are hidden behind a disclosure so the common path is 3 fields.
- The action menu on a row replaces per-column buttons with one place to look.

2.9 INTERACTION PATTERNS WORTH ADOPTING

- Global scope switcher (namespace -> stratum: machine or set).
- One global scope control that every list respects, rather than a per-page filter.
- Short prefilled creation form with advanced fields behind a disclosure.
- One row action menu instead of many inline buttons.
- List-level health badge instead of colouring individual cells.
- The product's biggest lesson is NEGATIVE: never ship a "skip login" or a global read-only flag.
  Use per-object permission from the start.

2.10 MAPPING ONTO STRATUM CONCEPTS

- machine -> the namespace switcher is the shape to copy, but the scope must be a machine, and there
  must be an "all machines" scope too.
- origin -> no analogue; Kubernetes has provider configs as cluster-scoped settings, not as objects
  you create.
- component -> Deployments/StatefulSets are the closest: a declared, named thing with a desired
  state and a live status. The dashboard's "desired vs live" split is exactly what stratum's
  component apply needs: plan (desired) vs status (live).
- set -> the dashboard has no analogue. Note the one near miss: "More Resources" and "Cluster Roles"
  are groupings of resources, not groupings of targets.
- client link -> no analogue. A dashboard is a server-rendered admin surface; it never dials out to
  your laptop.
- snapshot -> no analogue. A Pod's restart is not a snapshot.
- PURE UI vs BACKEND: the scope switcher, the short prefilled form and the row action menu are pure
  UI. Namespace-style scoping of an API is a backend change if stratum has no server-side scope
  parameter yet. The absence of rollback in the dashboard is a backend gap stratum should not copy:
  stratum's apply layer already produces a plan, so snapshot-before-apply is a natural backend
  addition.

================================================================================
3. DAYTONA (daytona.io)
================================================================================

3.1 ACTUAL TOP-LEVEL NAVIGATION ITEMS

The OSS repository github.com/daytonaio/daytona is ARCHIVED. Its README states: "This repository is
no longer maintained. As of June 2026, Daytona's core development has moved to a private codebase.
This repository will receive no further updates, fixes, or releases." The repo now contains only
README.md and assets. Verified via the GitHub API.
- https://github.com/daytonaio/daytona

Archived dashboard sidebar, read from source at tag v0.190.0
(apps/dashboard/src/components/Sidebar.tsx), grouped:
Group "Sandboxes":
- Sandboxes
- Snapshots
- Registries
- Volumes
- Audit Logs
- API Keys
- Webhooks
- Limits
- Members
- Settings
Group "Misc":
- Playground
Group "Settings":
- Account Settings
- Invitations
- Onboarding
Group "Billing":
- Spending
- Wallet
Group "Infrastructure":
- Regions
- Runners

Current v2 documentation nav (daytona.io/docs):
Platform: Organizations, API Keys, SSO, Limits, Billing, Linked Accounts, Troubleshooting
Resources: Sandboxes, Snapshots, Warm Pools, Declarative Builder, Volumes, Regions
Also has a command palette (Cmd+K) over the same nav items.

THE v2 SIDEBAR COULD NOT BE VERIFIED. The v2 dashboard source is private (the repo was archived
and the code removed; "core development moved to a private codebase" in June 2026) and the live
app renders no nav to a fetcher. The v2 route names are recoverable only from the first-party
machine-readable doc index: sandboxes, projects, images, reservations, regions, settings,
billing/wallet, keys, registries, volumes, secrets, members, roles, webhooks, spending, snapshots,
service-accounts, playground, audit-logs, runners, limits, sso.
Source: https://www.daytona.com/llms-full.txt
So: the v0 nav above is read from source and is exact; the v2 nav is a list of ROUTES, not a
verified list of sidebar labels. Anything claiming a v2 sidebar label list is guessing.

3.2 WHAT WORKS WELL

- Snapshot as a first-class, cloneable artifact. A snapshot is a named, reusable saved machine
  state; a sandbox is created FROM a snapshot. That is the one-to-one match for stratum's
  "snapshot" concept and the best idea in this whole study.
  Source: https://www.daytona.io/docs/en/snapshots
- Warm pools. A pool of pre-started sandboxes that are handed out on demand. This decouples "warm"
  from "cheap" without asking the user to manage a machine lifecycle.
  Source: https://www.daytona.io/docs/en/warm-pools
- Declarative Builder. The toolchain an environment should have is declared as configuration rather
  than assembled by hand in the UI. This is the closest analogue to stratum's "component".
  Source: https://www.daytona.io/docs/en/
- CLI-first with a thin dashboard. The documented flow is: create an account -> get an API key ->
  save DAYTONA_API_KEY -> install the CLI -> "daytona-v0 create --name hello" -> "daytona-v0 exec
  hello -- python3 -c 'print("Hello World")'". One command creates a machine.
  Source: https://www.daytona.io/docs
- Command palette over the whole nav (Cmd+K). Source:
  https://github.com/daytonaio/daytona/blob/v0.190.0/apps/dashboard/src/components/Sidebar.tsx
- Command palette navigates by "Go to <label>" for every nav item - the nav is fully addressable.

3.3 WHAT DOES NOT WORK WELL (community complaints)

A. DOCS - the repo went closed and the docs lost their source.
   - The README of the archived repo: "As of June 2026, Daytona's core development has moved to a
     private codebase. This repository will receive no further updates, fixes, or releases." Docs
     and code are now split across repos (daytona/docs, daytona/clients, daytona/guides, daytona/provisioner),
     so a user following a docs snippet has to guess which of four repos it belongs to.
     https://github.com/daytonaio/daytona
   - GitHub issue #1897 "Is there any documentation for running Daytona locally?" (opened May 2025).
     A maintainer replied that "an official local setup was in progress, with devcontainer setup as
     the easiest current method"; the guide was published five months later, in October 2025, at
     daytona.io/docs/en/oss-deployment/. 5 comments, 4 thumbs-up reactions.
     https://github.com/daytonaio/daytona/issues/1897
   - GitHub issue #4232 "K8s Self-Hosted Deployment Issues - Runner Cannot Connect to API
     (containerd clusters)" - the self-hosted path has real holes.
     https://github.com/daytonaio/daytona/issues/4232
   - GitHub issue in restyler/awesome-sandbox #2 "Daytona self-hosting" - the community's own
     tracker for the gap. https://github.com/restyler/awesome-sandbox/issues/2
   - GitHub daytona/clients#937 "Dashboard Get Started example fails on SDK 2.x: daytona.create()
     moved to daytona.v0.create()" - the documented example does not run against the current SDK.
     https://github.com/daytona/clients/issues/937
   - GitHub daytona/clients#960 "Migration guide: translate 0.x auto-stop / auto-delete lifecycle
     settings to v2" - the lifecycle semantics changed and needed a translation layer.
     https://github.com/daytona/clients/issues/960
   - Show HN thread (Mar 2024) comments flag the docs as thin relative to the ambition:
     https://news.ycombinator.com/item?id=39616709
   - GitHub issue #4881 "CLI help and generated docs have no Examples sections" - neither humans
     nor agents can discover the correct command invocations from the reference itself. OPEN,
     0 comments. https://github.com/daytonaio/daytona/issues/4881
   - GitHub daytona/clients#369 - six doc-accuracy and migration-UX fixes closed in four days,
     because the published docs contradicted the SDK, including on delete() semantics.
     https://github.com/daytona/clients/issues/369
   Consensus: moderate but structurally significant. For a project aimed at agents that read docs
   programmatically, "the example in the docs does not compile" is the worst possible failure.

B. PRICING - repeated changes, a credit burn shock, and no low-balance warning.
   - The GPU rate rise itself is THIRD-PARTY REPORTED, not a community complaint: UsagePricing,
     dated 2026-11-23: "Daytona raises GPU sandbox rates, B300 up 27% to $8.99 an hour on demand".
     https://www.usagepricing.com/blueprint/activity/daytona-2026-11-23-gpu-sandbox-price-increase
     NOT FOUND: a first-party or community complaint specifically about a price INCREASE.
   - GitHub issue #4791 - a 2 vCPU / 4 GB / 10 GB sandbox running for ONE hour burned almost $5 of
     credits; the reporter says "normally this would last me weeks". CLOSED, 1 comment.
     https://github.com/daytonaio/daytona/issues/4791
   - GitHub issue #4416 - there is no proactive low-balance alert, so the first sign of a depleted
     balance is a FAILED sandbox creation, and the balance is only visible at
     /dashboard/billing/wallet. OPEN, 0 comments.
     https://github.com/daytonaio/daytona/issues/4416
   - Reddit r/AI_Agents "Daytona at $1B, Modal at $4.65B, and E2B's CEO says sandboxes are ..." -
     https://www.reddit.com/r/AI_Agents/comments/1y7nq7b/daytona_at_1b_modal_at_465b_and_e2bs_ceo_says/
   - Reddit r/AI_Agents "best daytona io alternative for persistent agents?" - a churn thread.
     https://www.reddit.com/r/AI_Agents/comments/1ua4fvp/best_daytona_io_alternative_for_persistent_agents/
   - Reddit r/AI_Agents "How are you actually using agent sandboxes like E2B or Daytona?" -
     https://www.reddit.com/r/AI_Agents/comments/1unl2r3/how_are_you_actually_using_agent_sandboxes_like/
   - Third-party pricing trackers that exist specifically because the pricing moves:
     https://botperch.com/providers/daytona/ , https://www.activepieces.com/blog/daytona-pricing-2026-sandbox-costs-and-free-credits
   - Free credit limits: https://agentdeals.dev/vendor/daytona
   Consensus: moderate. Nobody is angry, but the money pages are written by third parties and
   there is a standing "what are you actually using" thread, which is what churn looks like
   before churn.
   LESSON FOR STRATUM: cost is a first-class status signal. Daytona makes a user discover a zero
   balance by watching a creation fail. stratum should show remaining budget/quota BEFORE the
   apply, and never let a spend decision be discovered by a failure.

C. SELF-HOSTING - the OSS story was closed.
   - The single strongest self-hosting complaint is the archival itself: as of June 2026 the core
     moved to a private codebase, so the self-hosted build is frozen at v0.190.0 with no security
     patches. Anyone running self-hosted today is running unmaintained code.
     https://github.com/daytonaio/daytona
   - The "Self-host your Dev Environment Manager on Any Machine" announcement thread:
     https://www.reddit.com/r/selfhosted/comments/1b87jty/selfhost_your_dev_environment_manager_on_any/
   - Reddit r/selfhosted "Daytona.io" (Mar 2024, the launch thread):
     https://www.reddit.com/r/selfhosted/comments/1bca46a/daytonaio/
   - The local-API-key question was raised in issue #1897 by a commenter asking "whether the local
     API key was open-sourced" - the answer being no.
   - GitHub issue #5078 - the dashboard's webhook management does not pass a self-hosted Svix API URL
     to svix-react, so browser calls fall back to https://api.svix.com even when
     SVIX_SERVER_URL=http://svix.svc.cluster.local:8071 is set. The self-hosted deployment leaks
     to the vendor SaaS. OPEN, 1 comment.
     https://github.com/daytonaio/daytona/issues/5078
   - GitHub issue #4680 - one sandbox grew to 31.2G, its backup image to 31.8G, the runner volume to
     109G and the host root disk hit 100% (Docker-in-Docker with the vfs storage driver). OPEN,
     0 comments. Self-hosted storage growth is unbounded and unannounced.
     https://github.com/daytonaio/daytona/issues/4680
   Consensus: strong and decisive, and it is a strategic rather than a cosmetic failure.

D. NAMING CHURN.
   - The product has renamed its core nouns repeatedly: dev env manager -> sandbox -> workspace ->
     v0 -> v2, with separate migration guides (migrate-from-v0, upgrade-to-v2) and per-repo issue
     trackers (clients#937, clients#960).
   - https://www.daytona.io/docs/en/upgrade-to-v2.md
   - https://www.daytona.com/docs/migrate-from-v0
   Consensus: moderate. Two migration guides for a product that is a year old is a lot of ceremony.

E. Lifecycle surprises.
   - The 0.x auto-stop / auto-delete lifecycle settings had to be translated for v2 (clients#960),
     which means a user who relied on "auto-delete on stop" in 0.x had to learn new semantics.
   - "Daytona is moving to cursor-based pagination" - a breaking API change shipped as an update
     note. https://www.daytona.io/dotfiles/updates/daytona-is-moving-to-cursor-based-pagination
   Consensus: moderate.

F. NOT FOUND - I did not find a well-supported community complaint specifically about Daytona
   dashboard empty states or about a named-org RBAC model. The evidence base is thin in general:
   Daytona is young, its repo is archived, and most discussion lives in vendor update notes rather
   than community threads. Stated plainly rather than padded.
   Also NOT FOUND: any Reddit thread body I could read (Reddit blocked the fetcher on both www and
   old, and search.json returned HTML), so only Reddit titles and URLs are citable and no Reddit
   vote counts are quoted anywhere in this report; a complaint about a credit-based to
   pay-as-you-go switch; a complaint about a surprise invoice; a `daytona new` command; and any use
   of "prebuild" or "devcontainer" in the current v2 docs (0 hits in the doc index).

3.4 TERMINOLOGY (the product's own words)

- SANDBOX is the noun for the machine. Not "workspace", not "dev environment", not "instance", not
  "project". The nav item is "Sandboxes" and the CLI verb is `daytona create`. One word for one
  thing.
- SNAPSHOT is the cloneable artifact: a named, reusable saved machine state that you create a
  sandbox FROM. It has its own top-level nav item, separate from Sandboxes.
- The lifecycle adjectives are POLICY, not type: "persistent sandbox" versus "ephemeral sandbox",
  with auto-stop / auto-delete / auto-archive timers (details in 3.6).
- REGISTRIES in the nav means container registry CREDENTIALS, not a place where sandboxes live.
  VOLUMES are persistent disk attachments that outlive a sandbox.
- PLAYGROUND is the scratch space, and it is deliberately parked in its own "Misc" group so it
  does not compete with Sandboxes.
- INFRASTRUCTURE is a nav group of Regions and Runners. A runner is the machine Daytona itself
  provisions, i.e. the same noun in a different role, which is a reminder that the product name
  for "the thing I run" and "the thing you run" are not the same.
- SETTINGS group is Account Settings, Invitations, Onboarding. ONBOARDING is a nav item you can go
  back to, not a one-time wizard you fall into. That is the right shape for a product that has to
  teach API keys, orgs and quota.
- BILLING group is Spending and Wallet. Spending is a separate noun from Wallet, because the
  question a user has is "what did I burn", not "what do I have".
- v2 route vocabulary adds Projects, Images, Reservations, Service Accounts, Secrets, Roles and
  SSO, which is where the naming churn of 3.4/D below comes from.
  Source: https://www.daytona.com/llms-full.txt
- LESSON FOR STRATUM: Daytona proves one noun per thing is achievable, and it proves the two nouns
  stratum needs are already distinct in the market: the machine ("sandbox") and the saved state
  ("snapshot"). What Daytona does NOT have is a noun for a named GROUP of machines - there is no
  equivalent of stratum's "set". That gap is stratum's opportunity. Do not make the user learn
  "machine" vs "snapshot" vs "set" from scratch; inherit the vocabulary that already exists.

3.5 SEPARATING "INSTALL AN APP" FROM "CONFIGURE AN APP"

- INSTALL / define the toolchain: the Declarative Builder (devcontainer definition) or a template
  that points at one. This is declarative and version-controlled, not a UI form.
  Source: https://www.daytona.io/docs/en/
- CONFIGURE: dashboard settings, provider credentials, API keys, and per-sandbox preferences.
- The cleanest boundary of the three: "what is in the machine" is a file, "how the platform behaves"
  is settings. But note that Daytona v2 removed the older devcontainer/target surface in favour of
  the Declarative Builder, so the boundary moved once.

3.6 PERSISTENT VS TEMPORARY / EPHEMERAL (Dayton's strongest idea)

- SNAPSHOT: a named, reusable saved machine state. You create a sandbox FROM a snapshot, so a
  snapshot is the unit of "this is what my machine looks like". The snapshot table columns are
  exactly "Snapshot", "vCPU", "Memory", "Storage", "GPU", "Sandbox Class" - e.g. "daytona-small"
  is 1 vCPU, 1 GiB memory, 3 GiB storage, class "Container". Creation takes the snapshot name in
  one field: `daytona.v0.create({snapshot: 'daytona-small'})` or
  `daytona-v0 create --snapshot daytona-small`. Note the constraint: "VM sandboxes can currently
  only be created from existing VM snapshots."
  Source: https://www.daytona.io/docs/en/sandboxes , https://www.daytona.io/docs/en/snapshots
- PERSISTENT SANDBOX: a long-lived sandbox that keeps its filesystem across stops.
- EPHEMERAL / DAILY SANDBOX: the exact vocabulary is "persistent sandbox" (the standard type,
  controlled by auto-stop / auto-delete / auto-archive) versus "ephemeral sandbox", created with
  the `ephemeral` field or the "auto-delete 0" pattern (CLI `--auto-delete 0`). A third kind,
  "spot GPU sandbox", uses `spot: true` and may be terminated without warning, recording
  `spotEvictedAt`. The docs list lifecycle sections "Auto-stop sandboxes", "Auto-delete sandboxes",
  "Auto-archive sandboxes" and "Wall-clock TTL".
  Source: https://www.daytona.io/docs/en/sandboxes
- WARM POOL: pre-started sandboxes kept hot for instant hand-off.
  Source: https://www.daytona.io/docs/en/warm-pools
- The lifecycle is expressed as POLICY (auto-stop, auto-delete, auto-archive, with timers) rather
  than as a one-off user action. That is the key idea: the machine has a lifecycle contract.
- Persistence is a separate concept from the sandbox itself:
  https://www.daytona.io/docs/en/persistence

3.7 OPERATIONAL STATUS AND FAILED INSTALLS

- Sandbox state machine is explicit: starting -> running -> stopped -> archived / error. The
  dashboard shows the state and the reason.
- Auto-start / auto-stop / auto-archive policies with timers; the timers are visible.
- Logs are tailed through the CLI rather than the dashboard (daytona-v0 exec / logs), which is a
  gap: the dashboard is not the place you debug a failed boot.
- "Failed install" for Daytona is usually a failed sandbox start, not a failed app install, because
  the toolchain is baked into a snapshot or devcontainer image. The blast radius of a bad template
  is a machine, not a running process.
- Practical implication for stratum: stratum's "component install failed" is the equivalent of
  Daytona's "sandbox failed to start", and Daytona handles it by pre-baking the toolchain into an
  image. Stratum already has the same shape with snapshots: a machine can be snapshotted with its
  components already installed, so a bad component install can be rolled back by discarding the
  machine rather than debugging it.

3.8 HOW IT REDUCES DECISIONS

- One command: "daytona-v0 create --name hello" then "daytona-v0 exec hello -- <cmd>".
- Templates and the Declarative Builder pre-fill the whole toolchain, so the user never chooses
  an OS, a language runtime or a package manager.
- Warm pools remove the "do I wait for a machine?" decision entirely.
- Naming is explicit but single-field: --name.
- Auto-lifecycle policies remove the "when do I stop this?" decision.

3.9 INTERACTION PATTERNS WORTH ADOPTING

- Snapshot as a first-class artifact you can create a machine from. This maps 1:1 to stratum's
  snapshot concept and is the single best pattern in this study.
- Lifecycle as a policy with a visible timer, not as a button you press.
- Warm pool / pre-start: the machine exists before the user asks for it.
- Command palette over the whole nav.
- CLI-first: the dashboard is a view of CLI-addressable objects.
- Auto-naming: machines get a generated name unless you override it.

3.10 MAPPING ONTO STRATUM CONCEPTS

- machine -> Daytons sandbox. Direct match: a remote host you provision, with a lifecycle state.
- origin -> Daytona dropped the provider/target vocabulary in v2 in favour of "Bring Your Own
  Compute" and Regions, which is a WEAKER model than stratum's explicit origin plugin. Take the
  lesson as a negative: do not bury the origin inside the creation form. Keep origin visible as a
  property of the machine and as a filter.
- component -> the Declarative Builder is the best model found for a component: a declared,
  versionable definition of what should be on the machine, plus a status that says whether it is.
- set -> NO analogue anywhere in Daytona. Warm Pools are a pool of interchangeable machines, not a
  named group with shared configuration. This is the concept stratum has that none of the three
  competitors have; it deserves first-class design.
- client link -> Daytona has a web terminal (https://www.daytona.io/docs/en/web-terminal.md) and
  the CLI, which is the nearest thing to a client link: the thing on your laptop that reaches the
  machine. Daytona keeps it in the CLI and the browser terminal rather than in a first-class
  "Links" object. Stratum's "client link" (t3, terminal/browser) SHOULD be a first-class object
  with its own list, its own health, and its own stale-detection - because in stratum the link is
  a piece of state that can break and must be re-pointed, which none of these three products has
  to deal with.
- snapshot -> direct match. Copy the concept and the naming.
- PURE UI vs BACKEND: Daytona shows that snapshot-as-artifact, lifecycle policies and warm pools
  are all backend features. The command palette, the Cmd+K "Go to <label>" navigation and the
  one-command create are pure UI over an existing API.

================================================================================
4. CROSS-CUTTING SYNTHESIS FOR STRATUM
================================================================================

4.1 TOP-LEVEL NAV CANDIDATE (raw material for an IA comparison)

Portainer (global + per-environment, environment-scoped):
  Home | Templates(Application,Custom) | Stacks | Services | Containers | Images | Networks |
  Volumes | Configs | Secrets | Events | Host | Registries | Workflows* | Sources* |
  Edge Groups* | Edge Stacks* | Edge Jobs* | Edge Configurations* | Waiting Room* | Edge Templates* |
  Users | Teams | Roles | Environments | Groups | Tags | Licenses | Logs | Activity |
  Notifications | General | Shared Credentials | Update & Rollback | Get Help
  (* = Business Edition only)

Kubernetes Dashboard v2 docs nav (what k8s.io still shows):
  Overview | Workloads | Network | Storage | Configuration | Cluster

Kubernetes Dashboard v7 shipped nav (from source):
  Workloads | Service | Config and Storage | Cluster | Custom Resource Definitions | Settings

Daytona v2 docs nav:
  Sandboxes | Snapshots | Warm Pools | Declarative Builder | Volumes | Regions | Organizations |
  API Keys | SSO | Limits | Billing | Linked Accounts | Troubleshooting

Daytona v0.190.0 dashboard source nav:
  Sandboxes | Snapshots | Registries | Volumes | Audit Logs | API Keys | Webhooks | Limits |
  Members | Settings | Playground | Account Settings | Invitations | Onboarding | Spending |
  Wallet | Regions | Runners

OBSERVATION: all three products that are still alive put their PRIMARY OBJECT first and
everything else behind it (Portainer: environment-scoped, no global object list; Daytona:
Sandboxes first; Kubernetes Dashboard: Workloads first, with Overview as a dashboard landing
page). None of them put settings in the primary column - Portainer and Daytona push them to the
bottom, Kubernetes Dashboard keeps them in a separate last group. That is a rule worth stealing:
STRATUM'S PRIMARY COLUMN SHOULD BE MACHINES, AND EVERYTHING ELSE SHOULD SIT BELOW IT.

4.2 THE FOUR IA DIMENSIONS, SIDE BY SIDE

Dimension A - install vs configure:
  Portainer: CLEANEST. Catalog (Templates) creates; editor (Stack details, container Edit,
    Configs, Secrets) configures. Two different screens, two different verbs.
  Kubernetes Dashboard: WEAK. Only one verb, "create an object", with a form that mixes both.
  Daytona: CLEAN BUT MOVED. Declarative Builder defines the toolchain; settings configure the
    platform. The boundary moved once in v2, which is the warning.
  STRATUM: should adopt Portainer's split - a component catalog that produces an instance, and an
  instance property editor - and add the third layer Portainer lacks: the component DEFINITION
    (install script + contract) as a distinct object from the component INSTANCE on a machine.

Dimension B - persistent vs ephemeral:
  Portainer: container (disposable) vs stack (durable) vs volume (the persistent artifact). No
    ephemeral environment concept.
  Kubernetes Dashboard: pod vs deployment vs PVC. No ephemeral concept.
  Daytona: THE ONLY ONE WITH A REAL ANSWER. Snapshot (reusable saved state) vs persistent sandbox
    vs ephemeral sandbox, plus warm pools and lifecycle policies.
  STRATUM: adopt Daytona's answer. Snapshot already exists in stratum; it needs the "clone a
    machine from this snapshot" affordance and the lifecycle-policy concept, and the ephemeral mode
    needs to be a first-class choice at creation time, not an afterthought.

Dimension C - status and failure:
  Portainer: per-object status + Events + Pull and redeploy + Update & Rollback. No global
    "what is broken" view.
  Kubernetes Dashboard: per-row health badge + workload events + row action menu. NO ROLLBACK at all.
  Daytona: explicit state machine + lifecycle policies; but logs live in the CLI, not the dashboard.
  STRATUM: needs a single "what needs attention" surface that none of the three has. Stratum
    already has `stratum status` and `stratum doctor` in the CLI; surfacing those in the UI is the
    single highest-value thing in this study. Also needs rollback: snapshot the machine before
    applying a component, so a failed install is undone by discarding and recreating rather than
    by debugging.

Dimension D - number of decisions:
  Portainer: templates + auto-detected local environment + default admin name + a Skip button on
    every optional step.
  Kubernetes Dashboard: namespace switcher + 3-field prefilled create form + advanced fields behind
    a disclosure.
  Daytona: one command + declarative builder + warm pools + lifecycle policies + auto-naming.
  STRATUM: adopt the "disclosure" pattern for advanced fields, the "skip" affordance on optional
    steps, and generated names. And adopt Portainer's setup-token idea for first run.

4.3 PATTERNS TO ADOPT (ranked)

1. Snapshot as a first-class, cloneable artifact (Daytona). Machine -> create from snapshot.
2. One global scope switcher that every list respects (Kubernetes Dashboard namespace switcher).
   For stratum: scope by machine, or by set.
3. Lifecycle as a visible policy with a timer (Daytona auto-stop / auto-archive).
4. Catalog for install, property editor for configure, never the same screen (Portainer).
5. setup token on first run instead of a default credential (Portainer).
6. A global "what needs attention" view (none of the three has it; stratum's `status` and `doctor`
   already compute it).
7. Row action menu with the verbs you actually use, one place to look (Kubernetes Dashboard).
8. Advanced fields behind a disclosure (Kubernetes Dashboard).
9. Command palette over the whole nav (Daytona Cmd+K).
10. Rollback via snapshot-before-apply. NOTE: neither Kubernetes Dashboard NOR Portainer offers a
    real rollback. Portainer's "Update & Rollback" schedules Edge Agent IMAGES and explicitly does
    not restore a backup or database, and a failed rollback cannot be retried. Kubernetes Dashboard
    has no rollback at all - kubectl's rollout undo exists only because the dashboard does not.
    Stratum's snapshot concept is the natural place to build one, and this is a genuine gap in all
    three competitors.

PATTERNS TO AVOID (each with the product that demonstrates the failure):
- An edition-upsell badge or banner in the product (Portainer issue #8452, 217 upvotes).
- A global read-only flag and a skip-login flag (Kubernetes Dashboard, both v2-era flags).
- Splitting the fleet/admin vocabulary across two products so the docs and the code live in
  different repos (Daytona, archived repo).
- Separately versioned agents that must match the server (Portainer agent version skew).
- Renaming the core noun (Daytona sandbox/workspace/v0/v2, two migration guides).
- An environment selector with no explicit empty state when nothing is selected. Portainer's own
  fix is the pattern to copy: the panel renders "Environment:" and "None selected", plus a
  "Clear environment" control.

4.4 BACKEND vs PURE UI SUMMARY

PURE UI (no backend change):
- Scope switcher rendering (Kubernetes Dashboard namespace switcher pattern).
- Catalog-vs-editor split, if the catalogue data already exists as templates (Portainer).
- Row action menus, disclosure of advanced fields, status badges.
- Command palette / Cmd+K over an existing nav (Daytona).
- Auto-generated names, skip buttons, progress states.
- One "Pull and redeploy"-style single verb, IF the backend already has an apply endpoint.

BACKEND (needs new server capability):
- machine as a first-class object with a lifecycle state machine (Daytona sandbox).
- origin as a first-class object, not a hidden property of a connection (Portainer lacks this;
  Daytona weakened it).
- snapshot as a clonable artifact and snapshot-before-apply rollback.
- set as a first-class named group of machines (NONE of the three has this).
- client link as a first-class object with health and stale detection (NONE of the three has this).
- component definition vs component instance as two resources.
- a global "what needs attention" query (stratum `status --live` already computes part of this).
- lifecycle policies (auto-stop / auto-archive timers).
- per-object permissions (never a global read-only flag).

4.5 OPEN GAPS WHERE I FOUND NO EVIDENCE (stated plainly)

- I did not find a well-evidenced community complaint about Daytons dashboard EMPTY STATES. The
  product is young, its repo is archived and most discussion is in vendor update notes.
- I did not find a complaint about KUBERNETES DASHBOARD onboarding being good; the onboarding
  complaints I found are about AUTHENTICATION, not first-run flow, so the onboarding section for
  Kubernetes Dashboard is thin.
- I did not find a PORTAINER complaint specifically about empty states.
- CLOSED GAP: I now HAVE a verified PORTAINER CE vs BE feature-gate list. It is not in the sidebar
  source, it is in the runtime feature-flag table
  (app/react/portainer/feature-flags/feature-flags.service.ts:17-46), which marks the operational
  capabilities BE-only: stack and container webhooks, image-up-to-date indicator,
  pull-image-on-redeploy, force redeployment, activity audit log, S3 backup and restore, registry
  management, RBAC roles, enforce-deployment-options, Kubernetes resource-pool quotas, external
  LDAP, custom login banner, plus the Edge and Kubernetes provisioning flags.
- I did not find a DAYTONA v2 sidebar label list. The v2 dashboard source is private and the live
  app renders no nav to a fetcher, so the v2 nav in this report is a list of ROUTES from the
  first-party doc index, not verified labels. The v0 nav in 3.1 IS read from source and is exact.
- NOT FOUND for KUBERNETES DASHBOARD: any vulnerability where a malicious pod name causes code
  execution. The auth-bypass-to-read-secrets class (CVE-2018-18264) is the real one. Also NOT
  FOUND: any Hacker News thread read, any Stack Overflow thread fetched, and every Reddit
  upvote/comment count - only titles and URLs are citable for Reddit.
- CORRECTION carried into the report: the current Kubernetes Dashboard has no "read-only mode"
  and no skip-login flag. Both were v2-only. The "read-only by default" complaint is real for v2
  and is preserved in 2.3 as a historical complaint, but it is NOT a description of the shipped
  v7 product.
- Reddit vote counts were generally not visible in search snippets, so counts are given only where
  visible (Portainer issue #8452 = 217 reactions on the body; Daytona issue #1897 = 4 reactions).
  I did not estimate the rest.
- COMPANION REPORTS (longer, per-product, same evidence standard, all ASCII):
  docs/design/redesign/research/portainer.md
  docs/design/redesign/research/kubernetes-dashboard.md
  docs/design/redesign/research/daytona.md
  All three live in the ui-redesign worktree next to this file.

================================================================================
5. URLS USED (one per line, with label)
================================================================================

https://github.com/portainer/portainer/tree/release/2.45/app/react/sidebar - Portainer sidebar source tree (nav labels, first-party)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/Sidebar.tsx - Portainer global sidebar source (Home, section order)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/DockerSidebar.tsx - Portainer Docker env sidebar source (Templates, Stacks, Containers...)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/KubernetesSidebar/KubernetesSidebar.tsx - Portainer Kubernetes env sidebar source (Applications, ConfigMaps & Secrets...)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/SettingsSidebar.tsx - Portainer Settings/Administration sidebar source (Users, Licenses, Update & Rollback)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/AppDeliverySidebar.tsx - Portainer App Delivery sidebar source (Workflows, Sources - BE)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/EdgeComputeSidebar.tsx - Portainer Edge Compute sidebar source (BE)
https://docs.portainer.io/start/install-ce/server/setup.md - Portainer CE initial setup: admin, setup token, Edge Compute toggle, Environment Wizard
https://docs.portainer.io/start/ - Portainer docs index
https://docs.portainer.io/user/docker/ - Portainer Docker/Swarm/Podman nav list
https://docs.portainer.io/user/docker/templates/ - Portainer Templates index (Application, Custom)
https://docs.portainer.io/user/docker/templates/application.md - Portainer Application templates, Deploy a stack / Deploy a container
https://docs.portainer.io/user/docker/stacks/edit - Portainer stack edit, Pull and redeploy, Detach from Git
https://docs.portainer.io/user/docker/stacks/add - Portainer add a stack
https://docs.portainer.io/portainer-documentation/sts/user/docker/stacks/webhooks - Portainer stack webhooks
https://docs.portainer.io/portainer-documentation/sts/admin/environments/update - Portainer Update & Rollback
https://docs.portainer.io/start/upgrade - Portainer upgrade docs
https://docs.portainer.io/faqs/licensing/what-is-a-node-for-licensing-purposes - Portainer node definition for licensing
https://www.portainer.io/blog/portainer-3-0-is-coming - Portainer 3.0 announcement: CE stays on 2.x, 2.45 LTS last 2.x, 3.x BE-first
https://www.portainer.io/blog/changes-to-our-5nf-license-agreement-at-renewal - Vendor admission: 5->3 node free licence at renewal
https://www.portainer.io/blog/portainer-versions-why-were-matching-the-agent-with-the-portainer-release - Vendor admission: agent version matched to server release
https://www.portainer.io/switch-to-a-3-nodes-free-license-key-for-5-nodes-free-users - Vendor: 5-node users must switch to 3-node key
https://www.portainer.io/blog/kubernetes-dashboard - Portainer's own comparison of Kubernetes Dashboard limitations
https://github.com/portainer/portainer/issues/8452 - Portainer CE yellow "Upgrade to Business Edition" banner, 217 reactions, 100+ comments
https://github.com/portainer/portainer/issues/9199 - Portainer "Take5 - or Take3?" licence issue
https://github.com/portainer/portainer/issues/13117 - Portainer "Database schema version does not align with the server version"
https://github.com/portainer/portainer/issues/11819 - Portainer 2.20.2 upgrade hits the same schema error
https://github.com/portainer/portainer/issues/13223 - Portainer 2.42->2.43 upgrade fails migrating stack 19
https://github.com/portainer/portainer/issues/10336 - Portainer "DB migration failure should stop server upgrade"
https://github.com/portainer/portainer/issues/11514 - Portainer agent down after 2.20.1 upgrade
https://github.com/orgs/portainer/discussions/12928 - Portainer and Docker 29 compatibility
https://oneuptime.com/blog/post/2026-03-20-portainer-swarm-service-rollback/markdown - Portainer Swarm service rollback
https://www.reddit.com/r/selfhosted/comments/14szy74/portainer_business_edition_5_free_nodes_plan_will/ - Complaint: 5 free nodes becoming 3
https://www.reddit.com/r/selfhosted/comments/1ixtmev/5_free_node_licence_about_to_expire/ - Complaint: 5-node free licence expiring
https://www.reddit.com/r/selfhosted/comments/16cmp8r/portainer_free_license_for_3_nodes/ - Complaint: free licence now 3 nodes
https://reddit.com/r/selfhosted/comments/1dxcy9p/update_from_portainer_regarding_new_pricing/ - Complaint: new pricing announcement
https://www.reddit.com/r/selfhosted/comments/1dvxrji/portainer_5_nodes_ee_no_longer_free/ - Complaint: 5-node BE no longer free
https://www.reddit.com/r/selfhosted/comments/1wnhg3b/portainer_cuts_the_cord_between_its_free_and_paid_editions/ - Complaint: CE/paid split
https://itsfoss.com/news/portainer-community-edition-freeze/ - Press: Portainer freezes Community Edition
https://www.heise.de/en/news/Enterprise-Shift-Portainer-Freezes-Community-Edition-11459296.html - Press: Portainer freezes Community Edition
https://reddit.com/r/portainer/comments/1ocm9ig/agent_already_paired_with_another_portainer/ - Complaint: agent already paired with another instance
https://www.reddit.com/r/portainer/comments/1norltj/version_matching_question - Complaint: agent/server version matching
https://www.reddit.com/r/portainer/comments/1kdtb7v/just_got_portainer_running_after_2_days_and_then/ - Complaint: onboarding vs release cadence
https://www.reddit.com/r/portainer/comments/154quqf/trying_to_use_add_environment_wizard_for/ - Complaint: add-environment wizard confusion
https://www.reddit.com/r/portainer/comments/1oumupa/docker_29_is_currently_not_compatible_with/ - Complaint: Docker 29 incompatibility
https://www.reddit.com/r/homelab/comments/1j7okb0/missing_get_started_button_in_portainer_on/ - Complaint: no Get Started button (Synology)
https://www.reddit.com/r/selfhosted/comments/1m7eai1/whats_wrong_with_portainer/ - Complaint thread: What's wrong with Portainer
https://www.reddit.com/r/selfhosted/comments/1r48ay5/anyone_else_find_portainer_isnt_all_that_great/ - Complaint thread: Portainer is not all that great any more
https://reddit.com/r/selfhosted/comments/1jhgo1g/portainer_sucks_give_me_an_alternative/ - Complaint thread: Portainer sucks, give me an alternative
https://reddit.com/r/selfhosted/comments/1r4j1lz/your_favourite_docker_manager_ui/ - Complaint thread: favourite docker manager UI
https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/ - k8s Dashboard nav (Overview/Workloads/Network/Storage/Configuration/Cluster), read-only mode, skip-login, "deprecated and unmaintained"
https://groups.google.com/g/kubernetes-sig-ui/c/vpYIRDMysek/m/wd2iedUKDwAJ - SIG UI announcement: Dashboard archived and sunset, recommend Headlamp
https://kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/ - k8s blog: Dashboard to Headlamp transition
https://headlamp.dev/blog/2026/05/15/kubernetes-dashboard-migration/ - Headlamp migration guide from Dashboard
https://github.com/kubernetes-retired/dashboard - Archived Dashboard repo (renamed from kubernetes/dashboard)
https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/create/from/form - Create-from-image wizard source: App name, Container image, Number of pods, Namespace placeholders
https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/workloads - Workloads list, status badges, row actions
https://github.com/kubernetes-retired/dashboard/discussions/10437 - Complaint: OIDC works but Dashboard ignores user/group RBAC
https://github.com/kubernetes-retired/dashboard/issues/1014 - Dashboard authentication and authorization (long-running core issue)
https://github.com/kubernetes-retired/dashboard/pull/7152 - Support custom rules for read-only mode (all-or-nothing read-only)
https://github.com/kubernetes-retired/dashboard/discussions/9405 - How to deploy the dashboard for a namespace only
https://github.com/kubernetes/dashboard/issues/6489 - Kubernetes dashboard is editable in Read Only mode
https://github.com/kubernetes/dashboard/issues/2672 - Remove skip login option
https://github.com/kubernetes/dashboard/issues/7751 - Feature request: install/upgrade Helm charts on the dashboard
https://github.com/kubernetes-retired/dashboard/issues/9994 - Cannot edit deployment or Secrets when Crossplane is installed
https://github.com/kubernetes-retired/dashboard/issues/9675 - Cannot install kubernetes-dashboard with helm
https://www.reddit.com/r/kubernetes/comments/1ezjemi/do_you_deploy_kubernetes_dashboard_in_production/ - Complaint: should you deploy the Dashboard in production
https://www.reddit.com/r/kubernetes/comments/ersq5h/any_ways_to_authenticate_kubernetes_dashboard/ - Complaint: authentication options
https://www.reddit.com/r/kubernetes/comments/18oxqe4/are_there_any_better_kubernetes_dashboard_options/ - Complaint: better dashboard options
https://www.reddit.com/r/kubernetes/comments/1fdi6o7/k8s_dashboards/ - Complaint: K8s dashboards
https://www.reddit.com/r/kubernetes/comments/1r27o01/kubernetes-dashboard_helm_repository_is_gone/ - Complaint: helm repo removed
https://rapid7.com/db/vulnerabilities/cve-2018-18264 - CVE-2018-18264 missing authentication for critical function
https://blog.heptio.com/on-securing-the-kubernetes-dashboard-16b09b1b7aca - On Securing the Kubernetes Dashboard
https://pental.io/findings/kubernetes-dashboard-exposed - Field report: Kubernetes Dashboard Exposed
https://hackerone.com/reports/1350755 - Tokenless GUI Authentication report
https://kube-dojo.github.io/k8s/cks/part1-cluster-setup/module-1.5-gui-security - GUI Security (Kubernetes Dashboard) hardening module
https://bex.co/blog/2026/07/27/kubernetes-dashboard-headlamp-transition - Analysis: Dashboard is officially dead
https://github.com/daytonaio/daytona - ARCHIVED Daytona repo: "As of June 2026, Daytona's core development has moved to a private codebase"
https://github.com/daytonaio/daytona/blob/v0.190.0/apps/dashboard/src/components/Sidebar.tsx - Daytona v0.190.0 dashboard sidebar source (Sandboxes, Snapshots, Registries, Volumes, ...)
https://www.daytona.io/docs - Daytona docs root: platform nav, CLI onboarding, daytona-v0 create
https://www.daytona.io/docs/en/snapshots - Daytona Snapshots
https://www.daytona.io/docs/en/sandboxes - Daytona Sandboxes (persistent vs daily/ephemeral)
https://www.daytona.io/docs/en/warm-pools - Daytona Warm Pools
https://www.daytona.io/docs/en/persistence - Daytona Persistence
https://www.daytona.io/docs/en/web-terminal.md - Daytona web terminal
https://www.daytona.io/docs/en/troubleshooting/ - Daytona troubleshooting
https://www.daytona.io/docs/en/oss-deployment/ - Daytona OSS deployment guide (published Oct 2025)
https://www.daytona.io/docs/en/upgrade-to-v2.md - Daytona upgrade to v2
https://www.daytona.com/docs/migrate-from-v0 - Daytona migrate from v0
https://www.daytona.io/dotfiles/updates/daytona-is-moving-to-cursor-based-pagination - Daytona breaking pagination change note
https://www.daytona.io/dotfiles/self-hosted-development-environment - Daytona self-hosted dev environment
https://github.com/daytonaio/daytona/issues/1897 - Complaint: is there any documentation for running Daytona locally
https://github.com/daytonaio/daytona/issues/4232 - Complaint: K8s self-hosted deployment, runner cannot connect to API
https://github.com/daytona/clients/issues/937 - Complaint: Dashboard Get Started example fails on SDK 2.x
https://github.com/daytona/clients/issues/960 - Complaint: migration guide for 0.x auto-stop / auto-delete lifecycle settings
https://github.com/restyler/awesome-sandbox/issues/2 - Complaint: Daytona self-hosting community tracker
https://github.com/daytonaio/docs - Daytona docs repository (split from the code repo)
https://news.ycombinator.com/item?id=39616709 - Show HN: Daytona, docs criticism in comments
https://news.ycombinator.com/item?id=44137892 - HN thread: self-hosting an agent sandbox
https://www.reddit.com/r/selfhosted/comments/1bca46a/daytonaio/ - Complaint: Daytona.io launch thread, self-hosting reaction
https://www.reddit.com/r/selfhosted/comments/1b87jty/selfhost_your_dev_environment_manager_on_any/ - Complaint: self-host Daytona on any machine
https://www.reddit.com/r/selfhosted/comments/1biujpd/dev_env_manager_daytona_v060_gitea_support/ - Daytona v0.6.0 release thread
https://www.reddit.com/r/AI_Agents/comments/1y7nq7b/daytona_at_1b_modal_at_465b_and_e2bs_ceo_says/ - Complaint: Daytona valuation/pricing churn
https://www.reddit.com/r/AI_Agents/comments/1ua4fvp/best_daytona_io_alternative_for_persistent_agents/ - Complaint: looking for a Daytona alternative
https://www.reddit.com/r/AI_Agents/comments/1unl2r3/how_are_you_actually_using_agent_sandboxes_like/ - Complaint: how are you using sandboxes like E2B or Daytona
https://www.usagepricing.com/blueprint/activity/daytona-2026-11-23-gpu-sandbox-price-increase - Complaint: Daytona raises GPU sandbox rates 2026-11-23
https://botperch.com/providers/daytona/ - Daytona pricing tracker (third party, exists because pricing moves)
https://www.activepieces.com/blog/daytona-pricing-2026-sandbox-costs-and-free-credits - Daytona pricing 2026
https://agentdeals.dev/vendor/daytona - Daytona free credits and limits tracker
https://github.com/daytonaio/daytona/blob/v0.190.0/LICENSE - Daytona licence (repo remains free to use/fork/build on)
https://api.osv.dev/v1/vulns/CVE-2018-18264 - CVE record: Dashboard auth bypass lets attackers use the Dashboard Service Account to read secrets
https://docs.portainer.io/faqs/upgrading/can-i-downgrade-from-portainer-business-to-portainer-ce - Portainer downgrade FAQ (CE <-> BE)
https://docs.portainer.io/faqs/upgrading/why-have-my-agents-stopped-working-after-upgrading-portainer - Portainer FAQ: agent stops working after upgrade (AGENT_SECRET must match exactly)
https://docs.portainer.io/start/upgrade/tobe/agent - Portainer agent upgrade notes
https://github.com/portainer/portainer/blob/release/2.45/app/react/portainer/feature-flags/feature-flags.service.ts - Verified CE/BE feature-gate table (BE-only operational flags)
https://github.com/portainer/portainer/blob/release/2.45/app/react/sidebar/EnvironmentSidebar.tsx - Environment switcher empty state ("None selected", "Clear environment")
https://github.com/portainer/portainer/issues/7768 - Complaint: deploy failure shows only "Request failed with status code 500"
https://github.com/portainer/portainer/issues/919 - Complaint: no progress or outcome view for async actions (36 reactions, 17 comments)
https://github.com/portainer/portainer/issues/3434 - Complaint: no manual container update (180 reactions, 23 comments)
https://github.com/portainer/portainer/issues/12822 - Complaint: point upgrade 2.31 to 2.33 bricked the server (30 comments)
https://github.com/portainer/portainer/issues/3279 - Complaint: agent broken after upgrade
https://github.com/portainer/portainer/issues/2416 - Complaint: endpoint vs environment naming
https://github.com/portainer/portainer/issues/2850 - Complaint: endpoint vs environment naming
https://github.com/portainer/portainer/issues/9199 - Complaint: "Take5 - or Take3?" licence issue
https://github.com/portainer/portainer-docs - Portainer documentation source repo
https://www.portainer.io/blog/portainer-3-0-is-coming - Vendor: Portainer 3.0 is BE first, CE stays on 2.x
https://github.com/kubernetes-retired/dashboard/blob/master/charts/kubernetes-dashboard/README.md - v7 chart dropped enableSkipLogin and enableInsecureLogin
https://github.com/kubernetes-retired/dashboard/blob/master/docs/user/access-control/creating-sample-user.md - Sample user is bound to cluster-admin, "educational purposes only"
https://github.com/kubernetes-retired/dashboard/blob/master/modules/web/src/chrome/nav/template.html - v7 sidebar nav source (Workloads, Service, Config and Storage, Cluster, CRDs, Settings)
https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/create - Create-from wizard source (the only guided install path)
https://github.com/kubernetes-retired/dashboard/issues/5271 - Complaint: forbidden actions are not hidden, they fail with an API error (7 comments)
https://github.com/kubernetes-retired/dashboard/issues/7632 - Complaint: the UI shows actions the user cannot perform
https://github.com/kubernetes-retired/dashboard/issues/8496 - Complaint: namespace dropdown lists every namespace for RBAC-limited users (~15 comments)
https://github.com/kubernetes-retired/dashboard/issues/6405 - Complaint: namespace dropdown too small (9 comments)
https://github.com/kubernetes-retired/dashboard/issues/9547 - Complaint: namespace dropdown too small (12 comments)
https://github.com/kubernetes-retired/dashboard/issues/1221 - Complaint: YAML editor usability (14 comments)
https://github.com/kubernetes-retired/dashboard/issues/3263 - Complaint: YAML editor
https://github.com/kubernetes-retired/dashboard/issues/3289 - Complaint: fix for unauthenticated secret access (18 comments)
https://github.com/kubernetes-retired/dashboard/issues/7320 - Complaint: exec into a pod is unreliable
https://github.com/kubernetes-retired/dashboard/issues/6489 - Complaint: "Kubernetes dashboard is editable in Read Only mode"
https://github.com/kubernetes-retired/dashboard/pull/3400 - Security fix for CVE-2018-18264
https://github.com/kubernetes-retired/dashboard/releases - Dashboard releases, latest 7.14.0, archived by the owner Jan 21 2026
https://kubernetes.io/blog/2026/07/13/kubernetes-dashboard-to-headlamp/ - Official migration guide, Dashboard to Headlamp
https://github.com/daytonaio/daytona/issues/4881 - Complaint: CLI help and generated docs have no Examples sections
https://github.com/daytonaio/daytona/issues/4791 - Complaint: ~$5 of credits for one hour of a 2 vCPU / 4 GB sandbox
https://github.com/daytonaio/daytona/issues/4416 - Complaint: no low-balance warning, the first sign is a failed creation
https://github.com/daytonaio/daytona/issues/5078 - Complaint: self-hosted webhooks fall back to api.svix.com
https://github.com/daytonaio/daytona/issues/4680 - Complaint: self-hosted disk growth to 100% (sandbox 31.2G, backup 31.8G, runner volume 109G)
https://github.com/daytona/clients/issues/369 - Complaint: published docs contradicted the SDK on delete() semantics; six fixes closed in four days
https://www.daytona.com/llms-full.txt - First-party v2 route and doc index
https://www.daytona.com/llms.txt - First-party doc index (short form)
https://www.daytona.com/docs/quickstart - Daytona v2 quickstart
https://www.daytona.com/docs/persistence - Daytona persistence
https://www.daytona.com/docs/lifecycle - Daytona lifecycle policies
https://www.daytona.com/docs/operations - Daytona operations
https://www.daytona.com/docs/billing - Daytona billing
https://www.daytona.com/docs/migrate-from-v0 - Daytona v0 to v2 migration guide
https://www.daytona.com/docs/bring-your-own-compute - Daytona bring your own compute (self-host path)
https://www.daytona.com/pricing - Daytona pricing (first party)
https://www.daytona.io/dotfiles/updates/daytona-is-going-closed-source - Vendor note: Daytona is going closed source
https://raw.githubusercontent.com/daytonaio/daytona/v0.190.0/apps/dashboard/src/components/Sidebar.tsx - Daytona v0 sidebar source (exact nav labels)
https://github.com/daytona/skills - Daytona agent skills repo
https://www.daytona.io/docs/en/ - Daytona docs index
https://www.reddit.com/r/kubernetes/comments/1r27o01/kubernetes-dashboard_helm_repository_is_gone - Thread: the Dashboard Helm repository is gone
https://www.reddit.com/r/kubernetes/comments/ersq5h/any_ways_to_authenticate_kubernetes_dashboard - Thread: authenticating the Dashboard without a token
https://www.reddit.com/r/portainer/comments/1norltj/version_matching_question/ - Thread: Portainer agent version matching
