# Competitive UX research: official Kubernetes Dashboard

Subject: kubernetes/dashboard (now github.com/kubernetes-retired/dashboard), the web UI linked from
kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/.
Snapshot taken 2026-12-23. Latest release: kubernetes-dashboard-7.14.0 (30 Oct, 2025 release listing).
All source line references are against the archived `master` branch (default branch, HEAD = 8c15-era v7 code).

## 0. LIFECYCLE STATUS (headline finding)

- kubernetes.io docs page, top of page, verbatim:
  "Kubernetes Dashboard is deprecated and unmaintained. The Kubernetes Dashboard project has been
  archived and is no longer actively maintained. For new installations, consider using Headlamp."
  Also links "Headlamp in-cluster installation guide".
  Source: https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
- GitHub banner on the repo: "This repository was archived by the owner on Jan 21, 2026. It is now read-only."
  README: "This project is now archived and no longer maintained due to lack of active maintainers and
  contributors." Suggested alternative: Headlamp ("an easy-to-use and extensible Kubernetes web UI").
  Source: https://github.com/kubernetes/dashboard (canonical name now kubernetes-retired/dashboard).
  Repo API: archived=true, default_branch=master, pushed_at=2026-01-21T05:10:21Z, stars 15395, open issues 163.
- First-party SIG announcement: kubernetes-sig-ui mailing list, Sebastian Florek, 5 Jan 2026:
  the project would be "archived and sunset in the coming days/weeks"; "The project has had no active
  contributors for some time"; "The repository will be archived and marked as no longer maintained."
  Recommended alternative: Headlamp, "a recently added project to the sig-ui".
  Piotr Bryk replied 7 Jan 2026: "I think archiving the Dashboard is the right choice :)"
  Source: https://groups.google.com/g/kubernetes-sig-ui/c/vpYIRDMysek/m/wd2iedUKDwAJ
- Official Kubernetes blog, Will Case (Headlamp), 1 Jun 2026:
  "The Kubernetes Dashboard project has now been archived. We deeply respect the work the team did and
  the role Dashboard played in making Kubernetes more approachable for so many users."
  Source: https://kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/
  Follow-up migration guide: https://kubernetes.io/blog/2026/07/13/kubernetes-dashboard-to-headlamp/
- Installation is Helm-only from v7.0.0; the manifest install path was dropped.
  Source: https://github.com/kubernetes/dashboard (README) and charts/kubernetes-dashboard/README.md:138
  ("It removes `enableSkipLogin` and `enableInsecureLogin` parameters. Please use `extraArgs` instead.").
- Official chart repo: https://kubernetes.github.io/dashboard/ (installed with
  `helm upgrade --install kubernetes-dashboard kubernetes-dashboard/kubernetes-dashboard
  --create-namespace --namespace kubernetes-dashboard`). Chart now fronted by a Kong gateway
  (`svc/kubernetes-dashboard-kong-proxy`).

## 1. ACTUAL TOP-LEVEL NAVIGATION ITEMS

Verified from source: modules/web/src/chrome/nav/template.html (lines 26-273), the Angular sidebar
template, `i18n`-marked so these are the literal product labels. Six top-level entries, in order:

1. Workloads                       (kd-nav-group-item, state=/workloads, namespaced indicator)
2. Service                         (kd-nav-group-item, state=/discovery)
3. Config and Storage              (kd-nav-group-item, state=/config)
4. Cluster                         (kd-nav-group-item, state=/cluster)
5. Custom Resource Definitions     (kd-nav-group-item, state=/customresourcedefinition, [exact]="true")
6. Settings                        (kd-nav-group-item, state=/settings, preceded by a <mat-divider>)

Children, exactly as labelled in the product (same file):

- Workloads: Cron Jobs, Daemon Sets, Deployments, Jobs, Pods, Replica Sets, Replication Controllers, Stateful Sets
- Service: Ingresses, Ingress Classes, Services
- Config and Storage: Config Maps, Persistent Volume Claims, Secrets, Storage Classes
- Cluster: Cluster Role Bindings, Cluster Roles, Events, Namespaces, Network Policies, Nodes,
  Persistent Volumes, Role Bindings, Roles, Service Accounts
- Custom Resource Definitions: dynamic group list injected by `<kd-pinner-nav kind="customresourcedefinition">`
  (CRD groups are pinned into the sidebar at runtime, one entry per discovered CRD group).
- Settings: sub-pages Global Settings and Local Settings (modules/web/src/settings/global, modules/web/src/settings/local)

Feature gates / deprecations in the nav:
- Nothing in the v7 sidebar is behind a feature gate. Grepping the whole v7 tree for "read-only",
  "readonly", "ReadOnly" returns only unrelated hits (pod volume `readOnly` field in
  modules/api/pkg/resource/pod/detail.go:129, and TypeScript `readonly` modifiers). There is NO
  read-only mode flag and NO skip-login flag in v7.
- The v2-era flags `--enable-skip-login` and `--enable-insecure-login` existed and were removed.
  v2.7.0 doc table (docs/common/dashboard-arguments.md at tag v2.7.0):
  "| enable-insecure-login | false | When enabled, Dashboard login view will also be shown when
  Dashboard is not served over HTTPS. |"
  "| enable-skip-login | false | When enabled, the skip button on the login page will be shown. |"
  v2 source confirms the flags: src/app/backend/args/builder.go:141 SetEnableInsecureLogin,
  :153 SetEnableSkipLogin.
- v7 current API args table (docs/common/arguments.md) contains only: disable-csrf-protection,
  act-as-proxy, openapi-enabled, profiler, api-log-level, kubeconfig, apiserver-host,
  apiserver-skip-tls-verify, apiserver-ca-bundle. No auth-bypass flags.
- Namespaced indicator: nav items marked `[namespaced]="true"` render a small "N" badge that expands
  to the word "Namespaced" on hover (modules/web/src/chrome/nav/item/component.ts, animation
  `rollInOut`, 72px pill -> 16px circle). Cluster-scoped items have no badge.
  Persistent Volume Claims is the one namespaced item with `[animated]="false"`.

## 2. NAVIGATION STRUCTURE / IA

- IA is resource-kind first, not task first. The sidebar is literally the Kubernetes API resource
  taxonomy: 4 static groups (Workloads / Service / Config and Storage / Cluster) + dynamic CRD groups +
  Settings. There is no "Apps", "Deploy", "Storage" or "Network" top-level group of its own; ingress
  and service live under "Service", configmap/secret/PVC/storageclass live under "Config and Storage",
  nodes/RBAC/namespaces/events live under "Cluster".
- The Overview page (modules/web/src/overview/template.html) mirrors the same grouping with card
  group headers, in order: "Workloads", "Service", "Config and Storage", "Cluster". Overview is a
  stacked set of collapsible resource lists, each with `[hideable]="true"`, preceded by a
  `kd-graph-metrics` card and a `kd-workload-statuses` card (colored ratio bars for
  Running / Succeeded / Pending / Failed, see section 7).
  Overview uses a "zero state" (`kd-zero-state`) on empty clusters.
- Namespace scoping: ONE namespace switcher scopes every list. It lives in the namespace selector
  component (modules/web/src/common/components/namespace/template.html). The mat-select has
  placeholder "Select namespace...", an "All namespaces" option, and a mat-optgroup labelled
  "NAMESPACES" with a client-side filter pipe (`kdFilterBy: selectNamespaceInput`) so typing filters.
  The selected namespace is carried in the URL as a query param (NAMESPACE_STATE_PARAM), so the
  selection survives navigation and reload, and lists re-fetch on change.
  "All namespaces" can be hidden via a chart setting (issues #8894 / #9547, both merged).
- Namespaced vs cluster-scoped: a nav item flagged namespaced shows the N badge and the list is
  filtered by the current namespace; cluster-scoped items ignore it. This is a per-resource-kind
  distinction, not a per-page one.
- CRD navigation is dynamic: CRD groups are discovered at runtime and pinned into the sidebar
  (kd-pinner-nav), so a dashboard instance with CRDs installed grows extra sidebar entries.
- Scaling/routing is one route per resource kind (state="/deployment", "/pod", "/configmap", ...).
  There is no object graph / relationship view; the official blog frames this as a Headlamp gap
  ("Understanding relationships" is listed as a Headlamp section beyond Dashboard).
- Namespace overload is a known, unfixed problem: issues #6405 (dropdown too small, 9 comments),
  #8894 / #9547 (hide "All namespaces", 12 comments on #9547), #8496 (customize namespace dropdown
  for multi-tenant, 25 comments, closed not planned), #9136 (namespaces missing from dropdown),
  #9605 (dropdown broken after chart upgrade). There is also a fallback path when the user cannot
  list namespaces (see section 3).

## 3. ONBOARDING

Startup sequence in the shipped product (v7):

1. No kubeconfig file picker in the UI. The login page (modules/web/src/login/template.html) has a
   single input, placeholder "Bearer token", type=password, with the hint
   "You can generate token for service account with: kubectl -n NAMESPACE create token SERVICE_ACCOUNT"
   and a link to the Kubernetes bearer-token authentication docs.
2. Login is token-only. kubernetes.io: "Dashboard only supports logging in with a Bearer Token."
   and "The kubeconfig authentication method does not support external identity providers or X.509
   certificate-based authentication."
3. Recommended install-and-login path is the documented sample user:
   - create ServiceAccount `admin-user` in namespace `kubernetes-dashboard`
   - create a ClusterRoleBinding to `cluster-admin`
   - `kubectl -n kubernetes-dashboard create token admin-user`
   - paste the JWT into the login form.
   kubernetes.io warns: "The sample user created in the tutorial will have administrative privileges
   and is for educational purposes only."
   Source: docs/user/access-control/creating-sample-user.md in the repo.
4. Default RBAC posture of the dashboard's own service account is minimal, not cluster-admin.
   charts/kubernetes-dashboard/templates/rbac/api/role.yaml grants only:
   `apiGroups: [""], resources: ["services/proxy"], resourceNames: [metrics-scraper, http:metrics-scraper], verbs: ["get"]`
   kubernetes.io wording: "Dashboard deploys with a minimal RBAC configuration by default."
   IMPORTANT NUANCE: the Dashboard API is a proxy. It does not act as one shared privileged identity
   for the logged-in user; each request is made with the user's own bearer token.
   Source: modules/api/pkg/args/args.go, docs/user/access-control/creating-sample-user.md,
   charts/kubernetes-dashboard/templates/rbac/api/role.yaml.
5. "Read-only mode": NOT A PRODUCT TERM in the official Kubernetes Dashboard.
   Grep of the whole v7 tree finds no read-only mode concept. The word that is used is
   "read-only" only as a description of a user-supplied RBAC ClusterRole (get/list/watch), and
   the product's own behaviour is described as: UI elements are NOT hidden based on permissions.
   Maintainer statement (issue #5271, flor eks): "Just because there ale elements in the UI it does
   not mean you have edit permissions. We do not hide but rather fail on action and show the error
   information from the api server."
   So the correct framing for a competitor: the Dashboard is NOT read-only by default (it is a
   full CRUD proxy, scoped by the token you log in with), but it also does NOT adapt the UI to your
   permissions: you see the button, you click it, and the API server 403s.
6. Skip-login: a v2-era feature, NOT present in v7.
   - v2 flag `--enable-skip-login` (default false): "When enabled, the skip button on the login page
     will be shown." It allowed unauthenticated access to the dashboard as the dashboard's own
     service account.
   - Companion flag `--enable-insecure-login` (default false) allowed the login view over plain HTTP.
   - v2 companion flag `--disable-settings-authorizer` (default false): "When enabled, Dashboard
     settings page will not require user to be logged in and authorized to access settings page."
   - Both were removed for v7. Issue #9038 "What happened to the `--enable-skip-login` flag?"
     (opened 15 May 2024, 5 comments, ~4 reactions, closed as completed the same day):
     "The flag is no longer available? ... no longer having the option to skip login is not a good
     user/developer experience." Maintainer flor eks pointed at v7.0.0 release notes: the API
     container "is now fully stateless" and "It will always require an authorization token to be
     present to authorize the request." Later comments (2024-2025) still asking for it:
     tbernacchi (external auth tools to bypass the login screen), joseph-skupniewicz-sp (asked for a
     manifest drop-in replacement, reverse OAuth proxy), edify42 (criticised removal of native
     Service Account integration as making "no sense").
   - The Helm chart removed `enableSkipLogin` and `enableInsecureLogin` values in v7
     (charts/kubernetes-dashboard/README.md:138-149), pushing users to `extraArgs`.
   - Risk that skip-login created: the dashboard service account is effectively cluster-admin in
     the documented setup, so skip-login = anonymous cluster-admin. See section 10(c) for the
     historical CVE.
7. Access path: `kubectl -n kubernetes-dashboard port-forward svc/kubernetes-dashboard-kong-proxy 8443:443`
   then https://localhost:8443. kubernetes.io notes the UI "can only be accessed from the machine
   where the command is executed". `kubectl proxy` also documented.
8. Onboarding gaps to steal from: no first-run empty state beyond a zero-state card; no
   "connect your cluster" screen; no list of accessible namespaces; no indication of which
   permissions you hold; the namespace dropdown silently degrades to a "default" entry if the user
   cannot list namespaces (issue #8496), which is a confusing first-run state.

## 4. GLOSSARY OF THE PRODUCT'S OWN WORDS

Terms as they appear in the v7 UI source and docs (exact strings):

- "Workloads" (nav group) - the umbrella for the compute resources: Cron Jobs, Daemon Sets,
  Deployments, Jobs, Pods, Replica Sets, Replication Controllers, Stateful Sets.
- "Pod", "Pods" (nav item id=nav-pod).
- "Deployment" / "Deployments" (id=nav-deployment).
- "Replica Set" / "Replica Sets" (id=nav-replicaset).
- "Stateful Set" / "Stateful Sets" (id=nav-statefulset).
- "Job" / "Jobs" (id=nav-job); "Cron Job" / "Cron Jobs" (id=nav-cronjob).
- "Daemon Set" / "Daemon Sets" (id=nav-daemonset).
- "Replication Controller" / "Replication Controllers" (id=nav-replicationcontroller).
- "Config Map" / "Config Maps" (id=nav-configmap).
- "Secret" / "Secrets" (id=nav-secret).
- "Persistent Volume Claim" / "Persistent Volume Claims" (id=navpersistentvolumeclaim).
- "Persistent Volume" / "Persistent Volumes" (id=nav-persistentvolume).
- "Storage Class" / "Storage Classes" (id=nav-storageclass).
- "Ingress" / "Ingresses" (id=nav-ingress); "Ingress Class" / "Ingress Classes" (id=nav-ingressclass).
- "Service" / "Services" (id=nav-service) and the nav GROUP is also called "Service".
- "Network Policies" (id=nav-networkpolicy); "Nodes" (id=nav-node); "Namespaces" (id=nav-namespace);
  "Events" (id=nav-events).
- "Role" / "Roles", "Role Bindings" / "Role Bindings", "Cluster Roles" / "Cluster Role Bindings",
  "Service Accounts" / "Service Accounts".
- "Custom Resource Definitions" (nav group; exact route match).
- "Settings" -> "Global Settings" and "Local Settings".
- Create screen tabs (modules/web/src/create/template.html:20-38): "Create from input",
  "Create from file", "Create from form".
- Wizard fields (modules/web/src/create/from/form/template.html): "App name" (:25),
  "Container image" (:82), "Number of pods" (:123), "Namespace" (:196-198),
  plus advanced: "Description" (:237), "Labels" (:256), "Image Pull Secret" (:281),
  "CPU requirement (cores)" (:321), "Memory requirement (MiB)" (:345),
  "Run command" (:384), "Run command arguments" (:392), "Run as privileged" (:419),
  environment variables (:441), port mappings (:172).
- Disclosure text (modules/web/src/create/from/form/template.html:500):
  "Hide advanced options" / "Show advanced options".
- App label key is fixed to `k8s-app` (modules/web/src/create/from/form/component.ts:
  `const APP_LABEL_KEY = 'k8s-app';`).
- Login field: "Bearer token"; the page card title is "Kubernetes Dashboard".
- Namespace switcher: "Select namespace...", "All namespaces", optgroup "NAMESPACES".
- Pod status card title: "Pods status" with rows "Running:", "Succeeded:", "Pending:", "Failed:", "Desired:".
- Row action tooltips (modules/web/src/common/components/actionbar/detailactions/*/template.html):
  "Edit resource", "Delete resource", "Restart", "Scale resource", "Trigger resource", and
  "Pin resource" / "Unpin" (modules/web/src/index.messages.ts:23).
- Note on terminology drift: kubernetes.io docs still use the v2 wizard vocabulary
  ("Image Pull Secret", "CPU requirement (cores) and Memory requirement (MiB)", "Run command",
  "Run as privileged", "Environment variables", "Uploading a YAML or JSON file"), and describe a
  "CREATE button in the upper right corner". The v7 app labels the same thing "Create from form".
  The v2 "Create from image" flow is now "Create from form".

## 5. SEPARATING "INSTALL AN APP" FROM "CONFIGURE AN APP"

The Dashboard's answer is: it does not separate them well, and it does NOT have an app catalog.

- INSTALL AN APP = exactly one screen: the Create screen, tab "Create from form"
  (modules/web/src/create/from/form/). It creates a Deployment + Service (+ optional Secret for
  image pull) in one shot. It is the only guided install path. There is no marketplace, no curated
  chart list, no "apps" page, no search for an app to install.
- The other two Create tabs are escape hatches: "Create from file" (upload YAML or JSON file,
  modules/web/src/create/from/file/) and "Create from input" (paste YAML/JSON in a text area,
  modules/web/src/create/from/input/). Both call the same create service and then navigate back to
  the Overview.
- CONFIGURE AN APP = per-resource YAML/JSON edit. Every resource detail page has an "Edit resource"
  action that opens the YAML editor for that one object (modules/web/src/common/components/actionbar/detailactions/edit).
  There is no "configure an app" concept spanning a Deployment + its Service + ConfigMap + Secret.
- Helm: NOT supported in the built-in UI. Grep for "helm" across modules/web/src (ts + html) returns
  ZERO hits. The word "Helm" appears in the product only in the install docs (Helm chart for
  installing Dashboard itself).
  The request for it is issue #7751 "add feature to support installing/upgrading helm charts
  applications on dashboard" (opened 24 May 2023, closed 30 Mar 2024 as NOT PLANNED by the
  lifecycle bot, label lifecycle/rotten). No maintainer ever engaged with the proposal; the bot
  said "The Kubernetes project currently lacks enough active contributors to adequately respond to
  all issues." Only one "+1" comment.
  Related failures: #6669 "Helm repository 404", #9675 "I can not install kubernetes-dashboard with helm".
- The Dashboard DOES ship the Helm chart for itself; the chart repo URL is
  https://kubernetes.github.io/dashboard/ and the dashboard README notes the Helm repository
  disappeared for some users (r/kubernetes thread "kubernetes-dashboard helm repository is gone",
  https://www.reddit.com/r/kubernetes/comments/1r27o01/kubernetesdashboard_helm_repository_is_gone/).
- CONFIGURE/EDIT surface per resource kind, from the source tree (modules/web/src/resource/):
  cluster/: clusterrole, clusterrolebinding, event, namespace, networkpolicy, node,
  persistentvolume, role, rolebinding, serviceaccount;
  config/: configmap, persistentvolumeclaim, secret, storageclass;
  discovery/: ingress, ingressclass, service;
  workloads/: (cronjob, daemonset, deployment, job, pod, replicaset, replicationcontroller, statefulset).
  Each has detail/ and list/ subtrees. That is the whole configuration surface.
- ConfigMaps and Secrets are first-class nav entries with their own list + detail + YAML editor, but
  they are NOT reachable from the install wizard except for one special case: the create-from-form
  wizard can create an image-pull Secret inline (modules/web/src/create/from/form/createsecret/dialog).
  Everything else about the app (env vars from ConfigMap, mounted config) is YAML-only.
- Verdict for a competitor: Dashboard collapses "install" and "configure" into one YAML-first
  surface. A competitor that separates them (install wizard -> catalog/marketplace -> app page with
  tabs for Workload / Configuration / Storage / Network) is structurally ahead.

## 6. PERSISTENT VS TEMPORARY / EPHEMERAL

The product never uses the words "persistent" vs "ephemeral" about workloads. The distinction is
implicit in the resource taxonomy and shown through pod status:

- Pods are the ephemeral unit. Pod list/detail exist alongside the controller kinds. The Dashboard
  treats a Pod as an instance, not a durable object.
- Deployments / StatefulSets / Replica Sets / Daemon Sets / Jobs / Cron Jobs are the durable
  definitions; the Dashboard shows them as the parent and the Pods as their children.
- Persistent Volume Claims (namespaced) and Persistent Volumes (cluster) plus Storage Classes are
  the storage tier. Note the IA split: PVC is under "Config and Storage" as a namespaced item,
  PV is under "Cluster" as cluster-scoped, Storage Classes under "Config and Storage".
- How the Dashboard signals "restarted"/"recreated" pods:
  * Pod DETAIL page shows a "Restarts" property, bound to `pod.restartCount`
    (modules/web/src/resource/workloads/pod/detail/template.html:108-115).
  * Pod list-level status is aggregate, not per-pod: the Pods status card shows counts of
    Running / Succeeded / Pending / Failed against Desired
    (modules/web/src/common/components/podstatus/template.html).
  * The workload status chart colors by state, not by age:
    modules/web/src/common/components/workloadstatus/component.ts maps labels to colors -
    "Running:" -> #00c752 (green), "Succeeded:" -> #006028 (dark green), "Pending:" -> #ffad20
    (amber), "Failed:" -> #f00 (red).
  * There is NO explicit "recreated" or "restarted" badge, and NO age/creation-time column
    surfaced in a way that distinguishes a 5-minute-old pod from a 5-day-old one. A restarted pod
    is only visible as an incrementing Restarts number on the detail page.
- Practical consequence: "did my deploy actually roll out, and did it restart?" is answered by
  reading numbers on two different pages, not by one status badge.

## 7. OPERATIONAL STATUS AND FAILED INSTALLS

- Pod/workload status = a coloured ratio bar (Running / Succeeded / Pending / Failed) plus a
  "Pods status" card with Running / Succeeded / Pending / Failed / Desired counts. This is the
  list-level health signal.
- Details page has a Conditions area (modules/web/src/common/components/condition) exposing the raw
  Kubernetes condition list, and a Probe component (modules/web/src/common/components/probe).
- Events: cluster/namespace-scoped "Events" list exists as a nav item and a list view
  (modules/web/src/resource/cluster/event/list).
- Logs: a dedicated logs module (modules/web/src/logs) with several action-bar variants -
  logsdefault, logsexecdefault, logsscaledefault - i.e. logs for a plain pod, for a pod with an
  exec console, and for a scaled workload. The Logs detail action is a row-level icon
  (modules/web/src/common/components/actionbar/detailactions/logs).
- Exec: a row-level "exec" action exists (actionbar/detailactions/exec).
- Rollout / pause / badges: the Dashboard renders the raw Kubernetes Deployment condition
  (`Progressing`, `Available`, `ReplicaFailure`) rather than inventing its own badge vocabulary. The
  source of truth is the deployment detail DTO in modules/api/pkg/resource/deployment (ReplicaSet /
  Available / Unavailable counters appear in
  modules/api/pkg/resource/deployment/detail_test.go:56 as Replicas / UpdatedReplicas /
  AvailableReplicas / UnavailableReplicas).
- Actions a row/detail offers: Scale resource (scale dialog), Restart, Trigger resource (for
  CronJob / Job), Edit resource, Delete resource, Pin/Unpin.
- Edit-and-apply failure surface: the edit pane is a YAML editor; on apply, the API server error is
  surfaced as-is. This is the documented design: the Dashboard shows "the error information from the
  api server" rather than pre-validating (issue #5271 maintainer quote). There is no schema
  validation, no diff preview, no "what will change" step, and no friendly mapping of Kubernetes
  errors to causes.
- What the user sees when a deployment fails to become ready: the workload status bar shows a red
  Failed slice, the workload list shows the workload, and the user must go to Events, Logs and
  Conditions to find out why. There is no single "this deploy failed, here is the reason" surface.
  The YAML editor's own complaint history is itself a tracked UX issue: #1221 "YAML browser great;
  YAML editor not so helpful" (14 comments), #3263 "Restore search box in YAML manifest editor",
  #814 "YAML/JSON editor: UX issues", #813 "YAML editor not available for Deployment resource",
  #807 "Generic YAML editor for all resources".
- Pod logs/exec reliability complaints exist too (issue #7320 "exec into pod issue", #2775 "exec
  into pod does not work reliable for alpine container", #7114 "Exec into pod does not work reliable
  when dashboard replicas").

## 8. REDUCING DECISIONS

The Dashboard's decision-reduction toolkit, in the order a user meets it:

- One namespace switcher scoping every list (Select namespace... / All namespaces / NAMESPACES).
  URL-persisted.
- "Create from form" wizard, 4 required fields then a disclosure:
  1. "App name" - maxlength 24 (component.ts: `readonly nameMaxLength = 24;`), must start with a
     lowercase letter and contain only lowercase letters, numbers and '-' between words; live
     uniqueness check against "Deployment or service with this name already exists within namespace";
     character counter "{n} / 24".
  2. "Container image" - required, validated with a `kdValidImageReference` directive.
  3. "Number of pods" - replicas, default 1.
  4. "Namespace" - select, defaults to the current namespace.
  Plus "Port mappings" (protocol + container port + service port).
  Validation messages are written as user-facing sentences: "Application name is required.",
  "Application name must start with a lowercase letter and contain only lowercase letters, numbers,
  and '-' between words.", "Deployment or service with this name already exists within namespace."
- The 'app' label is auto-filled: "An 'app' label with this value will be added to the Deployment and
  Service that get deployed." (source actually uses key `k8s-app`).
- "Show advanced options" / "Hide advanced options" disclosure (template.html:500) hides
  Description, Labels, Image Pull Secret, CPU/Memory requirements, Run command + args,
  Run as privileged, Environment variables. The advanced block is `[hidden]="!isMoreOptionsEnabled()"`.
- Namespace creation is inline from the wizard (createnamespace/dialog), and on success the new
  namespace is auto-selected ("In case the creation of the namespace is successful, it is selected
  by default. If the creation fails, the first namespace is selected." - kubernetes.io).
- Preview before create: a PreviewDeploymentDialogComponent is available in the create-from-form
  component, so the user can see the generated Deployment/Service objects before applying.
- What the Dashboard does NOT reduce: which resource kind to use (no guided "pick your workload
  type"), how to relate a Deployment to its Service/ConfigMap, what "ready" means, or how to
  install a third-party app (no catalog).
- Skip-login's "decision reduction" was pure risk: it removed the token step entirely for anyone
  who could reach the dashboard.

## 9. WHAT WORKS WELL (each tied to a source)

- The Dashboard was a genuinely good first window into Kubernetes.
  kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/: "For many people, Kubernetes Dashboard was
  their first window into Kubernetes. It offered a simple visual way to see what was running in a
  cluster, inspect resources, and build confidence without relying on the command line."
- A single global namespace switcher that scopes every list and persists in the URL.
  Source: modules/web/src/common/components/namespace/template.html + NAMESPACE_STATE_PARAM usage
  in modules/web/src/create/from/file/component.ts and create/from/form/component.ts.
- The create-from-form wizard's 4 required fields + one disclosure is a clean default-path design.
  Source: modules/web/src/create/from/form/template.html:25-230 (required block) and :231-500
  (advanced block behind the disclosure at :500).
- Honest inline validation with plain-English messages, including a live uniqueness check.
  Source: modules/web/src/create/from/form/template.html:41-64 and the kdUniqueName validator.
- A permission model that does not lie: the Dashboard is a proxy and the API server is the
  authority. Source: issue #5271 maintainer reply, and modules/api/pkg/args/args.go.
- Minimal default RBAC for the dashboard's own service account.
  Source: charts/kubernetes-dashboard/templates/rbac/api/role.yaml (only services/proxy get on the
  metrics-scraper) and kubernetes.io ("Dashboard deploys with a minimal RBAC configuration by default").
- Removal of the skip-login path in v7 is the single biggest security improvement in the project's
  history: "It will always require an authorization token to be present to authorize the request."
  Source: issue #9038, v7.0.0 release notes.
- An explicit zero state for empty clusters plus a grouped overview.
  Source: modules/web/src/overview/template.html (kd-zero-state, group headers).
- Colour-coded workload status ratios give instant fleet health.
  Source: modules/web/src/common/components/workloadstatus/component.ts (Running/Succeeded/Pending/Failed colors).
- Row-level action menus (Edit / Delete / Scale / Restart / Trigger / Logs / Exec / Pin) keep the
  common operations one click away without leaving the list.
  Source: modules/web/src/common/components/actionbar/detailactions/*.
- A "Pinned" concept so a user can pin a resource to the top of a list.
  Source: modules/web/src/index.messages.ts:23 ("Pin resource"), actionbar/detailactions/pin.
- Resource-kind coverage is broad and consistent (29 resource kinds have list+detail+edit views).
  Source: modules/web/src/resource/ tree.

## 10. WHAT DOES NOT WORK WELL (complaints, with source and consensus)

(a) READ-ONLY / NO FINE-GRAINED PER-USER RBAC IN THE UI
- "UI does not adapt to your permissions; you see the button, the API 403s."
  Issue #5271 "Readonly Dashboard permission still has edit access" (opened 17 Jun 2020, 7 comments,
  closed as completed). A read-only ClusterRole (get/list/watch) still appeared to allow edits.
  Maintainer flor eks: "Just because there ale elements in the UI it does not mean you have edit
  permissions. We do not hide but rather fail on action and show the error information from the api server."
  Reporter accepted it was a misunderstanding: "My Bad thanks for the heads up".
  URL: https://github.com/kubernetes-retired/dashboard/issues/5271
- "Restricted read-only token ignored - DELETE POD still worked."
  Issue #7632 "Using restricted Read Only User token ignored. Actions like DELETE POD can still be
  performed" (opened 22 Feb 2023, 7 comments, closed 24 May 2023 as completed). Reporter: a
  ServiceAccount bound to get/list/watch + pods/exec could still delete Pods on EKS. Maintainer:
  "Our API is only a proxy to K8S API and every call you make uses provided token"; "If you would use
  this token with `kubectl` directly it would have the same privileges." Root cause turned out to be
  EKS, not the Dashboard, but the UX complaint stands: the UI gave no signal that the token was
  weaker than expected.
  URL: https://github.com/kubernetes-retired/dashboard/issues/7632
- "OIDC login works, but every user shares the dashboard service account's permissions."
  Discussion #10437 "K8s-Dashboard OIDC authentication works, but Dashboard ignores user / group RBAC"
  (17 Dec 2025, 0 replies, 1 reaction). Author: "Dashboard always uses its own ServiceAccount to
  access the Kubernetes API, so all users get the same permissions." and "Kubernetes RBAC could be
  evaluated per user, similar to kubectl, ArgoCD, or Rancher". Workarounds offered: over-privileged
  ServiceAccounts, multiple Dashboard deployments, or not using Dashboard at all.
  URL: https://github.com/kubernetes-retired/dashboard/discussions/10437
  CAVEAT: the "shared service account" claim is accurate only for the v7 in-cluster deployment where
  an OIDC auth-proxy fronts the dashboard and the dashboard then uses its own SA. With the shipped
  bearer-token login, the user's own token is used.
- Namespace dropdown cannot be scoped per tenant, so RBAC-limited users see a confusing `default`
  fallback. Issue #8496 "[Multi-Tenant Auth] Ability to customize the namespaces dropdown
  behavior/contents" (20 Nov 2023, ~15 comments, closed 7 Nov 2024 as not planned by the bot):
  "there needs to be a programmatic way to modify the list of namespaces returned by `/api/v1/namespace`
  endpoint". Maintainer mlbiam warned impersonation-header approaches are a security risk.
  URL: https://github.com/kubernetes-retired/dashboard/issues/8496

(b) DEPRECATION / ARCHIVE / UNMAINTAINED
- Archived by the owner 21 Jan 2026, read-only. README: "This project is now archived and no longer
  maintained due to lack of active maintainers and contributors." Recommended replacement: Headlamp.
  URL: https://github.com/kubernetes/dashboard
- kubernetes.io doc banner: "Kubernetes Dashboard is deprecated and unmaintained." + Headlamp pointer.
  URL: https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/
- SIG-UI announcement: "archived and sunset in the coming days/weeks"; "no active contributors for
  some time"; recommends Headlamp. Piotr Bryk: "I think archiving the Dashboard is the right choice :)"
  URL: https://groups.google.com/g/kubernetes-sig-ui/c/vpYIRDMysek/m/wd2iedUKDwAJ
- Features die by the triage bot, not by a decision: #7751 (Helm) closed not planned for inactivity,
  #8496 closed not planned for inactivity. The bot's own words: "The Kubernetes project currently
  lacks enough active contributors to adequately respond to all issues."
- Repo has 163 open issues against 0 active maintainers.

(c) SECURITY CONCERNS, THE TOKEN / SKIP-LOGIN RISK
- CVE-2018-18264 (CVSS:3.0/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:N/A:N): "Kubernetes Dashboard before 1.10.1
  allows attackers to bypass authentication and use Dashboard's Service Account for reading secrets
  within the cluster." Fixed in v1.10.1 (PRs #3289 and #3400).
  URL: https://api.osv.dev/v1/vulns/CVE-2018-18264
- Issue #3289 "Fix for unauthenticated secret access" (11 Oct 2018, 18 comments, merged 23 Oct 2018).
  "We will reveal all information about the issue later on." Review feedback: "this method is
  basically 'allow by default', with a list of specific exclusions." and "it's vulnerable to drifting
  from the actual permissions granted to the dashboard service account." The author noted that with
  Skip enabled, requests without a token were handled as the Dashboard service-account user, and
  that further work was needed including "disabling the skip-login behavior by default".
  URL: https://github.com/kubernetes-retired/dashboard/issues/3289
- Skip-login itself: v2 flag `--enable-skip-login`, default false, "When enabled, the skip button on
  the login page will be shown." Anyone who could reach the dashboard got the dashboard service
  account's power with no credential. Removed in v7 (issue #9038, above).
  Source for the flag text: docs/common/dashboard-arguments.md at tag v2.7.0 in the repo.
- v2 also had `--enable-insecure-login` (login view over plain HTTP) and
  `--disable-settings-authorizer` (settings page reachable without being logged in).
- The old sample-user tutorial binds the sample user to `cluster-admin`, so a leaked token is
  cluster-admin. kubernetes.io warns about it; most users still copy-paste it.
  Source: docs/user/access-control/creating-sample-user.md.
- 2026 CVEs against the (fork/derivative) packages show the class is not closed:
  CVE-2026-27142 XSS in kubernetes-dashboard < 7.14.0-r4 (Go html/template meta-refresh URL
  escaping, CVSS 5.4), and CVE-2026-32289 XSS in kubernetes-dashboard-api.
  URL: https://security.snyk.io/vuln/SNYK-WOLFILATEST-KUBERNETESDASHBOARD-15447764
- NOT FOUND: a Kubernetes Dashboard vulnerability in which a MALICIOUS POD NAME specifically leads to
  code execution. I looked in the dashboard issue tracker, the CVE record set, the Sysdig and
  Datadog write-ups, and the Red Hat/CVE feeds. What exists is (i) CVE-2018-18264 (unauthenticated
  bypass -> dashboard service account -> read secrets, not pod-name driven), (ii) the skip-login
  unauthenticated secret access (#3289), and (iii) generic XSS advisories in derivative packages.
  Do not claim a pod-name-to-RCE CVE for this product.
- NOT FOUND (unfetchable): Hacker News threads. WebFetch did not surface any HN thread about the
  Dashboard's security model in searches, and no HN thread was read directly.

(d) CANNOT INSTALL OR UPDATE APPS (NO CATALOG, NO HELM IN THE UI)
- Issue #7751 "add feature to support installing/upgrading helm charts applications on dashboard"
  (24 May 2023, 6 comments, closed 30 Mar 2024 as NOT PLANNED, labels kind/feature +
  lifecycle/rotten). Requester: "it's popular to install applications via helm charts". No maintainer
  review; auto-closed by the lifecycle bot.
  URL: https://github.com/kubernetes-retired/dashboard/issues/7751
- Corroborated from source: zero occurrences of "helm" anywhere in modules/web/src (ts + html).
  The only Helm in the product is the chart used to install the Dashboard itself.
- No app catalog / app store / marketplace exists in any version. The install path is
  image + YAML only. This is a structural absence, not a bug, so it attracts few issues but is the
  biggest capability gap vs Headlamp's plugin/app ecosystem.
- Related install friction: #6669 "Helm repository 404", #9675 "I can not install
  kubernetes-dashboard with helm", and a community thread on the chart repo disappearing
  (https://www.reddit.com/r/kubernetes/comments/1r27o01/kubernetesdashboard_helm_repository_is_gone/).
- Upgrade path for the product itself was also painful: Helm-only installs from v7.0.0, plus a
  chart-breaking rename of the service (kubernetes-dashboard-kong-proxy) and dropped chart values
  (enableSkipLogin, enableInsecureLogin). Issue #9605 "Namespace dropdown broken after upgrading
  chart 7.8.0 -> 7.9.0".

(e) GENERAL UX
- "Namespace dropdown is unusable at scale." #6405 "[UI & UX] Increase component size for namespaces
  dropdown" (9 comments) and #8496 (25 comments, above). Fixes shipped only after long delays:
  #10162 "feat: increase namespace dropdown panel height for better UX (#6405)", #9547 "feat: allow
  hiding 'All namespaces' in namespaces dropdown list" (12 comments).
  URLs: https://github.com/kubernetes-retired/dashboard/issues/6405 ,
  https://github.com/kubernetes-retired/dashboard/issues/9547
- "The YAML editor is the real interface, and it is not good." #1221 "YAML browser great; YAML editor
  not so helpful" (14 comments), #3263 "Restore search box in YAML manifest editor", #814
  "YAML/JSON editor: UX issues", #813 "YAML editor not available for Deployment resource", #807
  "Generic YAML editor for all resources".
  URL: https://github.com/kubernetes-retired/dashboard/issues/1221
- "No relationship view between resources." The official transition blog frames "Understanding
  relationships" as a Headlamp capability beyond the Dashboard, i.e. the Dashboard never had it.
  URL: https://kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/
- "Exec into pod does not work reliable." #7320, #2775 (alpine), #7114 (dashboard replicas).
- "Dashboard showing number of resources but not content." #7612 (9 comments) - the list/aggregate
  view is the default and the content view requires a second click.
- Community sentiment on the replacement, from search-result snippets only (Reddit could not be
  fetched - see the NOT FOUND note below): threads
  "The Kubernetes Dashboard is deprecated: Time to move..." (r/kubernetes)
  https://www.reddit.com/r/kubernetes/comments/1rbhd41/the_kubernetes_dashboard_is_deprecated_time_to/ ,
  "Kubernetes Dashboard being retired" https://www.reddit.com/r/kubernetes/comments/1q4szqy/kubernetes_dashboard_being_retired/ ,
  "Headlamp rules. Why do people insist on reinventing the wheel?"
  https://www.reddit.com/r/kubernetes/comments/1t4ubs0/headlamp_rules_why_do_people_insist_on/ ,
  "kubernetes-dashboard helm repository is gone" https://www.reddit.com/r/kubernetes/comments/1r27o01/ .
  NOT FOUND (unfetchable): upvote counts, comment counts and verbatim comment text for these Reddit
  threads - WebFetch refused both www.reddit.com and old.reddit.com. Treat all Reddit consensus
  numbers as unknown; the visible pattern in titles and the kubernetes.io blog is that the community
  consensus is "move to Headlamp".
- NOT FOUND: a Stack Overflow thread with a clearly attributable complaint about the Dashboard's UX
  or security model that I could fetch. Search results surfaced only
  https://discuss.kubernetes.io/t/kubernetes-dashboard-skip-login-argument/27599 and
  https://discuss.kubernetes.io/t/readonly-kubernetes-dashboard/5451 (both appeared in WebSearch
  results but were not fetched), so no consensus figures are claimed for them.
- NOT FOUND: a complaint that the Dashboard is "resource-only views with no edit". The opposite is
  true - the Dashboard has a full YAML editor for every resource kind. The real gap is that editing
  is YAML-only and does not adapt to RBAC, not that editing is absent.

## 11. INTERACTION PATTERNS WORTH ADOPTING

1. ONE NAMESPACE SWITCHER SCOPING EVERY LIST. A single global control, placed in the chrome (not
   per page), persisted in the URL so a view is shareable, with a client-side filter box and a
   grouped dropdown (NAMESPACES optgroup) plus an explicit "All namespaces" option that can be
   disabled per deployment. Source: modules/web/src/common/components/namespace/template.html.
2. SCOPED-AWARE NAVIGATION AFFORDANCE. One small "N" badge that expands to "Namespaced" on hover,
   so the user always knows whether the current page is namespace-scoped. Cheap, teaches the
   concept once. Source: modules/web/src/chrome/nav/item/component.ts.
3. CREATE-FROM-IMAGE 4-FIELD WIZARD with live validation. App name (max 24, charset rule, live
   uniqueness check, character counter), Container image (reference validator), Number of pods,
   Namespace. Only one disclosure ("Show advanced options") hides CPU/memory, command, privileged,
   env vars, labels, pull secret, description.
4. PROGRESSIVE DISCLOSURE via a single "Show advanced options" / "Hide advanced options" toggle.
   Exactly one switch, plain words, no separate modes. Source:
   modules/web/src/create/from/form/template.html:500.
5. USER-FACING VALIDATION SENTENCES, not YAML/schema errors. "Application name must start with a
   lowercase letter and contain only lowercase letters, numbers, and '-' between words." and
   "Deployment or service with this name already exists within namespace."
6. ROW-LEVEL ACTION MENUS. Edit resource / Delete resource / Scale resource / Restart /
   Trigger resource / Logs / Exec / Pin-Unpin, as icon buttons on each row and on the detail header.
   Common operations never require navigating away. Source:
   modules/web/src/common/components/actionbar/detailactions/.
7. LIST-LEVEL HEALTH BADGE rather than per-field colour coding. The coloured ratio bar
   (Running / Succeeded / Pending / Failed) at the top of the workload group answers "is my fleet
   healthy" in one glance. Source: modules/web/src/common/components/workloadstatus/component.ts.
8. GROUPED OVERVIEW WITH HIDEABLE SECTIONS. The Overview stacks Workloads / Service /
   Config and Storage / Cluster, each section individually collapsible, so a big cluster does not
   become an infinite scroll. Source: modules/web/src/overview/template.html.
9. PINNING. Let the user pin the resources they care about to the top of a list. Small, high-value,
   source: actionbar/detailactions/pin.
10. AUTO-LABEL THE CREATED OBJECT. The wizard writes the `k8s-app` label automatically so later
    views can group by app without extra work. Source: create/from/form/component.ts.
11. PREVIEW BEFORE APPLY for generated manifests (PreviewDeploymentDialogComponent in the create
    form), so the wizard is not a black box.
12. AUTO-SELECT A NEWLY CREATED NAMESPACE so the user does not have to switch context twice.

## 12. WHAT NEEDS A BACKEND CHANGE vs PURE UI

PURE UI (no API changes needed - a competitor can ship these immediately):
- A real create-from-image wizard with 4 required fields, live name uniqueness, and a single
  "Show advanced options" disclosure.
- An "Add to app" / "configure app" page that groups a Deployment with its Service, ConfigMap,
  Secret, Ingress and PVC - this is pure presentation over existing APIs.
- Hiding or disabling actions the user's token cannot perform. The Dashboard does NOT do this
  (issue #5271), but a competitor CAN: the UI can call a SelfSubjectAccessReview or simply
  attempt-and-disable based on the 403. This is a UI decision; the API already returns the answer.
- A failure surface that turns a raw API error into "what went wrong and what to do" - the
  information exists in the Status object, the Events and the pod Conditions; only the mapping is
  missing.
- Sticky namespace, "recently visited resources", persistent filters, keyboard shortcuts, a
  command palette - all client side.
- A per-app "overview" card (replicas ready/desired, restarts, last rollout time) assembled from
  existing list APIs.
- Namespace dropdown usability (panel height, hide "All namespaces", per-user namespace sets from a
  header or config map) - the data is already returned by /api/v1/namespaces; #8496 shows it can be
  done from a config map or an auth-proxy header.

REQUIRES BACKEND / PLATFORM CHANGE:
- Per-user identity and per-user RBAC evaluation. The Dashboard is a proxy that uses the presented
  token; to evaluate RBAC per user with OIDC, the platform must forward the user's identity
  (impersonation or a real auth-aware API client). Discussion #10437 and #8496 both land here, and
  maintainer mlbiam flagged that trusting inbound impersonation headers is itself a security risk.
- An app catalog / app store needs a registry API of curated applications, or a Helm/tiller-like
  backend. There is no such API in Kubernetes, and the Dashboard never built one (issue #7751).
- Helm chart install/upgrade from the UI needs a Helm client backend (repo list, values schema,
  release status). Not present in the Dashboard at all.
- Rollout status, paused state and "ReplicaFailure" badges need a controller-aware backend or a
  dedicated rollout API; the Dashboard shows raw conditions only.
- Cross-resource relationship graphs need an aggregation endpoint over many kinds.
- Multi-cluster views need a backend that proxies several clusters.
- Auditing who changed what requires a write-through API or an audit log.
- Secret handling (masking, rotation, external secret stores) needs a dedicated backend, not a
  generic YAML editor over the Secret kind.
- Plugin extensibility (the Headlamp model) needs the frontend to load third-party bundles, and a
  signed plugin registry.

## 13. URL LIST (every URL actually used)

First-party, product source and docs:
- https://kubernetes.io/docs/tasks/access-application-cluster/web-ui-dashboard/ - official docs page, deprecation banner, login/RBAC/deploy wizard
- https://github.com/kubernetes/dashboard - repo home, archive banner, README status (canonical: kubernetes-retired/dashboard)
- https://github.com/kubernetes-retired/dashboard - renamed repo (API: archived=true, pushed_at 2026-01-21)
- https://github.com/kubernetes-retired/dashboard/issues - issue tracker
- https://github.com/kubernetes-retired/dashboard/releases - release list, 7.14.0 latest, archive notice
- https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/chrome/nav - sidebar source (nav/template.html)
- https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/common/components/namespace - namespace switcher source
- https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/create/from/form - create-from-form wizard source
- https://github.com/kubernetes-retired/dashboard/tree/master/modules/web/src/login - login screen source
- https://github.com/kubernetes-retired/dashboard/tree/master/charts/kubernetes-dashboard - Helm chart, default RBAC
- https://github.com/kubernetes-retired/dashboard/blob/master/docs/common/arguments.md - v7 API args table
- https://github.com/kubernetes-retired/dashboard/blob/master/docs/user/access-control/creating-sample-user.md - sample user / cluster-admin tutorial
- https://github.com/kubernetes-retired/dashboard/blob/master/docs/user/accessing-dashboard/README.md - access methods
- https://groups.google.com/g/kubernetes-sig-ui/c/vpYIRDMysek/m/wd2iedUKDwAJ - SIG-UI archiving announcement
- https://kubernetes.io/blog/2026/06/01/dashboard-to-headlamp/ - official transition blog
- https://kubernetes.io/blog/2026/07/13/kubernetes-dashboard-to-headlamp/ - official step-by-step migration guide

GitHub issues / discussions (complaints):
- https://github.com/kubernetes-retired/dashboard/issues/9038 - "What happened to the --enable-skip-login flag?" (5 comments, ~4 reactions)
- https://github.com/kubernetes-retired/dashboard/issues/5271 - "Readonly Dashboard permission still has edit access" (7 comments)
- https://github.com/kubernetes-retired/dashboard/issues/7632 - "Using restricted Read Only User token ignored..." (7 comments)
- https://github.com/kubernetes-retired/dashboard/issues/7751 - "add feature to support installing/upgrading helm charts applications on dashboard" (closed not planned)
- https://github.com/kubernetes-retired/dashboard/issues/8496 - "[Multi-Tenant Auth] Ability to customize the namespaces dropdown behavior/contents" (~15 comments, 25 reported in search listing)
- https://github.com/kubernetes-retired/dashboard/discussions/10437 - "OIDC authentication works, but Dashboard ignores user / group RBAC" (0 replies, 1 reaction)
- https://github.com/kubernetes-retired/dashboard/issues/3289 - "Fix for unauthenticated secret access" (18 comments)
- https://github.com/kubernetes-retired/dashboard/pull/3400 - "Security fix (CVE-2018-18264)"
- https://github.com/kubernetes-retired/dashboard/pull/3289 - "Fix for unauthenticated secret access"
- https://github.com/kubernetes-retired/dashboard/issues/6405 - "[UI & UX] Increase component size for namespaces dropdown" (9 comments)
- https://github.com/kubernetes-retired/dashboard/issues/9547 - "feat: allow hiding 'All namespaces' in namespaces dropdown list" (12 comments)
- https://github.com/kubernetes-retired/dashboard/issues/10162 - "feat: increase namespace dropdown panel height for better UX (#6405)"
- https://github.com/kubernetes-retired/dashboard/issues/1221 - "YAML browser great; YAML editor not so helpful" (14 comments)
- https://github.com/kubernetes-retired/dashboard/issues/3263 - "Restore search box in YAML manifest editor"
- https://github.com/kubernetes-retired/dashboard/issues/814 - "YAML/JSON editor: UX issues"
- https://github.com/kubernetes-retired/dashboard/issues/813 - "YAML editor not available for Deployment resource"
- https://github.com/kubernetes-retired/dashboard/issues/807 - "Generic YAML editor for all resources"
- https://github.com/kubernetes-retired/dashboard/issues/7612 - "Dashboard showing number of resources but not content" (9 comments)
- https://github.com/kubernetes-retired/dashboard/issues/7320 - "exec into pod issue"
- https://github.com/kubernetes-retired/dashboard/issues/2775 - "exec into pod does not work reliable for alpine container"
- https://github.com/kubernetes-retired/dashboard/issues/7114 - "Exec into pod does not work reliable when dashboard replicas"
- https://github.com/kubernetes-retired/dashboard/issues/6669 - "Helm repository 404"
- https://github.com/kubernetes-retired/dashboard/issues/9675 - "I can not install kubernetes-dashboard with helm"
- https://github.com/kubernetes-retired/dashboard/issues/9605 - "Namespace dropdown broken after upgrading chart 7.8.0 -> 7.9.0"
- https://github.com/kubernetes-retired/dashboard/issues/9136 - "Kubernetes dashboard not list all namespaces on namespaces dropdown list"
- https://github.com/kubernetes-retired/dashboard/issues/8894 - "Allow hiding 'All namespaces' in namespaces dropdown list"

Security / third-party analysis:
- https://api.osv.dev/v1/vulns/CVE-2018-18264 - CVE-2018-18264 description and fix versions
- https://security.snyk.io/vuln/SNYK-WOLFILATEST-KUBERNETESDASHBOARD-15447764 - CVE-2026-27142 XSS in kubernetes-dashboard
- https://www.cve.org/CVERecord?id=CVE-2018-1002105 - CVE record (checked, different product area)
- https://securitylabs.datadoghq.com/cloud-security-atlas/vulnerabilities/exposed-kubernetes-dashboard/ - surfaced in search (not fetched)
- https://www.sysdig.com/blog/privilege-escalation-kubernetes-dashboard - surfaced in search (body not retrievable via WebFetch)
- https://discuss.kubernetes.io/t/kubernetes-dashboard-skip-login-argument/27599 - surfaced in search (not fetched)
- https://discuss.kubernetes.io/t/readonly-kubernetes-dashboard/5451 - surfaced in search (not fetched)
- https://www.reddit.com/r/kubernetes/comments/1rbhd41/the_kubernetes_dashboard_is_deprecated_time_to/ - surfaced in search, could not fetch
- https://www.reddit.com/r/kubernetes/comments/1q4szqy/kubernetes_dashboard_being_retired/ - surfaced in search, could not fetch
- https://www.reddit.com/r/kubernetes/comments/1t4ubs0/headlamp_rules_why_do_people_insist_on/ - surfaced in search, could not fetch
- https://www.reddit.com/r/kubernetes/comments/1r27o01/kubernetesdashboard_helm_repository_is_gone/ - surfaced in search, could not fetch
- https://github.com/kubernetes-retired/dashboard/blob/master/docs/common/dashboard-arguments.md at tag v2.7.0 - v2 flag table (enable-skip-login, enable-insecure-login, disable-settings-authorizer)

Local file:line references used above (from the archived master branch):
- modules/web/src/chrome/nav/template.html:26-273 - the entire sidebar
- modules/web/src/chrome/nav/item/component.ts - namespaced N badge animation
- modules/web/src/common/components/namespace/template.html - namespace switcher
- modules/web/src/common/components/namespace/component.ts - namespace service / URL param
- modules/web/src/create/template.html:20-38 - Create tabs
- modules/web/src/create/from/form/template.html:25,41-64,82,123,172,196-198,231-500 - wizard
- modules/web/src/create/from/form/component.ts - APP_LABEL_KEY k8s-app, nameMaxLength 24
- modules/web/src/login/template.html - Bearer token login
- modules/web/src/settings/global, modules/web/src/settings/local - Settings sub-pages
- modules/web/src/overview/template.html - overview group headers
- modules/web/src/common/components/workloadstatus/component.ts - status colors
- modules/web/src/common/components/podstatus/template.html - Pods status card
- modules/web/src/common/components/actionbar/detailactions/*/template.html - action tooltips
- modules/web/src/index.messages.ts:23 - Pin resource
- modules/web/src/resource/workloads/pod/detail/template.html:108-115 - Restarts
- modules/web/src/resource/ - resource kind tree
- modules/api/pkg/resource/pod/detail.go:129 - readOnly volume field
- modules/api/pkg/args/args.go - v7 args
- charts/kubernetes-dashboard/templates/rbac/api/role.yaml - minimal default Role
- charts/kubernetes-dashboard/README.md:138-149 - removal of enableSkipLogin/enableInsecureLogin
- docs/common/arguments.md - v7 args table
- docs/user/access-control/creating-sample-user.md - sample user + cluster-admin
- src/app/backend/args/builder.go:141,153 (tag v2.7.0) - SetEnableInsecureLogin / SetEnableSkipLogin
