# GitHub Cloud Coding Agent UX Research

Primary sources only: docs.github.com, blog.github.com (changelog + AI/ML), githubnext.com, github.com. Researched 2026-12-23.

## 0. Naming drift (read this first)

Current docs use **"Copilot cloud agent"** in URL paths (`/copilot/concepts/agents/cloud-agent/`, `/use-copilot-agents/cloud-agent/`) and the changelog's Dec 2026 entries say "cloud agent", "cloud session". Older pages and the June 2025 blog still say **"Copilot coding agent"**. Both are live; the dashboard changelog still says "Copilot coding agent". **"Mission Control"** is a *changelog/blog title*, not a UI label -- except after Oct 28 2026, where it is used as a proper noun: "Local devices can be registered via GitHub Mission Control as an environment in Copilot CLI or VS Code". **"Copilot Missions"**: not found.

Core vocabulary in current docs is three terms: **client** (the surface: github.com, GitHub Mobile, Copilot app, CLI, VS Code), **session** ("the conversation and activity associated with agentic work"), **environment** ("the place where the agent executes its work"). Also used: task, agent, PR, diff, check, step, run, job, environment, project, workspace (not used), thread (not used), automation, snapshot, session log.

## 1. Copilot cloud agent (issue -> PR)

**Nav / surfaces.** Repo nav gains an **"Agents"** tab (Jan 26 2026 changelog). `github.com/copilot/` is the Copilot home page; `copilot.github.com` 301s there. `github.com/copilot/agents` is the agents view. Repo panel controls: "Attach", "Mode", "Tool permissions", "Models", "Environment", "Send message", "Task", "Send now", "Start task", "Create an agent", "View all sessions". Chat commands: "/task", "/agent", "/create-canvas". Session list is "Recent sessions" normally, **"Agent sessions"** under the new dashboard.

**Configured up front.** Issue sidebar -> **"Assignees"** -> **"Copilot"** -> **"Optional prompt"** field. Then: repository dropdown (inside the prompt field), base branch dropdown, agent dropdown (Copilot icon) for custom agents, model dropdown + reasoning level, and **"Environment"** selector: **"Cloud"** ("Run in a GitHub-hosted cloud sandbox."), **"Actions"** ("Run in an GitHub Actions-based environment."), **"Environments"** (remote environments).

**Custom agent profiles** are Markdown + YAML frontmatter. Paths: `.github/agents/<name>.agent.md` (repo), root `agents/` (org), `.github-private` (enterprise). Frontmatter keys: `name`, `description` (required), `target`, `tools`, `model`, `disable-model-invocation`, `user-invocable`, `infer` (Retired), `mcp-servers`, `metadata`. Omit `tools` = all tools; `tools: ["*"]` = all. Prompt body max 30,000 chars. Precedence: repo > org > enterprise ("the lowest level configuration takes precedence"). Built-in agents: explore, general-purpose, code-review, research, rubber-duck, security-review.

**Environment customization**: `.github/workflows/copilot-setup-steps.yml` on the default branch, must contain a single `copilot-setup-steps` job; allowed keys `steps`, `permissions`, `runs-on`, `services`, `snapshot`, `timeout-minutes` (max **59**). Self-hosted/Windows runners, `lfs: true`, proxy env vars, host allowlist.

**Custom instructions**: `.github/copilot-instructions.md` (referenced in the CLI `--allow-tool='read, write(.github/copilot-instructions.md)'` example) and AGENTS.md are the named files. Copilot app settings -> **"Sessions"** -> **"Instructions"** -> **"App instructions"**; Settings -> **"Repositories"** -> **"Instructions"**.

**Tool permissions**: cloud sandbox sessions default to "interactive mode with assisted tool approvals"; an "allow-all" mode can be enabled. CLI modes: `/permissions assisted | manual | show | allow-all`, `/yolo`, `--allow-all-tools`, `--reset-allowed-tools`, `--allow-tool=<tool>`, `--deny-tool=<tool>`. "Deny rules always take precedence over allow rules."

**Automatic.** Provisioning the sandbox/runner; installing deps via setup steps; creating a `copilot/` branch; pushing commits ("Copilot cloud agent can only perform simple push operations. It cannot directly run `git push`"); opening **one draft PR per task** ("Draft pull requests created by Copilot cloud agent must be reviewed and merged by a human"); adding an eyes reaction to the issue; a **"Copilot has started work"** timeline event; assigning you as reviewer; responding to `@copilot` mentions in PR comments (write-access users only, ignored on merged/closed PRs); answering "as soon as its current tool call completes".

**CI is NOT automatic**: "Workflows do not automatically run for Copilot pushes." You must select **"Approve and run workflows"**. Other PR-side buttons: **"Fix with Copilot"**, **"Add to batch"**, **"Manage batch"**, **"Fix and commit"**, **"Fix and open pull request"**.

**Session view.** Task view tabs **"Overview"** and **"Files changed"**, with the session log beside them. Session logs (redesigned Jan 2026): grouped tool calls, inline previews, expandable diff views, per-tool icons, bash commands revealed. Overview shows **"progress, token usage, and session length"**. Modes in the Copilot app: **"Interactive"**, **"Plan"**, **"Autopilot"**. Steering = type in "the prompt box below the session log" + Enter. Termination = **"Stop session"** in the session log viewer (keeps pushed commits). Archive = **"More actions"** -> **"Archive session"** -> confirm **"Yes, archive"** (archivable, not deletable). **"Continue in Copilot CLI"** gives a command to copy and paste into a terminal. Dec 15 2026 added a workbench: **"Open workbench"** -> **"New workbench tab"** -> **"Terminal"**; in the Copilot app **"Toggle panel"** -> **"Terminal"**; "Ask Copilot to open a port" for port forwarding; plus a file browser. Also **"Toggle panel"**/**"Terminal"**, "GitHub Copilot now supports computer use in cloud sessions" (Dec 15 2026).

**PR surfacing**: quick links from the task list open the associated PR; "Files changed" tab; dashboard action "open a pull request in 'Copilot Chat'"; Mobile "New agent session" from a PR. The requester **cannot approve** their own agent PR ("Prevents the user who asked Copilot cloud agent to create a pull request from approving it"); one extra approval is required before merge. **Agent Merge** (Oct + Dec 2026) watches PRs and applies review fixes.

**Connection / authorization.** "The feature is enabled by default for eligible members, subject to enterprise and organization policies." One umbrella policy named **"Copilot in the cloud"** replaced the separate policies for chatting on GitHub.com, GitHub Mobile, and assigning work. Enterprise settings live in the **"AI controls"** tab; orgs use **"Repository access"**. Sessions scoped to one org; SSO required to access session data. Secrets: `COPILOT_TAILSCALE_AUTH_KEY` (secret type **"Agents secret"**), controlled by **"Tailscale grants"**.

**Failure / stuck.** Actions-based session: **59 minutes** max ("This limit cannot be extended or bypassed"); the cloud sandbox has **"no one-hour limit on total running session time"**. Stuck session on Actions "will time out after an hour". Retry = "unassigning the issue and then reassigning it to Copilot". If it ignores a PR comment, repeat the comment. Enterprise Managed User error: **"GitHub Actions are not available for your repository."** Rate limits: "Rate limits are temporary. Often, waiting a short period and trying again resolves the issue." Quotas are an "allowance of AI credits". **Concurrent session limit: not found.** Data retention: Actions sessions 28 days; cloud sandbox for the life of the account.

**Empty state / onboarding**: **"Get started with agents"** suggested prompts; Copilot home page **"Pick up where you left off."** + **"View all"**; Copilot app sidebar **"New"** -> "Start a new agent session."

## 2. Copilot Workspace - SUNSET

Primary source (gh.io/copilot-workspace-sunset -> GitHub gist by idan): "**On May 30th 2025 we will be concluding the technical preview of Copilot Workspace.**" After that, users cannot create Workspaces or access existing ones; "Any pull requests you created with Copilot Workspace are unaffected." Replacements named: VS Code Edit Mode, VS Code Agent Mode, and the newly announced Copilot Coding Agent (explicitly "not exact equivalents"). githubnext.com/projects/copilot-workspace-sunset returns 404.

## 3. Mission Control / agents tab / automations / app

**"A mission control to assign, steer, and track Copilot coding agent tasks"** (Oct 28 2025 changelog): tabs **"Overview"** and **"Files changed"**, session logs beside them, chat input + comment-in-Files-changed for steering, route `github.com/copilot`, chat command "/task", entry point "GitHub Mobile agents task page". Task list = "a glanceable task-status display", quick switching, immediate entry into tasks awaiting user input, direct nav to the PR.

**Copilot app sidebar** (exact): **New** ("Start a new agent session."), **Pull requests**, **Issues**, **Automations** ("Saved agent tasks that run on a schedule or on demand."), **Customize** ("Discover and manage plugins, skills, MCP servers, and canvases."), **Search**, **Projects**, **Sessions**, **Chats** ("General conversations that do not require a dedicated branch or workspace."). Customize page: **"Installed"**, **"MCP"**, **"Canvas"**, **"Browse page"**, buttons **"Install"** and **"Connect"**, badge **"Verified"**.

**Automations** (Jun + Dec 2026 changelogs). github.com: Agents tab -> **"Automations"** -> **"Create new"**. Copilot app: **"Automations"** -> **"New automation"**, checkbox **"Run as cloud automation"**. Docs form: **"Create automation"** -> **"Create with agent"** or **"Create manually"**. Fields: **name**, **Type** ("Personal"/"Shared"), **triggers**, **prompt**, **tools** (+ **"Suggest tools"**), **model**, **reasoning level**. Trigger scope controls: "Anything in this repository", "Only this issue"; "Can be triggered by" -> "Anyone except Copilot in the cloud" / "Anyone"; "Ignore events triggered by users without write access to this repository"; trigger "Manual". Trigger kinds: hourly/daily/weekly, new issue created, PR created or updated. Dec 15 2026 added tools **"Read issue artifacts"**, **"Write issue artifacts"**, **"Read PR artifacts"**, **"Write PR artifacts"**, **"Change branch"**; sharing via **"Copy"** / **"Share"**. Each automation is scoped to one repository. Token usage "billed to the user who created the automation".

**Oct 28 2026 "connected Copilot cloud experience"**: "It's the same session the whole way, and every surface shows the same session list." Surfaces: github.com, GitHub Mobile, Copilot CLI, Copilot app, VS Code, Slack, Microsoft Teams. Mobile: **"New agent session"**. Web: **(+)** menu, **@** mentions, "Copilot Spaces". Snapshots resume a session from any surface. Local devices registerable as an environment via `copilot-cli --environment-host`. "Connectors" tab shows installed MCP servers.

**New dashboard** (Oct 1 2026, now default): **"Feed"** tab, sections for agent sessions, issues, pull requests, each filterable, max **12 items** per list. Personal dashboard sections: "Recent activity", "Top repositories", "Feed activity", "Agent sessions" -> "View all".

**Third-party agents**: repo **"Agents"** tab lists **"Anthropic Claude"** and **"OpenAI Codex"**; config labels **"Allow Claude coding agent"** and **"Allow Codex coding agent"** (GitHub Apps `anthropic code agent`, `openai code agent`).

## 4. Copilot Chat / copilot.github.com

`copilot.github.com` **301s to github.com/copilot/**. Copilot Chat on github.com can start a cloud session and open a PR from the prompt; the dashboard action is "open a pull request in 'Copilot Chat'". Chat context can include "All repositories, owned by you or by an organization", "A specific file, issue, pull request", "A specific repository and branch", "A space". Copilot code review is a separate surface ("use-copilot-code-review").

## 5. Copilot CLI

Install (docs): `npm install -g @github/copilot` (Node.js 22+), `brew install --cask copilot-cli`, `winget install GitHub.Copilot`, `curl -fsSL https://gh.io/copilot-install | bash`. As a gh extension: **"gh copilot" prompts installation on first use** -- `gh extension install github/gh-copilot` is **not** the documented command any more (Jan 21 2026 changelog). Auth: **"/login"** -> GitHub account, Microsoft Entra account, or fine-grained PAT with the **"Copilot Requests"** permission. Requirement: "An active GitHub Copilot subscription". Session resume: the **"Sessions"** tab or `/resume`. CLI **"Sessions"** tab mirrors the web session list.

## 6. Real user complaints (anecdotal, non-primary)

- GitHub community discussion #170003 (Aug 16 2025): agent mode "stays in the 'copilot is done' state while the last status is 'username requested changes'" -- a "known regression"; `@copilot` in PR comments "is typically ignored"; workaround is to mention @copilot manually or continue in Chat.
- Reddit r/GithubCopilot (titles only, Reddit blocked to fetch): "Copilot Pro Users Left Behind: Low Quota, Broken Agent, and No Affordable Upgrade", "I haven't been rate limited today, have you?", "Coding Beauty: GitHub's new Copilot coding agent is absolutely incredible".
- dev.to (2026): "AI agents open pull requests faster than we review them. A setup that keeps the queue moving" -- PR review queue backlog.
- devactivity: "Copilot Agent Mode Rate Limits Hinder Engineering Performance".
- docs.github.com/en/copilot/concepts/agents/cloud-agent/risks-and-mitigations states **no concurrency limit**.

## URLs used

- https://docs.github.com/en/copilot/how-tos/copilot-on-github/use-copilot-agents/kick-off-a-task - assign flow, field labels
- https://docs.github.com/en/copilot/concepts/about-assigning-tasks-to-copilot - client/session/environment, 59-min limit
- https://docs.github.com/en/copilot/concepts/customizations/custom-agents - agent profile concept
- https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/use-cloud-agent-on-github - panel labels, buttons
- https://docs.github.com/en/copilot/how-tos/github-copilot-app/customize-github-copilot-app - Customize tab, settings
- https://docs.github.com/en/copilot/reference/custom-agents-configuration - frontmatter keys, precedence
- https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/create-custom-agents - agent file paths
- https://docs.github.com/en/copilot/how-tos/copilot-on-github/use-copilot-agents/manage-and-track-agents - session log, Stop session, Archive
- https://docs.github.com/en/copilot/how-tos/github-copilot-app/agent-sessions - Sessions/Chats, Interactive/Plan/Autopilot
- https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/troubleshoot-cloud-agent - failure headings, timeouts
- https://docs.github.com/en/copilot/concepts/agent-capabilities/about-agents/about-third-party-coding-agents - Claude/Codex agents
- https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli - CLI install, auth
- https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/allowing-tools - /permissions, --allow-tool
- https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/customize-the-agent-environment - setup steps workflow
- https://docs.github.com/en/copilot/using-github-copilot/coding-agent/enabling-copilot-coding-agent - policies, AI controls
- https://docs.github.com/en/copilot/concepts/agents/cloud-agent/risks-and-mitigations - PR approval rules
- https://docs.github.com/en/copilot/how-tos/agents/copilot-coding-agent/asking-copilot-to-create-a-pull-request - PR entry points
- https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/create-automations - automation form fields
- https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-on-github - clients, session context
- https://docs.github.com/en/copilot/get-started/quickstart-copilot-app - app sidebar labels
- https://docs.github.com/en/account-and-profile/reference/personal-dashboard - dashboard sections
- https://docs.github.com/en/copilot/concepts/billing-and-usage/individuals/usage-limits - AI credits, rate limits
- https://blog.github.com/changelog/2026-01-26-introducing-the-agents-tab-in-your-repository - Agents tab, Continue in Copilot CLI
- https://blog.github.com/changelog/2025-10-28-a-mission-control-to-assign-steer-and-track-copilot-coding-agent-tasks - Overview/Files changed
- https://blog.github.com/changelog/2026-10-01-new-dashboard-experience-now-the-default - Feed tab
- https://blog.github.com/changelog/2026-06-02-schedule-and-automate-tasks-with-copilot-cloud-agent - Automations
- https://blog.github.com/changelog/2026-12-15-copilot-automations-easier-sharing-and-new-tools - new tools, Copy/Share
- https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud - workbench, terminal
- https://blog.github.com/changelog/2026-10-28-work-from-anywhere-with-a-new-connected-copilot-cloud-experience - connected sessions, Mission Control
- https://blog.github.com/changelog/2026-01-21-install-and-use-github-copilot-cli-directly-from-the-github-cli - gh copilot
- https://blog.github.com/ai-and-ml/github-copilot/how-to-orchestrate-agents-using-mission-control - orchestrate guide
- https://blog.github.com/developer-skills/github/less-todo-more-done-the-difference-between-coding-agent-and-agent-mode-in-github-copilot - coding agent vs agent mode
- https://gist.github.com/idan/15f101b8ff4be8bebe17147c08995363 - Workspace sunset May 30 2025
- https://github.com/orgs/community/discussions/170003 - agent mode review feedback regression
