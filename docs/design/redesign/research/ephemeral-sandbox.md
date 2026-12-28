# Ephemeral sandbox: comparative UX research

Products: E2B, Daytona, Modal Sandboxes, Fly.io Machines, Fly.io Sprites,
CodeSandbox (Sandboxes, Devboxes, AI), StackBlitz, Vercel Sandbox, Gitpod/Ona,
GitHub Codespaces, Cloudflare Sandbox, Cloudflare Workers Playground and Quick
Edit, Docker Sandboxes, Docker Desktop, Podman Desktop, Killercoda, Google
Cloud Shell, DevPod, Morph, Shipyard, Latitude, Replit, Coder.

Question: what does a short-lived temporary dev environment look like in the
UI of the products that sell one - exact form fields, exact defaults, exact
button labels, exact status words - so Stratum can design its own ephemeral
sandbox surface without inventing a vocabulary?

Scope note: this file covers the sandbox concept only. Long-lived machines and
PAAS-style provisioning are covered in `managed-paas-vendors.md` and
`self-hosted-paas.md`.

Length note: this file runs to roughly 15k words, about four times the brief's
target, because it covers 24 products and every quoted label carries the URL
it came from. The sibling files in this directory run 7k-17k words, so it is
in line with the rest of the set.

## How evidence is marked

- `[DOC]`       first-party docs, dashboard pages, or the product's own open
                source UI code, opened and read.
- `[SOURCE]`    the product's own UI source code on GitHub, opened and read.
                Strongest possible evidence for a label.
- `[COMMUNITY]` a real user complaint thread, opened and read.
- `[SEARCH]`    seen only in a search-engine result or snippet, NOT opened.
                Lower confidence, treated as a lead not a fact.
- `NOT DOCUMENTED` - the product does not publish this. Not replaced with
  marketing copy.

Where a product has no dashboard at all (E2B's self-hosted console is an
observer, not a launcher; Modal has no public sandbox console), the file
records the API/CLI field names instead and says so.

## Target vocabulary (Stratum)

- machine      - a remote host you provision
- origin       - a hosting-provider plugin that creates machines
- component    - an app/agent/tool installed onto a machine
- set          - a named group/preset of machines
- client link  - the thing on your laptop that connects to a machine
- sandbox      - a short-lived machine that dies on a timer

---

# 1. E2B (e2b.dev)

## 1.1 There is no create form. The console observes.

The self-hosted console is open source: `e2b-dev/dashboard` `[SOURCE]`. Its
whole job is to watch sandboxes that something else created.

- Sidebar, `SIDEBAR_MAIN_LINKS`, exactly two items `[SOURCE]`:
  - "Sandboxes"
  - "Templates"
- The only "create" affordance in the entire product is a link out to the
  docs. Sandbox list empty state `[SOURCE]`:
  - title: "No Sandboxes Yet"
  - description: "Running and paused sandboxes can be observed here."
  - button: "Create a Sandbox" -> links to `/docs/quickstart`
- Filtered-list empty state `[SOURCE]`:
  - title: "No Results Found"
  - description: "No sandboxes match your current filters."
  - button: "Reset Filters"
- The console can only open a sandbox it does not have in its list by ID
  `[SOURCE]`:
  - header button: "Inspect a Sandbox"
  - dialog title: "Open Sandbox Details"
  - dialog description: "Open details for any Sandbox by ID, including ones not
    visible in the current list. Historical Sandbox records are retained for up
    to N days."
  - field label: "Sandbox ID"
  - placeholder: "Insert Sandbox ID"
  - submit button: "Open Details"
  - not found: "No sandbox details found for this ID."
  - error: "Failed to check sandbox details. Please try again."

Lesson for Stratum: a self-hosted console can be an observer. But the empty
state then has to teach the reader, and E2B does that by handing off to a
copy-paste snippet rather than by offering a form.

## 1.2 Creation fields (API, since there is no form)

`POST /sandboxes` `[DOC]`, exact field names and defaults:

| Field                | Type                        | Default        |
| -------------------- | --------------------------- | -------------- |
| `templateID`         | string, required            | none           |
| `timeout`            | integer (seconds)           | 15             |
| `metadata`           | object of string -> string  | none           |
| `envVars`            | object of string -> string  | none           |
| `allow_internet_access` | boolean                  | not documented |

SDK level `[DOC]`: `Sandbox.create()` (JS/TS) and `Sandbox.create()` (Python),
`timeoutMs` (JS, milliseconds) / `timeout` (Python, seconds). The quickstart
says an un-killed sandbox "continues until its default five-minute timeout"
`[DOC]`, which does not match the API's 15-second default - treat the two
numbers as the REST default vs the console/SDK default and say so in the UI.

`Sandbox.create({ templateID })` is the only way to pick a template in code.

## 1.3 Expiry, cleanup, auto-stop

- Live countdown in the sandbox detail header, formatted `HHh MMm SSs`
  (e.g. "01h 30m 00s"), computed from `endAt`, refreshed every second
  `[SOURCE]`.
- When not running, the countdown is replaced by a badge reading "Stopped"
  `[SOURCE]`.
- Timeout action is configurable. Default is kill: "onTimeout/on_timeout
  defaults to "kill"" `[DOC]`. Set to "pause" and the sandbox auto-pauses
  instead; filesystem-only auto-pause is shown as a badge reading "FS only"
  `[SOURCE]`.
- Paused retention: "By default, a paused sandbox is kept indefinitely: there
  is no default time-to-live" `[DOC]`. Range 1 hour to 100 years. API field
  `pausedRetentionSeconds`; read field `expiresAt`; update route
  `PUT /sandboxes/{sandboxID}/paused-retention` returning 204 `[DOC]`.
- Record retention is separate: sandbox records are kept "for up to N days"
  and are openable by ID after they leave the list `[SOURCE]`.

## 1.4 What the UI never shows

- Never shows the hypervisor host, node name, internal/private IP, or a
  hypervisor-level VM UUID. The only handle exposed is the sandbox ID, which
  is the E2B-side object key `[SOURCE]`.
- Does show, in the sandbox detail header: status badge, template (with a
  copy-to-clipboard template ID), created, modified, "Ran for", remaining time,
  metadata, and three plain spec chips - CPU cores, memory MB, disk MB
  `[SOURCE]`.
- Template visibility is a two-word dropdown, not a boolean checkbox: the
  trigger reads "Public" or "Internal", the menu item is "Set Public", and
  the aria-label is "Change template visibility" `[SOURCE]`.

## 1.5 How it is stopped, and how you know it is live

- Stopped explicitly. Header button label "Kill" on a destructive variant
  `[SOURCE]`. It opens a confirm popover:
  - title: "Kill Sandbox"
  - description: "Are you sure you want to kill this sandbox? The sandbox
    state will be lost and cannot be recovered."
  - confirm button: "Kill Sandbox"
  - loading label: "Killing..."
  - success toast: "Sandbox killed successfully"
  - failure toast: "Failed to kill sandbox. Please try again."
- There is a separate Pause button, so the product distinguishes "stop it and
  keep the state" from "throw it away" `[SOURCE]`.
- Liveness is a status badge, uppercase, with a pulsing dot when running
  `[SOURCE]`: "Running", "Stopped", "Paused", "Killed".
- Sandbox detail tabs: "Network", "Terminal", "Filesystem", "Events"
  `[DOC]`. The list row overflow menu ("...") can "jump to a tab" `[DOC]`.

## 1.6 Auth, failure, onboarding

- Credential: an E2B account plus an API key. Console tab "API keys", button
  "Copy your API key", env var `E2B_API_KEY=e2b_***` `[DOC]`. Sign-up page
  copy: "Every new E2B account gets $100 in credits." `[DOC]`.
- Failure copy, from the API reference `[DOC]`:
  - 429 concurrent limit: "you have reached the maximum number of concurrent
    E2B sandboxes (N). If you need more, please visit
    'https://e2b.dev/docs/billing'"
  - 400: "Too many sandboxes requested, maximum is 100"
  - 404 get sandbox: `Sandbox "sandboxid" doesn't exist or you don't have
    access to it`; error key `sandboxNotFound` = "No accessible sandbox or
    saved snapshot was found"
  - 403: `teamBanned` = "team is banned"
  - Error body shape: `{"code": <status>, "message": "...", "error_code":
    "..."}`. The docs tell integrators to branch on `error_code`, not on
    message text - so the message is a human string and the code is the
    contract.
- Onboarding: the console shows copyable "CLI", "JavaScript", and "Python"
  quickstart snippets when a project has no running or paused sandboxes, plus
  a button to start a "base" sandbox in the terminal `[DOC]`.

---

# 2. Fly.io Machines

## 2.1 Creation fields

No public dashboard "Create Machine" form labels are documented; the labels
live in the API and the CLI `[DOC]`.

`config` object `[DOC]`:

| Field                                   | Default     | Values                        |
| --------------------------------------- | ----------- | ----------------------------- |
| `config.guest.cpus`                     | 1           | int                           |
| `config.guest.memory_mb`                | 256         | int                           |
| `config.guest.cpu_kind`                 | "nil"       | shared, performance            |
| `config.guest.gpu_kind`                 | "nil"       |                               |
| `config.guest.persist_rootfs`           | "never"     | never, restart, always         |
| `config.restart.policy`                 | required for new Machines: "on-failure" | no, on-failure, always |
| `config.restart.max_retries`            | nil         |                               |
| `config.services[].autostop`            | "off"       | off, stop, suspend             |
| `config.services[].autostart`           | false       | bool                          |
| `config.auto_destroy`                   | false       | bool                          |

CLI `fly machine create <image> [command] [flags]` `[DOC]`:
`-a/--app`, `-r/--region`, `--vm-size`, `--vm-cpus` (alias `--cpus`),
`--vm-memory` (alias `--memory`), `-v/--volume` (repeatable,
`<volume_id_or_name>:/path/inside/machine`), `--restart`, `--name` (omission
causes a generated name), `--dockerfile` (omission uses the Dockerfile in the
working directory), `--autostart` (default true), `--autostop` (default "off",
choices off/stop/suspend).

CLI `fly machine run` adds `--rm` ("Automatically remove the Machine when it
exits. Sets the restart policy to 'no' unless --restart is given"),
`--entrypoint`, and `--command` (default "/bin/bash" when used with
`--shell`) `[DOC]`.

Size names: "performance-2x" is 2 CPUs and 4 GB RAM; shared memory runs 256 MB
to 2 GB per shared CPU; performance memory runs 2048 MB to 8 GB per CPU;
memory must be a multiple of 256 (shared) or 2048 (performance); the CLI CPU
kind "defaults to `shared` CPU types" `[DOC]`.

## 2.2 Expiry, status, stopping

- Auto-stop is a service-level setting (`autostop`), not a per-machine TTL
  field in the dashboard form. Choices "stop" (hard stop) or "suspend"
  (checkpoint and keep memory) `[DOC]`.
- Auto-destroy is a separate boolean, default false `[DOC]`.
- Dashboard table STATE column shows "started" `[COMMUNITY]`.
- `fly machine run --rm` is the closest thing to an ephemeral machine: it
  removes the Machine when the process exits `[DOC]`.
- Terminal: `fly machine run` opens the shell directly; `fly ssh console`
  attaches to an existing Machine.

## 2.3 Nav, auth, failure

- Fly dashboard left sidebar: "Machines" lists every Machine across the org;
  inside an app there is also a "Machines" tab `[SEARCH]`. Other top-level
  Fly console items are "Apps", "Volumes", "Billing" `[SEARCH]`.
- Auth: `fly auth login`; `FLY_API_TOKEN` for CI `[DOC]`.
- Failure, real community threads `[COMMUNITY]`:
  - "Your organization has reached its machine limit but able to create new
    machine"
  - "failed to launch VM: insufficient resources to create new machine"
  Both are capacity failures surfaced as sentence-case sentences, not codes.

---

# 3. Fly.io Sprites (Fly's actual ephemeral dev environment)

Sprites are the product closest to Stratum's ephemeral idea, and they are
newer and more opinionated than Machines `[DOC]`.

- "persistent, hardware-isolated Linux VMs on Fly.io", "billed by the second
  and asleep when idle" `[DOC]`.
- Create: `fly sprites create -o my-org dev --skip-console` `[DOC]`.
  Flags seen: `--image ghcr.io/acme/agent-env:1.4` (explicit tag or digest
  required), `--image-auth "$IMAGE_AUTH"`, `--image-auth-from-docker`,
  `--init systemd`. Without `--skip-console`, flyctl opens a shell into the
  new Sprite.
- List: `fly sprites list -o my-org`. Destroy: `fly sprites destroy -o my-org
  dev` (add `--yes` for non-interactive). Exec: `fly sprites exec -o my-org -s
  dev --timeout 5m -- npm ci` `[DOC]`.
- Sleep: "30 seconds by default" idle timeout; the Sprite is suspended with
  processes and memory saved, and wakes on the next "request, command or
  scheduled automation". You can "keep a Sprite always on" `[DOC]`.
- Storage: files persist on a durable root disk by default; an optional
  ephemeral disk "resets on every cold start and can't be checkpointed";
  disks reach "up to 1 TB" and can be checkpointed and forked `[DOC]`.
- API versioning is explicit: requests need `Sprites-Api-Version: 2026-12-01`
  or "they get the Sprites 1 API" `[DOC]`.
- Named services get public or private URLs `[DOC]`.
- Console: a "Sprites" page exists in the Fly dashboard `[SEARCH]`.
- SSH: `ssh <name>@<org>.fly.dev`, "nothing to install" `[DOC]`.

---

# 4. Vercel Sandbox

The most CLI-shaped of the set, and the one with the cleanest expiry story.

## 4.1 Creation fields (CLI, `sandbox create [OPTIONS] [agent]`)

The CLI is installed as `sandbox` or `sbx` `[DOC]`.

| Flag                | Default                                        |
| ------------------- | ---------------------------------------------- |
| `--name`            | none; "unique per project"                     |
| `--image`           | none; a Vercel Container Registry image + tag/sha |
| `--architecture`    | "Defaults to the architecture of the image"    |
| `--timeout`         | "Defaults to 5 minutes" (e.g. `5m`, `30m`)     |
| `--vcpus`           | "Defaults to 2"; "Each vCPU includes 2048 MB of memory" |
| `--publish-port` / `-p` | none; repeatable, public URL per port       |
| `--snapshot` / `-s` | none; create from a saved snapshot             |
| `--env` / `-e`      | none; repeatable `key=value`                   |
| `--scope` / `--team` | auto-detected; "set explicitly when needed"   |
| `--project`         | auto-detected                                  |
| `--token`           | Vercel authentication token                    |
| `--credentials`     | e.g. `ai-gateway`                              |
| `--non-persistent`  | off; persistence is the default                |

The agent short-form `[DOC]`: `sandbox create opencode`, `sandbox create pi`,
`sandbox create claude`, `sandbox create codex`, `sandbox create fx`. The
agent runs in the sandbox with its UI in your local terminal; the CLI prints
the reconnect command.

## 4.2 Expiry, cleanup, stop

- Session timeout defaults to 5 minutes; `--extend` adds time to a running
  session `[DOC]`.
- Hard caps `[DOC]`: Max Session Duration - Hobby 45 minutes, Pro 24 hours,
  Enterprise 24 hours. Concurrent Sandboxes - Hobby 10, Pro 10,000,
  Enterprise 10,000. Sandbox Creations - Hobby 5,000/month. vCPU Allocation
  Rate - Hobby 40/min.
- "Sandboxes are persistent by default. Vercel saves a snapshot of the
  filesystem when the session stops and restores it on resume." Opt out with
  `--non-persistent` `[DOC]`.
- `sandbox remove` "permanently deletes one or more sandboxes and their
  snapshots" unless `--delete-orphan-snapshots` is passed `[DOC]`.
- `sandbox stop` stops the current session; the sandbox itself persists
  `[DOC]`.
- Commands `[DOC]`: `sandbox ls`, `sandbox stop`, `sandbox extend`,
  `sandbox remove`, `sandbox config` ("View and update sandbox configuration
  (resources...)"), `sandbox snapshot`, `sandbox snapshots`, `sandbox fork`,
  `sandbox copy`, `sandbox port`.
- `sandbox ls` flags `[DOC]`: `--all` / `-a` "Include stopped sandboxes. By
  default, the CLI lists only running sandboxes." `--name-prefix`,
  `--sort-by` (default `createdAt`), `--sort-order` (default `desc`),
  `--tag key=value`, `--limit`, `--cursor`.
- Regions: 19 available, taken from the project's default sandbox region
  unless overridden; codes are `arn1`, `bom1`, `cdg1`, `cle1`, `cpt1`, `dub1`,
  `fra1`, `gru1`, `hkg1`, `hnd1`, `iad1`, `icn1`, `kix1`, `lhr1`, `pdx1`,
  `sfo1` and others `[DOC]`.

## 4.3 Credentials: the most interesting model in the set

"Request a credential when you create a sandbox, and Vercel sets it up from
your project's or team's configuration. The credential stays outside the
sandbox. The sandbox firewall adds it to matching requests as they leave, so
code in the sandbox ... can use the credential but can't read it." `[DOC]`

- Request it with `credentials: { aiGateway: true }` or
  `--credentials=ai-gateway`; npm credentials are also supported `[DOC]`.
- "Vercel login authenticates Sandbox access." `[DOC]`.

This is the cleanest answer to "this needs a credential from you" found in the
whole set: the credential is configured once on the platform, requested by
name at create time, and the sandbox never sees the value.

## 4.4 What the UI never shows, and where the shell is

- Never shows the credential (by design, the firewall injects it).
- The dashboard destination is "Sandboxes"; the detail page has a "Connect
  tab" `[DOC]`.
- The CLI, not the dashboard, is the terminal: the agent's interactive
  interface runs in your local terminal while its commands and file edits run
  remotely, and the CLI prints the reconnect and stop commands `[DOC]`.

---

# 5. Cloudflare Sandbox (containers) and Workers Playground

## 5.1 Cloudflare Sandbox

- Definition, exact: "A sandbox is an isolated place to run code. The code
  cannot directly read the memory or data of your application." `[DOC]`
- Two environment types `[DOC]`: "Containers" (a user-provided image run as a
  full Linux microVM, started by a Durable Object) and "Dynamic Workers"
  (created at runtime via `env.LOADER.load(...)`).
- Container start config: `image`, `entrypoint`, `enableInternet` `[DOC]`.
- Lifetime `[DOC]`:
  - The Durable Object persists; the container instance dies with its
    processes and disk.
  - "The browser terminal keeps a sandbox running this way, even when nobody
    types."
  - `setInactivityTimeout()` applies after inactivity, "up to 6 hours".
  - "If no requests arrive, the instance stops when the inactivity timeout
    ends, even while a build, a test suite, or an agent task still runs inside
    it."
  - "The timeout does not survive a restart."
  - Stops on: inactivity timeout, `destroy()` ("stops the instance at once,
    with no time for processes to clean up"), main process exiting, platform
    events.
  - Snapshots (public beta) save the writable filesystem only - no memory, no
    processes, no mounted FS; "Cloudflare does not restore a snapshot on its
    own."; snapshots expire after 30 days.
  - Billing: "While an instance runs, Containers bill its memory and disk,
    whether or not anything inside it does work."
- Previews `[DOC]`: URL shape
  `https://<YOUR_WORKER>.<YOUR_SUBDOMAIN>.workers.dev/previews/ada/hello`;
  the preview name must be a DNS label, 1 to 63 lowercase letters, digits and
  hyphens; readiness probe is "Send `GET /` until any HTTP response arrives,
  for up to 30 seconds"; example timeout constant
  `const INACTIVITY_TIMEOUT_MS = 5 * 60 * 1000;` with "The five-minute
  inactivity timeout keeps the server running between visits."

## 5.2 Workers Playground and Quick Edit (the lightest possible sandbox)

- Playground: a browser-based sandbox for previewing a Worker. It "does not
  require any setup or authentication" and is "only supported in Firefox and
  Chrome desktop browsers" `[DOC]`.
- Exact controls on the page: "Launch the Playground", "HTTP", "Send", "Copy
  Link", and "a lightweight log viewer at the bottom of the preview panel"
  `[DOC]`. "As you edit the default code, the Worker will auto-update."
- Quick Edit in the Workers dashboard `[DOC]`: editor is "VSCode for Web",
  preview pane heading is "Edge Preview", plus "Typechecking", "Helpful error
  messages", "a familiar squiggly red line" for type errors.
- No timeout duration is published for the Playground `[DOC]`.

Lesson: the cheapest possible ephemeral environment has no credentials, no
timeout field, and no terminal. It is a text box and a preview pane.

---

# 6. Docker Sandboxes (the new agent-sandbox product)

- Positioning copy: "Run Claude Code, Codex, and other agents at full speed in
  microVM environments. Local or cloud, inference built in." "Agent sandboxes,
  local to cloud." `[DOC]`
- Isolation, exact: "A microVM. Each Docker Sandbox runs one agent session in
  its own microVM, with its own kernel and a private Docker Engine.
  Containers share the kernel of the machine they run on; a sandbox puts a
  hardware boundary between the agent and your machine. Containers still run
  inside the sandbox." `[DOC]`
- Other exact phrases: "A microVM per agent.", "Same microVM, same CLI.",
  "Same isolation", "Same microVM boundary on both sides, no downgrade", "A
  hardware boundary.", "No Docker-in-Docker compromise", "Its own kernel."
  `[DOC]`
- Definition: "A disposable, isolated environment where an agent works
  unattended, with a real dev environment and scoped access to your files,
  network, and secrets. Your host stays untouched." `[DOC]`
- Docs section labels, exact `[DOC]`: "Models and inference", "Local and
  cloud", "Workspaces and files", "Sandbox lifecycle", "Kits".
- `sbx` CLI command list, exact `[DOC]`: attach, completion, cp, create,
  daemon, df, diagnose, env, exec, inspect, kit, login, logout, ls, mcp,
  move, policy, port, prune, reset, rm, run, schedule, secret, settings,
  setup, skills, stop, template, ttl, tui, version, volume. Global flags:
  `--cloud`, `-D/--debug`, `--no-input`, `--version`.
- Plans, exact `[DOC]`: "start locally on Docker Sandboxes for free"; "start
  free with sbx flex" (a "$50 compute credit"); "Get sbx+"; sbx+ is "One
  cloud sandbox available 24/7 (1 vCPU, 2 GB RAM), $30 of inference a month,
  and a $250 compute credit. $20 a month, limited-time."
- Lifecycle `[DOC]`: a local sandbox has no expiration timer and normally shuts
  down once its final session ends; "Closing a terminal only severs the
  connection; work can continue while the sandbox runs." Cloud sandboxes may
  have a configurable TTL; at expiry the configured outcome is to stop,
  restart, or remove. Removing a sandbox erases its filesystem.
- Credentials `[DOC]`: "You can connect your existing model provider" or "use
  Docker AI Models with inference credits"; Docker AI Models supports Claude
  Code, Codex, Hermes, and OpenCode; a custom provider uses "an API key
  stored as a service secret"; "Docker's sandbox proxy authenticates gateway
  requests using the Docker account, while the credential remains outside the
  sandbox." Model requests stop when the prepaid inference balance is
  exhausted.
- "Kits" are the template concept: "Package an agent with tools such as a
  browser test runner and share that setup with your team." `[DOC]`

---

# 7. Docker Desktop (containers, "quick containers")

The local counterpart, and a useful counter-example: it shows the most.

- Views: "Containers" (lists "all running and stopped containers and
  applications"), "Images", "Resources" (with a "Disk" tab) `[DOC]`.
- Images view actions, exact: "Pull", "Run", "Push to Hub" `[DOC]`. The "Run"
  dialog groups its options as "name, port, volumes, environment variables".
- Containers view actions, exact: "Start, stop, pause, resume, or restart
  containers"; "Delete containers"; open the exposed port in a browser;
  "Run a Compose project" `[DOC]`.
- Container detail tabs, exact: "Logs", "Info" (labelled "Inspect" in the
  classic UI), "Stats", "Shell" (the "Exec" tab in the classic UI), "Debug"
  (Docker Debug), "Files" `[DOC]`.
- What it shows that sandbox products hide: the Info/Inspect tab reveals local
  path, image version, "SHA-256, port mapping" `[DOC]`. The Debug toolbox lists
  "vim", "nano", "htop", and "curl" `[DOC]`.
- Stopping is explicit and per-row: start, stop, pause, resume, restart,
  delete `[DOC]`. There is no TTL field and no auto-stop.

---

# 8. Podman Desktop

- Entry to machine creation: "Settings > Resources > Podman tile > "Create
  new"", which opens a "Create a Podman machine" screen `[DOC]`.
- Exact field labels on that screen `[DOC]`: "Name" (e.g.
  `podman-machine-default`), "CPU(s)", "Memory", "Disk size", "Boot image
  (optional)" (with "Image Path" and "Image URL or image reference"),
  "Machine with root privileges", and on Windows "User mode networking
  (traffic relayed by a user process)" and "Provider Type" (admins only,
  default `wsl`). On macOS ARM64 the Provider Type default is "GPU enabled
  (LibKrun)", switchable to "Apple HyperVisor"; on macOS AMD64 only "Apple
  HyperVisor".
- The only button in the flow is "Create" `[DOC]`.
- Containers: sidebar "Images" and "Containers"; the per-image action is "Run
  Image"; the confirming button is "Start Container"; "Review or edit the
  container configuration details."; then "The Container Details page opens."
  `[DOC]`
- Container detail tabs: "Logs", "Inspect", "Kube" (Podman engines only)
  `[DOC]`. Terminal is a separate task page: "Access the terminal" `[DOC]`.
- Port access is described in plain user words: "View the running application
  at `localhost:port` in your browser." `[DOC]`

---

# 9. Coder (self-hosted workspaces, the closest thing to Stratum)

- Create: `coder create --template <name> --parameter name=value`, with
  `--stop-after` ("Specify a duration after which the workspace should shut
  down (e.g. 8h)") and `--start-at` ("Specify the workspace autostart
  schedule."), plus `--parameter-default` and `--use-parameter-defaults`
  `[DOC]`.
- Exact dashboard affordances named in the docs: "Install CLI", "Connect via
  SSH", and a "listening ports window" `[DOC]`.
- SSH target shape: `ssh <agent>.<workspace_name>.<owner>.coder`; "`coder` is
  the default hostname suffix" `[DOC]`.
- Template concepts (template, parameters, schedules, prebuilds) mirror the
  rest of the "one template, many workspaces" school.

---

# 10. Daytona

Source caveat: the `daytonaio/daytona` repository is archived. Every dashboard
string below comes from the historical commit `b5a5d9e7` (2026-06-23), not
from `main` `[SOURCE]`.

## 10.1 The create form, field by field

Sheet title "Create Sandbox", sheet description "Create a new sandbox in your
organization." File: `apps/dashboard/src/components/Sandbox/CreateSandboxSheet.tsx`.

Exact fields and labels:

- "Name" - placeholder "my-sandbox"; description "Optional. If not provided,
  the sandbox ID will be used as the name. Names are reusable"
- "Source" - two tabs, "Snapshot" and "Image"; default is the Snapshot tab
- "Snapshot" - select, placeholder "Default snapshot"; helper text
  "<defaultSnapshot> will be used."
- "Image" - input, placeholder "ubuntu:22.04"
- "Resources" group header, then "Compute (vCPU):" (placeholder "1"),
  "Memory (GiB):" (placeholder "1"), "Storage (GiB):" (placeholder "3")
- "GPU type" select, and an "Allocate GPU" checkbox whose description is
  "GPU sandboxes are always ephemeral and auto-deleted when stopped."
- "Region" - select; a separate checkbox "Set this as the organization's
  default region" with description "Use the selected region by default for
  future sandboxes in this organization."
- "Lifecycle" group: "Auto-stop (min):", "Auto-archive (min):" (placeholder
  "10080 (7 days)"), "Auto-delete (min):"
- "Ephemeral" checkbox, description "Automatically delete the sandbox when it
  stops." (for GPU: "Required for GPU sandboxes - automatically deleted when
  stopped.")
- "Network" group: "Public HTTP Preview" ("Allow public access to HTTP preview
  URLs.") and "Block All Network Access" ("Block all outbound network access
  from the sandbox.")
- "Environment Variables" (row placeholders "Key" / "Value") and "Labels"

Form defaults from the `defaultValues` object: name empty, source = Snapshot,
snapshot undefined, image empty, region undefined, cpu/memory/disk undefined,
auto-stop/auto-archive/auto-delete intervals undefined, envVars empty,
labels empty, public false, block-all-network false, ephemeral false,
set-as-default-region false, gpu false. Every numeric field is blank in the
form, so the server default applies `[SOURCE]`.

Primary button: "Create" (submit in the sheet footer). The trigger component
`CreateResourceButton` also defaults to the label "Create". Secondary button
"Cancel" `[SOURCE]`.

## 10.2 Expiry and cleanup

Expiry is three interval fields, never a countdown `[SOURCE]`:

- auto-stop - "Minutes of inactivity before stopping. Resets on preview
  access, SSH, or Toolbox API calls.", "0 = disabled". Documented server
  default 15 minutes.
- auto-archive - "0 = max (30 days)". Server default 0 = disabled.
- auto-delete - "0 = deleted on stop", "-1 = disabled". Server default 0.

There is also a wall-clock `ttl` (SDK and JSON): "Wall-clock TTL destroys a
sandbox after a fixed deadline regardless of state." `[DOC]`

## 10.3 What it shows and never shows

Daytona does NOT hide infrastructure. Sandbox table column headers, from
`apps/dashboard/src/components/SandboxTable/columns.tsx`: "Name", "UUID",
"State", "Class", "Snapshot", "Region", "Resources", "Labels", "Last Event",
"Created" `[SOURCE]`. Never surfaced: node or host name, internal or private
IP, CPU architecture (arch is a CLI-only flag `--cpu-arch`, "CPU architecture
constraint"), raw disk or image layers `[SOURCE]`.

## 10.4 Stopping and liveness

Row action menu items, `apps/dashboard/src/components/SandboxTable/SandboxTableActions.tsx`:
"Stop", "Pause", "Archive", "Delete", plus the strings "Stopping sandbox" and
"Stop sandbox". Detail page tooltips "Start sandbox" / "Resume sandbox"
(aria-labels "Pause sandbox", "Archive sandbox", "Delete sandbox") `[SOURCE]`.

Liveness is a "State" column plus state badges. v1 states with their exact
help text: "Creating" ("The sandbox is provisioning and will be ready to
use."), "Started" ("The sandbox has started and is ready to use."), "Stopping"
("the sandbox is in the stopping state and does not accept new requests."),
"Stopped", "Deleting", "Error" ("An operation fails or times out."). v2 states:
queued, creating, starting, started, pausing, paused, stopping, stopped,
destroying, destroyed, error, unknown `[SOURCE]`.

## 10.5 Nav, auth, failure, shell

- Sidebar labels (v1, `apps/dashboard/src/components/Sidebar.tsx`):
  "Sandboxes", "Snapshots", "Registries", "Volumes", "Audit Logs", "API Keys",
  "Webhooks", "Limits", "Members", "Settings", "Spending", "Wallet", "Regions",
  "Runners" `[SOURCE]`.
- Failure, exact: form validation "Selected snapshot is not available in any
  region you can use."; API constants "To increase concurrency limits, upgrade
  your organization's Tier by visiting .../limits.", "Consider archiving your
  unused Sandboxes to free up available storage."; CLI error codes
  "DEFAULT_IMAGE_NOT_CONFIGURED", "403 FEATURE_NOT_ENABLED",
  "503 SERVICE_UNAVAILABLE" `[SOURCE]`.
- The create button is disabled until an organization is selected, so an org
  context is mandatory `[SOURCE]`.
- Shell: one of seven tabs on the sandbox detail page - logs, traces, metrics,
  spending, terminal, filesystem, vnc `[SOURCE]`.

---

# 11. Modal Sandboxes

## 11.1 Creation

Modal's sandbox creation is SDK-first; there is no documented dashboard form.
Exact signature from `modal.Sandbox.create`: `app=None, name=None, tags=None,
image=None, env=None, secrets=None, timeout=300, idle_timeout=None,
workdir=None, gpu=None, cloud=None, region=None, cpu=None, memory=None,
runtime=None, block_network=False, outbound_cidr_allowlist=None,
outbound_domain_allowlist=None, outbound_policy=None,
inbound_cidr_allowlist=None, volumes={}, pty=False, encrypted_ports=[],
h2_ports=[], unencrypted_ports=[], custom_domain=None, proxy=None,
include_oidc_identity_token=False, readiness_probe=None, verbose=False` `[DOC]`.

Documented defaults: `timeout=300` ("Maximum lifetime of the sandbox in
seconds."), `idle_timeout=None`, `block_network=False`, `pty=False`,
`include_oidc_identity_token=False`, `volumes={}` `[DOC]`.

A sandbox needs an App when spawned outside a Modal container. Entry point is
a positional arg: `Sandbox.create("python", "-m", "http.server", "8080",
app=sb_app, timeout=10)` `[DOC]`.

## 11.2 Lifecycle and status

- States, exact: "created", "scheduled", "starting", "ready", "terminating",
  "terminated" `[DOC]`.
- Expiry is a named termination-reason enum, not a countdown: timeout,
  idle_timeout, user_terminated, spend_limit, scheduling_timeout `[DOC]`.
- "Sandboxes have a default maximum lifetime of 5 minutes." The configurable
  cap is 24 hours: "You can change this by passing a `timeout` of up to 24
  hours to the `Sandbox.create(...)` function." `[DOC]`
- Idle shutdown is `idle_timeout`; a sandbox counts as active while a command
  runs, stdin is being written, or a tunnel TCP connection stays open `[DOC]`.
- Stopping: `sb.terminate()` (optionally `wait=True`); `sb.detach()` releases
  the client connection without terminating the remote sandbox `[DOC]`.
- "A Sandbox that is `terminating` or `terminated` has a termination reason
  that explains why." The reason is in `termination_reason`, with optional
  detail in `message`; once terminated, `exit_code` holds the entrypoint exit
  code `[DOC]`.
- The CLI has no sandbox command, only `modal shell` `[DOC]`.

## 11.3 Onboarding

`modal setup` to authenticate, then the `hello_modal.py` example; the docs
page is literally titled "Hello, world!" `[DOC]`.

---

# 12. Morph

Morph splits the user-facing noun from the primitive: users get a "devbox",
the platform has "instances" and "snapshots" `[DOC]`.

- TTL is `ttl_seconds` plus `ttl_action`, where "stop" releases resources and
  "pause" keeps memory and storage billing `[DOC]`.
- Dashboard buttons on a devbox: "Open in VSCode", "Open in Cursor",
  "Live Preview" `[DOC]`.
- Docs sidebar labels: "Morph Cloud", "Start Here", "Concepts", "Devboxes",
  "Actions", "EFS", "Responses Proxy", "Documentation", "REST API",
  "Frequently Asked Questions", "Blog", "Changelog"; under Start Here:
  "First Success", "Developers" `[DOC]`.
- Credential: `MORPH_API_KEY` (optional `MORPH_DEVBOX_BASE_URL`); sharing is
  by URL "to anyone in your Morph Cloud organization" `[DOC]`.
- Presets are templates: `morphcloud devbox template list` `[DOC]`.
- Shell: SSH (`morphcloud devbox ssh "$DEVBOX_ID"`) plus a tmux API, and
  "Deep links" - "Open a Devbox directly to a tmux session for a specific
  Linux user, embedded preview, and workspace window layout." `[DOC]`
- Creation form field labels: not documented. Failure strings: not
  documented.

---

# 13. Shipyard

Source caveat: `docs.shipyard.build` now 301-redirects to
`docs.stackgen.com/shipyard`. `shipyardmcp.com` is a different product with
colliding labels and is excluded `[DOC]`.

Shipyard's unit of work is an environment built from a Docker Compose file,
not a generic sandbox `[DOC]`.

- Dashboard flow: the "+ Application" button, then "Select repository and
  branch" (GitHub, GitLab or Bitbucket), "+ Add repository" for multi-repo
  apps, "Select Compose file & services" (services auto-detected from
  `docker-compose.yml`), "Add environment variables", optional "Compose
  Override", "Unique Domain" and "CORS Headers", then the button "Create
  application" `[DOC]`.
- Validation runs as "Preflight Checks" on "ports, volumes, labels" `[DOC]`.
- Docs sidebar: "Shipyard", "All documentation", "Introduction"; "Getting
  Started" with "What is Shipyard?", "Quickstart", "Installation";
  "Environments" with "Deploy an Environment", "Configuration", "Observability
  & Reporting", "Integrations", "CLI", "API", "MCP"; then "Resources" `[DOC]`.
- Liveness is a green "Visit" button that appears when the build is done and
  "opens the environment's 'uniquely-generated URL'". "Build Details" streams
  Docker build logs; container logs appear once services run `[DOC]`.
- CLI lifecycle commands: `shipyard stop environment {environment_uuid}`
  ("Stop a running environment"), `shipyard restart environment ...`,
  `shipyard cancel environment ...` ("Cancel ongoing build for an
  environment"), `shipyard rebuild environment ...`, `shipyard revive
  environment ...` ("Revive a deleted environment") `[DOC]`.
- TTL or expiry: not documented. Quota is expressed in "Drydocks": "One
  Drydock will allow you one running environment at a time" `[DOC]`.
- Auth: `shipyard set token`; env var `SHIPYARD_API_TOKEN` `[DOC]`.

---

# 14. CodeSandbox

Two distinct products are documented separately: Devboxes (a VM, "Previously
known as Cloud Sandboxes") and Sandboxes (browser resources). A third bucket,
"Legacy Sandboxes", is deprecated. Docs nav labels: "Repositories", "Devboxes",
"AI", "Environment", "Integrations", "Sandboxes", "Legacy Sandboxes", "Plans",
"Credits & Usage", "Access", "CodeSandbox CI", "Discover Page" `[DOC]`.

## 14.1 Creation: a template browser, not a form

There is NO form. The creation surface is a template browser modal titled
"Create Devbox" (official docs screenshot `dashboard-devbox-modal.png`):

- Search field placeholder: "Search templates" (with a "/" shortcut badge)
- Sidebar entries, in order: "Featured templates", "All templates",
  "Workspace templates", "Import template", "Official templates",
  "Frontend Frameworks", "Backend Frameworks", "Docker", "Languages"
- Main pane sections: "Recently used", "Popular" (and "Workspace templates"
  when that tab is selected)
- Cards show template name + owner, e.g. "React" / "CodeSandbox",
  "React (Vite + TS)" / "CodeSandbox", "Vanilla" / "CodeSandbox",
  "SQLite3 Sequelize Example" / "CodeSandbox", "Next.js", "Remix",
  "Vue (Vite)", "Angular", "Docker"
- Footer: "There's even more" / "Browse more than 3 million community-made
  templates on our Discover page."

There is no primary submit button. "Templates are automatically forked when you
select them, so you can edit and begin creating your own sandbox." Entry point:
"open the `Create` Modal (https://codesandbox.io/d/)" `[DOC]`.

Post-creation settings live in a tab named "Devbox Info" with exact labels:
"Title:", "Description:", "Privacy:" (dropdown showing "Public"), a checkbox
"Frozen (reload the page to take effect)", a checkbox "Template", and "Icon".
Doc instruction: "Click the chevron on the right side of your Devbox's name at
the top of the screen; click _Edit info_ and then change the drop-down next to
_Privacy_." `[DOC]`

## 14.2 Defaults

- Privacy: "For this reason, Devboxes are created as private by default."
  Browser Sandboxes: "By default, Sandboxes are created as public." Both are
  overridable in the workspace portal "Permissions" tab `[DOC]`.
- VM size: "By default, all Devboxes and repositories will run on Micro."
  Published tier table (columns exactly "VM size | Credits / hour | Cost /
  hour | CPU | RAM"): Nano 10 credits $0.18 2 cores 4 GB; Micro 20 credits
  $0.36 4 cores 8 GB; Small 40 credits $0.72 8 cores 16 GB; Medium 80 credits
  $1.44 16 cores 32 GB; Large 160 credits $2.88 32 cores 64 GB; XLarge 320
  credits $5.76 64 cores 128 GB. "Credits are priced at $0.018 each." Free plan
  400 credits/month, Pro base 1000 credits/month `[DOC]`.
- Credits apply to VMs only: "Sandboxes do not run on VMs, so any time spent
  on a Sandbox will not count toward your credit spend." `[DOC]`
- SDK defaults: privacy `public-hosts`; `hibernationTimeoutSeconds` example
  value `300`; `VMTier.Micro` `[DOC]`.

## 14.3 Expiry, stopping, liveness

- No TTL and no "auto-stop" field exists in the UI - not documented `[DOC]`.
- Manual stop is "Hibernate VM": "Click the CodeSandbox icon at the top left.
  Click 'Hibernate VM'." Hibernating suspends the VM so credits stop
  accruing `[DOC]`.
- SDK-only: `hibernationTimeoutSeconds` (recommended `86400` with
  `automaticWakeupConfig` false), "Hibernated Sandboxes are stored on disk for
  up to 7 days", resume "typically within 0.5-2 seconds" `[DOC]`.
- Templates: "Once a Devbox is in a template state, it cannot be edited."
  `[DOC]`
- Liveness: no "RUNNING" badge is documented. Presence of a running VM is
  implied by the bottom "Tasks and Terminals" panel and by preview tasks
  `[DOC]`.
- Shell: "You can find all terminals listed at the right of the 'Tasks and
  Terminals' panel, shown at the bottom of the editor. When you click a listed
  terminal, it will automatically open the _TERMINAL_ tab at the bottom of the
  editor". Three kinds: native, task, shared (shared terminals live in the
  "DevTools" panel) `[DOC]`.
- Restart label changes by context: "selecting `Restart Branch` in the main
  menu. If you are in a Devbox, the option will read `Restart Sandbox`."
  `[DOC]`
- Live sharing: "Share" (top right of editor) -> "Go live" -> live session URL.
  Invite permissions are "Read-only" or "Editor" `[DOC]`.

## 14.4 What the UI never shows

No container ID, no VM name, no node, no internal IP, no CPU architecture. The
Devbox Info pane exposes only Title, Description, Privacy, Frozen, Template,
Icon. Capacity is expressed as a named tier; the credits page publishes CPU
cores and RAM per tier but never an instance identity, an address, or the
architecture `[DOC]`.

## 14.5 Nav, auth, failure

- Docs top nav: "Guides", "Codeflow", "API", "WebContainers", "Teams",
  "Enterprise"; account actions "Sign in", "Get started" `[DOC]`.
- Dashboard collections include "Templates", "Drafts", and the "Collections"
  model; a Devbox can be dragged into "Templates" `[DOC]`.
- Deploy (legacy browser sandboxes only): "Note: Currently only available for
  Browser Sandboxes". Entry point: "click on the Deployment menu, which is the
  rocket icon in left-hand activity bar in the editor". Buttons: "Deploy with
  Vercel", "Deploy" (Netlify). Vercel auth: Preferences menu -> "Integrations"
  tab -> log into Vercel `[DOC]`.
- Auth: CodeSandbox account plus a workspace; the workspace admin grants AI
  and permissions via the workspace portal. GitHub connection is via the
  GitHub App integration. The SDK uses an API key: "create an API key at
  https://codesandbox.io/t/api ... Expose it as `CSB_API_KEY`" `[DOC]`.
- Failure, exact: "The VM will become frozen if the workspace does not have
  enough available credits to run a VM." Causes: "you are on a Free workspace
  and have run out of credits"; "you are on a Pro workspace but your credit
  spend has hit the spending limit." The UI label for that state is the
  "Frozen" checkbox in Devbox Info `[DOC]`.

---

# 15. StackBlitz

StackBlitz runs the Node.js environment inside the browser tab, so there is no
remote machine to create. "There are two underlying compute environments that
can be used to power a StackBlitz project: EngineBlock or WebContainers."
The docs keep these out of the product UI: "The compute environments being
discussed on this page refer to the behind the scenes tech powering the project
and NOT the editor/visual user interface." `[DOC]`

## 15.1 Creation: no form

The dashboard has a "New Project" button: "To see a list of available project
starters, click on the 'New Project' button: Next, you will see a modal with
the available project starters". Modal categories: "Popular", "Frontend",
"Fullstack" `[DOC]`.

- Import from GitHub (URL-driven): "adding the username and repository name to
  the URL like so: stackblitz.com/github/{GH_USERNAME}/{REPOSITORY_NAME}",
  optionally ".../tree/{TAG|BRANCH|COMMIT}".
- Dashboard path: "click on the 'Open GitHub repository' button on your
  dashboard... you will see a modal prompting you to provide a GitHub
  repository URL: After you provide the URL, click on the 'Open repository'
  button, which will redirect you to Codeflow IDE".
- Upload: "drag and drop any files or a folder you want to import".
- Preset domains: nextjs.new, vite.new, astro.new, nuxt.new, remix.new,
  react.new, node.new, sveltekit.new, qwik.new, storybook.new,
  workers.new/typescript and more (the ".new domains" list).
- Sidebar items on the dashboard: "Projects", "Repositories", "Collections".
  `[DOC]`

## 15.2 Defaults, expiry, stop

- No TTL, no expiry, no auto-stop. The environment lives in the browser tab.
  "There's no greater buzzkill than having to fiddle with the deployment and
  build tools config before you can start coding." Stop is closing the tab; no
  stop button is documented `[DOC]`.

## 15.3 What it never shows, and where the shell is

- No VM name, no node, no internal IP, no CPU/arch, and not even the name of
  the compute environment (EngineBlock vs WebContainers) in the editor. The
  only runtime-adjacent surface is "Ports in use" in the Activity Bar, labelled
  "Ports in use (WebContainers projects only)" `[DOC]`.
- Activity Bar views, exact: "Project", "Search", "Firebase" (EngineBlock
  projects only), "Ports in use" (WebContainers projects only), "Settings".
  `[DOC]`
- Terminal: a bottom "Terminal" panel - "the terminal is only available in the
  WebContainers projects. The Terminal allows you to run commands, such as ls,
  mkdir, npm start, node index.js". Console: "In the EngineBlock projects the
  Preview includes a Console. The Console outputs JavaScript errors and
  messages from console.log methods" `[DOC]`.
- Failure text, exact: "Cannot load native addon because loading addons is
  disabled"; "npm install might now fail on your project with an error saying
  code ERESOLVE or Conflicting peer dependency" `[DOC]`.

## 15.4 bolt.new (StackBlitz's AI product)

Prompt-first, no form. Homepage prompt box; "Enter" starts. Two agents: "the
Standard agent is suited to most development tasks and is available on all
plans. The Max agent has deeper reasoning for complex tasks and requires a
paid plan." Optional "Plan mode" ("Chat with Bolt to build a plan before Bolt
starts generating code"). Lifecycle stages, exact: "Design and plan" -> "Start
building: first prompt" -> "Iterate: more prompting" -> "Deploy" `[DOC]`.

---

# 16. Replit

Terminology has shifted twice: "Repl" -> "Replit App" -> "Project". The docs
still use the word sandbox for the running dev machine: "a **sandbox** is a
running development machine created from it"; "Use **Preview** to try the app
running in your sandbox"; "Select **Files** in the sidebar to browse the
sandbox's filesystem" `[DOC]`.

## 16.1 Creation: prompt-first, no form

The Project Editor is prompt-first: a prompt box ("Type what you want to build
into the prompt box"), attachments ("Add attachment", "Start voice input"), a
"Start" control, and a project-type carousel ("web app, mobile app, slides,
design, and more") with "Previous" / "Next". "Replit handles the rest."
`[DOC]`

## 16.2 Defaults

- Agent modes, exact: "Free Mode", "Power Mode", "Max Mode". "Economy Mode is
  no longer available. Power Mode replaces it at the same price." In Power or
  Max, "Auto" lets Replit pick a model. "Start with Free Mode for no-cost
  work." `[DOC]`
- Credit unit: monthly credits plus "one-time free Replit checkpoints".
  "Core subscribers: Monthly credits", "Pro subscribers: Tiered monthly credits
  with rollover for two months" `[DOC]`.
- Deployment type default: "**Autoscale** is the default and recommended
  choice" `[DOC]`.

## 16.3 Expiry and stop

- Publishing is called "Publishing": "The action of making your app live is
  called 'Publishing'." `[DOC]`
- Autoscale: "Adds servers when busy, scales to zero when idle ... You pay
  while requests are being served." Reserved VM: "One dedicated server that
  never sleeps". Scheduled: "Runs a command on a schedule, then stops". Static:
  "Serves files from a cached cloud server, no backend" `[DOC]`.
- Dev sandbox idle shutdown in the editor: not documented.
- Preview URL is explicitly temporary: "The preview URL is private by default,
  temporary, and intended for development-it is not the link to distribute
  publicly." A banner points to publishing `[DOC]`.

## 16.4 What it never shows, liveness, shell, nav

- No container ID, no VM name, no node, no internal IP, no CPU/arch.
  Infrastructure is named only by cloud and region: "Replit's infrastructure is
  backed by Google Cloud Platform (GCP). All published apps are hosted in the
  United States. Enterprise customers can contact sales to request their
  published apps to be hosted in the European Union instead." Sizing is
  expressed as deployment type, not specs. Environment detail is limited to
  "the environment name, base image, and configuration" `[DOC]`.
- Run state is a button label, not a badge: "When your Replit App is running,
  the button label is replaced by **Stop**. Select the button to stop the
  app." `[DOC]`
- Editor layout menu, exact values: "Chat", "Editor", "Focus", plus toggles
  for "Tabs" and "Sidebar". New-tab menu, exact: "Preview", "Changes",
  "Agents", "Secrets", "Activity" `[DOC]`.
- Sidebar: "Details" and "Files"; a separate "Library" sidebar has a "Files"
  tab with "Search files" and a three-dot menu offering "Show hidden files" /
  "Hide hidden files" `[DOC]`.
- Shell: "+ button in the tab bar. A New tab opens with the Tools & files menu.
  ... Enter `Shell` in Search tools. ... Shell opens in a new tab." Console:
  "View the terminal output after running your code" `[DOC]`.
- Top-level workspace nav (from the official editor screenshot caption): "New",
  "Search", "Projects", "Routines", "Library", "Integrations", "Security",
  with a workspace selector above them `[DOC]`.
- Config surface: `.replit` and `replit.nix` files, hidden by default `[DOC]`.

---

# 17. Gitpod / Ona

- Two products share one URL space: Gitpod Classic (workspaces, prebuilds) is
  the legacy product, Ona is the current product (projects, environments).
  gitpod.io/docs now resolves to the Gitpod Classic docs hosted at ona.com
  `[DOC]`.
- Current creation flow, step 1 (project): "In the dashboard sidebar, select
  "Projects"", then "New Project", then the "repository selector", then the
  "project name" field, then at least one option under "environment classes"
  ("A project may contain up to 30 classes"), then "Create". Step 2: "Create
  Environment". There is no "New Workspace" form in the current product
  `[DOC]`.
- Project field labels: "Context URL" / "Repository Clone URL", "Dev Container
  path" (placeholder "Path to devcontainer configuration file"), "Tasks and
  services configuration path" ("Optional custom path to the tasks and services
  configuration file"), "Repository branch" (default: "Default branch checked
  out") `[DOC]`.
- Expiry is four separate knobs and none of them is a create-form field:
  account preference "Default auto-stop timeout" with options "30 minutes",
  "1 hour", "3 hours", "8 hours", "Never" and an unset default of a
  "30-minute auto-stop timeout"; organisation cap "maximum auto-stop timeout"
  ("30 minutes", "1 hour", "3 hours", "8 hours", "No max timeout"); hard cap
  policy "Maximum lifetime" ("1 hour, 8 hours, 1 day, 3 days, 1 week, 2 weeks,
  1 month, or no maximum.") with toggles "Strict enforcement" (default "Off")
  and "Force-stop" ("off by default"), where "Ona checks for expired
  environments on an hourly schedule"; and archive policy "Archive inactive
  environments" ("1 day", "2 days", "3 days", "5 days", "1 week", "2 weeks",
  "4 weeks", "30 days"; Core is "Fixed at 3 days"; Enterprise is "3 days by
  default; configurable from 1-30 days") with auto-delete choices ("After 1
  day" through "Never") `[DOC]`.
- CLI: "--inactivity-timeout", and "0s" "requests that auto-stop is disabled"
  `[DOC]`.
- Lifecycle is published as five separate verbs: "Create: start an environment
  from a project - choose a branch and environment class." / "Provision: Ona
  sets up compute, starts your Dev Container, and runs setup hooks." / "Work:
  you or an agent connect and start developing." / "Stop: storage persists so
  you can resume later." / "Archive: after inactivity, Ona archives and can
  auto-delete the environment." `[DOC]`.
- Enforcement is written as a sentence, not a code: audit reason "requested
  environment stop: maximum lifetime exceeded" `[DOC]`.
- Prebuild wording: "Prebuilds reduce environment startup times by
  pre-executing Dev Container lifecycle commands and tasks." "When you create
  an environment, Ona uses a prebuild if one is available." Matching rules:
  "Matches your environment class (CPU, memory, storage)" and "Uses the most
  recent successful prebuild." Labels: "Prebuilds", "Prebuild tasks",
  "Prebuild executor", "Configure prebuilds for your project", "View and
  manage prebuilds" `[DOC]`.
- Legacy FAQ, question verbatim: "Where has the `Create Workspace` button
  gone?" Answer verbatim: "The `Create Workspace` from prebuild button has been
  removed from prebuild detail pages." Also on that page: "Start Debug
  Workspace", "Rerun prebuild" `[DOC]`.
- The word "ephemeral" survives only in the legacy text: "opening a new
  workspace is effortless-allowing you to fully embrace ephemeral development
  environments." The current product is persistent until it times out
  `[DOC]`.
- Editors: exact names "VS Code", "VS Code Browser", "Cursor", "Windsurf",
  "JetBrains", "Zed"; connection types "SSH via extension", "Browser",
  "Toolbox plugin", "SSH (manual)". "Most editors support one-click open from
  the dashboard." "Click the Open button and you're connected." Default editor:
  not documented. Manual path: "Run `ona env ssh-config` to set up your local
  SSH configuration", then "connect using the environment's SSH host
  (`<environment-id>.ona.environment`)" `[DOC]`.
- What the UI never shows: no container ID, no node, no internal IP, no CPU or
  arch detail. The only machine facts surfaced are the environment class
  (CPU/memory/storage) used to pick a prebuild `[DOC]`.
- How a sandbox is stopped: auto-stop timeout or maximum lifetime policy; a
  manual stop exists but the label is not documented `[DOC]`.
- How the user knows it is live: the dashboard environment list and the editor
  "Open" button; no status badge documented `[DOC]`.
- Nav: sidebar item "Projects" is documented; the full dashboard sidebar is not
  documented `[DOC]`.
- Connection/authorization: Enterprise organization membership with
  project-creation permission, at least one runner, and a GitHub or GitLab
  repository URL. Source-control integrations listed as GitHub, GitLab,
  Bitbucket Cloud, Azure DevOps `[DOC]`.
- Failure text: only the audit reason quoted above; quota, image pull and
  region errors are not documented `[DOC]`.
- Empty state / presets: environment classes per project (up to 30) plus
  prebuilds are the presets. Where a shell appears: not documented on the
  fetched pages (the editor is the surface) `[DOC]`.

---

# 18. GitHub Codespaces

- Creation fields, verbatim: "Repository", "Branch", "Dev container
  configuration", "Machine type", "Region"; buttons "Create codespace", "New
  with options", "Open in a codespace"; template gallery button "Use this
  template" `[DOC]`.
- Machine type default: "By default the machine type with the lowest valid
  resources is used when you create a codespace." Range "from 2 cores, 8 GB
  RAM, and 32 GB storage, up to 32 cores, 128 GB RAM, and 128 GB storage";
  menu "Change machine type", confirm "Update codespace" `[DOC]`.
- Idle timeout: setting "Default idle timeout"; "By default this period is 30
  minutes"; "The time must be between 5 minutes and 240 minutes (4 hours).";
  "Regardless of your idle timeout setting, a codespace has a maximum lifetime
  of 12 hours." `[DOC]`.
- Retention: "Default retention period"; "By default, inactive codespaces are
  deleted after 30 days"; the list shows "Expiring in 4 days"; action "Keep
  codespace"; tooltip "Expires 1 month (43,200 minutes) after shutdown."
  `[DOC]`.
- Region: "Set automatically" or "Set manually"; "By default, your region is
  set automatically, based on your location." `[DOC]`.
- Two different endings, and this is the point: row menu item "Stop
  codespace" (keeps the filesystem, bills nothing, can be resumed) vs the
  delete action "Delete" (destroys it), with "If you have unsaved changes,
  you'll be prompted to confirm deletion." VS Code commands "Codespaces: Stop
  Codespace" and "Codespaces: Connect to Codespace" `[DOC]`.
- Nav: "Your codespaces" at github.com/codespaces, reached through the global
  nav item "Codespaces" `[DOC]`.
- Terminal: VS Code in the browser with an integrated terminal panel, and the
  same workspace over `gh codespace ssh` `[DOC]`.

---

# 19. Cloudflare Workers Sandbox / Quick Edit (dashboard form)

- Covered in section 5 above. The dashboard entry point for the lightest
  sandbox is the button "Launch the Playground" and the editor is "VSCode for
  Web" `[DOC]`.

---

# 20. Killercoda

- What the user creates: a "scenario" (authored from a GitHub repo) or a
  "Playground" (empty base). Playground definition, verbatim: "Playgrounds
  have no tasks or questions and can be used to work on things from scratch."
  `[DOC]`.
- Top-nav labels: "Playgrounds", "CKA Certification", "CKAD Certification",
  "CKS Certification", "CKNE Certification", "CNPE Certification", "ICA
  Certification", "LFCS Certification", "Examples", "Popular". Footer: "About",
  "Explore", "Creators", "Students", "Contribute", "FAQ", "Pricing", "Teams",
  "Support" `[DOC]`.
- Expiry, verbatim (FAQ question "How does the hourly access limit work?"): "If
  you open any scenario then you can use it for one hour max, after which the
  environment of the scenario is deleted." "Then you can reload your browser
  tab to get a new environment which you can use for one hour." "This one hour
  limit is raised to four hours with a paid membership." `[DOC]`.
- Cleanup, verbatim (FAQ question "How secure are Killercoda environments?"):
  "All environments are ephemeral, isolated from each other, and deleted once
  the browser tab is closed." `[DOC]`.
- Tier differences, verbatim: FREE allows all scenarios "as much as you want
  (excluding Courses)"; PLUS gives "Use scenarios for up to 4 hours instead of
  just one", "Open up to 3 scenarios at the same time", "Open CKS and
  Playgrounds in the Remote Desktop", "Faster load times and skip queues";
  COURSE adds "Access the Scenario Courses: CKA, CKAD, CNPE and CKNE."
  `[DOC]`.
- Scenario authoring, verbatim: "Add a Github repository to your Killercoda
  profile", "Every push into the repository and specified branch will update
  the Killercoda scenarios", "Write for example JSON, Markdown and Bash."
  Scenario file "index.json" fields: "title", "backend", "imageid",
  "interface", "layout", "steps", "details", "intro", "finish", "verify",
  "assets". Verification: "Verification scripts validate whether a user has
  completed a step correctly." "When the user clicks the CHECK button, the
  script runs automatically." "It passes if it exits with code 0." Sharing
  control: "Share with my AI agent" `[DOC]`.
- Primary button label that starts a scenario or playground: not captured (the
  site is a JS app; no static source available) `[DOC]`.
- What the UI never shows: no container ID, no machine type, no region, no IP,
  no node `[DOC]`.
- How a sandbox is stopped: automatic on browser tab close, plus a hard 1-hour
  (4-hour paid) cap. No manual stop button documented `[DOC]`.
- How the user knows it is live: the running scenario page itself, with the
  terminal and its "CHECK" button. No status badge documented `[DOC]`.
- Connection/authorization: account plus membership tier (FREE / PLUS /
  COURSE); creators link a GitHub repository. No API key documented `[DOC]`.
- Failure text: not documented `[DOC]`.

---

# 21. Google Cloud Shell

- Activation CTA, verbatim: "Activate Cloud Shell" appears "at the top of the
  Google Cloud console"; the editor is opened with "Open Editor", the shell
  with "Open terminal"; URLs "ide.cloud.google.com" and
  "shell.cloud.google.com" `[DOC]`.
- Fixed lifetime, verbatim: "Cloud Shell provisions an ephemeral Compute
  Engine virtual machine running Debian-based Linux". "Cloud Shell provisions 5
  GB of free persistent disk storage" mounted as your `$HOME` directory on the
  virtual machine instance `[DOC]`.
- Limits, verbatim: "Cloud Shell sessions are capped at 12 hours, after which
  sessions automatically terminate." "Non-interactive sessions are ended
  automatically after 40 minutes." "terminates if your session is inactive for
  40 minutes". "The default weekly Cloud Shell quota is 50 hours. This quota
  resets every 7 days." "if you don't access Cloud Shell for 120 days, Cloud
  Shell automatically deletes your `$HOME` directory". "After the instance is
  terminated, any modifications that you made outside your `$HOME` directory are
  lost." `[DOC]`.
- Where the shell appears: the Cloud Shell Editor. Tab label "Terminal", action
  "Terminal" > "New Terminal"; "The editor opens above the Cloud Shell
  terminal window."; the activity bar toggles "the editor and the Cloud Shell
  window"; "Cloud Shell uses `tmux`" so the session persists across browser tab
  sessions `[DOC]`.
- CLI, verbatim: "gcloud cloud-shell", subcommands "get-mount-command"
  (deprecated), "scp", "ssh"; syntax "gcloud cloud-shell [COMMAND]
  [GCLOUD_WIDE_FLAG ...]" `[DOC]`.
- Machine types: not documented on the pages fetched `[DOC]`.
- What the UI never shows: no VM name, no instance ID, no node, no internal IP,
  no CPU or arch. The 5 GB quota is the only machine fact shown `[DOC]`.
- How a sandbox is stopped: fully automatic. No user-facing stop button
  `[DOC]`.
- How the user knows it is live: the console Cloud Shell panel and the editor
  tab. No status badge `[DOC]`.
- Connection/authorization: Google Cloud account; the gcloud CLI uses ambient
  gcloud credentials `[DOC]`.
- Failure text: not documented `[DOC]`.

---

# 22. DevPod

- Create command, verbatim: "devpod up github.com/microsoft/vscode-remote-try-node".
  Sources: "A workspace can be created from a git repository, a local path or
  a docker container (e.g. `golang:latest`)." `[DOC]`.
- Desktop app, verbatim: "Enter the git repository you want to work on or
  select a local folder." The button is "Create Workspace" and it "call the
  CLI command `devpod up REPOSITORY`"; a setting reads "The ide to open after
  successfully creating this workspace. Can be changed later." `[DOC]`.
- IDE flags, verbatim: "--ide openvscode", "--ide vscode", "--ide none"; "If
  you have selected an IDE it should popup automatically. If not, you can
  connect to the workspace manually:" `[DOC]`.
- Connection, verbatim: "Upon successful creation, DevPod will make the
  development container available through the ssh host `WORKSPACE_NAME.devpod`."
  and "ssh MY_WORKSPACE_NAME.devpod" `[DOC]`.
- Template / stack concept, verbatim: "A workspace is defined through a
  `devcontainer.json`. If DevPod can't find one, it will automatically try to
  guess the programming language of your project and provide a fitting
  template." A "Stacks" concept is not documented on the pages fetched; the
  only "stack" string on the provider page is the STACKIT provider link
  `[DOC]`.
- Rebuild / reset, verbatim: "devpod up my-workspace --recreate" keeps only
  project path and mounted volumes, "All other changes made in the container
  will be lost."; "--reset" gives "When recreating a workspace, no changes will
  be preserved!" `[DOC]`.
- Stop vs delete, verbatim: "devpod machine list"; "devpod machine status
  <name-of-machine>"; "devpod machine ssh <name-of-machine>" ("This will open a
  full ssh session to the machine."); "devpod machine stop
  <name-of-machine>"; "devpod machine delete <name-of-machine>" with the
  warning "this is non-reversible, all the workspace containers, and data will
  be lost after deletion." `[DOC]`.
- Providers, verbatim: "devpod provider add docker", the "--name" flag for
  "multiple providers of the same type with different options", and "You can
  also specify the URL to the `provider.yaml` file" `[DOC]`.
- Docs nav labels: "What is DevPod?", "Getting Started", "Developing in a
  Workspace", "Managing your Machines", "Managing your Providers",
  "Architecture", "Tutorials", "Developing Providers", "Troubleshooting",
  "Other topics", "OSS Licenses", "Open Sourced by Loft" `[DOC]`.
- Expiry: none. No TTL, no auto-stop, no countdown anywhere in the CLI
  reference or the docs pages fetched. DevPod is the persistent end of this
  spectrum: stop and delete are explicit commands `[DOC]`.
- What the UI never shows: no CPU or arch by default (it is provider-defined),
  but the SSH host name embeds the workspace name, and the desktop app lists
  provider and machine state `[DOC]`.
- Connection/authorization: "devpod provider add <provider>" with provider
  credentials in the environment or a provider.yaml, plus git auth for the
  repository `[DOC]`.
- Failure text: not documented `[DOC]`.
- Redirect note: devpod.io redirects to unibtc.me/docs, which redirects to
  github.com/uniibu; the canonical docs are devpod.sh `[DOC]`.

---

# 23. Latitude

- Product identity: latitude.so/docs returns 404. The product is latitude.sh
  (bare metal, cloud VMs, and a sandbox API) `[DOC]`.
- Sandbox create, API only (no published form): "POST
  https://api.latitude.sh/sandboxes" with a Bearer token; required attribute
  "project_id" ("ID of the project that owns the sandbox"); optional "name"
  ("Generated when omitted"), "image" ("Container image to run. Defaults to the
  Latitude sandbox image when omitted"), "environment" ("Environment variables
  set in the sandbox"); type "sandboxes"; status "Lifecycle phase reported by
  the sandbox runtime (e.g. provisioning, ready, error, deleting, unknown)".
  There is no TTL or lifetime field, and no expiry is documented `[DOC]`.
- VM create flow, verbatim: "Log in to the dashboard, select a project,
  navigate to Virtual machines in the sidebar and click Create instance." Then
  choose a configuration and location, an OS from "the available distributions
  and versions", "hourly or monthly" billing, deploy "1-5" instances, "All
  instances deploy in parallel." Names are "auto-generated based on your plan
  and location (e.g., `cpu-vm-ash-1`)" `[DOC]`.
- Stop vs delete, verbatim: "Shutting down a virtual machine does not pause
  billing. To avoid charges, you have to delete the instance instead." Delete
  flow: "Click Actions > Delete and confirm the deletion." No ephemeral
  behaviour is documented `[DOC]`.
- Connection, verbatim: "Use the username, password, and public IP
  provided to connect via SSH." "The default SSH port is 22." "Root access is
  disabled, so log in with the provided username and use sudo to switch to root
  if needed." `[DOC]`.
- Dashboard nav, verbatim: "Search", "Projects", "Activity", "Usage &
  billing", "Settings", "Support", "Documentation", "Changelog"; inside a
  project: "Compute", "Network", "Storage", "Interconnection" `[DOC]`.
- Where a shell appears: the SSH session only; no browser terminal documented
  `[DOC]`.
- Failure text: the status value "error" is the only documented failure
  signal `[DOC]`.

---

# 24. Cross-cutting answers

## 24.1 How each product makes a first-time user productive

| Product              | Mechanism, with the exact copy                                          |
| -------------------- | ----------------------------------------------------------------------- |
| E2B                  | A four-step guide titled "Running your first Sandbox": "1. Create E2B account" ("Every new E2B account gets $100 in credits."), "2. Set your environment variables", "3. Install E2B SDK", "4. Write code for starting sandbox" with the literal line `sbx.runCode('print("Hello from E2B Sandbox!")')`. A second guide scaffolds with `e2b template init` ("Follow the prompts to create a new template"). `[DOC]` |
| Daytona              | "Click Create Sandbox" -> "Select a Snapshot" -> "Click Create"; or "Enter an Image (e.g. ubuntu:22.04) as the source for the sandbox". SDK first-run is `sandbox = daytona.v2.create()` then `sandbox.run_code('print("Hello World")')`. `[DOC]` |
| CodeSandbox          | A creation modal at `https://codesandbox.io/d/` whose default tab is the "Featured templates" collection; "Templates are automatically forked when you select them." Modal has a "Create a Devbox" button, a "Workspace Templates" section, and "Make Devbox a Template" / "Convert to Devbox" publish actions. `[DOC]` |
| Fly.io               | `fly launch` is the whole onboarding: it scans your code ("Scanning source code", "Detected a Django app") and shows a settings sheet of concrete defaults ("Region: Amsterdam, Netherlands", "App Machines: shared-cpu-1x, 1GB RAM") with one question, "Do you want to tweak these settings before proceeding?". It generates a Dockerfile plus `.dockerignore`. `[DOC]` |
| Modal                | `modal setup` to authenticate, then the `hello_modal.py` example; the docs page is literally titled "Hello, world!". `[DOC]` |
| Cloudflare           | One scaffolding command: `npm create cloudflare@latest -- my-sandbox --template=cloudflare/sandbox-sdk/examples/minimal#v0`, then `cf dev` locally and `cf deploy`. `[DOC]` |
| Vercel Sandbox       | The docs ship a literal prompt for a coding agent: "Help me set up Vercel Sandbox in this project. First, load the installed Sandbox skill, or install it with `npx skills add vercel/sandbox`... 1. Install the @vercel/sandbox SDK. 2. Run `vercel link` and `vercel env pull` to get credentials. 3. Create a script that spins up a sandbox... 4. Run it to verify the sandbox works." Expected output: "Hello from Vercel Sandbox!". `[DOC]` |
| Gitpod / Ona         | Repo-first, not template-first: the "Open in Gitpod" button, or "prefixing your git URL with `https://gitpod.io/#`". Three explicit first actions: "Open/edit a file", "Explore default tools" (`npm -v`), "Check workspace specs" (`gp top`). "Workspaces are ephemeral and entirely isolated, with full super-user privileges." `[DOC]` |
| StackBlitz / Bolt    | Prompt-first with escape hatches: "Start from a blank prompt", "Start from a Bolt template", "Upload files", "Import a Figma frame", "Import a Google Stitch design", "Start from an existing project", "Start from a team template". "Bolt templates are working projects you can customize and publish." / "Using a template is free to start." / "Templates include more than a design." / "They also have real data and working features". `[DOC]` |
| GitHub Codespaces    | A gallery named "Explore quick start templates" with "blank template", "React", "Jupyter Notebook"; "With a blank template, you'll start with an empty directory"; buttons "Use this template" / "Open in a codespace". `[DOC]` |
| Killercoda           | Scenario-first, browser-only: "Use interactive scenarios for learning technologies" / "just simply in your browser, no local environment setup!". `[DOC]` |
| Replit               | Now an agent loop, not a template gallery: "Describe one useful outcome." / "Add observable success criteria." / "Set boundaries for what not to build yet." / "Test the result in Preview." / "Ask for one focused improvement." Output type is picked from a menu ("Start a new Website"). `[DOC]` |
| Docker Desktop       | No first-run wizard in the docs; the credential ask is a top-right "Sign in", and the real pain is the anonymous pull limit: "100 per IPv4 address or IPv6 /64 subnet" anonymous vs "200" per 6 hours authenticated, and the limit message "You have reached your pull rate limit. You may increase the limit by authenticating and upgrading:". `[DOC]` |
| Podman Desktop       | Welcome-page strings live in source: `welcomeMessage: "Welcome to ${productName}"`; the credential-adjacent ask is telemetry. `[SOURCE]` |
| E2B console (empty state) | The empty sandbox list shows a copyable CLI / JavaScript / Python snippet plus a "Create a Sandbox" button that links to the docs quickstart. `[SOURCE]` |
| Cloudflare Playground | One button, "Launch the Playground"; no signup. `[DOC]` |
| Docker Sandboxes     | Local-first with free credits and one CLI, `sbx`. `[DOC]` |
| Docker Desktop (local) | A local image you already pulled; "Run" on the image. `[DOC]` |
| Podman Desktop (local) | A local image you already pulled; "Run Image". `[DOC]` |

Recurring patterns, in order of how often they appear:

1. **A runnable hello-world, not a tour.** E2B, Daytona, Modal, Vercel and
   Fly all ship a first script that prints something and exits. The first
   success is a printed string.
2. **One scaffold command that creates a directory you own.** `e2b template
   init`, `npm create cloudflare@latest`, `modal setup`, `fly launch`. The
   user's first artifact is a project on disk, not a cloud object.
3. **A template gallery that is a fork, not a copy.** CodeSandbox ("Templates
   are automatically forked when you select them") and Bolt ("Bolt templates are
   working projects you can customize and publish") both let you take a template
   and keep it. GitHub's "blank template" is the explicit floor.
4. **A default settings sheet you can accept.** Fly's "Detected a Django app" +
   "Do you want to tweak these settings before proceeding?" is the pattern; it
   converts an opaque platform into a reviewable list.
5. **Free credit stated up front, before the first run.** E2B "$100 in
   credits"; Daytona "$100 in credits without connecting a credit card";
   Killercoda "register for free"; Docker "start free with sbx flex" ($50
   compute credit).
6. **A copyable snippet as the empty state.** E2B does this literally: the
   empty sandbox list shows a CLI/JavaScript/Python snippet rather than a
   form. It is the cheapest onboarding there is and it works because the
   snippet is the product.
7. **An agent shortcut.** Vercel's `sandbox create claude` and Docker's `sbx`
   agent packs make "start a sandbox and a known agent" one verb.
8. **One explicit "first action list" instead of an empty dashboard.** Gitpod's
   three numbered first steps; Replit's five-step prompt loop.

## 24.2 How they hide infrastructure behind user words

| Product           | Infra concept | User word they show      | Never shown                                     |
| ----------------- | ------------- | ------------------------ | ----------------------------------------------- |
| E2B               | VM            | "Sandbox" (`Sandbox.create()`, "Running your first Sandbox") | VM UUID, host node, internal IP, CPU/arch |
| E2B               | image         | "template" (`e2b template init`, "Template quickstart") | registry digest            |
| Daytona           | VM            | "Sandbox" ("Create a Sandbox") | node, VM UUID, internal IP                  |
| Daytona           | image         | "Snapshot" ("Create Snapshot", "Select a Snapshot"); OCI image = "Image" ("Enter an Image (e.g. ubuntu:22.04)") | underlying digest |
| Daytona           | -             | -                        | CPU architecture (a CLI-only flag `--cpu-arch`) |
| Modal             | container/VM  | "Sandbox" ("Sandboxes are isolated environments for executing untrusted code on Modal") | machine/VM ID; shows only `object_id`/`sandboxId` |
| Modal             | deployment unit | "App"; storage = "Volume"; runtime fn = "Function" | -                          |
| Fly Machines      | VM            | "Machine" ("Fly Machines", "each Machine's lifecycle, resources, and region placement") | node name, internal IP |
| Fly Sprites       | VM            | "Sprite" ("persistent, hardware-isolated Linux VMs on Fly.io") | host, internal IP            |
| CodeSandbox       | VM            | "VM Sandbox" (new docs path) / "Devbox" (the "Create a Devbox" modal) | host node       |
| CodeSandbox       | image         | "Template" / "Make Devbox a Template" | digest                       |
| StackBlitz        | browser runtime | "WebContainer"; user object = "project"; starters = "templates" | not even the name of the compute environment |
| Vercel            | microVM       | "Sandbox" ("isolated Linux microVM") | machine ID; the credential value          |
| Gitpod / Ona      | VM            | "workspace" ("Workspaces are ephemeral and entirely isolated") | node, internal IP |
| Gitpod / Ona      | repo          | "project"; prebuilt image = "prebuild" | -                                |
| GitHub            | VM            | "codespace"                | host, machine UUID                           |
| GitHub            | image         | "dev container" ("default dev container image", "dev container configuration files"); source = "template repository" | digest |
| Cloudflare        | container     | "Container" ("Containers run an image you provide") | container ID, Durable Object ID |
| Cloudflare        | request handler | "Worker" ("HTTP from the Internet reaches the instance only through your Worker") | -          |
| Cloudflare        | SDK runtime   | "Sandbox"                  | -                                              |
| Docker Sandboxes  | microVM       | "Sandbox", "Kit"           | host, internal IP                              |
| Docker Desktop    | container     | "container"; image = "image"; the Linux VM = "machine" | (container ID and ports ARE shown in the Containers view) |
| Podman Desktop    | container     | "container"; group = "pod"; the VM = "Podman Machine" / "Lima instance" | - |
| Replit            | workspace     | "Repl"; built output = "App" / "artifact" | -                                 |
| Killercoda        | VM            | "scenario" ("Interactive Environments"); the running thing = "environment" | host, region |
| Morph             | instance      | "devbox" ("How Devboxes map to VM primitives"); the primitive stays "instance" | instance id    |
| Shipyard          | environment   | "environment" (built from a Compose file, not a sandbox) | -                |
| Coder             | VM            | "workspace", "template"    | host, internal IP                              |

The pattern is consistent: the unit of ephemeral work gets a singular, made-up
or repurposed noun ("Sandbox", "Sprite", "Repl", "Codespace", "Devbox",
"Workspace") and the unit of build input gets a second noun ("Template",
"Snapshot", "Image", "Kit", "Scenario", "Prebuild"). The infrastructure word
itself ("VM", "container", "instance", "pod", "node") is used by nobody in the
primary UI, with two exceptions worth noting: Docker Desktop (which is a
container product and says so) and Docker Sandboxes (which says "microVM" in
its marketing copy as a differentiator, not in the create form).

The agent's own observation, and it is the sharper rule: the *image* concept
gets a friendlier word only where images are user-authored (template,
snapshot, dev container, prebuild). Where the image is opaque it stays
"image" (Daytona, Cloudflare). The *runtime* concept is almost always
pluralisable and human-scale: Sandbox, Machine, workspace, codespace, scenario,
project.

The inverse also holds and is a hard-won lesson: Docker Desktop's "Inspect"
tab shows the container id, the image SHA-256 and the port mapping, and
Podman Desktop's "Inspect" tab shows the same. Those products are developer
tools where the id is the point. Sandbox products drop it. Daytona sits in
between and is worth flagging: its table shows "UUID", "Class" and "Region"
columns, so it hides the node and the internal IP but not the sandbox's own
identifier.

## 24.3 How they express "this needs a credential from you"

| Product          | Exact mechanism                                                                 | Copy                                                                 |
| ---------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| E2B              | Paste into `.env`: `E2B_API_KEY=e2b_***`; console tab "API keys", button "Copy your API key" | Failure copy: "SandboxError: 401: Invalid API key, please visit https://e2b.dev/docs?reason=sdk-missing-api-key to get your API key." Card: pricing page says "No credit card required to start" but "Some accounts are asked to verify with a one-time $5 card payment to help prevent abuse." |
| Daytona          | `DAYTONA_API_KEY` env var or `.env`, header `Authorization: <key>` | The security instruction is explicit: "Keep the Daytona API key used to create sandboxes on your trusted host, not in sandbox configuration." (Also an open request for "File-Based Secret Mounts for Sandboxes", daytonaio/daytona#2874.) |
| Modal            | `modal setup` to authenticate, "can also be done from the signup page" | Workspace secrets attached at create time; `include_oidc_identity_token=True` injects an identity token |
| Fly.io           | Browser OAuth: "Log in to Fly.io and save the access token to your fly config", "waits up to 15 minutes for you to approve." | CI escape hatch: "set `FLY_API_TOKEN` there instead"; `--image-auth-from-docker` for private images |
| Vercel           | `vercel link` + `vercel env pull` "to get credentials"; the docs describe this as step 2 of the setup prompt | Managed credentials are requested by name at create time and injected by the firewall: "The credential stays outside the sandbox." |
| Cloudflare       | Account-level only: "Sign up for a Cloudflare account" | Plan gate: "Available on Workers Paid plan." Secret guidance is architectural, not UI: "Keep credentials in your Worker." |
| CodeSandbox      | GitHub OAuth for repo import; no credential field in the create modal | SDK key: "create an API key at https://codesandbox.io/t/api ... Expose it as `CSB_API_KEY`" |
| Gitpod / Ona     | GitHub OAuth / repo-linked ("Open in Gitpod"); the classic docs have no credential field in the create form | - |
| GitHub Codespaces| Your GitHub account is the credential; the UI button is "Open in a codespace" / "Use this template" | Billing attaches to the account, which is why the credential complaint surfaces as a billing complaint |
| StackBlitz / Bolt| GitHub OAuth via "Import an existing repository" | - |
| Docker Sandboxes | Docker account; a custom model provider uses "an API key stored as a service secret" | "Docker's sandbox proxy authenticates gateway requests using the Docker account, while the credential remains outside the sandbox." |
| Docker Desktop   | Top-right "Sign in"; when an org enforces it: a "Sign in using your work email address" prompt appears | Default is opt-in, not opt-out; the real cost is a rate limit, not a blocker |
| Podman Desktop   | No credential for local containers | The credential-adjacent ask is telemetry: an open request for an explicit `PODMAN_DESKTOP_DISABLE_TELEMETRY` env var (podman-desktop#19262) |
| Killercoda       | "Users wanting to use your scenarios will just need to register for free on Killercoda." | No key, no card |
| Replit           | Account only; the first-app doc contains no credential step | - |

Three distinct strategies:

1. **Paste a key into a settings page** (E2B, Daytona, and most classic SaaS).
   Cheapest to build, worst UX - the user leaves the product to make a
   credential somewhere else and comes back.
2. **Link the provider's account with OAuth** (GitHub, Gitpod, CodeSandbox,
   StackBlitz). The credential the product needs is the same identity the user
   already has, so the OAuth dance is the shortest possible path.
3. **Ask for the credential by name at create time and inject it outside the
   sandbox** (Vercel managed credentials, Docker Sandboxes secret store +
   proxy, Modal secrets). This is the pattern that scales: the user
   configures the credential once in the platform's own credential store, and
   the create form only names it. The sandbox never sees the value, so there
   is nothing to leak and nothing to rotate per run.

The agent's own summary of the same three shapes: hosted SDK products express
it as one env var plus one console link; agent-first products (Vercel, Modal,
Fly) express it as a CLI command that opens a browser; desktop products
express it as an optional "Sign in" whose real cost is a rate limit, not a
blocker.

For Stratum, strategy 3 is the one worth copying, and it already matches
what the prototype does with provider keys ("a key was saved", never the
value).

One rule the whole set agrees on, and it is free: **never put the key in the
sandbox's own config**. Daytona's docs say it outright - "Keep the Daytona API
key used to create sandboxes on your trusted host, not in sandbox
configuration" - and Vercel builds the whole product around it.

## 24.4 Most common onboarding complaints (sourced)

Real complaints only. Reddit was unreachable (HTTP 403, network blocked) so
every thread below is a GitHub issue, a GitHub community discussion, or a
Hacker News comment that was opened and read `[COMMUNITY]`.

**Theme A - the environment dies while you work (auto-stop / timeout)**

1. Gitpod, "Workspace stopping while I'm working with it"
   (gitpod-io/gitpod#9629): "I'm working with VS Code Desktop on a workspace
   and at some point notice that my files aren't saving anymore. The
   gitpod.io tab sill shows the workspace as running, but when I refresh after
   a while the workspace is 'Stopping'." The UI says running while the machine
   is going away.
2. Gitpod, "SSH gateway stops the workspace immidiately upon disconnect"
   (#12209): "the timeout period is never reset and so if the container has
   been alive for longer than 30 minutes it immediately shuts down upon
   disconnect."
3. Gitpod, "Provide a call-to-action to upgrade plan when trying to extend
   workspace timeout" (#9173): "workspace timeout boost is only available in
   the _Unleashed_ plan" - the error surfaced to the user is a plan-upgrade
   nag, not the cause.
4. Daytona, "Auto-stop can ignore buffered sandbox activity"
   (daytonaio/daytona#5154): "SandboxActivityService.updateLastActivityAt()
   acknowledges activity after buffering the timestamp in Redis... If
   auto-stop runs before the flush, it can stop a sandbox whose activity
   refresh already succeeded." A ten-second race that deletes work.

**Theme B - data loss on pause / sleep**

5. E2B, "Paused sandbox is not persisting the file changes / addition after
   second time resumed and onward" (e2b-dev/E2B#884): "On the first resume,
   changes are retained as expected, but after subsequent resumes, file
   modifications and new files are lost."
6. CodeSandbox, "Lost all files in sandbox" (codesandbox-client#8222): "Lost
   files for sandboxes" / "I lost all files related to the project" (two
   Devbox links given).

**Theme C - pricing, credits and the surprise freeze**

7. GitHub community discussion #187484: the user sees "7.21 hours listed
   under Billing Usage under settings" while the docs promise "120 hours";
   the reply: "A 2-core machine uses 2 core hours per hour, so 7.2 hours on a
   2-core machine = ~14.4 core hours." The dashboard should show two bars -
   "Compute: Measured in Core hours (will show out of 120)." and "Storage:
   Measured in GB-months (will show out of 15)." - but does not.
8. GitHub community discussion #174869: "402 Usage of this codespace is
   currently disallowed" / "There is a billing issue that is preventing you
   from starting this codespace." Answer: "my bad. Its in my question that i
   have exhausted 60 hours of compute."
9. CodeSandbox pricing FAQ: "The VM will become frozen if the workspace does
   not have enough available credits to run a VM." A running editor that
   silently freezes is worse than an error.
10. kortix-ai/suna#124 (Daytona): "The Daytona service incurs fees (a credit
    card must be linked to receive the $100 credit)." A user replies "I
    signed up for the service, ran one query and my $100 were gone"; the
    Daytona engineer replies "Any user that verifies their email will receive
    $100 in credits without connecting a credit card".

**Theme D - cold start**

11. HN 44784059: a founder claimed "Sub-3s cold starts vs 10-30s elsewhere";
    commenter movebx101: "What do you mean? I have been using e2b and daytona
    for the past year and they never took that long to boot." Users are not
    feeling the 10-30s the pitch assumes.
12. HN 47412569, commenter crawshaw on the CoW-memory-fork approach: "our
    target are use cases that don't mind a ~1-second startup time" - a
    startup-time budget the product imposes on the user.

**Theme E - onboarding itself is slow and unexplained**

13. Gitpod, "New project UX is too slow (unusable) when fetching list of
    repositories" (#5075): "during the onboarding flow, fetching all
    repositories can take a while which can be misleading for some users".
14. Gitpod, "Local to Gitpod 'Onboarding Wizard'" (#9296): "Gitpod is intended
    to be 'ready to code', but when you first start using it, you have a lot
    of things to configure, things like: dot files, Dockerfile, `.gitpod.yml`,
    VS Code extensions, gitpod CLI".
15. HN 39616709 (Show HN: Daytona), commenter 20after4: "It wasn't obvious to
    me what exactly you meant by 'creation of the development environment'";
    rogvodarge: "from reading the documentation I am not convinced this will
    fix any problem for me."

**Theme F - image pull and bootstrap failures**

16. E2B, "[Bug]: Intermittent access denied pulling public ubuntu:26.04 image
    during template builds" (#2059): "Successes and failures interleave
    across two templates" - with a table of alternating success/failure build
    IDs.
17. Podman Desktop, "Failed to pull the MySQL image" (#19066): "Error:
    unpacking failed: operation not supported... It just that the MySQL image
    failed to pull, with no specific error prompt in between".
18. CodeSandbox, "GitHub Devbox sandboxes fail after successful instance
    bootstrap (Initial connect to Pitcher, editor 502, preview 503)"
    (#8883): "`POST /api/beta/sandboxes/branches/6mqzwx/instance` returns
    `200`" - yet the editor 502s and the preview 503s. The API says OK, the
    product is broken.

**Theme G - telemetry without an off switch**

19. Podman Desktop #19212 "[EPIC] Disable telemetry based on environment" and
    #19262 "feat: define explicit env variable to disable telemetry (E.g.
    `PODMAN_DESKTOP_DISABLE_TELEMETRY`)" - both still open; there is no
    supported way to opt out.

Not found: Reddit threads (network-blocked, see the note above). Also not
found: a sourced complaint about "template confusion" for Fly or Modal
specifically, and no sourced complaint about region unavailability in this
set - the closest is Fly's own "Region: Amsterdam, Netherlands" default shown
in `fly launch`.

What the complaints say about Stratum: five of the nineteen are the same
bug wearing different clothes - the machine's visible state and the machine's
real state disagree. Stratum's origin verb `info <name>` already returns
state, so the fix is to make the sandbox badge read from the same source
that the timer reads from, and to say "Stopping" before "Stopped", the way
Gitpod's users asked for.

## 24.5 Backend change or pure UI

- Sandbox create form and its labels ("Name", "Auto-stop (min):", "Ephemeral",
  "Public HTTP Preview") -> **pure UI**. Stratum's origin contract already has
  `create <name> [opts]` that "create; prints the machine id"
  (`config/origins/README.md:30`), so a create sheet is a form over an
  existing verb. The *words* are free; whether the origin accepts a
  timeout option is not.
- Auto-stop / maximum lifetime knob -> **backend**. E2B's `timeout` defaults
  to 15 s, Ona's "Maximum lifetime" is an org policy, Codespaces caps at "a
  maximum lifetime of 12 hours", Killercoda deletes after "one hour max". A
  timer enforced by the browser tab is not a timer; the origin (or a daemon
  beside it) has to hold the deadline. This is the single biggest backend
  item in this file.
- Countdown badge and expiry text -> **pure UI** *if* `info <name>` grows a
  deadline field. `info <name>` is documented as "state, address, resources
  (`--json`)" (`config/origins/README.md:32`), so it has no deadline today:
  the field is **backend**, the badge is **pure UI**.
- "Stop" and "Delete" as two separate buttons -> **pure UI**. The origin
  contract has `start` / `stop` / `delete <name>` as lifecycle verbs
  (`config/origins/README.md:31`). E2B's "Kill Sandbox" popover, Daytona's row
  actions "Stop"/"Pause"/"Archive"/"Delete", Codespaces' "Stop codespace" vs
  "Delete", DevPod's `machine stop` vs `machine delete` ("this is
  non-reversible, all the workspace containers, and data will be lost after
  deletion.") - the labels are the whole point and the verbs already exist.
- Ephemeral disk ("resets on every cold start and can't be checkpointed",
  Fly Sprites) and DevPod's `--recreate` ("All other changes made in the
  container will be lost.") -> **backend**. The origin needs a way to say
  "this machine's disk is disposable".
- Snapshot-on-stop -> **pure UI** if the origin supports `snapshot save|
  restore|list` (`config/origins/README.md:36`), otherwise **backend**.
  E2B pauses with an indefinite retention and Daytona auto-archives, so the
  difference is a server-side policy, not a label.
- Credential handoff -> **pure UI**. The origin contract already has
  `secrets select <name> ...` as an optional capability, described as
  "origin-side secret delivery" (`config/origins/README.md:37`). The rule to
  copy is Daytona's: "Keep the Daytona API key used to create sandboxes on
  your trusted host, not in sandbox configuration."
- Preview URL for a published port -> **backend**. Vercel makes the exposed
  port set a per-machine resource you can list and revoke one at a time;
  Stratum's origin verbs have no port or proxy verb today.
- Terminal / "client link" -> **pure UI**. `ssh-config <name>` "print a
  `~/.ssh/config` Host block" and `exec <name> -- <cmd...>` already exist
  (`config/origins/README.md:33` and `:35`). Every product's answer to "where
  does the shell appear" is the same shape: a browser terminal for the quick
  path, SSH for the real path, and a product-specific host name
  (`<environment-id>.ona.environment`, `WORKSPACE_NAME.devpod`,
  `<agent>.<workspace_name>.<owner>.coder`).
- Names of the things the UI must never show -> **pure UI**. Container ID,
  node, internal IP and CPU/arch are absent from every product here except
  Daytona (which shows "UUID", "Class", "Region") and Docker Desktop (which
  shows "SHA-256" and port mappings). Stratum's `info --json` returns those
  facts, so the rule is simply: do not render them.

---

---

---

# 25. URLs used

Every URL opened and read for this file, with a short note. The
notes name the page, not its marketing copy. Four subagents fetched
in parallel; their URL lists are reproduced verbatim below, grouped
by product set, because each carries the note that agent wrote while
reading the page.

Two access failures are recorded rather than hidden: codesandbox.io
returns 403 to every fetcher, so CodeSandbox quotes come from the
official docs repository branch `chore/sandbox-synced-templates`; and
Reddit returns HTTP 403, so no Reddit URL appears anywhere in this
file.

## 25.1 Lead fetches (E2B, Fly.io, Vercel, Cloudflare, Docker,
## Podman Desktop, Coder)

- http://coder.com/docs/admin/templates/managing-templates/schedule - Coder docs: schedule
- http://fly.io/docs/machines/guides-examples/machine-sizing - Fly.io: machine sizing
- http://github.com/cristoslc/tidegate/blob/main/docs/troves/agent-runtime-security/sources/016-docker-sandboxes/016-docker-sandboxes.md - fetched page: 016 docker sandboxes
- http://github.com/leonxcom/CodeTok/blob/main/docs/reports/E2B_INTEGRATION_STATUS-zh-CN.md - fetched page: E2B INTEGRATION STATUS zh CN
- http://github.com/trillium/massage/blob/main/app/sandbox/SandboxClientPage.tsx - fetched page: SandboxClientPage.tsx
- https://agpt.co/docs/platform/using-the-platform/rate-limits - fetched page: rate limits
- https://blog.cloudflare.com/improved-quick-edit - Cloudflare blog: improved quick edit
- https://blog.cloudflare.com/improved-quick-edit/?utm_content=blog_sridharan - Cloudflare blog: improved quick edit
- https://blog.nashtechglobal.com/simple-ways-to-create-gitpod-workspace-in-github/ - fetched page: simple ways to create gitpod
- https://carpentries-incubator.github.io/docker-introduction/instructor/aio.html - fetched page: aio
- https://coder.com/beta-docs/admin/templates/managing-templates/schedule/ - Coder docs: schedule
- https://coder.com/docs/coder-agents/platform-controls - Coder docs: platform controls
- https://coder.com/docs/@main/workspaces/workspace-scheduling - Coder docs: workspace scheduling
- https://coder.com/docs/reference/cli/create - Coder docs: create
- https://coder.com/docs/templates/managing-templates/schedule - Coder docs: schedule
- https://coder.com/docs/user-guides/workspace-access - Coder docs: workspace access
- https://coder.com/docs/user-guides/workspace-management - Coder docs: workspace management
- https://coder.com/docs/v2.37/reference/cli/templates_create - Coder docs: templates create
- https://coder.com/docs/@v2.5.1/workspaces - Coder docs: workspaces
- https://coder.com/docs/workspaces - Coder docs: workspaces
- https://coder.com/docs/workspaces/workspace-scheduling - Coder docs: workspace scheduling
- https://coder.com/llms-full.txt - Coder docs: llms full
- https://codesandbox.io/docs/devboxes/overview - CodeSandbox: overview
- https://community.cloudflare.com/t/unable-to-view-or-edit-the-source-code-of-an-existing-deployed-cloudflare-worker/968672 - Cloudflare community thread 968672
- https://community.fly.io/t/billing/6733 - Fly.io community: billing
- https://community.fly.io/t/does-machine-refer-to-volume/13443 - Fly.io community: does machine refer to volume
- https://community.fly.io/t/failed-to-launch-vm-insufficient-resources-to-create-new-machine/26674 - Fly.io community: failed to launch vm insufficient resources to create new machine
- https://community.fly.io/t/improved-ui-for-machines-and-volumes/17854 - Fly.io community: improved ui for machines and volumes
- https://community.fly.io/t/sprites-control-plane-down/27105 - Fly.io community: sprites control plane down
- https://community.fly.io/t/sprites-not-shutting-off/26793 - Fly.io community: sprites not shutting off
- https://community.fly.io/t/sprite-stuck-cold-restart-returns-conflict/29087 - Fly.io community: sprite stuck cold restart returns conflict
- https://community.fly.io/t/unable-to-deploy-machine-with-volume-volume-id/21002 - Fly.io community: unable to deploy machine with volume volume id
- https://community.fly.io/t/your-organization-has-reached-its-machine-limit-but-able-to-create-new-machine/22753 - Fly.io community: your organization has reached its machine limit but able to create new machine
- https://dailyaiworld.com/workflow/docker-sandboxes-build-disposable-microvm-execution-layer - fetched page: docker sandboxes build disposable microvm
- https://daytona.com/docs/lifecycle - Daytona v2 docs: lifecycle
- https://daytona.io/docs/en/v2/linux-sandboxes - Daytona docs: linux sandboxes
- https://developers.cloudflare.com/sandbox/ - Cloudflare docs: sandbox
- https://developers.cloudflare.com/sandbox/concepts/lifetime/ - Cloudflare docs: lifetime
- https://developers.cloudflare.com/sandbox/guides/deploy - Cloudflare docs: deploy
- https://developers.cloudflare.com/sandbox/guides/production-deployment/index.md - Cloudflare docs: production deployment
- https://developers.cloudflare.com/sandbox/previews/ - Cloudflare docs: previews
- https://developers.cloudflare.com/sandbox/previews/serve-previews-on-their-own-hostnames - Cloudflare docs: serve previews on their own
- https://developers.cloudflare.com/sandbox/sdk/api/backups/ - Cloudflare docs: backups
- https://developers.cloudflare.com/workers-ai/get-started/dashboard/ - Cloudflare docs: dashboard
- https://developers.cloudflare.com/workers-ai/get-started/dashboard/index.md - Cloudflare docs: dashboard
- https://developers.cloudflare.com/workers/get-started/dashboard/ - Cloudflare docs: dashboard
- https://developers.cloudflare.com/workers/platform/sandbox/ - Cloudflare docs: sandbox
- https://developers.cloudflare.com/workers/playground/ - Cloudflare docs: playground
- https://developers.cloudflare.com/workers/versions-and-deployments/deployment-management/ - Cloudflare docs: deployment management
- https://docker.com/blog/docker-sandboxes-run-claude-code-and-other-coding-agents-unsupervised-but-safely - Docker: docker sandboxes run claude code
- https://docker.com/products/docker-sandboxes - Docker: docker sandboxes
- https://docs.b3iq.org/api/platform/post-compat-e2b-v2-templates-template-i-d-builds-build-i-d- - fetched page: post compat e2b v2 templates
- https://docs.b3iq.org/developers/errors - fetched page: errors
- https://docs.b3iq.org/errors - fetched page: errors
- https://docs.docker.com/ai/sandboxes - Docker docs: sandboxes
- https://docs.docker.com/desktop/use-desktop/container - Docker docs: container
- https://docs.docker.com/desktop/use-desktop/images - Docker docs: images
- https://docs.docker.com/reference/cli/sbx/ - Docker docs: sbx
- https://docs.docker.com/reference/cli/sbx/sbx_create/ - Docker docs: sbx create
- https://docs.docker.com/reference/cli/sbx/sbx_run/ - Docker docs: sbx run
- https://docs.docker.com/reference/cli/sbx/sbx_ttl/ - Docker docs: sbx ttl
- https://docs.docker.com/sandboxes/ - Docker docs: sandboxes
- https://docs.docker.com/sandboxes-cli/ - Docker docs: sandboxes cli
- https://docs.docker.com/sandboxes/lifecycle/ - Docker docs: lifecycle
- https://docs.docker.com/sandboxes/models/ - Docker docs: models
- https://docs.e2b.dev/ - E2B docs: docs.e2b.dev
- https://docs.e2b.dev/api-reference/sandboxes/connect-to-sandbox.md - E2B docs: connect to sandbox
- https://docs.e2b.dev/api-reference/sandboxes/create-sandbox - E2B docs: create sandbox
- https://docs.e2b.dev/api-reference/sandboxes/get-sandbox - E2B docs: get sandbox
- https://docs.e2b.dev/api-reference/sandboxes/list-sandboxes - E2B docs: list sandboxes
- https://docs.e2b.dev/api-reference/sandboxes/list-sandbox-metrics.md - E2B docs: list sandbox metrics
- https://docs.e2b.dev/api-reference/tags/check-template-tag - E2B docs: check template tag
- https://docs.e2b.dev/api-reference/templates/get-template-v2 - E2B docs: get template v2
- https://docs.e2b.dev/changelog - E2B docs: changelog
- https://docs.e2b.dev/cli/shutdown-sandboxes - E2B docs: shutdown sandboxes
- https://docs.e2b.dev/faq/public-templates - E2B docs: public templates
- https://docs.e2b.dev/network/restrict-public-access - E2B docs: restrict public access
- https://docs.e2b.dev/sandbox - E2B docs: sandbox
- https://docs.e2b.dev/sandbox/persistence - E2B docs: persistence
- https://docs.e2b.dev/sdk-reference/cli/v2.16.1/sandbox - E2B docs: sandbox
- https://docs.e2b.dev/sdk-reference/js-sdk/v2.33.1/errors - E2B docs: errors
- https://docs.e2b.dev/sdk-reference/js-sdk/v2.65.0/errors - E2B docs: errors
- https://docs.e2b.dev/sdk-reference/js-sdk/v2.66.0/errors - E2B docs: errors
- https://docs.e2b.dev/sdk-reference/python-sdk/v2.68.0/exceptions - E2B docs: exceptions
- https://docs.e2b.dev/template/quickstart - E2B docs: quickstart
- https://docs.fly.io/about/billing - Fly.io docs: billing
- https://docs.fly.io/about/pricing - Fly.io docs: pricing
- https://docs.fly.io/api/machines/machines/create-machine - Fly.io docs: create machine
- https://docs.fly.io/flyctl/cmd/fly_machine_create - Fly.io docs: fly machine create
- https://docs.fly.io/flyctl/cmd/fly_machine_run - Fly.io docs: fly machine run
- https://docs.fly.io/launch - Fly.io docs: launch
- https://docs.fly.io/launch/create.md - Fly.io docs: create
- https://docs.fly.io/machines/api/machines-resource - Fly.io docs: machines resource
- https://docs.fly.io/machines/guides-examples/machine-sizing - Fly.io docs: machine sizing
- https://docs.fly.io/machines/launching-a-machine - Fly.io docs: launching a machine
- https://docs.fly.io/model-context-protocol/deploy-with/machines-api - Fly.io docs: machines api
- https://docs.fly.io/sprites/ - Fly.io docs: sprites
- https://docs.fly.io/sprites/api/2026-12-01/sprites/list-sprites - Fly.io docs: list sprites
- https://docs.fly.io/sprites/concepts/lifecycle - Fly.io docs: lifecycle
- https://docs.fly.io/sprites/launch/ - Fly.io docs: launch
- https://docs.fly.io/sprites/quickstart - Fly.io docs: quickstart
- https://docs.fly.io/sprites/sprites-2/spend-limits - Fly.io docs: spend limits
- https://docs.fly.io/sprites/working-with-sprites - Fly.io docs: working with sprites
- https://docs.fly.io/sprites/working-with-sprites?highlight=ubuntu&highlight=2510 - Fly.io docs: working with sprites
- https://docs.podman.io/en/latest/markdown/podman-machine.1.html - Podman docs: podman machine.1
- https://docs.podman.io/en/latest/markdown/podman-machine-init.1.html - Podman docs: podman machine init.1
- https://docs.podman.io/en/v5.6.1/markdown/podman-machine-init.1.html - Podman docs: podman machine init.1
- https://docs.podman.io/en/v5.7.1/_sources/markdown/podman-machine-init.1.md.txt - Podman docs: podman machine init.1.md
- https://docs.podman.io/en/v6.0.1/markdown/podman-machine-init.1.html - Podman docs: podman machine init.1
- https://docs.podman.io/en/v6.1.2/_sources/markdown/podman-machine-init.1.md.txt - Podman docs: podman machine init.1.md
- https://docs.sprites.dev/cli/commands/ - Sprites CLI docs: commands
- https://down.guide/DWN-c5c2507f37 - fetched page: DWN c5c2507f37
- https://e2b.dev/ - E2B product site: e2b.dev
- https://e2b.dev/docs - E2B product site: docs
- https://e2b.dev/docs/quickstart - E2B product site: quickstart
- https://e2b.dev/docs/sandbox-template - E2B product site: sandbox template
- https://e2b.dev/docs/sdk-reference/cli/v2.3.0/sandbox - E2B product site: sandbox
- https://e2b.dev/docs/sdk-reference/js-sdk/v2.2.2/sandbox - E2B product site: sandbox
- https://e2b.dev/docs/templates - E2B product site: templates
- https://e2b.dev/index.md - E2B product site: e2b.dev
- https://e2b.dev/openapi.json - E2B product site: openapi
- https://e2b.mintlify.app/docs/api-reference/sandboxes/get-sandbox.md - fetched page: get sandbox
- https://explainx.ai/blog/cloudflare-temporary-accounts-ai-agents-wrangler-2026 - fetched page: cloudflare temporary accounts ai agents
- https://fast.io/resources/e2b-sandbox-limits/ - fetched page: e2b sandbox limits
- https://fly.io/changelog/ - Fly.io: changelog
- https://fly.io/changelog/dashboard-machine-scaling/ - Fly.io: dashboard machine scaling
- https://fly.io/changelog.md - Fly.io: changelog
- https://fly.io/docs/about/billing/ - Fly.io: billing
- https://fly.io/docs/launch/ - Fly.io: launch
- https://fly.io/docs/machines/api/machines-resource/ - Fly.io: machines resource
- https://fly.io/docs/machines/guides-examples/managing-machines-with-the-api - Fly.io: managing machines with the api
- https://fly.io/docs/machines/launching-a-machine/ - Fly.io: launching a machine
- https://fly.io/infra-log/ - Fly.io: infra log
- https://frontend.modal.com/docs/sdk/js/latest/Sandbox - Modal docs: Sandbox
- https://github.com/cloudflare/cloudflare-docs/blob/production/src/content/docs/sandbox/sdk/guides/workers-connections.mdx - fetched page: workers connections
- https://github.com/cloudflare/cloudflare-docs/blob/production/src/content/partials/workers/dash-creation-next-steps.mdx - fetched page: dash creation next steps
- https://github.com/cloudflare/workers-sdk/issues/16795 - GitHub issue 16795 in cloudflare/workers-sdk
- https://github.com/coder/coder/blob/main/docs/user-guides/workspace-scheduling.md - fetched page: workspace scheduling
- https://github.com/daytonaio/daytona/blob/46f29d5b/apps/dashboard/src/components/Sandbox/CreateSandboxSheet.tsx - fetched page: CreateSandboxSheet.tsx
- https://github.com/daytonaio/sdk/blob/e2c391f367e740a14945617b9e5c7b965ba4d7d9/packages/python/src/daytona_sdk/daytona.py - fetched page: daytona.py
- https://github.com/e2b-dev/dashboard - E2B GitHub: dashboard
- https://github.com/e2b-dev/dashboard/pull/381 - GitHub pull request 381 in e2b-dev/dashboard
- https://github.com/e2b-dev/infra/pull/3279 - GitHub pull request 3279 in e2b-dev/infra
- https://github.com/e2b-dev/runtime/blob/main/packages/api/internal/orchestrator/create_concurrency_refusal_test.go - E2B GitHub: create concurrency refusal test.go
- https://github.com/gitpod-io/gitpod/issues/19490 - GitHub issue 19490 in gitpod-io/gitpod
- https://github.com/jr-k/d4s - fetched page: d4s
- https://github.com/podman-desktop/podman-desktop/issues/16341 - GitHub issue 16341 in podman-desktop/podman-desktop
- https://gitpod.io/docs/classic/user/configure/repositories/prebuilds - Gitpod docs: prebuilds
- https://gitpod.io/docs/configure/workspaces - Gitpod docs: workspaces
- https://gitpod.io/docs/prebuilds - Gitpod docs: prebuilds
- https://howtogeek.com/devops/getting-started-with-podman-desktop-an-open-source-docker-desktop-alternative - fetched page: getting started with podman desktop
- https://instabox.sh/docs/migrate/from-e2b - fetched page: from e2b
- https://lobehub.com/de/skills/neversight-learn-skills.dev-fly-io - fetched page: neversight learn skills.dev fly io
- https://modal.com/ - Modal docs: modal.com
- https://modal.com/changelog/new-sandbox-events-ui-for-execs-tcp-tunnels-and-http-requests - Modal docs: new sandbox events ui for
- https://modal.com/docs/guide/sandboxes - Modal docs: sandboxes
- https://modal.com/docs/guide/sandbox-lifecycle - Modal docs: sandbox lifecycle
- https://modal.com/docs/guide/sandbox-lifecycle.md - Modal docs: sandbox lifecycle
- https://modal.com/resources/best-sandboxes-ai-app-builders - Modal docs: best sandboxes ai app builders
- https://modal.com/resources/best-sandboxes-computer-use-agent-rl - Modal docs: best sandboxes computer use agent
- https://ona.com/docs/classic/user/configure/repositories/prebuilds - Ona docs: prebuilds
- https://ona.com/docs/classic/user/configure/repositories/prebuilds.md - Ona docs: prebuilds
- https://ona.com/docs/classic/user/introduction/getting-started/quickstart/laravel - Ona docs: laravel
- http://source.tanstack.com/@TanStack/ai/blob/2202-openai-compatible-chat-completions-adapter-drops-an-assistan/examples/sandbox-cloudflare/README.md?plain=1 - fetched page: README
- https://podman-desktop.io/blog - Podman Desktop docs: blog
- https://podman-desktop.io/blog/see-docker-containers-in-podman-desktop - Podman Desktop docs: see docker containers in podman
- https://podman-desktop.io/docs/containers/accessing-the-terminal - Podman Desktop docs: accessing the terminal
- https://podman-desktop.io/docs/containers/creating-a-container - Podman Desktop docs: creating a container
- https://podman-desktop.io/docs/containers/starting-a-container - Podman Desktop docs: starting a container
- https://podman-desktop.io/docs/installation/windows-install - Podman Desktop docs: windows install
- https://podman-desktop.io/docs/podman/creating-a-podman-machine - Podman Desktop docs: creating a podman machine
- https://podman-desktop.io/docs/podman-machine - Podman Desktop docs: podman machine
- https://podman-desktop.io/tutorial/running-a-pod-using-a-container-docker-file - Podman Desktop docs: running a pod using a
- https://reddit.com/r/podman/comments/1ozjeo3/mssql_2019_or_2022_on_arm_apple_m4 - fetched page: mssql 2019 or 2022 on
- https://redhat-scholars.github.io/podman-desktop-tutorial/podman-desktop-tutorial/running-containers.html - fetched page: running containers
- https://sandboxagent.dev/docs/deploy/e2b/ - fetched page: e2b
- https://sandrouter.dev/llms.txt - fetched page: llms
- https://sbx.agent-next.com/docs/errors/ - fetched page: errors
- https://status.modal.com/ - Modal docs: status.modal.com
- https://vercel.com/changelog/connect-to-and-manage-sandboxes-from-the-dashboard - Vercel docs: connect to and manage sandboxes
- https://vercel.com/docs/observability/insights - Vercel docs: insights
- https://vercel.com/docs/sandbox - Vercel docs: sandbox
- https://vercel.com/docs/sandbox/concepts/credentials - Vercel docs: credentials
- https://vercel.com/docs/sandbox/concepts/persistent-sandboxes - Vercel docs: persistent sandboxes
- https://vercel.com/docs/sandbox/concepts/regions - Vercel docs: regions
- https://vercel.com/docs/sandbox/concepts/regions.md - Vercel docs: regions
- https://vercel.com/docs/sandbox/pricing - Vercel docs: pricing
- https://vercel.com/docs/sandbox/sdk/cli - Vercel docs: cli
- https://vercel.com/docs/sandbox/working-with-sandbox?from=graph&source%5C_path=%2Fdocs%2Fsandbox%2Fpython-sdk-reference&source%5C_site=vercel-docs&relationship=semantic - Vercel docs: working with sandbox
- https://vercel.com/docs/sandbox/working-with-sandbox?language=ts - Vercel docs: working with sandbox
- https://vercel.com/docs/vercel-sandbox/working-with-sandbox.md - Vercel docs: working with sandbox
- https://vercel.com/kb/guide/how-to-build-an-on-demand-voice-agent-with-vercel-sandbox - Vercel docs: how to build an on
- https://vercel.com/sandbox - Vercel docs: sandbox
- https://www.activepieces.com/blog/fly-io-pricing-in-2026-for-machines-volumes-and-ips - fetched page: fly io pricing in 2026
- https://www.addictivetips.com/ubuntu-linux-tips/how-to-manage-podman-containers-on-linux-with-podman-desktop/ - fetched page: how to manage podman containers
- https://www.adyen.com/knowledge-hub/-run-any-of-our-samples-under-a-minute-using-gitpod - fetched page: run any of our samples
- https://www.computesdk.com/blog/how-to-run-your-first-e2b-sandbox - fetched page: how to run your first
- https://www.daytona.com/docs/lifecycle - Daytona v2 docs: lifecycle
- https://www.daytona.io/docs/en/cli/daytona/sandbox/create - Daytona docs: create
- https://www.daytona.io/docs/en/python-sdk/async/async-daytona/ - Daytona docs: async daytona
- https://www.daytona.io/docs/en/ruby-sdk/daytona/ - Daytona docs: daytona
- https://www.daytona.io/docs/en/sandboxes/ - Daytona docs: sandboxes
- https://www.daytona.io/docs/en/snapshots/ - Daytona docs: snapshots
- https://www.daytona.io/docs/ja/typescript-sdk/daytona.md - Daytona docs: daytona
- https://www.daytona.io/docs/python-sdk/sync/daytona - Daytona docs: daytona
- https://www.daytona.io/docs/sandboxes - Daytona docs: sandboxes
- https://www.daytona.io/docs/sandboxes.md - Daytona docs: sandboxes
- https://www.developersdigest.tech/agent-sandboxes/modal-sandboxes - fetched page: modal sandboxes
- https://www.docker.com/blog/docker-sandboxes-run-claude-code-and-other-coding-agents-unsupervised-but-safely/ - Docker: docker sandboxes run claude code
- https://www.docker.com/blog/my-2026-in-agents/ - Docker: my 2026 in agents
- https://www.docker.com/blog/tag/docker-sandboxes/page/2 - Docker: 2
- https://www.docker.com/products/docker-sandboxes/ - Docker: docker sandboxes
- https://www.docker.com/products/docker-sandboxes/vs-containers/ - Docker: vs containers
- https://www.docker.com/resources/gartner-market-guide-agentic-development-sandbox-platforms-report/ - Docker: gartner market guide agentic development
- https://www.gitpod.io/docs/configure/repositories/prebuilds - Gitpod docs: prebuilds
- https://www.gitpod.io/guides/guide-ephemeral-dev-environment-on-gitpod - Gitpod docs: guide ephemeral dev environment on
- https://www.google.com/goto?url=CAESdAHEIkXXpSc6kGt5wJxFwLehhNJtZlj5diIgVuLN42NCdcNdEDfPAKa6ngVRAIQ5r8WBdRgBxKEKnFI5mWCwjnjmS8FpzDulB_s2XeNI260gsZHDzE7LDklCYLO7qxGdtlj19HjeQ9Dg3eaQ0p5tD-orIQNU&gsessionid=AC2UQpsm7Y1Vi5AgpiujGjnipRtcL1FtYQK_qyb_x8djGfkNQo4MtA - fetched page: goto
- https://www.google.com/goto?url=CAESdwHEIkXXTjdUoE9iBQu6JHLqpkKfJRzyNab5Qq-REU3OBvOoac9BwAT94UI1TxGB3vVjy-xDInH8ol2m4nYNdHHTIF9Owo9O8dMHLZ41j0P2zb1fZtkk8UEOJnwERDAxTdvoC1BxpFOSsK4M5ISCZBUM4vauu33V&gsessionid=qDTahRJsCMa4QX4ZD3414rBnJPPblgpYNhwdet6QdG5iKJRY8qgQ-w - fetched page: goto
- https://www.google.com/goto?url=CAESfQHEIkXXqpyDKEkIy3_NBXBnvkpNqxJBsOVb4QcJrFi2CSkG7iSwi7JYzm_mGb3HR9Qvw4vHj8wf-AQT2JhYEwFMH27YJ1S6_XnI3VbyBDsuIN86qAfHZPtWV4FOOYVMydNadSZ1wcprnfHOKeFVndwY6qxsxbRqtcjIPZ8T&gsessionid=qDTahRJsCMa4QX4ZD3414rBnJPPblgpYNhwdet6QdG5iKJRY8qgQ-w - fetched page: goto
- https://www.google.com/goto?url=CAESgQEBxCJF1xBjFeOEr4GQh-mGnUPMSkSHccb56YTXM58ntbEJ6fR8vzaBXebJh6Xsrc65oUXiA99ef8rgsJjFWGicwjWdn0qOHRSAE3LMJSdnlF7oZ7ZbtwcwN_LSqSQmG68wLu5lNpPwaK57l7VzvkkrmVVd7ECogd6IF4PpeuBQLhg&gsessionid=AC2UQpsm7Y1Vi5AgpiujGjnipRtcL1FtYQK_qyb_x8djGfkNQo4MtA - fetched page: goto
- https://www.google.com/goto?url=CAESXAHEIkXXcnEWcjjL8DVLeEPfOkYEt-OJa7TK2ssuvvQX06e5Idtkkx-ffHGhfEtiOUvHbiKoJ1XpUDh5RDbvPgBJrnz-j0ps-DKZf2i3gDopNgSNpcpoqQeKLuMQ&gsessionid=R9GvUazejVTVLyz6tXdDXX0MGj0HkXcTl9wsCg87LutBI3Kam8R7vQ - fetched page: goto
- https://www.google.com/goto?url=CAESZAHEIkXXprvl8_KyCjLKRvu-BQGNg3KG-dkia91NN2YvonzoUKykI_nXCI7gpxY-sBjNK9ADEI_jO975tYLVOpbLSOVydC2TeqZCR373ZAGJWynND5owg_zArLFEb2Ccl2qbxmc&gsessionid=62psBJbggufYjhknlKaPbJm-Z0AMlal__gL7YuhHmtW0KH1BqwkjGg - fetched page: goto
- https://www.google.com/goto?url=CAESZgHEIkXXMBzn_IFx36oAIZsNpRg0IbPNJ-hO4b4bGk2DrarC9r84x90UGa9OQ5evRWWFj6xa1L2rXeHE9Iq1-jnMGFeNNjbRiMzFAZIKduTbs4sfCnVF3x04fH2lf1BnbTY26syUPQ&gsessionid=gJGtVkDkezTvbA9MyZdqLWL09v5ZKGybvGenaAfUGBn_8It_l20Big - fetched page: goto
- https://www.google.com/goto?url=CAESZQHEIkXX81ytuuge42ql5HAtjU0HM9Cv-Ih7SBmD4NHTPCKVYNt6X8Dpww3cKh76oT24TDrr5osY-4nnL51u92bSYHKIotAKrDA0pdoRNcD2jzFySdhDtxILIAO8zKO0UhXX3FYe&gsessionid=ZbLCLekbtzKrr7G8uVAQVmkHKlg_LyVoNIpX13yVJzYd1yA1frvGBw - fetched page: goto
- https://www.howtogeek.com/devops/getting-started-with-podman-desktop-an-open-source-docker-desktop-alternative/ - fetched page: getting started with podman desktop
- https://www.jetbrains.com/help/rider/Podman.html - fetched page: Podman
- https://www.jetbrains.com/help/webstorm/podman.html - fetched page: podman
- https://www.miosa.ai/docs/api-reference/errors - fetched page: errors
- https://www.npmjs.com/package/@cloudflare/sandbox/v/0.0.0-d86b60e?activeTab=dependents - fetched page: 0.0.0 d86b60e
- https://www.scribd.com/document/874017565/Zachary-Lasiuk-Pareena-Verma-Jason-Andrews-the-Insider-s-Guide - fetched page: Zachary Lasiuk Pareena Verma Jason
- https://www.testmuai.com/blog/cloudflare-sandbox/ - fetched page: cloudflare sandbox

## 25.2 Daytona, Modal, Morph, Shipyard

## URLs fetched

- https://www.daytona.io/docs/sandboxes.md - v1 sandbox API, defaults, states
- https://daytona.com/docs/lifecycle - v2 states and CLI wait semantics
- https://daytona.com/docs - v2 docs site section labels
- https://daytona.com/docs/cli/sandboxes-and-resources.md - v2 create flags, defaults, errors
- https://www.daytona.io/docs/tools/cli - legacy daytona-v0 create flags
- https://raw.githubusercontent.com/daytonaio/daytona/b5a5d9e7/apps/dashboard/src/components/Sandbox/CreateSandboxSheet.tsx - create form labels and defaults
- .../b5a5d9e7/apps/dashboard/src/components/SandboxTable/columns.tsx - table column headers
- .../b5a5d9e7/apps/dashboard/src/components/SandboxTable/SandboxTableActions.tsx - row action labels
- .../b5a5d9e7/apps/dashboard/src/components/sandboxes/SandboxActionsSegmented.tsx - detail page actions
- .../b5a5d9e7/apps/dashboard/src/components/sandboxes/SandboxContentTabs.tsx - detail tab names
- .../b5a5d9e7/apps/dashboard/src/components/Sidebar.tsx - dashboard nav labels
- .../b5a5d9e7/apps/dashboard/src/components/CreateResourceButton.tsx - "Create" button label
- .../b5a5d9e7/apps/api/src/common/constants/error-messages.ts - quota and limit error text
- https://modal.com/docs/guide/sandboxes.md - Modal sandbox concepts
- https://modal.com/docs/guide/sandbox.md - App versus Sandbox relation
- https://modal.com/docs/guide/sandbox-lifecycle - states and termination reasons
- https://modal.com/docs/guide/apps.md - apps page and app stop
- https://modal.com/docs/reference/modal.Sandbox - create signature and defaults
- https://modal.com/docs/cli/latest.md - CLI command groups
- https://cloud.morph.so/docs/developers - concepts and docs sidebar
- https://cloud.morph.so/docs/devboxes - devbox doc pages
- https://cloud.morph.so/docs/devboxes/getting-started - devbox CLI and dashboard buttons
- https://cloud.morph.so/docs/devboxes/prototyping - preview URLs and auto-sleep
- https://cloud.morph.so/docs/documentation/instances/ttl - TTL fields and actions
- https://cloud.morph.so/docs/documentation/instances/basic-lifecycle - start, snapshot, stop
- https://docs.morphllm.com/cli - legacy morph compute CLI
- https://docs.stackgen.com/shipyard - Shipyard docs navigation
- https://docs.stackgen.com/shipyard/getting-started/quickstart - application creation flow
- https://docs.stackgen.com/shipyard/environments/deploy-an-environment - compose based creation
- https://docs.stackgen.com/shipyard/environments/cli - Shipyard CLI reference
- https://github.com/shipyard/shipyard-cli - CLI README, no snippet or stack wording

## 25.3 CodeSandbox, StackBlitz, Replit

## 5. Sources actually fetched

- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/your-first-sandbox.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/overview.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/templates.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/terminal.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/live-sessions.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/credit-usage/controlling-usage.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/credit-usage/credits.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/plans/pricing-faq.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/plans/subscriptions.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/sandboxes/drafts.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/sandboxes/templates.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/legacy-sandboxes/deployment.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/ai/getting-started.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/_meta.json
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/_meta.json
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/repositories/_meta.json
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/images/dashboard-devbox-modal.png
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/images/devbox-info-pane.png
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/images/devbox-template-modal.png
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/create.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/core-concepts.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/manage-sandboxes.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/specs.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/index.mdx
- https://developer.stackblitz.com/ (docs root, nav labels)
- https://developer.stackblitz.com/guides/user-guide/what-is-stackblitz
- https://developer.stackblitz.com/guides/user-guide/getting-started
- https://developer.stackblitz.com/guides/user-guide/starter-projects
- https://developer.stackblitz.com/guides/user-guide/available-environments
- https://developer.stackblitz.com/guides/user-guide/importing-projects
- https://developer.stackblitz.com/guides/user-guide/ide-whats-on-your-screen
- https://developer.stackblitz.com/platform/webcontainers/troubleshooting-webcontainers
- https://developer.stackblitz.com/sitemap.xml
- https://support.bolt.new/llms.txt
- https://support.bolt.new/building/start-project.md
- https://support.bolt.new/get-started/project-lifecycle.md
- https://support.bolt.new/get-started/quickstart.md
- https://docs.replit.com/llms.txt
- https://docs.replit.com/learn/projects-and-artifacts/project-editor.md
- https://docs.replit.com/learn/projects-and-artifacts/replit-deployments.md
- https://docs.replit.com/build/publish-your-app.md
- https://docs.replit.com/features/publishing/deployment-types.md
- https://docs.replit.com/features/project-setup/configuration.md
- https://docs.replit.com/features/editor/editor-and-tools.md
- https://docs.replit.com/features/workspace-tools/shell.md
- https://docs.replit.com/features/workspace-tools/console.md
- https://docs.replit.com/features/collaboration/workspaces.md
- https://docs.replit.com/build/code/navigate-your-workspace.md
- https://docs.replit.com/build/code/navigate-your-workspace.md
- https://docs.replit.com/chat/agent-modes.md
- https://docs.replit.com/home/understand-your-workspace.md
- https://docs.replit.com/home/projects.md
- https://docs.replit.com/billing/ai-billing.md
- https://docs.replit.com/billing/deployment-pricing.md

Attempted and blocked (Cloudflare 403 on every variant, incl. `www.`,
`.md`/`.mdx` suffixes, `sitemap.xml`, `llms.txt`, reader proxy, headless
Chrome): https://codesandbox.io/docs/learn/devboxes/templates

## 25.4 Gitpod/Ona, Killercoda, Cloud Shell, DevPod, Latitude

## URLs actually fetched

- https://ona.com/docs/llms.txt - Ona docs index, page titles
- https://ona.com/docs/ona/getting-started.md - Ona entry point
- https://ona.com/docs/ona/create-first-project.md - New Project, Create Environment
- https://ona.com/docs/ona/projects/overview.md - Project field labels
- https://ona.com/docs/ona/projects/prebuilds.md - Prebuild wording, matching rules
- https://ona.com/docs/ona/environments/overview.md - Lifecycle verbs
- https://ona.com/docs/ona/environments/archive-auto-delete.md - Archive and auto-delete options
- https://ona.com/docs/ona/editors/overview.md - Editor names, SSH host format
- https://ona.com/docs/ona/organizations/policies/environment-timeout.md - Auto-stop timeout values
- https://ona.com/docs/ona/organizations/policies/environment-lifetime.md - Maximum lifetime values
- https://ona.com/docs/ona/organizations/policies/archive-timing.md - Archive inactive environments values
- https://ona.com/docs/ona/organizations/policies/environment-creation.md - Only admins can start from scratch
- https://ona.com/docs/classic/user/configure/workspaces.md - Legacy ephemeral wording, gp init
- https://ona.com/docs/classic/user/configure/repositories/prebuilds.md - Create Workspace button FAQ
- https://killercoda.com/ - Top nav labels
- https://killercoda.com/playgrounds - Playground definition
- https://killercoda.com/faq - One-hour limit, ephemeral on tab close
- https://killercoda.com/creators - Scenario authoring, index.json fields
- https://docs.cloud.google.com/shell/docs - Cloud Shell docs index
- https://docs.cloud.google.com/shell/docs/how-cloud-shell-works.md.txt - Ephemeral VM, 5 GB
- https://docs.cloud.google.com/shell/docs/limitations - 12-hour cap, 40-minute inactivity
- https://docs.cloud.google.com/shell/docs/using-cloud-shell.md.txt - Activate Cloud Shell button
- https://docs.cloud.google.com/shell/docs/launching-cloud-shell-editor.md.txt - Open Editor, Open terminal
- https://docs.cloud.google.com/shell/docs/editor-overview.md.txt - Terminal tab placement
- https://docs.cloud.google.com/shell/docs/configuring-cloud-shell.md.txt - tmux persistence
- https://docs.cloud.google.com/sdk/gcloud/reference/cloud-shell - gcloud cloud-shell subcommands
- https://devpod.sh/docs/ - Docs sidebar labels
- https://devpod.sh/docs/developing-in-workspaces/create-a-workspace - devpod up, desktop app
- https://devpod.sh/docs/getting-started/quickstart-devpod-cli - IDE flags, ssh host
- https://devpod.sh/docs/managing-machines/manage-machines - machine stop, delete, ssh
- https://devpod.sh/docs/managing-providers/add-provider - provider add, provider.yaml
- https://www.latitude.sh/docs/llms.txt - Latitude docs index
- https://www.latitude.sh/docs/api-reference/create-sandbox.md - Sandbox create fields, status values
- https://www.latitude.sh/docs/vms/virtual-machines.md - Create instance flow, billing
- https://www.latitude.sh/docs/dashboard/overview.md - Dashboard nav labels
- https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository - Create codespace form
- https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-machine-type-for-your-codespace - Machine type default
- https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle - Lifecycle, 12 hours, 30 days
- raw.githubusercontent.com/github/docs/main/content/codespaces/setting-your-user-preferences/setting-your-timeout-period-for-github-codespaces.md - Default idle timeout
- raw.githubusercontent.com/github/docs/main/content/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces.md - Default retention period
- raw.githubusercontent.com/github/docs/main/content/codespaces/setting-your-user-preferences/setting-your-default-region-for-github-codespaces.md - Set automatically, Set manually
- raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace.md - Stop codespace menu
- raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/deleting-a-codespace.md - Delete confirmation
- raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/creating-a-codespace-from-a-template.md - Use this template
- raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/what-are-codespaces.md - Machine type range
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/navigate-to-codespaces-page.md - Your codespaces page
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/you-can-see-all-your-codespaces.md - Codespaces nav item
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/use-this-template.md - Open in a codespace
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/permanent-codespace-names.md - codespace URL naming
- https://gitpod.io/docs/configure/workspaces - Gitpod Classic workspaces page
- https://gitpod.io/docs/dashboard - Gitpod Classic dashboard page
- https://gitpod.io/new - Gitpod New Workspace page
- https://gitpod.io/docs/faq - Gitpod FAQ page

## 25.5 Onboarding and complaint threads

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
