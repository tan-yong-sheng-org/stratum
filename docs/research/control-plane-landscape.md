# Local-to-cloud control-plane landscape for the stratum control-plane decision

Research ticket: "What already exists to let a local coding agent drive remote
or cloud agents, and what would stratum have to beat?"

Decision it feeds: whether stratum's origin/component/client axes describe a
position that anything on the market already occupies, and what stratum would
have to beat to be worth building.

This document EXTENDS `docs/research/web-ui-peer-landscape.md` on the
`research/web-ui-peers` branch (2018 lines, 18 products: Daytona, Coder,
GitHub Codespaces, Gitpod/Ona, Anyscale, HCP Terraform, Pulumi ESC, AWX/AAP,
Fleet.dev, Runpod, Vast.ai, Fly.io, HashiCorp Nomad, Sentry, Datadog, Home
Assistant, Cockpit, Talos/Sidero Omni, MeshCentral). That document surveys the
WEB UI of fleet-management and remote-dev tools. This one surveys the
AGENT-TO-AGENT and CLOUD-SANDBOX axis it does not cover: remote MCP servers,
agent-to-agent protocols, hosted coding agents, open-source agent harnesses,
and the compute-sandbox vendors whose MCP servers provision or drive remote
sandboxes. Where a product appears in both (Daytona, Coder), this document
covers only the control-plane angle and cross-references the prior one; it does
not re-derive the web UI findings.

## Sections

1. Answer up front: what stratum would have to beat
2. Hosted / cloud coding agents
3. Open-source agent harnesses
4. MCP infrastructure and agent-to-agent protocols
5. Cursor Cloud Agents
6. Sandbox vendors and the MCP servers that provision or drive remote sandboxes
7. Fleet semantics: control planes that manage many machines
8. Extension support matrix
9. Cross-vendor verification appendix

## Method and evidence rule

Only primary sources are used: official documentation, product and pricing
pages, API references, official source repositories, official changelogs, and
official announcements. Third-party blog posts, aggregator write-ups and
listicles are not used as evidence; where no primary source exists for a claim
the document says so. Every non-obvious claim about a product carries a URL
and the date it was checked (2026-12-21 unless stated otherwise). Where a claim
could not be confirmed from a primary source it is marked "not verified from a
primary source" or "not public" rather than guessed.

Every price, license, feature and position below was checked on 2026-12-21.
Prices and plans change; treat every number as a point-in-time observation.

Quotes are verbatim except for dashes: em dashes and en dashes inside quoted
text are normalised to " - " so this document stays plain ASCII. No other
character in a quote is changed.

## Stratum's own position (what this is measured against)

Stated from the repository at `origin/develop` (`de89eac`), not from memory.

- Stratum is a Go 1.24 CLI, module `github.com/tan-yong-sheng/stratum`, that
  "manages a fleet of coding-agent hosts from one configuration" (README.md).
  It "describes what should be on each machine and makes it so" and "replaces
  a bash kit (`remote-agent-bootstrap`) that did the same thing in shell"
  (README.md).
- Three plugin axes, named for where the code runs: origins
  (`config/origins/` - how a machine comes to exist and how to reach it),
  components (`config/components/` - what is on the target host), clients
  (`config/clients/` - what on the laptop points at a host). A fourth,
  data-only axis, stacks, contributes machines, components, clients and
  settings (README.md).
- Five component kinds, discriminated by `kind`: `install`, `agent`, `sync`,
  `configure`, `package` (README.md at `origin/develop`, `de89eac`, and
  GLOSSARY.md). The `package` kind is in the code
  (`internal/config/config.go`: `KindPackage = "package"`) and in the README
  on `develop`, but the README on `main` still lists only four kinds; the
  repo's own issue "Align the repo's vocabulary with the new glossary" tracks
  that README, and it does not change the count.
- Verbs are all CLI: `config validate`, `config show`, `plan`, `apply`,
  `update`, `delete`, `graph`, `status`, `inventory`, `doctor`, `start`,
  `stop`, `snapshot save|list`, `version` (cmd/stratum/main.go usage text).
  There is no daemon, no reconciler and no server: `apply` and `update` are
  imperative and one-shot, and `status` reports drift after the fact.
- Fleet knowledge is LAPTOP-LOCAL. The per-machine lockfile lives at
  `<config-dir>/locks/<machine>.toml` (ADR-003, `docs/adr/ADR-003-lockfile-per-machine.md`),
  beside `config.toml`, `auth.json` and `client-ssh/` in `~/.config/stratum/`
  (`config/README.md`). Plugin code lives separately in `~/.stratum/kit/`
  (ADR-002). A machine's own `~/.config/stratum/` holds only `machine.env`
  and `stratum.json`, "never on the control plane" (`config/README.md`).
- Machine identity is the config key, which ADR-011 requires to match the
  vendor-side name, guarded by a `create` guard and a planned `rename` verb
  (`docs/adr/ADR-011-machine-identity.md`). Origin lifecycle is either owned
  (stratum creates the machines) or adopted (stratum manages machines that
  already exist) (`docs/adr/ADR-008-origin-lifecycle-owned-vs-adopted.md`,
  GLOSSARY.md).
- Agents declare capabilities; components ask for them
  (`docs/adr/ADR-009-agent-capabilities.md`). This is the axis closest to a
  "control plane" in the fleet sense, and it is still config-driven, not
  server-driven.
- OPEN SOURCE STATUS: the repository is PUBLIC on GitHub
  (`github.com/tan-yong-sheng/stratum`, `visibility: PUBLIC`, `license: null`
  via `gh repo view --json visibility,isPrivate,licenseInfo` on 2026-12-21)
  and there is NO LICENSE file anywhere in the tree at `origin/develop`
  (`git ls-tree -r --name-only origin/develop | grep -i licen` returns
  nothing). No file in the repo states an open-source license. So stratum's
  "open-source promise" is, as of this date, a public repository without an
  OSI license. Every license comparison below is measured against that fact,
  not against an assumption.
## Answer up front: what stratum would have to beat

This section answers the ticket's question directly: what already exists to let a
local coding agent drive remote or cloud agents, and what stratum would have to
beat to earn a place. Everything below is drawn from the sections that follow,
each of which carries its own URLs and access dates.

### The short answer

**What exists.** More than a dozen products let a local coding agent hand work to
something remote. Every one of them sells the same underlying thing in a
different wrapper: **a session on a machine the vendor owns**. Claude Code's
cloud sessions, Codex Cloud, Cursor Cloud Agents, E2B sandboxes, Modal,
Browserbase and Vercel all expose "run this task somewhere else" - and in every
case the machine behind it is invisible, rented per task and reclaimed
afterwards.

**What stratum would have to beat.** Three incumbents, each strong on one axis
and empty on the others:

| Incumbent group | Owns | Does not own |
| --- | --- | --- |
| Hosted agent vendors (Claude Code, Codex, Cursor Cloud Agents) | the model, the runtime, the session, the billing | the machine, its identity, its lifecycle, what is installed on it |
| Sandbox and compute vendors (E2B, Modal, Browserbase, Vercel) | the box, the per-second price, the ephemeral lifecycle | what runs in it, how it converges, who owns it after the task |
| Fleet control planes (Tailscale, Teleport, Argo CD, Flux) | machine identity, desired-state convergence, survival of the machine | the coding agent, the session, the client |

No product in this landscape holds all three at once. But the sharper finding,
and the one that bears hardest on the positioning question, is narrower:

**The remote-execution trigger path is not MCP.** Every vendor here *consumes*
MCP inside the session. Exactly one product *exposes* a remote-MCP surface for
driving remote work, and it gates it behind an Enterprise flag. The details are
in "Finding 2" below, and they are load-bearing.

### Finding 1: the unit on offer is a session, not a machine

**Claude Code (Anthropic).** The remote surfaces are `claude --cloud`,
`claude remote-control` and `claude mcp serve`; the self-hosted runner registers
with an environment id of the form `ccpool_...` and carries a `--capacity`, and
Anthropic's control plane schedules sessions onto it. That is the strongest
origin analogue in the whole cluster - you deploy the runner, it registers, it
is scheduled onto. It falls short because an environment is still a *config*
that sessions select rather than a first-class machine with a lifecycle: there
is no per-machine `exists/list/create/delete` in the public API, no runner
inventory, and no adoption-versus-ownership distinction (Anthropic never asks
whether it should own the box or adopt an existing one). There is also no
per-runner lockfile recording what was installed - the runner image you build
yourself carries the language runtimes, compilers, package managers and MCP
sidecars, and the setup script runs once per VM rather than being reconciled.

**OpenAI Codex.** `codex --remote`, `codex remote-control pair` and
`codex exec` drive work remotely; Codex Cloud environments are OpenAI-hosted
per-task containers. The machine is OpenAI's.

**Cursor Cloud Agents.** The entry points are the web app, Slack, Microsoft
Teams and Jira. The built-in cloud MCP is explicitly for diagnostics:
"transcripts, run events, environment details, and setup logs".

The common shape is that the **session is the product**. The machine is the
vendor's, configured by the vendor, in the vendor's image, against the vendor's
billing. Nothing in the public surface lets a third party state "this machine,
with these components, on this client" - which is precisely stratum's
origin/component/client triple, and precisely the thing a user pins in
`config/config.toml` for months.

### Finding 2: the trigger path is a CLI or a vendor RPC, not MCP

This is the finding that bears directly on the idea of letting a local coding
agent trigger cloud agents over the MCP protocol.

What the vendors actually expose, in the direction that matters (local agent
driving remote work):

- **Claude Code** exposes a remote MCP surface with exactly **one tool**.
  `claude mcp serve --transport streamable-http --port 3000` serves
  `http://localhost:3000/mcp` with a single `prompt` tool, parameters
  `prompt`, `allowedTools`, `permissionMode`, `maxTurns`, `add-dir`. That is a
  prompt proxy, not a remote-execution channel.
- **Cursor**'s built-in cloud MCP is diagnostics-only, as quoted above.
- **OpenAI removed its MCP server.** The Codex docs state: "The `codex
  mcp-server` command and the standalone `codex-mcp-server` binary have been
  removed", and "The app server uses its own JSON-RPC protocol. It isn't an MCP
  server or a drop-in replacement for an MCP client". The replacement is a
  vendor-specific RPC. One caveat, flagged rather than smoothed over: the
  `openai/codex` repo still refers to `codex mcp-server` in
  `.github/scripts/issue_labeler.py`, so that script is stale or describes a
  different surface. The official docs quote is the authoritative one.
- **E2B moved the other way too.** Its MCP server repository
  (`github.com/e2b-dev/mcp-server`) is archived, its README reads "**Deprecated:**
  This project is no longer actively maintained", the transport is stdio only,
  and the tool surface is exactly one tool, `run_code`. The supported path is
  "SDK tool calling, not MCP".
- **OpenHands is the one real counterexample**, and it is worth naming
  precisely. Its external MCP server is FastMCP over Streamable HTTP with tools
  `start_task`, `get_task` and `send_message`, and it is switched on by an
  `ENABLE_EXTERNAL_MCP` flag. That is exactly the shape the MCP-based trigger
  idea describes: a local agent starts a remote task and sends it messages. It
  is gated behind the Enterprise plan.

So the pattern is: **MCP is the tool-wiring layer** (how a session reaches an
external tool), while the **remote-execution layer** is a CLI flag, a CLI
subcommand, or a vendor-specific RPC (`codex app-server`, `wss://`). OpenHands
proves the MCP trigger path can be built and sold, and proves it gets sold as
an Enterprise feature of a hosted product, not as the default way to reach a
machine you own.

The conclusion for stratum is not "avoid MCP". It is that **the trigger
surface should be stratum's own**: an origin plugin that knows how to create a
machine at a given vendor, plus the component and client axes stratum already
has. A surface that speaks one protocol is a plugin problem, and stratum's
plugin axes are the right place for it.

### Finding 3: what the control planes own, and what stratum does not

Every product above was tested against four fleet questions: MANY (manages many
machines), IDENTITY (a stable named addressable identity per machine),
CONVERGE (desired state versus actual state, drift detection, idempotent
reconciliation) and SURVIVE (the fleet survives a machine disappearing).

The incumbents answer SURVIVE by externalizing state: Argo CD to a Git
repository, Flux to Git plus a controller, Teleport to its own auth service,
Tailscale to its coordination server.

Stratum's fleet knowledge is **laptop-local**. The per-machine lockfile lives
at `<config-dir>/locks/<machine>.toml` (ADR-003) beside `config.toml` in
`~/.config/stratum/`; a machine's own `~/.config/stratum/` holds only
`machine.env` and `stratum.json`, "never on the control plane". There is no
daemon, no reconciler and no server: `apply` and `update` are imperative and
one-shot, and `status` reports drift after the fact.

That is the single clearest gap in the current codebase, and it sits on the
axis where the incumbents are strongest. If the laptop that ran `stratum apply`
is gone, the lockfile is gone with it.

### Finding 4: the gap nobody in this landscape fills

Combining the three findings, the unoccupied product space is:

> A first-class machine - yours to own or to adopt - that a declarative
> configuration converges, that a local agent can trigger work on, and whose
> fleet knowledge survives the laptop that created it.

Scored against what exists today:

| Capability | Hosted agent vendors | Sandbox vendors | Fleet control planes | Stratum today |
| --- | --- | --- | --- | --- |
| Per-machine lifecycle (`exists/list/create/delete`) | No | Partial (ephemeral create only) | Partial | Partial |
| Ownership versus adoption of an existing machine | No | No | No | Yes (ADR-008) |
| Declarative components with a per-machine lockfile | No (setup script, run once per VM) | No | No (config, not agent components) | Yes (ADR-003) |
| Desired-state convergence, idempotent reconcile | No | No | Yes | No (imperative, one-shot) |
| Fleet survives the control-plane host | Yes (vendor runs it) | No (ephemeral) | Yes (externalized) | No (laptop-local) |
| Trigger surface owned by the tool | No (vendor CLI/RPC) | No (vendor API/SDK) | No | Partial (client axis) |
| Works with any local agent client | No | No | No | Yes (client axis) |

Two rows are stratum's today and are the reason the project is worth
positioning at all: ownership versus adoption, and the declarative component
taxonomy with a per-machine lockfile. Two rows are the gaps that have to close
for the positioning to hold: convergence and survival.

The honest summary: **stratum already owns the parts of the wedge that nobody
else has built, and has not built the parts that everybody else has.** The
recommendation that follows from this document is to close those two rows -
converge and survive - rather than to add a trigger protocol, because the
trigger protocol is the row that OpenHands has already sold and gated.

### What this document does not settle

- **Device use on remote hosts** (Android device farms, InstaBox, Sandscale,
  ephemeral shells) is not covered here. It is a separate decision ticket
  ("Device use on remote hosts") because the fleet answers differ for a device
  farm than for a compute sandbox: a device has a durable identity and an
  operator in the loop, and a phone is not reclaimable per task.
- **The commercial mechanism** is a separate decision ticket ("The commercial
  mechanism"). This document supplies the economic shape of the incumbents, not
  the pricing.
- **The open-source harnesses** are covered in their own section, which
  establishes that stratum's nearest substitutes on the "what runs on the
  host" axis are all local-first, and that the one harness with a real
  remote-machine story (OpenHands) reaches it through an Enterprise MCP
  server rather than through a declarative configuration of adopted machines.
- **Claims that could not be verified from a primary source** are marked in
  place. The cross-vendor verification appendix lists the license matrix and
  the official MCP Registry presence for every product named here.
## Hosted / cloud coding agents

Primary-source landscape of tools that let a LOCAL coding agent (or a human) drive REMOTE / CLOUD coding agents.

**Access date for every claim below: 2026-12-21.** All URLs were fetched on that date.

### Scope and assumptions

- "Cluster" here is **hosted / cloud coding agents**: products where the agent's execution environment lives in the vendor's cloud (or in a customer's own cloud), as opposed to a locally-run CLI.
- The comparison baseline is **stratum**, a Go CLI that manages a fleet of coding-agent machines from one config, along three plugin axes:
  - **origins** - where a machine lives (a hosted compute account, a box provider, an SSH host, your laptop).
  - **components** - what software is on the machine (kinds: `install`, `agent`, `sync`, `configure`).
  - **clients** - what on your laptop points at a host (e.g. an SSH config entry, a tunnel).
  - A fourth data-only axis, **stacks**, is a named preset that contributes machines and the components/clients/settings they carry.
- **Stratum's fleet semantics, the four questions asked of every product below:**
  1. **MANY MACHINES** - does the product manage a fleet (many machines/environments) rather than one?
  2. **MACHINE IDENTITY** - does it hold a durable identity per machine/environment (an id that survives the process)?
  3. **CONVERGE CONFIG** - does one declarative config get applied across many machines, so drift is corrected?
  4. **SURVIVE A MACHINE DISAPPEARING** - is state externalized to a control plane so work can resume after the machine is gone, or is state lost with the machine?

#### Vocabulary: "sandbox" is ambiguous, so every use below is labelled

This document uses a fixed taxonomy. Where a vendor uses the word "sandbox", the label in parentheses says which of the four it actually means:

1. **(H1) Hosted compute box sold by the hour** - a rented VM/container you pay for by time.
2. **(H2) Agent harness OS-level isolation** - the harness sandboxing the agent's own tool execution (seccomp/bubblewrap/namespaces/landlock) on a machine someone else owns.
3. **(H3) Ephemeral shell / one-shot container** - a short-lived execution box spun up for one task, then discarded.
4. **(H4) Device farm** - a fleet of physical or virtual devices for UI/device testing.

Do not blur these. "Claude Code sandbox" (a local OS-level sandbox) is (H2); "a Claude Code cloud session" is (H3)-with-a-saved-config, and is **not** (H1) because Anthropic says "there's no separate charge for the cloud VM".

---

### Claude Code (Anthropic) - remote and cloud surfaces

#### (a) What it calls itself and the job it claims

- The cloud product is called **Claude Code on the web** and the doc page title is **"Use Claude Code in the cloud"**.
  - https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21) - verbatim: "Run Claude Code sessions in the cloud from your browser, phone, Desktop app, or terminal, move them with `--cloud` and `--teleport`, and auto-fix pull requests."
  - Same page, verbatim: "A cloud session is a Claude Code session that runs on cloud infrastructure. By default it runs on infrastructure Anthropic manages, or on your organization's self-hosted environment when routed there."
- The local session driver is **Remote Control**.
  - https://code.claude.com/docs/en/remote-control (accessed 2026-12-21) - verbatim: "Continue a local Claude Code session from your phone, tablet, or any browser using Remote Control. Works with claude.ai/code and the Claude mobile app."
- The automation surface is **cloud scheduled tasks** (formerly "routines").
  - https://code.claude.com/docs/en/routines (accessed 2026-12-21) - verbatim: "Put Claude Code on autopilot. Create scheduled tasks, formerly routines, that run in the cloud on a schedule, on API calls, or on GitHub events."
- The multi-session surface is **Projects**.
  - https://code.claude.com/docs/en/claude-projects (accessed 2026-12-21) - verbatim: "Let Claude coordinate ongoing work with Projects" / "Hand Claude a stream of related tasks in one conversation and let it run them as parallel cloud sessions that share repositories, instructions, and memory."
- Anthropic's own framing of the whole remote surface set, verbatim, from the Remote Control page's comparison table: "Claude Code offers several ways to work when you're not at your terminal. They differ in what triggers the work, where Claude runs, and how much you need to set up."
- The product line itself, from the CLI repo description (https://api.github.com/repos/anthropics/claude-code, accessed 2026-12-21): "Claude Code is an agentic coding tool that lives in your terminal, understands your codebase, and helps you code faster by executing routine tasks, explaining complex code, and handling git workflows - all through natural language commands."

#### (b) How a local agent or human drives remote/cloud agents

**Where the agent runs.** Two clearly separated execution locations:
- **Cloud session**: runs on "infrastructure Anthropic manages" by default, or on your own infrastructure when routed to a self-hosted environment. https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
- **Remote Control session**: "Claude keeps running locally the entire time, so your code execution and filesystem access stay on your machine." https://code.claude.com/docs/en/remote-control (accessed 2026-12-21)

**Driving surfaces, in order of how directly a local process can drive them:**

1. **CLI flag -> create a cloud session from the terminal.**
   - `claude --cloud "Fix the authentication bug in src/auth/login.ts"`, verbatim: "This creates a new cloud session on claude.ai. The cloud VM clones your current directory's GitHub remote at your current branch, so push first if you have local commits."
   - "`--cloud` works with a single repository at a time. The task runs in the cloud while you continue working locally." and "**Run tasks in parallel**: each `--cloud` command creates its own cloud session that runs independently".
   - https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
2. **CLI flag -> send a message into an existing cloud session (the closest thing to an agent-to-agent call).**
   - Verbatim: "From the CLI, session handoff is one-way: you can pull cloud sessions into your terminal with `--teleport`, but you can't push an existing terminal session to the cloud. The `--cloud` flag with a task description creates a new cloud session for your current repository. With `-p` and a session ID or claude.ai/code URL it instead queues a message into that existing session."
   - Error table entry, verbatim: "`Attaching to an existing cloud session is not enabled for your account.` | You ran `--cloud <session-id>` without `-p`. Send the message with `claude -p \"your message\" --cloud <session-id>`."
   - https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
3. **HTTP API trigger on a scheduled task (the one documented machine-to-machine HTTP surface).**
   - Verbatim: "An API trigger gives a scheduled task a dedicated HTTP endpoint. POSTing to the endpoint with the task's bearer token starts a new session and returns a session URL. Use this to wire Claude Code into alerting systems, deploy pipelines, internal tools, or anywhere you can make an authenticated HTTP request."
   - Mechanism labels verbatim: "**Fire URL**" and "**Token**"; "Send the token in the `Authorization: Bearer` header when you POST to the URL." and "Each scheduled task has its own token, scoped to triggering that task only."
   - Limitation, verbatim: "You can't add an API trigger or manage its token from the CLI."
   - https://code.claude.com/docs/en/routines (accessed 2026-12-21)
4. **GitHub event trigger on a scheduled task.** Verbatim: "A **GitHub event** trigger runs the task when a matching repository event occurs" (example given: "`pull_request.opened`"). https://code.claude.com/docs/en/routines (accessed 2026-12-21)
5. **Scheduled-task creation from the CLI.** Verbatim: "Run `/schedule` in any session to create a scheduled task conversationally." Alias: "`/routines`". https://code.claude.com/docs/en/routines (accessed 2026-12-21)
6. **Auto-fix pull requests (GitHub as the trigger, cloud as the worker).** Verbatim: "**From your terminal**: run `/autofix-pr` while on the PR's branch. Claude Code detects the open PR with `gh`, spawns a cloud session, and turns on auto-fix in one step". Also "**From the mobile app**: tell Claude to auto-fix the PR". https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
7. **Claude Code exposed as an MCP server (a local agent driving Claude Code).** Verbatim command: `claude mcp serve --transport streamable-http --port 3000`, endpoint `http://localhost:3000/mcp`; SSE variant `claude mcp serve --transport sse --port 3000`, endpoint `http://localhost:3000/sse`. The server exposes a single tool whose parameters are `prompt`, `allowedTools`, `permissionMode`, `maxTurns`, `add-dir`. https://code.claude.com/docs/en/mcp (accessed 2026-12-21)
8. **Remote Control server mode (a local agent exposing a live local session to the web/mobile surface).** Verbatim command: `claude remote-control`, alias "`claude rc`"; "The process stays running in your terminal in server mode, waiting for remote connections." https://code.claude.com/docs/en/remote-control (accessed 2026-12-21)
9. **Channels (push events into a running session from outside).** Verbatim: "A channel is an MCP server that pushes events into your running Claude Code session, so Claude can react to things that happen while you're not at the terminal." Installed as a plugin; "Telegram, Discord, and iMessage are included". https://code.claude.com/docs/en/channels (accessed 2026-12-21)
10. **Self-hosted environments (the customer-operated "origin" for cloud sessions).** Verbatim: "A self-hosted environment executes Claude Code cloud sessions on infrastructure your organization operates." and "Self-hosted environments are in public beta on Team and Enterprise plans and are off by default." https://code.claude.com/docs/en/self-hosted-environments (accessed 2026-12-21)

**Self-hosted environments in detail - the closest thing in this cluster to a fleet you operate.** (https://code.claude.com/docs/en/self-hosted-environments-deploy, accessed 2026-12-21)
- Verbatim: "A self-hosted environment runs Claude Code cloud sessions on runners you deploy inside your network".
- The runner is a CLI you run on your own machine: `claude self-hosted-runner --environment-secret-file ... --base-dir ... --use-anthropic-git-proxy`. Verbatim: "the runner authenticates with the environment secret rather than interactive OAuth".
- An environment is addressed by an id of the form `ccpool_...`: `claude -p "Fix the login bug" --environment ccpool_abc123 --output-format json`.
- Capacity is per runner: "The runner uses `--capacity` to cap how many sessions it runs at once. It doesn't divide CPU or memory between them."
- Sizing, verbatim: "Memory: a request and a limit of 4 GiB each"; "CPU: a request of 2 CPUs and a limit of 4 CPUs". Version floor, verbatim: "Claude Code version 2.1.224 or later, or 2.1.229 or later to serve Claude Tag sessions". Architectures: `linux-x64`, `linux-arm64`, `linux-x64-musl`, `linux-arm64-musl`.
- **You build the machine image yourself.** Verbatim: "Anthropic doesn't publish a pre-built runner image. Build your own around the `claude` binary", layering in "whatever toolchain your repositories need: language runtimes, compilers, package managers, and MCP sidecars."
- **Machine-level lifecycle hooks exist**: `checkout`, `post-session`, `command`, `spawn-runner`.
- **Failover across machines is built in.** Verbatim: "If a runner dies mid-session, the server requeues the session and another runner in the environment picks it up."
- **Scaling has a documented constraint.** Verbatim: "Because of the one-owner-per-runner lock, the minimum replica count is the number of users and Claude Tag agents you expect to be active concurrently".
- **Known loss**: "resumed sessions lose unpushed work" - a released session "resumes at its next message, without the work it hadn't pushed".
- Idle retention, verbatim: "To keep an idle session until processes it left on your host finish, such as `nohup` jobs, start the runner with `--hold-idle-file`" (requires Claude Code v2.1.311 or later).
- Sandbox label: a self-hosted runner is **none of H1-H4**. It is not a vendor-sold hourly box (H1), not the agent harness's own OS-level sandbox (H2), not an ephemeral shell (H3), not a device farm (H4) - it is a long-lived machine the customer owns and operates, running the agent directly.

**SSH sessions in Claude Desktop - the closest stratum analogue in this entire landscape.** (https://code.claude.com/docs/en/desktop-ssh.md, accessed 2026-12-21)
- Verbatim: "An SSH session runs Claude Code on a remote machine, such as a dev box or a cloud VM, while you work in Claude Desktop on your computer. Use one to work with the code on that machine, or to leave a task running after you close your laptop."
- The agent runs **on your machine, not in Anthropic's cloud**. This is the inverse of the cloud-session model: you own the box; Anthropic ships the CLI onto it.
- **Desktop is the client on your laptop.** Verbatim: "To start a session on a remote machine, add an SSH connection in Claude Desktop, choose a folder on that machine, and send your task."
- The host field takes your **existing SSH config**: "A name from `~/.ssh/config`, such as `devbox`"; "A `user@hostname` address, such as `dev@build.example.com`"; "An `ssh` command that sets only a port, a user, or a key file, such as `ssh -p 2222 -i ~/.ssh/id_ed25519 dev@build.example.com`". Desktop "connects by running the `ssh` program on your computer, so it uses your SSH config, keys, SSH agent, and jump host."
- **It installs the agent and a helper on the remote machine.** Verbatim: "When you first connect, Claude Desktop installs Claude Code and a helper program in `~/.claude/remote/`." Remote machine requirements are stated as a table: "Platform | Linux, macOS, or Windows on x86_64 or arm64"; "SSH server | SFTP enabled"; "Home directory | About 1 GB free, on a file system that isn't mounted `noexec`".
- **It syncs components, one way.** Verbatim: "when each session starts, Desktop copies most of your enabled user-scope plugins, and most of your Claude account's plugins and skills, to the remote machine." It explicitly does **not** sync the rest: "Claude Desktop doesn't copy the following from your computer, so set them up on the remote machine, then start a new session" - including "Skills in `~/.claude/skills/`", "Hooks and settings in `~/.claude/settings.json`", "MCP servers in `~/.claude.json` or a project's `.mcp.json`", and "Git credentials".
- **Machine identity is SSH's, not Claude Code's.** Verbatim: "A host key proves which machine you're connecting to." There is no Anthropic-side machine id for an SSH session.
- **Survival is explicitly bounded.** Verbatim: "The task stops if the remote machine restarts, or if that machine ends your processes when your SSH connection closes". And: "When you close your laptop, go offline, or quit Claude Desktop, your task can keep running on the remote machine. If you archive or delete the session while Desktop is connected, the task stops."
- **Org-level fleet controls** (https://code.claude.com/docs/en/desktop-ssh-admin.md, accessed 2026-12-21): managed settings give you `sshHostAllowlist` ("Limit SSH sessions to approved hosts", e.g. `"sshHostAllowlist": ["*.devboxes.example.com", "bastion.example.com"]`), `sshConfigs` (org-wide saved SSH connections: "To give every user a saved SSH connection, add an entry to the `sshConfigs` key"), and managed settings **deployed on the remote machine** to enforce hooks.
- **A declarative "create a machine" verb.** The `sshHostCommands` key lets you name a program that creates a remote machine and prints its host: "When a user selects **Create Dev box**, Desktop runs your command on the user's computer, saves an SSH connection to the host that the command prints, and connects." The gap, verbatim: "Desktop doesn't stop or delete machines. Each machine keeps running, and can keep costing money, until someone deletes it with your tool. A machine also remains if your command made it and Desktop didn't save its host."
- Sandbox label: **H2** (agent harness isolation) where it applies, and it can be absent - "Claude Code runs on native Windows, where it runs commands unsandboxed".

**Mobile.** The Claude mobile app is "a client for Claude Code sessions. From your phone you reach cloud sessions and projects in the cloud, or a session running on your own machine through Remote Control." Verbatim constraint: "Cloud sessions and Remote Control require a claude.ai account, so they aren't reachable with an Anthropic Console API key or from a third-party provider such as Amazon Bedrock." https://code.claude.com/docs/en/mobile (accessed 2026-12-21)

**What is NOT documented:** there is no published general REST API for creating, listing, or managing Claude Code cloud sessions. The only documented HTTP surface is a scheduled task's per-task "Fire URL". Any claim about a broader cloud-sessions API would need a source I did not find - **not public** as of 2026-12-21.

#### (c) Fleet semantics

First, the crucial disambiguation: **a "cloud environment" is not a machine.** Verbatim: "Every cloud session runs in a [cloud environment], the saved configuration that controls network access, environment variables, and setup scripts." https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21). The **VM is per-session and disposable**; the **environment is a saved config** shared by many sessions.

1. **MANY MACHINES - partly, but not a fleet.** Anthropic does not model a fleet you own. What exists:
   - Many concurrent **sessions**, each on its own ephemeral VM: "each `--cloud` command creates its own cloud session that runs independently" and "Run tasks in parallel: each `--cloud` command creates its own cloud session that runs independently". https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
   - **Projects** tracks many parallel cloud sessions for one body of work: "let it run them as parallel cloud sessions that share repositories, instructions, and memory." https://code.claude.com/docs/en/claude-projects (accessed 2026-12-21)
   - **Self-hosted environments** are the closest to a fleet: you deploy **runners** that serve the environment, and Anthropic's control plane schedules sessions onto them. Verbatim: "In a self-hosted environment, those same sessions execute inside your network." https://code.claude.com/docs/en/self-hosted-environments (accessed 2026-12-21). This is the only place Anthropic exposes a machine population you operate, and it is beta and off by default on Team/Enterprise.
   - Even there, the fleet is **described, not managed**: Anthropic documents a minimum replica count and a per-runner ownership lock, but exposes no API to enumerate, label, or reconcile a runner population. Verbatim: "Because of the one-owner-per-runner lock, the minimum replica count is the number of users and Claude Tag agents you expect to be active concurrently" (https://code.claude.com/docs/en/self-hosted-environments-deploy, accessed 2026-12-21).
   - There is **no fleet inventory, no per-machine lifecycle API, and no cross-machine inventory view** in the public docs. Stated plainly: no.
2. **MACHINE IDENTITY - yes for environments and sessions, no for host machines.**
   - Sessions have stable ids: the docs use `claude -p "your message" --cloud <session-id>` and "`Session not found: <id>`".
   - Environments have a name and an id and are addressable: the config page has "Set up an environment with Claude", "Select an environment from the CLI", "Archive an environment", and "Organization-shared environments", plus a per-environment "environment id" concept. https://code.claude.com/docs/en/cloud-environments (accessed 2026-12-21)
   - **BUT** identity attaches to the *saved config*, not to a physical host. The VM has no durable id that outlives the session; on reclaim a fresh VM is provisioned. So: environment identity = yes, host identity = no (except in self-hosted mode, where the runner you deployed is the machine and you own its identity).
   - In self-hosted mode there *is* a machine-side identity and it is exclusive: "the one-owner-per-runner lock" means one owner holds a runner at a time, and the runner authenticates with a shared environment secret rather than per-user OAuth.
   - For **SSH sessions**, the machine identity is SSH's, not Claude Code's: "A host key proves which machine you're connecting to." Claude Code contributes no durable id for the box.
3. **CONVERGE CONFIG - partial, and only one level deep.**
   - A cloud environment is a declarative config (network access level, allowed domains, environment variables, network secrets, setup script) that is applied to **every session that selects it**. Verbatim: "You can configure an environment to allow or deny network access, set environment variables for the session, store network secrets, and run a setup script before Claude starts working." https://code.claude.com/docs/en/cloud-environments (accessed 2026-12-21)
   - Org-shared environments exist so a whole team converges on one config: "Organization-shared environments" and admins can "turn off personal environments" to force shared ones. https://code.claude.com/docs/en/cloud-environments (accessed 2026-12-21)
   - Convergence is **config -> session VM**, applied at session start. There is no "apply this config to 50 machines and report drift" step, and no lockfile/plan/diff model. Stated plainly: converges a shared config onto ephemeral VMs; does **not** converge a fleet of long-lived machines, and there is no drift detection or reconcile verb.
   - In self-hosted mode the *machine contents* are converged only by you, by hand: "Anthropic doesn't publish a pre-built runner image. Build your own around the `claude` binary", layering in "language runtimes, compilers, package managers, and MCP sidecars." That is a human-authored image build, not a declarative convergence with drift correction - and it is per-environment, not fleet-wide.
   - For **SSH sessions**, convergence is a one-way copy at session start: "when each session starts, Desktop copies most of your enabled user-scope plugins, and most of your Claude account's plugins and skills, to the remote machine", while hooks, settings, project MCP servers, and Git credentials are not copied and must be set up on the machine by hand. There is a **managed-settings** path that does push policy onto the remote box - deploy managed settings on the remote machine to "enforce hooks" - but that is a policy push, not a state reconciliation: nothing detects drift, and there is no lockfile, plan, or diff.
4. **SURVIVE A MACHINE DISAPPEARING - yes for conversation state, no for in-flight work.**
   - Verbatim: "**The VM was reclaimed and is rebuilt**: if the paused VM has since been reclaimed, reopening the session provisions a fresh VM." https://code.claude.com/docs/en/cloud-environments (accessed 2026-12-21)
   - Verbatim: "**The VM is restored after being idle**: after a few minutes without activity, a session's VM pauses with its files saved. Your next message restores the same VM and starts Claude Code again."
   - Verbatim, from "Environment expired": "Cloud sessions stop after a period of inactivity and the session's VM is reclaimed." https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
   - **The limit**: "**Not restored**: other background work that was still running or pending when the VM was reclaimed". So transcript and session state are externalized to Anthropic's control plane and survive; running processes and uncommitted in-VM state do not.
   - **Self-hosted mode does this across machines, not just across a reclaim.** Verbatim: "If a runner dies mid-session, the server requeues the session and another runner in the environment picks it up." (https://code.claude.com/docs/en/self-hosted-environments-deploy, accessed 2026-12-21). The state that survives is the session transcript and the pushed git state; the work on the dead runner's disk does not - "resumed sessions lose unpushed work".
   - This is the single most stratum-like property Claude Code has: the session survives the machine.

#### (d) Economics

- **No separate price for cloud compute.** Verbatim: "It counts toward your plan's usage limits alongside the rest of your Claude and Claude Code usage, and there's no separate charge for the cloud VM." https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
- **Rate limits are shared, not separate.** Verbatim: "**Rate limits**: cloud sessions share rate limits with all other Claude and Claude Code usage within your account. Running multiple tasks in parallel consumes more rate limits proportionately." Same page.
- **Plan prices** (https://claude.com/pricing, accessed 2026-12-21, quoted as displayed):
  - Free: "$0". The feature row reads "Claude Code | No | Yes | Yes | Yes" across the compared plans, i.e. Claude Code itself is not in the Free plan.
  - Pro: "$17" monthly with annual discount, "$200 billed up front"; monthly billing "$20".
  - Max: "$100" "Per month".
  - Ultra: "$200" "Per month".
  - Team: "Standard seat: $20" per seat/month billed annually, "$25 if billed monthly."; "Premium seat: $100" annually, "$125 if billed monthly." Enterprise: "US$20/seat/month + tax, billed annually, 20 seat minimum."
- **Usage metering**: the pricing page carries the note "Usage cost scales with model and task." for Enterprise. **No per-hour rate for a cloud session is published.**
- **Who gets cloud sessions.** Verbatim: "Cloud sessions are available on Pro, Max, Ultra, and Team plans, and for Enterprise users with a seat that includes Claude Code." https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21). There is also an admin capability toggle at "Organization settings > Capabilities > Remote sessions" (Team/Enterprise).
- **Self-hosted environments**: "public beta on Team and Enterprise plans and are off by default" - pricing for self-hosted environments is **not public** on the pricing page.
- **Scheduled tasks**: "in research preview, including on Enterprise plans" - their own pricing is **not public**; they consume plan usage.
- **Partner / referral / marketplace motion**: no referral or partner program is documented for cloud sessions on the pages read. **Not public** as of 2026-12-21.
- **Per-token API pricing** for the underlying model is separate (Anthropic's model pricing page) and is not restated here, because it is model pricing, not cloud-session pricing.

#### (e) Open source status and license

- **Claude Code itself is proprietary.** The repo's LICENSE file is `LICENSE.md`, not an OSI license.
  - https://raw.githubusercontent.com/anthropics/claude-code/main/LICENSE.md (accessed 2026-12-21) - verbatim: "Commercial Terms of Service"; "(c) Anthropic PBC." "All rights reserved." "Use is subject to Anthropic's" "Commercial Terms of Service" (https://www.anthropic.com/legal/commercial-terms).
  - GitHub API for the repo returns `"license": null` and `"archived": false` (https://api.github.com/repos/anthropics/claude-code, accessed 2026-12-21). The repo ships `plugins/`, `mods/`, `scripts/`, `examples/` but not the agent implementation source.
- **Adjacent Anthropic repos that ARE open source** (SPDX ids verified via GitHub API, accessed 2026-12-21):
  - `anthropics/claude-agent-sdk-python` -> **MIT**
  - `anthropics/claude-code-action` -> **MIT**
  - `anthropics/claude-code-security-review` -> **MIT**
- So the SDK and the GitHub Action are MIT; the agent and the cloud product are proprietary.

#### (f) MCP surface

- **Consumes remote MCP servers.** Verbatim: "Claude Code can connect to hundreds of external tools and data sources through the Model Context Protocol (MCP), an open source standard for AI-tool integrations." Transports and commands: `claude mcp add --transport http <name> <url>` ("HTTP servers are the recommended option for connecting to remote MCP servers. This is the most widely supported transport for cloud-based services."), plus SSE. Verbatim: "The `type` field accepts `streamable-http` as an alias for `http`." https://code.claude.com/docs/en/mcp (accessed 2026-12-21)
- **Directory connectors.** Verbatim: "Directory connectors use the same MCP infrastructure as Claude Code, so you can add any remote server listed there with `claude mcp add`." Anthropic Directory: https://claude.ai/directory (accessed 2026-12-21).
- **In cloud sessions**, MCP connector tool calls require explicit human approval - relevant to the fleet question, because a session can sit waiting: "A session counts as inactive while it waits for you to approve an MCP connector tool call or to sign in to an MCP server, and it can expire during that wait." https://code.claude.com/docs/en/claude-code-on-the-web (accessed 2026-12-21)
- **In self-hosted mode, MCP sidecars live in your own image.** The runner image you build may include "MCP sidecars" alongside the `claude` binary, so the MCP surface is whatever you bake in. https://code.claude.com/docs/en/self-hosted-environments-deploy (accessed 2026-12-21)
- **Exposes MCP**: `claude mcp serve --transport streamable-http --port 3000` -> `http://localhost:3000/mcp`; `claude mcp serve --transport sse --port 3000` -> `http://localhost:3000/sse`. One tool, params `prompt`, `allowedTools`, `permissionMode`, `maxTurns`, `add-dir`. https://code.claude.com/docs/en/mcp (accessed 2026-12-21)
- **Channels are MCP servers that push into a session** (inbound MCP). https://code.claude.com/docs/en/channels (accessed 2026-12-21)
- **Claude Agent SDK** can register an in-process MCP server with `"type": "sdk"`. Same page.
- **A publicly hosted Anthropic MCP server URL**: not published on the pages read. The official third-party example given is Notion's `https://mcp.notion.com/mcp` (Notion's URL, not Anthropic's). Anthropic-hosted remote MCP endpoint: **not public**.

#### (g) Stratum comparison

- **Origins**: the closest analogue is a **cloud environment**, which is Anthropic's named unit of "where a session runs" - either Anthropic-managed infrastructure or a **self-hosted environment** backed by runners you operate. In self-hosted mode this is the strongest origin analogue in the whole cluster: you deploy the runner (an origin), it registers with the environment id `ccpool_...`, it has a capacity (`--capacity`), and Anthropic's control plane schedules sessions onto it. **Falls short** because an environment is still a *config* that sessions select rather than a first-class machine with a lifecycle; there is no `exists/list/create/delete` per machine in the public API, no runner inventory, no adoption-vs-ownership distinction (Anthropic never asks whether it should own the box or adopt an existing one), and no per-runner lockfile to record what you installed.
- **Components**: the closest analogue is the environment's **setup script**, **environment variables**, **network secrets** and **installed tools** in Anthropic-hosted mode; in self-hosted mode it is the **runner image you build yourself** - "Anthropic doesn't publish a pre-built runner image. Build your own around the `claude` binary", adding "language runtimes, compilers, package managers, and MCP sidecars" - plus the machine-level lifecycle hooks `checkout`, `post-session`, `command`, `spawn-runner`. **Falls short** because there is no component taxonomy (no `install`/`agent`/`sync`/`configure` kinds), no probing of what is actually present, no per-component lockfile, and the setup script runs once per VM rather than being reconciled.
- **Clients**: the closest analogue is the **Remote Control session** (`claude remote-control`) plus the **`--cloud` / `--teleport` CLI flags** and the **`claude mcp serve` endpoint** - each is a way to point a client (terminal, browser, mobile app, another MCP host) at a session. **Falls short** because clients are not declarative, per-host link records you can converge; there is no `clients/` plugin that generates an SSH config or tunnel for a target, and no "which client points at which machine" inventory.
- **Overall**: Claude Code is the strongest of this cluster at "survive a machine disappearing" (session state is externalized; in self-hosted mode a dead runner is requeued and another picks the session up) and at "a local process can drive a cloud agent" (`claude --cloud`, `claude -p ... --cloud <id>`, the scheduled-task Fire URL). It is the weakest at the parts stratum is actually about: it manages *sessions*, not *machines*. The control plane owns the machine lifecycle and hides it, so there is nothing for stratum to converge, probe, or lockfile.

### OpenAI Codex (cloud)

Access date for every claim in this section: 2026-12-21. All evidence is from official OpenAI pages. Note on URLs: `developers.openai.com/codex/...` now HTTP 308-redirects to `learn.chatgpt.com/docs/...`. That is the same official documentation on a new host, not a second product; the URLs below are the final ones actually fetched.

#### (a) What it calls itself and the job it claims

- Docs heading and lead, https://learn.chatgpt.com/docs/cloud.md - H1 "Codex Cloud", H2 "Run coding tasks in the cloud", lead: "Give Codex coding tasks to work through in the cloud, from investigating bugs to building features. Review changes and continue from the web, mobile, or desktop app."
- The same page's "Why use Codex Cloud" bullets: "Start with or without a repository: If the default environment is available, you can start without choosing a repository."; "Keep work moving: Each task has its own workspace and can keep working while your computer is asleep."; "Review the work: Inspect changed files and check results, request follow-up changes, and commit or open a pull request when you're ready."
- Product page, https://openai.com/codex/ - headline "Build anything with Codex"; "Codex is included in your ChatGPT plan."; "Codex keeps going when you close your laptop, with reusable cloud environments for every repo."; "Codex runs many agents in parallel, using computer and browser tools to verify work until your requirements are met."
- Launch framing, official blog, https://openai.com/index/introducing-codex/ - a "cloud-based software engineering agent" that can work on "many tasks in parallel", each task "runs in its own cloud sandbox environment, preloaded with your repository".
- Help Center on the compute model, https://help.openai.com/en/articles/20001275 - Codex Cloud "runs coding tasks on OpenAI-managed computers, so tasks can continue while your computer is asleep."
- **Two generations exist and the docs say so**, https://learn.chatgpt.com/docs/environments/cloud-environments.md - "**Codex Cloud (Legacy)** continues to support Code Review and the Linear and GitHub integrations. We plan to deprecate this experience." The legacy guide is https://learn.chatgpt.com/docs/environments/cloud-environment.md. Facts below are labelled legacy vs current.

#### (b) How a local agent or human drives remote/cloud Codex

**Architecture.** The agent runs in OpenAI's cloud, not on your machine. The environment is a container on OpenAI-managed compute; the legacy guide spells out the sequence: "Codex creates a container and checks out your repo at the selected branch or commit SHA"; "Codex runs your setup script, plus an optional maintenance script when a cached container is resumed"; "The agent runs terminal commands in a loop." Current guide: "Each cloud task runs in its own workspace."

**Human-driven surfaces:**
- Desktop app / web / mobile, https://learn.chatgpt.com/docs/environments/modes.md - "When starting a Codex chat, choose where it runs: Local, Worktree, Cloud"; "Both **Local** and **Worktree** chats run on your computer. Use **Work in** to choose **This computer** or **Cloud**."; "You can also start and continue cloud tasks on the web or on mobile. On mobile, open **Codex** and choose an available environment."
- CLI - **there is no `codex cloud` subcommand**. The documented CLI list (https://learn.chatgpt.com/docs/developer-commands.md?surface=cli) contains `codex`, `codex exec`, `codex review`, `codex app-server`, `codex agents`, `codex queue`, `codex remote-control`, `codex archive`, `codex mcp`, `codex doctor`. The only cloud link from the CLI: "On macOS and Linux, eligible local sessions signed in with ChatGPT can use an experimental Cloud connection."
- Slack / Microsoft Teams, https://learn.chatgpt.com/docs/environments/cloud-environments.md and https://learn.chatgpt.com/docs/third-party/slack.md - "In an Enterprise workspace with Cloud delegation enabled, ask `@ChatGPT` in Slack or Microsoft Teams to work on a repository."; "Mention `@ChatGPT` in a Slack channel to start a request."
- GitHub, https://learn.chatgpt.com/docs/third-party/github.md - the trigger is the exact comment "@codex review"; there is also "Automatic review" and "@codex security review".
- Schedules and team tasks, https://learn.chatgpt.com/docs/automations.md - "Schedule recurring tasks to run in the background."; "Team Tasks run in the cloud through the team's service account and configured app connections."
- **SSH access into a running cloud task**, https://learn.chatgpt.com/docs/environments/cloud-environments.md - "To connect from a local terminal or editor when **SSH access** is enabled, select **Set up SSH** ... Codex adds a profile to your local SSH configuration."

**Programmatic surfaces:**
- **Codex SDK = local, not cloud.** https://learn.chatgpt.com/docs/codex-sdk.md - "The TypeScript library lets your application start, continue, and resume **local** Codex threads." The Python library "controls the local Codex app-server".
- **Codex app server = the integration seam.** https://learn.chatgpt.com/docs/app-server.md - "Codex app-server is the interface Codex uses to power rich clients (for example, the Codex VS Code extension)." Its own JSON-RPC protocol, transports `codex app-server --listen ws://127.0.0.1:4500`, `unix://`, or stdio; remote TUI `codex --remote ws://127.0.0.1:4500`, with `wss://` plus `--remote-auth-token-env` for non-local. Caveat, verbatim: "The app-server command is experimental and isn't supported for production workloads."
- GitHub Action = local/CI, not cloud. https://learn.chatgpt.com/docs/github-action.md - `openai/codex-action@v1` "installs the Codex CLI, starts the Responses API proxy when you provide an API key, and runs `codex exec`", on GitHub-hosted runners.
- Service accounts = per-runner workspace identity, https://learn.chatgpt.com/docs/enterprise/service-accounts.md - "Each continuous integration (CI) runner, scheduled job, or shared integration gets its own ChatGPT workspace identity, with the same groups, roles, access controls, and auditability you expect for people."
- **Is there an API for cloud tasks? No documented cloud-task API.** The pricing feature matrix (https://learn.chatgpt.com/docs/pricing.md) lists "Codex cloud" as `plus/pro/business/enterprise: "available"`, `api: "unavailable"`. A Workspace Agents trigger API exists - `POST https://api.chatgpt.com/v1/workspace_agents/{id}/trigger`, `GET .../{id}/runs/{run_id}`, bearer `AGENT_ACCESS_TOKEN` - and "The API durably queues the trigger event and returns `202 Accepted`", but **no fetched page states that a published workspace agent can be a Codex cloud task**; that capability is **not verified from a primary source**.
- Remote-control pairing pairs a **local** daemon, not a cloud environment: `codex remote-control` "Starts remote control via the managed background server, with foreground fallback"; `codex remote-control pair` "create and print a short-lived manual pairing code"; "the JSON response includes `pairingCode`, `manualPairingCode`, `environmentId`, and `expiresAt`". This `environmentId` is a local daemon's id, not a cloud-environment identifier.
- **Bring-your-own host (the closest thing to a fleet machine).** https://learn.chatgpt.com/docs/environments/dev-box.md - "A dev box provides a persistent environment for your repository, dependencies, and tests."; the example is "a self-managed EC2 instance: You manage the instance and its operating costs."; "Session Manager carries SSH traffic over outbound connections, so the dev box doesn't need an inbound SSH rule."

#### (c) Fleet semantics

1. **MANY MACHINES - partially: many environments inside one vendor's cloud; never machines you own.**
   - "Codex runs many agents in parallel" (https://openai.com/codex/) and "many tasks in parallel" (https://openai.com/index/introducing-codex/) refer to parallel *tasks/agents*, not a managed fleet of machines.
   - Environments are reusable and shareable: "Create a reusable environment on the web or in the desktop app"; "Publishing captures the prepared filesystem for new tasks."; "Each new task starts in its own workspace."; "New task in a published environment: starts from the environment's prepared filesystem." Sharing is per-environment: "Under **Privacy** > **Who can use**, choose your workspace."
   - **No quota found.** The docs do not state a maximum number of environments and do not state a concurrency limit on simultaneous cloud tasks. Both **not public**.
   - The only "many identities" is org-scoped: one service account per CI runner/scheduled job.
2. **MACHINE IDENTITY - yes, but of a different kind: environment/task identity, not a per-machine identity you own.**
   - Environments are addressable, shareable objects; each cloud task is a distinct workspace. Tasks are referenced by id in the app-server protocol (`thread/start` returns `thread.id`).
   - `mcp_servers.<id>.environment_id` - "Execution environment for the MCP server. Defaults to `local`" - can name "the ID of a configured executor" (https://learn.chatgpt.com/docs/config-file/config-reference.md). Not a user-managed fleet inventory.
   - Automation identities are real and named: service accounts and access tokens ("Tokens act as agent identities for programmatic local workflows").
   - Verdict: OpenAI holds identity for its own environments/tasks/agents, but there is no exposed model of "my machines" with ids you enumerate and manage. All execution is on OpenAI-managed compute.
3. **CONVERGE CONFIG - yes for Codex's own environments and clients; no for machines you own.**
   - Per-environment declarative setup, https://learn.chatgpt.com/docs/environments/cloud-environments.md - "Codex identifies runtimes, package versions, tools, and services from your repositories."; two fields: "**Install script:** commands to install dependencies and prepare development assets." and "**Start skill:** instructions to start services and check that they're ready."; "Publishing captures the prepared filesystem for new tasks."; to update, "select **Republish**. Start a new task to use the update; existing tasks retain their own state." Plus environment variables and network secrets in a Personal vault, "Under **Applies to**, choose **All environments** or **Selected environments**", and OIDC connections to AWS/Azure with short-lived credentials.
   - **Self-hosted config server** (per-machine bootstrap + server-side policy), https://learn.chatgpt.com/docs/enterprise/configuration-server.md - "you can distribute configuration to Codex CLI and the desktop app from an HTTPS server you operate. Codex loads your settings at startup"; system file `/etc/codex/requirements.toml` (Linux/macOS) or `%ProgramData%\OpenAI\Codex\requirements.toml` (Windows) with `[config_server] base_url`; Codex fetches `GET {config_server.base_url}/codex/config/bundle`; the bundle splits `config_toml.enterprise_managed` (defaults) from `requirements_toml.enterprise_managed` (enforced requirements); "Only local administrator-controlled requirements can select the server."
   - Verdict: this is real declarative convergence, but the unit is a Codex environment or a Codex client, not an arbitrary host. There is no per-machine software manifest, so it does not converge the stratum-style "components" axis onto machines you own.
4. **SURVIVE A MACHINE DISAPPEARING - yes for cloud-side state; no, it does not manage machines you own.**
   - "Each task has its own workspace and can keep working while your computer is asleep." (https://learn.chatgpt.com/docs/cloud.md); "Codex keeps going when you close your laptop" (https://openai.com/codex/).
   - **Explicit retention figure.** https://learn.chatgpt.com/docs/environments/cloud-environments.md - "By default, a task's saved VM state is recoverable for up to seven days after you" last start a turn or resume the task.
   - Resume from web, mobile, or desktop ("Continue a chat across devices", https://learn.chatgpt.com/docs/remote-connections.md).
   - Control-plane evidence: managed MCP hooks "run 'on the cloud coordinator (orchestrator)'" (https://learn.chatgpt.com/docs/config-file/config-reference.md, https://learn.chatgpt.com/docs/extend/mcp.md).
   - For **your** machines, local Codex state lives in `~/.codex`. Cross-host sharing is documented at https://learn.chatgpt.com/docs/environments/network-file-systems.md ("If Linux hosts share a Codex home (`~/.codex` by default) over Network File System (NFS), migrate its SQLite databases before using the CLI or the Codex app over SSH across hosts"), with the caveat "For **independent batch jobs**, keep SQLite local." So if a machine you own disappears, local session state disappears unless you externalized it yourself.

#### (d) Economics

Source for all plan figures: https://learn.chatgpt.com/docs/pricing.md (the Codex pricing page; `developers.openai.com/codex/pricing` redirects here). Card values as rendered on the access date:

- **Free** - `$0` / month, subtitle "Explore Codex capabilities on quick coding tasks."
- **Go** - `$8` / month, subtitle "Use Codex for lightweight coding tasks."
- **Plus** - `$20` / month, subtitle "Power a few focused coding sessions each week." Bullets: "Codex on the web, in the CLI, in the IDE extension, and on iOS"; "Cloud-based integrations like automatic code review and Slack integration"; "Flexibly extend usage with ChatGPT credits".
- **Pro** - "From" `$100` / month; the page also lists Pro tiers at $100, $200, and $500 per month (Ultrafast on eligible tiers).
- **API Key** - usage-based; "CLI/SDK/IDE only; no cloud features"; "API-key sessions use separate API pricing, not your ChatGPT allowance."
- **Business** - $20 per user/month billed annually, $25 per user/month if billed monthly ("2+ users, billed annually").
- **Enterprise and Edu** - contact sales.

**Included usage and limits.** "Your ChatGPT plan includes a usage allowance." Included usage is stated as estimated local messages per 5-hour window (Plus and Standard Business seats); Pro has no five-hour limit; "Local and cloud share the same allowance; weekly limits may apply." Enterprise/Edu with flexible pricing "has no fixed rate limits; usage scales with credits"; Enterprise/Edu without flexible pricing generally matches Plus limits.

**Credits / pay-as-you-go.** Credit rates per 1M tokens (input / cached input / output): GPT-6.3 Astra 200 / 10 / 1,000; GPT-6.2 Astra 200 / 10 / 1,000; GPT-6 Astra 250 / 25 / 1,250; GPT-6.2 Sol 50 / 2.5 / 250; GPT-5.5 Rosalind Discovery 125 / 12.5 / 625; GPT-Image-2 (image) 200 / 50 / 750; GPT-Image-2 (text) 125 / 31.25 / 250. Footnote: "A typical Codex task with GPT-6.2 Sol may use 2-15 credits." USD equivalent, verbatim: "For USD usage-based billing at Standard speed, GPT-6.3 Astra and GPT-6.2 Astra each cost $8 per million input tokens, $0.40 per million cached input tokens, and $40 per million output tokens. GPT-6.2 Sol costs $2, $0.10, and $10 per million input, cached input, and output tokens, respectively."

**Speed multipliers (relative to Standard).** Fast: GPT-6.3 Astra 2x, GPT-6.2 Astra/Sol 2x, GPT-6.1 Sol/Terra 2.5x, GPT-6 Astra/Sol/Luna 2.5x. Ultrafast: GPT-6.2 Astra/Sol 6x, GPT-6 Astra 8x, GPT-6.1 Sol 8x (credits/PAYG multipliers 3x-6x, with one line "6x from Mar 1, 2027 PT").

**Workspace spend controls**, https://learn.chatgpt.com/docs/enterprise/usage-limits.md - "ChatGPT workspace usage limits and spend controls apply to eligible activity under your workspace plan, which can include some Codex activity."

**Per-hour price for a cloud environment: NOT PUBLIC.** No page states a per-environment-hour or per-VM rate for Codex Cloud environments. The only per-unit price is the token/credit rate above. No page states a concurrency limit or an environment quota either.

**Partner / referral / marketplace motion.** No partner or referral program is documented for Codex Cloud in the pages read. The one official program is **Codex for Open Source** (https://developers.openai.com/community/codex-for-oss): "Six months of ChatGPT Pro with Codex", conditional access to Codex Security for maintainers with write access, and "API credits through the Codex Open Source Fund" for projects using Codex in "pull request review, maintainer automation, release workflows, or other core OSS work"; applications are "reviewed case by case". The program is explicitly tool-agnostic ("Codex, OpenCode, Cline, pi, OpenClaw, or something else"). No referral or resale/marketplace motion was found; **not public**.

#### (e) Open source status and license

- **The Codex CLI is open source, Apache-2.0.** Verified from the GitHub API for the official repo on the access date: `"license":{"key":"apache-2.0","name":"Apache License 2.0","spdx_id":"Apache-2.0"}` (repo https://github.com/openai/codex). The LICENSE file (https://raw.githubusercontent.com/openai/codex/main/LICENSE) begins "Apache License" / "Version 2.0, January 2004".
- **The cloud product is proprietary.** https://learn.chatgpt.com/docs/open-source.md lists the open components and, for the others, "Not open source": **"Codex cloud - Not open source"** and "IDE extension - Not open source". Open components listed: Codex CLI (`openai/codex`), Codex SDK (in `openai/codex/codex-sdk`), Codex Security CLI (`openai/codex-security`), Codex Security TypeScript SDK, Codex App Server (`openai/codex/codex-rs/app-server`), Skills (`openai/skills`), Plugins (`openai/plugins`), and the **Universal cloud environment** (`openai/codex-universal`).
- **The cloud environment image is public.** https://raw.githubusercontent.com/openai/codex-universal/main/README.md - "`codex-universal` is a reference implementation of the base Docker image available in `OpenAI Codex`"; "This repository is intended to help developers cutomize environments in Codex, by providing a similar image that can be pulled and run locally."; `docker pull ghcr.io/openai/codex-universal:latest` (linux/amd64 and linux/arm64 builds; "we only run the linux/amd64 version").
- Contribution policy: `openai/codex` "doesn't accept external code contributions or pull requests"; issues are accepted.
- The npm license field for `@openai/codex` / `@openai/codex-sdk` is **not verified** (the registry check was blocked by a local command guard). The CLI's SPDX id is independently verified as Apache-2.0 via the GitHub API.

#### (f) MCP surface

- **Codex CONSUMES MCP, extensively.** https://learn.chatgpt.com/docs/extend/mcp.md - "Model Context Protocol (MCP) lets ChatGPT and Codex use tools and information from other systems."; CLI form `codex mcp add <server-name> --env VAR1=VALUE1 --env VAR2=VALUE2 -- <stdio server-command>`, plus `codex mcp list` and `codex mcp login <server-name>` (with `--no-browser`).
- **Remote MCP servers are supported as an MCP client.** https://learn.chatgpt.com/docs/config-file/config-reference.md - `mcp_servers.<id>` includes "Endpoint for an MCP streamable HTTP server" and `environment_id`: "Execution environment for the MCP server. Defaults to `local`", which can reference "the ID of a configured executor to run a stdio server or connect to a streamable HTTP server there".
- **Codex no longer EXPOSES MCP - the server was removed.** https://learn.chatgpt.com/docs/mcp-server.md - "The `codex mcp-server` command and the standalone `codex-mcp-server` binary have been removed."; "The app server uses its own JSON-RPC protocol. It isn't an MCP server or a drop-in replacement for an MCP client"; "The removal affects hosting Codex as an MCP server." The replacement is the app server.
- **MCP inside cloud orchestration.** https://learn.chatgpt.com/docs/extend/mcp.md - hooks can run "MCP tools during the agentic loop"; "Command hooks and hooks from local configuration or plugins are not supported with cloud orchestration, even when tools execute locally."
- **Remote MCP server URL exposed by OpenAI for driving Codex: none found.** ChatGPT web reaches remote MCP tools only through plugins ("In ChatGPT, install a plugin to use its bundled connectors and remote MCP tools"), i.e. Codex consuming MCP, not exposing it.

#### (g) Stratum comparison

- **Origins**: closest analogue is a **Codex Cloud environment** - hosted compute on OpenAI's account, the same *shape* as stratum's hosted-compute origin plugin. **Falls short** because there is no BYO compute: you cannot point a Codex task at your own AWS account, your own EC2, or a second cloud, so there is exactly one origin provider and no way to fan out across origins. The nearest escape hatch, the dev box, is "a self-managed EC2 instance" reached over SSH by the desktop app - outside the cloud-task/environment model entirely.
- **Components**: closest analogue is the published environment's **Install script / Start skill / env vars / network secrets / OIDC connections**. It is genuinely declarative and republished to future tasks ("Publishing captures the prepared filesystem for new tasks"), which is the right shape for a components plugin. **Falls short** because the software surface is fixed to Codex's own `universal` container image, and the push is per-environment to OpenAI's machines - there is no way to install or converge software onto hosts you control.
- **Clients**: closest analogue is the ChatGPT desktop/web/mobile client plus the CLI's remote-control and `codex --remote` paths - the weakest analogue. A mobile app can drive a paired desktop daemon (`codex remote-control pair`, yielding `environmentId`), and the CLI TUI can attach to a remote app server (`codex --remote wss://...`). **Falls short** because there is no declarative client config, no fleet-wide inventory or diff of which client points at which host, and the pairing is a short-lived manual code rather than a managed, re-converged client fleet.
- **Net verdict**: Codex Cloud is an agent-hosting product with a single vendor control plane, not a fleet manager. It converges config and externalizes state for *its own* environments, but it cannot target, enroll, or converge machines you own, and it offers no inventory/identity model over a fleet. The strongest stratum analogue is the environment-publishing mechanism; the biggest gap is the absence of any BYO-machine origin axis.

#### Vocabulary note - what "sandbox" means for Codex

1. **H1 - hosted compute box.** What a "Codex Cloud environment" actually is: a container on OpenAI-managed compute, created per task. The legacy guide: "Codex creates a container and checks out your repo at the selected branch or commit SHA"; the base image is `universal` ("The Codex agent runs in a default container image called `universal`, which comes pre-installed with common languages, packages, and tools."). Lifetime: each task gets its own workspace; containers are reused via a cached/prepared filesystem for published environments; "the task's saved VM state is recoverable for up to seven days" after the last turn. **No per-hour price and no published concurrency limit.** The 2025 launch post's "its own cloud sandbox environment" refers to this same per-task container.
2. **H2 - agent-harness OS-level isolation.** https://learn.chatgpt.com/docs/sandboxing.md - "The sandbox is the boundary that lets the agent act autonomously without giving it unrestricted access to your machine."; "Codex uses platform-native enforcement on each OS. The implementation differs between macOS, Linux, WSL2, and native Windows"; it applies "to spawned commands, not just to built-in file operations." Config keys `sandbox_mode` (`read-only`, `workspace-write`, `danger-full-access`) and `approval_policy` live in the config reference. This is meaning 2, not the cloud box.
3. **H3 - ephemeral shell.** The CLI's `codex exec` non-interactive run ("for scripted or CI-style runs that should finish without human interaction") and the GitHub Action's `codex exec`. Not a distinct vendor concept.
4. **H4 - device farm.** Not applicable. The nearest things are the dev box (a self-managed EC2 instance you SSH into) and the `codex --remote` app-server pattern.

One more disambiguation: the legacy Codex Cloud page's "internet access" and container language describes the **same** vendor cloud as the current "Cloud environments" guide, not a separate sandbox product. Legacy-only facts (e.g. "Agent internet access is off by default, but you can enable limited or unrestricted access") live at https://learn.chatgpt.com/docs/environments/cloud-environment.md, and that surface is slated for deprecation.

#### Not verified / not public (Codex)

- Per-hour or per-VM price for a Codex Cloud environment: **not public**.
- Maximum number of cloud environments per user or workspace: **not stated** in the official docs read.
- Concurrency limit on simultaneous cloud tasks: **not stated** in the official docs read.
- Whether a published Workspace Agent can be a Codex cloud task (i.e. whether `POST /v1/workspace_agents/{id}/trigger` can start a Codex cloud task): **not verified from a primary source**.
- npm license metadata for `@openai/codex` / `@openai/codex-sdk`: **not verified** (command blocked by a local command guard). The CLI's SPDX id is independently verified as Apache-2.0.
- Partner, referral, or reseller/marketplace motion for Codex Cloud: **no such motion documented**; the only program is the community-oriented Codex for Open Source fund.
- The "Codex Cloud (Legacy)" surface still supports Code Review plus the Linear and GitHub integrations and "We plan to deprecate this experience"; the specific deprecation date is **not stated** in the pages read.
### Devin

#### (a) What it calls itself and the job it claims

- Devin calls itself "an autonomous AI software engineer that can write, run and test code" (https://docs.devin.ai/get-started/devin-intro.md, accessed 2026-12-21). The marketing headline is "Meet Devin, your team's autonomous software engineer" (https://devin.ai/, accessed 2026-12-21).
- The claim that matters for a fleet is the one place Devin says it is not only in someone else's data centre: "Devin runs in the cloud or on your machine, tests in its own browser, and won't stop until the PR is ready to merge" (https://devin.ai/, accessed 2026-12-21).
- The unit of work is a Devin session. A session is not a chat over a tool: the cloud session "gets its own VM with a shell, browser, and full repo access" (https://docs.devin.ai/work-with-devin/devin-handoff.md, accessed 2026-12-21), and the environment is "a Linux-based virtual machine with your repositories cloned" (https://docs.devin.ai/onboard-devin/environment.md, accessed 2026-12-21).
- Devin also ships a second, longer-lived agent: Devin Bots, where "You give a Bot an outcome to own in its chat" (https://docs.devin.ai/work-with-devin/bots.md, accessed 2026-12-21).

#### (b) How a local agent or human drives remote/cloud agents

- CLI handoff. `/handoff` "packages up the conversation context and current git branch" and the Devin CLI "creates a cloud Devin session that picks up where you left off"; with no task description the cloud session "continues from where you left off automatically", and progress is tracked from the terminal or the web app (https://docs.devin.ai/work-with-devin/devin-handoff.md, accessed 2026-12-21).
- Local agent setup import. `/cloud-setup` scans the local machine for Claude Code, Codex, Gemini CLI, Antigravity, GitHub Copilot, Grok Build (CLI) and Grok Build (Cursor), plus `.devin` folders, then offers cards to "Send to Devin Cloud" for bundled plugins (skills, rules, subagents, MCPs), secrets, agent memory notes, a draft `environment.yaml` blueprint, and marketplace connections (https://docs.devin.ai/work-with-devin/cloud-setup.md, accessed 2026-12-21).
- REST API. `POST /v3/organizations/{org_id}/sessions` takes a required `prompt` plus optional `resumable` (default true), `max_acu_limit`, `repos`, `secret_ids`, `playbook_id`, `session_links`, `child_playbook_id`, `create_as_user_id`, `devin_mode`, `knowledge_ids`, `memory_enabled`, `structured_output_schema` and more. The response returns `session_id`, `url`, `status`, `org_id`, `created_at`, `updated_at`, `acus_consumed`, `pull_requests`, and optionally `parent_session_id`, `child_session_ids`, `on_demand_usage`, `service_user_id` (https://docs.devin.ai/api-reference/v3/sessions/post-organizations-sessions.md, accessed 2026-12-21). Any agent that can POST can therefore start a Devin session, and a caller can build the parent/child session graph itself.
- SSH and port forwarding. `devin ssh <session-id-or-url>` opens a shell, the direct form is `ssh devin-<id>@ssh.devin.ai`, and `devin forward <session-id-or-url> 3000` publishes a session port on localhost until interrupted (https://docs.devin.ai/cli/ssh.md, accessed 2026-12-21). This is the only product in this set that ships a first-class remote-shell surface into a hosted agent session.
- Customer-deployed path. "Source for the customer-deployed Devin Gateway and the tunnel protocol it speaks to the Devin-side edge"; the gateway is "HTTP CONNECT proxy with a default-deny allowlist and an outbound-only TLS tunnel", and the protocol is "the wire protocol (hello exchange, yamux multiplexing, WebSocket carrier) shared by both ends of the tunnel" (https://raw.githubusercontent.com/CognitionAI/devin-connect/main/README.md, accessed 2026-12-21). Devin Outposts are "Bring Your Own Box" workers that run "on any certified Kubernetes cluster", addressed by a pool ID such as `pool_xxx` (https://raw.githubusercontent.com/CognitionAI/devin-outpost-k8s/main/README.md, accessed 2026-12-21).

#### (c) Fleet semantics

**1. Many machines - Yes.** Every session gets its own VM (https://docs.devin.ai/work-with-devin/devin-handoff.md, accessed 2026-12-21), and Bots fan out across them: "It plans the work, starts a Devin session for each piece", and "Each piece of work runs in its own child session with its own machine" (https://docs.devin.ai/work-with-devin/bots.md, accessed 2026-12-21). Concurrency is plan-capped: 2 concurrent sessions in Free mode on Pro, 4 on Max, 2 per user on Teams, unlimited on Enterprise (https://devin.ai/pricing, accessed 2026-12-21).

**2. Machine identity - Partial.** A session has a durable id (`session_id` in the API response, and the `devin-<id>` SSH hostname, https://docs.devin.ai/api-reference/v3/sessions/post-organizations-sessions.md and https://docs.devin.ai/cli/ssh.md, accessed 2026-12-21). But that names a work item, not a machine you address later. The documented environment model is a shared snapshot: a snapshot is "a frozen, bootable image that every session starts from" and "Every session starts from the same clean state" (https://docs.devin.ai/onboard-devin/environment.md, accessed 2026-12-21). There is no documented per-machine name, hostname, or durable machine id that survives a session; the closest thing to a durable machine record is the customer-deployed worker fleet behind devin-connect and devin-outpost-k8s (https://raw.githubusercontent.com/CognitionAI/devin-connect/main/README.md, accessed 2026-12-21).

**3. Converge config - Partial.** Blueprints are the declarative layer, and they are genuinely layered: `initialize` ("Install tools, runtimes, system packages"), `maintenance`, `knowledge` ("Reference info for Devin (lint, test, build commands)"), `post-build`, and `clone`. Levels are additive and build in order: "1. Enterprise blueprint, if configured", "2. Organization blueprint", "3. Clone all repositories", then per-repository blueprints, then "5. post-build steps" (https://docs.devin.ai/onboard-devin/environment/blueprints.md, accessed 2026-12-21). But the output of that config is a build product, not a converged running fleet: "builds automatically produce snapshots", and "Session changes don't persist back to the snapshot" (https://docs.devin.ai/onboard-devin/environment.md, accessed 2026-12-21). Config converges into an image; it does not converge onto machines that can then drift and be repaired.

**4. Survive a machine disappearing - Yes, and it is the vendor's survival, not yours.** A session is a disposable copy of a shared snapshot, so losing a session loses nothing except that session's work; the next session boots from the same snapshot. The state that survives - blueprint, snapshot, secrets, session graph - lives in Devin's control plane, so "surviving" means surviving the vendor account, not the machine. Devin's own customer-deployed path moves part of that state onto hardware you own (devin-connect gateway, Outpost workers), which is the only documented way to move the survival boundary outward.

#### (d) Economics

- Free, $0/month: "Light quota to code with agents", limited model availability, unlimited inline edits and Tab completions (https://devin.ai/pricing, accessed 2026-12-21).
- Pro, $20/month: full model availability, cloud agents (Devin Cloud), API-priced extra usage; 2 concurrent sessions in Free mode, up to 150 concurrent sessions overall (https://devin.ai/pricing, accessed 2026-12-21).
- Max, $200/month: adds Devin Bots, "significantly higher quotas", 4 concurrent sessions in Free mode (https://devin.ai/pricing, accessed 2026-12-21).
- Teams, $80/month, up to 100 members: "Shared on-demand credits for up to 100 members", multiplayer sessions, SSO, 3 usage tiers of cost control, 2 concurrent sessions in Free mode per user; "every member's usage draws from the team's shared on-demand credits" (https://devin.ai/pricing, accessed 2026-12-21).
- Enterprise: "Let's talk". Price and seat terms are not public (https://devin.ai/pricing, accessed 2026-12-21).
- Billing granularity: usage allowance refreshes "daily and weekly on Pro, weekly on Max"; cost per message varies by model, task size and complexity, and reasoning (https://devin.ai/pricing, accessed 2026-12-21). The API exposes `max_acu_limit` on create and returns `acus_consumed` and `on_demand_usage` per session (https://docs.devin.ai/api-reference/v3/sessions/post-organizations-sessions.md, accessed 2026-12-21). The ACU rate itself is not public.
- Storage and compute for the customer-deployed path are not public; the Outpost operator is MIT licensed and runs on your own cluster (https://raw.githubusercontent.com/CognitionAI/devin-outpost-k8s/main/README.md, accessed 2026-12-21).

#### (e) Open source status and license

- The agent itself - sessions, Bots, blueprints, the snapshot machinery - is proprietary. No public repository implements it.
- CognitionAI publishes adjacent tooling. Licenses below were read from the GitHub API license field and the LICENSE file at each repository root (all accessed 2026-12-21):
  - `devin-connect` - Apache-2.0 (https://github.com/CognitionAI/devin-connect, accessed 2026-12-21). The README points at a LICENSE file in the repository root.
  - `devin-outpost-k8s` - MIT (https://github.com/CognitionAI/devin-outpost-k8s, accessed 2026-12-21). The README shows an MIT license line.
  - `terraform-provider-devin` - Apache-2.0 (https://github.com/CognitionAI/terraform-provider-devin, accessed 2026-12-21).
  - `devin-marketplace` - MIT (https://github.com/CognitionAI/devin-marketplace, accessed 2026-12-21).
  - `devin-cli` - no LICENSE file at the repository root (root contents are `.github`, `.gitignore`, `DEVELOPMENT.md`, `README.md`, `assets`, `npm`, `scripts`), and the GitHub API reports no license (https://github.com/CognitionAI/devin-cli, accessed 2026-12-21). The CLI source is visible but carries no license grant.

#### (f) MCP surface

- Scope: MCP servers are managed "at the personal, organization, or enterprise scope" under Customize -> MCPs. Any member can add a personal server; an org-wide server needs the "Manage MCP Servers" permission (https://docs.devin.ai/work-with-devin/mcp.md, accessed 2026-12-21).
- Transports: STDIO ("Local CLI-based servers (e.g., `npx`, `uvx`, Docker)"), SSE, and HTTP ("Streamable HTTP"), with HTTP recommended over SSE (https://docs.devin.ai/work-with-devin/mcp.md, accessed 2026-12-21).
- Marketplace: the recommended path is a plugin from the Marketplace on the Plugins tab, which "often bundles an MCP server" together with skills; a legacy MCP marketplace lists Datadog, Slack, Supabase, Figma, Stripe, Zapier, Airtable, Linear, Sentry, Vercel, Postgres and more (https://docs.devin.ai/work-with-devin/mcp.md, accessed 2026-12-21).
- Plugin-declared servers: "declared in the plugin's `.mcp.json`", which may also carry a `headerScript` (https://docs.devin.ai/work-with-devin/mcp.md, accessed 2026-12-21).
- Auth: a Header script runs on the session machine before each call and must "print a JSON object of string header values to stdout within 10 seconds", for example `{"Authorization": "Bearer abc123"}`; it references secrets as `$NAME` environment variables and cannot print reserved `X-Devin-*` headers (https://docs.devin.ai/work-with-devin/mcp.md, accessed 2026-12-21).

#### (g) Stratum comparison

- **origins** - Devin's origin is the vendor's Linux VM, with a customer-deployed escape hatch (devin-connect gateway, Outpost workers). Stratum's origin axis answers "How does a machine come to exist, and how do I reach it?" (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21); Devin has no equivalent declarative origin record, only a session id and, for BYO box, a pool id.
- **components** - Devin blueprints are the nearest analogue: declarative, layered enterprise -> organization -> repository, describing what is installed and what the agent should know. Stratum's component axis is per-software with five component kinds (install, agent, sync, configure, package) (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). Devin has one artifact type - an environment build - where stratum has a graph of independently updatable pieces.
- **clients** - Devin's CLI is the analogue of stratum's client axis ("What on my laptop points at a host?", https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). Devin is further along here: `devin ssh` and `devin forward` reach into a running session, and `/cloud-setup` imports a local agent's plugins, secrets and memory into the cloud. That import path is the closest existing implementation of "carry my local agent setup to a remote machine", and it is the one place stratum's client axis has a direct competitor.
- **stacks** - Devin Bots are the nearest analogue of a stratum stack ("a named preset that contributes machines, and the components, clients and settings they carry", https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). But a Bot is runtime orchestration over sessions that already exist, not a declarative preset stratum can expand into machine declarations before anything runs.
- **Where Devin falls short of stratum.** (1) No declarative per-machine config that converges on a running machine - blueprints produce a snapshot and "Session changes don't persist back to the snapshot" (https://docs.devin.ai/onboard-devin/environment.md, accessed 2026-12-21), so a Devin fleet cannot be drifted and repaired from one config. (2) No durable machine identity - `session_id` names a work item, not a machine you can address in a later run. (3) The fleet roster lives only in Devin's control plane, so the whole picture of "what ran where" is lost when the account goes away; stratum writes `locks/<machine>.toml` per machine on the laptop (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/config/README.md, accessed 2026-12-21).
- **Where Devin is ahead of stratum.** It runs a real orchestrator that can fan out dozens of child sessions and own an outcome (https://docs.devin.ai/work-with-devin/bots.md, accessed 2026-12-21), and it ships a remote-shell and port-forward surface into a hosted agent session (https://docs.devin.ai/cli/ssh.md, accessed 2026-12-21), which stratum's client axis does not have today.

### Jules

#### (a) What it calls itself and the job it claims

- Jules is Google's autonomous coding agent that works on GitHub repositories and delivers the result as a branch and a pull request (https://jules.google/docs/, accessed 2026-12-21).
- **The product is being switched off, and as of the read date it is already in the read-only window.** "Jules will wind down on December 31, 2026"; sessions could be finished until November 11, 2026, after which "Jules becomes read-only until end of year" (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21). The stated reason is that it was an experiment in async coding agents and that the learnings are feeding into Google Antigravity, "our agent-first platform, Google Antigravity" (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21).
- Data fate: code, branches and pull requests stay in GitHub, but everything Jules itself held - settings, environment variables, scheduled tasks, repo grants, memories, setup scripts, and all sessions including prompt, plan, activity log and patches - is exportable and will otherwise be lost (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21). The export runs through the Jules Tools CLI (`npm install -g @google/jules`, `jules login`) and lands in `~/jules-export`; the folder contains `env-variables.json` with secret values and should be kept private (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21).
- **Consequence for anyone designing on top of Jules:** the drive surface described in (b) is archival. It is worth reading as a design reference, not as an integration target.

#### (b) How a local agent or human drives remote/cloud agents

- REST API. Base URL `https://jules.googleapis.com/v1alpha`, authenticated with the `X-Goog-Api-Key` header. Endpoints: `GET /v1alpha/sources`, `POST /v1alpha/sessions`, `GET /v1alpha/sessions?pageSize=5`, `GET /v1alpha/sessions/SESSION_ID/activities?pageSize=30`, `POST /v1alpha/sessions/SESSION_ID:sendMessage`. "You can have at most 3 API keys at a time." Setting `automationMode: AUTO_CREATE_PR` at session creation makes the finished session expose a pull-request output with its URL, title and description (https://developers.google.com/jules/api.md.txt, accessed 2026-12-21).
- CLI. The `@google/jules` npm package. "The `remote` command is the primary way to interact with Jules sessions running in the cloud", with `jules remote new --repo <repo_name> --session "<prompt>" --parallel <number>` where `--parallel` "Starts multiple parallel sessions to work on the same task", plus `jules remote list --repo`, `jules remote list --session` and `jules remote pull --session <session_id>`. Auth is `jules login` / `jules logout` (https://jules.google/docs/cli/reference.md, accessed 2026-12-21).
- Human flow: the agent plans first and the human reviews the plan and gives feedback before code is written; a session can also be paused, given mid-task feedback, and resumed (https://jules.google/docs/, accessed 2026-12-21).
- GitHub-native entry points: tasks can be started from GitHub Issues, and scheduled tasks can run against a repository (https://jules.google/docs/, accessed 2026-12-21).
- Repo setup is per-repo: an initial setup script configured in the repo sidebar, and an `AGENTS.md` file is detected automatically (https://jules.google/docs/, accessed 2026-12-21).

#### (c) Fleet semantics

**1. Many machines - Partial.** Each task runs in its own short-lived VM, and a human or script can start several at once with `--parallel <number>` (https://jules.google/docs/cli/reference.md, accessed 2026-12-21), but Jules never fans out on its own: nothing in the docs describes an orchestrator that starts child sessions. Concurrency is plan-capped at 3 concurrent tasks on free Jules, 15 on Jules in Pro, 60 on Jules in Ultra (https://jules.google/docs/usage-limits/, accessed 2026-12-21).

**2. Machine identity - No.** The unit is the session, addressed by session id; the VM is created for the task and dies with it. The documented environment model is a per-repo snapshot produced by "Run and Snapshot" that the next task boots from (https://jules.google/docs/environment, accessed 2026-12-21). No durable per-machine id, name or hostname appears in the docs (https://jules.google/docs/environment and https://jules.google/docs/cli/reference.md, accessed 2026-12-21).

**3. Converge config - No.** The configuration surface is one setup script per repo plus a per-repo snapshot (https://jules.google/docs/environment, accessed 2026-12-21). That is a per-repo build step, not a fleet-wide declarative config, and it is not applied to anything already running.

**4. Survive a machine disappearing - No, and this is the sharpest verdict in this document.** The task output survives because branches and pull requests are on GitHub, but everything Jules itself held is gone after December 31, 2026 unless it is exported first (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21). A fleet design that leans on a hosted agent's own state has a hard expiry date, and this one is dated.

#### (d) Economics

- There is no standalone Jules subscription. Access is bundled into Google's consumer AI plans: "Jules in Pro" comes with Google AI Pro at $19.99/month, "Jules in Ultra" comes with Google AI Ultra at $99.99-$199.99/month, and plain Jules is free (https://jules.google/docs/usage-limits/, accessed 2026-12-21).
- Task limits on a rolling 24 hour window: Jules 15 daily tasks and 3 concurrent; Jules in Pro 100 daily and 15 concurrent; Jules in Ultra 300 daily and 60 concurrent. Family plan limits "are not shared or pooled" (https://jules.google/docs/usage-limits/, accessed 2026-12-21).
- Eligibility: an individual @gmail.com account, 18 or older (https://jules.google/docs/, accessed 2026-12-21).
- The cost of the underlying inference inside Jules is not public, and the enterprise terms for Jules are not documented (https://jules.google/docs/, accessed 2026-12-21).
- Because the product is winding down, price and limits are not a live commercial question (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21).

#### (e) Open source status and license

- The agent is proprietary. No public repository implements Jules. The client ships as the closed `@google/jules` npm package (https://jules.google/docs/cli/reference.md, accessed 2026-12-21).
- Because there is no published agent repository, there is no LICENSE file to verify; the license status of Jules internals is not public (https://jules.google/docs/, accessed 2026-12-21).

#### (f) MCP surface

- Jules added MCP server support on 2026-02-02; the session "triggers MCP tools ... when needed" (https://jules.google/docs/changelog/2026-02-02, accessed 2026-12-21).
- The launch set was hand-picked: Linear, Stitch, Neon, Tinybird, Context7 and Supabase. Configuration is by API key only: "Go to the Jules Settings page", "Click on the MCP section", "Plug in your API key for that specific service" (https://jules.google/docs/changelog/2026-02-02, accessed 2026-12-21).
- Arbitrary user-supplied MCP servers, transport types, scopes and a marketplace are not documented (https://jules.google/docs/, accessed 2026-12-21).

#### (g) Stratum comparison

- **origins** - Jules's origin is Google's per-task VM and nothing else (https://jules.google/docs/environment, accessed 2026-12-21). There is no "bring your own machine" path and no customer-deployed worker, so this axis is the thinnest of the four.
- **components** - The per-repo setup script and the per-repo snapshot are the analogue. Stratum's component axis is per-software and layered across origins; Jules has one script per repo and no component graph (https://jules.google/docs/environment, accessed 2026-12-21).
- **clients** - The `@google/jules` CLI with its `remote` subcommands is the analogue of stratum's client axis, "What on my laptop points at a host?" (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). It is the closest match in this set to stratum's model, and it is being switched off on December 31, 2026 (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21).
- **stacks** - No analogue. Jules has no named preset bundle of components, clients and machines; the closest thing is the scheduled-task mechanism, which is a trigger, not a stack (https://jules.google/docs/, accessed 2026-12-21).
- **Where Jules falls short of stratum.** It has no fleet semantics at all: one task per VM, one script per repo, no durable machine identity, and the whole product disappears on a published date (https://jules.google/docs/changelog/2026-10-29, accessed 2026-12-21). Nothing about it converges, and nothing about it survives the vendor.
- **Where Jules beats stratum, and what it teaches.** Jules is the cheapest available proof of a failure mode stratum must design against. The lesson is that whatever a hosted agent holds on the operator's behalf has to be exportable, and whatever the operator needs after the vendor is gone has to live on the operator's side. Stratum already keeps fleet knowledge laptop-local, in `locks/<machine>.toml` per machine (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/config/README.md, accessed 2026-12-21); Jules shows what happens to a design that does not.

### GitHub Copilot coding agent

#### (a) What it calls itself and the job it claims

- GitHub calls it the cloud agent, and describes the experience as "Copilot in the cloud allows for a continuous task flow" (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21). The umbrella claim: "GitHub Copilot can answer questions about your repositories, plan and make changes, review pull requests, and automate repository tasks" (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21).
- The work unit is a branch and a pull request: "Copilot can only work on one branch at a time and can open one pull request per task" (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21).
- The naming history matters because it is confusing in the docs. The product that became the cloud agent was previously called the Copilot coding agent, and its own predecessor was Copilot Workspace, whose technical preview ended on May 30, 2025: "you will not be able to create new Workspaces or access existing ones", and the advice was to "use VS Code Edit/Agent modes plus the newly announced Copilot Coding Agent (formerly Project Padawan)" (https://gist.github.com/idan/15f101b8ff4be8bebe17147c08995363, accessed 2026-12-21).
- The three environment choices are the product's real shape: "you have three environment choices: Cloud (a cloud sandbox), GitHub Actions-based, and Remote (a connection to a custom environment)", where "An environment is the place where the agent executes its work" (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21).

#### (b) How a local agent or human drives remote/cloud agents

- Session entry points, from the same page: the Copilot home page, the Copilot panel inside a file, issue or pull request, the GitHub dashboard, a repository "Agents" tab or panel, Copilot Chat (prompts "can transition from chat into delegated agent work"), a repository and branch, GitHub Mobile, the GitHub Copilot app, IDEs including VS Code and JetBrains, the GitHub Copilot CLI, the pull-request merge box via Agent Merge ("Watch and fix"), code-scanning security campaigns, repository automations that run "on a schedule or in response to repository events", GitHub Agentic Workflows where Markdown-defined tasks run as GitHub Actions workflows, and chat integrations including Microsoft Teams and Slack (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21).
- Custom environments, the closest thing here to a self-hosted agent runtime: "A custom environment is a Linux machine or codespace running the Copilot host, `copilotd`". You register it with `copilot --host-environment "HOST-NAME"`, a command that "starts the host and registers the machine under the name you chose" (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).
- The host outlives the client: "Closing a client connection does not stop the host or the machine" (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).
- Ownership is per-user: "Only you can start sessions on a machine or codespace that you register, and others can't share it" (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).
- Distribution: the prerelease CLI is installed with `npm install -g @github/copilot@prerelease` or `brew install copilot-cli@prerelease`, and the host is distributed as a devcontainer feature image `ghcr.io/github/copilot-host/copilotd:0`, with `:prerelease` for the prerelease channel (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).

#### (c) Fleet semantics

**1. Many machines - Yes.** Cloud sandboxes are per-session; GitHub Actions-based environments are per-job; custom environments are whole machines (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21). A cloud sandbox is an "isolated Linux environment that GitHub creates for a Copilot session" (https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/about-cloud-sandboxes, accessed 2026-12-21).

**2. Machine identity - Partial.** Sandboxes and Actions runners are anonymous and vendor-owned. A custom environment is registered under a name you choose, keeps running independently of your client, and is privately yours ("Only you can start sessions on a machine or codespace that you register") (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21). That is the strongest machine identity in this set of four products, and it is in public preview.

**3. Converge config - Partial.** Configuration is per repository, not per fleet. Setup for Actions-based environments is a workflow file at `.github/workflows/copilot-setup-steps.yml` whose job "must contain a single `copilot-setup-steps` job" running before Copilot starts (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/customize-the-agent-environment, accessed 2026-12-21). MCP servers are configured per repository in GitHub.com (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/configure-mcp-servers, accessed 2026-12-21). There is no single config that describes a fleet of machines and converges them.

**4. Survive a machine disappearing - Partial.** A cloud sandbox keeps a snapshot of its state while stopped and "resumes with your files and in-progress work intact", and sessions "can be shared and resumed across clients" (https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/about-cloud-sandboxes and https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21). Retention is not uniform: cloud sandbox chat data "is retained for the life of the account" while GitHub Actions-based session data "is retained for 28 days" (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21). This is the only one of the four where the agent's working state is explicitly durable across clients.

#### (d) Economics

- Plans, with the cloud agent included: Copilot Pro $10/month; Copilot Pro+ $39/month; Copilot Max $100/month; Copilot Business $19 per granted seat per month; Copilot Enterprise $39 per granted seat per month; "Copilot access" $0 for licensed GitHub Enterprise Cloud users or $10 per user per month standalone; Copilot Student $0; Copilot Free $0, where the individual agents table does not list "Copilot in the cloud" (https://docs.github.com/en/copilot/get-started/plans-for-github-copilot, accessed 2026-12-21).
- Included AI credits per month: Pro base 1,000 and total 1,500; Pro+ base 3,900 and total 7,000; Max base 10,000 and total 20,000; Business 1,900 per user per month; Enterprise 3,900 per user per month; Copilot access has "No included allowance" and is metered separately (https://docs.github.com/en/copilot/get-started/plans-for-github-copilot, accessed 2026-12-21).
- Billing unit: "Copilot usage is measured in AI credits" and "1 AI credit = $0.01 USD" (https://docs.github.com/en/copilot/concepts/billing-and-usage/individuals/billing, accessed 2026-12-21). Billable features are "Copilot Chat, Copilot CLI, 'Copilot cloud agent,' Copilot Spaces, Spark, and third-party coding agents", while "Code completions and next edit suggestions are not billed in AI credits" and are unlimited on paid plans (https://docs.github.com/en/copilot/concepts/billing-and-usage/individuals/billing, accessed 2026-12-21). For organizations the same model applies: "GitHub AI Credits are the billing unit for metered Copilot usage in organizations and enterprises", with the same $0.01 per credit and the same billable feature list including the cloud agent (https://docs.github.com/en/copilot/concepts/billing-and-usage/organizations-and-enterprises/billing, accessed 2026-12-21).
- Cloud sandbox storage is billed separately while a sandbox is stopped, at $0.005 per GiB-month (https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/about-cloud-sandboxes, accessed 2026-12-21).
- Concurrent cloud agent session caps per plan are not documented on the pages read (https://docs.github.com/en/copilot/get-started/plans-for-github-copilot, accessed 2026-12-21).

#### (e) Open source status and license

- The agent is proprietary. GitHub publishes documentation, the `@github/copilot` CLI client, and the devcontainer feature image `ghcr.io/github/copilot-host/copilotd` for the custom-environment host, but not the agent implementation or the host source (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).
- Because `copilotd` is distributed as an image rather than a source repository, there is no LICENSE file to verify for it; the license status is not public (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).
- The `@github/copilot` CLI client is published to npm; its license is not documented on the pages read (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).

#### (f) MCP surface

- MCP servers are configured per repository in GitHub.com settings, as a JSON `mcpServers` object (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/configure-mcp-servers, accessed 2026-12-21).
- Supported server types are local (stdio), http, and sse; secrets use `COPILOT_MCP_`-prefixed names; support is tools-only, with resources and prompts not supported; and the same per-repository configuration is shared by the cloud agent and code review (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/configure-mcp-servers, accessed 2026-12-21).

#### (g) Stratum comparison

- **origins** - GitHub has three, and the third one is the only real analogue in this landscape for stratum's origin axis ("How does a machine come to exist, and how do I reach it?", https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21): a cloud sandbox, a GitHub Actions runner, or your own Linux machine or codespace running `copilotd` (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21). The custom environment is registered by name, keeps running when the client disconnects, and can only be driven by the person who registered it (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21).
- **components** - The setup-steps workflow and the per-repository MCP configuration are the analogues of "what is on the target host" (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). They are per-repository and per-environment rather than a layered component graph, so stratum's `install` / `agent` / `sync` / `configure` / `package` kinds (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21) have no counterpart here.
- **clients** - The `@github/copilot` CLI plus the GitHub MCP Server are the analogue of "What on my laptop points at a host?" (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). GitHub is ahead here: the agent can be driven from issues, chat integrations, mobile, the REST API and automations, not only from a laptop tool (https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent, accessed 2026-12-21).
- **stacks** - No analogue. Copilot Pro+, Max and Enterprise are plan tiers, not named presets that contribute machines and the components, clients and settings they carry (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21).
- **Where Copilot falls short of stratum.** The custom environment is the interesting case: it is the only shipped precedent here for running a hosted coding agent on a machine you own (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21), and it still has no fleet config. Each machine's setup is per repository (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/customize-the-agent-environment, accessed 2026-12-21), and GitHub holds the name-to-machine mapping in its control plane, so the fleet roster still lives on the vendor side. There is no declarative config that converges a set of `copilotd` hosts, and no drift detection against one.
- **Where Copilot is ahead of stratum.** The custom-environment model - register a named machine, it keeps running after you disconnect, only you can start sessions on it (https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-a-custom-environment, accessed 2026-12-21) - is a concrete, already-shipped precedent for stratum's origin and client axes combined. It is the shape stratum should look at if the goal is for hosted agents to drive stratum-managed machines rather than the other way round. The gap stratum still owns is the config side: Copilot has the machine, stratum has the declarative description of what should be on it.

### Factory

#### (a) What it calls itself and the job it claims

- Factory calls itself "an agent-native software development platform" and the product is Droid (https://factory.com/, accessed 2026-12-21). The homepage headline is "Build Your Software Factory", and the surface it lists is Droid CLI, Missions and Automations (https://factory.com/, accessed 2026-12-21).
- The unit of work is a Droid session: "Use the Droid CLI to run Factory from your terminal, editor, tests, and Git workflow" (https://docs.factory.com/droid-cli/overview.md, accessed 2026-12-21).
- The layer above sessions is the workstream, which is the most fleet-shaped abstraction in this set: a workstream "puts a fleet of agents behind one goal and keeps them on it for as long as the goal needs", and you give the orchestrator a goal like "a migration, a feature that spans several services, a backlog of bugs" plus "the constraints that matter, and what done looks like" (https://docs.factory.com/workstreams/overview.md, accessed 2026-12-21).

#### (b) How a local agent or human drives remote/cloud agents

- Droid CLI in the terminal, editor, tests and git workflow, with a headless mode for scripts and CI: "droid exec runs in scripts and CI/CD pipelines with structured input and output formats" (https://docs.factory.com/droid-cli/overview.md, accessed 2026-12-21).
- The desktop app for Local machines: "Agents on this computer stop when you quit the desktop app" (https://docs.factory.com/workstreams/machines.md, accessed 2026-12-21).
- Remote Control for driving a machine you already own: start it with `droid daemon --remote-control` (alias `--remote-access`), and "Your computer connects through Factory's relay service" so "No inbound ports need to be opened". "Droid uses the development setup and git credentials already configured on that computer" (https://docs.factory.com/remote-control.md, accessed 2026-12-21).
- Chat integrations for delegations: "Delegate work to Droid from Slack, Linear, Jira, Microsoft Teams, and Google Chat with shared instructions, plugins, identity, and compute" (https://docs.factory.com/delegations, accessed 2026-12-21).
- Public API: base URL `https://api.factory.ai`, "API version 0.1.0", bearer credential in the `Authorization` header, no credential needed for the health check. The surface covers agent profiles, analytics usage, authentication and org lookup, automations/CI, droid computers, droid execute, environments, health, integrations, machine templates, organization management, readiness reports, service accounts, droid sessions and workstreams, and AutoWiki (https://docs.factory.com/api-reference.md, accessed 2026-12-21).
- The workstream is driven from chat: the orchestrator "records each deliverable as a task, starts agents for each area of the work, on the machines you allow" (https://docs.factory.com/workstreams/overview.md, accessed 2026-12-21).

#### (c) Fleet semantics

**1. Many machines - Yes, the strongest story of the four.** "A workstream can list up to 50 agent machines" (https://docs.factory.com/workstreams/machines.md, accessed 2026-12-21). The machine menu is "your default machine, fresh computers from the orchestrator's environment, and your additional machines", and "The orchestrator reads each machine's description to decide which work to send there" (https://docs.factory.com/workstreams/machines.md, accessed 2026-12-21). The orchestrator "puts as many agents on it as the work needs" (https://docs.factory.com/workstreams/overview.md, accessed 2026-12-21).

**2. Machine identity - Yes.** Droid Computers are "Persistent compute environments hosted and managed by Factory for Droid" that "retain state" - packages, files, services and configuration - between sessions, and managed instances "auto-pause when idle and auto-resume when a new session targets them". Factory assigns names such as `delegation-machine-1` and `delegation-machine-2`, using the lowest available numbers (https://docs.factory.com/droid-computers/overview.md, accessed 2026-12-21). A workstream can name a machine explicitly, otherwise agents use the workstream's default machine (https://docs.factory.com/workstreams/machines.md, accessed 2026-12-21).

**3. Converge config - Partial.** Environments are the analogue: "An Environment is a saved development environment that Droids can run on" and "Factory builds a reusable snapshot with the code cloned and tools installed"; "Rebuild the Environment to update its baseline". The catch is explicit: rebuilding updates the reusable baseline "for new instances only", and existing instance changes stay isolated (https://docs.factory.com/environments/overview.md, accessed 2026-12-21). That is converge-on-rebuild, not converge-on-drift. A Droid Computer started from an Environment keeps its later changes independently, and later Environment rebuilds do not update it (https://docs.factory.com/droid-computers/overview.md, accessed 2026-12-21).

**4. Survive a machine disappearing - Yes for Factory-managed machines, Partial for your own.** "Agents on environment computers and Factory-managed Droid Computers keep working after you close your laptop", while "Agents on this computer stop when you quit the desktop app" (https://docs.factory.com/workstreams/machines.md, accessed 2026-12-21). For Remote Control the boundary is explicit: "Factory does not provision or maintain your computer", the owner is responsible for its security, upkeep, credentials and toolchains, and "Factory skips a Remote Control computer whose daemon is offline and never wakes it" (https://docs.factory.com/remote-control.md, accessed 2026-12-21). The answer therefore depends on who owns the machine, and the party that owns it owns its survival.

#### (d) Economics

- Individual plans: Free $0 per individual, with "Bring your own inference" via ChatGPT, GitHub Copilot, OpenRouter, Vercel AI Gateway, or your own API keys or custom endpoint; Pro $20 per month per individual with full model availability; Plus $100 per month per individual with "~5x the usage of Pro"; Max $200 per month per individual with "~10x the usage of Pro" (https://factory.com/pricing, accessed 2026-12-21).
- Organization plans: Teams $60/month plus $40/month per individual on the pricing page, "up to 10" seats, month-to-month centralized billing and Pro rate limits per seat; Business and Enterprise are "Book demo" with no price stated, so Business and Enterprise prices are not public (https://factory.com/pricing and https://docs.factory.com/pricing/organizations.md, accessed 2026-12-21).
- Seat counts: Teams "up to 10"; Business "Custom"; Enterprise "Unlimited team members" (https://docs.factory.com/pricing/organizations.md, accessed 2026-12-21).
- Enterprise scope of what the money buys: "Dedicated compute with partitioned inference pool", "On-premise deployment options", "Data residency", "SAML/SCIM provisioning", "Zero Data Retention (ZDR)", "Audit logging and activity trails", sub-organizations and SLAs (https://docs.factory.com/pricing/organizations.md, accessed 2026-12-21).
- The unit cost of a machine-hour, and the pricing of a Droid Computer or a Remote Control slot, are not public (https://docs.factory.com/pricing/organizations.md, accessed 2026-12-21).

#### (e) Open source status and license

- The agent is proprietary. No public repository implements Droid.
- Factory-AI publishes adjacent repositories. Licenses below were read from the GitHub API license field and the LICENSE file at each repository root (all accessed 2026-12-21):
  - `factory` - no LICENSE file at the repository root (root contents are `.factory`, `.github`, `.gitignore`, `README.md`, `docs`), and the GitHub API reports no license. It is a docs-only mirror of the product documentation (https://github.com/Factory-AI/factory, accessed 2026-12-21).
  - `droid-sdk-python` - Apache-2.0 (https://github.com/Factory-AI/droid-sdk-python, accessed 2026-12-21).
  - `droid-code-review` - MIT (https://github.com/Factory-AI/droid-code-review, accessed 2026-12-21).
  - `skills` - MIT (https://github.com/Factory-AI/skills, accessed 2026-12-21).
  - `droid-sdk-typescript` - the API reports SPDX `NOASSERTION`, so the license could not be identified automatically; a LICENSE file is present at the repository root, but its terms were not verified from the file itself (https://github.com/Factory-AI/droid-sdk-typescript, accessed 2026-12-21).

#### (f) MCP surface

- Config file and precedence: MCP servers live in `mcp.json` at three levels - user `~/.factory/mcp.json`, folder `.factory/mcp.json` in an ancestor directory, and project `.factory/mcp.json` in the repo root. On a name collision "Droid loads one definition for it", and "Organization-managed servers and the MCP policy always take precedence" (https://docs.factory.com/harness/mcp.md, accessed 2026-12-21).
- Organization control: "Organizations can centrally control which MCP servers are allowed through the `mcpPolicy` setting"; "A server is allowed when any allowlist entry matches its hostname or stdio command or arguments"; "When the policy is enabled with an empty or absent allowlist, all servers are blocked"; and "individual users cannot override it" (https://docs.factory.com/harness/mcp.md, accessed 2026-12-21).
- Transports: "stdio" local processes, "http" Streamable HTTP, and "sse" legacy standalone HTTP+SSE (https://docs.factory.com/harness/mcp.md, accessed 2026-12-21).
- Secrets: expansion uses only "`${NAME}`" against the shell environment, applied to stdio `env`, http/sse `headers`, and `oauth.clientId`/`clientSecret`, but not `command`, `args` or `url`; unset variables fail at connect, and values expand in memory (https://docs.factory.com/harness/mcp.md, accessed 2026-12-21).
- OAuth: `droid mcp auth` handles browser sign-in and tokens are stored in the system keyring; `oauth: false` disables it. Administrators can set a default autonomy risk level per URL pattern through `mcpAutonomyUrlOverrides`, which users cannot weaken (https://docs.factory.com/harness/mcp.md, accessed 2026-12-21).
- Registry: `/mcp` offers "Add MCP server from registry" for servers such as linear, sentry, notion, figma, stripe, supabase, vercel and playwright (https://docs.factory.com/harness/mcp.md, accessed 2026-12-21).

#### (g) Stratum comparison

- **origins** - Factory is the only product in this set with a first-class "your own machine" origin. Remote Control adopts hardware you already run: "Droid uses the development setup and git credentials already configured on that computer", it connects out through the relay so "No inbound ports need to be opened", and the ownership line is explicit: "Factory does not provision or maintain your computer" (https://docs.factory.com/remote-control.md, accessed 2026-12-21). That maps onto stratum's origin axis, whose question is "How does a machine come to exist, and how do I reach it?" (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21) - and Factory's answer is a reachability model without an existence model.
- **components** - Environments are the analogue: "An Environment is a saved development environment that Droids can run on" with "a reusable snapshot with the code cloned and tools installed" (https://docs.factory.com/environments/overview.md, accessed 2026-12-21). Stratum's component axis is per-software and layered across origins; Factory's is one named baseline per Environment that can be rebuilt but not re-applied.
- **clients** - The Droid CLI, the Factory App and the `droid daemon --remote-control` relay are the analogue of "What on my laptop points at a host?" (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). Factory also ships a Public API (`https://api.factory.ai`, version 0.1.0) so a local agent can drive remote sessions and workstreams programmatically (https://docs.factory.com/api-reference.md, accessed 2026-12-21). The relay pattern - dial out, no inbound ports - is directly reusable for stratum's own client axis.
- **stacks** - Workstreams are the analogue of a stratum stack ("a named preset that contributes machines, and the components, clients and settings they carry", https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/README.md, accessed 2026-12-21). A workstream "puts a fleet of agents behind one goal", can list up to 50 agent machines, and takes its machines from the workstream's Machines settings (https://docs.factory.com/workstreams/overview.md and https://docs.factory.com/workstreams/machines.md, accessed 2026-12-21). But it is runtime orchestration over machines that already exist, not a declarative preset that stratum expands into machine declarations before anything runs.
- **Where Factory falls short of stratum.** (1) Convergence is rebuild-only: "Rebuild the Environment to update its baseline" applies "for new instances only", so a running fleet cannot be converged and drift cannot be repaired (https://docs.factory.com/environments/overview.md, accessed 2026-12-21). (2) The fleet roster lives in Factory's control plane, not on your laptop, so the mapping from machine to work disappears with the account; stratum writes `locks/<machine>.toml` per machine locally (https://github.com/tan-yong-sheng/stratum/blob/research/control-plane/config/README.md, accessed 2026-12-21). (3) The durability guarantee is split by machine class - managed computers auto-pause and auto-resume, your own computer is skipped and never woken when its daemon is offline - so a fleet has mixed survival semantics that the operator must track per machine (https://docs.factory.com/droid-computers/overview.md and https://docs.factory.com/remote-control.md, accessed 2026-12-21).
- **Where Factory is ahead of stratum.** It is the only one of the four that makes a machine durable, named and stateful (Droid Computers, `delegation-machine-1`, packages and services retained across sessions, auto-pause and auto-resume), and it can adopt a machine you already own over a relay that needs no inbound ports (https://docs.factory.com/droid-computers/overview.md and https://docs.factory.com/remote-control.md, accessed 2026-12-21). Stratum's laptop-local lockfile is the same instinct about who holds the record; the difference is that stratum also holds the declarative description of what should be on the machine, which Factory still lacks.
## Open-source agent harnesses

The harnesses below are the closest substitutes for stratum on the "what runs on the host" axis: each is a coding agent a developer installs and runs. All were checked 2026-12-21 against primary sources (repo READMEs, LICENSE metadata via GitHub API, official docs sites, official pricing pages). Licenses were confirmed via `gh api repos/<org>/<repo>` SPDX fields.

### Aider (Aider-AI/aider)

- Tagline, verbatim from the repo README: "AI Pair Programming in Your Terminal" (https://github.com/Aider-AI/aider, checked 2026-12-21).
- Runs: local terminal CLI operating on a local git repo. Remote LLM APIs only (many providers via its model config); FAQ nav lists Docker, GitHub Codespaces and Replit as ways to run it yourself on a remote dev environment - there is no built-in remote-host mode (https://aider.chat/docs/faq.html, checked 2026-12-21).
- Drivable from outside: yes, headless. `aider --message/-m`, `--message-file`, `--yes`, `--dry-run` (https://aider.chat/docs/scripting.html). Also a Python API `Coder.create(...).run(...)`, documented as "not officially supported or documented". No MCP client or MCP server mode found in the repo or docs (docs index: https://github.com/Aider-AI/aider/tree/main/aider/website/docs, checked 2026-12-21) - "not verified from a primary source" that MCP exists at all.
- Remote machines: no. It edits files on the machine it runs on; pointing it at a remote model API is not remote-machine control.
- License: Apache-2.0 (GitHub SPDX field). Open source.
- Pricing: free, open source; no paid tier published (FAQ confirms Apache-2.0 open source; no pricing page exists on aider.chat).
- Job claimed: pair-program with an LLM in the terminal against your existing codebase.

### OpenHands (All-Hands-AI/OpenHands)

- Tagline, verbatim from the repo description: "AI-Driven Development"; the current product surface is "OpenHands Agent Canvas" (https://github.com/All-Hands-AI/OpenHands and https://docs.openhands.dev/llms.txt, checked 2026-12-21).
- Runs: Agent Canvas frontend plus an Agent Server backend. Backends: local, Docker/container, "VM / Self-Hosted", managed OpenHands Cloud, Modal, DigitalOcean managed agents (https://docs.openhands.dev/openhands/usage/agent-canvas/backend-setup/remote.md, checked 2026-12-21).
- Drivable from outside: yes, at two levels. (1) Agent Server is an API-key-protected endpoint - "Anyone who can reach Agent Server with its API key can request agent execution in that backend's workspace" (same page). (2) Enterprise exposes an external MCP server: FastMCP over Streamable HTTP with OAuth, tools `list_my_tasks`, `get_task`, `start_task`, `send_message`, gated by `ENABLE_EXTERNAL_MCP`, requires app 1.96.0+ (https://docs.openhands.dev/enterprise/integrations/external-mcp-server.md, checked 2026-12-21).
- Remote machines: yes - the only OSS harness here that provisions/drives remote backends: self-hosted VM backend or managed OpenHands Cloud sandboxes.
- License: MIT (GitHub SPDX field). Open source.
- Pricing (https://www.openhands.dev/pricing, checked 2026-12-21): "Open Source (Free): Free - open source and free to self-host", BYO LLM key. Teams "$500/month - 10 users included (+$50/mo per seat)", 5,000 sessions/month cap. Enterprise "Custom pricing".
- Job claimed: run coding agents (OpenHands plus Claude Code, Codex, Gemini via ACP) on local or remote backends.

### Goose (block/goose)

- Tagline, verbatim from goose-docs.ai: "Your open source AI agent." Repo description: "an open source, extensible AI agent that goes beyond code suggestions - install, execute, edit, and test with any LLM" (https://github.com/block/goose, checked 2026-12-21).
- Runs: CLI (Rust) and Desktop app; now under the Agentic AI Foundation at the Linux Foundation. "goose is a general-purpose AI agent that runs on your machine" (https://goose-docs.ai/, checked 2026-12-21).
- Drivable from outside: yes. `goose acp` exposes goose as an Agent Client Protocol agent over stdio subprocess; `goose serve` "exposes ACP over HTTP and WebSocket" so remote clients can drive sessions, permissions and cancellation (https://goose-docs.ai/docs/oi-kit/acp/index.md, checked 2026-12-21). MCP support is as a client via extensions; goose itself is the agent, not an MCP server for arbitrary tools.
- Remote machines: partially - `goose serve` lets a remote client drive a goose running on a host, but there is no fleet or multi-machine management; the docs claim no provisioning of remote machines.
- License: Apache-2.0. Open source.
- Pricing: free; "No pricing or paid tiers are mentioned" on the docs site (checked 2026-12-21).
- Job claimed: a general-purpose local agent that installs, executes, edits and tests with any of 85+ model providers.

### Cline (cline/cline)

- Tagline, verbatim from the repo description: "Autonomous coding agent as an SDK, IDE extension, or CLI assistant." (https://github.com/cline/cline, checked 2026-12-21).
- Runs: VS Code extension, JetBrains plugin, CLI, desktop app, and an SDK (https://docs.cline.bot/, checked 2026-12-21).
- Drivable from outside: yes. `cline --acp` runs Cline as an ACP agent over stdio for Zed, JetBrains, Neovim, Emacs and any ACP client (https://docs.cline.bot/usage/acp.md). MCP is client-side, including remote servers: "Use either local servers or remote hosted servers" via Streamable HTTP/SSE (https://docs.cline.bot/mcp/mcp-overview.md). Cline does not expose itself as an MCP server.
- Remote machines: yes, two ways. Cline Desktop SSH remote development: "the agent, its tools, and your code live on the remote machine" over an SSH tunnel (Linux/macOS host, key auth only) (https://docs.cline.bot/usage/cline-desktop-ssh.md). Cline Cloud Agents ran tasks in "a secure cloud sandbox" on GitHub repos - but cloud sign-ups closed 2026-12-16 and the service ends 2027-01-15 as part of "Cline is joining Replit" (https://docs.cline.bot/, checked 2026-12-21).
- License: Apache-2.0. Open source; "Cline itself is open source and still works" after the Replit acquisition.
- Pricing: ClinePass "$9.99/month" flat subscription for open models; usage-billing credits pay-as-you-go; both end 2027-01-15. OSS + BYO provider remains free (https://docs.cline.bot/getting-started/clinepass.md and https://docs.cline.bot/, checked 2026-12-21).
- Job claimed: an autonomous coding agent across IDE, CLI, desktop and SDK surfaces.

### Continue (continuedev/continue)

- Tagline, verbatim from continue.dev: "Our mission was always to ensure developers are amplified, not automated." Repo description: "open-source coding agent" (https://www.continue.dev/ and https://github.com/continuedev/continue, checked 2026-12-21).
- Runs: IDE extension (VS Code, JetBrains) and CLI; the repo is archived read-only at final release 2.0.0 and "Continue has joined Cursor" - the company was acquired and the codebase remains freely available (repo README, checked 2026-12-21).
- Drivable from outside: MCP client support for tools/context; Continue Hub serves shared rules/context. No ACP or MCP-server mode verified. No remote-machine capability: it runs where the IDE/CLI runs.
- Remote machines: no.
- License: Apache-2.0. Open source, but unmaintained post-acquisition.
- Pricing: no paid tier published; product sunset, "What about my subscription?" FAQ unresolved on the site.
- Job claimed: an open-source coding agent/assistant inside the IDE.

### Gemini CLI (google-gemini/gemini-cli)

- Tagline, verbatim from the repo description: "An open-source AI agent that brings the power of Gemini directly into your terminal." (https://github.com/google-gemini/gemini-cli, checked 2026-12-21).
- Runs: local terminal CLI only.
- Drivable from outside: yes. `gemini --acp` starts ACP mode - "programmatic control, primarily for IDE and other developer tool integrations", JSON-RPC 2.0 over stdio (https://geminicli.com/docs/cli/acp-mode/, checked 2026-12-21; `docs/cli/acp-mode.md` in repo shows `gemini --acp`). Headless mode: `gemini -p "..."` with `--output-format json` (repo README). MCP support is client-side only: `gemini mcp add/list/remove`, remote servers via URL (https://geminicli.com/docs/tools/mcp-server/, checked 2026-12-21). A `gemini mcp-server` command exposing Gemini as an MCP server is "not verified from a primary source" in current docs - the cli-reference lists only `gemini mcp` for client config.
- Remote machines: no. Sandboxing (seatbelt/container, docs/cli/sandbox.md) is local-execution confinement, not remote hosts.
- License: Apache-2.0. Open source.
- Pricing: no free tier for new users - README states "No free tier or Google AI plans" and "Google AI Pro / Ultra (Google One) moved to Antigravity CLI" on 2026-06-18; now "Designed for Gemini Code Assist Standard / Enterprise licenses", with Gemini API key (pay per token) and Vertex AI as alternatives (repo README, checked 2026-12-21).
- Job claimed: bring Gemini into the terminal as an agentic CLI.

### OpenAI Codex (openai/codex)

- Tagline, verbatim from the repo description: "Coding agent that runs in your terminal." (https://github.com/openai/codex, checked 2026-12-21).
- Runs: CLI (`codex`), IDE extension, Codex Web cloud agent at chatgpt.com/codex, and Codex app.
- Drivable from outside: yes. `codex exec` is the documented non-interactive mode (repo docs/exec.md -> developers.openai.com/codex/noninteractive). `codex mcp-server` runs Codex itself as an MCP server (repo `.github/scripts/issue_labeler.py` labels it "the codex mcp-server command, where codex runs as an MCP server"). `codex mcp` manages MCP client connections including remote Streamable HTTP servers with OAuth (`codex mcp add --url`, `codex mcp login`) (https://learn.chatgpt.com/docs/extend/mcp?surface=cli, checked 2026-12-21). `codex-rs/app-server` is a JSON-RPC/WebSocket server that IDE clients drive, with approval replay on reconnect.
- Remote machines: partial. Codex Cloud runs tasks in "reusable cloud environments" hosted by OpenAI - remote execution, but not user-managed machines; the CLI itself works on the local repo (https://chatgpt.com/codex, checked 2026-12-21).
- License: Apache-2.0. Open source.
- Pricing (https://learn.chatgpt.com/docs/pricing, checked 2026-12-21): Free $0 (Codex in desktop app, limited model), Go $8/month, Plus $20/month, Pro from $100/month, Business $20/user/month billed annually. "API-key sessions use separate API pricing, not your ChatGPT allowance" and get "No cloud-based features".
- Job claimed: a coding agent in the terminal, on the web, and in the IDE, backed by ChatGPT plans or the API.

### Stratum comparison summary

Only two of these harnesses can drive a genuinely remote machine today: OpenHands (self-hosted VM/remote Agent Server backend plus managed Cloud) and Cline Desktop (SSH remote hosts, being sunset with the Replit wind-down). Goose `goose serve` exposes ACP over HTTP/WebSocket, so a remote client can drive a goose on another host, but it manages no fleet and provisions nothing. Codex Cloud and OpenHands Cloud run OpenAI- or vendor-hosted sandboxes - remote execution of tasks, not control of machines the user owns. Aider, Continue, and Gemini CLI are strictly local: they can call remote model APIs and (for Gemini/Codex) be driven over ACP/stdio, but nothing in their docs provisions or manages remote hosts. Stratum's wedge is therefore the local-to-cloud fleet axis itself: config-driven origins, components and clients across machines - a layer none of these harnesses attempt, since each assumes a single interactive user on the machine where the agent runs.
## MCP infrastructure and agent-to-agent protocols

Landscape research for tools that let a LOCAL coding agent drive REMOTE or CLOUD agents.
Cluster: MCP infrastructure and agent-to-agent protocols.

**Access date for every source in this document: 2026-12-21.** All URLs were fetched on that
date. Quotes are verbatim from the linked primary source, except where marked "paraphrase".

**Method and assumptions**

- Primary sources only: the MCP specification and its repository, the MCP docs site, the MCP
  registry repo and docs, the npm registry, GitHub repositories and their LICENSE files, and
  official foundation/announcement pages. Third-party material is marked "second-hand".
- "Current spec revision" is resolved from the spec's own versioning page, which on the access
  date states the current revision is `2026-07-28`. The MCP project has moved past the
  `2025-06-18` / `2025-11-25` revisions that older articles cite.
- Where a fact could not be verified from a primary source, it is written as "not public" or
  "not verified from a primary source" rather than estimated.
- The spec repository was cloned locally (`github.com/modelcontextprotocol/modelcontextprotocol`)
  so that per-revision files could be read directly instead of through truncated HTML.

---

### Topic 1: The MCP specification's transports

#### (a) What it calls itself and the job it claims

The specification defines a transport as a binding, not as a protocol feature set:

- "Protocol semantics are identical on every transport. A transport is a **binding**: it defines
  how messages are framed and delivered, how request metadata is carried, and how cancellation
  and termination are signaled. It does not define what the messages mean"
  - https://modelcontextprotocol.io/specification/2026-07-28/basic/transports.md (accessed 2026-12-21)
- Current revision: "the **current** protocol version is [**2026-07-28**]"
  - https://modelcontextprotocol.io/specification/versioning.md (accessed 2026-12-21)

#### (b) Architecture: which transports the spec defines, and when they changed

Standard bindings in the current revision (`2026-07-28`), quoted verbatim:

1. "stdio: newline-delimited messages over the standard streams of a client-launched subprocess."
2. "Streamable HTTP: each message is an HTTP POST to a single MCP endpoint; replies arrive as a
   JSON object or a request-scoped SSE stream."

- Source: https://modelcontextprotocol.io/specification/2026-07-28/basic/transports.md
  (accessed 2026-12-21)
- "It is also possible for clients and servers to implement [custom transports]."
- Same source.

History across revisions (read from the cloned repo, `docs/specification/<revision>/basic/transports.mdx`):

| Revision | Standard transports (verbatim) |
| --- | --- |
| `2024-11-05` | "MCP currently defines two standard transport mechanisms for client-server communication:" - stdio and "## HTTP with SSE" |
| `2025-03-26` | "The protocol currently defines two standard transport mechanisms" - stdio and Streamable HTTP |
| `2025-06-18` | same two: stdio, Streamable HTTP |
| `2025-11-25` | same two |
| `2026-07-28` | stdio, Streamable HTTP (restructured into a "binding" model) |

Streamable HTTP replaced the old SSE transport: "Streamable HTTP was introduced in protocol
version 2025-03-26 as a replacement for the [HTTP+SSE transport] from protocol version
2024-11-05."
- https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http.md
  (accessed 2026-12-21)

Status of legacy HTTP+SSE in the current revision: it is **Deprecated, not removed**:

- Deprecation registry row: "| [HTTP+SSE transport](/specification/2024-11-05/basic/transports#http-with-sse)
  | [SEP-2596](https://github.com/modelcontextprotocol/modelcontextprotocol/pull/2596) | `2025-03-26` |
  [Streamable HTTP](/specification/2026-07-28/basic/transports/streamable-http) | Three months after
  SEP-2596 reaches Final |"
  - https://modelcontextprotocol.io/specification/2026-07-28/deprecated.md (accessed 2026-12-21)
- Changelog: "Reclassify the HTTP+SSE transport (deprecated since protocol version `2025-03-26`)
  as Deprecated under the feature lifecycle policy"
  - https://modelcontextprotocol.io/specification/2026-07-28/changelog.md (accessed 2026-12-21)

Other `2026-07-28` transport-level changes worth noting for a control-plane landscape:

- "Removal of the GET stream endpoint. Removal of protocol-level sessions."
- "Remove protocol-level sessions and the `Mcp-Session-Id` header from the Streamable HTTP transport."
- "Make MCP stateless: remove the `initialize`/`notifications/initialized` handshake."
  (SEP-2575)
- "Remove SSE stream resumability and message redelivery (the `Last-Event-ID` header and SSE event
  IDs) from the Streamable HTTP transport."
  - All three: https://modelcontextprotocol.io/specification/2026-07-28/changelog.md
    (accessed 2026-12-21)

#### MCP over SSH: protocol feature or deployment pattern?

**Verdict: deployment pattern. Not a protocol feature, and not even a sanctioned core extension.**

Evidence, primary sources:

1. The full spec tree for **every** revision in the repository (`2024-11-05`, `2025-03-26`,
   `2025-06-18`, `2025-11-25`, `2026-07-28`, and `draft`) contains **zero** occurrences of the
   string "ssh" (case-insensitive). Verified by `grep -rin "ssh" docs/specification/` over the
   cloned repo on 2026-12-21. The `2026-07-28` transports directory contains only
   `index.mdx`, `stdio.mdx`, `streamable-http.mdx`.
2. The spec's extension point is a *custom transport*, and the text names byte-stream channels
   but not SSH:
   - "Clients and servers **MAY** implement additional custom transport mechanisms to suit their
     specific needs. The protocol is transport-agnostic and can be implemented over any
     communication channel that supports bidirectional message exchange."
   - "Custom transports that run over a reliable bidirectional byte stream (e.g., Unix domain
     sockets or TCP) **SHOULD** reuse the [stdio framing] rather than defining a new one: the
     stdio binding is just newline-delimited JSON-RPC over a byte stream, and only its
     process-lifecycle rules are specific to standard streams."
   - https://modelcontextprotocol.io/specification/2026-07-28/basic/transports.md
     (accessed 2026-12-21)
3. The MCP project's own docs mention SSH only as a **deployment/access-control boundary around
   a local server**, in the Inspector security guide:
   - "If you need the Inspector reachable by others, put a real access-control boundary in front
     of it: an authenticating reverse proxy, an SSH tunnel, or a private network."
   - https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector/security.md
     (accessed 2026-12-21)
   The Inspector TUI doc also mentions working "on a remote host over SSH" for the operator's own
   shell, not as a protocol transport.
4. The Transports Working Group charter defines the scope as transport bindings and
   transport-adjacent architecture "across local and remote deployments", with no SSH item:
   - https://modelcontextprotocol.io/community/working-groups/transports.md (accessed 2026-12-21)

Practical consequence: "MCP over SSH" in the wild means one of (a) running a stdio MCP server on
a remote host and launching it through `ssh host <command>` (a custom transport over a
bidirectional byte stream, using stdio framing), (b) `ssh -L`/`-R` tunnelling a local server so
it looks local, or (c) putting a Streamable HTTP server on the far side of an SSH tunnel. All
three are deployment patterns layered on the two standard bindings.

#### (c) Fleet semantics

**Not applicable for transports as such.** A transport binding carries messages; it has no
inventory, no machine identity, no configuration convergence, and no persistence requirement.
The closest fleet-adjacent concept in the spec is not a transport but the registry (Topic 3) and
the `server/discover` RPC (Topic 2). Transports are stateless bindings by construction, and the
current revision deliberately removed session state ("Make MCP stateless"), which removes any
notion of a long-lived per-machine session a control plane could track.

#### (d) Economics

Free and open. The MCP specification is published by the MCP project under an open license; the
registry LICENSE states the project is "undergoing a licensing transition from the MIT License to
the Apache License, Version 2.0" - see Topic 3 for the exact text. No fee, per-call charge, or
sponsorship is attached to the transports themselves.

#### (e) Open source status and license

- MCP specification repository `modelcontextprotocol/modelcontextprotocol`: transitioning from MIT
  to Apache-2.0 (exact wording quoted in Topic 3). Documentation contributions (excluding
  specifications) are CC-BY-4.0. The spec text itself is the normative artifact.
- SPDX: `MIT` and `Apache-2.0` (in transition), `CC-BY-4.0` for non-spec docs.

#### (f) Stratum comparison

Closest analogue: none at the transport layer, and that is the finding. Stratum's `clients` axis
("What on my laptop points at a host?") is the nearest conceptual overlap: a Stratum client is a
local pointer at a remote host. MCP's Streamable HTTP binding is the same shape with a fixed URL
and bearer token. Where Stratum falls short of the MCP world is not applicable in reverse; where
MCP falls short of Stratum is the point:

- MCP has no machine identity model. A remote MCP server URL plus a token is the entire handle.
  There is no per-machine key, no hostname, no lifecycle state.
- MCP has no convergence. A config file listing server URLs is hand-maintained; nothing reconciles
  the desired fleet against what is actually reachable.
- MCP has no survival story. A remote server that disappears is a connection error. Nothing in
  the protocol records that the machine was expected to be there.

So for a local agent driving remote agents, MCP supplies the **wire** and the **address**, and
nothing of the **fleet**. A control plane has to be bolted on top, and the off-the-shelf MCP
ecosystem does not supply one.

---

### Topic 2: Remote MCP servers

#### (a) What it calls itself and the job it claims

- "Remote MCP servers extend AI applications' capabilities beyond your local environment,
  providing access to internet-hosted tools, services, and data sources."
- "Remote MCP servers function similarly to local MCP servers but are hosted on the internet
  rather than your local machine."
  - https://modelcontextprotocol.io/docs/2026-07-28/develop/connect-remote-servers.md
    (accessed 2026-12-21)
- On the protocol side, a remote server is defined by the binding, not by a separate concept:
  "In the **Streamable HTTP** transport, the server operates as an independent process that can
  handle multiple client connections."
  - https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http.md
    (accessed 2026-12-21)

#### (b) Architecture: transport, auth, discovery

**Transport.** One HTTP endpoint that accepts POST:

- "The server exposes a single HTTP endpoint (the **MCP endpoint**) that accepts POST."
- "The client sends every JSON-RPC request or notification as its own HTTP POST."
- Same URL as above (accessed 2026-12-21).

**Authorization.** The current spec splits authorization across four pages
(`authorization/index`, `authorization-server-discovery`, `client-registration`,
`security-considerations`) under
https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/index.md
(accessed 2026-12-21):

- "Authorization is **OPTIONAL** for MCP implementations."
- "Implementations using an HTTP-based transport **SHOULD** conform to this specification."
- "Implementations using an STDIO transport **SHOULD NOT** follow this specification, and
  instead retrieve credentials from the environment."
- "Implementations using alternative transports **MUST** follow established security best
  practices for their protocol."
- Roles: "A protected _MCP server_ acts as an OAuth 2.1 resource server"; "An _MCP client_ acts as
  an OAuth 2.1 client."
- Standards the mechanism is built on, quoted from the same page: "OAuth 2.1 IETF DRAFT
  (draft-ietf-oauth-v2-1-13)", "OAuth 2.0 Bearer Token Usage (RFC6750)", "OAuth 2.0 Authorization
  Server Metadata (RFC8414)", "OAuth 2.0 Dynamic Client Registration Protocol (RFC7591)",
  "Resource Indicators for OAuth 2.0 (RFC8707)", "OAuth 2.0 Protected Resource Metadata
  (RFC9728)", "OAuth 2.0 Authorization Server Issuer Identification (RFC9207)", plus OAuth Client
  ID Metadata Documents and OpenID Connect Discovery 1.0.
- Requirement examples on that page: "Authorization servers **MUST** implement OAuth 2.1 with
  appropriate security..." and "MCP servers **MUST** implement OAuth 2.0 Protected Resource
  Metadata (RFC9728)".
- Change in `2026-07-28`: "Deprecate the OAuth 2.0 Dynamic Client Registration Protocol
  (RFC7591) as a client registration mechanism in favor of Client ID Metadata Documents".
  (https://modelcontextprotocol.io/specification/2026-07-28/changelog.md, accessed 2026-12-21)

Note the split that matters for a control plane: **the auth spec is HTTP-transport-specific**.
A stdio server reached over SSH or a local subprocess is explicitly outside the OAuth model and
"retrieve[s] credentials from the environment".

**Discovery.** Two mechanisms:

1. In-band, mandatory on the server side, new in `2026-07-28`: "Add `server/discover`: servers
   MUST implement this RPC to advertise their supported protocol versions, capabilities, and
   identity. Clients MAY call it before any other request for up-front version selection, or use
   it as a backward-compatibility probe on STDIO"
   - https://modelcontextprotocol.io/specification/2026-07-28/changelog.md (accessed 2026-12-21)
   - Specification page: https://modelcontextprotocol.io/specification/2026-07-28/server/discover
2. Out-of-band, pre-connection: SEP-2127 "MCP Server Cards - HTTP Server Discovery", Status
   "Final", Type "Extensions Track", extension identifier
   `io.modelcontextprotocol/server-card`, created 2026-01-21. Abstract: "This SEP proposes adding a
   standardized, self-contained format to describe MCP servers for pre-connection discovery.
   This enables clients to automatically discover available transports, protocol versions, and
   connection guidance before establishing a connection."
   - https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/seps/2127-mcp-server-cards.md
     (accessed 2026-12-21). The wire format lives in a separate repository,
     `github.com/modelcontextprotocol/experimental-ext-server-card`.

#### (c) Fleet semantics

**Not applicable to the protocol.** A remote MCP server is addressed by URL plus credentials.
There is no machine identity, no inventory, no configuration convergence, no liveness registry,
and nothing that survives a server disappearing. The one genuinely fleet-adjacent piece of MCP
is the **Registry** (Topic 3), which is a metadata catalog of servers, not a control plane over
running machines: it records where a server lives, not whether it is up.

#### (d) Economics

The protocol is free and open. Hosting a remote MCP server is the operator's cost; the spec
mandates no pricing. Where a hosted remote server is offered by a vendor, that vendor's pricing
page is the only source of truth, and those are third-party (see Topic 7).

#### (e) Open source status and license

The protocol and its SDKs are open source (MCP project, Apache-2.0 in transition from MIT - see
Topic 3 for the LICENSE text). Individual server implementations carry their own licenses.

#### (f) Stratum comparison

- **Origins** (where machines live): MCP remote servers use a URL. Stratum origins use a provider
  account plus a host definition. MCP has no provider-account concept at all.
- **Components** (software on machines): MCP remote servers assume the operator has already
  deployed the server. Stratum installs and configures components on hosts from one declaration.
  MCP has no equivalent of `kind = "install" | "agent" | "sync" | "configure"`.
- **Clients** (laptop pointers at hosts): this is the one overlap. A Claude Code or Cursor entry
  pointing at `https://host/mcp` is a Stratum-like client pointer, but it is a hand-written config
  line rather than a resolved, validated pointer set.
- Stratum's gaps against this topic: nothing in MCP lets you express "these 40 hosts should each
  expose an MCP server with these env vars and this version", or "rotate the token on all of them
  and prove the rollout".

---

### Topic 3: The official MCP Registry

#### (a) What it calls itself and the job it claims

- "The MCP Registry is the official centralized metadata repository for publicly accessible MCP
  servers, backed by major trusted contributors to the MCP ecosystem such as Anthropic, GitHub,
  PulseMCP, and Microsoft."
  - https://modelcontextprotocol.io/registry/about.md (accessed 2026-12-21)
- The Registry provides: "A single place for server creators to publish metadata about their
  servers"; "Namespace management through DNS verification"; "A REST API for MCP clients and
  aggregators to discover available servers"; "Standardized installation and configuration
  information".
  - Same source.
- Repository description: "A community driven registry service for Model Context Protocol (MCP)
  servers."
  - https://github.com/modelcontextprotocol/registry (accessed 2026-12-21)

**Status: preview, not GA.** The same note appears on the about, FAQ, remote-servers and terms
pages:

- "The MCP Registry is currently in preview. Breaking changes or data resets may occur before
  general availability."
  - https://modelcontextprotocol.io/registry/faq.md (accessed 2026-12-21)
- "While the system is now more stable, this is still a preview release and breaking changes or
  data resets may occur." and "The Registry API has entered an **API freeze (v0.1)**"
  - https://raw.githubusercontent.com/modelcontextprotocol/registry/main/README.md
    (accessed 2026-12-21)

**Who runs it.** The `modelcontextprotocol` GitHub organization, run by a Registry Working Group.
The README names the working group: "Radoslav Dimitrov (Stacklok), WG Lead; Tadas Antanavicius
(PulseMCP); Bob Dickinson (TeamSpark); Preeti Dewani (Ravenmail)". The legal side is pinned by
the Terms of Service, effective date 2025-09-02, "governed by the laws of the State of California".

#### (b) Architecture: endpoints, publishing, ownership verification

- "Official MCP Registry API" - "The REST API served at `https://registry.modelcontextprotocol.io`,
  which is a superset of the MCP Registry API. Its OpenAPI spec can be downloaded from
  https://registry.modelcontextprotocol.io/openapi.yaml"
- "'MCP registry' - A third-party service that provides an MCP Registry API."
  - https://modelcontextprotocol.io/registry/faq.md (accessed 2026-12-21)
  Note the deliberate terminology split in the FAQ: only the service at
  `registry.modelcontextprotocol.io` is "official".
- **Publishing is not a pull request**: "Publishing an MCP server does **not** happen through a
  pull request to this repository." It uses the `mcp-publisher` CLI (built via `make publisher`).
  - https://raw.githubusercontent.com/modelcontextprotocol/registry/main/README.md and
    https://github.com/modelcontextprotocol/registry (accessed 2026-12-21)
- **Ownership verification** is by namespace, not by server hosting: "the Registry verifies that
  you control the namespace in the server `name` using your authentication method. It does **not**
  verify that you control the remote URL, regardless of authentication method".
  Methods include GitHub OAuth, GitHub OIDC, DNS verification and HTTP verification
  (e.g. `me.adamjones/my-cool-mcp` requires proving ownership of `adamjones.me` "via DNS or HTTP
  challenge").
  - https://modelcontextprotocol.io/registry/remote-servers.md and
    https://modelcontextprotocol.io/registry/authentication.md (accessed 2026-12-21)
- **Remote servers are first-class entries.** The `server.json` document carries a `remotes`
  array. Verbatim example from the official page:

```json
{
  "$schema": "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json",
  "name": "com.example/acme-analytics",
  "title": "ACME Analytics",
  "description": "Real-time business intelligence and reporting platform",
  "version": "2.0.0",
  "remotes": [
    {
      "type": "streamable-http",
      "url": "https://analytics.example.com/mcp"
    }
  ]
}
```

  - https://modelcontextprotocol.io/registry/remote-servers.md (accessed 2026-12-21)
  - "A remote server **MUST** be publicly accessible at its specified URL."
  - "A server with only `remotes` does not need a `packages` entry, so the package ownership
    verification described in Package Types does not apply."
- **Metadata format**: "Server metadata is stored in a standardized [`server.json` format]" with
  "The server's unique name (e.g., `io.github.user/server-name`)", "Where to locate the server
  (e.g., npm package name, remote server URL)", "Execution instructions (e.g., command-line args,
  env vars)", "Other discovery data (e.g., description, server capabilities)".
  - https://modelcontextprotocol.io/registry/about.md (accessed 2026-12-21)
- **Unpublishing**: "you can change your server's status to `deleted` using the `mcp-publisher
  status` command".
  - https://modelcontextprotocol.io/registry/faq.md (accessed 2026-12-21)

#### (c) Fleet semantics

Partial, and weaker than it looks. The registry is a **catalog**, not a fleet:

- It records *where a server is published* (name, remote URL, package, versions), which is
  Stratum-like in that one config file can enumerate many remote servers.
- It does **not** track running machines, liveness, versions actually deployed, or whether the
  URL still resolves. The registry explicitly does not verify control of the remote URL.
- There is no machine identity: the namespace is an identity of the *publisher*, not of the host
  running the server.
- Nothing converges a fleet, and nothing records an expected-but-absent machine.

#### (d) Economics

- No fee schedule is stated. The Terms of Service (effective 2025-09-02) contain no pricing or
  fee provisions and set out access terms only:
  - "No Warranties. The Registry is provided "as is" with no warranties of any kind. That means we
    don't guarantee the accuracy, completeness, safety, durability, or availability of the
    Registry, servers included in the registry, or Registry Data."
  - "The Registry is intended to be a centralized repository of MCP servers developed by community
    members to facilitate easy access by AI applications."
  - https://modelcontextprotocol.io/registry/terms-of-service.md (accessed 2026-12-21)
- Data license is public-domain dedication, not a fee: "you agree that metadata about MCP servers
  you submit ... is intended to be public, and will be dedicated to the public domain under CC0
  1.0 Universal".
  - Same source.
- No take rate, no per-call charge, no sponsorship is described on the registry's own pages.

#### (e) Open source status and license

The registry software is open source with a **mixed, transitioning license**. Verbatim from
https://raw.githubusercontent.com/modelcontextprotocol/registry/main/LICENSE (accessed 2026-12-21):

- "The MCP project is undergoing a licensing transition from the MIT License to the Apache
  License, Version 2.0 ("Apache-2.0"). All new code and specification contributions to the
  project are licensed under Apache-2.0. Documentation contributions (excluding specifications) are
  licensed under CC-BY-4.0."
- "Contributions for which relicensing consent has been obtained are licensed under Apache-2.0.
  Contributions made by authors who originally licensed their work under the MIT License and who
  have not yet granted explicit permission to relicense remain licensed under the MIT License."

SPDX ids present in that file: `Apache-2.0`, `MIT`, `CC-BY-4.0`. The registry's *data* is
separately CC0-1.0 by the Terms of Service.

#### (f) Stratum comparison

The closest analogue in the MCP world to Stratum's "one config, many machines" idea is the
registry, and the gap is instructive:

- Registry: a **push** model at publish time. The publisher uploads metadata once. Clients poll
  the REST API.
- Stratum: a **reconcile** model. `stratum plan` prints the ordered deploy steps; `stratum apply`
  executes them; `stratum status --live` reports fleet status. The registry has no equivalent of
  plan/apply/status.
- The registry gives you a *list of servers you could reach*. Stratum gives you *the state of the
  machines you own*. A registry entry that points at a dead URL is indistinguishable from a live
  one.
- Nothing in the registry lets you say "on these 12 hosts, install this server version, with these
  env vars, and prove it".

---

### Topic 4: MCP-over-SSH and tunneling tooling

#### (a) What these tools call themselves and the job they claim

The honest summary of this layer: **there is no official "MCP over SSH" project.** What exists is
(a) community bridge packages that let a stdio-only client talk to a remote HTTP server, and
(b) community stdio-to-HTTP proxies. All are outside the `modelcontextprotocol` GitHub
organization; none is referenced by the MCP specification.

**`mcp-remote`** (npm `mcp-remote`):

- npm registry metadata (accessed 2026-12-21, https://registry.npmjs.org/mcp-remote):
  - latest version `0.19.0`, license `MIT`
  - description: "Remote proxy for Model Context Protocol, allowing local-only clients to connect
    to remote servers using oAuth"
  - repository: `git+https://github.com/punkpeye/mcp-remote.git`
  - maintainer: `punkpeye`
- GitHub repository description (https://github.com/punkpeye/mcp-remote, accessed 2026-12-21):
  "Connect an MCP Client that only supports local (stdio) servers to a Remote MCP Server."

**`mcp-proxy`** (npm `mcp-proxy`, by the same maintainer):

- npm registry metadata (accessed 2026-12-21, https://registry.npmjs.org/mcp-proxy):
  - latest version `6.11.8`, license `MIT`
  - description: "A TypeScript SSE proxy for MCP servers that use stdio transport."
  - repository: `git+https://github.com/punkpeye/mcp-proxy.git`
- GitHub description: "A TypeScript streamable HTTP and SSE proxy for MCP servers that use stdio
  transport." It converts stdio to streamable HTTP or SSE (and offers `startStdioServer` for the
  inverse direction).
  - https://github.com/punkpeye/mcp-proxy (accessed 2026-12-21)

**`sparfenyuk/mcp-proxy`** (Python, same name, different project - name collisions are real here):

- "A bridge between Streamable HTTP and stdio MCP transports"; "The `mcp-proxy` is a tool that
  lets you switch between server transports."
  - https://github.com/sparfenyuk/mcp-proxy (accessed 2026-12-21). License MIT.

#### (b) Architecture: how a local agent reaches a remote server through these tools

- `mcp-remote`: the local MCP client launches `mcp-remote` as a stdio subprocess;
  `mcp-remote` speaks HTTP to the remote server and performs the OAuth dance for the client,
  presenting a stdio interface to the client. Transport conversion plus credential acquisition.
  Auth: OAuth against the remote server's authorization server; per the npm description "using
  oAuth".
- `mcp-proxy`: the local host runs a proxy that spawns a stdio MCP server as a subprocess and
  re-serves it over streamable HTTP or SSE (or the reverse), so that a remote client can reach a
  locally-hosted server.
- SSH specifics: **neither npm `mcp-remote` nor npm `mcp-proxy` documents an SSH transport.**
  The `mcp-remote` README contains exactly one mention of SSH, and it is about the browser
  redirect, not the transport - verbatim: "The default flow needs a browser on this machine and a
  loopback port to redirect back to - which a cron job, an SSH session or a container does not
  have. If your authorization server supports the OAuth Device Authorization Grant, `--device-code`
  moves the browser to whatever machine you are actually sitting at". So the actual
  "MCP over SSH" in the wild is done by composing these with plain SSH at the command line:
  - Run a stdio server on the far host and point the client's stdio command at
    `ssh <host> <command>` (custom transport over a bidirectional byte stream; see Topic 1).
  - `ssh -L` / `-R` forwarding so a local stdio server or a remote HTTP endpoint appears on the
    other side.
  - The official Inspector docs name exactly this pattern as an access-control boundary: "an
    authenticating reverse proxy, an SSH tunnel, or a private network"
    (https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector/security.md, accessed
    2026-12-21).
  - Anthropic's own Claude Code docs point at `mcp-remote` for the same reason (see Topic 5):
    "For remote hosts that require sign-in, you can use `mcp-remote` to handle authentication
    automatically."
- **Direction warning.** The npm ecosystem is full of `mcp-ssh-*` packages (for example
  `mcp-ssh-manager` 4.4.15, MIT; `ssh-mcp-pro` 1.38.0, AGPL-3.0-only; `@pyrokine/mcp-ssh` 4.0.0,
  MIT; `mcp-ssh` 1.0.1, MIT), fetched from
  https://registry.npmjs.org/-/v1/search?text=mcp%20ssh&size=15 (accessed 2026-12-21). These are
  **MCP servers that use SSH as a tool** (run commands, move files over SSH) - the opposite
  direction from carrying the MCP protocol over SSH. They are a local agent driving remote
  *shell access*, not remote MCP agents. Do not conflate the two.

#### (c) Fleet semantics

**Not applicable.** Each of these tools is a one-client-to-one-server adapter:

- No machine inventory, no per-machine identity, no desired-state reconciliation.
- No persistence: if the remote host or the tunnel dies, the bridge process is dead; nothing
  records that the endpoint was expected.
- Configuration is a client-local command line, so N remote servers means N hand-maintained
  entries.

The one thing MCP gives you that is fleet-adjacent is the **registry** (Topic 3) listing remote
server URLs, which is discovery of endpoints, not management of machines.

#### (d) Economics

All of the tooling above is free and open source (MIT, with `ssh-mcp-pro` at AGPL-3.0-only). They
are npm packages with no per-call or per-seat pricing, and no marketplace take rate. The cost of
the pattern is operational: someone must keep the tunnel, the host, and the auth alive. No
package publishes a hosted price for this path; the closest thing to a published price is the
third-party hosting products covered in Topic 7.

#### (e) Open source status and license

| Tool | SPDX | Notes |
| --- | --- | --- |
| `mcp-remote` (npm) | MIT | community, `punkpeye/mcp-remote` |
| `mcp-proxy` (npm) | MIT | community, `punkpeye/mcp-proxy` |
| `sparfenyuk/mcp-proxy` | MIT | community, Python |
| `ssh-mcp-pro` (npm) | AGPL-3.0-only | community; SSH-as-tool direction |
| `mcp-ssh-manager`, `mcp-ssh`, `@pyrokine/mcp-ssh` | MIT | community; SSH-as-tool direction |

None is published under the `modelcontextprotocol` GitHub organization, so **none is official**.

#### (f) Stratum comparison

- Closest analogue: `mcp-remote` is a Stratum **client** in the narrow sense - "what on my laptop
  points at a host" - but with none of the fleet machinery.
- Where Stratum is stronger: it resolves a whole fleet (origins, components, clients) from one
  config and can report live status. `mcp-remote` handles exactly one URL per process.
- Where MCP tooling is stronger: `mcp-remote` solves the OAuth dance for arbitrary MCP clients
  that never implemented remote transport. Stratum has no equivalent of "make a remote server
  reachable with credentials to a client that does not speak HTTP".

---

### Topic 5: Claude Code's remote MCP support

All sources in this section are official Anthropic documentation, accessed 2026-12-21.
Note on quoting: the docs use em dashes and curly quotes; they are rendered here as hyphens and
plain double quotes to keep this file ASCII only. The wording is otherwise verbatim.

#### (a) What it calls itself and the job it claims

Claude Code is an MCP **client** first, and can also be an MCP **server**.

- Server side, verbatim: "You can use Claude Code itself as an MCP server that other applications
  can connect to:" followed by "# Start Claude as a stdio MCP server / claude mcp serve".
  - https://code.claude.com/docs/en/mcp#use-claude-code-as-an-mcp-server (accessed 2026-12-21)
- Scope of what it exposes, verbatim: "This MCP server only exposes Claude Code's tools to your
  MCP client, so your own client is responsible for implementing user confirmation for individual
  tool calls."
  - Same URL.
- Client side, verbatim: "MCP servers can be configured at three scopes. The scope you choose
  controls which projects the server loads in and whether the configuration is shared with your
  team. Administrators can also deploy or provide servers for every user via managed configuration."
  - https://code.claude.com/docs/en/mcp#mcp-installation-scopes (accessed 2026-12-21)

#### (b) Architecture: config keys, auth, discovery

**Config scopes and files** (verbatim table from the same page):

| Scope | Loads in | Shared with team | Stored in |
| - | - | - | - |
| Local | Current project only | No | `~/.claude.json` |
| Project | Current project only | Yes, via version control | `.mcp.json` in project root |
| User | All your projects | No | `~/.claude.json` |

Plugin scope uses `.mcp.json` at the plugin root or inline `mcpServers` in `plugin.json`; managed
scope is documented at https://code.claude.com/docs/en/managed-mcp (accessed 2026-12-21).

**Remote (HTTP) server config keys.** Verbatim from
https://code.claude.com/docs/en/mcp (accessed 2026-12-21):

```json
{
  "mcpServers": {
    "shared-server": {
      "type": "http",
      "url": "https://example.com/mcp"
    }
  }
}
```

and with auth and env expansion:

```json
{
  "mcpServers": {
    "api-server": {
      "type": "http",
      "url": "${API_BASE_URL:-https://api.example.com}/mcp",
      "headers": {
        "Authorization": "Bearer ${API_KEY}"
      }
    }
  }
}
```

Key facts, verbatim:

- "When configuring MCP servers via JSON in `.mcp.json`, `~/.claude.json`, or `claude mcp add-json`,
  the `type` field accepts `streamable-http` as an alias for `http`."
- "A JSON entry that has a `url` but no `type` is a configuration error, because Claude Code reads
  an entry with no `type` as a stdio server."
- Error text Claude Code emits: "MCP server \"<name>\" has a \"url\" but no \"type\"; add \"type\":
  \"http\" (or \"sse\" / \"ws\") to this entry".
- WebSocket is a supported remote type: "The `type: \"ws\"` entry accepts the same `url`, `headers`,
  `headersHelper`, `timeout`, and `alwaysLoad` fields as `http`."
- Supported remote fields per the docs: `type`, `url`, `headers`, `headersHelper`, `timeout`,
  `alwaysLoad`.

**Auth.** Verbatim, https://code.claude.com/docs/en/mcp-quickstart#connect-a-server-that-requires-sign-in
(accessed 2026-12-21):

- "Hosted services like Sentry, Linear, and Notion run their MCP servers behind OAuth: you add the
  server's URL, then sign in through your browser."
- `claude mcp add --transport http sentry https://mcp.sentry.dev/mcp`, then "After adding, `claude
  mcp list` shows the server with `! Needs authentication`."
- "Servers that authenticate with a static token instead of OAuth take the token at add time with
  `--header \"Authorization: Bearer <token>\"`."
- CLI: "claude mcp login <name> | Run a configured MCP server's OAuth flow without opening the
  interactive `/mcp` panel. Works for HTTP, SSE, and claude.ai connector servers. Add
  `--no-browser` over SSH to print the authorization URL instead of opening a browser."
  - https://code.claude.com/docs/en/cli-reference (accessed 2026-12-21)
- "claude mcp logout <name> | Clear stored OAuth credentials for an MCP server".

**Discovery.** Two discovery surfaces, both Anthropic-operated:

- The Anthropic Directory, at https://claude.ai/directory. Claude Code's docs point at it: "To
  connect a different service, substitute its URL, which you can find in the Anthropic Directory
  or the service's documentation."
- claude.ai connectors: "claude mcp add --web <name> <url> | Add a remote MCP server to your
  claude.ai account as a connector. Sends you to claude.ai to finish adding it. Requires Claude
  Code v2.1.330 or later, and v2.1.332 or later on Team and Enterprise plans." Example given:
  `claude mcp add --web notion https://mcp.notion.com/mcp`.
- The important caveat, verbatim from Anthropic's own security page: "Anthropic reviews connectors
  against its listing criteria before adding them to the Anthropic Directory, but does not
  security-audit or manage any MCP server."
  - https://code.claude.com/docs/en/security#mcp-security (accessed 2026-12-21)

**SSH.** Claude Code's docs do not define an MCP-over-SSH transport. SSH appears only as an
operational convenience: the `--no-browser` flag on `claude mcp login` exists for running the
OAuth flow "over SSH", and for sign-in on a remote host the docs point at `mcp-remote`
(see Topic 4): "For remote hosts that require sign-in, you can use `mcp-remote` to handle
authentication automatically."

#### (c) Fleet semantics

**Mostly not applicable, with one partial exception.**

- The MCP configuration is per-machine and per-user. Scopes are "current project", "all your
  projects", and team-shared via version control. There is no inventory of remote servers, no
  reconciliation of a desired state, no per-host identity, and no record of whether a remote
  server is currently reachable.
- The partial exception is **managed configuration**: `managedMcpServers` lets an administrator
  push the same remote MCP server set to every user's Claude Code. That is a config-distribution
  primitive, i.e. it converges the *clients*, not a fleet of remote agents. Nothing in it tracks
  the state of the remote servers it points at.
- Nothing in Claude Code's MCP layer survives a remote server disappearing beyond a reconnect
  attempt; there is no expectation model and no "this host should be here" record.

#### (d) Economics

- Claude Code itself is a paid product billed on plans plus API token consumption. Verbatim from
  https://code.claude.com/docs/en/costs (accessed 2026-12-21): "Claude Code charges by API token
  consumption. For subscription plan pricing (Pro, Max, Ultra, Team, Enterprise), see
  claude.com/pricing." and "Across enterprise deployments, the average cost is around $13 per
  developer per active day and $150-250 per developer per month, with costs remaining below $30
  per active day for 90% of users."
- MCP itself is not separately priced by Anthropic: there is no per-MCP-server fee, no per-call
  charge, and no marketplace take rate for MCP servers used from Claude Code. Remote servers are
  priced by their own vendors, on their own pages.
- `claude mcp add --web` (claude.ai connectors) requires "Claude Code v2.1.330 or later, and
  v2.1.332 or later on Team and Enterprise plans", so connector use is tied to paid plans.

#### (e) Open source status and license

- Claude Code is **not** open source. The npm package metadata for `@anthropic-ai/claude-code`
  (latest version 2.1.353) carries the license field `"license":"SEE LICENSE IN README.md"` and
  the author "Anthropic" - a proprietary commercial license, not an SPDX identifier.
  - https://registry.npmjs.org/@anthropic-ai/claude-code/latest (accessed 2026-12-21)
- The MCP protocol and the SDKs it uses are open source (Apache-2.0 in transition from MIT; see
  Topic 3), but Claude Code's own implementation of them is closed.

#### (f) Stratum comparison

- Closest analogue: Claude Code's `.mcp.json` / `~/.claude.json` is a Stratum **clients** file
  (a laptop-side pointer at a remote host), and nothing more. Stratum's `clients` are resolved
  pointers with validated targets; Claude Code's are hand-written URLs.
- Where Stratum is stronger: Stratum can enumerate, validate, and diff a whole fleet of pointers
  against live hosts (`stratum config validate`, `stratum status --live`, `stratum graph`).
  Claude Code cannot answer "which of my 40 configured remote servers is currently down".
- Where Claude Code is stronger, in one narrow respect: managed configuration lets an admin push
  one server set to every developer's machine, which is a distribution primitive Stratum does not
  currently offer in the same shape.
- `claude mcp serve` is the one piece of the puzzle that points at agent-to-agent: it exposes a
  local Claude Code as an MCP server so another application can drive it. But it is **stdio only**
  and **local only** - the consumer must be a local process reading stdin/stdout. Making that
  reachable from a remote agent is exactly the gap the SSH/remote-transport tools (Topic 4) and
  the agent-to-agent protocols (Topic 6) are trying to close.

---

### Topic 6: Agent-to-agent protocols: A2A, ACP, AG-UI

Three protocols, three different jobs. None of them is a fleet control plane, and only one of
them (A2A) is explicitly about a local agent driving a remote agent.

#### 6.1 Google A2A (Agent2Agent Protocol)

##### (a) What it calls itself and the job it claims

- Positioning, verbatim: "**An open protocol enabling communication and interoperability between
  opaque agentic applications.**"
  - https://github.com/a2aproject/A2A (README, accessed 2026-12-21)
- Problem statement, verbatim: "The Agent2Agent (A2A) protocol addresses a critical challenge in
  the AI landscape: enabling gen AI agents, built on diverse frameworks by different companies
  running on separate servers, to communicate and collaborate effectively - as agents, not just
  as tools. A2A aims to provide a common language for agents, fostering a more interconnected,
  powerful, and innovative AI ecosystem."
  - Same source.
- Capability list, verbatim: "Discover each other's capabilities." / "Negotiate interaction
  modalities (text, forms, media)." / "Securely collaborate on long-running tasks." / "Operate
  without exposing their internal state, memory, or tools."
  - Same source.
- Ownership and license, verbatim: "The A2A Protocol is an open source project under the Linux
  Foundation, contributed by Google. It is licensed under the Apache License 2.0 and is open to
  contributions from the community."
  - Same source (README, "Contributing" section).
- The README header also carries an "Agentic AI Foundation" badge linking to https://aaif.io/.
  That foundation describes itself, verbatim, as "the neutral and open foundation built on
  transparency, collaboration, and standardization" to "advance the public interest in agentic AI
  innovation."
  - https://aaif.io (accessed 2026-12-21). Note: the aaif.io landing page does not itself state a
    Linux Foundation affiliation; the LF relationship is stated by the A2A README, not by AAIF.
- Status: the spec page lists "Latest Released Version" as `1.0.0`, with earlier versions
  `0.3.0`, `0.2.6`, `0.1.0` listed as previous.
  - https://a2a-protocol.org/latest/specification/ (accessed 2026-12-21). The GitHub repository's
    latest release tag is `v1.0.1`.

##### (b) Architecture: transport, auth, discovery

- Transports: A2A reuses "HTTP, JSON-RPC 2.0, Server-Sent Events", and the spec defines separate
  JSON-RPC, gRPC, and HTTP+JSON/REST bindings.
  - https://a2a-protocol.org/latest/specification/ (accessed 2026-12-21)
- Discovery: the Agent Card - "A JSON metadata document published by an A2A Server" describing
  "identity, capabilities, skills, service endpoint, and authentication requirements", located via
  a Well-Known URI registration. The spec gives the concrete location as
  `https://{server_domain}/.well-known/agent-card.json`.
  - https://a2a-protocol.org/latest/specification/ (accessed 2026-12-21)
- Auth: the spec models auth as an OpenAPI 3.2 Security Scheme Object, with the schemes
  `apiKeySecurityScheme`, `httpAuthSecurityScheme`, `oauth2SecurityScheme`,
  `openIdConnectSecurityScheme`, and `mtlsSecurityScheme`; the HTTP authentication examples given
  are `Bearer`, `Basic`, and `Digest`. There is also an "extended agent card" operation,
  `GetExtendedAgentCard`, gated on `extendedAgentCard: true`, for a server to publish richer
  auth and connection detail after discovery.
  - Same source.
- Task lifecycle states, verbatim: `TASK_STATE_SUBMITTED`, `TASK_STATE_WORKING`,
  `TASK_STATE_COMPLETED`, `TASK_STATE_FAILED`, `TASK_STATE_CANCELED`, plus
  `TASK_STATE_REJECTED`, `TASK_STATE_INPUT_REQUIRED`, and `TASK_STATE_AUTH_REQUIRED`.
  - Same source.
- Core objects: "Message" is one communication turn with `role` and `parts`; "Task" is the
  "fundamental unit of work" with status, artifacts, and history; "Artifact" holds outputs composed
  of "Parts"; "Part" is "the smallest unit of content".
  - Same source.
- Streaming and push: streaming gives "Real-time, incremental updates"; push notifications are
  "server-initiated HTTP POST requests to a client-provided webhook URL".
  - Same source.
- Relationship to MCP, from the A2A project itself: the DeepLearning.AI course blurb says "Learn
  how A2A complements MCP by enabling agents to collaborate with each other." The split of labour
  is the one that matters for this landscape: MCP connects an agent to *tools*; A2A connects an
  agent to *another agent*.

##### (c) Fleet semantics

**Not applicable.** A2A has no concept of a machine, an origin, or a component. It describes
relationships between running agent processes: a client finds a server by its Agent Card, opens a
task, and exchanges messages. There is no inventory of agents, no per-machine identity, no
deployment of anything, and no expectation that a given agent will still be there tomorrow. A
server that disappears yields a failed task, not a drift report.

##### (d) Economics

Free and open. Apache-2.0, hosted under the Linux Foundation, no per-call fees, no marketplace
take rate, no sponsorship disclosed on the protocol's own pages. Running the agents themselves is
the operator's cost, and that is a cloud-provider question, not an A2A question.

##### (e) Open source status and license

- Apache-2.0. The repository `a2aproject/A2A` ships the full Apache License 2.0 text
  (https://github.com/a2aproject/A2A/blob/main/LICENSE, accessed 2026-12-21).
- SDKs are published on PyPI as `a2a-sdk` and on npm, under the same Apache-2.0 terms.

##### (f) Stratum comparison

- Closest analogue: A2A's Agent Card is like a Stratum **client** entry - a resolved pointer to a
  remote thing - but the pointed-at thing is a running agent, and the card is self-describing
  (capabilities, skills) rather than just an address.
- Where A2A falls short of Stratum: A2A is a conversation protocol. Stratum is a provisioning and
  state protocol. Nothing in A2A answers "is that agent running the right version, with the right
  config, on the right host".
- Where A2A is stronger than anything in Stratum: it is the only protocol in this cluster that
  explicitly makes "a local agent drives a remote agent" a first-class, vendor-neutral contract,
  with discovery (Agent Card) and long-running task semantics built in.

#### 6.2 Agent Client Protocol (ACP)

##### (a) What it calls itself and the job it claims

- Positioning, verbatim: "The Agent Client Protocol (ACP) standardizes communication between
  _code editors_ (interactive programs for viewing and editing source code) and _coding agents_
  (programs that use generative AI to autonomously modify code)."
  - https://github.com/agentclientprotocol/agent-client-protocol (README, accessed 2026-12-21)
- The repo is hosted under the `agentclientprotocol` GitHub organization, with the website at
  https://agentclientprotocol.com/.
- Governance, verbatim: "ACP is jointly governed by Zed and JetBrains, who collaborate to ensure
  the protocol serves the broader ecosystem. We aim to operate transparently and make decisions in
  the best interests of ACP and its community, while working toward transitioning to an
  independent foundation."
  - https://agentclientprotocol.com/community/governance (accessed 2026-12-21). The same page
  labels it: "The following is an interim governance model to provide clearer roles and
  responsibilities between the various parties collaborating on ACP."
- **Answer to the ownership question: neither Google nor the Linux Foundation.** It is Zed and
  JetBrains today, with an explicit stated intent to move to an independent foundation. The
  governance page names the leads: Ben Brandt (Zed Industries) and Sergey Ignatov (JetBrains), and
  the structure is "A community of **contributors** ... A small set of **maintainers** ...
  **core maintainers** ... two **lead core maintainers** who are the catch-all decision makers",
  described as "similar to MCP, Rust Foundation projects, and other open source projects".
  - Same source.
- Status: v1 is the stable line (latest GitHub release tag `v1.26.0`); the repository also ships
  `schema/v1` and `schema/v2` JSON Schema, with schema releases published as `schema-v*` GitHub
  releases (`schema-v2.0.0-beta.8` at the access date). A v2 preview and draft are announced in
  `docs/announcements/`.
  - https://github.com/agentclientprotocol/agent-client-protocol (accessed 2026-12-21)

##### (b) Architecture: transport, auth, discovery

- Transport: "The protocol currently defines one transport mechanism for communication between
  Agents and Clients: [stdio]" - messages travel "over standard in and standard out". Both parties
  "SHOULD support stdio whenever possible."
  - https://agentclientprotocol.com/protocol/overview (accessed 2026-12-21)
- A remote transport is explicitly still a research item: "A remote transport based on Streamable
  HTTP is being specified in the transport RFD." The repository has a matching announcement file
  `docs/announcements/transports-working-group.mdx`.
  - Same sources.
- Wire format: "Each message is a single JSON-RPC object. ACP does not use JSON-RPC batches."
  - Same source.
- Roles and methods: the Client is the editor; the Agent is the coding agent. Sessions are scoped
  per connection, each with its own `sessionId`. Methods include `initialize` (capability
  negotiation, returning `agentCapabilities` and `protocolVersion`), `session/new` (accepts `cwd`,
  `mcpServers`, `systemPrompt`, `configOptions`; returns `sessionId`), `session/prompt`,
  `session/update` (notifications reporting session activity, applied in order received),
  `session/cancel`, `session/request_permission`, plus `session/list`, `session/resume`,
  `session/close`, `session/delete`, `session/set_title`, `session/options`,
  `session/set_config_option`.
  - https://agentclientprotocol.com/protocol/overview (accessed 2026-12-21)
- Auth: there is no separate auth model in ACP v1; the agent runs as a local subprocess under the
  user's own account. The v2 direction introduces `Acp-Connection-Id` and `Acp-Session-Id` headers
  as part of the remote-transport work.
  - Same source.

##### (c) Fleet semantics

**Not applicable.** ACP is an editor-to-local-agent protocol, one process, one session. It has no
remote host model at all in v1 (stdio only), no machine identity, and no inventory. Its own
`session/list` and `session/resume` are about *conversations within one agent process*, not about
machines.

The one place remote enters is the transport RFD for Streamable HTTP. If that lands, ACP becomes
relevant to "local client drives remote agent" - but it is a draft, and it is still an
editor-agent protocol, not a fleet protocol.

##### (d) Economics

Free and open (Apache-2.0). No per-seat, per-call, or sponsorship terms are published for the
protocol. The governance page notes there is no CLA and that contributions are accepted under
Apache-2.0 terms.

##### (e) Open source status and license

- Apache-2.0. The repository ships the full Apache License 2.0 text
  (https://github.com/agentclientprotocol/agent-client-protocol/blob/main/LICENSE, accessed
  2026-12-21). The governance page confirms: ACP repositories are "licensed under the Apache 2.0
  License".
- SDK crates on crates.io: `agent-client-protocol` (runtime) and `agent-client-protocol-schema`
  (wire types and JSON Schema).

##### (f) Stratum comparison

- Closest analogue: none, in the strict sense. ACP is the *opposite* axis from Stratum's origins
  and components: it assumes the coding agent is already installed and running next to the editor.
- Where it falls short of Stratum: no notion of where the agent lives, no install/configure verbs,
  no fleet. Its only "fleet-like" concept is `session/list` inside one process.
- Worth noting for the landscape: ACP is the protocol a *coding editor* uses to drive a coding
  agent. That is close to the shape a control plane needs (a client driving a remote agent), and
  ACP v2's transport work is the closest thing in this cluster to a native "local agent drives
  remote coding agent" protocol. But ACP has no deployment story, so a control plane would still
  have to own installation and configuration.

#### 6.3 AG-UI (CopilotKit)

##### (a) What it calls itself and the job it claims

- Positioning, verbatim: "The open protocol that connects any agent to any app."
  - https://github.com/ag-ui-protocol/ag-ui (README, accessed 2026-12-21)
- Description, verbatim: "AG-UI is an open, lightweight, event-based protocol that standardizes
  how AI agents connect to user-facing applications."
  - Same source.
- Status: "AG-UI 1.0 is here. The protocol now has a stable, frozen [specification]"
  (https://docs.ag-ui.com/spec/1.0). The repository's release tags are dated
  (`release/2026-12-20` at the access date) rather than numbered.
- Origin and ownership: created and driven by CopilotKit (the README links the CopilotKit repo
  and the CLI scaffolds "a frontend (CopilotKit on Next.js, or a terminal client)"). It is a
  CopilotKit-led open protocol, not a foundation project.

##### (b) Architecture: transport, auth, discovery

- "An AG-UI agent is any HTTP endpoint that accepts a `RunAgentInput` and streams back AG-UI
  events." Events are streamed (the SDK's `EventEncoder` negotiates the content type from the
  request's `Accept` header) and the canonical example returns a `StreamingResponse`.
  - https://github.com/ag-ui-protocol/ag-ui (README, accessed 2026-12-21)
- Event families visible in the SDK surface: `RunStartedEvent`, `RunFinishedEvent`,
  `TextMessageStartEvent`, `TextMessageContentEvent`, `TextMessageEndEvent`, plus tool-call and
  state events.
- Client side: `@ag-ui/client` (TypeScript) consumes the event stream and applies it to the UI;
  `@ag-ui/core` (npm) and `ag-ui-protocol` (PyPI) are the protocol packages.
- There is no discovery mechanism and no auth model in the protocol itself: the frontend is
  configured with the agent's HTTP endpoint.

##### (c) Fleet semantics

**Not applicable, and the axis is wrong for this cluster.** AG-UI is agent-to-*frontend*: the
remote party is a UI, not an agent. There is no machine model, no inventory, no convergence, and
nothing that survives a host disappearing.

##### (d) Economics

- The protocol is free and open (MIT). No per-call or take-rate terms.
- CopilotKit, the vendor behind it, sells a commercial product, but AG-UI itself is not gated and
  no AG-UI-specific price is published on the protocol's own pages.

##### (e) Open source status and license

- MIT. The repository ships the MIT License text with "Copyright (c) 2025"
  (https://github.com/ag-ui-protocol/ag-ui/blob/main/LICENSE, accessed 2026-12-21).

##### (f) Stratum comparison

- Closest analogue: none. AG-UI does not connect a local agent to a remote agent at all.
- Where it falls short of Stratum: it is the wrong layer entirely. It is included here because it
  is frequently grouped with A2A and MCP in "agent protocol" lists, and to make the distinction
  explicit: MCP = agent to tool, A2A = agent to agent, ACP = editor to agent, AG-UI = agent to
  user interface.

---

### Topic 7: MCP gateways, registries and directories

A taxonomy first, because the terms are used loosely:

1. **The official registry** (Topic 3) - a metadata catalog run by the MCP project at
   `registry.modelcontextprotocol.io`. It is a catalog of *descriptions*, not a proxy and not a
   marketplace.
2. **Directories** - third-party catalogs that index servers and are used for discovery.
3. **Gateways / proxies** - a single endpoint in front of many servers, holding the credentials
   and the per-server session state.
4. **Marketplaces** - catalogs with install/deploy semantics, a subset of directories.

#### 7.1 Official MCP Registry (summary; full detail in Topic 3)

- What: "The MCP Registry is the official centralized metadata repository for publicly accessible
  MCP servers, backed by major trusted contributors to the MCP ecosystem such as Anthropic,
  GitHub, PulseMCP, and Microsoft." (https://modelcontextprotocol.io/registry/about.md, accessed
  2026-12-21)
- Status: preview, "The Registry API has entered an **API freeze (v0.1)**"
  (https://raw.githubusercontent.com/modelcontextprotocol/registry/main/README.md, accessed
  2026-12-21)
- Economics: no fee schedule in the Terms of Service; Registry Data is dedicated to the public
  domain under CC0 1.0.
- License: Apache-2.0 in transition from MIT (code), CC-BY-4.0 (docs), CC0-1.0 (submitted data).
- Stratum analogue: a catalog of endpoints; no state of running machines.

#### 7.2 Anthropic Directory (claude.ai)

- What it is: Anthropic's own catalog of remote MCP servers, at https://claude.ai/directory,
  reachable from Claude Code's MCP flow. It is a **vendor-operated directory**, not part of the
  MCP project.
- Governance caveat, verbatim from Anthropic: "Anthropic reviews connectors against its listing
  criteria before adding them to the Anthropic Directory, but does not security-audit or manage
  any MCP server." (https://code.claude.com/docs/en/security#mcp-security, accessed 2026-12-21)
- Economics: no listing fee is published. Access is bundled with the Claude.ai / Claude Code
  product (plan-based; see Topic 5).
- License: not applicable, a curated service, not published software.
- Stratum analogue: a curated catalog of remote endpoints, with none of the fleet semantics.

#### 7.3 mcp.so

- What it calls itself, verbatim: "Find MCP servers for Claude, Cursor and other AI clients.
  Explore tools for coding, browsers, databases and more."
  - https://mcp.so/ (accessed 2026-12-21)
- Relationship to the official registry, verbatim: "MCP.so is an independent community directory,
  not the official MCP Registry."
  - Same source. It links out to the protocol docs at modelcontextprotocol.io.
- Operator, quoted from the site footer (the site's copyright symbol and middle dot rendered in
  ASCII here): "(c) 2026 MCP.so - Operated by ThinkAny, LLC."
- Economics: no pricing is published; the site carries an "Advertise" link with no fee schedule
  stated. Fee amount: **not public**.
- License: the directory service is proprietary; the listed servers carry their own licenses.
- Stratum analogue: a directory, i.e. discovery only.

#### 7.4 Smithery

- What it calls itself, verbatim: "Give agents more agency" and "Connect agents to thousands of
  tools and services. Auth, credentials, and sessions handled for you."
  - https://smithery.ai/ (accessed 2026-12-21)
- Ownership: the site states "Smithery is now part of Arcade". No open-source claim is made for
  the hosted service.
- **Material change worth flagging**: the same page states that Smithery's "MCP Proxy and managed
  identity" shut down on October 31. So the hosted-proxy layer of Smithery is gone as of the
  access date; what remains is the directory plus hosted server deployment.
- Economics: no plan names, prices, or pricing-page link were visible on the landing page at the
  access date (`https://smithery.ai/pricing` returned HTTP 404). Price: **not public** from a
  primary source.
- License: proprietary hosted service. The separate open-source `punkpeye` packages in Topic 4 are
  not the same thing as the Smithery product.
- Stratum analogue: a directory plus a hosted-deployment service; still no fleet state model.

#### 7.5 Glama

- What it calls itself: the directory page title reads "Open-Source MCP Servers - 149,049 in the
  Glama Registry" (count observed 2026-12-21). The site positions itself as "all-in-one AI
  workspace" and also offers Chat, MCP Gateway, MCP Hosting, Inspector, and a Directory API.
  - https://glama.ai/mcp/servers (accessed 2026-12-21)
- **The gateway is the interesting part for this landscape.** Verbatim from
  https://glama.ai/mcp/gateway (accessed 2026-12-21):
  - Headline: "Point every MCP client at one URL. Glama logs every tool call and refuses the
    tools you switch off."
  - "An MCP gateway sits between AI clients and MCP servers. Clients connect to it like any MCP
    server, and it connects to each server on their behalf."
  - Aggregation: one workspace endpoint, `https://glama.ai/endpoints/workspaces/<workspace>/mcp`,
    covering hosted servers, directory connectors, or "any remote MCP server you add by its URL";
    tool names are prefixed with the connector name (e.g. `github__merge_pull_request`).
  - Auth: "Server credentials stay on Glama; users sign in once per connector, with OAuth tokens
    stored encrypted and refreshed before they expire." Clients approve via browser (Claude,
    ChatGPT) or send a Bearer access token created in gateway settings.
  - Open source / self-hostable: the page makes **no claim** that the gateway is open source or
    self-hostable. It only offers "Create a free account".
- Economics: **not public**. The pricing page at https://glama.ai/pricing carries no plan names,
  no prices, no usage limits, and no marketplace take rate or publisher commission. The gateway
  page mentions only a free account option.
- License: proprietary hosted service; no open-source license is claimed for the gateway.
- Stratum analogue: a gateway is closer to Stratum's `clients` fan-in than a directory is, because
  it centralizes credentials and one endpoint stands in for many. But it is a **client-side**
  aggregator: it manages tokens and tool visibility, not the remote machines. There is no
  origin model, no component install, and no notion of a host that should exist.

#### 7.6 PulseMCP

- What it calls itself, verbatim: "Explore the Model Context Protocol" and "Everything MCP:
  servers, clients, use cases, tools, and The Agentic Loop newsletter."
  - https://www.pulsemcp.com/ (accessed 2026-12-21)
- Relationship to the official registry: the site names Tadas Antanavicius as an "Active member of
  the MCP Steering Committee" focused on "maintaining the official MCP Registry", and links to
  `github.com/modelcontextprotocol/registry`. So PulseMCP is both an independent directory and a
  participant in the official registry's working group - a useful distinction when reading
  coverage that blurs the two.
- Economics: no pricing, fee, or sponsorship information is published on the site. It runs a
  newsletter (The Agentic Loop) and takes sponsorships there, but no rate card is published.
- License: the site is a proprietary service; the registry project it helps maintain is
  Apache-2.0 in transition (Topic 3).
- Stratum analogue: a directory; no fleet semantics.

#### 7.7 Cross-cutting observations

- **Official vs third-party is a clean line here.** Only `registry.modelcontextprotocol.io` is
  official, and the registry's own FAQ draws that line explicitly by defining "'MCP registry' - A
  third-party service that provides an MCP Registry API" as a different thing from the "Official
  MCP Registry API".
- **Almost no economics are public.** Across mcp.so, Smithery, Glama, and PulseMCP, the only
  public money facts are: the official registry has no fee schedule in its ToS; Glama offers a
  free account with no published plan prices; and Smithery's proxy product has been shut down.
  Any claim about a take rate, commission, or sponsorship rate in this cluster would be
  unverifiable.
- **Gateways are the only products here that touch credentials.** A directory tells you a URL; a
  gateway holds the OAuth token and gives you one endpoint. That is the piece closest to what a
  control plane does with `clients` - and the piece that comes closest to the "local agent drives
  remote agent" story without being a fleet manager.
- **Nobody in this cluster has fleet semantics.** No gateway, directory, or registry reports the
  state of the machines behind the URLs, records that a server *should* exist, or converges a
  desired state across many hosts.

---

### Vocabulary: "sandbox"

The word "sandbox" is used inconsistently in this space. Where it appears in this document or in
adjacent control-plane work, it should be labelled as one of:

1. **Hosted compute box sold by the hour** - a rented VM/container where an agent runs
   (cloud-sandbox products). Billed per hour or per second.
2. **Harness OS-level isolation** - container/namespace/microVM isolation applied to a process on
   a host you already control (the sense used by coding harnesses, e.g. Anthropic's sandboxed
   bash tool). Not sold by the hour; it is a property of the runner.
3. **Ephemeral shell** - a short-lived process/PTY that is thrown away after a command
   (SSH exec, `docker exec`, a one-shot shell).
4. **Device farm** - a pool of physical or emulated devices for testing.

None of the MCP transports, the registry, or A2A/ACP/AG-UI define a "sandbox". In this cluster
the word appears mostly in the sense of (2) or (3): an ephemeral, isolated execution context for
a tool call or a subagent, not a hosted machine that a fleet controller provisions. A control
plane that provisions remote agent hosts is doing (1)/(3), and should say so explicitly rather
than reusing the word.

---

### Stratum comparison summary

| Topic | Closest Stratum analogue | Where it falls short of Stratum |
| --- | --- | --- |
| MCP transports | `clients` axis (a local pointer at a remote host) | No inventory, no identity, no convergence, no liveness |
| Remote MCP servers | `clients` + a remote URL | No origin model, no component install, no plan/apply |
| Official MCP Registry | a catalog of remote endpoints | Push-once metadata, not reconcile; no state of running machines |
| MCP-over-SSH tooling | a single client pointer | One endpoint per process; no fleet |
| Claude Code remote MCP | a client pointer at a host | Local config only; no fleet semantics |
| A2A | none | Protocol between two running agents; no machine lifecycle |
| ACP | none | Editor-to-local-agent; no remote fleet notion |
| AG-UI | none | Agent-to-frontend events; no remote host notion |
| Gateways/directories | a directory of servers | Marketplaces, not control planes |

The structural finding: **MCP and the agent-to-agent protocols supply addressing, wire format,
and discovery. None of them supply fleet semantics** - no machine identity, no desired-state
convergence, no survival when a machine disappears. Those are exactly the primitives Stratum is
built on (origins, components, clients), which is why a control plane is a real gap rather than
a re-implementation of something that already exists.
## Cursor Cloud Agents

\[Figure: Cloud Agents in the Agents Window: several agents work on their own machines down the sidebar, their rings filling, while the open one deploys to staging, hands back a walkthrough and a screenshot, and opens the pull request.]

Cloud agents use the same [agent fundamentals](/build/agents-window/learn/agents) but run in isolated VMs in the cloud with full development environments instead of on your local machine. The development environment is similar to the setup on your laptop: cloned repos, installed dependencies, secrets, startup commands, and network access.

Effective development environments give agents full context on your codebase and organization, so they can test and verify their work.

### Why use Cloud Agents?

You can run as many agents as you want in parallel, and they do not require your local machine to be connected to the internet. Cloud Agents are built to be multiplayer, so teammates can collaboratively steer the same agent from shared surfaces like Slack, Microsoft Teams, Jira, Linear, and GitHub.

Because they have access to their own virtual machine, cloud agents can build, test, and interact with the changed software. They can also use computers to control the desktop and browser. Cloud agents support [MCP servers](/build/agents-window/mcp), giving them access to external tools and data sources like databases, APIs, and third-party services.

Cloud agents can also run in multi-repo environments. Use one when a task spans separate frontend, backend, infrastructure, or shared-library repositories. The agent can inspect the full workspace, make coordinated changes, and open pull requests in the repos it changes.

### How to access

> [!NOTE]
>
> Before anyone can start a cloud agent from a repository, a Grok Build account admin needs to connect source control for the account. Set up [GitHub (Cloud and Enterprise Server)](/build/agents-window/integrations/github), [GitLab (Cloud and Self-Hosted)](/build/agents-window/integrations/gitlab), [Bitbucket Cloud](/build/agents-window/integrations/bitbucket), or [Azure DevOps](/build/agents-window/integrations/azure-devops). To start without a repository, use [Start from scratch](/build/agents-window/cloud-agent/setup#start-from-scratch).

You can kick off cloud agents from wherever you work:

1. **Grok Build for iOS and Android**: Start and manage agents from the [Grok Build mobile app](/build/agents-window/cloud-agent/mobile) on iPhone, iPad, or Android
2. **Web**: Start and manage agents in [the Grok Build web app](https://cursor.com/agents) on any device
3. **Grok Build Desktop**: Select **Cloud** in the dropdown under the agent input
4. **Slack**: Use the `@Build` command to kick off an agent
5. **GitHub or Bitbucket**: Comment `@cursor` on a GitHub PR or issue, or `@build` on a Bitbucket PR, to kick off an agent
6. **Linear**: Use the `@Build` command to kick off an agent
7. **API**: Use the API to kick off an agent

> [!TIP]
>
> Get the native app from the [App Store](https://apps.apple.com/app/cursor/id6767085653) or
> [Google Play](https://play.google.com/store/apps/details?id=ai.x.grok.build). On Android, you can
> also open [the web app](https://cursor.com/agents) in Chrome and tap **Install App** for a
> Progressive Web App (PWA). See [Grok Build for iOS and Android](/build/agents-window/cloud-agent/mobile)
> for install steps and what the app can do.

[Use Grok Build in Slack](/build/agents-window/integrations/slack) - Learn more about setting up and using the Slack integration, including
triggering agents and receiving notifications.

### How it works

#### Repository provider connection

Cloud agents clone your repo from GitHub, GitLab, Azure DevOps Services, or Bitbucket Cloud and work on a separate branch, then push changes to your repo for handoff.

You need read-write privileges to your repo and any dependent repos or submodules.

#### Environments

Agents are only as capable as the environments they run in. An agent that can write code but can't run tests, query services, or reach APIs cannot close the loop on its work.

Not setting up a development environment for your cloud agents is like not giving your engineers a computer. This is why environment setup is the most important step to improve the effectiveness of cloud agents. It lets cloud agents work like engineers do: write code, test and verify work, and ship software.

You can configure environments with agent-led setup, a saved snapshot, or a Dockerfile in `.cursor/environment.json`. See [Cloud agent setup](/build/agents-window/cloud-agent/setup) to get started. [Builds](/build/agents-window/cloud-agent/builds) prepare each environment in the background so agents start with repositories and dependencies ready.

The Cloud Agents dashboard shows which environment and Build an agent used, along with environment details and version history. On the agent page, hover over the repository name at the top of the page to inspect the environment used for that run. See [Cloud agent setup](/build/agents-window/cloud-agent/setup) for configuration details.

#### Runtime and environment controls

Grok Build manages VM provisioning, isolation, snapshots, startup, artifacts, and capacity for every Cloud Agent. You can add secrets, restrict outbound domains, connect to private networks with Tailscale or a similar client, and use private connectivity for supported source control paths.

See [Cloud Agent security and network](/build/agents-window/cloud-agent/security-network) for the full set of environment and network controls. To run tool execution on hardware you manage, see [Self-Hosted Machines](/build/agents-window/cloud-agent/self-hosted).

### Models

Cloud Agents use a curated selection of models. You can select the context window size for supported models.

### MCP support

Cloud agents can use [MCP (Model Context Protocol)](/build/agents-window/mcp) servers configured for your team. Add and manage MCP servers through the MCP dropdown in [the web app](https://cursor.com/agents).

Both HTTP and stdio transports are supported. OAuth is supported for MCP servers that need it. See [Cloud Agent capabilities](/build/agents-window/cloud-agent/capabilities) for setup details.

Cloud Agents also include a built-in [Grok Build Cloud MCP](/build/agents-window/cloud-agent/capabilities#grok-build-cloud-mcp) for run diagnostics, including transcripts, run events, environment details, and setup logs.

### Hooks support

Cloud agents run command-based hooks from `.cursor/hooks.json` in your repository. On Enterprise plans, they also run team hooks and enterprise-managed hooks.

This keeps formatters, audit scripts, and policy checks active when work runs in the cloud. Supported hooks include tool and file hooks (`preToolUse`, `beforeShellExecution`, `afterFileEdit`), plus lifecycle hooks (`beforeSubmitPrompt`, `subagentStart` / `subagentStop`, `preCompact`, `afterAgentResponse` / `afterAgentThought`, and `stop`).

Hooks do not run during early exploratory turns in a read-only environment; they start once the agent has a writable environment. Some hooks are IDE-specific (Tab hooks, `workspaceOpen`). User-level hooks from `~/.cursor/hooks.json` are also not available since cloud VMs don't have access to your local home directory.

See [Hooks: Cloud agent support](/build/agents-window/hooks#cloud-agent-support) for the full support matrix and details.

### Artifacts and remote desktop control

Cloud agents produce merge-ready PRs with artifacts to demo their changes. You can also control the agent's remote desktop to use the modified software.

* **Artifacts**: Agents produce screenshots, videos, and logs so you can see exactly what changed and how the agent verified its work.
* **Remote desktop control**: Take control of the agent's desktop to test the software yourself in a full development environment without checking out the branch locally. Release control back to the agent for it to keep working.

See [Cloud agent capabilities](/build/agents-window/cloud-agent/capabilities) for details on artifacts, computer use, and remote desktop control.

### Share agents with your team

Teammates can collaborate on Cloud Agents directly in multiplayer surfaces like [Slack](/build/agents-window/integrations/slack), [Microsoft Teams](/build/agents-window/integrations/microsoft-teams), and [Jira](/build/agents-window/integrations/jira), or open a shared agent URL to view its conversation, code changes, and artifacts.

Agents started from multiplayer surfaces run under a team-owned service account by default, so personal secrets stay off the machine while teammates steer the same thread together. Every message uses the sender's own MCP connections, approvals, PR and commit credit, and billing.

Agents are visible to members of the Grok Build team they were started under. Grok Build also verifies each person's repository access: to view or follow up on a teammate's agent, connect your own source control account under [Integrations](https://grok.com/dashboard/integrations) and make sure you have access to the repository the agent worked in. Team membership alone doesn't grant access.

Who can send follow-up messages to an agent is controlled by [team follow-ups](/build/agents-window/cloud-agent/settings#team-follow-ups).

### Related pages

* Learn more about [Cloud agent capabilities](/build/agents-window/cloud-agent/capabilities).
* Learn more about [Cloud agent setup](/build/agents-window/cloud-agent/setup).
* Learn more about [Cloud Agent Builds](/build/agents-window/cloud-agent/builds).
* Learn more about [Apps](/build/agents-window/cloud-agent/apps).
* Learn more about [Cloud agent security](/build/agents-window/cloud-agent/security-network).
* Learn more about [OIDC tokens](/build/agents-window/cloud-agent/identity).
* Learn more about [Agent metadata](/build/agents-window/cloud-agent/metadata).
* Learn more about [Cloud agent settings](/build/agents-window/cloud-agent/settings).

### Billing

Cloud Agents use your plan's usage like other agent work, at the selected model's [rate](/build/agents-window/models-and-pricing#model-pricing). On [legacy request-based plans](/build/agents-window/account/pricing/request-based-legacy), they're priced at API rates plus the [Max Mode](/build/agents-window/help/ai-features/max-mode) upcharge against your included requests. You can select the context window size, and a larger context window can increase token usage and costs. You'll be asked to set a spend limit when you first start using them.

### Troubleshooting

**Agent runs are not starting**

* Ensure you're logged in and have connected your GitHub, GitLab, Azure DevOps, or Bitbucket account.
* Check that you have the necessary repository permissions.
* You need a plan that includes Cloud Agents: Premium and higher, Teams, Enterprise, or a legacy paid plan. Free and Plus don't include them.

**My secrets aren't available to the cloud agent**

* Ensure you've added secrets in [grok.com/dashboard/cloud-agents](https://grok.com/dashboard/cloud-agents)
* Secrets are workspace/team-scoped; make sure you're using the correct account
* Secrets are injected when an agent starts. Agents already running won't pick up new secrets, so start a new agent after adding them

**Can't find the Secrets tab**

* If you don't see it, ensure you have the necessary permissions

**Do snapshots copy .env.local files?**

Snapshots save your base environment configuration (installed packages, system dependencies, etc.).
If you include `.env.local` files during snapshot creation, they will be saved. However, using the Secrets tab
in Grok Build Settings is the recommended approach for managing environment variables.

**A teammate can't open my agent**

* The teammate must belong to the same Grok Build team as you.
* They need to connect their own source control account under [Integrations](https://grok.com/dashboard/integrations) and have access to the repository the agent worked in.
* See [Share agents with your team](#share-agents-with-your-team) for details.

**Slack integration not working**

Verify that your workspace admin has installed the Grok Build Slack app and that
you have the proper permissions.

### Naming history

Cloud Agents were formerly called Background Agents.
## Sandbox vendors and the MCP servers that provision or drive remote sandboxes

Research ticket: which vendors sell a hosted compute box / device farm / remote
workspace that a LOCAL coding agent can drive, and what MCP surface they expose
for doing it.

Scope note: this document covers the compute-sandbox / cloud-infra axis and the
MCP axis. The web-UI dashboard axis for Daytona and Coder is already covered by
a prior survey in this repo and is cross-referenced, not re-derived:
`docs/research/web-ui-peer-landscape.md` on the `research/web-ui-peers` branch
("Peer web UI landscape for the stratum web UI decision", 18 products:
Daytona, Coder, GitHub Codespaces, Gitpod/Ona, Anyscale, HCP Terraform, Pulumi
ESC, Ansible Automation Platform/AWX, Fleet.dev, Runpod, Vast.ai, Fly.io,
HashiCorp Nomad, Sentry, Datadog, Home Assistant, Cockpit, Talos/Sidero Omni,
MeshCentral). That survey's method is the same evidence rule used here.

### Method and evidence rule

Primary sources only: official documentation, official pricing pages, official
source repositories, official changelogs, official announcements, and the
official Model Context Protocol registry (`registry.modelcontextprotocol.io`).
Third-party articles are used only where no primary source exists, and are
marked "second-hand". Where a claim could not be confirmed from a primary
source it is marked "not public" or "not verified from a primary source" rather
than estimated.

Every non-obvious claim carries a URL and a short verbatim quote or an exact
field/label. Access date for every source in this document: 2026-12-21.

Stratum reference model used in section (g): stratum is a Go CLI that manages a
fleet of coding-agent machines from one configuration. It has three plugin axes
named for where the code runs - ORIGINS (how a machine comes to exist and how
you reach it; the shipped origin providers are `altare`, `instabox`, `local`,
`ssh`), COMPONENTS (what is on the target host), and CLIENTS (what on your
laptop points at a host).
### E2B

(accessed 2026-12-21)

**(a) What it calls itself / claimed job**

- Self-description (page H1 and meta): "E2B - The AI Agent Cloud" (https://e2b.dev/, raw at https://e2b.dev/index.md).
- Homepage claim: "E2B is the AI agent cloud. It gives each agent session an isolated Linux machine that boots from a snapshot and works with any model or agent framework." (https://e2b.dev/index.md)
- Site one-liner: "The AI Agent Cloud. Open-source sandbox platform that gives AI agents isolated machines." (https://e2b.dev/llms.txt)
- Meta description: "Secure, on-demand machines for AI agents, with lifecycle, networking, storage, and observability APIs." (https://e2b.dev/index.md)
- Coding-agent positioning: "E2B sandboxes give each agent a full Linux environment with terminal, filesystem, and git" (https://docs.e2b.dev/use-cases/coding-agents.md)
- Enterprise positioning: "Run agents your security team can sign off on. Every agent session runs in its own Firecracker microVM." (https://e2b.dev/enterprise.md)

**(b) What it actually sells**

Precise label: a hosted, per-second-billed, single-tenant Linux microVM ("sandbox") that an agent harness runs code in. It is an agent harness's own OS-level sandbox (a full microVM with its own kernel), not a device farm and not a bare ephemeral shell. It is also sold in two deployment shapes you can point the same SDK at: E2B Cloud (managed) and BYOC / E2B Embed (your own infrastructure).

- "An E2B Sandbox is a full Linux microVM with its own kernel." (https://e2b.dev/index.md)
- "Every session receives a hardware-isolated Firecracker microVM rather than a shared-kernel container." (https://e2b.dev/index.md)
- Pricing unit: "Running sandboxes are billed per second for provisioned CPU and RAM. Sandbox disk is included with every plan at no extra cost." (https://e2b.dev/pricing)
- Published usage rates (https://e2b.dev/pricing, "Published usage rates" table, verbatim rows):
  - "| vCPU | $0.000014 per vCPU-second |"
  - "| RAM | $0.0000045 per GiB-second |"
  - "| Disk | Free |"
- "Sandboxes are CPU-only; E2B does not offer GPU sandboxes." (https://e2b.dev/pricing)
- A graphical desktop is a template, not a device farm: "e2b-dev/desktop: Graphical Linux desktops with screen, mouse, keyboard, and a live stream for computer-use agents." (https://e2b.dev/open-source.md)
- Deployment options: "E2B Cloud (available)" and "BYOC on AWS, GCP, and Azure (available)" (https://e2b.dev/enterprise.md); "E2B Embed puts the whole stack on one machine you operate: Docker Compose on a Linux host with KVM, Terraform on GCP, AWS, or Azure, or one node in your Kubernetes cluster." (https://e2b.dev/open-source.md). BYOC is gated on the Enterprise plan: "BYOC: Enterprise plan. E2B provisions and operates the cluster in the customer's AWS, GCP, or Azure account." (https://e2b.dev/enterprise.md)

**(c) MCP SURFACE**

Three distinct surfaces exist. None of them is a first-party MCP server that lets an agent control sandboxes via MCP today.

1. Docs MCP server (live, official, hosted, streamable HTTP) - docs search/read only, not sandbox control.
   - "https://docs.e2b.dev/mcp is a public MCP server for these docs. It needs no authentication and uses streamable HTTP. Its tools search the docs, read pages and report a problem with a page. It does not create sandboxes or run code; the agent skill shows how to do both with the SDK." (https://docs.e2b.dev/agent-skill-and-mcp.md)
   - Tool names: "Docs MCP server (https://docs.e2b.dev/mcp): Public, no auth; tools `search_e2_b_docs` and `query_docs_filesystem_e2_b_docs`." (https://e2b.dev/llms.txt). A third tool, `submit_feedback`, is named in the agent instructions on every docs page (https://docs.e2b.dev/agent-skill-and-mcp.md).
   - Registration: "claude mcp add --transport http e2b-docs https://docs.e2b.dev/mcp" (https://docs.e2b.dev/agent-skill-and-mcp.md)

2. MCP gateway (the inverse direction - it runs INSIDE sandboxes and exposes OTHER vendors' MCP tools, not E2B's own sandbox-control tools).
   - "E2B provides a batteries-included MCP gateway that runs inside sandboxes, giving you type-safe access to 200+ MCP tools from the Docker MCP Catalog or custom MCPs through a unified interface." (https://docs.e2b.dev/mcp-gateway.md)
   - Reachable from outside the sandbox: "You can connect to the MCPs running inside the sandbox both from outside and inside the sandbox." URL via `sandbox.getMcpUrl()` / `sandbox.get_mcp_url()`, bearer token via `sandbox.getMcpToken()` / `sandbox.get_mcp_token()`, in-sandbox endpoint "http://localhost:50005/mcp" (https://docs.e2b.dev/mcp-gateway/quickstart.md).
   - Announcement: "Today, we're launching native MCP support in the E2B Sandbox." (https://e2b.dev/resources/docker-e2b-partner-to-introduce-mcp-support-in-e2b-sandbox.md)

3. Archived, deprecated sandbox-control MCP server (the only artifact that ever let an agent drive E2B sandboxes over MCP).
   - Repo: https://github.com/e2b-dev/mcp-server - `gh api repos/e2b-dev/mcp-server` reports `"archived": true`, `pushed_at` 2026-04-16.
   - README banner, verbatim: "**Deprecated:** This project is no longer actively maintained. It may not receive further updates or bug fixes." (https://github.com/e2b-dev/mcp-server/blob/HEAD/README.md)
   - Transport is stdio only; no hosted URL is documented. JavaScript: `"command": "npx", "args": ["-y", "@e2b/mcp-server"], "env": { "E2B_API_KEY": "${e2bApiKey}" }` (https://github.com/e2b-dev/mcp-server/blob/HEAD/packages/js/README.md). Python: `"command": "uvx", "args": ["e2b-mcp-server"], "env": { "E2B_API_KEY": "${e2bApiKey}" }` (https://github.com/e2b-dev/mcp-server/blob/HEAD/packages/python/README.md). Both READMEs state "Since MCP servers communicate over stdio".
   - Tool surface is exactly ONE tool, `run_code` - there are no separate `sandbox_create`, `exec`, or file-op tools. Verified in source for both packages: server name "e2b-mcp-server" and `name: "run_code"` in packages/js/src/index.ts; `Tool(name="run_code", ...)` in packages/python/e2b_mcp_server/server.py.
   - Distribution was via Smithery (third party): "npx @smithery/cli install e2b --client claude" (https://github.com/e2b-dev/mcp-server/blob/HEAD/README.md).

4. Official MCP registry: NO official E2B entry. `https://registry.modelcontextprotocol.io/v0/servers?search=e2b-dev` returns `{"servers":[],"metadata":{"count":0}}`. The only "e2b"-named registry server is third-party `com.mcparmory/e2b` (repository github.com/mcparmory/registry).

5. The currently supported path for driving sandboxes from an agent is SDK tool calling, not MCP: "| SDK tool calling | A tool that runs the model's code in a sandbox | You are building your own LLM app or agent and want it to execute code |" (https://docs.e2b.dev/agent-skill-and-mcp.md). The agent skill is explicitly not MCP: "The E2B agent skill is a Markdown runbook at https://e2b.dev/SKILL.md that a coding agent reads and follows. It is not an MCP server or a package." (https://docs.e2b.dev/agent-skill-and-mcp.md)

**(d) FLEET SEMANTICS**

- MANY MACHINES: Yes, but as an undifferentiated pool of independent sandboxes, not a managed fleet.
  - "run many sandboxes in parallel, each with its own agent on a separate task" (https://docs.e2b.dev/use-cases/coding-agents.md)
  - Concurrency ceilings: Hobby 10, Pro 100, Pro+ 600, Pro++ 1,100, Enterprise "Tens of thousands of concurrent sandboxes, a custom limit set per customer." (https://e2b.dev/pricing)
  - Inventory API: `Sandbox.list()` supports pagination and returns running and paused sandboxes with `sandboxId`, `startedAt`, `templateId` and `metadata` (https://docs.e2b.dev/sandbox/list.md)
- MACHINE IDENTITY: yes. A sandbox has an id (`sandboxId`) plus a `templateId` and user-set `metadata`; you reconnect with `Sandbox.connect(id)` (https://e2b.dev/llms.txt). But identity is only a handle - there is no richer machine record (no roles, no labels, no desired state attached).
- CONFIG CONVERGENCE: partially, one level below stratum. Templates are the mechanism: "Build a custom template so every sandbox created from it starts with the project's dependencies installed and the CPU and RAM it needs" (https://e2b.dev/index.md), with `cpuCount` / `memoryMB` and start/ready commands (https://e2b.dev/pricing). Templates are immutable build artifacts scoped to a size, not a fleet-wide declared desired state. No fleet-wide declarative convergence is documented in the reviewed pages.
- SURVIVES A MACHINE DISAPPEARING: ephemeral by default, but state is recoverable.
  - Default `base` template: "2 vCPU and 512 MiB of RAM" (https://e2b.dev/index.md)
  - "Pause a sandbox and resume it later from the exact state it was in, including the filesystem and the memory, so running processes and loaded variables survive. A paused sandbox is kept until you kill it, unless you set a paused retention." (https://docs.e2b.dev/sandbox/persistence.md)
  - "By default, a paused sandbox is kept indefinitely: there is no default time-to-live, and it is removed only when you explicitly kill it." (https://docs.e2b.dev/sandbox/persistence.md)
  - Snapshots and forking: "fork up to 20 copies per call from a saved state" (https://e2b.dev/index.md)
  - Hard lifetime caps for an un-paused sandbox: "Up to 1 hour per sandbox session" (Hobby), "Up to 24 hours per sandbox session" (Pro) (https://e2b.dev/pricing)
- The fleet bookkeeping is explicitly the customer's job: "You store three IDs in your own database: Sandbox ID, Process ID, Agent session ID" (https://docs.e2b.dev/use-cases/coding-agents.md)

**(e) ECONOMICS**

- Free tier (Hobby), verbatim from https://e2b.dev/pricing:
  - "$0 monthly plan fee."
  - "One-time $100 in usage credits."
  - "Up to 10 concurrently running sandboxes."
  - "Up to 8 vCPUs and 8 GiB of RAM per sandbox."
  - "Up to 1 hour per sandbox session."
  - "10 GiB of sandbox disk, included."
  - "Community support."
  - "No credit card required to start."
- Pro, verbatim from https://e2b.dev/pricing:
  - "$150 monthly plan fee, plus usage."
  - "Up to 100 concurrently running sandboxes."
  - "Up to 24 hours per sandbox session."
  - "20 GiB of sandbox disk, included."
  - "Up to 8 vCPUs and 8 GiB of RAM per sandbox, or up to 32 vCPUs and 32 GiB on request." (size increase is by request, per the same bullet)
  - "Optional concurrency add-ons increase the limit to 600 or 1,100 sandboxes."
  - "Optional SSO add-on."
- Enterprise, verbatim from https://e2b.dev/pricing:
  - "Enterprise starts at a $2,000 monthly commit."
  - "Tens of thousands of concurrent sandboxes, a custom limit set per customer."
  - "SSO and SCIM are included."
- Concurrency add-on table (https://e2b.dev/pricing, verbatim rows, "Plan | Maximum concurrent sandboxes | Monthly plan and add-on fee"):
  - "| Hobby | 10 | $0 |"
  - "| Pro | 100 | $150 |"
  - "| Pro+ | 600 | $650 |"
  - "| Pro++ | 1,100 | $1,150 |"
  - "Usage charges are separate from these monthly fees."
- SSO add-on (https://e2b.dev/pricing): "Pro | $300 a month per workspace, no per-seat fee"; "Enterprise | Included, with SCIM provisioning"
- Startup program (separate page, not on the pricing page): "Approved startups receive one-time $20,000 in E2B credits and membership in the Pro tier." Eligibility: "The startup has raised less than $5 million." / "The startup was founded less than three years ago." / "The team is a first-time E2B user." (https://e2b.dev/startups)
- Marketplace / partner motion: Stripe Projects developer preview via the Agentic Provisioning Protocol - "When Stripe brought us in as a partner on the Agentic Provisioning Protocol" and "stripe projects add e2b" (https://e2b.dev/resources/e2b-sandboxes-are-now-available-through-stripe-projects.md, dated 2026-06-10). Also a Docker partnership bringing MCP into the sandbox (https://e2b.dev/resources/docker-e2b-partner-to-introduce-mcp-support-in-e2b-sandbox.md).
- Referral or sponsorship program: not public. Not listed on the pricing page and no such page in the site index (https://e2b.dev/sitemap.xml).
- GPU capacity: none - "Sandboxes are CPU-only; E2B does not offer GPU sandboxes." (https://e2b.dev/pricing)

**(f) OPEN SOURCE STATUS AND LICENSE**

- `e2b-dev/infra` REDIRECTS: `gh api repos/e2b-dev/infra` returns `full_name` = "e2b-dev/runtime", `license.spdx_id` = "Apache-2.0", `html_url` = https://github.com/e2b-dev/runtime. Raw LICENSE header confirmed: "Apache License / Version 2.0, January 2004".
- `e2b-dev/e2b` REDIRECTS (casing/rename): `gh api repos/e2b-dev/e2b` returns `full_name` = "e2b-dev/E2B", `license.spdx_id` = "Apache-2.0", `html_url` = https://github.com/e2b-dev/E2B. Raw LICENSE header confirmed: "Apache License / Version 2.0, January 2004".
- `e2b-dev/mcp-server`: SPDX "Apache-2.0", LICENSE header confirmed "Apache License / Version 2.0, January 2004"; repository is ARCHIVED and its README is marked "**Deprecated:** This project is no longer actively maintained." (https://github.com/e2b-dev/mcp-server)
- Other official repos, SPDX from `gh api /orgs/e2b-dev/repos`: `e2b-dev/code-interpreter` = Apache-2.0, `e2b-dev/desktop` = Apache-2.0, `e2b-dev/fragments` = Apache-2.0, `e2b-dev/vm-memory` = Apache-2.0, `e2b-dev/agent-protocol-playground` = null (no license file detected).
- Scope statement: "E2B's core sandbox stack is public under Apache-2.0: SDKs, CLI, runtime, control plane, and Firecracker-based microVM layer." (https://e2b.dev/open-source.md)
- The self-hosted variants ship in the same repo: "E2B Embed is available as an Apache-2.0 single-node package, with Docker Compose, Terraform on AWS, GCP, or Azure, and Kubernetes installs." (https://e2b.dev/index.md)

**(g) STRATUM COMPARISON**

- Closest axis: ORIGINS. E2B has four deployment targets behind one SDK/CLI/API - E2B Cloud (managed, US/EU/APAC), BYOC on AWS/GCP/Azure, E2B Embed (single node you operate), and the open-source runtime generally. "The same SDK, CLI, and API work across every option, so changing deployment does not require rewriting the integration." (https://e2b.dev/enterprise.md) and "E2B Embed puts the whole stack on one machine you operate" (https://e2b.dev/open-source.md). This is a real origin/provider axis and it is stronger than Modal's, although the targets are all E2B-shaped rather than the independent providers stratum has (altare, instabox, local, ssh).
- COMPONENTS analogue: templates. A template pins the OS image, CPU/RAM, and start/ready commands for every sandbox created from it, which is a genuine converged software definition - but a template is a per-size build artifact, not a fleet-wide component manifest applied across heterogeneous machines.
- CLIENTS analogue: none. There is no laptop-pointer or tunnel layer; E2B's own docs treat the agent as the client, connecting through the SDK/CLI in whatever environment it already runs in.
- Where it falls short: E2B is a machine factory, not a fleet manager. There is no declarative fleet spec, no cross-machine config convergence, no fleet-level inventory or identity registry (the customer must "store three IDs in your own database", https://docs.e2b.dev/use-cases/coding-agents.md), and no client/pointer layer. It is closest to stratum's ORIGINS axis (and to the runtime substrate the COMPONENTS axis installs onto), not a substitute for stratum's fleet control plane.

### Modal

(accessed 2026-12-21)

**(a) What it calls itself / claimed job**

- "Modal is a platform for running AI workloads in the cloud with minimal configuration." (https://modal.com/llms.txt, the "> " blockquote on lines 3-4)
- Page title: "Modal: The platform for production AI" (https://modal.com/)
- Site one-liner: "distributed storage volumes, and highly scalable secure sandboxes." (https://modal.com/llms.txt)
- Product positioning, verbatim nav items (https://modal.com/): "Sandboxes - Isolated environments for coding agents, RL rollouts, and untrusted code", alongside "Inference", "Training" and "Model APIs".
- The stated job: "Modal is a serverless platform, meaning you are only billed for resources used. Containers scale to zero when idle and boot in seconds when needed." (https://modal.com/llms.txt, lines 13-14)

**(b) What it actually sells**

Precise label: general-purpose serverless compute (CPU, memory, GPU, volumes, egress) plus a named sandbox product called "Sandboxes" (`modal.Sandbox`). There is NO product called "Agent Sandboxes" - verified against the product nav (https://modal.com/), the docs index "Modal Sandboxes" section (https://modal.com/docs/llms.txt) and the SDK class `modal.Sandbox` (https://modal.com/docs/sdk/py/latest/Sandbox.md). "Sandboxes" is positioned for agents, but it is Modal's general sandbox product, not an agent-specific control plane.

- "This page is a high-level guide to Sandboxes, isolated environments for executing untrusted code on Modal, running as gVisor containers or hardware-virtualized microVMs." (https://modal.com/docs/guide/sandboxes.md)
- Pricing unit: per second, per core / per GiB, plus per GPU-second. The per-second toggle is the active one in the served page (`aria-pressed="true"` on "Per second"), so the displayed figures below are per-second rates.
- General resource costs, "Resource costs" table (https://modal.com/pricing), verbatim values and labels:
  - CPU: "$0.0000131" with unit "/ core / sec", label "Physical core (2 vCPU equivalent)", note "*minimum of 0.125 cores per container"
  - Memory: "$0.00000222" with unit "/ GiB / sec", note "*minimum of 128 MiB per container"
  - Volumes: "$0.09" with unit "/ GiB / mo", note "*includes 1 TiB / mo free"
  - Network Egress: "$0.04" with unit "/ GiB", note "*See plan for included usage / mo"
  - GPU Tasks, per second: Nvidia B300 $0.002497, B200 $0.002081, H200 SXM $0.001386, H100 SXM5 $0.001192, RTX PRO 6000 $0.000942, A100 80 GB $0.000747, A100 40 GB $0.000608, L40S $0.000553, A10 $0.000275, L4 $0.000206, T4 $0.000150 (https://modal.com/pricing)
- Sandbox-specific rates, "Modal Sandbox pricing" section (https://modal.com/pricing), verbatim:
  - "CPU (non-preemptible)" - "$0.00003942/core/sec", note "*minimum of 0.125 cores per sandbox", with "equivalent to $0.00001389/core/sec" and "fixed billing"
  - "Memory (non-preemptible)" - "$0.00000667/GiB/sec", note "*minimum of 128 MiB per sandbox", with "equivalent to $0.000005/GiB/sec" and "fixed billing"
  - "A default-sized Sandbox costs $0.0207/hour and can burst to 4 cores and 8 GiB reliably."
- Why sandbox rates differ from the general CPU/memory rates: "Modal Sandboxes are priced at the rate of non-preemptible Functions." and "On Modal, a 3x multiplier is applied to the CPU and Memory list price for non-preemptible resources." (https://modal.com/pricing, FAQ text embedded in the served page). The feature comparison table row reads "Non-preemptible execution | 3x base prices" (https://modal.com/pricing).
- Modal also sells GPU compute for training and inference, which E2B does not. "It offers fast prototyping, serverless APIs, scheduled jobs, GPU inference" (https://modal.com/llms.txt)

**(c) MCP SURFACE**

No official Modal MCP server was found. This is a negative finding, verified three ways.

- The ONLY MCP page in the entire official docs index (https://modal.com/docs/llms.txt) is a tutorial for deploying the USER'S OWN MCP server on Modal: "Deploy a stateless MCP with FastMCP" (https://modal.com/docs/examples/mcp_server_stateless.md), whose body reads "This example demonstrates how to deploy a simple MCP server on Modal. The server provides a tool to get the current date and time in a given timezone." Modal is an MCP HOST here, not an MCP PROVIDER.
- No MCP repository in the modal-labs GitHub org: `gh api "/orgs/modal-labs/repos?per_page=100"` across both pages, plus `gh api "search/repositories?q=org:modal-labs+mcp"`, return no MCP repo.
- No entry in the official MCP registry: `https://registry.modelcontextprotocol.io/v0/servers?search=modal-labs` returns `{"servers":[],"metadata":{"count":0}}`, and a broader search for "modal" yields no `io.github.modal-labs` or `com.modal` server.
- No "mcp" string appears in the served https://modal.com/changelog HTML.
- The official "Agent integrations" page (https://modal.com/docs/guide/endpoint-integrations.md) is about pointing a coding agent at a Modal Model API endpoint using an OpenAI-compatible HTTP base URL - not MCP.
- Consequence: to drive a Modal sandbox from a local agent you use the Modal SDK / CLI / HTTP API, not MCP.

**(d) FLEET SEMANTICS**

- MANY MACHINES: yes, at very large scale, but they are serverless invocations rather than a fleet you administer.
  - Scale table (https://modal.com/docs/guide/sandbox-scale.md, verbatim rows "Plan | Sandbox creation rate | Sandbox concurrency limit | GPU concurrency limit"):
    - "| Starter | 25/s | 250 | 10 |"
    - "| Team | 500/s | 10,000 | 50 |"
    - "| Enterprise | Custom (>=500/s) | Custom (default: 100,000) | Custom |"
  - "Modal has scaled from zero to 1 million concurrently active sandboxes in seconds." (https://modal.com/docs/guide/sandbox-scale.md, linking https://modal.com/blog/scaling-to-1-million-concurrent-sandboxes-in-seconds)
  - "Modal does not limit or bill sandbox startups or resumes." (https://modal.com/docs/guide/sandbox-scale.md)
- MACHINE IDENTITY: yes, but thin. The SDK exposes `Sandbox.from_id(sandbox_id)`, a `object_id` property, `set_tags` (tags "can be used to filter results in `Sandbox.list`"), and `Sandbox.list` (https://modal.com/docs/sdk/py/latest/Sandbox.md). Lifecycle state is queryable via `sb.status()` returning a `SandboxStatus` with `state`, `since`, `is_running` and a `termination_reason` (https://modal.com/docs/guide/sandbox-lifecycle.md). States: `created`, `scheduled`, `starting`, `ready`, `terminating`, `terminated` (https://modal.com/docs/guide/sandbox-lifecycle.md). There is no per-machine role, label set, or attached desired state - tags are the only user-defined grouping.
- CONFIG CONVERGENCE: partial, and deployment-time rather than fleet-time. The `Image` plus the `App` definition is the convergence unit: "Then we create a custom Image that has Claude Code and git installed." (https://modal.com/docs/examples/sandbox_agent.md), with resource requests set per sandbox at creation (`cpu`, `memory`, `gpu`) (https://modal.com/docs/guide/sandbox-resources.md). Images are immutable, versioned build artifacts referenced by ID - not a fleet-wide desired-state manifest applied across a heterogeneous set of machines. No fleet-wide declarative convergence is documented in the reviewed pages.
- SURVIVES A MACHINE DISAPPEARING: ephemeral by default, with durable escape hatches.
  - "Ephemeral sandboxes do not persist memory or filesystem state when they terminate." (https://modal.com/docs/guide/sandbox-persistence.md)
  - "Ephemeral sandboxes have a maximum duration of 24 hours. Persistent Sandboxes can exist indefinitely." (https://modal.com/docs/guide/sandbox-scale.md)
  - Persistence options table (https://modal.com/docs/guide/sandbox-persistence.md): Persistent Sandboxes persist "identity, filesystem, configuration"; Filesystem snapshots persist filesystem; Memory snapshots persist "memory, filesystem, configuration"; Volumes persist filesystem; CloudBucketMount and Filesystem API persist filesystem.
  - Warm pools exist to cut start latency: "Speed up Sandbox starts with warm pools" (https://modal.com/docs/examples/sandbox_pool.md)

**(e) ECONOMICS**

- Plans (https://modal.com/pricing, "Pricing plans" section, verbatim):
  - Starter: "$0" + "+ compute / month", "$30 / month free credits", "3 workspace seats included", "250 containers + 10 GPU concurrency", "1 TiB / month free network egress"
  - Team: "$250" + "+ compute / month", "$100 / month free credits", "Unlimited seats", "10,000 containers + 50 GPU concurrency", "10 TiB / month free network egress"
  - Enterprise: "Custom" (comparison table: "Enterprise: Custom compute"), "Volume-based discounts", "Unlimited seats", "Higher GPU concurrency", "100 TiB / month free network egress", "Audit logs, Okta SSO, and HIPAA"
  - Comparison table lines, verbatim: "Starter: $0 + compute / month", "Team: $250 + compute / month", "Enterprise: Custom compute" (https://modal.com/pricing)
- Free tier: "You can sign up for free at https://modal.com and get $30/month of credits." (https://modal.com/llms.txt). The pricing page FAQ states "$30 of included compute. This took effect September 1, 2026." (https://modal.com/pricing)
- Programs and purchasing, verbatim (https://modal.com/pricing, "Programs and purchasing options"):
  - "Credit grants for startups - Early-stage startups can get free compute credits on Modal."
  - "Credit grants for academics - Graduate students, labs, and researchers can get up to $10k free compute credits on Modal"
  - "Use committed spend on Modal - Transact through the AWS and GCP marketplace to use committed spend on Modal."
- Per-second rates for sandboxes are in section (b) above; there is no separate "sandbox subscription" line.

**(f) OPEN SOURCE STATUS AND LICENSE**

- `modal-labs/modal-client`: SPDX "Apache-2.0", `html_url` https://github.com/modal-labs/modal-client, description "SDK libraries for Modal". Raw LICENSE header confirmed: "Apache License / Version 2.0, January 2004".
- `modal-labs/libmodal`: SPDX "Apache-2.0", `html_url` https://github.com/modal-labs/libmodal. Raw LICENSE header confirmed: "Apache License / Version 2.0, January 2004".
- `modal-labs/modal-examples`: SPDX "MIT", `html_url` https://github.com/modal-labs/modal-examples. Raw LICENSE header confirmed: "MIT License" / "Copyright (c) 2022 Modal Labs".
- NO MCP repository in the modal-labs org (see section (c)).
- The platform itself (control plane, scheduler, runtime) is closed; what is open is the client SDKs (Python/JS via modal-client, Go via libmodal) and the examples repo. There is no published "open-source Modal" framing comparable to E2B's "E2B's core sandbox stack is public under Apache-2.0" page.

**(g) STRATUM COMPARISON**

- Closest axis: COMPONENTS. A Modal `Image` plus `App` is the closest thing to stratum's COMPONENTS layer - a declared, versioned, immutable software definition ("modal.Image.debian_slim(python_version='3.12').apt_install('curl','git')", https://modal.com/docs/examples/sandbox_agent.md) that every sandbox from that App boots with. It is genuinely a converged component spec, and stronger than E2B's template in that it is versioned and content-addressed by ID.
- ORIGINS: no analogue. Modal is a single vendor, so a Modal account is not a stratum origin provider in the way altare, instabox, local and ssh are - a Modal sandbox is not a machine you point an agent at over SSH, it is a container you call through a client SDK, and there is no way to mix Modal with other origins under one fleet config.
- CLIENTS: no analogue. No laptop-pointer or tunnel layer; the client SDK simply runs inside whatever process you already have.
- Where it falls short: Modal supplies substrate and a component definition but no fleet layer - no declarative multi-machine spec, no per-machine identity richer than tags, no convergence loop, and no MCP surface to drive it from a local agent. Stratum would have to treat Modal as "an origin that only speaks the Modal SDK", not as a peer of altare, instabox, local and ssh.
### Browserbase

(accessed 2026-12-21)

#### (a) What it calls itself / claimed job

- Docs index self-description: "Browserbase is the Browser Agent Platform: one API key gives your agent everything it needs to browse and interact with the web like a human: Browsers, Fetch, Search, Agent Identity, Functions, and the Model Gateway." - https://docs.browserbase.com/llms.txt
- Docs page tagline: "The complete platform to build and deploy agents that browse and interact with the web like humans." - https://docs.browserbase.com/welcome/what-is-browserbase.md
- Homepage `h1` and `meta description`: "Give your agents access to the whole web." - https://www.browserbase.com/
- Closest thing to a fleet claim: "Fleets of headless browsers at scale with isolated sessions and global infrastructure." - https://docs.browserbase.com/welcome/what-is-browserbase.md
- Note on the brief's guess: the phrase "browser infrastructure for AI" was **not found** as a Browserbase self-description. `grep -i "infrastructure for AI"` over the raw homepage HTML returned zero hits, and `grep -i "infrastructure"` over https://docs.browserbase.com/llms.txt and the what-is page returned zero hits. Their actual self-description is "Browser Agent Platform" / "Give your agents access to the whole web." Treat "browser infrastructure for AI" as **not verified from a primary source**.

#### (b) What it actually sells

- Precise label: a **hosted browser session fleet / browser device farm**. Browserbase rents you headless Chromium instances for agent use. It is *not* a general compute box and *not* a fleet of coding-agent machines. Their own framing of the DIY alternative makes the boundary explicit: "In production you inherit the full cost of operating a browser fleet: session lifecycle, pooling, memory leaks, crash recovery, concurrency, updates, observability, and security isolation." - https://docs.browserbase.com/platform/browser/getting-started/remote-browser-versus-local-browser.md
- Pricing unit: **browser-hours** (plus proxy bandwidth, plus per-1k-call Search/Fetch/Extract, plus model tokens). Two separate meters, not one: `Browser hours and proxy bandwidth are allocations, not limits.` - https://docs.browserbase.com/account/billing/plans.md
- Billing granularity: "Browser time is billed per millisecond. The hourly rates above apply to your browser usage." - https://docs.browserbase.com/account/billing/plans.md
- Plan table (literal, https://docs.browserbase.com/account/billing/plans.md):
  - `| **Browser Hours** | 1 hr | 100 hrs | 500 hrs | Flexible |`
  - `| *Hours overage* | N/A | $0.12/hr | $0.10/hr | Custom |`
  - `| *Large browser* | N/A | $0.24/hr | $0.20/hr | Usage-based |`
  - `| *X-Large browser* | N/A | $0.48/hr | $0.40/hr | Usage-based |`
  - `| **Proxy** | 0 GB | 1 GB | 5 GB | Usage-based |` and `| *Proxy overage* | N/A | $12/GB | $10/GB | Custom |`
  - `| **Concurrency** | 3 | 25 | 100 | 250+ |`
  - `| **Session Duration** | 15 mins | 6 hrs | 6 hrs | 6+ hrs |`
  - `| **Session Creation** | 5/min | 25/min | 50/min | 150+/min |`
  - Columns are Free $0, Developer $20, Startup $99, Scale plan.
- Public pricing page https://www.browserbase.com/pricing is server-rendered HTML and does carry the literal rates; verified with `grep -F`: "then $0.12/browser hr, billed per ms", "$0.48/ browser hr" (X-Large), "then $0.5/1k calls with Extract & Proxy pricing below", plus unit labels "browser hours" and "concurrent browsers".
- Model inference: they do **not** sell their own models. Model Gateway is a passthrough router to upstream providers. "Browserbase serves models through Model Gateway at the provider's list price, with no markup. Both Agents and Stagehand use Model Gateway, so model usage appears on your Browserbase bill alongside browser hours, proxy bandwidth, and API calls." - https://docs.browserbase.com/account/billing/plans.md. Also "Model Gateway requires Browserbase-hosted browsers. It does not work with local browsers." and "Model Gateway tokens are billed at market price, the same rate you'd pay going direct to the provider. There is no additional markup." - https://docs.browserbase.com/platform/model-gateway/overview.md
- Other products on the same bill: hosted **Functions** (free on every plan: "Hosted Functions are free on every plan."), **Search** / **Fetch** (per 1k calls), **Agent Identity** (proxies, captcha solving, Verified fingerprinting), **Contexts** (persisted user data), **Agents** (hosted autonomous browser agents: "Run autonomous browser agents on Browserbase with one API call." - https://docs.browserbase.com/platform/agents/overview.md).

#### (c) MCP surface

- **Yes, Browserbase ships an MCP server.** Hosted Streamable HTTP endpoint at `https://mcp.browserbase.com/mcp`, served on Browserbase infrastructure. - https://docs.browserbase.com/integrations/mcp/introduction.md, https://docs.browserbase.com/integrations/mcp/setup.md
- Docs claim: "Give MCP clients a browser through Model Context Protocol integration with Stagehand" and "The Browserbase MCP server gives any MCP client a browser. Built on Stagehand, it lets agents interact with the web using natural language commands." - https://docs.browserbase.com/integrations/mcp/introduction.md
- Tools (6), from the current "Available Tools" section - https://docs.stagehand.dev/integrations/mcp/setup.md:
  - `navigate` - "Navigate to any URL in the browser" (param `url`)
  - `act` - "Perform an action on the web page using natural language" (param `action`)
  - `observe` - "Observe and find actionable elements on the page." (param `instruction`)
  - `extract` - "Extract data from the current page." (param `instruction`)
  - `start` - "Create a new Browserbase session, or attach to an existing Browserbase session, and set it as active for the current MCP transport session." (optional `sessionId`)
  - `end` - "Close the active Browserbase session for the current MCP transport session."
  - Note: there is **no explicit screenshot or raw-text-extraction tool** in this list. `observe`/`extract` are the discovery and data paths.
- Transports: **both** hosted Streamable HTTP and local STDIO. "We support both local STDIO and hosted Streamable HTTP" - https://docs.stagehand.dev/integrations/mcp/setup.md. Local STDIO config uses `"command": "npx", "args": ["@browserbasehq/mcp"]`.
- **Package-name correction (verified):** the candidate `@browserbasehq/mcp-server` is a **404 on npm** (`npm view @browserbasehq/mcp-server` returns E404). The real package is `@browserbasehq/mcp`, v3.0.0, license Apache-2.0, `repository.url` = `git+https://github.com/browserbase/mcp-server-browserbase.git`.
- **The self-hostable reference repo is ARCHIVED.** https://github.com/browserbase/mcp-server-browserbase README states verbatim: "This repository is archived and no longer maintained. It was originally published as a reference implementation and is retained for historical purposes." `gh api` confirms `archived=true`, last push `2026-07-20T21:48:14Z`. Its README also says "This is a self-hostable version of the Browserbase hosted MCP server with the same tools and functionality. We recommend using the hosted version for the easiest setup." The archived README's 6-tool table matches the current docs tool list.
- **Stagehand**: `browserbase/stagehand` is the agentic browser automation library ("The SDK to extract data and interact with any site on the web."), npm `@browserbasehq/stagehand` v4.5.0, license MIT. There is **no separate "Stagehand MCP" product**. Stagehand's README documents the MCP path as the Browserbase hosted server: "Hosted MCP: browser tools without installing anything - The hosted Browserbase MCP server puts `navigate`, `act`, `observe`, and `extract` in any MCP client - no install, no local browser." - https://github.com/browserbase/stagehand. (Separate and unrelated: Stagehand's "WebMCP" feature, which discovers tools a *web page* exposes.)
- **Local-agent surface beyond MCP** (directly relevant to "local agent drives remote"): Browserbase ships a `browse` CLI plus agent Skills. "Give your AI coding agent a browser in one prompt" - https://docs.browserbase.com/welcome/quickstarts/skills.md. "Use the Browse CLI to drive browser automation, Browserbase cloud APIs, and Browse.sh skills from AI coding agents." - https://docs.browserbase.com/integrations/skills/browse-cli.md. Install is `npm install -g browse` then `browse skills install`, or `npx skills add browserbase/skills --skill browser`.

#### (d) Fleet semantics

- **Manages many machines?** Partially yes, but only browser instances. "Fleets of headless browsers at scale with isolated sessions and global infrastructure." Concurrency per plan: `| **Concurrency** | 3 | 25 | 100 | 250+ |` and Browserbase "assigns concurrency at the organization level", adjustable per project in the dashboard - https://docs.browserbase.com/optimizations/concurrency/overview.md. What it does **not** do is manage general-purpose machines you install software onto.
- **Machine identity?** Session IDs, not machine IDs. The `start` MCP tool returns a "Browserbase session ID" that is "now active for the current MCP transport session"; the hosted endpoint keeps one active session per `Mcp-Session-Id`. There is no stable "browser host" identity that outlives a session. The closest durable identity is a **Context** (a named, reusable user-data container): "Contexts allow you to persist user data across multiple browser sessions" and "This returns a unique Context ID" - https://docs.browserbase.com/platform/browser/core-features/contexts.md.
- **Config convergence across machines?** No, not in stratum's sense. There is per-organization and per-project configuration (concurrency, data retention, project count), plus per-session configuration (browser size, proxy, extensions, viewport, allowed domains, metadata, labels) and a reusable Context. There is **no single config applied across N machines**. Verified from https://docs.browserbase.com/account/billing/plans.md ("Settings that live on your Browserbase Organization, such as data retention, projects, and support tier.") and the concurrency doc.
- **Survives a machine disappearing?** The browser instance does not; sessions are ephemeral by design. Max session duration is `15 mins` on Free and `6 hrs` on paid plans. The only persistence levers are (i) `keepAlive`: "The `keepAlive` feature lets you keep sessions alive across disconnects" and "Session keep alive is only available on paid plans." - https://docs.browserbase.com/platform/browser/long-sessions/keep-alive.md, and (ii) Contexts, which persist the Chromium user data directory across sessions. So: the *machine* is disposable, the *identity/data* can be carried forward.

#### (e) Economics

- Free tier: `Free $0`, "Start free, no credit card needed. Includes 3 concurrent sessions." 1 browser hour, 0 GB proxy, `| **Session Duration** | 15 mins | ...`, 7-day data retention, 1 project, email support, no Verified identity, no captcha - https://docs.browserbase.com/account/billing/plans.md
- Developer $20/mo: 100 browser hours, `$0.12/hr` overage, 25 concurrent, 6 hr sessions, 25 sessions/min, 1 GB proxy, `$12/GB` proxy overage, Basic Verified, captcha Auto.
- Startup $99/mo: 500 browser hours, `$0.10/hr` overage, 100 concurrent, 6 hr sessions, 50 sessions/min, 5 GB proxy, `$10/GB` proxy overage, Basic Verified, captcha Auto, 30-day data retention, up to 5 projects, priority support.
- Scale plan: contact-sales. Overage hours `Custom`, proxy overage `Custom`, browser size tiers `Usage-based`, concurrency `250+`, session duration `6+ hrs`, session creation `150+/min`, `Verified` identity. **Enterprise pricing is not public** - the rates are the literal string `Custom` / `Usage-based` and there is no published enterprise number.
- Search/Fetch/Extract overage (from https://docs.browserbase.com/account/billing/plans.md): "Search overage defaults to $5/1k calls. Other tiers are available: $1/1k for Parallel Fast, $5/1k for Parallel Advanced, $7/1k for Exa Fast, and $12/1k for Exa Deep." and "Fetch with proxies is $4/1k calls, and Extract with proxies is $7/1k calls."
- Models: at provider list price, no markup (see (b)).
- Partner / referral / sponsorship / marketplace motion: a partner intake form exists at https://www.browserbase.com/partner with the literal options "I want to partner, let's talk!", "I have an integration built that I'd like to submit", and "I want to request that you build an integration". **No referral rate, sponsorship rate, or marketplace take-rate is published** - **not public**. `grep -i "marketplace"` over https://docs.browserbase.com/llms.txt returns 0 hits and `grep -i "partner"` returns 0 hits, so there is no documented marketplace in the docs.

#### (f) Open source status and license

SPDX ids via `gh api repos/OWNER/REPO --jq '.full_name, .license.spdx_id'`, confirmed against the raw LICENSE header via `curl -sL https://raw.githubusercontent.com/OWNER/REPO/HEAD/LICENSE | head -5`:

- `browserbase/stagehand` - **MIT**. Raw LICENSE header: "MIT License / Copyright (c) 2024 Browserbase Inc." npm `@browserbasehq/stagehand` v4.5.0 license MIT. https://github.com/browserbase/stagehand
- `browserbase/mcp-server-browserbase` - **Apache-2.0**. Raw LICENSE header: "Apache License / Version 2.0, January 2004". npm `@browserbasehq/mcp` v3.0.0 license Apache-2.0. Repo is archived (see (c)). https://github.com/browserbase/mcp-server-browserbase
- `browserbase/sdk-node` - **Apache-2.0**. npm `@browserbasehq/sdk` v2.31.0, license Apache-2.0. https://github.com/browserbase/sdk-node
- `browserbase/sdk-python` - **Apache-2.0**. https://github.com/browserbase/sdk-python
- `browserbase/js-sdk` - **MIT**, description says "Deprecated Node.js SDK for Browserbase". https://github.com/browserbase/js-sdk
- `browserbase/python-sdk` - **MIT**, description says "Deprecated Browserbase Python SDK". https://github.com/browserbase/python-sdk
- `browserbase/integrations` - **MIT**. https://github.com/browserbase/integrations
- `browserbase/skills` - **no license file** (`spdx_id=null`). https://github.com/browserbase/skills
- `browserbase/stagehand-agent` - **no license file** (`spdx_id=null`). https://github.com/browserbase/stagehand-agent
- `browserbasehq/mcp-server` - **does not exist** as a repo or npm package (npm E404). The path in the brief is wrong; the real names are `browserbase/mcp-server-browserbase` and `@browserbasehq/mcp`.
- Additional npm packages in the `@browserbasehq` scope observed via registry search: `@browserbasehq/sdk` (Apache-2.0), `@browserbasehq/ai-sdk`, `@browserbasehq/eve`, `@browserbasehq/sdk-functions` (license field ISC).

#### (g) Stratum comparison

- Closest analogue: the **ORIGINS axis**. Browserbase is a hosted provider of remote compute that a local agent reaches over the network, which is the same slot as stratum's `instabox` or `altare` origin - except the remote thing is a Chromium browser session, not a general machine.
- Where it falls short on stratum's axes: **COMPONENTS** - there is no installable machine to put software on; Stagehand is a library the client calls, not a per-machine component, and a Browserbase session is only a browser. **CLIENTS** - no laptop pointers; you attach to a session via a CDP connect URL or the MCP HTTP endpoint, never a laptop. **Convergence** - no one-config-to-many-machines model; Browserbase owns session lifecycle, pooling, concurrency and crash recovery itself. The `browse` CLI and the MCP server are per-session tools, not a fleet manager, so stratum's "one config, many machines" contract has no counterpart. It would work as a stratum *origin* (a plugin that opens Browserbase sessions), but Browserbase ships no such plugin and offers no remote-login path into a Browserbase host, so it cannot act as a stratum *component* or *client* either.

---

### Vercel

(accessed 2026-12-21)

#### (a) What it calls itself / claimed job

- Docs index self-description: "Vercel is the agentic infrastructure company. As the team behind Next.js, AI SDK and eve, Vercel is the platform where humans and AI agents build, deploy and run software together." - https://vercel.com/docs/llms.txt
- Homepage: "Vercel is the agentic infrastructure company. It is a cloud platform where developers and agents build, ship, and run AI agents and applications. Vercel is the team behind Next.js and AI SDK." - https://vercel.com/home.md
- Job it claims for the agent-runtime part: "Run agent code, commands, and evals in isolated Vercel Sandboxes." - https://vercel.com/docs/llms.txt
- Sandbox product tagline: "Run untrusted code and AI agents in isolated Linux microVMs with Vercel Sandbox. Control network access and keep files across sessions." - https://vercel.com/docs/sandbox

#### (b) What it actually sells

- Precise label: **hosted sandboxed compute for agent-generated code** - a Firecracker microVM per sandbox, built for running untrusted code. "Vercel Sandbox runs untrusted code in isolated Linux microVMs." - https://vercel.com/docs/sandbox. "Each Vercel Sandbox runs in its own Firecracker microVM with a dedicated kernel." and "Internally, it is a Firecracker MicroVM that is powered by [the same infrastructure] that powers 2M+ builds a day at Vercel." - https://github.com/vercel/sandbox (README). Isolation detail: "Each sandbox runs in a Firecracker microVM with its own kernel, filesystem, and network namespace." - https://vercel.com/docs/sandbox
- Pricing unit: **not per-VM**. Five-plus separate meters: Active CPU hours, Provisioned Memory GB-hours, Sandbox Creations (per million), Data Transfer (GB), Snapshot Storage (GB-month), Drive Storage/Reads/Writes. "Vercel Sandbox bills compute, data transfer, sandbox creations, and storage separately." - https://vercel.com/docs/sandbox/pricing
- Published rate table (literal, https://vercel.com/docs/sandbox/pricing):
  - `| Sandbox Active CPU | 5 hours/month | $0.128/hour | $0.128/hour |` (Hobby / Pro / Enterprise)
  - `| Sandbox Provisioned Memory | 420 GB-hours/month | $0.0212/GB-hour | $0.0212/GB-hour |`
  - `| Sandbox Creations | 5,000/month | $0.60/1M | $0.60/1M |`
  - `| Sandbox Data Transfer | 20 GB/month | Included in Flat Rate CDN | $0.15/GB |`
  - `| Snapshot Storage | 15 GB (lifetime) | $0.08/GB-month | $0.08/GB-month |`
  - `| Drive Storage | 15 GB (lifetime) | $0.05/GB-month | $0.05/GB-month |`
  - `| Drive Reads | 30 GB/month | $0.0015/GB | $0.0015/GB |`
  - `| Drive Writes | 30 GB/month | $0.004/GB | $0.004/GB |`
  - `| Concurrent Sandboxes | 10 | 10,000 | 10,000 |`
  - `| Max Session Duration | 45 minutes | 24 hours | 24 hours |`
  - `| vCPU Allocation Rate | 20-40/min | 5,000/min | 5,000/min |`
- Same numbers on the public pricing page (https://vercel.com/pricing.md): `| Sandbox Active CPU | 5 hours / month included | Starting at $0.128 per hour | Custom |`, `| Sandbox Provisioned Memory | 420 GB-hrs / month included | Starting at $0.0212 per GB-hr | Custom |`, `| Sandbox Creations | 5K / month included | $0.60 per 1,000,000 creations | Custom |`, `| Concurrent Sandboxes | 10 | 10K | Custom |`.
- **Price is public** for Hobby (free allowances) and Pro ($0.128/hour etc.). Enterprise is `Custom` (contact sales), i.e. the enterprise rate is **not public**.
- Persistence is the default, which is unusual and material: "Sandboxes are persistent by default: the filesystem is snapshotted when a session stops and restored when it resumes." - https://github.com/vercel/sandbox (README). Docs: "Sandboxes that auto-save state on stop and resume where you left off. Persistence is the default. No manual snapshot management needed." - https://vercel.com/docs/sandbox
- Idle behaviour matters for cost: "When an agent waits for a model or an external API to respond, that wait time doesn't count toward Active CPU. Vercel still bills for provisioned memory while the sandbox runs." - https://vercel.com/docs/sandbox
- Also sells: AI Gateway ("Route AI requests to 400+ models through AI Gateway." / "Call 400+ models through one endpoint, with budgets, fallbacks, usage monitoring, and no markup on token prices." - https://vercel.com/docs/llms.txt), Vercel Connect (workflow triggers), Fluid compute, Functions, the Vercel Marketplace, and the "software factory" / **eve** agent stack ("In a software factory, agents can investigate an issue, test a fix, and open a pull request for review. Give each task its own isolated sandbox." - https://vercel.com/docs/sandbox).

#### (c) MCP surface

- **Yes, Vercel ships an MCP server.** "Vercel MCP is Vercel's official MCP server. It's a remote MCP with OAuth that gives AI tools secure access to your Vercel projects available at: `https://mcp.vercel.com`" - https://vercel.com/docs/agent-resources/vercel-mcp. Remote-only, OAuth-gated; `claude mcp add --transport http vercel https://mcp.vercel.com`.
- **It is NOT deployment/docs-only.** The tool catalog has a dedicated **Sandboxes** category with 23 tools - https://vercel.com/docs/agent-resources/vercel-mcp/tools/sandboxes:
  - `create_sandboxes_v2`, `create_sandboxes_v3`, `create_sandboxes_v4` (create a named sandbox), `create_sandboxes_sessions_by_session_id_snapshot_v2` / `_v3` (create a snapshot), `create_session_directory`, `extend_session_timeout`, `get_named_sandbox`, `get_session`, `get_session_command`, `get_session_command_logs`, `get_session_snapshot`, `kill_session_command`, `list_named_sandboxes`, `list_session_commands`, `list_session_snapshots`, `list_sessions`, `read_session_file`, `run_session_command`, `stop_session`, `update_sandbox`, `update_session_network_policy`, `write_session_files`.
  - So it is genuinely exec-capable: `run_session_command`, `write_session_files`, `read_session_file` let a local agent run code and move files in a remote microVM.
- Other tool categories in the same server: Access Groups, Agent Runs, AI Gateway, Billing and Purchases, Caching, Checks, Deployments, Documentation/CLI/Feedback, Domains and DNS, Drains, Drives, Environment Variables, Feature Flags, Firewall and Security, Global Config, Integrations, Key Management, Microfrontends, Networking, Observability, Projects, Rolling Releases, Routing, Sandboxes, Storage, Teams and Users, Toolbar, Vercel CI - https://vercel.com/docs/agent-resources/vercel-mcp/tools
- Repo status: **`vercel/mcp-server` is a 404** on GitHub (the server implementation is not public). The public repo is `vercel/vercel-mcp-overview` ("Public overview of Vercel's MCP server for the github.com/mcp directory"), which has **no LICENSE file** (`spdx_id=null`). https://github.com/vercel/vercel-mcp-overview
- Also a separate MCP repo: `vercel/next-devtools-mcp` - **MIT** ("Next.js Development for Coding Agent"). https://github.com/vercel/next-devtools-mcp
- Non-MCP local-agent surface: the **`sandbox` CLI** (npm `sandbox`, Apache-2.0, same monorepo as the SDK) and a published skill at `skills.sh/vercel/sandbox/sandbox`. The CLI can launch a coding agent inside a remote sandbox: `sandbox create claude`, `sandbox create codex`, `sandbox create pi`, `sandbox create opencode` - "The agent runs inside the sandbox, with its interactive interface in your local terminal. Its commands and file edits run remotely." - https://vercel.com/docs/sandbox/cli-reference

#### (d) Fleet semantics

- **Manages many machines?** Yes, genuinely many general-purpose microVMs: `| Concurrent Sandboxes | 10 | 10,000 | 10,000 |` (Hobby/Pro/Enterprise) and "List all sandboxes for the specified account and project." (`sandbox list`) - https://vercel.com/docs/sandbox/cli-reference. Also `| vCPU Allocation Rate | 20-40/min | 5,000/min | 5,000/min |` for ramp-up speed.
- **Machine identity?** Yes, a first-class **named sandbox**. "Sandboxes are identified by a **name** that is unique within your project. If you don't provide one, the SDK generates a name for you. Use the same name later with `Sandbox.get()` or `Sandbox.getOrCreate()` to resume the sandbox." - https://vercel.com/docs/sandbox/concepts. A **session** is one run of the microVM inside that sandbox: "Each run of the microVM is a session. The session ends when you call `stop()` or the timeout expires." Same source. This is a two-level identity (sandbox name, then session) that maps cleanly onto "machine" plus "run".
- **Config convergence across machines?** No. Configuration is per-sandbox and applied by name: "sandbox config <subcommand> <name> [VALUE | OPTIONS]" with subcommands `vcpus`, `timeout`, `persistent`, `failover-regions`, and `network-policy` - https://vercel.com/docs/sandbox/cli-reference. There is **no one-config-to-many-sandboxes apply**. The only shared scope is project-level (region, project, team: `--scope my-team --project my-project`).
- **Survives a machine disappearing?** **Yes** - this is the sharpest difference from Browserbase. The sandbox is persistent by default: "By default, Vercel saves the filesystem when a session stops and restores it when you resume. Running processes stop with the session." and "On a stopped persistent sandbox, operations that need a running session, such as `runCommand()` or `writeFiles()`, start a new session from the most recent snapshot." - https://vercel.com/docs/sandbox/concepts. The compute instance does not survive; the sandbox (filesystem + config) does. `sandbox fork` also exists for branching a sandbox.

#### (e) Economics

- Hobby is free: "The Hobby plan is **free** and includes a generous set of features on a **per month** basis" - https://vercel.com/docs/plans/hobby. Sandbox allowances on Hobby (from https://vercel.com/docs/sandbox/pricing): 5 hours/month Active CPU, 420 GB-hours/month Provisioned Memory, 5,000 Sandbox Creations/month, 20 GB/month data transfer, 15 GB lifetime Snapshot Storage, 15 GB lifetime Drive Storage, 30 GB/month Drive Reads, 30 GB/month Drive Writes, 10 concurrent sandboxes, 45 minutes max session duration.
- Pro: $0.128/hour Active CPU, $0.0212/GB-hour memory, $0.60/1M creations, $0.15/GB data transfer, $0.08/GB-month snapshot, $0.05/GB-month drive, $0.0015/GB drive reads, $0.004/GB drive writes, 10,000 concurrent, 24 hours max session. Platform fee per the docs index: "Pro: A $20 monthly platform fee with one deploying seat and $20 of usage credit, plus charges for extra seats and usage." - https://vercel.com/docs/llms.txt
- Enterprise: `Custom` for the sandbox meters, contact sales. **Not public.**
- Marketplace motion: Vercel Marketplace is a first-class motion. "Connect databases, AI providers, CMSs, and logging tools from the Vercel Marketplace." and "Store files in Vercel Blob, runtime configuration in Global Config, and third-party databases from the Vercel Marketplace." - https://vercel.com/docs/llms.txt. On the pricing page, "Marketplace Integrations" are `Included | Included | Included` across Hobby/Pro/Enterprise - https://vercel.com/pricing.md. AI Gateway is "no markup on token prices" (same source as (b)).
- Referral / sponsorship specific to Sandbox: **not public**. `grep -i "referral"` and `grep -i "sponsor"` over https://vercel.com/pricing.md and https://vercel.com/docs/llms.txt both return 0 hits; no primary-source referral rate was found.

#### (f) Open source status and license

SPDX ids via `gh api repos/OWNER/REPO --jq '.full_name, .license.spdx_id'`, confirmed against the raw LICENSE header:

- `vercel/sandbox` - **Apache-2.0**. Raw LICENSE header: "Apache License / Version 2.0, January 2004". Monorepo containing `packages/vercel-sandbox` (npm `@vercel/sandbox` v5.4.1, license Apache-2.0, description "Software Development Kit for Vercel Sandbox") and `packages/sandbox` (npm `sandbox` v5.4.1, license Apache-2.0, description "Command line interface for Vercel Sandbox"). https://github.com/vercel/sandbox
- `vercel/ai` - **Apache-2.0 by the LICENSE text and npm metadata**, with one honest caveat: `gh api repos/vercel/ai` reports `spdx_id=NOASSERTION`, because the root LICENSE is a 12-line short-form grant that GitHub does not match to a template. The raw file reads "Copyright 2023 Vercel, Inc." followed by "Licensed under the Apache License, Version 2.0" and the standard disclaimer. `npm view ai license` returns `"Apache-2.0"`. Only `packages/tui` carries its own LICENSE file within the repo. https://github.com/vercel/ai
- `vercel/mcp-server` - **404, does not exist**. The Vercel MCP server source is not public.
- `vercel/vercel-mcp-overview` - **no license file** (`spdx_id=null`); raw LICENSE returns "404: Not Found". https://github.com/vercel/vercel-mcp-overview
- `vercel/next-devtools-mcp` - **MIT**. https://github.com/vercel/next-devtools-mcp
- The package `@vercel/sandbox-sdk` does **not** exist on npm (E404) - the SDK is `@vercel/sandbox`; the migration guide is https://vercel.com/kb/guide/sandbox-sdk-to-vercel-sandbox-sdk.

#### (g) Stratum comparison

- Closest analogue: the **ORIGINS axis**, and a tighter fit than Browserbase's, because a Vercel Sandbox is a general-purpose Linux microVM you can install anything into - so it can genuinely be a stratum *machine* rather than a single-purpose service. A stratum `vercel` origin plugin is a plausible fit.
- Where it falls short: **COMPONENTS** - `sandbox config` mutates one named sandbox at a time (`vcpus`, `timeout`, `persistent`, `failover-regions`, `network-policy`); there is no stratum-style one-config-to-many-machines convergence. **CLIENTS** - a sandbox has no screen and no laptop pointer; the "client" is the local terminal or MCP client, so stratum's client axis has no counterpart. **Fleet manager** - the `sandbox` CLI can `list`, `create`, `fork` and `stop` sandboxes, but it has no declarative fleet model and no agent-to-machine install step. The one place Vercel beats Browserbase on persistence (filesystem survives a stopped session) does not close the convergence gap, because the machine is still recreated per session.
## Fleet semantics: control planes that manage many machines

Companion to the web-UI landscape doc (18 tools, already surveyed) and to
`_00-intro.md` in this directory. This document covers the FLEET-SEMANTICS
analogues only: what a tool calls itself, whether it manages many machines,
whether it holds machine identity, whether it converges config, and whether
the fleet survives a machine disappearing.

Access date for every claim in this document: **2026-12-21**. Every URL below
was fetched on that date unless stated otherwise. Only primary sources are
used (official docs, official pricing pages, official repos, official
architecture docs, official blog posts). Where a fact could not be confirmed
from a primary source it is marked "not public" or "not verified from a
primary source" rather than guessed.

### The four fleet questions

1. **MANY** - does it manage many machines?
2. **IDENTITY** - does it hold a stable, named, addressable identity per
   machine that survives reboots and reprovisioning?
3. **CONVERGE** - does it converge config across machines (desired state vs
   actual state, drift detection, idempotent reconciliation)?
4. **SURVIVE** - does it survive a machine disappearing (state externalized
   to a control plane or object store, so a replaced or terminated machine
   does not lose the fleet's knowledge)?

Each tool below gets an explicit Yes / Partial / No verdict on all four,
with a quote.

### Why this question matters for stratum

Stratum's fleet knowledge is **laptop-local**. The per-machine lockfile lives
at `<config-dir>/locks/<machine>.toml` (ADR-003) beside `config.toml` in
`~/.config/stratum/`; a machine's own `~/.config/stratum/` holds only
`machine.env` and `stratum.json`, "never on the control plane"
(`config/README.md`). There is no daemon, no reconciler and no server:
`apply` and `update` are imperative and one-shot, and `status` reports
drift after the fact (`_00-intro.md`).

That is the through-line of this document. Every tool here externalizes
fleet state to a control plane (a coordination server, an auth service, a Git
repository, an API). That is the capability stratum's SURVIVE question does
not have: if the laptop that ran `stratum apply` is gone, the lockfile is
gone with it. And most of these tools stop at SURVIVE without reaching
CONVERGE on the *software inside* a machine, which is what stratum's
COMPONENT axis does.

### Tailscale

#### (a) What it calls itself

- "A Zero Trust identity-based connectivity platform that replaces your
  legacy VPN, and PAM" - https://tailscale.com/ (2026-12-21).
- "Tailscale is a Zero Trust identity-based connectivity platform" -
  https://tailscale.com/docs (2026-12-21).
- "A tailnet is the collection of nodes which are allowed to connect, and
  with what access." - https://tailscale.com/docs/concepts/tailscale-identity
  (2026-12-21).
- "Tailscale does however establish *node identity*. A node identity binds a
  user's identity to a specific device." - same page.

#### (b) The four fleet answers

**MANY - Yes.** A tailnet is a collection of nodes, and the plan structure
caps the fleet rather than pricing per node. The Personal plan includes
"Unlimited user devices" and "Up to 50 tagged resources to start"
(https://tailscale.com/pricing, 2026-12-21). Administrators "control and
monitor the status of devices" from the Machines page
(https://tailscale.com/docs/features/access-control/device-management/how-to/set-up,
2026-12-21).

**IDENTITY - Yes, with two important qualifiers.** Identity is cryptographic,
not a name: "The node identity is based on a cryptographic key pair."
(https://tailscale.com/docs/concepts/tailscale-identity, 2026-12-21). There
are two keys: "Machine keys identify physical devices to the Tailscale
coordination server", node keys "authorize network access and enable secure
connections between devices"; machine keys are "Generated when Tailscale is
first installed" while node keys are "Generated each time a user
authenticates" (https://tailscale.com/docs/concepts/node-keys, 2026-12-21).
For non-user machines the stable identity is the tag, not the device: "Tailscale
tags are how you authenticate and identify non-user devices, such as servers
and ephemeral nodes" and "A tagged device's identity is the combination of all
its tags (not the intersection)" (https://tailscale.com/docs/features/tags,
2026-12-21).

Two qualifiers: (i) the machine key is install-scoped, so a reinstall
produces a new machine key and therefore a new node identity; (ii) for tagged
devices the identity is shared by every device carrying the same tag, so it
is stable but not unique per machine. Where the machine key is stored on disk
and whether node identity survives a disk wipe is **not verified from a
primary source** (the node-keys page and the state-file reference do not
state it).

**CONVERGE - Partial: it converges access policy, not machine software.**
The desired state is a single central document: the tailnet policy file is
"a centralized human JSON (HuJSON) configuration file" that "stores
parameters, policies, and settings for your Tailscale network", and "You can
also manage the tailnet policy file with GitOps using GitHub, GitLab, or
Bitbucket" (https://tailscale.com/docs/features/tailnet-policy-file,
2026-12-21). That policy is enforced centrally: for SSH, "The tailnet
policy file must contain rules permitting both network access and SSH
access" (https://tailscale.com/docs/features/tailscale-ssh, 2026-12-21), and
posture rules create "conditional access based on a custom set of security
standards" (https://tailscale.com/docs/features/device-posture, 2026-12-21).

What it does not do is reconcile what software is installed on a node.
Node-side settings are imperative and one-shot: `tailscale up` is
"Connect your device to Tailscale and authenticate if needed", and `tailscale
set` "only updates the settings you explicitly set. There are no default
values" (https://tailscale.com/docs/reference/tailscale-cli, 2026-12-21).
There is no drift detection of installed software, no per-node desired-state
document, and no installer. **Stratum's COMPONENT axis has no analogue here.**

**SURVIVE - Partial.** The control plane keeps the fleet's knowledge, and
revocation is immediate: "Tailscale immediately revokes its node key" and
"Both authorization and revocation take effect almost instantly across your
entire tailnet" (https://tailscale.com/docs/concepts/node-keys, 2026-12-21).
Policy written against a tag keeps applying to a replacement device, because
the replacement assumes the tag's identity.

But Tailscale deliberately forgets in the case that matters most for
stratum: ephemeral nodes. "They are auto-removed from your network after a
short period of inactivity"; "Ephemeral devices are auto-removed anywhere
normally from 30 to 60 minutes after the last activity"; "The next time an
ephemeral node is created, it will have a new IP address"
(https://tailscale.com/docs/features/ephemeral-nodes, 2026-12-21). There is
no record of what was installed on a node, so there is nothing to lose: the
knowledge Tailscale externalizes is network policy, not per-machine
software state. That is the opposite of stratum's lockfile, which is
precisely a record of what was applied.

#### (c) Economics

Official pricing page https://tailscale.com/pricing (2026-12-21). Current
plan names are Personal, Standard, Premium and Enterprise; "Team" and
"Business" do not appear on the current page.

| Plan | Price as printed | Unit | Quoted limits |
| --- | --- | --- | --- |
| Personal | "$0" / "Free forever" | none | "Unlimited user devices", "Up to 6 users", "Up to 3 ACL groups", "Up to 50 tagged resources to start", "1,000 mins per month for ephemeral resources" |
| Standard | "$8" | "Per user, per month" | "Unlimited users", "Up to 10 ACL groups", "1,000 mins per month for ephemeral resources" |
| Premium | "$18" | "Per user, per month" | "Up to 300 ACL groups", "10,000 mins per month for ephemeral resources" |
| Enterprise | "Custom" | custom | "Custom device quantities and limits" |

Billing is per user, not per machine. The machine side is metered
indirectly: tagged resources are capped by plan, and ephemeral resources are
metered in minutes ("Ephemeral resources enable short-lived workloads like
CI/CD runners and Kubernetes pods."). There is no per-node price.

#### (d) Open source status and license

**BSD-3-Clause.** The repo LICENSE file reads "BSD 3-Clause License" and
"Copyright (c) 2020 Tailscale Inc & contributors."
(https://raw.githubusercontent.com/tailscale/tailscale/main/LICENSE,
2026-12-21). That covers the open-source client. The hosted coordination
server that holds the fleet's knowledge is a separate service whose source
and license are **not verified from a primary source**.

#### (e) Stratum comparison

Closest axis: **CLIENT**, with a borrowed piece of ORIGIN. Tailscale is the
network under the fleet, and the thing on your laptop that points at a host
is exactly a stratum CLIENT. But Tailscale's client carries a stronger claim
than stratum's: it is the *identity* of the machine, not a link to it.

Where it falls short, specifically:

- It holds machine identity (node identity, tag identity) but does not
  converge software config on the machine. **stratum's COMPONENT axis has no
  analogue.**
- It never creates or adopts a machine. Tailscale is where the machine is
  *reachable*, not where it *lives*, so there is **no analogue for stratum's
  ORIGIN axis** and no owned-vs-adopted lifecycle.
- It externalizes policy to the coordination server, which answers stratum's
  SURVIVE question for policy but not for "what did we install on this
  machine" - there is no such record.
- Its ephemeral-node model is the inverse of stratum's lockfile: on purpose
  the fleet forgets, because nothing was ever recorded.

### Teleport

#### (a) What it calls itself

- "Teleport is the AI Infrastructure Identity Company, modernizing identity,
  access, and policy for infrastructure"; "Teleport establishes a unified
  identity layer secured cryptographically"; "No shared secrets, no standing
  privilege, no anonymity." - https://goteleport.com/ (2026-12-21).
- "The key concept of Teleport's architecture is the **cluster**." and "A
  Teleport user is an identity, whether of an AI agent, human, or machine" -
  https://goteleport.com/docs/core-concepts/ (2026-12-21).
- "In Teleport, a **Bot user** represents an identity for a machine or AI
  agent." - https://goteleport.com/docs/machine-workload-identity/getting-started
  (2026-12-21).

#### (b) The four fleet answers

**MANY - Yes.** "A Teleport service manages access to resources in your
infrastructure, such as Kubernetes clusters"
(https://goteleport.com/docs/core-concepts/, 2026-12-21). The control plane
is sized in machines: the "Standard High Availability" package promises a
"99.9% SLA with single-region failover and up to 50K connected resources per
tenant", and "Multi-Region High Availability (MRHA)" a "99.99% SLA, up to 130K
connected resources" (https://goteleport.com/pricing/guide/, 2026-12-21).
`tctl nodes ls` "List all active SSH nodes within the cluster"
(https://goteleport.com/docs/reference/cli/tctl, 2026-12-21).

**IDENTITY - Yes, and it is the strongest machine-identity story in this
document.** Teleport has a machine-level instance identifier that deliberately
outlives the process: "A Bot Instance identifies a single lineage of bot
identities, even through certificate renewals and rejoins" and "its UUID is
embedded in the returned client identity"
(https://goteleport.com/docs/reference/architecture/machine-id-architecture,
2026-12-21). The user-facing doc says the same in plain words: "Bot
Instances keep track of individual `tbot` installations over time, even as
they renew their certificates or rejoin."
(https://goteleport.com/docs/enroll-resources/machine-id/introduction,
2026-12-21). Enrollment is credential-based: "a bot authenticates to Teleport
with a **join token**", and the token is scoped by join method, so "If a bot
attempts to join from any other repository, it will be rejected"
(https://goteleport.com/docs/machine-workload-identity/getting-started,
2026-12-21). Tokens are short-lived by default: `tctl nodes add` has `--ttl`
with default `30m0s`, "Time to live for a generated token"
(https://goteleport.com/docs/reference/cli/tctl, 2026-12-21). Nodes get a
UUID too, visible in inventory
(https://goteleport.com/docs/enroll-resources/server-access/getting-started,
2026-12-21).

**CONVERGE - Partial, and the partial is cluster-scoped, not
machine-scoped.** Teleport has real desired state, held centrally: "The
Teleport Auth Service stores dynamic resources on its cluster state backend"
and "clients can authenticate to the Auth Service to read or write dynamic
resources" (https://goteleport.com/docs/configuration, 2026-12-21). Those
dynamic resources are cluster-level settings "likely to change over time" -
"roles, local users, and Teleport-protected infrastructure resources" - that
"do not configure specific services, but rather the cluster as a whole". The
Auth Service "Stores cluster configurations as dynamic resources, including
roles, local users" and "Collects cluster data such as audit events and
session recordings" (https://goteleport.com/docs/reference/architecture,
2026-12-21).

What does not exist is per-machine software convergence. A node's own
configuration is a static file on the node: "By default, Teleport reads its
configuration from `/etc/teleport.yaml`"
(https://goteleport.com/docs/reference/deployment/config, 2026-12-21).
There is no drift detection of what is installed on a node, and no
reconciliation of node software. **Stratum's COMPONENT axis has no analogue.**

**SURVIVE - Yes for the fleet's knowledge; no for the machine's identity.**
The control plane holds the state: "The Teleport Auth Service stores dynamic
resources on its cluster state backend" (https://goteleport.com/docs/configuration,
2026-12-21), and identity events are recorded there too: "A record of the
authentication event is stored on the Teleport Auth Service, along with an
identity generation counter"
(https://goteleport.com/docs/reference/architecture/machine-id-architecture,
2026-12-21). Removing a node is an explicit operator action (`tctl rm` is
"Delete a resource.", https://goteleport.com/docs/reference/cli/tctl,
2026-12-21), which implies the record outlives the machine.

The honest caveat: whether a vanished node's record is pruned automatically,
and whether a replacement host can reclaim the old identity, is **not
verified from a primary source**. What is verified is that a host joining
again gets an identity from its join token, and the Bot Instance UUID
"identifies a single lineage of bot identities" - so the lineage survives
re-enrolment of the same bot, while a different host is a different
identity.

#### (c) Economics

- Pricing page https://goteleport.com/pricing/ (2026-12-21) states:
  "Transparent Pricing. Pay only for what you use: active users and
  protected resources." and "Flexible Deployment. Deploy Teleport
  on-premises, in the cloud, or in a hybrid environment." The page loads its
  rates through a "Get Pricing" form; **the numeric rates are not public on
  the fetched page.**
- Pricing guide https://goteleport.com/pricing/guide/ (2026-12-21) names
  the plans and the billable units but no rates: plan "Standard" bundles
  "Zero Trust Access, Machine & Workload Identity, and Identity Governance";
  plan "Premium" "adds Teleport Identity Security for companies that also
  want to deploy identity security use cases". Billable metrics: "Monthly
  Active User (MAU)" and "Teleport Protected Resource (TPR)". Support
  packages: "Priority Support" and "Multi-Region High Availability
  Support".
- Free tier, from the license text itself: "THE TELEPORT COMMUNITY EDITION
  IS AVAILABLE ONLY TO ORGANIZATIONS THAT HAVE LESS THAN ONE HUNDRED (100)
  EMPLOYEES AND LESS THAN TEN MILLION DOLLARS ($10,000,000.00) IN ANNUAL
  REVENUE." (https://raw.githubusercontent.com/gravitational/teleport/master/build.assets/LICENSE-community,
  2026-12-21). The same rule in prose: "Individuals are free to use Teleport
  Community Edition for personal and hobby use with no restrictions." and,
  for companies, "less than 100 employees" and "less than $10MM in annual
  revenue (AR)" (https://goteleport.com/blog/teleport-community-license/,
  published 2024-03-08, checked 2026-12-21).
- So: a genuine free tier for individuals and small companies, then
  per-active-user and per-protected-resource billing.

#### (d) Open source status and license

Three different licenses in one repository, so "the Teleport license" is not
a single answer. From the repo README
(https://raw.githubusercontent.com/gravitational/teleport/master/README.md,
2026-12-21): "Teleport is distributed in multiple forms with different
licensing".

- Core server: **AGPL-3.0** - the repo LICENSE file is the "GNU AFFERO
  GENERAL PUBLIC LICENSE Version 3, 19 November 2007"
  (https://raw.githubusercontent.com/gravitational/teleport/master/LICENSE,
  2026-12-21).
- API client library: **Apache-2.0** - `api/LICENSE` is the Apache License
  2.0 (https://raw.githubusercontent.com/gravitational/teleport/master/api/LICENSE,
  2026-12-21).
- Distributed Community Edition binaries: **proprietary**, the "Teleport
  Community Edition License" quoted above
  (https://raw.githubusercontent.com/gravitational/teleport/master/build.assets/LICENSE-community,
  2026-12-21).

#### (e) Stratum comparison

Closest axis: **ORIGIN, in the narrow "adopt" sense only.** Teleport
enrolls machines that already exist - `teleport node configure ... --token`
(https://goteleport.com/docs/enroll-resources/server-access/getting-started,
2026-12-21) - and never provisions hardware. The join token is the closest
published analogue to stratum's origin credential: it says "this machine may
join this fleet, as this identity". But there is no owned-vs-adopted
distinction, so **stratum's ORIGIN lifecycle has no analogue** in Teleport.

Where it falls short, specifically:

- No COMPONENT analogue: Teleport never installs or reconciles software on a
  node. Its dynamic config configures the cluster (roles, local users,
  protected resources), not the contents of each machine.
- Its identity model is worth copying, not its convergence model. The Bot
  Instance UUID "identifies a single lineage of bot identities, even through
  certificate renewals and rejoins" is a better answer to stratum's
  ADR-011 identity problem (a machine that is reprovisioned should keep one
  identity) than stratum currently has, where identity is the config key and
  the vendor-side name must be kept in sync by hand.
- Its state is externalized to the Auth Service, which is exactly what
  stratum's laptop-local lockfile (ADR-003) is not. A replaced laptop loses
  stratum's fleet knowledge; a replaced Teleport node does not lose the
  cluster's.

### Argo CD

Note on scope: for Argo CD, Flux and Kubernetes the "machines" are
Kubernetes clusters, not hosts. Both GitOps tools adopt clusters that
already exist and neither provisions one.

#### (a) What it calls itself

- "Argo CD is a declarative, GitOps continuous delivery tool for
  Kubernetes." - https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/index.md
  (2026-12-21; rendered at https://argo-cd.readthedocs.io/en/stable/).
- "Ability to manage and deploy to multiple clusters" - same file.
- "Application deployment and lifecycle management should be automated,
  auditable, and easy to understand." - same file, "Why Argo CD?".
- "Argo was accepted to CNCF on March 26, 2020 at the Incubating maturity
  level and then moved to the Graduated maturity level on December 6, 2022." -
  https://www.cncf.io/projects/argo/ (2026-12-21).

#### (b) The four fleet answers

**MANY - Yes.** The ApplicationSet controller "enables both automation and
greater flexibility managing Argo CD Applications across a large number of
clusters and within monorepos, plus it makes self-service usage possible on
multitenant Kubernetes clusters", with "The ability to use a single Kubernetes
manifest to target multiple Kubernetes clusters with Argo CD"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/applicationset/index.md,
2026-12-21). Tenancy is an explicit object: "Projects provide a logical
grouping of applications, which is useful when Argo CD is used by multiple
teams", and projects "restrict where apps may be deployed to (destination
clusters and namespaces)"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/user-guide/projects.md,
2026-12-21).

**IDENTITY - Yes for the cluster, with the survival caveat unverified.** The
identity object is a Secret in the Argo CD namespace: "Cluster credentials are
stored in secrets same as repositories or repository credentials. Each secret
must have label `argocd.argoproj.io/secret-type: cluster`."
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/declarative-setup.md,
2026-12-21). Its fields are `name` (required, cluster name), `server`
(required, cluster api server url) and `config` (required, JSON), plus
optional `namespaces`, `clusterResources` and `project`. The identity is
addressable: the ApplicationSet Cluster generator exposes per-cluster
parameters "`name`", "`nameNormalized`", "`server`", "`project`",
"`metadata.labels.<key>`", "`metadata.annotations.<key>`"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/applicationset/Generators-Cluster.md,
2026-12-21).

Caveat: **no fetched Argo CD page states that the cluster Secret's name,
credentials, or the Application-to-cluster binding survive the target
cluster being reprovisioned or replaced.** The docs describe `argocd cluster
add context-name` ("This will connect to the cluster and install the
necessary resources for Argo CD to connect to it.") and `argocd cluster rm`
("This removes the cluster with the specified name.")
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/cluster-management.md,
2026-12-21), but no re-registration or replacement flow.

**CONVERGE - Yes, this is its core job.** The vocabulary is exact: "Target
state - The desired state of an application, as represented by files in a Git
repository", "Live state - The live state of that application", "Sync status -
Whether or not the live state matches the target state", "Sync - The process
of making an application move to its target state", "Refresh - Compare the
latest code in Git with the live state. Figure out what is different"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/core_concepts.md,
2026-12-21). The controller "continuously monitors running applications and
compares the current, live state against the desired target state (as
specified in the repo). It detects `OutOfSync` application state and
optionally takes corrective action"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/architecture.md,
2026-12-21). Drift correction is `selfHeal`: "By default, changes that are
made to the live cluster will not trigger automated sync. To enable automatic
sync when the live cluster's state deviates from the state defined in Git"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/user-guide/auto_sync.md,
2026-12-21). Deletion of state that is gone from Git is `prune` ("`true` -
Delete resources missing from Git"). Idempotency is gated: "An automated sync
will only be performed if the application is OutOfSync. Applications in a
Synced or error state will not attempt automated sync", and "Automated sync
will only attempt one synchronization per unique combination of commit SHA1
and application parameters". Fleet rollout is staged: Progressive Syncs "allow
you to control the order in which the ApplicationSet controller will create
or update the Applications owned by an ApplicationSet resource", and "watch
for the managed Application resources to become \"Healthy\" before proceeding
to the next stage"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/applicationset/Progressive-Syncs.md,
2026-12-21).

**SURVIVE - Partial, and the externalization is into etcd, not an object
store.** "Argo CD is largely stateless. All data is persisted as Kubernetes
objects, which in turn is stored in Kubernetes' etcd. Redis is only used as
a disposable cache and can be safely rebuilt without service disruption."
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/high_availability.md,
2026-12-21). Cluster credentials are "stored as K8s secrets"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/architecture.md,
2026-12-21). So a terminated *target* cluster does not erase the fleet's
knowledge of which Applications belong to which cluster, because both live
in the control plane's etcd. Two caveats: the docs do not describe what
happens to an Application when its target cluster is replaced, and the
control-plane cluster is itself a single point for fleet knowledge. A cluster
can also be muted without being removed: "You can stop the controller from
reconciling a cluster without removing it by annotating its secret"
(`argocd.argoproj.io/skip-reconcile=true`)
(https://raw.githubusercontent.com/argoproj/argo-cd/master/docs/operator-manual/cluster-management.md,
2026-12-21).

#### (c) Economics

- **Argo CD itself: free, Apache-2.0, CNCF Graduated.** There is **no
  official "Argo CD pricing" page** - not public. No per-seat or
  per-cluster charge.
- **Akuity Platform** (official pricing page https://akuity.io/pricing,
  2026-12-21): "Pro - Starts at $ 495/month", including "1 Argo CD
  Instance", "1 Kargo Instance", and "Starts at 50 Argo CD Applications, 50
  Kargo Stages, and 25 Million AI Tokens". Add-on: "packages of 10 Argo CD
  applications plus 10 Kargo stages and 5 Million AI tokens are available
  for an additional $99/month, up to 1,500 Applications total". "6 months
  free for qualifying startups and early-stage companies". Enterprise tier:
  "Contact sales for pricing", with "Self-hosted and on-prem" and "Premium
  Support and dedicated Account Manager".
- **Harness** (https://www.harness.io/pricing, 2026-12-21) is CD-platform
  pricing, not Argo CD pricing: Free is "$0" per month with "Up to 25
  users" and "Includes 1,000 units / month"; Enterprise is "Custom" with
  "Unlimited users", "Custom units, volume discounts" and "24x7 premier
  support included". No dollar amount is published for Enterprise.
- **Codefresh**: https://codefresh.io/pricing now 301-redirects to
  https://octopus.com/pricing/overview, which lists no GitOps or Argo CD
  plan. Pricing for Codefresh GitOps: **not public**.
- **Red Hat**: OpenShift GitOps is an entitlement inside OpenShift
  subscriptions; "Argo CD Agent, included with Red Hat OpenShift Platform
  Plus, lets you scale enterprise multicluster fleet management"
  (https://redhat.com/en/technologies/cloud-computing/openshift/gitops,
  2026-12-21). The OpenShift pricing page shows "Reserved instances of Red
  Hat OpenShift are available for as little as $0.076/hour" - that is
  OpenShift, not Argo CD. **No Argo CD-specific price is published.**
- **Argo CD Autopilot** (https://github.com/argoproj-labs/argocd-autopilot,
  Apache-2.0, a separate `argoproj-labs` project) states its job as
  "Installing and managing the Argo CD application using GitOps" and
  "Enabling better disaster recovery by being able to bootstrap new clusters
  with all the applications previously installed." It adopts existing
  clusters; it does not provision them.

#### (d) Open source status and license

**Apache-2.0.** The LICENSE file reads "Apache License", "Version 2.0,
January 2004"
(https://raw.githubusercontent.com/argoproj/argo-cd/master/LICENSE, 2026-12-21).
CNCF **Graduated** (December 6, 2022), https://www.cncf.io/projects/argo/.

#### (e) Stratum comparison

Closest axis: **COMPONENT**. Argo CD converges config across many targets
from a Git source of truth, with fan-out (ApplicationSet), ordering (sync
waves, Progressive Syncs), drift correction (`selfHeal`) and pruning. That
is stratum's COMPONENT/sync axis operating at fleet scale, and it is the
closest thing in this document to a declarative model of what stratum does
imperatively.

Where it falls short, specifically:

- **No ORIGIN analogue.** Argo CD never provisions a cluster and never
  adopts one under a lifecycle contract. The only adoption primitive is the
  manual `argocd cluster add context-name` or a hand-written Secret, and
  there is no reprovisioning, replacement or teardown contract.
  **Stratum's ORIGIN axis has no counterpart.**
- **No CLIENT analogue.** Argo CD's UI and CLI are a control-plane console
  over the whole fleet, not a per-host client on your laptop.
- **Stratum has no equivalent of ApplicationSet**: no declarative fan-out
  primitive that multiplies one manifest across registered targets, no
  `Project`-scoped tenancy boundary, and no Progressive-Syncs-style staged
  rollout across a fleet. Conversely Argo CD has no stratum equivalent: a
  single config file describing machines, their software, and your local
  client.

### Flux (FluxCD)

#### (a) What it calls itself

- "Flux is a tool for keeping Kubernetes clusters in sync with sources of
  configuration (like Git repositories and OCI artifacts), and automating
  updates to configuration when there is new code to deploy." -
  https://raw.githubusercontent.com/fluxcd/flux2/main/README.md (2026-12-21).
- "Flux is a set of continuous and progressive delivery solutions for
  Kubernetes, and they are open and extensible." -
  https://raw.githubusercontent.com/fluxcd/website/main/content/en/_index.html
  (2026-12-21).
- "Open and extensible continuous delivery solution for Kubernetes." -
  https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/_index.md
  (2026-12-21).
- CNCF **Graduated** "moved to the Graduated maturity level on November 30,
  2022" - https://www.cncf.io/projects/flux/ (2026-12-21).

#### (b) The four fleet answers

**MANY - Partial.** Multi-cluster is a documented capability, but it is
delegated: "Flux does Multi-Tenancy (and \"Multi-everything\") | Flux uses
true Kubernetes RBAC via impersonation and supports multiple Git
repositories. Multi-cluster infrastructure and apps work out of the box with
Cluster API: Flux can use one Kubernetes cluster to manage apps in either the
same or other clusters, spin up additional clusters themselves, and manage
clusters including lifecycle and fleets."
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/_index.md,
2026-12-21). The practical cost of that model is stated plainly: "If you
want to manage Helm releases across your fleet of clusters, Flux must be
installed on each cluster."
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/use-cases/karmada.md,
2026-12-21), and the Karmada guide carries its own disclaimer: "Note that
this guide is not for doing GitOps, but for managing Helm releases for
applications among multiple clusters."

There is **no upstream Flux "Fleet" object**. The fan-out unit is a Git
repository plus a per-cluster path convention: the bootstrap tutorial "Creates
a git repository `fleet-infra` on your GitHub account" and "Configures Flux
components to track the path `/clusters/my-cluster/` in the repository"
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/get-started.md,
2026-12-21). The word "fleet" appears in the Flux docs only in the Cluster
API sentence above and as that tutorial repo name; the `Fleet` term in the
ecosystem belongs to adjacent products such as Weave GitOps, not FluxCD
upstream.

**IDENTITY - No.** Flux has no cluster identity object and no central
cluster registry. Each install is bound to one cluster: "The person
performing the Flux installation must have cluster admin rights for the
target Kubernetes cluster", and "To install Flux, first you'll need to
download the `flux` CLI. Then using the flux CLI, you can deploy the Flux
controllers on your clusters and configure your first GitOps delivery
pipeline."
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/installation/_index.md,
2026-12-21). Credentials are held by a *source*, which is a repository rather
than a cluster: "A *Source* defines the origin of a repository containing the
desired state of the system and the requirements to obtain it (e.g.
credentials, version selectors)."
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/concepts.md,
2026-12-21). **No stable, named, addressable per-cluster identity survives
reprovisioning in Flux**, and Flux records no cluster identity, UID or
credential centrally.

**CONVERGE - Yes within each cluster.** The definition is explicit:
"*Reconciliation* refers to ensuring that a given state (e.g. application
running in the cluster, infrastructure) matches a desired state declaratively
defined somewhere (e.g. a Git repository)", and "`Kustomization`
reconciliation: ensures the state of the application deployed on a cluster
matches the resources defined in a Git or OCI repository or S3 bucket."
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/concepts.md,
2026-12-21). The kustomize-controller "Reconciles the cluster state from
multiple sources (provided by source-controller)", "Prunes objects removed
from source (garbage collection)", does "Health assessment of the deployed
workloads", "Runs pipelines in a specific order (depends-on relationship)",
"Reports cluster state changes (alerting provided by notification-controller)"
and "Impersonates service accounts (multi-tenancy RBAC)"
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/components/kustomize/_index.md,
2026-12-21). Drift detection exists but is narrower than Argo CD's:
"Since Flux v2.2.0, drift detection for Helm releases is available as a
configuration option on the HelmRelease itself."
(https://raw.githubusercontent.com/fluxcd/website/main/content/en/flux/installation/configuration/helm-drift-detection.md,
2026-12-21). That is Helm-release drift only; the generic Kustomization
drift path is not claimed.

**SURVIVE - Partial.** The durable fleet knowledge is the Git repository
(desired state), not a control plane. Each cluster runs its own controllers
and keeps its own state in its own API objects (GitRepository,
Kustomization, HelmRelease CRs and their status). Because the controllers run
**inside** the target cluster, a terminated cluster takes its Flux control
plane with it; there is no external controller/Application CRD store to keep
the fleet's knowledge. Recovery is re-bootstrapping from the same repo path:
"Deploys Flux Components to your Kubernetes Cluster" and "Configures Flux
components to track the path `/clusters/my-cluster/` in the repository"
(get-started.md). **Flux does not re-register a replaced cluster**, because
there is no registry to re-register into.

#### (c) Economics

- **Flux itself: free, Apache-2.0, CNCF Graduated.** No official
  per-seat, per-cluster or per-repository charge; **no Flux pricing page
  exists** - not public.
- **ControlPlane Enterprise for Flux CD** (https://fluxcd.control-plane.io/pricing,
  2026-12-21): plan names and scopes are "CPEF-1" / "1 cluster (10 nodes)";
  "CPEF-10" / "10 clusters (100 nodes)"; "CPEF-25" / "25 clusters (250
  nodes)"; "CPEF-50" / "50 clusters (500 nodes)"; "CPEF-100" / "100 clusters
  (1,000 nodes)". **Prices: not public** - every plan button links to a
  contact form and reads "Contact us"; the page contains no dollar amounts.
  The basis of the limit: "The offer is based on the number of production
  clusters or the number of production nodes across clusters, whichever limit
  is reached first." Inclusions: "Enterprise distribution and addons", "CVE
  remediation SLAs", "24/7 production support"; "Free for non-production
  environments"; "Dev and Staging environments are covered at no extra cost".
- **Flux Operator** (adjacent project, not FluxCD upstream,
  https://fluxoperator.dev/): "Kubernetes GitOps Simplified", "GitOps on
  Autopilot Mode", "free and open source software that extends Flux", with
  "Fully automates Flux installation, configuration, and upgrades" and
  "Removes operational burden across cluster fleets". Repo SPDX id
  **AGPL-3.0** - a different license from FluxCD upstream.
- "Flux Enterprise" from Weaveworks: **not verified from a primary
  source**.

#### (d) Open source status and license

**Apache-2.0.** The LICENSE file reads "Apache License", "Version 2.0,
January 2004"
(https://raw.githubusercontent.com/fluxcd/flux2/main/LICENSE, 2026-12-21).
The component controllers (kustomize, helm, source, notification,
image-reflector, image-automation) are Apache-2.0 as well. CNCF
**Graduated** (November 30, 2022), https://www.cncf.io/projects/flux/.

#### (e) Stratum comparison

Closest axis: **COMPONENT**. The kustomize-controller and helm-controller
converge config in a cluster from Git, with prune/garbage collection, health
assessment, ordered pipelines and (for Helm) drift detection. `flux
bootstrap` is the closest published analogue to a stratum "install +
configure onto an existing machine" step: it writes the controller manifests
and the per-cluster path into Git and installs the controllers.

Where it falls short, specifically:

- **No ORIGIN analogue.** Flux never provisions a cluster and never adopts
  one under a contract; it only installs controllers into a cluster you
  already have, and it cannot reinstall them if the cluster is replaced
  unless you re-run bootstrap against it.
- **No fleet fan-out object.** Flux is pull-based and per-cluster: no
  central controller holding Application-like objects for many clusters, no
  ApplicationSet equivalent, and no cluster registry. **Stratum has no
  equivalent of Argo CD's ApplicationSet** - and Flux has no "Fleet of
  repositories" primitive either; its multi-cluster story is delegated to
  Karmada, whose own Flux guide says "Flux must be installed on each
  cluster."
- **No CLIENT analogue.** The `flux` CLI is a per-cluster client; the fleet
  view lives in the Git repository, not in a client on your laptop.

<!-- SECTION-BREAK -->
---
agent:
  instructions: Use this search API to find relevant content across this site with keywords or natural-language queries, instead of crawling individual pages. Results are returned in Markdown.
  endpoint: https://modelcontextprotocol.io/.well-known/search?q={query}
  method: GET
  documentation: https://developers.cloudflare.com/ai-search/how-to/search-for-agents/
---

> ## Documentation Index
> Fetch the complete documentation index at: https://modelcontextprotocol.io/llms.txt
> Use this file to discover all available pages before exploring further.

## Extension support matrix

> Which MCP clients implement which official extensions

This matrix shows which MCP clients support each [official extension](https://modelcontextprotocol.io/extensions/overview.md). Extensions are always opt-in: a client only uses an extension if both client and server declare support in the `extensions` field of their [capabilities](https://modelcontextprotocol.io/extensions/overview.md#negotiation).

> [!NOTE]
>
> This list is maintained by the community. If you notice any inaccuracies or would like to add or update information, please [submit a pull request](https://github.com/modelcontextprotocol/modelcontextprotocol/pulls).

### Extension overview

| Extension | Identifier | Description |
| - | - | - |
| [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview.md) | `io.modelcontextprotocol/ui` | Interactive HTML interfaces rendered inline in the conversation |
| [OAuth Client Credentials](https://modelcontextprotocol.io/extensions/auth/oauth-client-credentials.md) | `io.modelcontextprotocol/oauth-client-credentials` | Machine-to-machine auth without interactive user login |
| [Enterprise-Managed Authorization](https://modelcontextprotocol.io/extensions/auth/enterprise-managed-authorization.md) | `io.modelcontextprotocol/enterprise-managed-authorization` | Centralized access control via enterprise IdP |
| [Skills over MCP](https://modelcontextprotocol.io/extensions/skills/overview.md) | `io.modelcontextprotocol/skills` | Discover skills and read their instructions and supporting files |
| [Events](https://modelcontextprotocol.io/extensions/events/overview.md) | `io.modelcontextprotocol/events` | Subscribe to upstream events and receive them by poll, push or webhook |

### Support matrix

#### Host applications

Apps where people use MCP servers directly, such as chat assistants, IDEs and coding agents.

| Client | [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview.md) | [Client Credentials](https://modelcontextprotocol.io/extensions/auth/oauth-client-credentials.md) | [Enterprise Auth](https://modelcontextprotocol.io/extensions/auth/enterprise-managed-authorization.md) | [Skills](https://modelcontextprotocol.io/extensions/skills/overview.md) | [Tasks](https://modelcontextprotocol.io/extensions/tasks/overview.md) | [Events](https://modelcontextprotocol.io/extensions/events/overview.md) |
| - | :-: | :-: | :-: | :-: | :-: | :-: |
| [Claude (web)](https://claude.ai) | | | | | | |
| [Claude Desktop](https://claude.ai/download) | | | | | | |
| [Claude Code](https://claude.com/claude-code) | | | | | | |
| [VS Code GitHub Copilot](https://code.visualstudio.com/) | | | | | | |
| [Microsoft 365 Copilot](https://www.microsoft.com/microsoft-365-copilot) | | | | | | |
| [Goose](https://block.github.io/goose/) | | | | | | |
| [ChatGPT](https://chatgpt.com/) | | | | [Partial](https://developers.openai.com/plugins/build/mcp-server#import-skills-from-the-mcp-server) | | [Webhook](https://developers.openai.com/plugins/build/mcp-events) |
| [Cursor](https://cursor.com/) | | | | | | |
| [Kiro](https://kiro.dev/) | [Partial](https://github.com/kirodotdev/KiroCrew/blob/main/src/kiro_crew/docs/mcp-apps.md) | | | | | |
| [Glean](https://www.glean.com/) | | | | | | |
| [OpenCode](https://opencode.ai/) | | | | | | [Push](https://github.com/anomalyco/opencode/pull/65271) |
| [Hermes Agent](https://github.com/NousResearch/hermes-agent) | | | | | | [Webhook](https://hermes-agent.nousresearch.com/docs/user-guide/features/mcp) |
| [OpenClaw](https://github.com/openclaw/openclaw) | | | | | | [Webhook](https://docs.openclaw.ai/automation/mcp-events) |
| [Paperclip](https://paperclip.ing) | | | | | | |
| [Cherry Studio](https://cherryai.com) | [Partial](https://github.com/CherryHQ/cherry-studio/releases/tag/v2.2.5) | | | [Partial](https://github.com/CherryHQ/cherry-studio/pull/22382) | | |
| [Docker Agent](https://github.com/docker/docker-agent) | | | | | | [Push](https://github.com/docker/docker-agent/blob/main/docs/configuration/tools/index.md#experimental-mcp-events) |

#### Developer tools

Tools for building, testing and debugging MCP servers.

| Client | [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview.md) | [Client Credentials](https://modelcontextprotocol.io/extensions/auth/oauth-client-credentials.md) | [Enterprise Auth](https://modelcontextprotocol.io/extensions/auth/enterprise-managed-authorization.md) | [Skills](https://modelcontextprotocol.io/extensions/skills/overview.md) | [Tasks](https://modelcontextprotocol.io/extensions/tasks/overview.md) | [Events](https://modelcontextprotocol.io/extensions/events/overview.md) |
| - | :-: | :-: | :-: | :-: | :-: | :-: |
| [Postman](https://postman.com) | | | | | | |
| [MCPJam](https://www.mcpjam.com/) | | | | | | |
| [MCP Inspector](https://github.com/modelcontextprotocol/inspector) | | | | | | |
| [mcpc MCP CLI](https://github.com/apify/mcpc) | | | | | | |

#### Frameworks and SDKs

Libraries for building your own MCP client or agent.

| Client | [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview.md) | [Client Credentials](https://modelcontextprotocol.io/extensions/auth/oauth-client-credentials.md) | [Enterprise Auth](https://modelcontextprotocol.io/extensions/auth/enterprise-managed-authorization.md) | [Skills](https://modelcontextprotocol.io/extensions/skills/overview.md) | [Tasks](https://modelcontextprotocol.io/extensions/tasks/overview.md) | [Events](https://modelcontextprotocol.io/extensions/events/overview.md) |
| - | :-: | :-: | :-: | :-: | :-: | :-: |
| [MCP TypeScript SDK](https://github.com/modelcontextprotocol/typescript-sdk) | [Via ext-apps](https://github.com/modelcontextprotocol/ext-apps/blob/v2.2.0/src/app-bridge.ts) | | | | | |
| [MCP Python SDK](https://github.com/modelcontextprotocol/python-sdk) | | | | | | |
| [MCP C# SDK](https://github.com/modelcontextprotocol/csharp-sdk) | | | | | | |
| [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) | | [Partial](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/auth/extauth/client_credentials.go) | | | | |
| [MCP Rust SDK](https://github.com/modelcontextprotocol/rust-sdk) | | | | | | |
| [MCP Ruby SDK](https://github.com/modelcontextprotocol/ruby-sdk) | | | | | | |
| [MCP Swift SDK](https://github.com/modelcontextprotocol/swift-sdk) | [Partial](https://github.com/modelcontextprotocol/swift-sdk/blob/1.0.0/design/apps.md) | | | | | |
| [MCP Java SDK](https://github.com/modelcontextprotocol/java-sdk) | | | | | | |
| [MCP PHP SDK](https://github.com/modelcontextprotocol/php-sdk) | | | | | | |
| [MCP Kotlin SDK](https://github.com/modelcontextprotocol/kotlin-sdk) | | | | | | |
| [fast-agent](https://github.com/evalstate/fast-agent) | | | | | | [Poll, push](https://github.com/evalstate/fast-agent/blob/main/docs/docs/mcp/events.md) |
| [mcp-use](https://github.com/mcp-use/mcp-use) | | | | | | [Poll, webhook](https://github.com/mcp-use/mcp-use/pull/3211) |
| [Eve](https://github.com/vercel/eve) | | | | | | [Webhook](https://github.com/vercel/eve/blob/main/docs/connections/mcp.mdx) |
| [Mastra](https://mastra.ai/) | | | | | | |
| [FastMCP](https://gofastmcp.com/) | | | | | | |
| [Microsoft Agent Framework](https://github.com/microsoft/agent-framework) | | | | [Partial](https://github.com/microsoft/agent-framework/pull/10275) | [Partial](https://github.com/microsoft/agent-framework/tree/main/dotnet/samples/02-agents/ModelContextProtocol/Agent_MCP_LongRunningTask_Client) | |
| [Strands Agents](https://github.com/strands-agents/harness-sdk) | | [Partial](https://github.com/strands-agents/harness-sdk/blob/main/strands-py/src/strands/tools/mcp/mcp_types.py) | | | | |

#### Platforms and gateways

Platforms that manage or route connections between MCP clients and servers.

| Client | [MCP Apps](https://modelcontextprotocol.io/extensions/apps/overview.md) | [Client Credentials](https://modelcontextprotocol.io/extensions/auth/oauth-client-credentials.md) | [Enterprise Auth](https://modelcontextprotocol.io/extensions/auth/enterprise-managed-authorization.md) | [Skills](https://modelcontextprotocol.io/extensions/skills/overview.md) | [Tasks](https://modelcontextprotocol.io/extensions/tasks/overview.md) | [Events](https://modelcontextprotocol.io/extensions/events/overview.md) |
| - | :-: | :-: | :-: | :-: | :-: | :-: |
| [Archestra.AI](https://www.archestra.ai/) | | | | | | |
| [agentgateway](https://agentgateway.dev/) | | | | | | |
| [ToolHive](https://github.com/stacklok/toolhive) | | | | | | |

> [!NOTE]
>
> An Events entry that names delivery modes means the client supports only those modes out of poll, push and webhook. Clients marked with a check support all three. Most of these implementations predate SEP-3415 reaching Final and track the draft specification.

> [!NOTE]
>
> Auth extension support (OAuth Client Credentials and Enterprise-Managed Authorization) is tracked separately from the core MCP authorization features. Check each extension's specification and the [ext-auth repository](https://github.com/modelcontextprotocol/ext-auth) for the latest implementation status.

### Adding extension support to your client

If you're building an MCP client and want to implement extension support:

1. Review the extension specification (e.g., in the [ext-auth](https://github.com/modelcontextprotocol/ext-auth) or [ext-apps](https://github.com/modelcontextprotocol/ext-apps) repository)
2. Declare support in the `extensions` field of the `io.modelcontextprotocol/clientCapabilities` your client sends in each request's `_meta`, and read the server's `extensions` from its [`server/discover`](https://modelcontextprotocol.io/specification/draft/server/discover) response
3. Implement the extension's protocol requirements
4. Submit a pull request to update this matrix

See [Extensions Overview](https://modelcontextprotocol.io/extensions/overview.md#negotiation) for details on the capability negotiation mechanism.

This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.
## Cross-vendor verification appendix

### SPDX license matrix (verified from the LICENSE file in each repository)

Every id below was read from the repository's own LICENSE file, not from a
listing or a memory. `gh api repos/OWNER/REPO --jq '.license.spdx_id'`
plus `curl -sL https://raw.githubusercontent.com/OWNER/REPO/HEAD/LICENSE`.

| Repository | SPDX id | Evidence |
|---|---|---|
| `e2b-dev/infra` (redirects to `e2b-dev/runtime`) | Apache-2.0 | LICENSE file, "Licensed under the Apache License, Version 2.0" |
| `e2b-dev/E2B` (SDK) | Apache-2.0 | LICENSE file, "Apache License / Version 2.0, January 2004" |
| `e2b-dev/mcp-server` | Apache-2.0 | LICENSE file |
| `daytona/clients` | mixed: Apache-2.0 overall, AGPL-3.0 for `cli/` | LICENSE file: content under the `cli/` directory is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0); content outside those specified areas uses Apache License 2.0. GitHub reports `NOASSERTION` for this repo because the license is mixed. |
| `daytona/legacy-daytona-provider-{docker,aws,azure,gcp,digitalocean,hetzner,sample,windows,macos}` | MIT | LICENSE files |
| `daytona/skills` | Apache-2.0 | LICENSE file |
| `daytona/integrations` | Apache-2.0 | LICENSE file |
| `daytonaio/daytona` | no LICENSE file present | repo is **archived** (`archived=true`, last push 2026-07-24) and its root now contains only `README.md` and `assets/` - the source and its license were removed. GitHub reports `NOASSERTION`. |
| `modal-labs/modal-client` | Apache-2.0 | LICENSE file |
| `modal-labs/modal-examples` | MIT | LICENSE file |
| `browserbase/stagehand` | MIT | LICENSE file |
| `browserbase/mcp-server-browserbase` | Apache-2.0 | LICENSE file, "Apache License / Version 2.0, January 2004" |
| `vercel/ai` | Apache-2.0 | LICENSE file: "Copyright 2023 Vercel, Inc." / "Licensed under the Apache License, Version 2.0". GitHub's API reports `NOASSERTION` for this repo, but the LICENSE file itself is plain Apache-2.0. |
| `vercel/sandbox` | Apache-2.0 | LICENSE file: "Copyright 2025 Vercel Inc." / "Licensed under the Apache License, Version 2.0" |
| `vercel/vercel-mcp-overview` | no LICENSE file present | the repo contains only `README.md`; GitHub reports `NOASSERTION`. The MCP server implementation is not in this repository. |
| `cloudflare/sandbox-sdk` | Apache-2.0 | the root LICENSE is a pointer file ("packages/sandbox/LICENSE"); that file is "Apache License / Version 2.0, January 2004". GitHub reports `NOASSERTION` for the repo because of the pointer layout. |
| `cloudflare/mcp-server-cloudflare` | Apache-2.0 | LICENSE file |
| `cloudflare/workers-sdk` | Apache-2.0 | LICENSE file |
| `coder/coder` | AGPL-3.0 | LICENSE file: "GNU AFFERO GENERAL PUBLIC LICENSE / Version 3, 19 November 2007" |
| `replicate/replicate-python`, `replicate/replicate-javascript`, `replicate/cog` | see per-product section | LICENSE files |

Repositories that do NOT exist under the guessed name (checked via the GitHub
API, HTTP 404): `daytona-io/daytona`, `daytona/daytona-mcp-server`,
`vercel/mcp-server`, `replicate/replicate-mcp`. The real Daytona org is
`daytona`; the real Vercel MCP repo is `vercel/vercel-mcp-overview`; Replicate
has no MCP repository at all (see the Replicate section).

### Official MCP registry presence (registry.modelcontextprotocol.io, accessed 2026-12-21)

| Vendor | Registry entry | Transport | Notes |
|---|---|---|---|
| E2B | none under `io.github.e2b-dev/*` | - | only third-party `com.mcparmory/e2b` ("Create and manage secure sandboxes for running AI agent code") is listed. E2B's own MCP surfaces are self-hosted endpoints, not registry packages. |
| Daytona | none | - | 0 hits for `search=daytona`. Daytona does not publish to the official registry. |
| Modal | none under a `modal` namespace | - | only third-party entries (for example `io.github.george-bobby/mcp-modal`, "MCP server for Modal platform") |
| Browserbase | `io.github.browserbase/mcp-server-browserbase` v2.1.1 | npm `@browserbasehq/mcp-server-browserbase`, stdio | also a Smithery-hosted remote at `https://server.smithery.ai/@browserbasehq/mcp-browserbase/mcp` |
| Vercel | none | - | `search=vercel` returns only servers whose namespace is `app.vercel.*` (i.e. deployed on Vercel), not Vercel's own MCP server. |
| Cloudflare | `com.cloudflare.mcp/mcp` v1.0.0, repo `https://github.com/cloudflare/mcp-server-cloudflare` | remote (streamable HTTP) | hosted endpoints include `https://containers.mcp.cloudflare.com/mcp`, `https://browser.mcp.cloudflare.com/mcp`, `https://docs.mcp.cloudflare.com/mcp`, `https://builds.mcp.cloudflare.com/mcp`, `https://ai-gateway.mcp.cloudflare.com/mcp` and others, each also on `/sse` |
| Coder | `io.github.coder/coder`, versions published through 2.37.1, repo `https://github.com/coder/coder` | see section | |
| Replicate | none under `io.github.replicate/*` | - | only third-party entries (for example `io.github.mcparmory/replicate`, `io.github.pipeworx-io/replicate-mcp-server`) |
