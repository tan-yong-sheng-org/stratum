# Sandbox Onboarding: Cross-Cutting UX Evidence

Scope: 14 ephemeral-sandbox products. All quotes below were fetched from primary sources
(official docs, product source, GitHub issues, GitHub community discussions, HN threads).
Anything I could not fetch is marked "not found" rather than paraphrased.

Note on Reddit: reddit.com was unreachable from this environment (HTTP 403, "You've been
blocked by network security") on every attempt, including via a text proxy. Reddit threads
are therefore absent, and GitHub's own community forum is used in their place.

---

## 1. HOW FIRST-TIME USERS ARE MADE PRODUCTIVE

Mechanism per product (exact copy where quotable):

- **E2B** - 4-step "Running your first Sandbox": "1. Create E2B account" ("Every new E2B
  account gets $100 in credits."), "2. Set your environment variables" (paste `E2B_API_KEY`
  into `.env`), "3. Install E2B SDK", "4. Write code for starting sandbox" with a literal
  hello-world line: `sbx.runCode('print("Hello from E2B Sandbox!")')`. A second guide
  scaffolds a project with `e2b template init` ("Follow the prompts to create a new
  template").
- **Daytona** - dashboard-first: "Click Create Sandbox" -> "Select a Snapshot" -> "Click
  Create"; or "Enter an Image (e.g. ubuntu:22.04) as the source for the sandbox". SDK
  first-run is `sandbox = daytona.v2.create()` then `sandbox.run_code('print("Hello World")')`.
- **CodeSandbox** - a creation modal at `https://codesandbox.io/d/` whose default tab is
  the "Featured templates" collection; "Templates are automatically forked when you select
  them." Modal has a "Create a Devbox" button, a "Workspace Templates" section, and
  "Make Devbox a Template" / "Convert to Devbox" publish actions.
- **Fly.io** - `fly launch` is the whole onboarding: it scans your code ("Scanning source
  code", "Detected a Django app") and shows a settings sheet of concrete defaults ("Region:
  Amsterdam, Netherlands", "App Machines: shared-cpu-1x, 1GB RAM") with one question, "Do
  you want to tweak these settings before proceeding?". It generates a Dockerfile plus
  `.dockerignore`.
- **Modal** - `modal setup` to authenticate, then the `hello_modal.py` example; the docs
  page is literally titled "Hello, world!".
- **Cloudflare** - one scaffolding command:
  `npm create cloudflare@latest -- my-sandbox --template=cloudflare/sandbox-sdk/examples/minimal#v0`,
  then `cf dev` locally and `cf deploy`.
- **Vercel Sandbox** - the docs ship a literal prompt for a coding agent:
  "Help me set up Vercel Sandbox in this project. First, load the installed Sandbox skill,
  or install it with `npx skills add vercel/sandbox`... 1. Install the @vercel/sandbox SDK.
  2. Run `vercel link` and `vercel env pull` to get credentials. 3. Create a script that
  spins up a sandbox... 4. Run it to verify the sandbox works." Expected output:
  "Hello from Vercel Sandbox!".
- **Gitpod** - repo-first, not template-first: "Open in Gitpod" button, or "prefixing your
  git URL with `https://gitpod.io/#`". Three explicit first actions: "Open/edit a file",
  "Explore default tools" (`npm -v`), "Check workspace specs" (`gp top`). "Workspaces are
  ephemeral and entirely isolated, with full super-user privileges."
- **StackBlitz / Bolt** - prompt-first with escape hatches: "Start from a blank prompt",
  "Start from a Bolt template", "Upload files", "Import a Figma frame", "Import a Google
  Stitch design", "Start from an existing project", "Start from a team template". "Bolt
  templates are working projects you can customize and publish." / "Using a template is
  free to start." / "Templates include more than a design." / "They also have real data and
  working features".
- **GitHub Codespaces** - gallery named "Explore quick start templates" with "blank
  template", "React", "Jupyter Notebook"; "With a blank template, you'll start with an
  empty directory"; buttons "Use this template" / "Open in a codespace".
- **Killercoda** - scenario-first, browser-only: "Use interactive scenarios for learning
  technologies" / "just simply in your browser, no local environment setup!".
- **Replit** - now an agent loop, not a template gallery: "Describe one useful outcome."
  / "Add observable success criteria." / "Set boundaries for what not to build yet." /
  "Test the result in Preview." / "Ask for one focused improvement." Output type is picked
  from a menu ("Start a new Website").
- **Docker Desktop** - no first-run wizard in the docs; the credential ask is a top-right
  "Sign in", and the real pain is the anonymous pull limit: "100 per IPv4 address or IPv6
  /64 subnet" anonymous vs "200" per 6 hours authenticated, and the limit message "You
  have reached your pull rate limit. You may increase the limit by authenticating and
  upgrading:".
- **Podman Desktop** - welcome-page strings live in source: `welcomeMessage: "Welcome to
  ${productName}"`, `getStartedMessage: "Get started with ${productName}"`, plus a "Start
  onboarding" button that replaces "Skip" when providers contribute onboarding elements.
  Docs principle: "Podman Desktop does not automatically set up container engine resources
  that you might not need."

Sources for Q1: docs.e2b.dev/quickstart and /template/quickstart; daytona.io/docs/en/getting-started;
codesandbox.stream/docs/learn/vm-sandboxes/your-first-sandbox and .../templates (codesandbox.io/docs
403'd on fetch, so the codesandbox.stream mirror was used); docs.fly.io/launch/create;
modal.com/docs/examples/hello_world; developers.cloudflare.com/sandbox/sdk/get-started;
vercel.com/docs/sandbox/quickstart; ona.com/docs/classic/user/introduction/gitpod-tutorial/1-start-your-workspace;
support.bolt.new/building/start-project; docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-from-a-template;
killercoda.com/learn and /faq; docs.replit.com/build/your-first-app; docs.docker.com/docker-hub/usage/pulls;
packages/main/src/plugin/welcome.ts and packages/renderer/src/lib/welcome/WelcomePage.svelte;
podman-desktop.io/docs/containers/onboarding.

Recurring patterns:
1. **A runnable hello-world, not a tour.** E2B, Daytona, Modal, Vercel and Fly all ship a
   first script that prints something and exits. The first success is a printed string.
2. **One scaffold command that creates a directory you own.** `e2b template init`,
   `npm create cloudflare@latest`, `modal setup`, `fly launch`. The user's first artifact is
   a project on disk, not a cloud object.
3. **A template gallery that is a fork, not a copy.** CodeSandbox ("Templates are
   automatically forked when you select them") and Bolt ("Bolt templates are working
   projects you can customize and publish") both let you take a template and keep it.
   GitHub's "blank template" is the explicit floor.
4. **A default settings sheet you can accept.** Fly's "Detected a Django app" +
   "Do you want to tweak these settings before proceeding?" is the pattern; it converts
   an opaque platform into a reviewable list.
5. **Free credit stated up front, before the first run.** E2B "$100 in credits"; a Daytona
   engineer on kortix-ai/suna#124: "Any user that verifies their email will receive $100 in
   credits without connecting a credit card"; Killercoda "register for free".
6. **One explicit "first action list" instead of an empty dashboard.** Gitpod's three
   numbered first steps; Replit's five-step prompt loop.

---

## 2. HOW INFRASTRUCTURE CONCEPTS ARE RENAMED

Exact word pairs, and what each product withholds:

| Product | Infra concept | User word | Not shown |
|---|---|---|---|
| E2B | VM | **Sandbox** (`Sandbox.create()`, "Running your first Sandbox") | VM UUID, host node, internal IP, CPU/arch |
| E2B | image | **template** (`e2b template init`, "Template quickstart") | registry digest |
| Daytona | VM | **Sandbox** ("Create a Sandbox", "Sandbox Class: LINUX_VM") | node, VM UUID, internal IP |
| Daytona | image | **Snapshot** ("Create Snapshot", "Select a Snapshot"); OCI image = **Image** ("Enter an Image (e.g. ubuntu:22.04)") | underlying digest |
| Fly | VM | **Machine** ("Fly Machines", "each Machine's lifecycle, resources, and region placement") | node name, internal IP (per docs/fly.io/machines) |
| Modal | container/VM | **Sandbox** ("Sandboxes are isolated environments for executing untrusted code on Modal") | machine/VM ID; shows only `object_id`/`sandboxId` |
| Modal | deployment unit | **App**; storage = **Volume**; runtime fn = **Function** | - |
| CodeSandbox | VM | **VM Sandbox** (new docs path) / **Devbox** (mirror docs and the "Create a Devbox" modal) | host node |
| CodeSandbox | image | **Template** / "Make Devbox a Template" | digest |
| GitHub | VM | **codespace** | host, machine UUID |
| GitHub | image | **dev container** ("default dev container image", "dev container configuration files"); source = **template repository** | digest |
| Cloudflare | container | **Container** ("Containers run an image you provide") | container ID, Durable Object ID |
| Cloudflare | request handler | **Worker** ("HTTP from the Internet reaches the instance only through your Worker"; "Dynamic Workers create a new Worker at runtime") | - |
| Cloudflare | SDK runtime | **Sandbox** | - |
| Gitpod | VM | **workspace** ("Workspaces are ephemeral and entirely isolated") | node, internal IP |
| Gitpod | repo | **project**; prebuilt image = **prebuild** | - |
| Docker | container | **container**; image = **image**; the Linux VM = **machine** | (container ID and ports ARE shown in the Containers view) |
| Podman | container | **container**; group = **pod**; the VM = **Podman Machine** / **Lima instance** | - |
| StackBlitz | browser runtime | **WebContainer**; user object = **project**; starters = **templates** | - |
| Vercel | microVM | **Sandbox** ("isolated Linux microVM") | machine ID |
| Killercoda | VM | **scenario** ("Interactive Environments"); the running thing = **environment** | host, region |
| Replit | workspace | **Repl**; built output = **App** / "artifact" | - |

Pattern: the *image* concept gets a friendlier word only where images are user-authored
(template, snapshot, dev container, prebuild). Where the image is opaque it stays
"image" (Daytona, Cloudflare). The *runtime* concept is almost always pluralisable and
human-scale: Sandbox, Machine, workspace, codespace, scenario, project.

Caveat on CodeSandbox naming: the rename from "Devbox" to "VM Sandbox" is observed in the
docs (the mirror still says "Create a Devbox" while the new path is
/docs/learn/vm-sandboxes/). No official rename announcement or changelog entry was found,
so treat "Devbox" and "VM Sandbox" as both in circulation rather than a dated rename.

---

## 3. HOW "THIS NEEDS A CREDENTIAL FROM YOU" IS EXPRESSED

- **E2B** - paste into `.env`: `E2B_API_KEY=e2b_***`. Failure copy (e2b-dev/E2B#629):
  "SandboxError: 401: Invalid API key, please visit https://e2b.dev/docs?reason=sdk-missing-api-key
  to get your API key." Card: pricing page says "No credit card required to start" but
  "Some accounts are asked to verify with a one-time $5 card payment to help prevent abuse."
- **Daytona** - `DAYTONA_API_KEY` env var or `.env`, header `Authorization: <key>`. The
  security instruction is explicit: "Keep the Daytona API key used to create sandboxes on
  your trusted host, not in sandbox configuration." (Also an open request for
  "File-Based Secret Mounts for Sandboxes", daytonaio/daytona#2874.)
- **Vercel** - `vercel link` + `vercel env pull` "to get credentials"; the docs describe
  this as step 2 of the setup prompt.
- **Modal** - `modal setup` to authenticate, "can also be done from the signup page".
- **Fly** - browser OAuth: "Log in to Fly.io and save the access token to your fly config",
  "waits up to 15 minutes for you to approve."; CI escape hatch: "set `FLY_API_TOKEN` there
  instead".
- **Cloudflare** - account-level only: "Sign up for a Cloudflare account". Plan gate:
  "Available on Workers Paid plan." Secret guidance is architectural, not UI:
  "Keep credentials in your Worker."
- **Gitpod** - GitHub OAuth / repo-linked ("Open in Gitpod"); the classic docs have no
  credential field in the create form.
- **GitHub Codespaces** - your GitHub account is the credential; the UI button is
  "Open in a codespace" / "Use this template"; billing attaches to the account, which is
  why the credential complaint surfaces as a billing complaint.
- **CodeSandbox** - GitHub OAuth for repo import; no credential field in the create modal.
- **StackBlitz / Bolt** - GitHub OAuth via "Import an existing repository".
- **Docker Desktop** - top-right "Sign in"; when an org enforces it: a "Sign in using your
  work email address" prompt appears. Default is opt-in, not opt-out.
- **Podman Desktop** - no credential for local containers. The credential-adjacent ask is
  telemetry: an open request for an explicit `PODMAN_DESKTOP_DISABLE_TELEMETRY` env var
  (podman-desktop#19262).
- **Killercoda** - "Users wanting to use your scenarios will just need to register for free
  on Killercoda." No key, no card.
- **Replit** - account only; the first-app doc contains no credential step.

Pattern: hosted SDK products express it as one env var + one console link; agent-first
products (Vercel, Modal, Fly) express it as a CLI command that opens a browser; desktop
products express it as an optional "Sign in" whose real cost is a rate limit, not a
blocker.

---

## 4. RECURRING ONBOARDING COMPLAINTS (sourced)

**Theme A - the environment dies while you work (auto-stop / timeout)**
1. Gitpod, "Workspace stopping while I'm working with it" (gitpod-io/gitpod#9629):
   "I'm working with VS Code Desktop on a workspace and at some point notice that my files
   aren't saving anymore. The gitpod.io tab sill shows the workspace as running, but when I
   refresh after a while the workspace is 'Stopping'."
2. Gitpod, "SSH gateway stops the workspace immidiately upon disconnect" (#12209): "the
   timeout period is never reset and so if the container has been alive for longer than 30
   minutes it immediately shuts down upon disconnect."
3. Gitpod, "Provide a call-to-action to upgrade plan when trying to extend workspace
   timeout" (#9173): "workspace timeout boost is only available in the _Unleashed_ plan" -
   the error surfaced to the user is a plan-upgrade nag, not the cause.
4. Daytona, "Auto-stop can ignore buffered sandbox activity" (daytonaio/daytona#5154):
   "SandboxActivityService.updateLastActivityAt() acknowledges activity after buffering the
   timestamp in Redis... If auto-stop runs before the flush, it can stop a sandbox whose
   activity refresh already succeeded." A 10-second race that deletes work.

**Theme B - data loss on pause / sleep**
5. E2B, "Paused sandbox is not persisting the file changes / addition after second time
   resumed and onward" (e2b-dev/E2B#884): "On the first resume, changes are retained as
   expected, but after subsequent resumes, file modifications and new files are lost."
6. CodeSandbox, "Lost all files in sandbox" (codesandbox-client#8222): "Lost files for
   sandboxes" / "I lost all files related to the project" (two Devbox links given).

**Theme C - pricing, credits and the surprise freeze**
7. GitHub community discussion #187484: user sees "7.21 hours listed under Billing Usage
   under settings" while the docs promise "120 hours"; reply: "A 2-core machine uses 2
   core hours per hour, so 7.2 hours on a 2-core machine = ~14.4 core hours." The
   dashboard should show two bars - "Compute: Measured in Core hours (will show out of
   120)." and "Storage: Measured in GB-months (will show out of 15)." - but does not.
8. GitHub community discussion #174869: "402 Usage of this codespace is currently
   disallowed" / "There is a billing issue that is preventing you from starting this
   codespace." Answer: "my bad. Its in my question that i have exhausted 60 hours of
   compute."
9. CodeSandbox pricing FAQ: "The VM will become frozen if the workspace does not have
   enough available credits to run a VM." A running editor silently freezing is worse than
   an error.
10. kortix-ai/suna#124 (Daytona): "The Daytona service incurs fees (a credit card must be
    linked to receive the $100 credit)." A user replies "I signed up for the service, ran
    one query and my $100 were gone"; the Daytona engineer replies "Any user that verifies
    their email will receive $100 in credits without connecting a credit card".

**Theme D - cold start**
11. HN 44784059: a founder claimed "Sub-3s cold starts vs 10-30s elsewhere"; commenter
    movebx101: "What do you mean? I have been using e2b and daytona for the past year and
    they never took that long to boot." - users are not feeling the 10-30s the pitch assumes.
12. HN 47412569, commenter crawshaw on the CoW-memory-fork approach: "our target are use
    cases that don't mind a ~1-second startup time" - a startup-time budget the product
    imposes on the user.

**Theme E - onboarding itself is slow and unexplained**
13. Gitpod, "New project UX is too slow (unusable) when fetching list of repositories"
    (#5075): "during the onboarding flow, fetching all repositories can take a while which
    can be misleading for some users".
14. Gitpod, "Local to Gitpod 'Onboarding Wizard'" (#9296): "Gitpod is intended to be 'ready
    to code', but when you first start using it, you have a lot of things to configure, things
    like: dot files, Dockerfile, `.gitpod.yml`, VS Code extensions, gitpod CLI".
15. HN 39616709 (Show HN: Daytona), commenter 20after4: "It wasn't obvious to me what
    exactly you meant by 'creation of the development environment'"; rogvodarge: "from
    reading the documentation I am not convinced this will fix any problem for me."

**Theme F - image pull and bootstrap failures**
16. E2B, "[Bug]: Intermittent access denied pulling public ubuntu:26.04 image during
    template builds" (#2059): "Successes and failures interleave across two templates" -
    with a table of alternating success/failure build IDs.
17. Podman Desktop, "Failed to pull the MySQL image" (#19066): "Error: unpacking failed:
    operation not supported... It just that the MySQL image failed to pull, with no
    specific error prompt in between".
18. CodeSandbox, "GitHub Devbox sandboxes fail after successful instance bootstrap (Initial
    connect to Pitcher, editor 502, preview 503)" (#8883): "`POST
    /api/beta/sandboxes/branches/6mqzwx/instance` returns `200`" - yet the editor 502s and
    the preview 503s. The API says OK, the product is broken.

**Theme G - telemetry without an off switch**
19. Podman Desktop #19212 "[EPIC] Disable telemetry based on environment" and #19262 "feat:
    define explicit env variable to disable telemetry (E.g. `PODMAN_DESKTOP_DISABLE_TELEMETRY`)"
    - both still open; there is no supported way to opt out.

Not found: Reddit threads (network-blocked, see note at top). Also not found: a sourced
complaint about "template confusion" for Fly or Modal specifically, and no sourced
complaint about region unavailability in this set - the closest is Fly's own "Region:
Amsterdam, Netherlands" default shown in `fly launch`.

---

## URLs FETCHED (with notes)

- https://docs.e2b.dev/quickstart - four-step first Sandbox
- https://docs.e2b.dev/template/quickstart - e2b template init scaffold
- https://e2b.dev/pricing.md - no card, $5 verification
- https://www.daytona.io/docs/en/getting-started - Sandbox/Snapshot/Create flow
- https://codesandbox.stream/docs/learn/vm-sandboxes/your-first-sandbox - Featured templates, auto-fork
- https://codesandbox.stream/docs/learn/vm-sandboxes/templates - Create a Devbox modal
- https://docs.fly.io/launch/create - detected framework, settings sheet
- https://docs.fly.io/machines - Machine naming, lifecycle copy
- https://docs.fly.io/flyctl/auth-login - browser OAuth, FLY_API_TOKEN
- https://modal.com/docs/guide/sandbox - Sandbox/App/Volume/Function naming
- https://developers.cloudflare.com/sandbox/sdk/get-started - create command, cf dev
- https://developers.cloudflare.com/sandbox/ - Container/Worker/Sandbox split
- https://vercel.com/docs/sandbox/quickstart - agent setup prompt, vercel link
- https://ona.com/docs/classic/user/introduction/gitpod-tutorial/1-start-your-workspace - Open in Gitpod
- https://support.bolt.new/building/start-project - Bolt start options, template copy
- https://developer.stackblitz.com/guides/user-guide/getting-started - New Project starters
- https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-from-a-template - quick start templates
- https://docs.github.com/en/codespaces/quickstart - Open in a codespace
- https://killercoda.com/learn - scenarios, browser only
- https://killercoda.com/faq - free registration, one hour
- https://docs.replit.com/build/your-first-app - five-step prompt loop
- https://docs.docker.com/docker-hub/usage/pulls - pull rate limits
- https://github.com/docker/docs - lookup only, no content fetched
- https://podman-desktop.io/docs/containers/onboarding - engine setup steps
- https://podman-desktop.io/docs/intro - onboarding labels
- https://news.ycombinator.com/item?id=39616709 - Daytona environment-creation confusion
- https://news.ycombinator.com/item?id=44784059 - sub-3s cold start pushback
- https://news.ycombinator.com/item?id=47412569 - ~1-second startup target
- https://hn.algolia.com/api/v1/search - HN comments, Replit free plan
- https://github.com/orgs/community/discussions/187484 - core-hours vs wall-clock
- https://github.com/orgs/community/discussions/174869 - 402 usage disallowed
- https://github.com/e2b-dev/E2B/issues/629 - 401 Invalid API key
- https://github.com/e2b-dev/E2B/issues/884 - pause loses files
- https://github.com/e2b-dev/E2B/issues/2059 - intermittent image pull denied
- https://github.com/daytonaio/daytona/issues/5154 - auto-stop race
- https://github.com/gitpod-io/gitpod/issues/9629 - workspace stops while working
- https://github.com/gitpod-io/gitpod/issues/12209 - SSH disconnect stops workspace
- https://github.com/gitpod-io/gitpod/issues/9173 - timeout boost plan gate
- https://github.com/gitpod-io/gitpod/issues/5075 - slow repo list onboarding
- https://github.com/gitpod-io/gitpod/issues/9296 - onboarding wizard scope
- https://github.com/codesandbox/codesandbox-client/issues/8222 - lost all files
- https://github.com/codesandbox/codesandbox-client/issues/8883 - bootstrap 200 then 502
- https://github.com/podman-desktop/podman-desktop/issues/19066 - failed MySQL pull
- https://github.com/podman-desktop/podman-desktop/issues/19262 - disable telemetry env var
- https://github.com/podman-desktop/podman-desktop/issues/13649 - PD onboarding flow
- https://github.com/kortix-ai/suna/issues/124 - Daytona credit card complaint
- https://raw.githubusercontent.com/docker/docs - lookup only, no content fetched
