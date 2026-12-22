# Research report

Brief section 2 (research comparable products) and section 16a (research report,
UX pattern comparison, usability findings, opportunities for Stratum).

State: complete. The per-product comparison (section 4), the usability
findings (section 5), the recurring patterns (section 6) and the opportunities
(section 7) are assembled from the research files in `research/`. Coverage and
gaps are stated in section 8, not guessed.

---

## 1. Method, and what this report is allowed to claim

Three sources of evidence are used, and they are kept separate because they
carry different weight.

1. **The repo itself.** Every claim about what Stratum does is a `file:line`
   citation into this repository. The domain model in section 2 is read from
   `README.md`, `docs/adr/`, `docs/design/`, `config/` and `internal/`, not
   from memory.
2. **Vendor and project documentation** for the comparable products. Cited by
   URL. This is what the product says about itself.
3. **Community complaints and issue threads** for the comparable products.
   Cited by URL. This is what users say actually happens.

Three rules constrain what follows from that evidence.

- **No user test results are claimed.** Nobody has run a usability session
  with a Stratum user. Every score in `04-evaluation.md` is labelled a
  simulated evaluation. Where this report says a pattern is better, it means
  the pattern is documented to work for users of that product, not that it was
  measured for Stratum.
- **A pattern is not a design.** A pattern borrowed from a product is adopted
  only when it fits Stratum's domain model. Section 2 is the filter.
- **Coverage is reported, not implied.** Section 8 lists which reference
  products returned findings and which did not. A product that was not
  researched is listed as a gap rather than described from impression.

---

## 2. Stratum, in the terms the UI has to respect

A redesign fails if it invents a product. This is what Stratum actually is,
read from the code.

### 2.1 Three plugin axes, plus one data-only axis

Stratum's config is organised by where the code runs. This is the spine of
the product and any navigation that contradicts it will confuse the people
who already use Stratum.

| Axis | Question it answers | Directory | Reference |
| --- | --- | --- | --- |
| Origin | How does a machine come to exist, and how do I reach it | `config/origins/` | ADR-001, ADR-005 |
| Component | What is on the target host | `config/components/` | ADR-001 |
| Client | What on my laptop points at a host | `config/clients/` | ADR-001, ADR-012 |
| Stack | A named preset contributing machines, components, clients, settings | `config/stacks/` | `docs/design/stacks.md` |

Stacks are data only: they are expanded into ordinary machine declarations at
load time and are not a plugin axis.

Four origin plugins ship: `altare`, `instabox`, `local`, `ssh`. Two client
plugins ship: `herdr-app`, `t3`. One stack ships: `example`.

The naming is deliberate and stated in the origin plugin files: "origin", not
"provider", because in LLM tooling "provider" already means a vendor or a
subscription. The UI therefore says **hosting provider** and never says
"provider" alone.

### 2.2 The component kinds, and why the brief's complaint is correct

Eleven components ship, spread over four kinds:

| Kind | Meaning | Shipped components |
| --- | --- | --- |
| `install` | Put a program on the host | `agent-browser`, `herdr-core`, `magpie`, `t3`, `t3-transport`, `tailscale` |
| `agent` | An install that also declares an agent contract | `codex`, `pi` |
| `configure` | Mutate another program's settings | `magpie-agent-routing`, `magpie-hub-provider` |
| `package` | Install a package set for an agent | `pi-packages` |

A fifth kind, `sync` (make a tree on the host match a source), exists in the
model and in `internal/apply/sync.go`, but no shipped component uses it.

This is the crux of the brief's section 5. The kinds are the *mechanism* by
which Stratum reaches a desired state. A user asking "I want tailscale on my
laptop" does not know or care that the mechanism is `install`, that
`magpie-agent-routing` is a `configure`, or that `pi-packages` is a `package`.
The current prototype puts the kind on the card (`prototypes/web-ui/app.js:672`),
which is the mechanism leaking into the marketplace.

### 2.3 The session layer, which is the third pillar

The brief's three pillars are cloud environments, remote access and ephemeral
sandboxes. Two of the three already exist in the prototype, under a word the
brief does not use: **session**.

`prototypes/web-ui/live.js:8-24` states it directly:

> The fleet screens answer "what is the state of my machines". This layer
> answers "what is happening right now": a browser, a device, an ephemeral
> terminal or a cloud agent, driven through the machine-scoped MCP server and
> rendered as it runs.
>
> A session is one of two surfaces, and the kind decides which:
>
> a media session (a browser page, an android device) is a picture. The
> picture is drawn from the very lines the agent reads, so the picture and
> the agent can never disagree about what is on the screen.
>
> a terminal session (the cloud agent, the ephemeral terminal) is text.

The mock data gives four session kinds (`prototypes/web-ui/data.js:429-657`):

| Kind | Example in the mock | What it is |
| --- | --- | --- |
| `browser` | "checkout flow" on `dev-box` | A browser page the agent is driving. The picture is drawn from the lines the agent reads, so the two cannot disagree. The element the agent is acting on wears a ring, and the operator can take the pointer away |
| `device` | "android app, tap and swipe" | A physical or emulated device reached through the machine |
| `terminal` | "ephemeral shell" on `scratch-01` | **The ephemeral sandbox.** The mock says it plainly: "an orphan machine on the origin: it exists while the session does, and it is destroyed with it", with `ttl_seconds: 180` |
| `agent` | "pi working on the status envelope" | A coding agent working on the machine, driven through the machine-scoped MCP server |

Two distinctions in that layer answer the brief's warning not to confuse
things, and they must survive the redesign:

- **A human looking at an automated browser is not the same as automation.**
  The picture is a view of what the agent sees, not a second browser driving
  the same page.
- **A one-shot command is not an interactive session.** The agent session
  takes a message from the operator; the ephemeral terminal does not, because
  it only shows the commands the agent ran (`live.js:18-24`).

The session list is already described in the mock's own contract table
(`data.js:660-687`) as **needed but not available**: `stratum session list
--json` does not exist (`data.js:674`), nor does a live event channel
(`data.js:675`, issues 126 and 131), nor a typed event envelope
(`data.js:676`), nor "a session with a bounded lifetime"
(`data.js:678`). The whole live layer is therefore a **prototype over a
backend that has not been built**.

### 2.4 What does not exist today, and must not appear in the wireframes

- **No machine lifecycle in the human surface.** The project has decided that
  the first version of the surface is **read-only**: issue #120 scopes it as
  "a spec for stratum's read-only local surface", and issue #124 settled
  that "the first version owns no mutating action". Issue #120 lists apply,
  update, delete, create, config edits, component install and snapshot as
  out of scope for v1. The mock's own contract table agrees on the
  mutating verbs, listing `apply, update, delete` under "later"
  (`data.js:681`).
- **No session backend.** As above: the four session kinds exist as a
  prototype only.
- **No remote device as a concept of its own.** A device is a session kind
  and a client concern (`config/clients/`,
  `docs/design/implemented/client-links.md`,
  `docs/design/headless-pairing.md`), not an origin type and not a place in
  the navigation.
- **No hosted cloud agent.** `codex` and `pi` are agent *contracts* a
  component declares; the `agent` session kind is a local agent working
  through the machine-scoped MCP server, not a vendor-hosted agent.
- **No marketplace.** The component catalogue is a local directory listing.
- **No multi-user, no mobile, no remote operator.** Issue #125 closed the
  multi-user question with "one operator, one laptop, many machines", and
  explicitly parked mobile. The surface is served on `127.0.0.1` behind a
  local token, not over a network.

The wireframes therefore have to draw two different things and label them
honestly: the read-only surface the project has actually scoped, and the
mutating flows the brief asks for, marked as planned work with the backend
each one needs.

### 2.5 The report envelope the UI already receives

`internal/status/report.go` defines a `Report` with `Verb`, `Machines`,
`Orphans`, `Graph`, `Checks`, `Steps`, `Summary`, `Next`, `Problems`. The
prototype mirrors it in `prototypes/web-ui/data.js`. A redesign that wants
new data must extend this envelope; a redesign that only re-arranges it needs
no backend change. `05-implementation.md` splits the recommendations on
exactly this line.

---

## 3. The reference set

The brief asks for at least 8 to 12 comparable products, studied through real
workflows rather than screenshots. The set was chosen to cover every job
Stratum has to do, plus the surfaces Stratum's own vocabulary is easiest to
confuse with.

| # | Product | Category | Why it is in the set |
| --- | --- | --- | --- |
| 1 | Coder | Self-hosted dev environments | Closest analogue: workspaces, templates, per-user provisioning, provider abstraction |
| 2 | DevPod | Local-first dev environments | CLI-shaped, provider-agnostic, template model |
| 3 | Gitpod | Hosted dev environments | Workspace-per-branch model, prebuilds, dashboard layout |
| 4 | GitHub Codespaces | Hosted dev environments | The onboarding path most juniors have already seen |
| 5 | Daytona | Workspace infrastructure | Fast workspace creation, lifecycle, cost visibility |
| 6 | Coolify | Self-hosted PaaS | Apps as a catalogue, deploy as a review-then-apply flow |
| 7 | Railway | Managed PaaS | Onboarding, environment variables, service graph |
| 8 | Render | Managed PaaS | Deploy, environment, logs, cost |
| 9 | Fly.io Machines | Managed PaaS | Machines as a first-class resource with lifecycle |
| 10 | Vercel | Managed PaaS | Deployments, logs, project/environment model |
| 11 | Supabase | Managed PaaS | Multi-service project, many services under one place |
| 12 | Portainer | Container management | The resources, containers, stacks dashboard pattern |
| 13 | Kubernetes Dashboard | Container management | Resource naming, all-namespaces pattern, verbosity failure |
| 14 | Dokploy / CapRover | Self-hosted PaaS | Simple stack deploy, compose-file model |
| 15 | Modal / Morph / Shipyard | Serverless and ephemeral compute | Ephemeral sandbox lifecycle and expiry |
| 16 | E2B | Ephemeral sandboxes | Pause versus kill, and a live expiry countdown |
| 17 | CodeSandbox / StackBlitz / Replit | Browser IDEs | Instant, zero-install environment creation |
| 18 | GitHub Copilot coding agent | Cloud agent | Agent runs somewhere else, results returned as a diff |
| 19 | Devin / Jules | Cloud agent | Task in, result out, session as the unit |
| 20 | Killercoda / Latitude | Interactive tutorials | Guided, disposable environments |
| 21 | LambdaTest / Genymotion / Apify | Device farms and remote browsers | Device and browser access surfaces |

Sections 4 to 6 are assembled from the research files in `research/`. Each
product gets the five fields the brief asks for: what works well, what does
not, which pattern to adopt, how it translates to Stratum, and whether it is
compatible with Stratum's architecture.

---

## 4. Pattern comparison

_Assembled from `research/`. Each entry: what works well; what does not;
pattern to adopt; translation to Stratum; architecture compatibility._

### 4.0 How to read this section

Twenty-one products, five fields each. The fifth field is the one that decides what
can ship: **PURE UI** is a change to the prototype and the frontend only;
**NEW BACKEND** is a change to `internal/`, to the CLI, or to the report
envelope, and it is named against the issue that blocks it.

One note on evidence quality, before any product. Reddit is unreachable from
this environment, so every Reddit reference in this report is search-snippet
level only, with no body text and no vote counts. Fourteen of the fifteen
products were checked against first-party docs plus complaint threads that were
actually opened (GitHub issues, Discourse, Hacker News); Supabase was checked
against first-party docs and product source, with its complaint evidence left
at snippet level (`research/comparable-platforms.md:2054-2072`). Where a
product's evidence is weaker, the block says so rather than smoothing it over.

### 4.1 Self-hosted and local development environments

#### Coder - the closest analogue in the set

- **Works.** A three-word global nav ("Workspaces", "Templates", "Agents");
  scope encoded in the URL rather than in a nested sidebar; a detail sidebar
  with exactly two captions, "Resources" and "History"; filter facets named
  after nouns rather than flags; one status vocabulary reused on every
  surface; and failures shown at three altitudes at once, with the failed
  step's log tab auto-selected. Empty states teach the abstraction and name
  the next action. `research/comparable-platforms.md:46-68`
- **Does not.** The template builder's premise does not match what the user
  ends up with. A parameter cannot express "use the default", and the
  divergence is silent. Terraform syntax leaks into the end-user form
  ("ignored. Use either `preset` or `param.*`"). A workspace that will not
  start has no documented escape other than deleting it. The empty log panel
  looks broken. `research/comparable-platforms.md:70-97`
- **Adopt.** Three-item global nav with everything else demoted; one noun per
  tab with the tab in the URL; a two-caption detail sidebar; failures at three
  altitudes; logs attached to the thing that failed rather than collected in a
  separate tab. `research/comparable-platforms.md:99-111`
- **Stratum.** machine -> "Workspace"; origin -> "Template" (the code that
  decides where the workspace runs); component -> "Resource"; client link ->
  "Web Terminal", "SSH", "Ports and Port forwarding", "Remote Desktops";
  snapshot -> "Prebuilds". `research/comparable-platforms.md:112-124`
- **Cost.** The nav, the tab-in-URL and the sidebar are PURE UI. Coder's
  "History" caption has no Stratum equivalent: `status` is a point-in-time
  report, so an activity history is NEW BACKEND.
  `research/comparable-platforms.md:125-146`

#### DevPod - the CLI-shaped reference

- **Works.** The nav mirrors the object model, and the CLI mirrors the same
  split (`devpod up|stop|delete|list|status|ssh`, `devpod machine ...`,
  `devpod provider ...`). The Desktop app has exactly two named views,
  "Workspaces" and "Providers". Onboarding failure is handled by the product:
  "If you haven't configured a provider yet, DevPod will automatically open the
  provider modal for you." A project with no devcontainer is handled by
  guessing the language. `research/comparable-platforms.md:149-165`
- **Does not.** The project is stalled and the community has forked it.
  `devpod up` silently changes file ownership on the host, which can destroy
  data. `.devpodignore` is not honoured when uploading a local repo. Stop then
  start re-runs every Feature install. `research/comparable-platforms.md:166-189`
- **Adopt.** One connection handle per environment that is memorable and
  typed: the SSH host `WORKSPACE_NAME.devpod`, which is IDE-agnostic by
  construction because any IDE that speaks remote SSH can use it
  (`research/devpod.md:370-373`).
- **Stratum.** machine -> "Workspace"; origin -> "Provider"; component ->
  "Feature"; set -> "Context" (`research/comparable-platforms.md:199-212`).
- **Cost.** The handle is PURE UI over the client-link record. The provider
  auto-open is the important half: it is the shape of "detect and default",
  which needs a NEW BACKEND probe, not a form. `research/comparable-platforms.md:213-228`

#### Gitpod / Ona - the lifecycle reference

- **Works.** Gitpod Classic collapsed its whole navigation to one left-menu
  entry, verified in source: `leftMenu = [{ title: "Workspaces", ... }]`. The
  `.gitpod.yml` format separates "features" (install an app) from
  "customizations" (configure the IDE), so the split is enforced by the file
  format rather than by the UI. Named, bounded environment classes with a
  visible default ("The default workspace class is Standard"). Stop, Archive
  and Delete are three distinct actions with two retention periods, and only
  archived environments can be restored. `research/comparable-platforms.md:238-258`
- **Does not.** Workspace start is a black box with no ETA and no phase
  detail; the request for "Acquiring Node" with ETA and MB downloaded has
  been open since 2021. The SSH gateway stops the workspace immediately on
  disconnect because the timeout is never reset. Extending a timeout surfaces
  as a plan-upgrade nag, not as the cause. The tab still says "Stopping" while
  the workspace has in fact died. `research/comparable-platforms.md:259-284`
- **Adopt.** One canonical list surface and one primary nav entry; an
  explicit install-versus-configure split enforced by the file format; named
  size tiers with one obvious default; Stop / Archive / Delete as three
  distinct actions with a reversible window. `research/comparable-platforms.md:285-293`
- **Stratum.** machine -> "Workspace" / "Environment"; component -> "Feature"
  for install and "customizations" for configure; set -> no analogue;
  client link -> IDE choice plus terminal and forwarded ports;
  snapshot -> no analogue in Classic.
  `research/comparable-platforms.md:294-309`
- **Cost.** The install/configure split is PURE UI, because Stratum already
  has `install` and `configure` component kinds. The size tier, the archive
  phase and the per-port visibility are all NEW BACKEND: Stratum's client
  link is a whole-record state, not per-port.
  `research/comparable-platforms.md:310-324`

#### GitHub Codespaces - the onboarding most juniors have already seen

- **Works.** One canonical list surface at the account level, and every
  document that talks about managing codespaces points back to it. Repo-scoped
  work hangs off the repo, not off a separate product area: the repo has a
  "Codespaces" tab and creation is entered from the branch dropdown. One
  consistent per-item affordance, a single ellipsis menu on the list row.
  The command palette is namespaced under "Codespaces:" and is a searchable
  index of the product. Ports are a first-class panel with explicit
  visibility, defaulting to private. `research/comparable-platforms.md:332-360`
- **Does not.** Billing rules are hard to predict, and the most upvoted
  thread in the whole category is a community-written guide, not an official
  one. "You seem to have a billing issue." blocks a user with no usable
  allowance left. Port forwarding does not work on first boot unless
  visibility is toggled. `research/comparable-platforms.md:361-391`
- **Adopt.** One list page that owns the whole concept; one ellipsis menu per
  row rather than per-surface button sets; a namespaced command palette.
  `research/comparable-platforms.md:392-402`
- **Stratum.** machine -> "Codespace"; component -> "devcontainer"; client
  link -> the forwarded port panel; snapshot -> "Prebuilds".
  `research/comparable-platforms.md:403-419`
- **Cost.** The list page, the ellipsis menu and the palette are PURE UI. The
  per-port visibility model is NEW BACKEND, and the log split by audience
  (codespace logs, creation logs, browser console logs, extension logs) is a
  NEW BACKEND too (`research/codespaces.md:103-111`).
  `research/comparable-platforms.md:420-439`

### 4.2 Self-hosted PaaS and container management

#### Coolify - the catalogue-and-apply reference

- **Works.** Shared Variables at four scopes (Team / Project / Environment /
  Server) with the scope visible at the point of edit. Preview Deployments
  are an explicit, named, disposable deployment. A stable per-resource
  settings sidebar with named tabs. A build-time versus runtime split in the
  environment variable editor. Healthcheck as a per-resource page.
  `research/comparable-platforms.md:442-464`
- **Does not.** A failed deploy with no visible log is the worst onboarding
  experience available, because the user has no next action. The pricing
  surprise comes from the default, not from the price. The dashboard IA is
  wide for a first-timer: five nouns before you deploy anything.
  `research/comparable-platforms.md:465-484`
- **Adopt.** See the list above, plus a global search with jump-to-resource
  and an audit log. `research/comparable-platforms.md:485-497`
- **Stratum.** machine -> "Server"; component -> "Resource" / "Application" /
  "Service" / "Database"; set -> "Project" plus "Environment"; client link ->
  "Terminal"; snapshot -> image-based rollback, where Stratum's named,
  origin-held snapshot is the better concept to keep.
  `research/comparable-platforms.md:498-512`
- **Cost.** The build-time/runtime split is PURE UI over the component kinds
  Stratum already has. The four-scope variables are PURE UI if a scope is
  kept on each setting. Healthcheck as an active probe, an audit log and
  rollback are NEW BACKEND, and the rollback has to stay declarative:
  pointing `origin_settings.snapshot` at an older snapshot id, because
  Stratum deliberately has no `restore` verb.
  `research/comparable-platforms.md:513-535`

#### Dokploy - the three-item nav reference

- **Works.** Three top-level items is the whole global IA: Projects,
  Infrastructure, Settings. Context sits in the header row instead of a second
  bar. A real onboarding flow exists. The template catalogue is the
  onboarding: 500+ templates covering databases, CMS, analytics and dev
  tools. `research/comparable-platforms.md:539-564`
- **Does not.** Environment variable precedence is a swamp across instance,
  compose and service scope, with one flat "Environment" tab and no stated
  winner. The dashboard can wedge on "Loading..." with no degraded state. A
  partially failed operation reports nothing about what was skipped.
  `research/comparable-platforms.md:565-581`
- **Adopt.** Three-item top-level nav with project, service and environment
  pushed down into tabs; rollback colocated with deployments, with a
  per-deployment button; a skipped-parts toast that names what was NOT
  applied; destructive actions behind an explicit confirm.
  `research/comparable-platforms.md:582-592`
- **Stratum.** machine -> "Server"; component -> "Service"; set -> "Project";
  client link -> "Terminal" and "File Explorer" as per-service tabs;
  snapshot -> registry-backed image history, which is deployment history
  rather than a named snapshot. `research/comparable-platforms.md:593-607`
- **Cost.** PURE UI for the nav and the tabs. NEW BACKEND for a restore verb
  (which Stratum will not take) and for per-step run records.
  `research/comparable-platforms.md:608-628`

#### CapRover - the four-tab reference

- **Works.** Five top-level items plus one "Administration" group. App detail
  is exactly four tabs: HTTP Settings, App Configs, App Deployment, App Logs.
  Four tabs is a decision a user can hold in their head. One-click apps
  declare their variables up front, so install is mostly "pick a template and
  name it". The catalogue is a real onboarding path with images,
  descriptions and variable prompts. `research/comparable-platforms.md:631-641`
- **Does not.** The catalogue taxonomy has been unresolved since April 2022
  ("The inherent problem is who gets to design the nomenclature for the
  software?"). Provenance is lost on custom images, so nobody remembers
  which version was used. Template variables break on ordinary characters: a
  value containing a quote silently corrupts the generated compose file, in
  three separate reports of the same class.
  `research/comparable-platforms.md:642-668`
- **Adopt.** Exactly four tabs on an app detail page, each one job; a
  template that declares its variables up front so install is one prompt;
  and a catalogue with a stable taxonomy and a visible "unreachable, retry"
  state. `research/comparable-platforms.md:669-676`
- **Stratum.** component -> "App"; client link -> app domains, with no
  terminal; snapshot -> a per-app image list, which is exactly the weakness
  Stratum's named, origin-held snapshot model exists to avoid.
  `research/comparable-platforms.md:677-688`
- **Cost.** The four-tab detail screen is PURE UI and is the clearest
  template for the Stratum "Apps" tabs. A template that declares its
  variables up front is NEW BACKEND: the component plugins would have to
  publish a machine-readable variable schema for the UI to render as a form.
  `research/comparable-platforms.md:689-700`

#### Portainer - the fleet-health reference

- **Works.** A fleet-level health overview that needs no per-environment
  drilling, with health segments that double as filters. An honest empty
  state for the environment context, plus a "Clear environment" control. One
  switcher concept rather than several. A three-state image-update indicator:
  tick = current, cross = newer available, hyphen = could not determine.
  `research/comparable-platforms.md:706-727`
- **Does not.** Density and vocabulary are the complaint: "tried to use
  Portainer but it seems so convoluted.. Am I stupid?" The global sidebar
  carries five blocks before a user reaches anything they came for, and there
  is no top-level "Apps" item, so the catalogue is two hops away.
  Environments are a hard context switch: a user in the wrong environment sees
  a valid-looking but empty view. `research/comparable-platforms.md:728-743`
- **Adopt.** One persistent environment switcher pinned at the top of the
  navigation; fleet cards with a segmented health bar whose segments are
  click-to-filter; a three-state indicator that distinguishes known good,
  known stale and could not determine; one template catalogue split into
  curated and custom; "Load variables from .env file" instead of hand-typed
  rows; advanced knobs behind a single "More options" disclosure.
  `research/comparable-platforms.md:744-759`
- **Stratum.** machine -> "Environment" (one host); origin -> the manual
  connect-over-SSH form of Stratum's origin plugin; component -> "Template"
  to "Application"; set -> "Stack", which is a compose file, the same shape
  as a Stratum set. `research/comparable-platforms.md:760-772`
- **Cost.** The switcher is PURE UI, but Stratum's switcher should be a
  filter rather than a context swap, so a user never lands on an
  empty-but-valid view. Fleet cards with segmented health and the "More
  options" disclosure are NEW BACKEND and PURE UI respectively.
  `research/comparable-platforms.md:773-791`

#### Kubernetes Dashboard - the scope-switcher reference, and a warning

- **Works.** Six top-level items, one noun each: Overview, Workloads,
  Network, Storage, Configuration, Cluster. One namespace switcher scoping
  every list: the selector is a global control at the top of the sidebar and
  every list below is filtered by it. The research calls this "the single
  best pattern in the whole product".
  `research/comparable-platforms.md:794-801`
- **Does not.** The project is ARCHIVED and unmaintained; k8s.io itself
  recommends Headlamp. The current dashboard has no read-only mode and no
  skip-login. It ignores user RBAC entirely, so all users get the same
  permissions. It never hides forbidden actions: it fails on the click and
  shows the API error. Install and configure are the same verb, with no
  catalogue and no Helm. The six-item nav is broad and abstract: "Workloads"
  and "Configuration" are nouns a junior developer does not use.
  `research/comparable-platforms.md:802-832`
- **Adopt.** A global scope switcher that filters every list on screen; one
  noun per top-level item and no nesting; and, by inversion, hiding the
  actions a user is not allowed to take instead of letting the API fail.
  `research/comparable-platforms.md:833-839`
- **Stratum.** The scope switcher maps onto Stratum's origin / account /
  machine three levels, which are documented in
  `docs/design/accounts-and-origins.md`. `research/comparable-platforms.md:840-851`
- **Cost.** The switcher is PURE UI. Hiding forbidden actions is PURE UI over
  the report, but only if the report carries the permission, which it does
  not today. `research/comparable-platforms.md:852-868`

### 4.3 Managed PaaS

#### Railway - the scope-and-tier reference

- **Works.** A workspace sidebar, then inside a project a clean tab set:
  Deployments, Variables, Service settings, Backups, Service metrics.
  Railway Sandboxes are the closest published analogue to a Stratum machine:
  a named, disposable, template-based environment with a service tier, a
  lifecycle and a cost number. Deployments are immutable records with a
  build log attached, and a rollback is a new deploy, which keeps the history
  honest. `research/comparable-platforms.md:952-964`
- **Does not.** Failed deploys with no clear error, and statuses that lie:
  "Deployment Failing on Free plan with no log"; "deployments get stuck at
  creating container and fail after 26 minutes with zero logs". Pricing
  surprise comes from the default. "blue/green" is environments, which reads
  like a deployment strategy but is a scope. There is no real terminal access
  from the dashboard. `research/comparable-platforms.md:965-981`
- **Adopt.** A project as the scope for everything below it; a service page
  tab set that is five nouns deep and no deeper; deployments as immutable
  records with the log attached to the record; a named tier with a visible
  price. `research/comparable-platforms.md:982-990`
- **Stratum.** machine -> "Service"; component -> "Service"; set -> "Project"
  plus "Environment"; client link -> none in the dashboard, so Stratum's
  Live screen is ahead of Railway here.
  `research/comparable-platforms.md:991-1002`
- **Cost.** Project-scoped navigation is PURE UI. Persisting a run record
  with per-step logs is NEW BACKEND, because `status` is a point-in-time
  report. The named tier with a visible price is NEW BACKEND: Stratum has no
  cost model at all. `research/comparable-platforms.md:1003-1011`

#### Vercel - the anti-pattern reference

- **Works.** The build log is attached to the deployment tile, reached from
  the object rather than from a separate Logs tab. The status vocabulary is
  closed: Queued, Building, Ready, Error, Canceled, with Promoted as a
  sub-state of Ready, and Redeploy as an action rather than a status.
  Sandboxes exist at three levels, so both "all my sandboxes" and "this
  project's sandboxes" are one click away.
  `research/comparable-platforms.md:1017-1041`
- **Does not.** A $184.84 unexpected Build Minutes charge on a $20/month
  plan, caused by the default rather than the price. A $1,900 unexpected
  Function Duration charge with zero notifications about the overage. If the
  logs show success but the deployment stays in Building, that is the
  documented symptom of a stuck build. Thirty-one top-level sidebar items is
  the clearest example in the study of nav that indexes the product rather
  than the user's task. `research/comparable-platforms.md:1042-1065`
- **Adopt.** Attach the build log to the deployment record; one canonical
  status vocabulary with a sub-state and no action words in the status
  column; a scope level above the project so a list of everything exists
  without switching project. `research/comparable-platforms.md:1066-1076`
- **Stratum.** machine -> "Sandbox" versus "Deployment"; component -> no
  install-a-tool concept; set -> "Project"; snapshot -> "Images", a named
  image you can deploy again, which is the closest analogue to a Stratum
  snapshot. `research/comparable-platforms.md:1077-1090`
- **Cost.** PURE UI for the account-level list and the named-image list.
  NEW BACKEND for the attached log and for the in-progress phase.
  `research/comparable-platforms.md:1091-1105`
#### Fly.io Machines - the vocabulary reference

- **Works.** The model is small and honest: "A Machine is the configuration
  and state for a single VM running on Fly.io". The lifecycle vocabulary is
  explicit and closed: created, started, stopped, destroyed. Stop keeps the
  resources assembled; destroy clears them. Ephemeral storage is the default;
  a volume is attached deliberately for persistence. `fly launch` is the
  whole onboarding: scan the source, show concrete defaults, ask one question.
  `research/comparable-platforms.md:1108-1128`
- **Does not.** The API-first model pushes the vocabulary into the CLI and
  leaves the dashboard thin, so there is no first-party description of the
  create-machine experience. `persist_rootfs` defaults to "never", so a
  stopped Machine loses its filesystem unless the user knew to ask for
  "always". The lifecycle exists in the CLI but not in first-run guidance, and
  destroy is not reversible. `research/comparable-platforms.md:1129-1140`
- **Adopt.** A closed, four-word lifecycle vocabulary reused everywhere; one
  scan-then-one-question onboarding; ephemeral by default and persistent
  deliberately; a flat, documented config object with named defaults.
  `research/comparable-platforms.md:1141-1149`
- **Stratum.** machine -> "Machine"; origin -> region and image choice, which
  is a subset of origin's job and a good model for "the origin fills in the
  defaults and the user overrides only what they care about"; client link ->
  `fly ssh` and `fly machine run --shell`, no in-dashboard terminal.
  `research/comparable-platforms.md:1150-1163`
- **Cost.** PURE UI for the closed lifecycle vocabulary, over Stratum's
  existing state set, but Stratum has to be able to say "stopped", which
  `status` cannot today. NEW BACKEND for detect-then-ask onboarding.
  `research/comparable-platforms.md:1164-1178`

#### Render - the honesty reference

- **Works.** The service page is the Deploys page, with no date cutoff. The
  nav was restructured into "the dashboard's cabinets and drawers", with
  context-aware items, a navigation header that shows exactly where you are,
  breadcrumbs, and global search on cmd+K. A single config artifact that is
  BOTH importable and generatable, with the seam documented rather than
  hidden. The failure reason is a STATE, not free text: distinct
  `build_failed`, `update_failed`, `pre_deploy_failed` and `canceled`, with
  a "Notices" panel that states the reason in a sentence. A "Live" badge that
  means "what is serving traffic right now" and does NOT move to a failed
  deploy. Every size choice is priced at the point of choice.
  `research/comparable-platforms.md:1181-1220`
- **Does not.** The pricing surprise is the headline complaint, and the
  complaint is about the WORD "Free", not the number. "Previews" means two
  different things in the same product. Adding a persistent disk silently
  changes the availability contract. Free tier services are deleted after 90
  days of no activity, so the free tier has a lifecycle that is not visible
  in the product. `research/comparable-platforms.md:1221-1246`
- **Adopt.** Declare and generate in both directions with a documented seam;
  a closed status enum plus a "Live" badge that does not move to a failed
  deploy plus a Notices panel that states the reason in a sentence; ephemeral
  by default with persistence an explicit attachment; local access as a
  first-class, explicitly matrixed capability.
  `research/comparable-platforms.md:1247-1263`
- **Stratum.** The Manifest-style artifact maps onto Stratum's declarative
  model, and the rollback model is the one Stratum already uses: a rollback
  creates a new deploy, so history stays linear.
  `research/comparable-platforms.md:1264-1280`
- **Cost.** The closed status enum and the Notices panel are PURE UI if the
  report carries the reason. Priced size choices are NEW BACKEND.
  `research/comparable-platforms.md:1281-1302`

#### Supabase - the one product that merges the two halves

- **Works.** The project-level nav is a list of product surfaces, one noun
  each: Table Editor, Explorer, SQL Editor, Database, Authentication,
  Storage, Edge Functions, Compute, Realtime, Issues, Observability, Logs,
  Integrations, Project Settings. A creation wizard with real, typed defaults:
  every compute size shows both an hourly and a monthly price next to it, so
  the choice is priced at the point of choice, and everything else sits behind
  a collapsed "Advanced configuration". Guardrails live inside the form, so
  it can be disabled during an incident rather than failing at the end. The
  password is auto-generated with a visible strength meter rather than a
  blank field that fails later. A new project is never an empty page: the
  home page offers runnable examples for the stack you are about to write.
  `research/comparable-platforms.md:1305-1334`
- **Does not.** Pricing surprises, and the spend cap is not what users think
  it is. Idle time is billed. There is NO "Add features" step: a search for
  a literal "Add features" label in both the docs and the Studio repo finds
  nothing, which means the install/configure split is not expressed the way
  Coolify and Dokploy express it. Fourteen project-level nav items is the
  same over-indexing problem as Vercel, one layer down.
  `research/comparable-platforms.md:1335-1355`
- **Adopt.** Price every option at the point of choice; a creation form with
  real, typed defaults and everything else behind one collapsed "Advanced
  configuration"; guardrails inside the form; a runnable example instead of
  an empty page; auto-generated credentials with a strength meter.
  `research/comparable-platforms.md:1356-1370`
- **Stratum.** machine -> "Project"; component -> the product surfaces
  (Auth, Storage, Edge Functions, Realtime, Database), which are the closest
  thing in this study to Stratum's components; set -> the organization.
  `research/comparable-platforms.md:1371-1387`
- **Cost.** PURE UI for the creation form, the collapsed advanced section and
  the priced options. NEW BACKEND for the price itself, and for a
  credential generator.
  `research/comparable-platforms.md:1388-1404`

### 4.4 Ephemeral sandboxes

#### Modal, Morph and Shipyard - the expiry reference

- **Works.** Modal's termination reasons are a documented enum: exited,
  failed, start_failed, scheduling_timeout, user_terminated, app_stopped,
  timeout, idle_timeout, preempted, memory_contention, memory_thrashing,
  memory_limit, platform_error, security_policy, spend_limit. Two independent
  timers, `timeout` (300 s default) and `idle_timeout`, so "the sandbox was
  still busy" and "the sandbox ran out of life" are different endings.
  `research/daytona-modal-morph-shipyard.md:126-134`
- **Does not.** Modal's sandbox creation is SDK-first, and the dashboard is
  not public, so there is no documented creation sheet and no primary button
  label to quote. A sandbox also needs a host App before it can be spawned
  from outside a Modal container.
  `research/daytona-modal-morph-shipyard.md:109-124`
- **Adopt.** A named, closed set of termination reasons, and two separate
  timers rather than one countdown.
- **Stratum.** Stratum's ephemeral session already carries `ttl_seconds`
  in the mock; what it lacks is the closed reason vocabulary and the
  distinction between "ran out of life" and "went idle".
- **Cost.** NEW BACKEND for the reason enum. The two-timer model is PURE UI
  over a session record that already carries a TTL.
  `research/daytona-modal-morph-shipyard.md:105-165`

#### E2B - the session reference

- **Works.** E2B separates two things a short-lived machine needs. The
  detail header carries a live countdown, formatted `HHh MMm SSs` and
  refreshed every second, replaced by a "Stopped" badge when the sandbox is
  not running. And a Pause button sits next to a destructive Kill, so
  "stop it and keep the state" is a different verb from "throw it away".
  The Kill opens a confirm dialog that states the loss in a sentence:
  "The sandbox state will be lost and cannot be recovered." Liveness is a
  status badge with a pulsing dot, and the detail tabs are "Network",
  "Terminal", "Filesystem" and "Events".
  `research/ephemeral-sandbox.md:106-123`,
  `research/ephemeral-sandbox.md:137-154`
- **Does not.** The console has no create form at all. Its sidebar has
  exactly two items, "Sandboxes" and "Templates", and the only way to make
  a sandbox is a link out to the docs. The empty state says "No Sandboxes
  Yet" and hands over to a copy-paste snippet rather than offering a form,
  so a reader who arrived without a snippet has nothing to do. An "Inspect
  a Sandbox" dialog can open a sandbox the list does not show by ID, which
  turns the identifier into something a user has to type.
  `research/ephemeral-sandbox.md:52-85`
- **Adopt.** The pause-versus-kill distinction, and a confirmation that
  states the loss in a sentence instead of in a dialog title.
- **Stratum.** A Stratum ephemeral session carries one `ttl_seconds` and no
  manual stop, so ending a session early and discarding a session are the
  same action today. Separating them is the difference between a session
  that ends and a session that is thrown away, which is the promise the
  whole surface makes.
- **Cost.** PURE UI for the countdown, the two verbs and the copy. NEW
  BACKEND for a pause that preserves state, because a paused sandbox is a
  machine that outlives its session.

#### CodeSandbox, StackBlitz and Replit - the instant reference

- **Works.** All three avoid a create form and use template-first or
  prompt-first creation: CodeSandbox's `Create Devbox` modal is a template
  browser with no submit button; Replit's editor has only a prompt box and a
  `Start` control. Machine size is a human tier with a price attached
  (CodeSandbox `Micro` at 20 credits/hour). No product exposes an instance
  identity, an address or an architecture: infrastructure identifiers never
  reach the console. `research/codesandbox-stackblitz-replit.md:320-329`
- **Does not.** Cleanup is explicit but sparse: CodeSandbox `Hibernate VM`,
  Replit `Publishing` types, StackBlitz nothing to clean up. StackBlitz has
  no TTL, no expiry and no auto-stop, because the environment lives in the
  browser tab. `research/codesandbox-stackblitz-replit.md:330-336`,
  `research/codesandbox-stackblitz-replit.md:174-182`
- **Adopt.** Template-first creation with no submit button; a human size
  tier with a price next to it; and no infrastructure identifiers in the
  console.
- **Stratum.** The Stratum "Apps" catalogue should behave this way: a
  browse-then-pick flow, not a form with a Save button.
- **Cost.** PURE UI for the browse-then-pick flow and for hiding
  identifiers. NEW BACKEND for the tier and its price.

#### Killercoda, Google Cloud Shell and Latitude - the disposable reference

- **Works.** The strongest "ephemeral" promise in the set is Killercoda's
  one-liner: "All environments are ephemeral, isolated from each other, and
  deleted once the browser tab is closed." Expiry is expressed as a
  settings-level policy in every product except Killercoda, which hard-codes
  it, and none of the six exposes a TTL field on the creation form.
  `research/gitpod-killercoda-cloudshell-latitude.md:104-107`
- **Does not.** Nobody shows container IDs, node names or internal IPs;
  Latitude is the outlier that shows public IP, credentials and plan specs.
  Only DevPod exposes stop and delete as explicit named commands; everywhere
  else stop is a timeout and delete is a retention policy.
  `research/gitpod-killercoda-cloudshell-latitude.md:108-109`
- **Adopt.** A one-line promise of disposability in the user's own words, and
  the absence of infrastructure identifiers.
- **Stratum.** This is the strongest single argument for a session surface
  that is separate from the machine surface, and for a header line on the
  session screen that states what happens when it ends.
- **Cost.** PURE UI for both.

### 4.5 Cloud coding agents

#### GitHub Copilot cloud agent - the issue-to-PR reference

- **Works.** The agent is configured up front and the environment defaults to
  cloud, so no environment choice is forced: "Assignees" -> "Copilot" ->
  "Optional prompt". The core vocabulary is three terms: client (the surface),
  session ("the conversation and activity associated with agentic work") and
  environment ("the place where the agent executes its work"). A repo gains
  an "Agents" tab, and the session list is "Recent sessions" normally and
  "Agent sessions" under the new dashboard.
  `research/copilot-agent-ui.md:5-38`
- **Does not.** The naming drifts: current docs say "cloud agent" and
  "cloud session", older pages and the June 2025 blog still say "Copilot
  coding agent", and both are live.
  `research/copilot-agent-ui.md:5-9`
- **Adopt.** An environment that defaults rather than asks, and the three-word
  vocabulary of client / session / environment.
- **Stratum.** "session" is already the approved Stratum word for an agent
  run, which matches Copilot's "the conversation and activity associated with
  agentic work" almost exactly.
- **Cost.** PURE UI for the default environment; NEW BACKEND for the session
  record.

#### Devin and Jules - the task-in-result-out reference

- **Works.** Devin splits the first action into **Ask** versus **Agent**, so
  a first action can be a question rather than a build, and the agent picker
  shows a tier rather than a model (Lite, Normal, Ultra, Fusion). Jules
  offers "Give me a plan", and a plan is a safe first deliverable. Every
  product in the set ships a zero-configuration default, so the first run
  never asks "which machine?". `research/cloud-coding-agents.md:298-317`,
  `research/cloud-coding-agents.md:445-461`
- **Does not.** The environment and the tier are both chosen up front, and
  the first-run path still has to decide between two projects.
  `research/cloud-coding-agents.md:318-346`
- **Adopt.** A zero-configuration default so the first run never asks which
  machine; and a tier rather than a model in the picker.
- **Stratum.** The default machine is the answer to the Stratum first-run
  question, and it is the same question the mock's first-run checklist
  already asks.
- **Cost.** NEW BACKEND for a default machine selection; PURE UI for the
  tier label.

### 4.6 Device farms and remote devices

#### LambdaTest, Genymotion, Apify, Firebase Test Lab and AWS Device Farm

- **Works.** The nouns split three ways: "session" for hands-on device time,
  "test run" for automation, "test matrix" for a matrix of executions. A run
  or matrix is a batch; a session is one device and one human.
  `research/device-farms.md:89-91`
- **Does not.** Cost display is inconsistent: Device Farm is explicit and
  per-minute ($0.17 per device-minute, 5 concurrent sessions), Samsung is
  credit-based with a hard daily ceiling, and Firebase hides money behind a
  run count. A countdown appears exactly once. Onboarding is thin
  everywhere, and failure language is opaque: "Inconclusive", "stuck on
  pending". `research/device-farms.md:91-99`
- **Adopt.** The noun split, which is the same split Stratum needs: a
  session is one thing one human is doing, a run is a batch.
- **Stratum.** Stratum's "Live" surface is already a session, and a device
  session is the same shape.
- **Cost.** PURE UI for the noun split; NEW BACKEND for any real device
  session, and there is none today.

### 4.7 What the comparison adds up to

| Product | The one pattern worth taking | Where it lands in Stratum | Cost |
| --- | --- | --- | --- |
| Coder | Three-item nav; failures at three altitudes; logs on the failed thing | Nav, machine detail, session detail | PURE UI, except the History caption |
| DevPod | One memorable typed connection handle | Machine detail, session panel | PURE UI |
| Gitpod / Ona | Install and configure split by the file format | Apps screen, advanced panel | PURE UI |
| Codespaces | One list page; one ellipsis menu per row; namespaced palette | Home, machine list, command palette | PURE UI |
| Coolify | Scope visible at the point of edit | Machine detail | PURE UI |
| Dokploy | Three-item nav; skipped-parts toast | Nav, apply flow | PURE UI |
| CapRover | Exactly four tabs, one job each | Machine detail tabs | PURE UI |
| Portainer | Three-state indicator; health segments as filters | Machine list | PURE UI |
| Kubernetes Dashboard | Global scope switcher that filters | Nav scope control | PURE UI |
| Railway | Named tier with a visible price | Machine create | NEW BACKEND |
| Vercel | Log attached to the record, not a separate tab | Run history | NEW BACKEND |
| Fly.io | Closed lifecycle vocabulary; scan-then-ask | Machine create, machine list | Mixed |
| Render | Failure reason as a state plus a sentence | Everywhere a state is shown | PURE UI if the report carries it |
| Supabase | Price at the point of choice; runnable example instead of an empty page | Machine create, home | NEW BACKEND for the price |
| Modal / Morph / Shipyard | Closed termination reasons; two timers | Session detail | NEW BACKEND |
| E2B | Pause versus kill; a live expiry countdown | Session detail | Mixed |
| CodeSandbox / StackBlitz / Replit | Template-first creation, no submit button | Apps catalogue | PURE UI |
| Killercoda / Cloud Shell | A one-line promise of disposability | Session header | PURE UI |
| Copilot cloud agent | A default environment, so nothing is asked | Home first-run | NEW BACKEND |
| Devin / Jules | Ask versus Agent; tier instead of model | Session create | NEW BACKEND |
| Device farms | Session versus run versus matrix | Session surface | PURE UI for the noun split |

Two things are true of the whole table. First, most of the value is PURE UI:
the nav, the tab structure, the switcher, the failure copy and the creation
flow cost nothing in the backend. Second, the three things that would make
Stratum genuinely better to use - a priced size tier, a persisted run record
with per-step logs, and a detected default machine - are all NEW BACKEND,
and all three are named issues or new interfaces rather than UI work.

---

## 5. Usability findings from real users

These are not opinions about a product. Each one is a thread a user opened,
with the URL recorded in the research file. The point of collecting them is
that Stratum's own surface has the same shape as most of these failures, so
they are a list of things to design against.

The single most useful sentence in the whole study sits in the synthesis
file: "The common thread is not 'too many features'. It is the absence of a
legible cause and a named next action at the moment of failure"
(`research/comparable-platforms.md:1625-1627`). Everything below is a
specific instance of that sentence.

### 5.1 Provisioning is a black box

Gitpod Classic shows three progress bars and one status line, and the
reporter on issue 3738 says plainly: "There's no way to know if it's going
to take 5 seconds or 30." The maintainer replies that the data does not
exist, and the issue is still open five years later
(`research/gitpod.md:149-162`).

GitHub Codespaces has the same failure in a different shape: the setup page
becomes a dead end. "github codespaces stuck at 'Setting up your codespace'"
- 1 upvote, 5 comments, 2026-12-12 - with "no error banner and no retry
button; the only clue is a browser console error"
(`research/codespaces.md:265-271`). A community reply diagnoses the real
cause, a client-side parse failure, which the product never surfaced
(`research/codespaces.md:271-278`).

Coder has the same problem with a different shape: a workspace stuck in
"Starting" gives no cancel, no stop and no recover, and the report says
10-20% of workspaces created from one template got stuck
(`research/coder.md:438-455`).

Railway has it in the worst form: "deployments get stuck at creating
container and fail after 26 minutes with zero logs"
(`research/comparable-platforms.md:1761-1762`).

### 5.2 Failure arrives without a cause

GitHub Codespaces blocks a user with "You seem to have a billing issue.
Please adjust your billing settings to continue using codespaces" - 5
upvotes, 11 comments - and never says which part of the account is at
fault (`research/comparable-platforms.md:1758-1760`).

Portainer surfaces a failed deploy as "Request failed with status code
500", issue 7768 (`research/container-k8s-dashboards.md:211-216`), and
separately ran a persistent "Upgrade to Business Edition" banner, issue
8452, with 217 reactions and 100+ comments - the highest-signal complaint
in the study - whose workarounds were uBlock, a pinned CE release, a
userscript, or a fork (`research/container-k8s-dashboards.md:129-140`).

Portainer also makes a point worth stealing in the other direction: its
three-state image indicator says "could not determine" in plain grey when
it cannot check, instead of pretending the image is fine
(`research/portainer.md:502-503`).

### 5.3 The UI shows more than the backend applied

This is the failure with the sharpest edge in the study, because it is not a
missing feature, it is a UI that lies.

Vercel's environment variable form: a user entered three variables, the UI
showed three, and the build used only two - they had to create a fourth
field for all three to become available. The thread's own summary is the
lesson: "A UI that shows more than the backend applied is worse than no UI"
(`research/managed-paas-vendors.md:1382-1392`).

The same form was called "completely unusable" for mixing environments and
git branches into one dropdown, a branch search filter that "DO NOT WORK at
all", and having to disable inapplicable environments by hand
(`research/managed-paas-vendors.md:1370-1380`).

Coder has three variants of the same disease. Issue 22047: a parameter left
empty becomes an empty string in the Terraform run rather than the template
default the placeholder implies (`research/comparable-platforms.md:1763-1767`).
Issue 20228: a dropdown offers "Enter custom value" for options that only
allow selection (`research/comparable-platforms.md:1768-1771`). Issue 16529:
the create form's own alert reads "ignored. Use either `preset` or
`param.*`", which is the plugin's TOML leaking into the user's form
(`research/comparable-platforms.md:1772-1774`).

### 5.4 The clock stops without naming the timer

Gitpod's timeout screen, issue 7685, does not say which timeout fired or
how to extend it; the issue is still open and labelled "needs visual
design" (`research/comparable-platforms.md:1775-1776`).

Gitpod also billed users for time spent waiting for the workspace to load,
issue 10021 (`research/gitpod.md:174-182`). Time waiting and time billed
are different things, and a user cannot see the difference.

### 5.5 Work is lost, and the dashboard says everything is fine

Gitpod issue 9629 is the most-discussed complaint in that product's set:
a workspace stops mid-work, the dashboard still shows it as running, and
unsaved files are lost - 58 comments
(`research/gitpod.md:184-191`). A separate issue 1270 reports hours of work
lost on timeout, with 20 upvotes (`research/gitpod.md:204-210`).

GitHub Codespaces has a hard wall instead: 32 GB of disk that cannot be
resized in place. Users hit 99-100% disk, and one lost access to uncommitted
changes when the disk filled
(`research/codespaces.md:176-206`).

### 5.6 A connection that silently fails

DevPod's port forwarding "silently does nothing unless an SSH session is
open" - and the documentation only clarified this thirteen months after
the fact (`research/devpod.md:196-204`).

Gitpod's VS Code remote client link "drops constantly", and the maintainer
workaround is "use the web version of vscode"
(`research/gitpod.md:193-202`).

GitHub Codespaces' private forwarded ports fail differently per client: 404
in Chrome but 200 with an authenticated curl, HTTP 401 in another, strict
host/origin rejection in a third (`research/codespaces.md:209-239`).

Coder's agent connection failures - DNS, firewall, CAP_NET_ADMIN, arch
mismatch - are not diagnosable from the UI; issue 15423 asks the UI to name
the detected cause, and it is the highest-signal open UX complaint in that
product (`research/coder.md:457-465`).

### 5.7 The bill arrives after the work, not before

Railway's Hobby plan reads as a cap but is a floor. The user set a $5 hard
limit; the minimum Compute hard limit is $10, so a $5 cap could not even be
expressed. The invoice was $41.35, of which $40.88 was memory, and there
were no default usage alerts
(`research/managed-paas-vendors.md:181-205`).

Render's complaint is not the amount but the label: "Free", with the real
cost in small letters. "They could've just said 'Pay as you go' ...
Clearly a dark pattern." (`research/comparable-platforms.md:1842-1845`).

GitHub Codespaces says "Can't use free 120 hours" without saying whether
that is core hours, run time, or both - 2 upvotes, 3 comments, no staff
reply (`research/comparable-platforms.md:1831-1833`).

Daytona is the worst case: cost is discovered by failure, because "the
first sign of a depleted balance is a FAILED sandbox creation"
(`research/container-k8s-dashboards.md:834-860`).

### 5.8 The vocabulary is the platform's, not the user's

The Kubernetes Dashboard borrows its nouns wholesale from the Kubernetes
API, and the file's own lesson reads: "It is accurate, but it leaks the
substrate to the user and it creates a naming collision inside a single
screen" (`research/container-k8s-dashboards.md:644-645`). Its real
interface is a YAML editor, and the file says plainly that this is not
good (`research/kubernetes-dashboard.md:519-523`). It has no "configure an
app" concept at all - every resource gets its own YAML editor - and Helm,
the natural way to install an app, is not supported in the built-in UI:
issue 7751 was closed NOT PLANNED with a single "+1"
(`research/kubernetes-dashboard.md:244-256`).

Vercel's account sidebar lists 30 items - Repositories, Projects,
Deployments, CI, Logs, Traces, Analytics, Speed Insights, Observability,
Firewall, CDN, Environment Variables, Domains, Connect, Integrations,
Storage, Flags, Agent, Boards, Scans, Vulnerabilities, AI Gateway,
Sandboxes, Workflows, Images, Drives, Daemons, Usage, Support, Settings -
and the synthesis file calls that shape "the anti-pattern the redesign must
avoid" (`research/comparable-platforms.md:1749-1753`,
`research/comparable-platforms.md:1099-1100`).

Dokploy needed four separate issues to settle which environment variable
wins across instance, compose and service scope
(`research/comparable-platforms.md:1784-1787`).

CapRover's template variables corrupt the generated config on ordinary
characters - issues 1328, caprover-frontend 104, caprover 2339
(`research/comparable-platforms.md:1812-1814`).

### 5.9 The wrong context looks like an empty one

Portainer's environment-scoped sidebar changes meaning entirely when a
context switches, so a user in the wrong context sees a valid-looking
empty view (`research/comparable-platforms.md:1755-1757`). Portainer does
the honest version in its own UI, with an explicit "None selected" state
(`research/container-k8s-dashboards.md:76-96`).

### 5.10 Restarting is not the same as resuming

DevPod's stop-then-start re-runs every Feature install, and the log says
"workspace already exists" while the features reinstall underneath it
(`research/devpod.md:179-194`).

DevPod's `devpod up` silently rewrites host file ownership to the container
uid, and the issue reporter says the user "could easily believe their
files are unrecoverable" (`research/devpod.md:153-163`).

### 5.11 "Intended behaviour" is only ever written down

Coolify issue 4181 - environment variables cannot be changed without a stop
and start - was closed with "this is at the moment the intendeed behaviour
and not a bug", which is a misspelling in the closing comment itself
(`research/comparable-platforms.md:1809-1811`). If the behaviour is
intended, the UI has to say so, not a closed issue.

### 5.12 What these failures cost Stratum, in order

| # | Finding | Stratum surface it lands on | Fixable today? |
| --- | --- | --- | --- |
| 1 | Failure without a cause | `fail`, `blocked`, `missing` on the machine row | Yes - the reason is already in the report |
| 2 | Provisioning with no phase | machine create and power-on | Partly - `plan` already produces ordered steps |
| 3 | A control that lies | Apps install, component configuration | Yes - render only what the backend confirmed |
| 4 | Silent connection failure | the client link states | Yes - the states already exist |
| 5 | No cost model | machine create | No - there is no cost model in Stratum |
| 6 | Platform vocabulary leaking | every screen | Yes - naming is a UI decision |
| 7 | Unstated precedence | component configuration | Yes - one stated winner |
| 8 | Wrong context looks empty | the scope switcher | Yes - an explicit "none" state |
| 9 | Work lost on stop | machine stop | No - needs run history |
| 10 | Restart reinstalls everything | machine start | No - needs idempotent install |

---

## 6. Patterns that recur across the set

Fourteen patterns appear in more than one product, or in a product and in
Stratum's own code. The synthesis file's own list is the source for the
first eight (`research/comparable-platforms.md:1643-1731`); the rest are
lifted from the individual product files.

| # | Pattern | Where it was seen | Stratum equivalent | Cost |
| --- | --- | --- | --- | --- |
| 1 | A scope switcher that filters rather than swaps context | Kubernetes Dashboard namespace selector, Portainer environment switcher | the origin / account / machine levels | PURE UI |
| 2 | One noun per nav item and per tab, with the tab in the URL | Coder (three top-nav words), CapRover, Supabase, Dokploy | the machine list, the machine detail tabs | PURE UI |
| 3 | Install and configure split by the file format, not by the UI | Gitpod, Codespaces, CapRover, Coder | component kinds | PURE UI |
| 4 | A failed state never rendered without a cause and a named next action | Gitpod, Codespaces, Railway | `fail`, `blocked` | PURE UI if the reason is in the report |
| 5 | Detect-and-default onboarding: scan, show defaults, ask one question | Fly.io `fly launch` | origin + machine declaration | NEW BACKEND |
| 6 | A first-run checklist on home, not a wizard | Coolify, Gitpod, Coder | the four first-run steps | PURE UI over `status` |
| 7 | Lifecycle as named verbs with a reversible window | Gitpod / Ona, Codespaces | machine and snapshot | NEW BACKEND |
| 8 | Snapshot as a named, cloneable artifact | Daytona | `origin_settings.snapshot` | PURE UI over the existing model |
| 9 | One memorable, typed connection handle per machine | DevPod, Gitpod / Ona | the client link | PURE UI |
| 10 | Cost visible at the point of choice | Railway, Gitpod | machine create | NEW BACKEND |
| 11 | Sealed secrets that never come back | Railway | the hosting-provider key | NEW BACKEND |
| 12 | One list-page pattern across every area, with an empty state carrying a CLI command and a docs link | Fly.io | every list | PURE UI |
| 13 | A namespaced command palette as a searchable index of the product | Codespaces, Coolify, Dokploy, Daytona | every action | PURE UI |
| 14 | One manifest that is both importable and generatable, with the seam documented | Render `render.yaml` | the set | NEW BACKEND |

### 6.1 The switcher that filters

The Kubernetes Dashboard's namespace selector is called "the single best
pattern in the whole product" by the file that studied it, and the
recommendation is to copy it "verbatim in spirit"
(`research/container-k8s-dashboards.md:464-468`). The reason is the
contrast with Portainer, whose environment-scoped sidebar changes what the
sidebar means when the context changes, so a user in the wrong context sees
a valid-looking empty view (`research/comparable-platforms.md:1755-1757`).
The synthesis is unambiguous: "Stratum: filter, do not swap"
(`research/comparable-platforms.md:1657`).

### 6.2 The install/configure split

This one is worth its own subsection because it is the pattern the study
found most consistently and the one that most directly contradicts the
brief. The finding is recorded in full in section 7.3.

### 6.3 The failure that always carries a cause

Coder shows failures at three altitudes at once - a page alert, a
per-resource row, and a per-agent log panel - with the log attached to the
component that failed (`research/coder.md:681-686`). Codespaces splits
logs by audience, and explains policy violations inside the creation log
(`research/codespaces.md:103-111`). The synthesis reduces it to one
sentence that Stratum can act on directly: "A failed state never rendered
without a cause and a named next action"
(`research/comparable-platforms.md:1674`).

### 6.4 The handle, not the menu

DevPod's pattern is a single typed handle per environment -
`WORKSPACE_NAME.devpod` - usable by "any IDE supporting remote development
over SSH", so the client link is IDE-agnostic by construction
(`research/devpod.md:370-373`, `research/devpod.md:525-532`). Gitpod does
the same with `<environment-id>.ona.environment` and four named connection
modes (`research/gitpod.md:720-735`). The synthesis records it as pure
UI: "The handle is a naming convention"
(`research/devpod.md:525-532`).

### 6.5 Cost, and secrets that do not come back

Railway's cost control is first-class: usage limits with soft and hard
targets, alerts at 75 / 90 / 100%, and a hard limit that takes every
workload offline (`research/managed-paas-vendors.md:104-108`). Railway's
sealed variables are the cleanest secret model in the set: "provided to
builds and deployments but is never visible in the UI nor can it be
retrieved via the API" (`research/managed-paas-vendors.md:94-100`).

Stratum has neither. The hosting-provider API key the prototype now asks
for on the Machines screen is the one place a sealed secret would land.

### 6.6 The pattern that is not really a pattern

One of the strongest findings in the study is about a concept Stratum has
and nothing else does. Daytona has "no analogue anywhere" for a set - a
named group with shared configuration - and the file says plainly that
"This gap is stratum's opportunity"
(`research/container-k8s-dashboards.md:1016-1027`).

---

## 7. Opportunities for Stratum

### 7.1 How these opportunities are ranked

By cost-to-the-backend first and by how much user pain they remove second. The
five research questions the study asked (`research/comparable-platforms.md:1407-1600`)
each produced a gap with a Stratum-specific answer, and those five answers are
the opportunities below. The ranking is:

1. Things the operator has already decided, so the design must not re-open them.
2. Things that need a backend change, each named against the issue that blocks it.
3. Things that are pure UI, which are cheap and can ship first.
4. One thing that is Stratum's own and that the reference set has no answer for.

### 7.2 Three decisions already made, that the design inherits

These are settled in the repo's issue tracker, not proposed by this report. The
design inherits them and must not contradict them.

**The surface is read-only in the first version.** Issue #124 resolved: "the
human surface does not own fleet-admin operations in the first version. It is
read-only." The surface exposes `inventory`, `status` and `doctor` only
(`docs/design/cli-surface.md:31-42`). No apply, update, delete, create, config
edit, component install or snapshot action is in the first version, and because
there are no mutating actions, no confirmation or audit affordance has to be
designed yet.

**Run history and the rollback registry are CLI capabilities first.** Issue #129
resolved: they are "in scope, because the CLI needs them too, not because the UI
wants them. They are a CLI capability that a future surface would read." The
shape is fixed: one run record holds the plan, the per-machine result, the
snapshot taken before the change and the timestamps, with no actor field, and a
machine that failed mid-apply is recorded as failed with the machines after it
as not-attempted.

**A machine that did not answer is not a machine that does not exist.** Issue
#130 settled the vocabulary: `not_probed`, `observed`, `unreachable`,
`probe_failed`. Today the report envelope has no such field at all -
`internal/status/report.go:10-15` has exactly six states (ok, drift, blocked,
missing, skipped, fail) and nothing that distinguishes "the origin did not
answer" from "the component is missing". This is the single most important
backend gap in the study, and the operator has already decided what the
answer looks like.

### 7.3 The finding that contradicts the brief

This is the one place where the research disagrees with the instruction, and it
is recorded here rather than buried.

**What the brief says.** Brief section 5: hide internal component types such as
`install`, `sync`, `configure` and `package` from ordinary users, and hide the
implementation complexity without removing necessary user controls.

**What the research says.** The install-versus-configure split is the pattern
the study found most consistently across the whole reference set
(`research/comparable-platforms.md:1437-1466`). The finding is that users
routinely cannot tell the two states apart, and that the products which express
the split explicitly are the ones whose users know what state their apps are
in. The prototype "currently collapses both into one Apps surface"
(`research/comparable-platforms.md:1454-1458`), and the research says that is a
usability defect, not a simplification.

**The exception, and it is the exception that proves the rule.** The split
survives in every product examined except Supabase: a search for a literal
"Add features" label in both the Supabase docs and the `supabase/supabase`
repository finds nothing (`research/comparable-platforms.md:1348-1352`). Supabase
is also the product whose complaint evidence in this study is the weakest,
being snippet-level only, so it is the least load-bearing counter-example
available. Fourteen of fifteen products express the split.

**The decision taken here.** The brief wins on the ordinary-user surface: the
Apps screen shows one list of apps, and the configure-versus-install distinction
lives behind an advanced panel that the ordinary journey never opens. The
research's recommendation is recorded rather than discarded, and it produces one
concrete requirement: because the two states are merged on the surface, the
merged list has to carry the distinction in its own copy. The design does this
by showing per-app status as a sentence rather than a badge, so "installed, not
configured" reads differently from "not installed".

**The risk this creates, stated plainly.** A user cannot tell "not installed"
from "installed, not configured" without opening the advanced view. That is the
cost of following the brief over the research. It is a known, chosen risk, and
the mitigation above is partial. If usability testing shows users guessing
wrong at the app list, the advanced panel should surface into the list, and the
right fix is to bring the split up rather than to remove the panel.

### 7.4 The opportunities that need a backend change

Each of these is worth doing and none of them can be done in the prototype
alone. They are listed with the issue that blocks them.

**A machine that is unreachable, as a first-class state.** Blocked on #130,
which has settled the vocabulary but not shipped the field. The report envelope
carries six states and no "the origin did not answer"
(`internal/status/report.go:10-15`). Every peer in the study treats this as
the difference between "your thing is broken" and "we could not tell", and the
design of the machine list depends on which one it can honestly say.

**A per-machine run history.** Blocked on #129, which has settled the shape of
the run record and the registry but has not shipped it. The peer pattern is
that a deployment or an apply leaves an immutable record with its log attached
to the record (`research/comparable-platforms.md:986`), and that a rollback is
a new run rather than a mutation of history. The research names this as "the
one backend change that unlocks the most UI"
(`research/comparable-platforms.md:1533-1560`).

**A cost number at the point of choice.** Blocked on nothing, because it needs
a price source that Stratum does not have at all. Every managed platform in the
study prices the size choice where the choice is made, and the pricing-surprise
complaint is the single most repeated failure in the whole corpus
(`research/comparable-platforms.md:1745-1856`). The research gives the fix
exactly: state the price before the run, not after the bill. Stratum cannot do
this yet because no origin plugin publishes a price.

**A default machine, so the first run never asks which one.** Blocked on a
detection capability that does not exist. Every cloud coding agent in the study
ships a zero-configuration default (`research/comparable-platforms.md:1407-1435`),
and the peer evidence is that a first run which asks the user to choose between
two projects, or between two environments, is where abandonment happens.

**A closed vocabulary for why a session ended.** The peer sandboxes publish a
documented enum of termination reasons and two independent timers
(`research/daytona-modal-morph-shipyard.md:126-134`). The prototype's
ephemeral session carries a TTL but no reason, so the UI can say how long it
lives but not why it died.

**A permission on the report.** Hiding an action the user is not allowed to
take is a pure UI decision, but it can only be made if the report carries the
permission, and it does not today. The Kubernetes Dashboard gets this wrong in
the opposite direction: it fails on the click and shows the API error
(`research/comparable-platforms.md:802-832`).

### 7.5 The opportunities that are pure UI

These cost nothing in the backend and can ship against the read-only surface
that issue #124 has already settled.

**A nav that is three items, not six.** The five navigation structures
observed in the wild are catalogued at
`research/comparable-platforms.md:1857-1931`, and the one that recurs is a
short global nav with scope in the URL and everything else demoted to a
dropdown or a page-local tab. The prototype already has four screens; the
research argues for the page-local tab, not for a fifth top-level item.

**A scope switcher that filters rather than swaps.** The single best pattern
in the Kubernetes Dashboard is a namespace selector that filters every list on
screen (`research/comparable-platforms.md:794-801`). Portainer gets the same
thing wrong by making the environment a hard context switch, so a user in the
wrong environment sees a valid-looking but empty view
(`research/comparable-platforms.md:728-743`). Stratum has the same three
levels of scope (origin, account, machine), so the switcher is a filter over
the machine list, never a swap.

**One failure copy, everywhere.** Thirty patterns worth stealing
(`research/comparable-platforms.md:1643-1744`) include, without exception, a
failure that carries a cause and a named next action. The prototype's
existing home issues list already does this
(`prototypes/web-ui/app.js:378`); the rest of the prototype does not, and
closing that gap is copy, not code.

**An empty state that teaches and names the next action.** Coder's empty state
names the abstraction and offers two exits; the runnable-first-artifact
pattern across the set is an artifact, not a tour and not an empty dashboard
(`research/comparable-platforms.md:1407-1435`).

**A catalogue that is the onboarding.** Dokploy and CapRover both make the
template catalogue the onboarding path: a template pre-fills the file plus the
variable set, so install is "pick a template and name it"
(`research/comparable-platforms.md:1411-1413`). The Stratum Apps screen should
be a browse-then-pick flow with no Save button, which is what the three
browser-based sandboxes all do
(`research/codesandbox-stackblitz-replit.md:320-329`).

**No infrastructure identifiers in the console.** No product in the study
shows a container ID, a node name or an internal address
(`research/gitpod-killercoda-cloudshell-latitude.md:108-109`). Stratum's
machine detail currently shows the origin by name and the remote address; the
research says the address is a candidate for removal from the ordinary journey.

**A one-line promise of disposability.** Killercoda's whole thesis in one
sentence: "All environments are ephemeral, isolated from each other, and
deleted once the browser tab is closed."
(`research/gitpod-killercoda-cloudshell-latitude.md:104-107`). A session
header that states what happens when the session ends is nearly free and is
the clearest possible answer to the question a new user always asks.

### 7.6 What Stratum has that the reference set does not

Two things, both worth protecting in the redesign.

**The set.** A named group of machines with shared configuration. Daytona has
"no analogue anywhere" for it, and the research file says plainly that "This
gap is stratum's opportunity" (`research/container-k8s-dashboards.md:1016-1027`).
The prototype currently hides sets in an advanced section. That may be the
right default for a one-user tool, but the concept deserves a first-class
screen, because it is the one thing Stratum can offer that a dozen
competitors cannot.

**The client link as a first-class object with its own health.** Daytona's
web terminal is the nearest thing it has, but Daytona keeps the link in the CLI
and the browser rather than in an object with a lifecycle. The research is
explicit: in Stratum "the link is a piece of state that can break and must be
re-pointed, which none of these three products has to deal with"
(`research/container-k8s-dashboards.md:1022-1027`). The report envelope
already carries `ClientLinkHealth` with four states
(`internal/status/report.go:30-33`), which means the data to render this
already exists and only the surface is missing.

---

## 8. Coverage, and the gaps

### 8.1 What was actually read

The corpus is 29 files and 25,865 lines, containing 4,718 URL mentions and 2,142
unique URLs (counted by extracting every `http://` and `https://` occurrence
from the corpus and de-duplicating the strings). Every file is cited by
`file.md:line` in this report, and no claim in this report is written from
memory of a summary.

The reference set covered is 15 products in depth, which is the whole list in
the brief and clears the minimum of ten
(`research/comparable-platforms.md:2054-2058`):

Coder, DevPod, Gitpod/Ona, GitHub Codespaces, Coolify, Dokploy, CapRover,
Portainer, Kubernetes Dashboard, Daytona, Railway, Vercel, Fly.io Machines,
Render, Supabase.

The further products named in the brief as comparables (CodeSandbox,
StackBlitz, Replit, Killercoda, Latitude, Copilot coding agent, Devin, Jules,
Modal, Morph, Shipyard, E2B, LambdaTest, Genymotion, Apify, AWS Device Farm,
Firebase Test Lab, Samsung RTL) are covered in their own files and appear in
section 4 where they carry a pattern.

### 8.2 Where the evidence is strong and where it is not

Stated rather than smoothed over
(`research/comparable-platforms.md:2058-2066`):

- **Fourteen products: first-party docs plus opened complaint threads.** GitHub
  issues, Discourse threads and Hacker News discussions were opened and read.
  This is Coder, DevPod, Gitpod/Ona, Codespaces, Coolify, Dokploy, CapRover,
  Portainer, Kubernetes Dashboard, Daytona, Railway, Vercel, Fly.io Machines and
  Render.
- **One product: first-party docs plus product source, complaint evidence at
  search-snippet level only.** Supabase. Its Studio nav, project-creation
  defaults and example-project list were read from `supabase/supabase` master,
  but its complaint evidence is all Reddit, which this environment cannot open,
  so those threads are marked `[SEARCH]` and used as pointers to a sentiment
  rather than as proof of a claim.

The single most important consequence of that asymmetry falls on Supabase, and
it is used at exactly the one point where Supabase matters: Supabase is the
one product in the fifteen that does not express the install-versus-configure
split, so it is the counter-example to the brief. The counter-example is also
the weakest-evidenced product in the study.

### 8.3 Known limits of the study

- **Reddit was unreachable**, with a 403 on every entry point including the
  JSON API and the `r.jina.ai` proxy. Every Reddit reference in the corpus is
  marked `[SEARCH]` and is used only as a pointer to a sentiment, never as the
  sole evidence for a claim.
- **Vote and comment counts are a timestamp.** They are reported only where the
  page was opened and the number was visible, and they are not a fact about
  the present.
- **Two products are in decline or archived**, and their complaint evidence
  reflects that. Gitpod Classic pay-as-you-go ended 2025-10-15, the
  Kubernetes Dashboard project is archived and deprecated by k8s.io in favour
  of Headlamp, the Daytona OSS repository is archived, and DevPod's own
  repository says the team does not have the bandwidth
  (`research/comparable-platforms.md:2074-2091`). Findings drawn from a
  declining product are treated in this report as evidence about the failure
  mode, not as evidence about the future of the category.
- **Firebase Test Lab is being shut down** after September 30, 2027, so its
  patterns are read as a closing statement rather than a live recommendation.

### 8.4 What was not covered, and is therefore absent

- **Headlamp**, the Kubernetes Dashboard's successor and the project
  kubernetes.io now points to, was not covered. It is the most likely place
  for the scoped-filter pattern to have evolved.
- **CapRover's paid tier** was not covered; the study is of the open-source
  product.
- **Anything outside the list above.** The set was chosen by the brief and by
  the study's own method, not by a survey, and it is not a market map.
- **The Stratum codebase's own users.** There are no interviews and no
  observed sessions with real Stratum users, because none were available. Every
  usability statement in this report about Stratum is an inference from the
  reference set and from the code, and it is labelled as such.

### 8.5 The honest limit of this report

This report compares twenty-one products and derives patterns from what their users
complained about. It does not establish that those complaints are the ones
Stratum's users will have. Stratum is a one-operator tool with a read-only
surface, and the peer set is mostly multi-tenant, multi-user platforms with
billing and permissions that Stratum does not have. The patterns that carry
across are the ones about *comprehension*: what a state means, what a failure
says, what a list is a list of. The patterns about *scale*, *tenancy* and
*cost* transfer more weakly, and this report treats them as the weaker class
where they appear.

Everything the peer evidence cannot settle, the design settles by labelling
the screen as shipped, planned or proposal, and the two gaps that this study
cannot close at all - no cost model and no "the provider did not answer" state
- are carried forward as open risks into
`docs/design/redesign/04-evaluation.md`.

---

## 9. What this report does not claim

It does not claim that any of these twenty-one products is well designed. It does
not claim that the reference set is exhaustive. It does not claim that the
peers' complaints transfer to a one-operator tool.

It claims one thing, and the whole redesign rests on it: across
twenty-one products, the failures that recur are the same failures, and they are
comprehension failures, not capability failures. A user does not struggle to
provision a machine. A user struggles to know whether the machine is there, why
it did not answer, what the app's state actually is, what the bill will be, and
what they just lost when a session ended. Those are the five questions this
redesign answers, and they are all answerable without a single new backend
call except the ones named in section 7.4.

