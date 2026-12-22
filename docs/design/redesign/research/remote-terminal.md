# Remote Terminal / Dev Environment Access - Comparative UX Research

Part 1 of the Stratum UI redesign research. Focus: how remote-terminal and dev-environment
products let a user acquire, connect to, and work inside a remote machine.

All labels below are quoted from primary sources (official docs, official console help pages,
official GitHub issue trackers, official product docs). Where a label could not be confirmed
from a primary source it is marked "not confirmed from primary source" rather than guessed.

---

## 1. GitHub Codespaces

- Nav / structure: no product console of its own; Codespaces lives inside GitHub's repo-level
  nav. The entry point is the repo **"Code"** button -> **"Codespaces"** tab, then
  **"New with options"** (or the **"Create codespace"** button on the
  "Create codespace" page, which shows "a button is displayed for creating a new codespace
  with matching parameters").
- What it is called: **codespace**. Internal mechanics are still described plainly:
  "VM and storage are assigned to your codespace", "Container is created and your repository
  is cloned", "connect to your development environment". Billing is surfaced in the create
  dialog: "A message is displayed at the bottom of the dialog telling you who will pay for
  the codespace."
- Primary button labels: **"Create codespace"** (create page and options dialog),
  **"New codespace"** (list page), **"Open in"** and **"Open in APPLICATION"** (per-row
  actions), **"Stop"**, **"Delete"**.
- List page: heading **"Your codespaces"**, template gallery section **"GitHub's templates"**,
  actions **"Open in"**, **"Open in APPLICATION"**, **"Stop"**, **"Delete"**.
- Create-form field labels: **"Branch"**, **"Dev container configuration"**, **"Region"**,
  **"Machine type"** (buttons on the advanced-options panel).
- In-browser editor: tab labels **"PORTS"** and **"terminal"**. Port panel labels:
  **"Add port"**, **"Change Port Protocol"**, **"Port Visibility"**, **"Public"**,
  **"Private to Organization"**.
- VS Code path: Remote Explorer section **"GitHub Codespaces"**, create control tooltip
  **"Create New Codespace"**, extension name **"GitHub Codespaces"**.
- Credential / auth step: GitHub account only. Desktop clients "connect the GitHub Codespaces
  extension with your GitHub account". No separate credential screen; org billing is the only
  other gate.
- Failure text (exact): **"503 service unavailable"** (codespaces stop after 30 minutes
  inactive; select **"Start"**, or reload VS Code using **"Developer: Reload Window."**),
  **"Oh no, it looks like you are offline"**, **"We are having trouble fetching your codespace
  information"**, **"We were unable to authenticate your connection"**,
  **"Tunnel service HTTPS certificate is invalid. This may be caused by the use of a
  self-signed certificate"** / **"or a firewall intercepting the connection"**.
- Empty state / first run: a scripted template walkthrough on the `github/haikus-for-codespaces`
  template - **"Use this template"** -> **"Open in a codespace"** -> run `npm run dev` ->
  port notification **"Your application running on port 3000 is available."** -> **"Open in
  Browser"**; then Source Control -> **"Commit"** -> **"Publish Branch"** -> **"Publish to
  GitHub private repository"** / **"Publish to GitHub public repository"** -> **"Open on
  GitHub"**. Closing the message: **"You've successfully created, personalized, and run your
  first application within a codespace."**
- Companion product **github.dev**: press **"."** on a repo or PR (or **">"** for a new tab).
  Limits stated verbatim: **"The editor doesn't clone the repository"**, **"Your work is saved
  in the browser's local storage until you commit it."**, **"no associated compute"**,
  **"won't be able to build and run your code or use an integrated terminal."** Commit button
  is **"Commit & Push"**; PR creation ends with **"Create"**.

## 2. Gitpod / Ona

- Note: `gitpod.io/docs` now returns **308 Permanent Redirect** to `ona.com/docs`. Docs are
  titled **"Gitpod Classic"**. The product family is now Ona.
- Nav / structure: dashboard sections **"Workspaces"**, **"Archived Workspaces"**,
  **"Account Details"**, **"Log Out"**. Per-workspace actions **"Start"**, **"Open"**,
  **"Stop"**. The list has a **"search field"** and a **"lock icon"**; each entry shows
  **"name, creation date, workspace context"** and **"execution state"**.
- What it is called: **workspace**. The resource tier is a **"class"**, not an instance type.
- Primary button labels: **"New Workspace"** (dashboard) and **"Create Workspace"**
  (DevPod-style label is Gitpod's own, see below). Creation inputs: **"context URL"** and
  **"Editor"**, plus a class choice: **"you will be prompted for a class besides the context
  URL and Editor inputs."**
- Workspace classes (exact specs): **"Standard: up to 4 cores, up to 8GB RAM, 30GB storage,
  10 credits per hour."** and **"Large: up to 8 cores, up to 16GB RAM, 50GB storage, 20
  credits per hour."** Rationale given: **"Each workspace class has different level of
  resources and a different billing tier."**
- Editor / terminal options (exact labels): **"VS Code Browser"**, **"VS Code Desktop"**,
  **"Jupyter"**, **"IntelliJ"**, **"GoLand"**, **"PhpStorm"**, **"PyCharm"**, **"RubyMine"**,
  **"WebStorm"**, **"Rider"**, **"CLion"**, **"RustRover"**, **"Command Line (e.g. Vim) -
  Desktop"**, **"Command Line (e.g. vim) - Browser"**. Docs add: **"You can even use the
  command-line directly for editors like Vim (via SSH)."**
- CLI: **"Use the `gp` CLI tool"**; docs refer to **"Open a new workspace from the Gitpod
  dashboard"**.
- Credential / auth step: GitHub integration is a separate admin step - **"Connecting Your
  GitHub Account"** for a new Gitpod user account.
- Failure text: not confirmed from primary source.

## 3. DevPod (JetBrains)

- Nav / structure: two-section sidebar - **"Providers"** and **"Workspaces"**, with
  **"+ Add"** under Providers and **"+ Create"** under Workspaces.
- Primary button labels: **"+ Create"** (sidebar), **"Create Workspace"** (submit),
  **"Add Provider"** (provider setup).
- Form field labels: **"Provider"**, **"Default IDE"**, **"Workspace Name"**,
  **"Prebuild Repository"**. Source options: **"Git Repository"**, **"Local Path"**,
  **"Docker Image"**, **"Existing local container"**. Docs: **"Make sure to select a JetBrains
  IDE under 'Default IDE'"**.
- Where a terminal lives: `devpod ssh my-workspace`; `ssh WORKSPACE_NAME.devpod`. IDE
  launch: `devpod up my-workspace --ide vscode`, `--ide openvscode` (VS Code in browser),
  `--ide goland`. Also `devpod ide use vscode`, `devpod ide list`, `devpod ide options
  openvscode`, `devpod ide set-options openvscode -o VERSION=v1.76.2`.
- Connection step: **"Check Connection and Continue"**. For JetBrains: **"After successful
  installation the Gateway SSH dialog will popup prefilled with the correct information"**,
  then select **"Check Connection and Continue"**.
- Vocabulary: the thing is a **workspace**; infra backend is a **"Provider"**. Provider
  taxonomy: **"Providers are simple CLI programs that let DevPod create, manage and run the
  workspaces requested by the user."** / **"Machine providers are those who will create and
  manage a VM for the workspace selected."** / **"Non-machine providers are those who will
  work directly with containers, instead of using VMs."**
- Credential step: explicit provider setup before anything is created; **"Add Provider"**,
  then **"Check Connection and Continue"** verifies the credential path first.
- Failure text: not confirmed from primary source. Real onboarding failure is documented in
  the tracker (see complaints below).

## 4. Coder (coder/coder)

- Nav / structure (exact labels): **"Workspace"**, **"Templates"**, **"Users"**,
  **"Audit Log"**, **"Settings"**, **"Deployment"**, **"Get started"**.
- Primary button labels: **"Create workspace"** (lowercase in current docs; older versions
  use **"Create Workspace"**). Flow: **"Log in to your Coder instance, go to the
  'Templates' tab, find the template you need, and select 'Create workspace'"**;
  **"You can manage your existing templates in the 'Workspaces' tab."** Quickstart uses
  **"+ Create workspace"** and **"Templates" > "New Template"**.
- Where a terminal lives: the **"Terminal"** button or icon in the workspace dashboard.
  Web terminal is "xterm.js" + WebSockets; session lifetime: **"Your shell session keeps
  running while the browser is connected and for about 5 minutes after it disconnects, then
  it ends."** Localhost URLs are **"automatically port-forwarded"**.
- Other access paths: **"Install CLI"** (user menu) then `coder login <accessURL>` and
  `coder config-ssh`, then `ssh <workspace_name>.coder` (multi-agent form
  `ssh <agent>.<workspace_name>.<owner>.coder`). `coder port-forward`. Coder Desktop gives
  "VPN-tunnel access, automatic port forwarding, SSH, and file sync". IDEs: VS Code desktop
  or code-server, Cursor, Devin Desktop, Antigravity, Claude Desktop via Coder extension,
  JetBrains via Gateway, VS Code Web, JupyterLab, RStudio, Airflow, File Browser.
- Bulk menu: trigger **"Actions"**, operations **"update, delete, start, stop"**. Schedule
  lives at **"Settings" > "Schedule"**.
- Credential step: a dedicated pre-start panel - **"Login with GitHub"**, panel
  **"External authentication"**, post-auth status **"Authenticated"**. Exact wording:
  **"a workspace on this template can't start until you authenticate, with no option to
  skip."** CLI fallback: **"Coder prints a URL to log in with GitHub."** Default deployment
  mode: **"By default, Coder is accessible via password authentication."**; production
  guidance: **"we recommend using a single sign-on (SSO) authentication provider with
  multi-factor authentication (MFA)"**; providers listed as **"OpenID Connect"** and
  **"GitHub"** **"(or GitHub Enterprise)"**. New-account output: **"Run  coder login
  https://<accessURL>.coder.app  to authenticate."** and **"Create a workspace   coder create
  !"**
- Vocabulary: the thing is a **workspace**; the blueprint is a **template**; the quickstart
  glosses them as **"Create a template (blueprint for dev environments)"** and **"Launch a
  workspace (your actual dev environment)"**. Infra is Terraform: **"Templates are written in
  Terraform"**.
- Template parameter fields: **"name"** (e.g. **"Region"**), **"description"** (e.g.
  **"Which region would you like to deploy to?"**), **"icon"**, **"type"**, **"default"**,
  **"mutable"**, **"ephemeral"**.
- Empty state / first run: an explicit 4-item checklist - **"Install a container runtime"**,
  **"Install and start Coder"**, **"Initial setup"**, **"Create your first template and
  workspace"**, **"Launch your workspace"**, **"Connect your IDE"**; checklist items
  **"Install the Coder control plane"**, **"Create a template (blueprint for dev
  environments)"**, **"Launch a workspace (your actual dev environment)"**, **"Connect from
  your favorite IDE"**.
- Failure text: troubleshooting names **"WebSockets are blocked by your firewall/proxy"** and
  **"WebSocket error messages"**. Exact denial text not confirmed from primary source.

## 5. JetBrains Gateway

- Nav / structure: no web console of its own; Gateway is a thin local client plus a
  connection wizard.
- Wizard step labels (exact): **"New Connection"**, **"Check Connection and Continue"**,
  **"Upload IDE and Connect"**, **"Download IDE and Connect"**.
- Options: **"Connect with a Link"**, **"JetBrains Client"**, **"JetBrains Gateway"**,
  **"Stop IDE Backend"**, **"Manage IDE Backends"**, **"Connect to a Running IDE"**.
- SSH connection form field labels: **"Host"**, **"Port"**, **"Username"**,
  **"Authentication type"**, **"Password"**, **"Save password"**,
  **"Key pair (OpenSSH or PuTTY)"**, **"Parse config file ~/.ssh/config"**,
  **"Test Connection"**, **"Connection Parameters"**, **"HTTP/SOCKS Proxy"**. Install side:
  **"Customize install path"**, **"Install path"**, **"Customize heap size"**,
  **"Maximum heap size"**, **"Use default heap size"**.
- Vocabulary: the remote thing is an **"IDE backend"**; the local half is the **"JetBrains
  Client"**; the transport is an SSH **connection**. No new noun is invented for the server.
- Credential step: entirely inline in the form (authentication type + key pair), verified
  before anything is installed by **"Test Connection"** then **"Check Connection and
  Continue"**.
- Failure text: not confirmed from primary source. Tracked defect titles exist in the
  JetBrains tracker: **"Failed to parse output markers from /bin/bash -lc ..."**
  (CWM-4431) and **"Faild to connect to IDE Backend"** (GTW-714) - titles only, bodies not
  fetched.

## 6. VS Code Remote - SSH

- Nav / structure: no console. Entry is the Command Palette; the extension contributes the
  **"GitHub Codespaces"** section in the Remote Explorer for Codespaces, and the
  **"Remote-SSH: Connect to Host..."** command for SSH.
- Primary command labels: **"Remote-SSH: Connect to Host..."**,
  **"Remote-SSH: Add New SSH Host..."**.
- ~/.ssh/config field labels: **"Host"**, **"HostName"**, **"User"**, **"IdentityFile"**.
  (A **"Port"** key was not present in the fetched example - not confirmed from primary
  source.)
- Where a terminal lives: the integrated terminal inside the remote window. **"Open a Remote
  Window"** was not present in the fetched pages - not confirmed from primary source.
- Credential step: the user's existing SSH key / agent; the docs require an
  `~/.ssh/config` entry or **"Remote-SSH: Add New SSH Host..."** which writes one.
- Failure text: not confirmed from primary source. The troubleshooting page does name the
  log command **"Remote-SSH: Show Log"** and **"Remote-SSH: Kill VS Code Server on
  Host..."**. Common SSH strings such as **"Permission denied (publickey)"** and **"Host key
  verification failed"** were **not** found in the fetched primary pages and are therefore
  not quoted here.
- Vocabulary: **"host"** and **"remote"**. No new noun for the server.

## 7. Warp

- Nav / structure: a terminal app, no web console. Docs landing sections: **"Modern
  terminal editing"**, **"Cloud agents"**, **"Factory quickstart"**.
- Install / first run: **"brew install --cask warp"** (macOS), **"winget install
  Warp.Warp"** (Windows), **"sudo apt install ./warp-terminal.deb"** (Linux). Account is
  optional: **"sign up for an account (top right)"**, and **"When you launch Warp, you'll see
  a terminal session ready for input."**
- Where a terminal lives: it is the product. Remote access is via SSH.
- Credential step: none of its own - Warp reuses the user's existing SSH auth. The only
  consent step is installing its remote helper on the host.
- SSH / Warpify flow (exact): Settings > Warpify > **"Warpify SSH Sessions"** must be
  enabled. On first connect Warp shows an in-block prompt with **"Install Warp's SSH
  extension"** (recommended) or **"Continue without installing"**, plus **"Don't ask me this
  again"**. Install modes under Settings > Warpify: **"Always ask"** (default),
  **"Always install"**, **"Never install"**; TOML key `warpify.ssh.ssh_extension_install_mode`.
  The helper lands under `~/.warp*/remote-server`, "runs in the background as your user,
  opens no network ports, requires no root, and changes nothing outside your home
  directory."
- Host requirements (exact constraints): Linux or macOS - **"Windows remote hosts are not
  supported"**; x86_64 (amd64) or aarch64 (arm64); glibc 2.31+ on Linux (Ubuntu 20.04+);
  older glibc or musl libc (Alpine) unsupported - Warp **"quietly falls back to the legacy
  SSH wrapper"**; shell must be `bash` or `zsh`.
- Failure / fallback: the **"legacy SSH wrapper"** fallback, with file tree, native file
  reads and native diffs unavailable; the host can be added to the **"SSH hosts denylist"**.
- Vocabulary: **"session"** for a terminal session, **"SSH session"**, **"Warp Drive"** for
  shared knowledge, **"Cloud agents"** for hosted agents.

## 8. Tailscale

- Nav / structure: admin console pages include **"Machines"** (tailnet nodes), plus
  **"Users"**, **"DNS"**, **"Permissions"** / **"Access controls"**, and auth keys. Devices
  awaiting approval show status **"Needs approval"**.
- Primary action labels: **"Generate auth key"** (opens the form) with submit
  **"Generate key"**; **"Invite external users"** with **"Invite via email"** and **"Copy
  invite link"**; per-machine actions include rename (affects MagicDNS names), edit tags,
  toggle key expiry, disable, remove.
- Auth-key form labels: the section is **"Auth keys"**; the form specifies "the description,
  whether its reusable, when it expires, and device settings". Exact toggles:
  **"Enable Ephemeral"**, **"Enable Pre-approved"**, **"Enable Tags"** (note: **"Pre-approved"**,
  not "Pre-authorized"). The submit button is **"Generate key"**.
- Where a terminal lives: `ssh` to the machine's MagicDNS name; the admin console is not a
  terminal host.
- Credential step, two paths: interactive login on the first device, or key-based
  non-interactive join - `sudo tailscale up --auth-key=tskey-abcdef1432341818`, which the
  docs say is used **"to supply the key and bypass interactive login."** On mobile the
  sign-in screen offers **"Use an auth key"** then **"Paste the auth key, then confirm"**.
  CLI also has `tailscale up --force-reauth`.
- Empty state / first run: a guided wizard - **"Welcome to Tailscale"** -> choose
  **"Business use"** or **"Personal use"** -> **"Let's add your first device"** (pick the OS)
  -> **"Next, add a second device"** -> **"Take me home"** to `console.tailscale.com/admin`.
- Vocabulary: the console page is **"Machines"**, but user-facing copy says **"device"**;
  networking copy says **"node"** (e.g. a "recorder node"); each device has a **"unique
  100.x.y.z IP address"**; the network is a **"tailnet"**.
- Failure text: not confirmed from primary source. Real onboarding failure documented in
  the tracker (see complaints).

## 9. Teleport (Gateway / Machine)

- Nav / structure: Web UI with **"Active Sessions"**, an **"Access Request"** area
  (path **"Identity Governance > Access Requests > New Request"**), and a resources list.
- Primary button labels: **"Connect"** on a resource row; for supported databases
  **"Connect in the browser"**.
- Where a terminal lives: `tsh ssh`; the web **"Connect"** button opens a terminal session
  in the browser.
- CLI (exact commands): **"tsh login"**, **"tsh ls"**, **"tsh ssh"**, **"tsh status"**,
  **"tsh proxy"**. Output column labels: **"Node Name"**, **"Address"**, **"Labels"**,
  **"ID"**, **"Type"**, **"Participants"**, **"Hostname"**, **"Timestamp"**, **"Node ID"**.
- Credential step: a join token or an interactive SSO login, configured per machine under
  **"Join Methods and Tokens"**. Roles are the access currency: the request flow lists roles
  such as **"dev"** and **"analyst"**.
- Vocabulary: resources are **"nodes"**, **"servers"**, **"machines"**, **"apps"**; policy is
  expressed as **"roles"** and **"labels"** rather than IAM groups and tags.
- Access-denied wording (exact): **"If you cannot access a Teleport role or resource with
  your current Teleport permissions"**.
- Failure text: the auth log line on a rejected join is **"can not join the cluster with
  role Node, token error: token expired or not found"**, alongside **"Node ... is trying to
  join with role: Node"**.

## 10. Google Cloud Shell

- Nav / structure: a **"Cloud Shell"** item in the Google Cloud console; the docs describe it
  as **"Cloud Shell is an interactive shell environment for Google Cloud"**.
- Where a terminal lives: the Cloud Shell terminal pane in the console.
- Credential step: none of its own - it runs on the signed-in console session's IAM
  identity. The docs also surface **"Google Cloud CLI"** as the bundled tool.
- Button labels (e.g. **"Activate Cloud Shell"**, toolbar labels), the VM lifetime warning,
  and failure text: **not confirmed from primary source** - the fetched page exposed only
  the three quoted strings above. Treated as a limited-evidence product here.

## 11. Amazon CloudShell

- Nav / structure: a **"CloudShell"** action in the AWS console. The product page is titled
  **"Browser-Based Shell - AWS CloudShell"**.
- Where a terminal lives: the browser-based shell / IDE inside the console.
- Credential step: none of its own - it reuses the console session's IAM role.
- Button labels, the IDE surface, usage limits and any credential prompts: **not confirmed
  from primary source**. Treated as a limited-evidence product here.

## 12. Cloudflare Tunnel / Access (Zero Trust)

- Vocabulary (exact, from the docs): a **"tunnel"** is **"a persistent object identified by
  a UUID"**; each `cloudflared` process is a **"connector"**; your servers are the
  **"origin"** (including **"HTTP servers"**, **"SSH servers"**, **"remote desktops"**);
  **"cloudflared"** is **"a lightweight daemon in your infrastructure"** that makes
  **"outbound-only connections"**; the product area is **"Zero Trust"**.
- Where a terminal lives: `cloudflared` on the host; SSH via a mapped public hostname.
- Credential step: the console flow step is labelled **"Create a tunnel"** (a step link on
  the overview page); the agent authenticates to the Cloudflare account.
- Exact labels for **"Public Hostname"**, **"named tunnel"**, and the
  **"cloudflared tunnel login"** command: **not confirmed from primary source** - the fetched
  overview page did not contain them. Treated as limited evidence on those specifics.

## 13. ngrok

- Vocabulary (exact): **"endpoints"**, **"tunnel"**, **"agent"**, **"domain"**,
  **"reserved domain"**. Dashboard surfaces named **"Endpoints"** and **"Traffic
  Inspector"**.
- Where a terminal lives: the ngrok agent on the host; commands **"ngrok http YOUR_PORT"**,
  optional **"ngrok setup ai-agents"**.
- Credential step (exact): the authtoken from the dashboard, pasted into the CLI -
  **"ngrok config add-authtoken YOUR_AUTHTOKEN"**, described as the **"your authtoken from
  the dashboard"**. Install is **"brew install ngrok"**.
- Failure text: not confirmed from primary source.

## 14. GitHub.dev (as a Codespaces alternative)

- Covered in section 1 (GitHub Codespaces) because GitHub ships both surfaces. The
  relevant UX lesson for Stratum: github.dev states its limits outright - **"The editor
  doesn't clone the repository"**, **"Your work is saved in the browser's local storage
  until you commit it."**, **"no associated compute"**, **"won't be able to build and run
  your code or use an integrated terminal."** Codespaces, by contrast, "assigns a VM,
  configures from `devcontainer.json`, allows terminal/debug and most extensions from
  Marketplace."

---

## Cross-cutting findings

### A. How each product makes a first-time user productive

- **Codespaces**: a scripted template walkthrough. The user opens the `github/haikus-for-codespaces`
  template, presses **"Use this template"** then **"Open in a codespace"**, runs one command,
  and lands on a forwarded port (**"Open in Browser"**). Closing line: **"You've successfully
  created, personalized, and run your first application within a codespace."** A second
  path is a template gallery on **"Your codespaces"** labelled **"GitHub's templates"**.
- **Gitpod / Ona**: a single **"New Workspace"** button that opens a form already primed
  with **"context URL"** and **"Editor"**; the only extra decision is the resource class
  (**"Standard"** / **"Large"**). The editor list includes a pure-terminal option
  (**"Command Line (e.g. Vim) - Browser"**) so no IDE install is required.
- **DevPod**: the sidebar is only two items (**"Providers"**, **"Workspaces"**); the create
  form asks for **"Provider"**, **"Default IDE"**, **"Workspace Name"** and
  **"Prebuild Repository"**, and then **"Check Connection and Continue"** validates before
  anything is created. Ready-made **"quickstart examples"** are offered in place of a URL.
- **Coder**: the most explicit onboarding of the set - a six-step documented path
  (**"Install a container runtime"**, **"Install and start Coder"**, **"Initial setup"**,
  **"Create your first template and workspace"**, **"Launch your workspace"**, **"Connect
  your IDE"**) plus a checklist, and a **"Get started"** nav entry. The template is the
  blueprint and the workspace is the artifact: **"Create a template (blueprint for dev
  environments)"** / **"Launch a workspace (your actual dev environment)"**.
- **JetBrains Gateway**: a 4-step wizard (**"New Connection"** -> **"Check Connection and
  Continue"** -> **"Upload IDE and Connect"** / **"Download IDE and Connect"**) with a
  **"Test Connection"** button that proves the credential path before any install.
- **VS Code Remote - SSH**: no wizard - just the Command Palette
  (**"Remote-SSH: Connect to Host..."** then **"Remote-SSH: Add New SSH Host..."**).
- **Warp**: install then **"you'll see a terminal session ready for input"** - the account
  step is explicitly skippable, so the useful state is reachable in one launch.
- **Tailscale**: a guided web wizard (**"Welcome to Tailscale"** -> **"Business use"** /
  **"Personal use"** -> **"Let's add your first device"** -> **"Next, add a second device"**
  -> **"Take me home"**).
- **Teleport**: CLI-first (**"tsh login"** then **"tsh ls"**) or web-first (**"Connect"** on
  a resource row); access is granted by **"Access Request"** against roles.
- **ngrok / Cloudflare**: CLI-first - one install, one credential, one command
  (**"ngrok config add-authtoken YOUR_AUTHTOKEN"** then **"ngrok http YOUR_PORT"**).

### B. How they hide infrastructure behind user words (exact word pairs)

- Codespaces: **codespace** <- (VM + container + repo + devcontainer.json); **"Machine
  type"** <- VM size; **"Region"** <- datacenter region; **"prebuild"** <- prebaked image;
  **"Ports"** / **"Port Visibility"** <- port forwarding. The word "VM" survives only in
  docs internals ("VM and storage are assigned to your codespace").
- Gitpod / Ona: **workspace** <- VM; **class** <- instance type (**"Standard"** /
  **"Large"**, priced in credits); **"context URL"** <- repository; **"Editor"** <- IDE.
- DevPod: **workspace** <- the environment; **"Provider"** <- the infra backend;
  **"Machine providers"** / **"Non-machine providers"** <- VM-backed vs container-backed.
- Coder: **workspace** <- the environment; **template** <- the Terraform blueprint;
  **"preset"** <- the resource tier.
- JetBrains Gateway: **"IDE backend"** <- the remote JVM; **"JetBrains Client"** <- the thin
  local UI; **"connection"** <- the SSH session. No new noun for the server.
- VS Code Remote - SSH: **"host"** and **"remote"** - no new noun.
- Warp: **"SSH session"** - SSH itself is the abstraction; the helper is an **"SSH
  extension"**.
- Tailscale: **"machine"** (console page) / **"device"** (user-facing copy) / **"node"**
  (networking copy) for one thing, and a **"tailnet"** for the private network.
- Teleport: **"node"** / **"machine"** / **"app"** for resources, **"roles"** and
  **"labels"** for policy.
- ngrok: **"endpoint"** <- the public URL; **"tunnel"** <- the connection; **"agent"** <- the
  daemon; **"domain"** / **"reserved domain"** <- the hostname.
- Cloudflare: **"tunnel"** <- the persistent object; **"connector"** <- the agent process;
  **"origin"** <- your server; **"Zero Trust"** <- the VPN replacement framing.
- Google Cloud Shell / AWS CloudShell: **"Cloud Shell"** <- the VM, with a temporary
  lifetime; Google states it is **"an interactive shell environment for Google Cloud"**.

### C. How each product says "this needs a credential from you"

- **Codespaces**: no separate step at all - the GitHub account *is* the credential, and
  the VS Code extension "connect[s] with your GitHub account". The only non-identity gate
  is money, surfaced as **"who will pay for the codespace"**.
- **Gitpod / Ona**: a distinct admin-level step - **"Connecting Your GitHub Account"** for
  a new Gitpod user account - kept out of the create form.
- **DevPod**: an explicit, up-front provider step. **"Add Provider"** under **"Providers"**
  happens first, and **"Check Connection and Continue"** is the gate that proves the
  credential path before a workspace is created.
- **Coder**: a dedicated pre-start panel that blocks the workspace - **"Login with
  GitHub"**, **"External authentication"**, **"Authenticated"**, and **"a workspace on this
  template can't start until you authenticate, with no option to skip."** CLI fallback:
  **"Coder prints a URL to log in with GitHub."**
- **JetBrains Gateway** and **VS Code Remote - SSH**: inline form fields, never a separate
  screen - **"Authentication type"**, **"Password"**, **"Save password"**,
  **"Key pair (OpenSSH or PuTTY)"**, **"Parse config file ~/.ssh/config"**, then
  **"Test Connection"**.
- **Warp**: no credential of its own; it reuses your SSH auth. The only consent step is a
  remote-side install: **"Install Warp's SSH extension"** vs **"Continue without
  installing"**, with **"Always ask"** / **"Always install"** / **"Never install"** modes.
- **Tailscale**: two shapes, both explicit - interactive login on the first device, or a
  generated key used to **"supply the key and bypass interactive login"**
  (`sudo tailscale up --auth-key=...`), minted in the console via **"Generate auth key"**
  with **"Enable Ephemeral"** / **"Enable Pre-approved"** / **"Enable Tags"**.
- **Teleport**: a join token on the machine side, configured under **"Join Methods and
  Tokens"**, or an interactive SSO login.
- **ngrok**: the authtoken is pasted into the CLI config - **"ngrok config add-authtoken
  YOUR_AUTHTOKEN"**, taken **"from the ngrok dashboard"**.
- **Cloudflare**: the `cloudflared` connector authenticates to the Zero Trust account;
  the console step is **"Create a tunnel"**. Public-hostname mapping labels are not
  confirmed from primary source.
- **Google Cloud Shell / AWS CloudShell**: no credential step at all - the console session
  is reused.

### D. Most common onboarding complaints (real, fetched)

1. **Tailscale** - a new account cannot reach the auth-key page. Visiting
   `https://login.tailscale.com/admin/authkeys` redirects to
   `https://login.tailscale.com/admin/welcome`, which shows **"Waiting for the first
   device"**. Community reports say you must connect **two** devices before auth keys
   become available, forcing users to enrol machines they did not want; one user asked for
   a **"Skip"** button on the welcome page. Issue labelled `bug` / `web-ui`, open with no
   assignee. (https://github.com/tailscale/tailscale/issues/16217)
2. **DevPod** - a pre-existing `~/.ssh/config` silently breaks the connection. If the file
   contains a wildcard block such as `Host *` with `User root` *before* DevPod's entry,
   SSH prefers the earlier setting and the VS Code connection fails while the browser
   editor still works. The brand-new reporter said this "nearly made me hit 'uninstall'"
   and that they "initially thought 'the product simply doesn't work'". Maintainer
   response: DevPod appends deliberately because **"prepending would be very prone to
   unexpected side effects"**; the escape hatches are
   `devpod context set-options -o SSH_CONFIG_PATH=./your_file` and
   `devpod up --ssh-config=./your_file`. Closed via PR #979.
   (https://github.com/loft-sh/devpod/issues/899)
3. **Teleport** - failed machine joins are undiagnosable by default. Auth logs show
   **"can not join the cluster with role Node, token error: token expired or not found"**
   and **"Node ... is trying to join with role: Node"** but only UUIDs - no hostname, no
   source IP, and the attempted token is not logged. Maintainer response confirms Teleport
   **"does not currently log the IP or other details about join attempts"**, so the
   workaround is to correlate with `ss` or `iptables` externally.
   (https://github.com/gravitational/teleport/discussions/28990)
4. **Codespaces** - the failure surface is wide and the copy is blunt: **"503 service
   unavailable"**, **"Oh no, it looks like you are offline"**, **"We were unable to
   authenticate your connection"**, and idle shutdown after 30 minutes.
   (https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-your-connection-to-github-codespaces)
5. **Codespaces / github.dev confusion** - the most common conceptual complaint is that
   github.dev looks like a Codespace but has no compute: **"no associated compute"**,
   **"won't be able to build and run your code or use an integrated terminal."**
   (https://docs.github.com/en/codespaces/the-githubdev-web-based-editor)
6. **DevPod + JetBrains** - tracked defect title **"Starting Intellij through JetBrains
   Gateway never finishes"** (loft-sh/devpod #886); JetBrains tracker titles
   **"Failed to parse output markers from /bin/bash -lc ...""** (CWM-4431) and **"Faild to
   connect to IDE Backend"** (GTW-714). Titles only - bodies not fetched.

---

## URLs used

- https://docs.github.com/en/codespaces - Codespaces docs index, getting-started links
- https://docs.github.com/en/codespaces/developing-in-a-codespace - codespace definition, editor choices
- https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository - "New with options", "Create codespace", field labels
- https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace - "Your codespaces", "New codespace", row actions
- https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace - "PORTS" tab, port visibility labels
- https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-in-visual-studio-code - Remote Explorer section, extension name
- https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-your-connection-to-github-codespaces - exact failure strings
- https://docs.github.com/en/codespaces/getting-started/quickstart - template walkthrough, port notification
- https://docs.github.com/en/codespaces/the-githubdev-web-based-editor - github.dev limits, "Commit & Push"
- https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/setting-up-your-repository/facilitating-quick-creation-and-resumption-of-codespaces - "Create codespace" page wording
- https://docs.github.com/en/codespaces/managing-your-codespaces - codespace management section links
- https://github.com/features/codespaces - GitHub global nav only, no product labels
- https://www.gitpod.io/docs - 308 redirect to ona.com/docs
- https://ona.com/docs - sign-in landing, no UI labels
- https://ona.com/docs/classic/user/configure/workspaces/workspace-classes - "New Workspace", Standard/Large classes
- https://ona.com/docs/classic/user/references/ides-and-editors/overview - exact editor list, command-line options
- https://ona.com/docs/classic/user/configure/workspaces/overview - "gp" CLI references
- https://github.com/gitpod-io/gitpod-docs/blob/master/src/60_Dashboard.md - dashboard sections and Start/Open/Stop
- https://devpod.sh/docs/getting-started/quickstart-jetbrains - sidebar, "+ Add", "+ Create", "Check Connection and Continue"
- https://devpod.sh/docs/developing-in-workspaces/create-a-workspace - create form field labels
- https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace - devpod up/ssh/ide commands
- https://devpod.sh/docs/managing-providers/what-are-providers - provider vocabulary, machine vs non-machine
- https://github.com/loft-sh/devpod/issues/899 - SSH config onboarding complaint
- https://coder.com/docs/user-guides/workspace-management - "Templates"/"Workspaces" tabs, "Create workspace", "Actions"
- https://coder.com/docs/user-guides/workspace-access - terminal, SSH, CLI, IDE access paths
- https://coder.com/docs/user-guides/workspace-access/web-terminal - "Terminal" button, 5-minute session lifetime
- https://coder.com/docs/admin/users - password vs SSO, "coder login" URL
- https://coder.com/docs/admin/templates - "Templates are written in Terraform"
- https://coder.com/docs/admin/templates/parameters - template parameter field labels
- https://coder.com/docs/@main/tutorials/quickstart - six-step onboarding checklist
- https://coder.com/docs/get-started/customize-your-template/authenticate-to-github.md - "Login with GitHub" blocking rule
- https://coder.com/docs/get-started/customize-your-template.md - "Create workspace" button
- https://coder.com/docs/get-started - exact dashboard nav labels
- https://www.jetbrains.com/help/idea/remote-development-a.html - Gateway wizard steps, SSH field labels
- https://code.visualstudio.com/docs/remote/ssh - "Remote-SSH: Connect to Host...", ssh config keys
- https://code.visualstudio.com/docs/remote/troubleshooting - "Remote-SSH: Show Log"
- https://docs.warp.dev/ - docs landing sections
- https://docs.warp.dev/quickstart - install commands, first-launch wording
- https://docs.warp.dev/terminal/warpify/ssh/ - SSH extension prompt, install modes, host requirements
- https://tailscale.com/kb/1081/cli - machine/device vocabulary, CLI flags
- https://tailscale.com/kb/1028/key-management - key expiry, --force-reauth
- https://tailscale.com/docs/features/access-control/auth-keys - "Generate auth key", toggles, --auth-key
- https://tailscale.com/docs/how-to/quickstart - first-device wizard labels, invite labels
- https://github.com/tailscale/tailscale/issues/16217 - auth-key onboarding complaint
- https://goteleport.com/docs/connect-your-client/teleport-clients/tsh.md - tsh commands and output columns
- https://goteleport.com/docs/connect-your-client/teleport-clients/web-ui - "Connect", "Active Sessions"
- https://goteleport.com/docs/connect-your-client/teleport-clients/request-access - "Access Request", roles
- https://github.com/gravitational/teleport/discussions/28990 - join-failure logging complaint
- https://docs.cloud.google.com/shell/docs - Cloud Shell definition only
- https://docs.aws.amazon.com/cloudshell/latest/userguide/cloudshell-intro.html - AWS CloudShell title only
- https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/ - tunnel/connector/origin vocabulary
- https://ngrok.com/docs/ - ngrok vocabulary, authtoken command
- https://ngrok.com/docs/getting-started/ - install, authtoken, "ngrok http"

### Fetched but 404 / no label content (recorded so the gap is explicit)

- https://www.jetbrains.com/help/gateway/ - standalone Gateway docs root not found
- https://www.jetbrains.com/help/devpod/quick-start.html - old DevPod docs root not found
- https://devpod.sh/docs/providers/providers - old provider-list path not found
- https://devpod.sh/docs/developing-in-workspaces/secrets - secrets page not found at this path
- https://docs.github.com/en/codespaces/developing-in-a-codespace/using-a-codespace - old path 404
- https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/customizing-your-dev-environment-for-codespaces - 404
- https://docs.github.com/en/codespaces/developing-in-a-codespace/connecting-to-a-codespace-from-a-desktop-app - 404
- https://coder.com/docs/user-guides/dashboard - 404
- https://coder.com/docs/admin/external-authentication - 404
- https://coder.com/docs/admin/templates/parameters - reachable but no field list
- https://goteleport.com/docs/enroll-resources/machine-intro/ - 404
- https://docs.warp.dev/terminal/getting-started/warp-drive - 404
