# Cloud coding agents: comparative UX research

Slice for the Stratum web-surface redesign: products where an agent process runs on a
remote machine, driven from the user's local machine over a wire protocol.

Method: WebSearch + WebFetch on primary sources only (official docs, official
product pages, official changelogs and blogs). Researched 2026-12-23. Labels are
quoted verbatim; where a label could not be verified it is marked "not found"
rather than guessed. Companion files in this folder: `copilot-agent-ui.md`
(GitHub) and `cline-roo.md` (Cline, Roo Code, Coder, OpenHands) - this file
summarises them and cites the URLs they fetched.

---

## 0. Landscape map

| Product | Unit of work | Machine is called | Result | Primary verb |
| --- | --- | --- | --- | --- |
| Claude Code on the web | cloud session / thread | cloud environment | branch + PR | send a message |
| Codex Cloud | task / cloud thread | environment (+ workspace per task) | diff, then PR | Start a new task |
| Cursor Cloud Agents | agent / build | Cloud Agent environment / Build / machine | PR | Start agent |
| GitHub Copilot cloud agent | session | environment (Cloud / Actions / Environments) | draft PR | Assign |
| Devin | session | machine (only in settings) | PR | Send to Devin |
| Jules | task | (no machine word in the UI) | branch, then PR | Give me a plan |
| Cline | task / cloud session | sandbox | branch (`cline/`) | /newtask |
| Coder | agent task | workspace (Terraform template) | PR | Assign (issue label) |
| OpenHands | conversation | backend | push only | Start |

Two products died in 2026 and one is a rebrand. See sections 7 and 8.

---

## 1. Claude Code on the web (Anthropic, claude.ai/code)

**Nav / surfaces.** Sessions in the sidebar at `claude.ai/code`; a separate
**Projects** item in the sidebar (public beta) and in the Code tab of the
desktop app (if missing, open **More**). Scheduled tasks at
`claude.ai/code/routines`. Environments edited at `claude.ai/code`, or on the
**Cloud environments** page in admin settings. Inside a session: transcript plus
a side panel toggled by **Activity panel** or **Show session rail** (**...** ->
**View options** / **More > View options**), holding the **Changes** card.
Archived sessions at `claude.ai/code/sessions?surface=archived`.

**Configured up front.** Repository (GitHub App, git remote, or bundled upload),
then a **cloud environment** chosen per session:
- **Default** - auto-created at onboarding, **Limited** network access, no
  variables, no script.
- Custom: **Setup script** (Bash, root on Ubuntu 24.04, **Choose file** up to
  64 KB, saved via **Add environment** or **Save changes**); env vars in `.env`
  format, one `KEY=value` per line; **Network secrets**; network access levels.
  The **New environment** dialog offers **Set up with Claude** (agent-driven)
  or manual setup; **Add network secrets** opens the secret row.
- **Permission mode** from the **mode dropdown**, at creation and mid-run.
- Repo config: `.claude/settings.json`, `permissions.deny`. In a project,
  **Project settings > General** holds the **Threads** setting (model, effort).

**Automatic.** Clone into an isolated VM, run the setup script, apply
pre-installed tools, execute the task, commit and push a branch, open a PR;
with **Auto-fix** on, respond to CI failures and review comments (**...** menu
next to the PR title in the **Changes** card).

**Session shape.** Transcript plus a **Changes** card showing line counts such
as `+42 -18`; clicking them opens the diff view, with **Comment** on lines and
**Compare** (default base branch, or **Compare against**). The PR link sits in
the **Changes** card. A message sent while Claude works is queued; the **x** on
the queued message takes it back. Session **...** menu: **Archive**, **Delete**
(delete confirms first).

**Vocabulary.** cloud session, cloud environment, environment (personal vs
organization-shared), thread (a worker inside a project), project, Changes card,
Auto-fix, permission mode, scheduled task (formerly routine), connector.

**Projects (the model worth copying for Stratum).** One coordinating
conversation plus **threads**. Claude is the **Project coordinator**: it decides
what becomes a thread and sees what threads report back, "not every step they
take". Thread states in **Overview**: **ready for review**, **waiting on you**,
**working**; plus "See what needs you in Overview" and "Unblock a thread waiting
on approval".

**Connection / authorization.** "Cloud sessions need access to your GitHub
repositories to clone code and push branches." **GitHub App** - "Authorize the
Claude GitHub App during web onboarding", reaching "Any public repository, and
private repositories that the Claude GitHub App is installed on"; or a git
remote over SSH. CLI: `/web-setup`, then `claude --cloud`; `claude --teleport`
pulls the session back into the terminal. No repo: "Send local repositories
without GitHub" bundles it (under 100 MB, needs git 2.31 or later).

**Failure and stuck states.** Exact strings: **Session creation failed** (no
VM could be allocated), **Setup script failed**, `API Error: 500`, `529
Overloaded`, `429`, `Prompt is too long`. "If Claude asks a question and the
session sits idle, you can still answer when you come back, up to environment
expiry, and the session continues from your answer."

**Empty state.** Onboarding creates the **Default** environment automatically
(Pro/Max/Ultra). Team/Enterprise orgs get a **Create your first cloud
environment** form instead: "keep the form's defaults and click the **Create &
finish** button".

---

## 2. OpenAI Codex Cloud

**Nav / surfaces.** A chat, not a separate app. Entry: start a chat and choose
**Work in > Cloud**; on mobile, "open Codex". Plus a **Command Center**,
**Cloud tasks** and **Cloud threads** (two names for the same thing), and a
**Scheduled** view ("your inbox") with an unread indicator. Environments at
`chatgpt.com/codex/settings/environments`. Composer options: **Do anything**,
**Approve for me**, a model selector. Mobile placeholder: **Send your first
task**.

**Configured up front.** An **environment** (**Select environment** /
**Default environment**); "If you see the default environment, select it to
start without choosing a repository." Environment fields:
- **Install script** (deps and assets) and **Start skill** (launches and checks
  services), each marked **Configured**.
- **Environment variables**, **Secrets**, **Manage secrets**, **HTTP secrets**,
  **Network secret** with **Key** / **Value** / **Allowed domains** /
  **Applies to** (**All environments** / **Selected environments**) /
  **Add personal secrets** / **Save and start** / "Paste your .env or type a
  key".
- **Network access**: **Public internet access**, **Enable all public internet
  access**, **Enable package manager domains**, **Additional allowed domains**,
  **Limit Git access to selected repositories**, **Tailscale**.
- Actions: **Save**, **Save draft**, **Publish**, **Republish**, **Save
  environment**, **Save for future chats**, **Apply to this chat**,
  **Environment published**, **All changes saved**, **Reset cache**, **Set
  package versions**.
- Per task: repository, branch or commit SHA, `AGENTS.md`.

**Automatic.** "Each task has its own workspace." Automatic setup detects npm,
yarn, pnpm, pip, pipenv, poetry. Container caching, invalidated when the setup
script, maintenance script or environment variables change. Setup scripts run
with internet access; agent internet access is off by default.

**Session shape.** "**Review the work**" - "Inspect changed files and check
results, request follow-up changes, and commit or open a pull request when
you're ready." Follow-ups happen in the same chat.

**Long-running work.** **Persistent mode** (picker text **Persistent**); when
the app shows **Resting** it "uses no model tokens" before resuming itself.
**Goal mode**: "The progress row lets you pause, resume, edit, or clear the
goal." Desktop offers **Prevent sleep while running**. Scheduled tasks use an
RFC 5545 recurrence rule; sandbox modes are **read-only**, **workspace-write**,
**full access**; unattended runs prefer `approval_policy = "never"`.

**Connection.** A connected GitHub or GitLab account per user. The environment
picker shows **Create a cloud environment**, **All repositories**, **None
selected**, and a **Get started** button. Org workspaces use "Workspace
connections": "open Workspace connections > +. Choose the app" and give it a
nickname.

**Failure states.** Exact strings: **Failed to load repositories. Please ensure
you have connected your GitHub account.**; **No repositories are available to
this connection**; `repository_not_found_or_inaccessible`.

---

## 3. Cursor Cloud Agents (docs are served under docs.grok.com/build/agents-window/)

Note first: `cursor.com/docs/*` 308-redirects to
`docs.grok.com/build/agents-window/*`, and that documentation calls the product
**Grok Build** ("the Grok Build web app"). The GitHub mention handle is still
**@cursor**. Treat the labels below as the current live ones.

**Nav / surfaces.** The **Agents Window** (IDE), **Cloud** (desktop), the
**Grok Build web app** (web), **Grok Build for iOS and Android** (mobile),
**@Build** (Slack, Linear), **@cursor** (GitHub PR or issue), **@build**
(Bitbucket). **Automations** are saved workflows; **Projects** are persistent
cloud workspaces.

**Configured up front.** A **Cloud Agent environment**, three ways:
**Agent-driven setup (recommended)**, a saved snapshot, or a Dockerfile in
`.cursor/environment.json`. Fields: **Base install script**, **Install script**,
**Start script** (JSON keys `baseInstall`, `install`, `start`, `terminals`);
**Multi-repo environments** - "Select multiple repositories when you create the
environment"; **Repository dependencies** (`repositoryDependencies`);
**Clone settings** (**Shallow clone**, **Fetch tags**, **Branches**,
**Partial clone filter**, **Bundle URI**, **Extra args**); **Resource limits**;
**AGENTS.md** ("Cursor Cloud specific instructions"). Secrets live in the
**Secrets tab** or the dashboard's **Environment variables and secrets**, typed
**Environment Variable**, **Runtime Secret**, **Build Secret**, **HTTP
secrets**, plus **OIDC identity tokens**. Network: **Private networks**, **VPN
configuration**, outbound domain restrictions. Repository setup labels:
**Connect your repositories**, **New environment**, **Start agent**, **Set up
Environment**, **Start from scratch**.

**Automatic.** "Grok Build manages VM provisioning, isolation, snapshots,
startup, artifacts, and capacity for every Cloud Agent." "Builds prepare each
environment in the background so agents start with repositories and dependencies
ready." The agent clones the repo, works on a separate branch, pushes, opens a
PR.

**Session shape.** The **agent input** with **Cloud** as the mode label. The
sidebar shows agents on their own machines. Artifacts: **screenshots**,
**videos**, **log references**, a **walkthrough**; attached to the PR with
**Post artifacts to GitHub**. Labels **Open a PR**, **Pull request opened.**,
**Pull request creation failed.** The user can "take control of the agent's
remote desktop" and "Hand control back to the agent". Subscriptions:
**Automatically fix CI Failures**, **GitHub CI subscriptions**, and
**/subscribe** with **@cursor autofix on** / **@cursor autofix off**.

**Vocabulary and status.** The unit is the **agent**; a prepared machine is a
**Build** - "bootable snapshot of a prepared Cloud Agent environment" - and each
saved configuration is an **environment version**. Build types: **Recurring**,
**Configuration change**, **Manual**, **Agent-requested**. Build states:
**successful**, **failed**, **in-progress**, **skipped**, **active**, **draft**;
controls **Trigger build**, **Debug a build**, **Started**, **Completed**,
**Build mode**, **Update stale builds**, **Staleness threshold**, **Install
timeout**. Exact running/queued status badge wording: not found (prose only).

**Build lifecycle, verbatim sequence.** **Trigger**, **Prepare**, **Snapshot**,
**Activate**, **Start agents**; then Organization `baseInstall`, Team
`baseInstall`, Clone your repositories, Environment `baseInstall`, Environment
`install`, Save the snapshot.

**Self-hosted machines (closest thing to Stratum in the market).**
Vocabulary: **machine** ("Equipment you control, such as a laptop, VM, Mac
mini, or GPU server"), **worker** (the process on it), **pool** (a routing target
of shared workers; chats wait in the pool until a worker claims one),
**controller** (launches workers when there is no idle capacity). The agent loop
runs in the cloud; "terminal commands, file edits, browser actions, and other
tool calls execute on your machine". Registration: `curl
https://cursor.com/install -fsS | bash`, `cursor-agent --version`,
`cursor-agent login`, `cursor-agent worker start`, `cursor-agent worker start
--name "my-devbox"`, then pick the machine in the run-location menu at
`https://cursor.com/agents`. Admin toggles: **Allow personal machines**,
**Enable self-hosted machines**, **Require self-hosted and personal machines**,
**Secret sync**, **Allow VM sharing**.

**Automations.** "select a trigger, provide the prompt, enable optional tools,
choose the repository scope, then **Save and activate**." Tool choices include
**Send to Slack**, **Comment on Pull Request**, and MCP tools. Lists: **Mine**,
**Team**, **From Grok Build** (**Bugbot**, **Security Review**, **Vulnerability
Remediation**, **PR Routing & Approval**). Sharing: **Run as** (**Me** /
**Service account**), **Access** (**Private**, **Members can view**, **Members
can edit**), **Copy link**. Event triggers: **Draft opened**, **Pull request
opened**, **Pull request pushed**, **Pull request merged**, **Push to branch**,
**Comment added**, **CI completed**, **Issue comment**, **PR review comment**,
**PR review submitted**, **Review thread updated**, **Workflow run completed**.

**Projects.** Coordinator model, same shape as Claude's: it "plans the work,
delegates it to agents that write the code, and brings the finished work back to
you to check", running "as many in parallel as the work needs". Labels:
**New Project**, **Workspace**, **Model**, **Create Project**, **Connect
GitHub**, **Invite**, **Accept Invite**, **Copy link**, **Reset Share Link**,
**Remove**, **Leave Project**, **Listening**, **Chat with {name}'s agent**, the
**task board** ("the Project's list and board"), and shared project memory
called **Context**.

**No-repo start.** "**Start from scratch**", then **Origin** choices **Create
repo** / **Other** / **Create Origin repo**, with **Private** / **Internal**.

---

## 4. GitHub Copilot cloud agent

Full detail in `copilot-agent-ui.md`. Compact form:

**Vocabulary is exactly three terms**: **client** (the surface), **session** ("the
conversation and activity associated with agentic work"), **environment** ("the
place where the agent executes its work"). Task, thread, workspace and job are
not used.

**Entry.** Issue sidebar -> **Assignees** -> **Copilot** -> **Optional prompt**
(the prompt really is optional). Repo nav gains an **Agents** tab. Routes:
`github.com/copilot`, `github.com/copilot/agents` (`copilot.github.com` 301s to
the first).

**Up front.** Environment picker options are literally **Cloud** (default),
**Actions**, **Environments**. Custom agents are Markdown with YAML frontmatter
at `.github/agents/*.agent.md`: required `description`, optional `tools`,
`model`, `mcp-servers`. Precedence repo over org over enterprise ("the lowest
level configuration takes precedence"). Built-in agents: explore,
general-purpose, code-review, research, rubber-duck, security-review.

**Session.** **Overview** and **Files changed** tabs with session logs beside
them; the overview shows "progress, token usage, and session length". Controls:
**Stop session**, **More actions** -> **Archive session** -> **Yes, archive**,
**Continue in Copilot CLI**. Since Dec 15 2026 there is a live remote surface:
**Open workbench** -> **New workbench tab** -> **Terminal**, plus port
forwarding and a file browser, with "no one-hour limit on total running session
time" on the cloud sandbox.

**Human-in-the-loop is explicit, not automatic.** "Workflows do not automatically
run for Copilot pushes" - the user must click **Approve and run workflows**.
Agent PRs stay draft and the requester "cannot approve" their own PR.

**Failure.** "Based on the agent session logs, Copilot appears to be stuck".
Actions sessions "will time out after an hour". Retry = unassign the issue and
reassign it to Copilot.

**CLI auth.** `npm install -g @github/copilot`; `gh copilot` prompts install on
first use. `/login` with a GitHub account, a Microsoft Entra account, or a PAT
carrying the **Copilot Requests** permission.

---

## 5. Devin

**Nav / surfaces.** Main page with **Ask** vs **Agent** mode. Sessions collected
in the **Agent Command Center**. Devin Desktop: **Recent sessions**, **Recent
projects**, **View all**, **Go to sessions list**. Settings: **Settings >
Preferences**, **Settings > Connections**, **Settings > Playbooks** (now
migrated to **Customize > Skills**), **Customize > Plugins**, **Customize >
MCPs**. **Automations** is its own page.

**Configured up front.** Repository picker. Agent picker shows a tier, not a
model: **Lite**, **Normal**, **Ultra**, **Fusion**, **SWE-2 (research preview)**,
**SWE-2.1 (preview)**, **Free (powered by SWE-2)**; the tier can change
mid-session and applies to the next message. **@ mentions** dropdown: **@Repos**,
**@Files**, **@Macros**, **@Skills**, **@Secrets**, **@Sessions**. Playbook
attached before starting: levels **Organization**, **Enterprise**, **System**;
list fields **name**, **macro**, **creator**, **last-updated date**; creation
button **Create playbook**. Platform choice in settings, where each configured
machine label beginning `macos-`, `linux-` or `windows-` is a separate platform
option, and the standard machine configuration is named **Auto**.

**Session shape.** The chat shows the attached playbook with a grey background
after the session starts. An Ask-mode plan can be handed over with **Send to
Devin**. Devin Desktop's empty project offers **Open project**, **Clone
repository**, **Connect via SSH**; its home page has **Things to Try**.

**Managed Devins (multi-machine).** Devin "can split a large assignment into a
team of child sessions that execute concurrently, each in its own isolated VM".
The coordinator "spin up managed Devins", "Message child sessions", gets
automatic notification when a child completes or requests input, tracks each
child's ACU use, and can suspend or stop children. Exact lifecycle words:
**running**, **finishes**, **needs input**, **asleep**, **sleep**, **terminate**,
**archive**. Approval control: **Auto-approve child sessions** (Settings >
Preferences). Suggested prompt in the docs: "spin up a managed Devin for each
module".

**Automations.** Builder sections **Trigger**, **Conditions**, **Preflight
check**, **Action**. Preflight: **Add a preflight check before the agent runs**,
**LLM filter**, **Run a script**. Actions: **Start session**, **Message
session**, **Triage Devin**, **Email notification**. Limits: **Spend limit per
session**, **ACU limit per session**, **Rate limit**, **Enable queueing**,
**Concurrent runs**, **Queue depth**. Access: **Network policy**,
**Connections**, **Slack tools**. Run states: **succeeded**, **skipped**,
**failed**, **Queued**, **Blocked by a trigger policy**.

**Connection.** **Settings > Connections** for repo access and for starting
sessions from Slack or tickets; secrets and MCP under Customize. No API key to
paste - Devin is account-based.

---

## 6. Google Jules

Docs live at `jules.google/docs` (developers.google.com/jules only hosts the
API).

**Nav.** Docs sidebar: **Getting Started**, **Environment setup**, **Running
tasks**, **Scheduled tasks**, **Suggested tasks**, **Planning**, **Reviewing
code**, **Managing tasks and repos**, **Repo view**, **Errors and failures**,
**Usage and limits**, **Feedback and support**, **FAQ**, **Contact**.

**Configured up front.** "Click **Connect to GitHub account**", finish GitHub's
login, then select "all repositories or particular repositories". After that
Jules shows a repo selector, a **branch selector** pre-populated with the
repository's default branch, a **prompt input box**, optional environment setup
scripts, **Include AGENTS.md file**, and **Enabling notifications**.

**Primary button.** **Give me a plan**. Jules produces a plan before touching
code; the user reviews the step-by-step breakdown and assumptions and gives
feedback in the **chat box**. The approval action is **approve plan**. "If you
leave the page, the plan will eventually be auto-approved on a timer."

**Session shape.** An **activity feed** that updates as work advances, with
"Inline explanations of each change" and a **mini diff** preview, plus a **diff
editor** for all modified files. The completion panel shows **Files changed**,
**Total runtime**, **Lines of code added/changed/removed**, an option to
**Create branch**, and a **commit message**. "Jules appears as the commit
author"; the user opens the PR from the branch in GitHub.

**Mid-task controls.** A **pause** control. While stopped Jules does no work
and waits: the user may give another prompt, resume it, or remove the task.

**GitHub trigger.** The required issue label is **jules** (not case sensitive);
apply it via the **gear icon** beside **Labels**. Jules posts an automatic issue
comment and, when finished, supplies a pull-request link.

**Status vocabulary.** Exact running / needs-input / completed / failed badge
labels: not found in the docs.

---

## 7. Cline - dying (see `cline-roo.md`)

"Cline accounts, Cline credits, and ClinePass are winding down, and new account
sign-ups are closed." Dec 16 2026 sign-ups close; Jan 15 2027 credits end and
"the dashboard stop working"; Feb 12 2027 account data is deleted. "Cline Cloud
tasks are deprecated. You can't start new ones, and existing Cloud sessions no
longer appear in the apps."

**Nav.** IDE chat panel opened from the Activity Bar (VS Code, Cursor,
Windsurf) or JetBrains **Tool Windows**; command "Cline: Open In New Tab". Mode
toggle at the bottom reads **Plan** or **Act**. New task via the **/newtask**
slash command (no literal "New Task" button found). **Kanban** is a separate
browser board.

**Up front.** Provider + API key (OpenRouter, Vercel AI Gateway, Anthropic /
Claude Code, Bedrock via **API Keys** or **IAM Credentials**, local models);
"Use different models for Plan and Act"; auto-approve permissions; MCP servers.
Cloud Agents: "Open the **Agents** tab, pick a repository and branch, choose a
model, and describe what you want done."

**Automatic.** Each Cloud session gets its own sandbox with its own repo copy;
commits and pushes go to a `cline/` branch, never the default. "When a session
sits idle for 15 minutes, its sandbox pauses."

**Permissions.** A checkbox list ("Read project files", "Execute safe
commands", ...), plus YOLO Mode, which "disables all safety checks".

## 8. Roo Code - dead (see `cline-roo.md`)

Shut down May 15 2026: "we don't believe IDEs are the future of coding".
roocode.com now 301s to roomote.dev, a self-hosted cloud agent. Its surviving
value is the mode system (**Code**, **Debug**, **Ask**, **Architect**,
**Orchestrator**) and the auto-approve tiles.

---

## 9. Additional products (from `cline-roo.md`)

**Coder - the closest Stratum analogue in the market.** Self-hosted. Terraform
templates with typed, defaulted `coder_parameter` fields surfaced at **Create
workspace**. Coder Agents exposes **Plan first** / **Implement plan**, a
**Summary** tab, **Toggle overview**, and a model dropdown pre-selected by
last-used -> org default -> first available. **Agent Relay** runs a cloud agent's
tool calls inside an ephemeral self-hosted workspace built from a pool's mapped
template, then deletes it. The issue-to-PR flow is label-driven (**coder**) and
fully automatic: it opens a PR linked to the issue and notifies a human when
stuck. No PR link is surfaced inside Coder; review happens in GitHub.

**OpenHands.** The machine is a **backend**: display name plus host URL plus a
masked API key. The unit of work is a **conversation**. The **Agent and Model**
picker includes **Workspace**, **Environment**, **Reasoning Effort**. Also no
in-product PR link; the result is pushed to GitHub.

---

## 10. Cross-cutting answers

### 10.1 How each product makes a first-time user productive

| Product | Mechanism |
| --- | --- |
| Claude Code | Auto-creates the **Default** environment at onboarding; **Create your first cloud environment** -> **Create & finish**; GitHub App authorized "during web onboarding"; optional bundled repo upload for people with no GitHub |
| Codex Cloud | A default environment exists, so "select it to start without choosing a repository"; **Start a new task** -> **Choose project** -> **Send your first task**; **Save and start** |
| Cursor | **Agent-driven setup (recommended)** - the agent writes its own environment; **Start from scratch** for no repo; **New environment** |
| Copilot | **Assignees** -> **Copilot** -> **Optional prompt** - you can assign an issue with no prompt at all; **Environment: Cloud** is the default so no environment choice is forced |
| Devin | **Ask** vs **Agent** split so a first action can be a question, not a build; agent tier picker; first-run page supplies prompt ideas; Devin Desktop has **Things to Try** |
| Jules | **Give me a plan** - a plan is a safe first deliverable; **Suggested tasks**; **Include AGENTS.md file** |
| Cline | Provider picker with local models; **Plan** mode is the safe default |
| Coder | Template **parameters** with defaults = a one-click **Create workspace** |
| OpenHands | **backend** with display name, host URL and masked key |

Pattern for Stratum: every product ships a zero-configuration default
(Claude's **Default** environment, Codex's default environment, Copilot's
**Cloud** environment) so the first run never asks "which machine?".

### 10.2 How they hide infrastructure, with exact word pairs

Nobody says "VM" in the interface.

- Claude: **cloud session** (not job), **cloud environment** (not container or
  image), **thread** (a worker), **project** (a coordinator). "Isolated virtual
  machine" appears only in docs prose.
- Codex: **environment** -> published **environment**; **workspace** = the
  per-task working copy ("Each task has its own workspace"); **Cloud** = the
  execution mode; **task** / **cloud thread**. **container** appears only in
  docs ("Container caching").
- Cursor: **Cloud Agent** (the agent), **environment** (the recipe), **Build**
  ("bootable snapshot of a prepared Cloud Agent environment"), **environment
  version**, and for self-hosted **machine** / **worker** / **pool** /
  **controller**. **VM** is used in prose only.
- Copilot: **client**, **session**, **environment**; "environment" covers Cloud,
  Actions and self-hosted runners.
- Devin: **Agent**, **Ask**, **sessions**, **machine** (only in settings, where
  the labels are `macos-`/`linux-`/`windows-`/`Auto`).
- Jules: no machine word at all. **task**, **activity feed**, **branch**,
  **diff editor**.
- Cline: **sandbox** (one per session).
- Coder: **workspace**, **template**, **parameters**, **pool**, **agent task**.
- OpenHands: **backend**, **conversation**, **workspace**.

Recommendation for Stratum: keep "machine" as the user word only where the user
really owns the box (self-hosted), and use **environment** / **profile** for the
recipe and **session** / **run** for the unit of work.

### 10.3 How each product expresses "this needs a credential from you"

- **Claude Code.** Two credentials, two surfaces. Code access: "Cloud sessions
  need access to your GitHub repositories"; the GitHub App is authorized "during
  web onboarding"; alternatives are a git remote or the `/web-setup` CLI path.
  Secrets: a dedicated **Network secrets** row on the environment, **Add
  secret**, then **Allowed websites** and **Custom headers** (**Header name**,
  **Prefix**, **Value**), default **Secret type** **Bearer**. The
  environment-variable field warns "don't add secrets or credentials" and stores
  values in plaintext - an open feature request asks for an encrypted store.
  Anthropic shipped "API credentials", an agent proxy that injects auth headers,
  for Pro/Max personal accounts only.
- **Codex Cloud.** Connected GitHub or GitLab account, per user. Credentials live
  on the environment: **Manage secrets** -> **Add personal secrets** -> "Paste
  your .env or type a key", with **Allowed domains** and **Applies to** (**All
  environments** / **Selected environments**). Network scope is separate:
  **Limit Git access to selected repositories**, **Enable package manager
  domains**, **Additional allowed domains**.
- **Cursor.** "Connect your repositories" (GitHub, GitLab, Azure DevOps
  Services, Bitbucket Cloud) - the provider list lives in the agent doc, not the
  setup doc. Secrets via the **Secrets tab** or **Environment variables and
  secrets**, with typed kinds that make the blast radius explicit: **Environment
  Variable** (visible to the agent), **Runtime Secret** (redacted from tool
  calls, transcript, commits and commit messages, replaced with `[REDACTED]`,
  but still visible over the Terminal), **Build Secret** (build time only),
  **HTTP secrets**. Self-hosted auth: `cursor-agent login` (browser), **Use an
  API key**, **Use a user-scoped token**, plus **Mint identity tokens**.
- **Copilot.** GitHub account + PAT with the **Copilot Requests** permission for
  the CLI; repo scope for the cloud agent.
- **Devin.** **Settings > Connections** for repo access; **Secrets** and
  **Network policy** separately. No API key to paste - account-based.
- **Jules.** **Connect to GitHub account** -> GitHub login -> "all repositories
  or particular repositories". Nothing else is required; environment setup
  scripts are optional.
- **Cline.** BYOK provider key, with an explicit per-mode override.
- **Coder.** Nothing to install; the credential is a Terraform provider, not a
  UI field.
- **OpenHands.** The **backend** row takes display name + host URL + masked API
  key.

Cross-cutting lesson for Stratum: the credential step is always either (a) an
app-install authorize screen with a repo scope, or (b) a dedicated typed secret
row inside the environment, never a free-text key field in the task composer.
Two products separate secret *kinds* by when they are exposed (Cursor) or by who
can write them (Claude's personal vs shared environment).

### 10.4 Real onboarding complaints

**Connection is where onboarding fails, and it fails silently.**
- Codex: "Failed to load repositories. Please ensure you have connected your
  GitHub account."; "No repositories are available to this connection" even
  after authorizing all repositories (the picker is empty and **Get started**
  is disabled); `repository_not_found_or_inaccessible` when two GitHub accounts
  are connected (fixed by disconnecting the other).
- Cursor: an infinite OAuth loop - the popup says "Github has granted access to
  the repo, now re-configuring the cloud environment" and the spinner runs
  forever. Root causes found by support: the GitHub App was linked to a
  different Cursor account than the IDE; and after a GitHub account rename the
  IDE still requested the old username while the dashboard showed the new one.
  Pushes still worked, so nothing looked broken.
- Claude Code: `claude --cloud` silently produced a bundled, repo-less session
  even with `/web-setup` completed; debug line "[teleport] phase: bundle-upload
  (reason: github_preflight_failed)". Pushes then failed with `403 "..."is not
  in this session's authorized repository set"`.

**No live state, so "working" and "stuck" look the same.**
- Codex Cloud: no command stream, process status, tool-call or retry
  visibility; only a final diff, no live file-by-file view; backgrounded
  processes got orphaned with no way to check whether they were alive; contexts
  opaque (a case hit "34.6 million tokens" via repeated polling); environments
  "appeared to be recreated or reinitialized more often than expected"; tasks
  ran 21+ minutes before "a cybersecurity block terminated it"; no model or
  reasoning-effort selector; no task queue with dependency states; no history
  filtering or search; mobile tasks edit files but show "no visible diff" and no
  **Create PR** action.
- Copilot: the agent "stays in the 'copilot is done' state" while the real
  state is "username requested changes".
- Devin: a child session that "needs input" is a state the user must poll for.

**Setup scripts and budgets.**
- Claude Code: a setup script over the cache budget makes new sessions hang or
  time out during setup; "Session creation failed" when no VM can be allocated;
  the documented cache invalidation rules (setup script, maintenance script,
  environment variables) mean a secret rotation silently invalidates caches.
- Cursor: "agents keep starting from the last successful Build until a new one
  succeeds", plus "Failed to parse environment.json" and "agent can't start
  cleanly"; **Install timeout** is a shared, single knob.

**Secrets are the second-biggest complaint.**
- Claude Code: the environment variable field explicitly warns "don't add
  secrets or credentials" and stores values in plaintext readable by anyone who
  can edit the environment; users still need private registries (npm, PyPI,
  Cargo, pip, Go modules), Stripe/AWS/database keys and Bearer tokens for HTTP
  MCP servers.
- Cursor: Runtime Secrets are "still visible to users interacting with the
  agent's environment via the Terminal".
- Cline: auto-approve does not cover MCP tool calls.
- Copilot: the requester "cannot approve" their own agent PR, so a second
  human is always required.

**Dead ends.** Cline Cloud tasks are deprecated and Cline itself is winding
down; Roo Code is shut down and its domain redirects; Jules has no explicit
status labels and auto-approves plans on a timer, so long unattended runs can
diverge from what the user meant. Jules-specific complaints circulate on Reddit
(thread titles such as "Jules creates unusable, buggy...") but reddit.com could
not be fetched from this environment, so only the title is on record, not the
thread.

**What nobody complains about, which is worth copying:** the default
environment / default template, the per-task isolated workspace, and the fact
that results land in GitHub as a PR rather than inside the product. Every
surviving product pushes the artifact to GitHub; only the strongest ones
(Copilot, Cursor, Claude) also show the diff in-product.

---

## URLs used

Fetched by this research pass:

- https://code.claude.com/docs/en/claude-code-on-the-web - cloud sessions, GitHub auth, review changes, auto-fix, troubleshooting
- https://code.claude.com/docs/en/web-quickstart - browser flow, connect GitHub, review and iterate
- https://code.claude.com/docs/en/cloud-environments - Default environment, access levels, setup script, network secrets
- https://code.claude.com/docs/en/claude-projects - coordinator, threads, Overview states
- https://code.claude.com/docs/en/routines - scheduled tasks, triggers
- https://code.claude.com/docs/llms.txt - Claude Code doc index
- https://learn.chatgpt.com/docs/cloud - Codex Cloud entry, review the work
- https://learn.chatgpt.com/docs/cloud.md - Codex Cloud markdown source
- https://learn.chatgpt.com/docs/environments/cloud-environments - environment fields, publish, secrets, network
- https://learn.chatgpt.com/docs/environments/cloud-environment - legacy Codex environment page
- https://learn.chatgpt.com/docs/long-running-work.md - Persistent mode, Resting, Goal mode
- https://learn.chatgpt.com/docs/automations.md - scheduled tasks, sandbox modes
- https://learn.chatgpt.com/docs/enterprise/chatgpt-work-overview.md - Work Cloud vs Work Local
- https://learn.chatgpt.com/docs/enterprise/shared-connections.md - Workspace connections
- https://learn.chatgpt.com/docs/github-action.md - Codex GitHub Action vocabulary
- https://learn.chatgpt.com/docs/changelog - Command Center, Cloud tasks, spending warnings
- https://learn.chatgpt.com/docs/llms.txt - ChatGPT docs index
- https://help.openai.com/en/articles/20001545-using-codex-cloud - published environment workflow, troubleshooting
- https://docs.grok.com/build/agents-window/cloud-agent - Cloud Agents overview, providers, artifacts
- https://docs.grok.com/build/agents-window/cloud-agent/setup - environment setup fields, scripts, clone settings
- https://docs.grok.com/build/agents-window/cloud-agent/capabilities - artifacts, PR labels, MCP, subscriptions
- https://docs.grok.com/build/agents-window/cloud-agent/security-network - secret types, redaction, network policy
- https://docs.grok.com/build/agents-window/cloud-agent/builds - Build lifecycle, statuses, timeouts
- https://docs.grok.com/build/agents-window/cloud-agent/self-hosted - machine, worker, pool, controller
- https://docs.grok.com/build/agents-window/cloud-agent/self-hosted/my-machines - machine registration CLI
- https://docs.grok.com/build/agents-window/cloud-agent/automations - triggers, Save and activate, sharing
- https://docs.grok.com/build/agents-window/agent/projects - coordinator, task board, Context
- https://docs.grok.com/build/agents-window/help/ai-features/background-agents - Cloud agent entry points
- https://docs.devin.ai/get-started/first-run - Ask vs Agent, repo/agent pickers, @ mentions, prompt ideas
- https://docs.devin.ai/desktop/getting-started.md - Devin Desktop labels, Things to Try, Command Center
- https://docs.devin.ai/product-guides/using-playbooks - Playbook levels and fields
- https://docs.devin.ai/product-guides/automations - automation builder fields
- https://docs.devin.ai/work-with-devin/advanced-capabilities - Managed Devins, child session states
- https://jules.google/docs - connect GitHub, Give me a plan
- https://jules.google/docs/running-tasks - activity feed, diff, Create branch
- https://jules.google/docs/review-plan - approve plan, feedback loop
- https://github.com/anthropics/claude-code/issues/81776 - cloud falls back to bundled session
- https://github.com/anthropics/claude-code/issues/32733 - no secure secrets injection
- https://github.com/openai/codex/issues/51280 - No repositories available to this connection
- https://github.com/openai/codex/issues/41807 - mobile task missing diff and Create PR
- https://community.openai.com/t/codex-cloud-web-has-compounding-reliability-observability-and-workflow-problems-that-make-long-running-tasks-difficult-to-trust/1397259 - real Codex Cloud complaints
- https://forum.cursor.com/t/cant-make-use-of-the-cloud-agents/164247 - Cursor OAuth loop, stale GitHub link
- https://news.ycombinator.com/item?id=45647166 - Claude Code vs Codex complaints

Fetched by the sibling files (see `copilot-agent-ui.md` and `cline-roo.md` for
their full lists):

- https://docs.github.com/en/copilot/concepts/about-assigning-tasks-to-copilot - client/session/environment
- https://docs.github.com/en/copilot/how-tos/copilot-on-github/use-copilot-agents/kick-off-a-task - assign flow labels
- https://docs.github.com/en/copilot/how-tos/copilot-on-github/use-copilot-agents/manage-and-track-agents - session view tabs
- https://docs.github.com/en/copilot/concepts/agents/cloud-agent/risks-and-mitigations - draft PR, workflow approval
- https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/troubleshoot-cloud-agent - stuck states, timeouts
- https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud - workbench terminal
- https://docs.cline.bot/joining-replit.md - Cline wind-down timeline
- https://docs.cline.bot/usage/cloud-agents.md - Cline Cloud Agents flow
- https://docs.cline.bot/features/auto-approve.md - Cline permissions, YOLO mode
- https://coder.com/docs/templates/parameters - Coder parameters, Create workspace
- https://coder.com/docs/coder-agents - Plan first, Summary tab, model picker
- https://coder.com/docs/agent-relay - Agent Relay ephemeral workspaces
- https://docs.openhands.dev/openhands/usage/agent-canvas/conversations.md - OpenHands backend and conversation model
