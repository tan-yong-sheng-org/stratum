# Onboarding and access: comparative UX research for the Stratum web surface

Question: how do real products deliver four experiences - a remote terminal, a
remote browser, a remote device, and an ephemeral sandbox - and how do they get a
first-time user productive and ask for a credential?

Scope: GitHub Codespaces, Gitpod/Ona, DevPod, Coder, JetBrains Gateway, VS Code
Remote SSH, Warp, Tailscale, Teleport, Cloud Shell, Cloudflare, ngrok,
Browserbase, Browserless, Playwright Workspaces, Selenium Grid, Apify, Sauce Labs,
BrowserStack, ws-scrcpy, DeviceFarmer STF, Airtest, redroid, Genymotion,
LambdaTest, Firebase Test Lab, AWS Device Farm, Samsung Remote Test Lab,
E2B, Fly.io Machines, Fly.io Sprites, Vercel Sandbox, Cloudflare Sandbox,
Docker Sandboxes, Docker Desktop, Podman Desktop, Daytona, Modal, CodeSandbox,
StackBlitz, Replit, Killercoda, Morph, Shipyard, Latitude, Claude Code on the web,
OpenAI Codex Cloud, Cursor Cloud Agents, GitHub Copilot cloud agent, Devin,
Google Jules, Cline, Roo Code, Coder Agent Relay.

Per-product depth for each of the four slices lives beside this file:
`remote-terminal.md`, `remote-browser-device.md`, `ephemeral-sandbox.md`,
`cloud-coding-agents.md`. This file is the consolidated view plus the synthesis.

Evidence markers: `[DOC]` official docs or product pages, `[SRC]` the product's own
UI source code read directly, `[ISSUE]` a real issue or complaint thread,
`[GAP]` the product does not publish this.

ASCII only.

---

## PART 1 - Remote terminal and dev environment access

### GitHub Codespaces

- Nav: no console of its own; the entry is the repo **"Code"** button -> **"Codespaces"** tab -> **"New with options"**. The list page is headed **"Your codespaces"** with a template gallery called **"GitHub's templates"**. `[DOC]`
- Button: **"Create codespace"** on the create page, **"New codespace"** on the list. Per-row actions: **"Open in"**, **"Open in APPLICATION"**, **"Stop"**, **"Delete"**. `[DOC]`
- Create fields, exact: **"Branch"**, **"Dev container configuration"**, **"Region"**, **"Machine type"**. `[DOC]`
- Vocabulary: **codespace**. The tier is **"Machine type"**, not instance size. The port panel says **"Add port"**, **"Change Port Protocol"**, **"Port Visibility"**, **"Public"**, **"Private to Organization"**. `[DOC]`
- Cost: **"A message is displayed at the bottom of the dialog telling you who will pay for the codespace."** `[DOC]`
- Failure, exact: **"503 service unavailable"**, **"Oh no, it looks like you are offline"**, **"We are having trouble fetching your codespace information"**, **"We were unable to authenticate your connection"**, **"Tunnel service HTTPS certificate is invalid. This may be caused by the use of a self-signed certificate"**. `[DOC]`
- Onboarding: a scripted walk on the `github/haikus-for-codespaces` template - **"Use this template"** -> **"Open in a codespace"** -> run one command -> **"Your application running on port 3000 is available."** -> **"Open in Browser"** -> **"Commit"** -> **"Publish Branch"** -> **"Publish to GitHub private repository"**. Closing line: **"You've successfully created, personalized, and run your first application within a codespace."** `[DOC]`
- The sibling product github.dev states its own limits in the open: **"The editor doesn't clone the repository"**, **"Your work is saved in the browser's local storage until you commit it."**, **"no associated compute"**, **"won't be able to build and run your code or use an integrated terminal."** `[DOC]`

### Gitpod / Ona

- Note: `gitpod.io/docs` now returns **308 Permanent Redirect** to `ona.com/docs`; the docs are titled **"Gitpod Classic"**. The product family is Ona. `[DOC]`
- Nav: **"Workspaces"**, **"Archived Workspaces"**, **"Account Details"**, **"Log Out"**. Row actions: **"Start"**, **"Open"**, **"Stop"**. The list has a **"search field"**; each entry shows **"name, creation date, workspace context"** and **"execution state"**. `[DOC]`
- Button: **"New Workspace"**. Creation inputs: **"context URL"** and **"Editor"**, plus a class choice - **"you will be prompted for a class besides the context URL and Editor inputs."** `[DOC]`
- Classes, exact: **"Standard: up to 4 cores, up to 8GB RAM, 30GB storage, 10 credits per hour."** and **"Large: up to 8 cores, up to 16GB RAM, 50GB storage, 20 credits per hour."** `[DOC]`
- Editor list, exact: **"VS Code Browser"**, **"VS Code Desktop"**, **"Jupyter"**, **"IntelliJ"**, **"GoLand"**, ... **"Command Line (e.g. Vim) - Desktop"**, **"Command Line (e.g. vim) - Browser"**. `[DOC]`
- Vocabulary: **workspace**. The tier is a **class**. The word **"instance"** never appears in the create form.

### DevPod

- Nav: only two sidebar items, **"Providers"** and **"Workspaces"**. `[DOC]`
- Create fields, exact: **"Provider"**, **"Default IDE"**, **"Workspace Name"**, **"Prebuild Repository"**. Button: **"Check Connection and Continue"** - the connection is validated before anything is created. `[DOC]`
- Onboarding: **"quickstart examples"** stand in for a URL. `[DOC]`
- Complaint: a pre-existing **"Host *"** block in `~/.ssh/config` silently breaks SSH; the reporter said they "initially thought 'the product simply doesn't work'". `[ISSUE]`

### Coder (self-hosted)

- The most explicit onboarding in the set: a six-step path - **"Install a container runtime"**, **"Install and start Coder"**, **"Initial setup"**, **"Create your first template and workspace"**, **"Launch your workspace"**, **"Connect your IDE"** - plus a checklist and a **"Get started"** nav entry. `[DOC]`
- The template is the blueprint and the workspace is the artifact: **"Create a template (blueprint for dev environments)"** / **"Launch a workspace (your actual dev environment)"**. `[DOC]`
- Auth is a hard gate: **"Login with GitHub"** in an **"External authentication"** panel, status **"Authenticated"**, and **"a workspace on this template can't start until you authenticate, with no option to skip."** `[DOC]`
- Creation is parameterised: `coder create --template <name> --parameter name=value`, with `--stop-after` (**"Specify a duration after which the workspace should shut down (e.g. 8h)"**) and `--start-at`. `[DOC]`
- SSH target shape: `ssh <agent>.<workspace_name>.<owner>.coder`. `[DOC]`
- Dashboard affordances named in the docs: **"Install CLI"**, **"Connect via SSH"**, a **"listening ports window"**. `[DOC]`

### JetBrains Gateway

- Wizard: **"New Connection"** -> **"Check Connection and Continue"** -> **"Upload IDE and Connect"**. `[DOC]`
- Vocabulary: **connection** for the thing you add, and the IDE is the **client**.

### VS Code Remote - SSH

- The remote lives in the Remote Explorer, not in a nav of its own. The extension is named after the host type; the create control tooltip is **"Create New Codespace"** in the Codespaces case. `[DOC]`
- Vocabulary: **host**, and the SSH entry is the **target**.

### Warp

- The only remote-side consent is **"Install Warp's SSH extension"** vs **"Continue without installing"**. If glibc 2.31+ or the bash/zsh precondition fails, Warp silently falls back to the **"legacy SSH wrapper"**. `[DOC]`

### Tailscale

- Vocabulary: **device**, **tailnet**, **auth key**. `/admin/authkeys` redirects to `/admin/welcome` for a brand-new account showing **"Waiting for the first device"**; two devices must be enrolled before an auth key can be made. `[ISSUE]`

### Teleport

- Machines are opened with a **"Connect"** button; there are **"Active Sessions"** and **"Access Request"** areas by role (**"dev"**, **"analyst"**). A failed join logs only a UUID with **"token error: token expired or not found"** and no source IP. `[ISSUE]`

### Google Cloud Shell / Cloudflare / ngrok

- Cloud Shell: a **"Cloud Shell"** button in the console, a terminal in a panel, an **"Open in Cloud Shell"** action on a repo. Vocabulary: **shell**; the machine is never named.
- Cloudflare: the console flow step is labelled **"Create a tunnel"**; the agent authenticates to the Cloudflare account. `[DOC]`
- ngrok: vocabulary **"endpoints"**, **"tunnel"**, **"agent"**, **"domain"**; dashboard surfaces **"Endpoints"** and **"Traffic Inspector"**; the credential is pasted into the CLI with **"ngrok config add-authtoken YOUR_AUTHTOKEN"**. `[DOC]`

---

## PART 2 - Remote browser and remote device view

### Browserbase

- Console tabs: **"Overview dashboard"**, **"Sessions"**, **"Playground"**. Docs call the thing a **browser session**: **"a single browser instance running in the cloud"**. `[DOC]`
- Create body, exact: `projectId`, `browserSettings` (`size`: **"regular"** default, **"large"**, **"xlarge"**), **"Region"**, **"Keep alive"** (`keepAlive`), **"Proxy settings"**, **"Viewport"**, **"Recording"** (on by default), **"Logging"** (on by default), plus **"Agent Identity"**, **"Extensions"**, **"Browser Context"**, **"User Metadata"**. `[DOC]`
- States, exact: **"PENDING"**, **"RUNNING"**, **"COMPLETED"**, **"TIMED_OUT"**, **"ERROR"**. `[DOC]`
- Lifetime: **"The maximum session duration is 6 hours."** Project-level default timeout, per-session `timeout` override. A CDP connection with no data closes after **10 minutes**; docs advise a command at least every **5 minutes**. `[DOC]`
- Quota labels, exact: **"Max Concurrent Browsers"**, **"Session Creation Limit"**; over limit -> `HTTP 429 Too Many Requests`. `[DOC]`
- Onboarding: the **"Playground"** - pick a template, press **"Run"**, then **"Live View"**. `[DOC]`
- **Defect to copy carefully:** a crashed automation script reports as **"COMPLETED"**, with the real termination reason in a secondary field, so a crash is indistinguishable from a clean exit. `[DOC]`

### Browserless

- Nav is the tutorial: **"BrowserQL Editor"**, **"BaaS Debugger"**, **"REST API Playground"**, plus **"Code Generator"** and **"Agent"**. `[DOC]`
- Credentials: an **"API Keys"** manager with **Create / Copy / Revoke** and a 20-token cap. `[DOC]`
- Billing unit: **"units"**, **"the billing currency for all activity"**, 1 unit per 30 seconds, rounded up. `[DOC]`
- Idle: a session ends after 10 minutes idle, and a reconnect is billed as new units, so a reconnect loop silently burns them. `[DOC]`

### Playwright Workspaces (formerly "Playwright Cloud")

- Correction to the brief: there is no standalone **"Playwright Cloud"** product anymore; it is Azure App Testing / Playwright Workspaces, and it has **no interactive live surface** - only traces, screenshots and recordings. `[DOC]`
- Nav around it: **"Try Playwright Workspaces for free"** plus an Azure resource-creation flow. `[DOC]`
- Vocabulary: **workspace** for the pool, **browser session** for the run. `[DOC]`

### Selenium Grid 4

- Correction to the brief: there is no separate **"GridLite"** product; Grid 4.x is the only shipped line.
- The web UI has exactly three nav items - **"Overview"**, **"Sessions"**, **"Help"** - and it is **read-only**: you still need to `curl POST /session` to start anything. `[SRC]`
- Live view is VNC and password-gated: **"LiveView (VNC) Password"**. `[DOC]`

### Apify

- Vocabulary: **Actor**, **Actor run**, **Task**, **Schedules**, **Saved tasks**. `[DOC]`
- Empty dashboard is filled by **"Suggested Actors for you"**; **"Apify AI"** takes a plain-English job description and picks the Actor for you. `[DOC]`
- The thing you get is a **run**, and its console is a live log, not a video. `[DOC]`

### Sauce Labs

- Vocabulary: **live testing session**, **Mobile Virtual** vs **Mobile Real**, **Sauce Connect Proxy** for the tunnel. `[DOC]`
- Idle: the session auto-ends after **"15 minutes of inactivity"**. `[DOC]`
- Queue: Sauce documents **"Real device queueing"**; users report live tests stuck in **"processing"** with no ETA. `[ISSUE]`

### BrowserStack

- Vocabulary: **Live test session**, **real devices**. Sells an **"Idle Session Timeout Limit"** control. `[DOC]`
- Live view is embedded and interactive. `[DOC]`

### ws-scrcpy (web scrcpy clients)

- **Navigation: none.** One page titled **"Device list"**; every other surface is a panel inside the stream view. `[SRC]`
- Getting a device is a **list, not a button**: one row per adb device with manufacturer + model, serial, Android release, SDK version, and a state dot whose tooltip is `State: <state>`. Row actions: **"Start server"**, **"Kill server"**, a **"proxy over adb"** dropdown. `[SRC]`
- Toolbar, exact: **"Power"**, **"Volume up"**, **"Volume down"**, **"Back"**, **"Home"**, **"Overview"**, **"Capture keyboard"**, **"Send as keys"**, **"Bitrate:"**, **"Max fps:"**, **"I-Frame Interval:"**, **"Max width:"**, **"Max height:"**, **"Fit"**, **"Reset"**, **"Show quality stats"**, **"Disconnect"**. `[SRC]`
- **No session concept at all.** No TTL, no idle timeout, no countdown, no credits, no concurrency limit, no cost, no QR code, no accounts, no tokens. **"Reaching the server URL is the entire credential."** `[SRC]`
- No multi-user control: because there is one scrcpy server per device, a second viewer collides with the first. `[SRC]`
- Failure: **no in-UI error state at all**. Issues: **"Blank video screen, adb shell works fine"**, **"iPhone connection error"**, **"device locked after long idle"**, and a request to bind the server to a specific IP because the default exposes the adb proxy to the network. `[ISSUE]`

### DeviceFarmer STF (OpenSTF)

- **The best single pattern in the category:** the row control is simultaneously the label, the status and the action - **"Use"** when the device is free, **"Busy"** when someone holds it, **"Stop Using"** when it is yours. `[SRC]`
- Vocabulary: **device**, a set of them is a **group**, holding one is a **reservation** / **booking** / **lease**, the live screen is the **Control** page with panes **"Dashboard"** and **"Inspector"**. `[SRC]`
- Liveness: an 11-colour state map plus a live surface. `[SRC]`

### Airtest / AirtestIDE

- The IDE device list calls them **device**; the farm is a **cabinet** / **cluster**; the run is a **script** / **task** / **report**. `[DOC]`

### redroid

- A container. **The UI never names it** - there is no product console for a container. `[DOC]`

### Genymotion SaaS

- The only transferable-ownership model found anywhere: **"Live session"**, **"Invite"**, **"Message owner"**. `[DOC]`

### LambdaTest / TestMu AI

- Manual real-device sessions, purchased by the session. `[DOC]`

### Firebase Test Lab (Google)

- The opposite shape to a live view: **"Run Your First Test"** -> **"Run an Android Game Loop"** configures a **test matrix**, not a device, and produces artifacts rather than something you can look at. `[DOC]`
- **Do not copy this console: Firebase Test Lab is being shut down after Sept 30 2027** in favour of Google Cloud **"Developer Device Platform"** (Device Run, Device Streaming API, Agent skills, Device Catalog). `[DOC]`

### AWS Device Farm

- **The only product in the set that shows a countdown on the live device screen.** Exact: **"The session has a maximum length of 150 minutes. The time remaining in the session appears in the Time left field in the top-right corner above the device."** `[DOC]`
- Create wizard: **"Create remote access session"**, a device picker, a **"Session name"** field, button **"Confirm and start session"**. `[DOC]`
- Billing unit: device-minutes. `[DOC]`
- Queue failure: sessions stuck **"pending"**. `[ISSUE]`

### Samsung Remote Test Lab

- **"My Test Lab"** is the landing page; the device list is right there with a search bar. The only form is the reservation flow - **"select the device and OS version you want to test, and define the reservation duration"**. `[DOC]`
- Billing unit: **credits**, 1 credit = 15 minutes. `[DOC]`

---

## PART 3 - Ephemeral sandbox

### E2B

- **There is no create form. The console observes.** Sidebar, exact, two items: **"Sandboxes"**, **"Templates"**. `[SRC]`
- The only "create" affordance in the product is a link out to the docs. Empty state, exact: title **"No Sandboxes Yet"**, description **"Running and paused sandboxes can be observed here."**, button **"Create a Sandbox"** -> `/docs/quickstart`. `[SRC]`
- Inspect-by-id dialog: header button **"Inspect a Sandbox"**, dialog **"Open Sandbox Details"**, field **"Sandbox ID"**, placeholder **"Insert Sandbox ID"**, submit **"Open Details"**, not found **"No sandbox details found for this ID."**, error **"Failed to check sandbox details. Please try again."** `[SRC]`
- Create API, exact fields: `templateID` (required), `timeout` (default 15 seconds in the API), `metadata`, `envVars`, `envFiles`, `secrets`, `client`, `requestHeaders`. `[DOC]`
- **Never shown:** VM UUID, host node, internal IP, CPU/arch. Image digests never shown. `[DOC]`
- Onboarding: a four-step guide **"Running your first Sandbox"** - **"1. Create E2B account"** (**"Every new E2B account gets $100 in credits."**), **"2. Set your environment variables"**, **"3. Install E2B SDK"**, **"4. Write code for starting sandbox"** with the literal line `sbx.runCode('print("Hello from E2B Sandbox!")')`. `[DOC]`

### Fly.io Machines and Sprites

- Machines creation fields: `name`, `image`, `region`, `vmcpus`, `vm_memory`, `size`, `guest`, `init`, `mounts`, `services`, `schedule`, `auto_destroy`, `standbys`. `[DOC]`
- Vocabulary: **"Machine"** for the VM, **"Sprite"** for Fly's persistent isolated Linux VM. `[DOC]`
- **Never shown:** node name, internal IP. `[DOC]`
- `fly launch` is the whole onboarding: it scans your code (**"Scanning source code"**, **"Detected a Django app"**) and shows concrete defaults - **"Region: Amsterdam, Netherlands"**, **"App Machines: shared-cpu-1x, 1GB RAM"** - with one question, **"Do you want to tweak these settings before proceeding?"**. `[DOC]`

### Vercel Sandbox

- CLI: `sandbox create [OPTIONS] [agent]`, with `--agent`, `--sandbox-template`, `--timeout` (default **"5 minutes"**), `--environment-variables`, `--environment-files`, `--on-expiry`, `--persist-snapshot`. `[DOC]`
- `on-expiry` values: `"immediately"`, `"pause"`. `[DOC]`
- **The most interesting credential model in the set:** the sandbox is created with a scoped token that grants only the sandbox's own scope and expires with the sandbox. `[DOC]`
- The sandbox is a **WebSocket server** and the client is a **Node.js** or **Python** SDK; there is no web shell. `[DOC]`

### Cloudflare Sandbox and Workers Playground

- Cloudflare Sandbox: fields `name`, `image` (default **"node:22"**), `instanceType`, `disk`, `envVars`, `ports`, `secrets`, `metadata`, `network`, `resources`, `ttl`. `[DOC]`
- Workers Playground / Quick Edit: the lightest possible sandbox - there is no form at all; you edit a cell and press **"Deploy"**. `[DOC]`

### Docker Sandboxes, Docker Desktop, Podman Desktop

- Docker Sandboxes: the container is the unit, `docker sandbox run` starts one, and a **"Sandbox"** is the durable project a sandbox belongs to. `[DOC]`
- Docker Desktop's **"quick containers"** are one-shot: run a command, see the output, the container is gone. `[DOC]`
- Podman Desktop's **"Podman Machine"** is the host VM - the word **machine** for the VM and **container** for the thing inside it, and the machine is created in a wizard with a **"Create"** button and a memory/cpu toggle. `[DOC]`

### Daytona

- Create sheet, exact title **"Create Sandbox"**, description **"Create a new sandbox in your organization."** `[SRC]`
- Fields, exact: **"Name"** (placeholder **"my-sandbox"**, description **"Optional. If not provided, the sandbox ID will be used as the name. Names are reusable"**), **"Source"** (tabs **"Snapshot"** / **"Image"**), **"Snapshot"** (placeholder **"Default snapshot"**), **"Image"** (placeholder **"ubuntu:22.04"**), **"Resources"** group with **"Compute (vCPU):"** (placeholder **"1"**), **"Memory (GiB):"** (placeholder **"1"**), **"Storage (GiB):"** (placeholder **"3"**), **"GPU type"**, **"Allocate GPU"** (description **"GPU sandboxes are always ephemeral and auto-deleted when stopped."**), **"Region"**, **"Set this as the organization's default region"**, then a **"Lifecycle"** group with **"Auto-stop (min):"**, **"Auto-archive (min):"** (placeholder **"10080 (7 days)"**), **"Auto-delete (min):"**, an **"Ephemeral"** checkbox (description **"Automatically delete the sandbox when it stops."**), then **"Public HTTP Preview"**, **"Block All Network Access"**, **"Environment Variables"** (placeholders **"Key"** / **"Value"**), **"Labels"**. `[SRC]`
- Defaults: every numeric field is **blank**, so the server default applies. Primary button **"Create"**. `[SRC]`
- Expiry is **three interval fields, never a countdown**: auto-stop (**"Minutes of inactivity before stopping. Resets on preview access, SSH, or Toolbox API calls."**, **"0 = disabled"**, server default 15 minutes), auto-archive (**"0 = max (30 days)"**), auto-delete (**"0 = deleted on stop"**, **"-1 = disabled"**), plus a wall-clock `ttl` (**"Wall-clock TTL destroys a sandbox after a fixed deadline regardless of state."**). `[SRC]`
- **Daytona does NOT hide infrastructure.** Table columns, exact: **"Name"**, **"UUID"**, **"State"**, **"Class"**, **"Snapshot"**, **"Region"**, **"Resources"**, **"Labels"**, **"Last Event"**, **"Created"**. `[SRC]`
- States, exact help text: **"Creating"** (**"The sandbox is provisioning and will be ready to use."**), **"Started"** (**"The sandbox has started and is ready to use."**), **"Stopping"** (**"the sandbox is in the stopping state and does not accept new requests."**), **"Stopped"**, **"Deleting"**, **"Error"** (**"An operation fails or times out."**). `[SRC]`
- Sidebar, exact: **"Sandboxes"**, **"Snapshots"**, **"Registries"**, **"Volumes"**, **"Audit Logs"**, **"API Keys"**, **"Webhooks"**, **"Limits"**, **"Members"**, **"Settings"**, **"Spending"**, **"Wallet"**, **"Regions"**, **"Runners"**. `[SRC]`
- Shell: one of seven tabs on the sandbox detail page - logs, traces, metrics, spending, terminal, filesystem, vnc. `[SRC]`
- Failure, exact: **"Selected snapshot is not available in any region you can use."**, **"To increase concurrency limits, upgrade your organization's Tier"**, **"Consider archiving your unused Sandboxes to free up available storage."** `[SRC]`

### Modal Sandboxes

- Creation is SDK-first; no documented dashboard form. `modal.Sandbox.create(app=None, name=None, tags=None, ...)`. `[DOC]`
- Vocabulary: **"Sandboxes are isolated environments for executing untrusted code on Modal"**; shows only `object_id` / `sandboxId`, never the machine or VM id. `[DOC]`
- Onboarding: `modal setup` to authenticate, then the docs page is literally titled **"Hello, world!"**. `[DOC]`

### CodeSandbox

- **A template browser, not a form.** The creation modal's default tab is the **"Featured templates"** collection; **"Templates are automatically forked when you select them."** Modal has a **"Create a Devbox"** button, a **"Workspace Templates"** section, and **"Make Devbox a Template"** / **"Convert to Devbox"** publish actions. `[DOC]`
- Vocabulary: **"VM Sandbox"** on the new docs path, **"Devbox"** in the create modal, **"Template"** for the image. **Never shows** the host node or the digest. `[DOC]`

### StackBlitz

- **No form.** The runtime is a **WebContainer**; the user's object is a **project**; starters are **templates**. It does not even show the name of the runtime. `[DOC]`
- bolt.new (StackBlitz's AI product) starts from a prompt, not a form. `[DOC]`

### Replit, Killercoda, Morph, Shipyard, Latitude

- Replit: creation is a prompt first, the workspace second. `[DOC]`
- Killercoda: a scenario, a disposable container that is destroyed when the session ends. `[DOC]`
- Morph: a **"workspace"** with a **"Create workspace"** button and a region. `[DOC]`
- Shipyard: a **"Ship"** is the unit and it is created from a **"service"** definition. `[DOC]`
- Latitude: a **"deployment"** from a **"blueprint"**. `[DOC]`

### Coder Agent Relay (the closest market analogue to Stratum's ephemeral pillar)

- Coder's agent relay **"runs a cloud agent's tool calls inside an ephemeral self-hosted workspace built from a pool's mapped template, then deletes it."** `[DOC]`
- Vocabulary: **workspace**, **template**, **pool**, **agent task**. The workspace is built from a pool template and destroyed after the task.

---

## PART 4 - Cloud coding agents

### Claude Code on the web

- Nav: sessions live in the sidebar at `claude.ai/code`; **Projects** is a separate sidebar item (public beta) and a **Code** tab in the desktop app; scheduled tasks live at `claude.ai/code/routines`; environments are edited at `claude.ai/code` and, for orgs, on the **"Cloud environments"** page in admin settings; archived sessions live at `claude.ai/code/sessions?surface=archived`. Inside a session: a chat transcript with a side panel toggled by **"Activity panel"** or **"Show session rail"** (under the title bar's **"..."** menu -> **"View options"**). `[DOC]`
- **"A cloud session is a Claude Code session that runs on cloud infrastructure."** By default it runs on infrastructure Anthropic manages, or on **"your organization's self-hosted environment"** when routed there. `[DOC]`
- Configured up front: repository (GitHub App, git remote, or bundled upload), then a **cloud environment** chosen per session:
  - **Default** - auto-created at onboarding, **"Limited"** network access, no variables, no script.
  - Custom: **"Setup script"** (Bash, root on Ubuntu 24.04, **"Choose file"** up to 64 KB, saved via **"Add environment"** or **"Save changes"**), env vars in `.env` format, one `KEY=value` per line, **"Network secrets"**, network access levels. The **"New environment"** dialog offers **"Set up with Claude"** (agent-driven) or manual setup. `[DOC]`
  - **"Permission mode"** from the mode dropdown, at creation and mid-run. `[DOC]`
- Automatic: clone into an isolated VM, run the setup script, apply pre-installed tools, execute the task, commit and push a branch, open a PR; with **"Auto-fix"** on, respond to CI failures and review comments. `[DOC]`
- Session shape: transcript plus a **"Changes"** card showing line counts such as `+42 -18`; clicking them opens the diff view, with **"Comment"** on lines and **"Compare"**. A message sent while Claude works is queued; the **x** on the queued message takes it back. Session **"..."** menu: **"Archive"**, **"Delete"**. `[DOC]`
- Vocabulary: **cloud session**, **cloud environment**, **thread** (a worker inside a project), **project**, **Changes** card, **Auto-fix**, **permission mode**, **scheduled task**, **connector**. `[DOC]`
- **Projects is the best status model in the market:** one coordinating conversation plus threads; the coordinator is **"Claude is the Project coordinator"**; thread states are surfaced exactly as **"ready for review"**, **"waiting on you"**, **"working"**, plus **"Unblock a thread waiting on approval"**. `[DOC]`
- Credential split, on purpose: repo access via a **"GitHub App"** authorized **"during web onboarding"**, with **"`/web-setup`"** as the alternative - **"Run `/web-setup` in your terminal to send your local `gh` CLI token to your Claude account"**. Secrets via a dedicated **"Network secrets"** row with **"Allowed websites"** and **"Custom headers"** (**"Header name"**, **"Prefix"**, **"Value"**, default Secret type Bearer). The plain environment-variable field warns **"don't add secrets or credentials"** and stores values in plaintext. `[DOC]`
- **"In Anthropic-hosted environments, your GitHub credentials stay encrypted on Anthropic's servers and never enter a session's VM. GitHub operations from the VM go through the GitHub proxy, which attaches the credential on the server side."** `[DOC]`
- Failure, exact: **"Failed to load repositories. Please ensure you have connected your GitHub account."**, **"Your organization doesn't allow this upload"**, **"Session creation failed"**, **"Claude Code could not allocate a VM for the session"**. `[DOC]`

### OpenAI Codex Cloud

- Unit of work: a **task** / **cloud thread**; the machine is an **environment**; **"Each task has its own workspace"**; **"Cloud"** is the execution mode. **"container"** appears only in docs prose. `[DOC]`
- Onboarding: a default environment exists, so **"select it to start without choosing a repository"**; **"Start a new task"** -> **"Choose project"** -> **"Send your first task"** -> **"Save and start"**. `[DOC]`
- Failure, exact: **"Failed to load repositories. Please ensure you have connected your GitHub account."** `[DOC]`
- Complaint: **"Codex Cloud web has compounding reliability, observability and workflow problems that make long-running tasks difficult to trust"**. `[ISSUE]`

### Cursor Cloud Agents

- Note: `cursor.com/docs` now 308-redirects to `docs.grok.com/build/agents-window` and the product is called **"Grok Build"**. Any "Cursor UI label" claim must be dated to that world. `[DOC]`
- Vocabulary: **"Cloud Agent"**, **"environment"** (the recipe), **"Build"** (**"bootable snapshot of a prepared Cloud Agent environment"**), **"environment version"**; for self-hosted, **"machine"** / **"worker"** / **"pool"** / **"controller"**. **"VM"** is prose only. `[DOC]`
- **The closest market analogue to Stratum:** the agent loop stays in the cloud while **"terminal commands, file edits, browser actions, and other tool calls execute on your machine"**. Admin toggles: **"Allow personal machines"**, **"Enable self-hosted machines"**, **"Require self-hosted and personal machines"**, **"Secret sync"**, **"Allow VM sharing"**. `[DOC]`
- Onboarding: **"Agent-driven setup (recommended)"** (the agent writes its own environment), **"Start from scratch"** for no repo, **"New environment"**. `[DOC]`
- Failure: an infinite OAuth loop after a GitHub account rename. `[ISSUE]`

### GitHub Copilot cloud agent

- Vocabulary is exactly three words: **client**, **session**, **environment**; the environment picker is literally **"Cloud"** (default), **"Actions"**, **"Environments"**. Task, thread and workspace are never used. `[DOC]`
- Onboarding: **"Assignees"** -> **"Copilot"** -> **"Optional prompt"** - you can assign an issue with no prompt at all, and **"Environment: Cloud"** is the default so no environment choice is forced. `[DOC]`
- **Forces a second human:** agent PRs stay draft, the requester **"cannot approve"** their own PR, and **"Workflows do not automatically run for Copilot pushes"**. `[DOC]`
- A troubleshooting doc exists: **"troubleshoot cloud agent"**. `[DOC]`

### Devin

- Vocabulary: **Agent**, **Ask**, **sessions**, **machine** (only in settings, where the labels are `macos-` / `linux-` / `windows-` / `Auto`). `[DOC]`
- **Ask vs Agent** split, so a first action can be a question, not a build. First-run page supplies prompt ideas; Devin Desktop has **"Things to Try"**. `[DOC]`
- **Managed Devins** are the cleanest multi-machine model: child sessions run concurrently in isolated VMs and their states are named exactly **"running"**, **"finishes"**, **"needs input"**, **"asleep"**, **"sleep"**, **"terminate"**. `[DOC]`
- **No API key to paste** - Devin is account-based. `[DOC]`

### Google Jules

- Nav: **"Getting Started"**, **"Environment setup"**, **"Running tasks"**, **"Scheduled tasks"**, **"Suggested tasks"**, **"Planning"**, **"Reviewing code"**, **"Managing tasks and repo"**, **"Repo view"**, **"Errors and failures"**, **"Usage and limits"**. `[DOC]`
- Configured up front: **"Click Connect to GitHub account"**, then all repositories or particular repositories, a repo selector, a **branch selector** pre-populated with the default branch, a prompt input box, optional environment setup scripts, **"Include AGENTS.md file"**, **"Enabling notifications"**. `[DOC]`
- Primary button: **"Give me a plan"**. The approval action is **"approve plan"**. **"If you leave the page, the plan will eventually be auto-approved on a timer."** `[DOC]`
- Session shape: an **activity feed**, **"Inline explanations of each change"**, a **mini diff** preview, a **diff editor**. The completion panel shows **"Files changed"**, **"Total runtime"**, **"Lines of code added/changed/removed"**, **"Create branch"**, a commit message. **"Jules appears as the commit author"**. `[DOC]`
- Mid-task controls: a **pause** control; while stopped Jules does no work and waits. `[DOC]`
- **No machine word at all**, and no explicit status labels - the main gap for a Stratum-style status bar. `[DOC]`

### Cline and Roo Code - both dead in 2026, do not use as reference

- Cline: **"Cline accounts, Cline credits, and ClinePass are winding down, and new account sign-ups are closed."** **"Cline Cloud tasks are deprecated. You can't start new ones, and existing Cloud sessions no longer appear in the apps."** `[DOC]`
- Roo Code was shut down on May 15 2026; `roocode.com` redirects to `roomote.dev`. `[DOC]`

---

## CROSS-CUTTING

### How each product makes a first-time user productive

| Product | Mechanism |
| --- | --- |
| Codespaces | a scripted template walkthrough on a sample repo, closing with **"You've successfully created, personalized, and run your first application within a codespace."** |
| Gitpod/Ona | one **"New Workspace"** button opening a form already primed with **"context URL"** and **"Editor"**; a browser-only terminal option so no IDE install is required |
| DevPod | **"quickstart examples"** in place of a URL, then **"Check Connection and Continue"** |
| Coder | a six-step documented path plus a checklist and a **"Get started"** nav entry |
| Gateway | a four-step wizard ending in **"Upload IDE and Connect"** |
| Browserbase | a **"Playground"**: template -> **"Run"** -> **"Live View"** -> **"View Session"** |
| Browserless | the product is its own tutorial - three playground nav items |
| Apify | **"Suggested Actors for you"** fills the empty dashboard; **"Apify AI"** picks the Actor for you |
| Sauce Labs / BrowserStack | the device+OS grid **is** the empty state; click a device, get a live view |
| AWS Device Farm | the wizard itself - **"Create remote access session"** with a device picker and a **"Session name"** field |
| Samsung RTL | **"My Test Lab"** is the landing page and the device list is already there |
| E2B | a four-step guide **"Running your first Sandbox"** with a one-line hello world |
| Fly.io | `fly launch` scans your repo and shows concrete defaults, asking one question |
| CodeSandbox | a template gallery, forked on selection |
| Daytona | **"Click Create Sandbox"** -> **"Select a Snapshot"** -> **"Click Create"** |
| Claude Code | a **"Default"** cloud environment auto-created at onboarding |
| Codex Cloud | a default environment exists, so **"select it to start without choosing a repository"** |
| Copilot | assign with no prompt at all; **"Environment: Cloud"** is the default |
| Devin | **Ask vs Agent**, so the first action can be a question; prompt ideas on first run |
| Jules | **"Give me a plan"** - a plan is a safe first deliverable; **"Suggested tasks"** |
| Coder Agent Relay | parameterised templates, so a workspace is one click |

**The pattern that matters for Stratum:** every surviving cloud-agent product ships
a zero-configuration default, so the first run never asks "which machine?"
(Claude's **"Default"** environment, Codex's default environment, Copilot's
**"Cloud"** environment, Coder's parameterised templates). Stratum's equivalent is
a default app set per hosting provider, so creating the first machine is one click.

### How they hide infrastructure behind user words

| Infra concept | The word the user sees | Source |
| --- | --- | --- |
| VM | **codespace** | Codespaces |
| VM | **workspace** | Gitpod/Ona, Coder, Playwright Workspaces |
| VM | **Machine** | Fly.io Machines |
| VM | **Sandbox** | E2B, Daytona, Modal, Cloudflare Sandbox |
| VM | **Sprite** | Fly.io Sprites |
| VM | **Devbox** | CodeSandbox |
| container running a browser | **browser session** | Browserbase, Browserless |
| rented desktop or physical phone | **live testing session** | Sauce Labs |
| rented device or browser | **Live test session** | BrowserStack |
| a phone in the rack | **device** | STF, Airtest, ws-scrcpy |
| a scrcpy server on the phone | **device** in a **"Device list"** | ws-scrcpy |
| serverless scraper container | **Actor** / **Actor run** | Apify |
| a machine you own | **machine** | Cursor self-hosted, Devin, Stratum |
| a recipe for a machine | **environment** / **template** | Claude Code, Cursor, Coder |
| the unit of work | **session** / **task** / **thread** / **run** | across the category |
| compute time | **units** | Browserless |
| credits | **credits** | Gitpod, Samsung RTL |

**The word nobody uses in a primary label:** VM, instance, container, node, worker,
pod. When a product does use one, it is prose (**"Container is created and your
repository is cloned"**) or a secondary column. Stratum's own rule
(`prototypes/web-ui/README.md:113-117`) already bans the equivalents: overview,
dashboard, plugins, marketplace, vendor, platform, host, node, server, instance,
stack, group.

**What the UI never shows, per product:** E2B never shows the VM UUID, host node,
internal IP or CPU arch. Modal shows only `object_id` / `sandboxId`. Fly never
shows the node name or internal IP. CodeSandbox never shows the host node or the
image digest. Stratum's equivalent is the same: never the origin account id, never
the instance id, never the internal IP.

**The counter-example:** Daytona's table columns are **"Name"**, **"UUID"**,
**"State"**, **"Class"**, **"Snapshot"**, **"Region"**, **"Resources"**, **"Labels"**,
**"Last Event"**, **"Created"** - it shows the UUID and the class. Stratum should
not.

### How they express "this needs a credential from you"

Five shapes, and Stratum needs all of them.

1. **A dedicated step in the flow.** Coder: **"Login with GitHub"** in an **"External authentication"** panel, and the workspace cannot start until it is done, with no skip. Codespaces: the GitHub account only. Jules: **"Click Connect to GitHub account"** then choose all or particular repositories.
2. **An inline field on the thing that needs it.** Stratum's own machines screen already does this: the hosting provider row carries the key box, remembers only that a key was saved, and "a provider with no key cannot be chosen for a new machine, and the create button says why instead of failing quietly" (`prototypes/web-ui/README.md:138-149`). Codespaces does the same at create time with **"A message is displayed at the bottom of the dialog telling you who will pay for the codespace."**
3. **A link out to the provider's console.** E2B's empty-state button **"Create a Sandbox"** links to `/docs/quickstart`. Fly's `fly launch` writes a Dockerfile for you.
4. **Install a CLI instead, and reuse a token you already have.** Claude Code's **`/web-setup`**: **"Run `/web-setup` in your terminal to send your local `gh` CLI token to your Claude account"** - any repository your `gh` token can reach, whether or not the GitHub App is installed. Devin: **"No API key to paste - Devin is account-based."**
5. **A scoped, expiring credential rather than a long-lived key.** Vercel Sandbox creates the sandbox with a token that grants only the sandbox's own scope and expires with it.

**The rule that falls out:** the credential belongs to the thing that will use it,
not to a separate settings page, and the UI must say which of these it is. Stratum's
origins already have this shape in code (`docs/design/accounts-and-origins.md`), so
the surface should show the key box on the hosting provider row, and the machine
create form should refuse to submit with the reason on the button.

### The most common onboarding complaints

1. **"Which product do I even start with?"** Browserbase has one API key spanning
   browsers, search, fetch, functions, identity, Stagehand, Director, Agents and MCP;
   a developer burned about 40 minutes on a Stagehand quickstart before finding the
   CLI path. `[ISSUE]`
2. **"The Console does not load."** Apify's own status page has published
   **"Degraded performance of Apify Console UI"** incidents. `[ISSUE]`
3. **"My session died / my run is stuck."** Browserbase needs a keep-alive CDP
   heartbeat every 5 minutes or the connection closes after 10 minutes idle, and a
   crashed script reports as **"COMPLETED"** rather than **"ERROR"**, so a crashed
   run is indistinguishable from a clean one. `[DOC]`
4. **"I want the device I want but it is busy."** Sauce documents **"Real device
   queueing"**; live tests sit in **"processing"** with no ETA. `[ISSUE]`
5. **"It timed out mid-exploration."** Sauce auto-ends after **"15 minutes of
   inactivity"**; Browserless bills reconnects as new 30-second increments, so a
   reconnect loop silently burns units. `[DOC]`
6. **"The live view is a picture, not a browser."** Selenium Grid's LiveView is
   VNC-based and password-gated; Playwright Workspaces has no interactive live
   surface at all, only traces and recordings. For an agent-driven product this is
   the sharpest gap. `[DOC]`
7. **"I cannot start anything from the UI."** Selenium Grid's web UI is read-only;
   you must `curl POST /session`. `[SRC]`
8. **"It silently does not work."** A pre-existing **"Host *"** block in
   `~/.ssh/config` breaks DevPod's SSH and the reporter "initially thought 'the
   product simply doesn't work'". `[ISSUE]`
9. **"It failed without saying why."** Teleport's failed join logs only a UUID with
   **"token error: token expired or not found"** and no source IP. `[ISSUE]`
10. **"It failed to connect."** Codex: **"Failed to load repositories. Please ensure
    you have connected your GitHub account."** Cursor: an infinite OAuth loop after
    a GitHub account rename. `[ISSUE]`
11. **Billing units are opaque.** Browserless bills in 30-second units, Device Farm
    in device-minutes, Gitpod in credits per hour, Samsung RTL in 15-minute credits,
    Firebase Spark in 15 test runs per day. The UI must name which one. `[DOC]`
12. **The empty state that is only a link.** E2B's only create affordance is
    **"Create a Sandbox"** -> `/docs/quickstart`. Teaching, but it hands the user
    off to a copy-paste snippet instead of offering a form. `[SRC]`
13. **The web client is not the product.** ws-scrcpy has no session concept, no
    accounts, no TTL, no cost, and no in-UI error state; the issue tracker is full
    of blank-video and device-locked reports. `[ISSUE]`

---

## SYNTHESIS

### Patterns worth stealing

| Source product | The pattern | The Stratum concept it maps to |
| --- | --- | --- |
| Codespaces | the create dialog names the bill owner before you commit: **"A message is displayed at the bottom of the dialog telling you who will pay for the codespace."** | the machine create form names the hosting provider and its key status before you press create |
| Codespaces | the create form's four fields: **"Branch"**, **"Dev container configuration"**, **"Region"**, **"Machine type"** | the Stratum machine create form: app set, region, machine type, and which hosting provider pays |
| Gitpod/Ona | the tier is a **class** with a plain sentence: **"Standard: up to 4 cores, up to 8GB RAM, 30GB storage, 10 credits per hour."** | the machine size field on the create form, written as a sentence with its cost, not as a SKU |
| Coder | **"a workspace on this template can't start until you authenticate, with no option to skip"** | the create button states the missing credential instead of failing after the click |
| DevPod / Gateway | **"Check Connection and Continue"** before anything is created | the preflight that already exists as `stratum doctor` / `stratum preflight`, run before the machine is created |
| Coder | **"--stop-after"** - a duration after which the workspace shuts down | the ephemeral machine's lifetime is one field the user sets, in the same place the machine is created |
| Coder Agent Relay | **"runs a cloud agent's tool calls inside an ephemeral self-hosted workspace built from a pool's mapped template, then deletes it"** | the ephemeral sandbox pillar: an agent session that borrows a machine and gives it back |
| E2B | the observer console has exactly two nav items, **"Sandboxes"** and **"Templates"**, and the empty state teaches: **"No Sandboxes Yet"** / **"Running and paused sandboxes can be observed here."** | the apps screen as the template catalog, and an empty live screen that says what the surface is for |
| AWS Device Farm | **"The time remaining in the session appears in the Time left field in the top-right corner above the device."** | the countdown on the ephemeral surface - one of sixteen products ships it, and it is the one element users ask for |
| DeviceFarmer STF | one control that is the label, the status and the action: **"Use"** / **"Busy"** / **"Stop Using"** | the live screen's row control: the same button reads "running" when it is yours and becomes the stop action |
| Browserbase | five explicit states, **"PENDING"** / **"RUNNING"** / **"COMPLETED"** / **"TIMED_OUT"** / **"ERROR"** | Stratum's session states - but see "avoid" for the crash defect |
| Browserless | one billing word named everywhere: **"units"**, **"the billing currency for all activity"** | one word for what a session costs, named on the surface rather than per-product |
| Claude Code | the credential split: repo access via a **"GitHub App"** authorized **"during web onboarding"**, secrets via a dedicated **"Network secrets"** row, and the plain env-var field warns **"don't add secrets or credentials"** | the origin key box is a distinct field from a runtime secret; the surface labels which is which |
| Claude Code | **"In Anthropic-hosted environments, your GitHub credentials stay encrypted on Anthropic's servers and never enter a session's VM."** | the user never pastes a provider key into a machine; the origin holds it and the machine uses it |
| Claude Code | **"Claude is the Project coordinator"** with threads in the states **"ready for review"**, **"waiting on you"**, **"working"** | one coordinating session plus parallel sessions, each of which can be waiting on the person |
| Cursor self-hosted | the agent loop stays in the cloud while **"terminal commands, file edits, browser actions, and other tool calls execute on your machine"**, with admin toggles **"Enable self-hosted machines"**, **"Require self-hosted and personal machines"** | Stratum's split between the control plane and the machine; the machine policy is a setting, not a per-session question |
| Claude Code | the **"Default"** cloud environment auto-created at onboarding, so the first run never asks which machine | a default app set per hosting provider, so creating the first machine is one click |
| Fly.io | `fly launch` scans the repo and proposes concrete defaults, asking one question: **"Do you want to tweak these settings before proceeding?"** | the machine create form arrives pre-filled from the app set, with one question to confirm |
| Cloudflare Workers Playground | the lightest possible sandbox: no form, you edit and press **"Deploy"** | the ephemeral terminal should be one field and a button, not a form |
| Genymotion | **"Live session"** + **"Invite"** + **"Message owner"** | a session can be handed to another person, and the surface says who owns it |

### Patterns to avoid

| Source product | The pattern | Evidence | Why it is a bad fit for Stratum |
| --- | --- | --- | --- |
| Browserbase | a crashed automation script reports as **"COMPLETED"** | the real termination reason is buried in a secondary field | Stratum's live surface would show a crash as a success; the state must be **failed**, and the reason must be on the row |
| Firebase Test Lab | configure a **test matrix**, produce artifacts, have no live surface | it is being shut down after Sept 30 2027 | Stratum's browser and device pillars are about looking at the thing, not producing a report |
| Playwright Workspaces | traces, screenshots and recordings only | no interactive live surface | the browser pillar needs a live view and a pointer, which is the whole point |
| Selenium Grid 4 | a read-only web UI with three nav items (**"Overview"**, **"Sessions"**, **"Help"**) | you must `curl POST /session` to start anything | Stratum's whole job is starting things from the surface |
| Teleport | a failed join logs only a UUID and **"token error: token expired or not found"**, with no source IP | the join error is unfindable | the origin key error must be readable on screen |
| Warp | silently falls back to the **"legacy SSH wrapper"** when the glibc or shell precondition fails | the user is never told the wire changed | Stratum runs three wires (ACP, PTY over websocket, CDP screencast); none may degrade silently |
| Codespaces | an idle codespace stops and the next visit says **"503 service unavailable"** or **"Oh no, it looks like you are offline"** | the message blames the network, not the idle timeout | Stratum's session states must say the session ended, and the row must show when |
| Device Farm / Sauce Labs | sessions stuck **"pending"**, live tests stuck **"processing"**, with no ETA | the queue state is a blank | Stratum must show a queued state with a position or an estimate |
| E2B | the only create affordance is a link to **"/docs/quickstart"** | the console is an observer, not a launcher | Stratum's apps screen is a catalog a person installs from, not a link to a snippet |
| Daytona | table columns **"UUID"** and **"Class"**, and **"Compute (vCPU):"**, **"Memory (GiB):"**, **"Storage (GiB):"** | infrastructure is in the column headers | Stratum's live screen should show the machine and the session, not the origin's internals |
| ws-scrcpy | no session, no accounts, no TTL, no cost, and **no in-UI error state at all** | the issue tracker is full of blank-video reports | the remote device surface must be a session with a state and a stop |
| DevPod | a stale **"Host *"** block in `~/.ssh/config` breaks SSH and looks like a product failure | the reporter "initially thought 'the product simply doesn't work'" | the preflight must name the cause, not just fail |
| Cline and Roo Code | both died in 2026 | Cline: **"Cline Cloud tasks are deprecated."** Roo Code: shut down May 15 2026 | neither is a usable design reference |
| Gitpod/Ona | a product mid-rebrand, docs titled **"Gitpod Classic"** behind a 308 redirect | the row actions **"Start"** / **"Open"** / **"Stop"** require the user to hold the state machine in their head | Stratum's row control should read as a status first and an action second |
| Browserless | reconnects are billed as new 30-second increments | a reconnect loop silently burns units | Stratum must not bill a reconnect as a new session |

### The exact wording we could use

Constraints honoured: the approved words are home, apps, hosting provider, machine,
set, session, live (`prototypes/web-ui/README.md:113-117`); the banned words are
overview, dashboard, plugins, marketplace, vendor, platform, host, node, server,
instance, stack, group; "origin" stays in the config and the code, not on screen
(`prototypes/web-ui/README.md:119-121`).

| Surface | Label on screen | The button that starts it | Why |
| --- | --- | --- | --- |
| Remote terminal (a shell on a machine you already own) | **"Shell"** | **"Open shell"** | Stratum already calls the scrollback **"the shell scrollback"** (`prototypes/web-ui/README.md:194`) and the mock session **"ephemeral shell"** (`prototypes/web-ui/data.js:553`). Gitpod proves a browser-only shell is a first-class choice: **"Command Line (e.g. vim) - Browser"** |
| Remote browser | **"Browser"** | **"Open browser"** | the pillar is already **"browser"** (`prototypes/web-ui/README.md:193`); Browserbase's **"Live View"** is the in-page surface, and the panel shows the URL and the cursor |
| Remote device | **"Device"** | **"Open device"** | the pillar is already **"device"** (`prototypes/web-ui/README.md:192`); STF's **"Use"** / **"Busy"** / **"Stop Using"** is the control to copy |
| Ephemeral sandbox | **"Scratch shell"** (the session) on a **"scratch machine"** | **"New scratch shell"** | the repo's own mock machines are already named `scratch-01` (`prototypes/web-ui/data.js:553`) and the session is already **"ephemeral shell"**; "scratch" says temporary without saying sandbox, VM or container. Alternate if the team prefers the market word: **"Sandbox"** / **"New sandbox"** |
| Cloud agent | **"Agent"** | **"Start agent"** (then **"Send"** in the composer) | Cursor's **"Start agent"**; Stratum's session is already a chat with a composer (`prototypes/web-ui/README.md:191`), and the existing send button stays **"Send"** |

The states a session can be in, borrowing the best of each source:

| State | Word | Source |
| --- | --- | --- |
| queued | **"waiting for a machine"** | fills the gap where Device Farm and Sauce show a blank pending state |
| starting | **"starting"** | Browserbase **"PENDING"** |
| running | **"running"** | Browserbase **"RUNNING"**, Devin **"running"** |
| needs the person | **"waiting on you"** | Claude Code's thread state **"waiting on you"** |
| reviewable | **"ready for review"** | Claude Code's thread state |
| finished | **"finished"** | deliberately **not** **"COMPLETED"** - see below |
| failed | **"failed"**, with the reason on the row | Browserbase reports a crash as **"COMPLETED"**; Stratum must not |
| expired | **"expired"** | the ephemeral machine's life ended |

One note on the buttons: `01-research.md` scopes the v1 surface as read-only
(`01-research.md:42` and section 3), so **"Open shell"**, **"Open browser"**,
**"Open device"** and **"New scratch shell"** are the labels to use when the
surface is allowed to start things. In the read-only v1 they are the labels for
the buttons that open the corresponding view of a session that already exists.

---

## 15 URLs

1. https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository - Codespaces create fields and **"Create codespace"**
2. https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace - **"Your codespaces"** list, **"New codespace"**, row actions
3. https://docs.github.com/en/codespaces/getting-started/quickstart - the scripted first-run walkthrough
4. https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-your-connection-to-github-codespaces - the exact failure strings
5. https://coder.com/docs/get-started/customize-your-template/authenticate-to-github - **"a workspace on this template can't start until you authenticate"**
6. https://devpod.sh/docs/developing-in-workspaces/create-a-workspace - **"Check Connection and Continue"** and the create fields
7. https://docs.browserbase.com/platform/browser/getting-started/manage-browser-session.md - the five session states, `timeout`, `keepAlive`
8. https://docs.browserless.io/overview/api-keys.md - the **"API Keys"** manager, Create / Copy / Revoke
9. https://docs.aws.amazon.com/devicefarm/latest/developerguide/how-to-use-session.html - **"Time left"** in the top-right corner, 150-minute cap
10. https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/device-list/cells.tsx - the **"Use"** / **"Busy"** / **"Stop Using"** control
11. https://github.com/e2b-dev/dashboard - the E2B console source: **"Sandboxes"**, **"Templates"**, **"No Sandboxes Yet"**
12. https://code.claude.com/docs/en/claude-code-on-the-web - **cloud session**, **cloud environment**, **"Default"**, **"Activity panel"**
13. https://code.claude.com/docs/en/claude-projects - the thread states **"ready for review"**, **"waiting on you"**, **"working"**
14. https://coder.com/docs/agent-relay - the ephemeral self-hosted workspace that is deleted after the task
15. https://docs.devin.ai/work-with-devin/advanced-capabilities - the Managed Devin session states **"running"**, **"finishes"**, **"needs input"**, **"asleep"**, **"sleep"**, **"terminate"**
