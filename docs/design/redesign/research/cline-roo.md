# Comparative UX research: IDE-extension coding agents and cloud agent products

Slice for the Stratum UI redesign. Researched 2026-12-23, primary sources only (official docs, official blogs, official repos). Exact labels quoted; unverified labels marked "not found". Cline and Roo Code both changed in 2026 - read the status lines before treating either UI as a live reference.

## 1. Cline (cline.bot) - IDE extension

**Status (2026-12-23): joining Replit.** "Cline accounts, Cline credits, and ClinePass are winding down, and new account sign-ups are closed." Dec 16 2026 sign-ups close; Jan 15 2027 credits/ClinePass end and "the dashboard stop working"; by Feb 12 2027 account data is deleted. "Cline Cloud tasks are deprecated. You can't start new ones, and existing Cloud sessions no longer appear in the apps." Stays Apache 2.0 with any provider. Refunds: `https://app.cline.bot/refund-request`.

- **Nav/top level:** chat panel (text input, chat area, settings gear) in the Activity Bar (VS Code, Cursor, Windsurf) or JetBrains "Tool Windows"; command "Cline: Open In New Tab". Mode toggle sits at the bottom and displays "Plan" or "Act". New task via the "/newtask" slash command; no literal "New Task" button was found. Kanban is a separate board: `npx kanban` from a repo root.
- **Up front:** provider + API key (OpenRouter, Vercel AI Gateway, Anthropic/Claude Code, AWS Bedrock "API Keys" or "IAM Credentials", local models); optional separate Plan/Act models via "Use different models for Plan and Act"; auto-approve permissions; MCP servers; rules, skills, connectors. Cloud Agents: "Open the Agents tab, pick a repository and branch, choose a model, and describe what you want done."
- **Automatic:** each Cloud session gets its own sandbox with its own repo copy; commits and pushes go to a `cline/` branch, never the default branch. "When a session sits idle for 15 minutes, its sandbox pauses. Open the session again and it picks up where it left off, with the workspace intact." Kanban cards get "an isolated git worktree + terminal".
- **Session/primary button:** transcript with tool-call cards, a diff view, and a terminal TUI. Kanban card shows the "latest message or tool call"; clicking it opens its "TUI" plus a diff of worktree changes against the base branch. Primary actions: the play button, "Commit", "Open PR". Modes "Plan mode" / "Act mode" - switching preserves the conversation, then the agent edits files, runs commands, and executes the plan. "/deep-planning" starts an extended planning session.
- **Vocabulary:** task, session, plan, mode, diff, PR, checkpoint, worktree, subagent, tool. Cloud status values: "working, done, or waiting on you". Subagents use the `spawn_agent` tool ("Runs with a separate context window", can create further subagents, receives no MCP tools).
- **PR surfacing:** no PR UI. Cloud agent "commits to its own branch during work"; the user must "ask it to open a pull request, then review and merge it on GitHub like any other PR." Kanban has an explicit "Open PR" button.
- **Live/remote:** Cloud sidebar "shows every session and its status". Kanban remote access is manual SSH: `ssh -L 3484:localhost:3484 user@remote-hostname` (add `-i /path/to/key.pem`), then open `http://localhost:3484`; bind with `KANBAN_RUNTIME_HOST=0.0.0.0 cline`. Kanban inline diff comments are "sent back to the agent as feedback"; each card has a "resume ID".
- **Auth:** BYOK - Desktop "Settings > Provider > BYOK", CLI `cline auth -p openrouter -k KEY -m openrouter/free`; Cloud Agents need a GitHub connect scoped to chosen repos; Kanban remote needs an SSH key.
- **Failure/stuck:** "If Cline's cloud is at capacity, you'll see a message asking you to try again shortly." Limits: "up to 10 Cloud Agent sessions running at once and start up to 50 new sessions per day." Cloud sessions do not load "Rules," "skills," "MCP servers," and "connectors". YOLO mode "disables all safety checks" and presents "No confirmation dialogs."
- **Empty/onboarding:** provider-first ("Connect an LLM Provider", "Pick a model", "Send a message"). Cloud entry point is a "Start a Cloud Agent" card -> `https://app.cline.bot/agents`.
- **Exact fields:** Auto-approve permissions under "Auto Approve & YOLO Mode": "Read project files", "Read all files", "Edit project files", "Edit all files", "Execute safe commands", "Execute all commands", "Use the browser", "Use MCP servers", "Enable notifications" (extended variants are inert without their base toggle). YOLO Mode checkbox in Cline Settings > Features. MCP: "MCP Servers" icon > "Configure" > "Configure MCP Servers" opens JSON with `mcpServers`; the "Remote Servers" tab has "Server Name", "Server URL", "Transport Type" ("Streamable HTTP" or "SSE (Legacy)") and an "Add Server" button. An "MCP Marketplace" button was not found.
- **Complaints:** GitHub cline/cline#7899 "Auto-approve doesnt work and the MCP configuration is buggy", #9357 "Cline executes MCP server commands without asking for approval", #15738 "Model modifies files directly in Plan Mode with Edit/Execute permissions disabled and Use MCP servers enabled"; Reddit r/CLine "This new Cline TUI is cool looking but has annoying problems".

## 2. Roo Code (roocode.com) - fork of Cline

**Status (2026-12-23): shut down.** "Products remain supported through May 15, 2026, when the shutdown occurs." The VS Code extension, Roo Code Cloud, and Roo Code Router all shut down; the extension repo is archived. Reason: "we don't believe IDEs are the future of coding." `roocode.com` 301s to `roomote.dev`; `docs.roocode.com` 301s to `roocodeinc.github.io/Roo-Code` (docs survive as an archive). Documented migration target: Cline. Roomote is the team's current product - "The cloud coding agent you actually own.", "Open source self-hosted AI teammate", "Nothing to set up locally"; nav Product, Cloud agents, Automations, Agent Roles, Integrations, Docs, Models, GitHub, Discord, Get started; buttons "Get started", "Deployment options", "Deploy on Railway", "Deploy on Render", "Other ways to set up"; runs via Slack, Teams, Discord, Telegram; install `curl -fsSL https://get.roomote.dev | bash`.

- **Nav/top level (extension panel):** Roo Code panel from the Activity Bar icon. Elements: "Chat History", "Input Field", "Action Buttons" above the input, a "Send Button" (small plane icon, far right of the input), a "Plus Button" in the header ("switches to the Chat tab and focuses the input", also "to start a new task or clear the current task"), a "Settings Button" (gear), and a "Mode Selector" dropdown left of the chat input whose gear opens the Modes tab.
- **Up front:** model provider and API key inside a named API Configuration Profile. Settings gear > "Providers" > "+" beside the profile selector; fields "API provider", "API key", model, "Rate Limit" ("Default is 0 (disabled), which is suitable for most users."), temperature and other model parameters. Profiles can be pinned (pin icon), renamed (pencil), deleted (trash; the sole remaining profile cannot be deleted), and associated with individual modes from the "Prompts" tab. Modes are configured separately (below). Auto-approve permissions. MCP servers. Custom modes via `settings/custom_modes.yaml` or a project `.roomodes` file.
- **Automatic:** subtask isolation - "Each subtask operates in complete isolation with its own conversation history." "Information must be explicitly passed" downward and only the child's final report upward. "The parent task resumes with only the summary."
- **Session/primary button:** transcript with inline tool calls, diff/editor, integrated terminal, and a task/todo list. Primary button is the plane Send icon. Mode control sits below the chat box.
- **Vocabulary:** task, subtask, mode, diff, checkpoint, worktree, tool, profile, provider. Built-in modes: Code, Debug, Ask, Architect, Orchestrator (docs render these with emoji prefixes; emoji omitted here). "Boomerang Tasks" are now delegated through "Orchestrator" mode, "formerly called Boomerang Mode".
- **PR surfacing:** no PR surface in the Roo extension; worktrees exist but no PR link UI was found.
- **Live/remote:** local only - Roo Code "works locally in your IDE". Roo Code Cloud is shut down; no browser-agent UI was recoverable (the archived Cloud doc returned no content).
- **Auth:** provider API key stored in a profile. "compatible with dozens of providers and hundreds of models" (OpenAI, Anthropic, OpenRouter, Bedrock, Vertex, Gemini, Mistral, Moonshot, Ollama, LM Studio, LiteLLM, xAI, Requesty, SambaNova, DeepSeek, Vercel AI Gateway, and others). No account or repo-connect flow in the extension.
- **Failure/stuck:** Boomerang subtask creation and completion both require "Approval Required" by default; the auto-approve dropdown can waive it. Task hierarchy navigation exists between active and paused tasks. Write operations have a configurable delay (default 1000ms, 2000ms+ for complex projects, 0ms for speed-critical work).
- **Empty/onboarding:** install the extension, connect an LLM provider, send a first task. The Plus button is the "clear the current task" affordance.
- **Exact fields:** Auto-approve dropdown next to the chat input: master switch "Enabled" (bottom-right), bulk chips "All / None" (bottom-left), and tiles "Read files and directories", "Edit files", "Execute approved commands", "Use the browser", "Use MCP servers", "Switch modes", "Create & complete subtasks", "Answer follow-up questions". Shortcut `Cmd+Alt+A` / `Ctrl+Alt+A`; command `roo-cline.toggleAutoApprove`. Settings gear > "Auto-Approve Settings", header "Allow Roo to automatically perform operations without requiring approval." Sections "Read Operations" ("Always approve read-only operations", "Include files outside workspace"), "Write Operations" ("Always approve write operations", "Include files outside workspace", "Include protected files"), "MCP Tools" ("Always approve MCP tools" plus a per-tool "Always allow"), "Mode Switching" ("Always approve mode switching"), "Subtasks" ("Always approve creation & completion of subtasks"), "Command Execution". Mode form fields: "Name", "Slug", "Description", "Save Location", "Role Definition", "When to Use (optional)", "Available Tools", "Custom Instructions", "Allowed files"; tool groups "read", "edit", "command", "mcp"; buttons "Create Mode" and "Import Mode" (Project or Global).
- **Complaints:** Reddit r/RooCode "Do you ever feel like the default prompt has too much overhead?"; "Optimizing Boomerang modes" ("it seems to chew up the input tokens crazily"); "Customize the tools Orchestrator has access to" (tokens duplicated because subtasks re-send whole files, RooVetGit/Roo-Code#3400); "Compatibility Between Boomerang and Memory-Bank" (excessive tokens); long chats crash with a gray screen.

## 3. Coder (coder.com/docs) - self-hosted, closest analogue to Stratum

- **Nav/top level:** Home, Get started, Install, Templates, Workspaces, Coder Agents, AI Governance, AI Gateway, Agent Firewall, Agent Relay, MCP server, Administration, Reference, Support. Coder Agents sub-nav: Getting started, Architecture, Platform controls, Extending agents, Bring your own MCP servers, Configure ACP subagents, Models, Tools, Chat sharing, Projects, Conversation search syntax, Licensing & usage, "Migrate from the Tasks API to the Chats API." Workspaces sub-nav: Workspace access, Coder Desktop, Manage workspaces (Shared workspaces, Persistent shared workspaces with service accounts, Manage workspace schedules, Workspace lifecycle), Dev Containers, Dotfiles, User secrets, Cloning Git repositories.
- **Up front (admin):** provider credentials in "Admin settings" > "AI" > "Providers" (credentials plus upstream endpoint); models in "Admin settings" > "AI" > "Models" > "Add model" (model identifier, display name, context limit), set as default with "Set as Coder Agents default model". Templates are Terraform; parameters are declared with `coder_parameter` (`name` = UI label, `description`, `icon`, `type` = string/bool/number/list(string), `default`, `mutable`, `ephemeral`, `option` blocks with name/value/icon). Persistent agent instructions in `~/.coder/AGENTS.md` or the workspace working directory.
- **Automatic:** the agent may work with no workspace, or "automatically choose a template and provision one when file access, command execution, code changes, or missing tools/context require it." Tool `create_workspace` provisions and attaches a workspace; calls run under the chat owner's RBAC identity and are idempotent when a workspace is already building or running. Templates are routed by name, description, and README, not Terraform source. Agent Relay: "Agent Relay asks the Coder control plane to build a workspace for that user from the pool's mapped template"; "When the session ends, Agent Relay deletes the workspace"; "Each session gets its own ephemeral workspace."
- **Session/primary button:** chat transcript with a right-hand "Summary" tab, a "Toggle overview" list-icon control in the top bar, and an "Attachments" button that appears after a turn. Composer menu has "Plan first"; after a plan is proposed, "Implement plan" switches the chat back to implementation. Queued messages offer "Send now" and "Send after turn". Setting: "Require Cmd/Ctrl+Enter to send agent messages". Primary action is "Send".
- **Vocabulary:** chat (was "task"; the API migrated from Tasks to Chats), workspace, template, parameter, preset, project, agent, tool, model, provider, run, session (Agent Relay), PR.
- **PR surfacing:** no PR UI in Coder. The issue-to-PR flow is fully automated: label a GitHub issue with "coder", a GitHub Action fires, a Coder Task runs Claude Code as a background agent, and the agent "opens a pull request linked back to the original issue." Every PR is human-reviewed.
- **Live/remote:** the workspace is the live surface (terminal, files) reached via IDE or Coder Desktop. Agent Relay is the explicit remote answer - "Connect supported cloud-hosted AI agents to self-hosted Coder workspaces with Agent Relay." It "changes where a cloud agent's tool calls run" while inference "stay[s] with the cloud provider." Provider-side features are labelled "Self-hosted environments" (Claude Code) and "Self-hosted machines" (Cursor).
- **Auth:** GitHub connect for issue-to-PR; a service account for Agent Relay ("authenticates to your Coder deployment with a service account and keeps no state of its own"); provider credentials held centrally by the AI Gateway so "users authenticate through Coder" instead of receiving individual keys.
- **Failure/stuck:** agents ask rather than guess - fixed instructions "Ask you to choose a template.", "Retry without a query or ask you", "Inform you that no templates are available." With no usable model the UI shows "a message directing developers to contact an administrator." Required-but-empty parameters disable the "Create workspace" button until resolved. The issue-to-PR flow notifies a human when the agent "gets stuck."
- **Empty/onboarding:** new chat on the "Agents" page - pick a model from the dropdown, type a prompt, send; the workspace is optional and provisioned automatically. A prefilled prompt is supported via `/agents?prompt=<encoded-message>`, which "populates the message box but does not submit it"; the user reviews and selects "Send".
- **Exact fields:** Project creation (sidebar "Projects" > "New project"): "Project name", "Description" (optional), icon, "Organization", then "Create project". A project holds "Instructions" ("Text added to the system prompt of every chat in the project."), "Skills" (single-file `SKILL.md`), and "Memory" (named persistent notes; tools `read_memory`, `save_memory`, `delete_memory`, `consolidate_memory`). Model selector shows only models in the chat's organization from providers with valid credentials, grouped by provider, pre-selected by last-used then org default then first available; badges "Default", "Unset", "Unavailable", "Disabled". "Developers cannot add their own providers or models."
- **Complaints:** coder/coder#26874 "Faster sandboxes: 2-second Firecracker/microVM Workspaces etc" (slow provisioning); #33489 "Coder Agents chats run workspace commands before login-blocking startup scripts finish"; #30432 "Coder Agents does not use the devcontainer agent"; #14858 "How to improve workspace create/start/stop".

## 4. OpenHands (docs.openhands.dev / app.all-hands.dev)

- **Nav/top level:** product lines Agent Canvas (browser control surface), OpenHands Cloud, OpenHands Enterprise, Software Agent SDK and Agent Server, OpenHands CLI, plus Legacy. Agent Canvas "manage[s] conversations, files, terminals, model configuration, backends, and automations." Main sidebar is headed "Conversations"; cloud orgs toggle "Private" and "Shared"; automation filters "All", "Hide", "Only"; "Tags" reveals tag chips; "By tag" / "Organize" creates folders per tag pair plus "No tag"; conversations can be grouped by workspace; a project page replaces the conversation list and "Back" returns.
- **Up front:** provider connection, LLM profile, backend, workspace, environment, agent profile, model, reasoning effort, MCP servers, plugins, skills, automations. Provider connections live on the "Agent" page under "Provider connections" (provider, API key, optional base URL). LLM profiles live under "Settings > LLM" with a "Basic" tab and an "Advanced" tab. Advanced local-server format is "openai/<served-model-id>" and LiteLLM format is "litellm_proxy/<model-name>". A "Model Router" sub-page offers templates "Add OpenHands Router Pro", "Add OpenHands Router Flash", "Custom". Backends are added via the backend switcher > "Manage Backends" (display name, host URL, masked API key); DigitalOcean is added via "Providers" in "Add Backend".
- **Automatic:** the backend, not Canvas, owns the sandbox - "the folder, mounted project directory, container, or cloud sandbox." Each DigitalOcean agent session gets "its own DigitalOcean sandbox" and appears as a separate backend. The Automation Server handles "schedules, events, and run lifecycle."
- **Session/primary button:** conversation view with transcript, files, terminal, and startup progress shown inline after submit. The Home composer has a combined "Agent and Model" picker; the user chooses an agent profile, a model, a "Workspace" destination, an "Environment" destination, and optionally "Reasoning Effort". On Cloud the row menu offers "New Conversation" with the choice "New workspace in this sandbox".
- **Vocabulary:** conversation, message, workspace, backend, agent, model, workflow, automation, tag, project, memory, skill, plugin, LLM profile, provider connection. "Conversation" is the unit; there is no "task" or "run" noun in the UI.
- **PR surfacing:** no PR link in Canvas. PRs are a git-provider outcome of a conversation; Cloud authorizes a GitHub/GitLab/Bitbucket account up front and the agent works against those repos.
- **Live/remote:** the sidebar list shows the startup spinner in the "status-icon position", plus error, archived, and corrupted indicators; rows carry repository and branch badges. Terminals and files live inside the conversation. The backend switcher is where the live/remote target is chosen; "Settings, LLM config, MCP servers, and automations are scoped to the active backend."
- **Auth:** "Log in with GitHub", "Log in with GitLab", "Log in with Bitbucket" (exact button labels). Then a permissions screen, "Review the permissions requested by OpenHands and authorize the application.", with a "Learn more" link; then a terms screen, "Review and accept the terms of service and select Continue." Separately a provider API key per LLM profile or provider connection.
- **Failure/stuck:** rows carry error and "Corrupted" indicators (a damaged entry keeps a recoverable title, full ID, date, and diagnostic). Removing a DigitalOcean backend offers "Disconnect only" or "Stop session". The backend switcher "remembers the last repository/branch per cloud backend, validates it in background, silently drops unusable choices." Conversations can be paused and resumed. Cloud credit limits were not found in the docs reviewed.
- **Empty/onboarding:** connect a git provider, then the Next Steps menu points at "Use OpenHands with your GitHub repositories", the GitLab and Bitbucket equivalents, "Configure your Cloud application settings", and "Install the OpenHands Slack app". The Home composer is the empty-state entry point.
- **Exact fields:** LLM profile fields are "LLM Provider", "LLM Model", "API Key", "Base URL" (reached through "Advanced"). Provider connection flow: "Add provider connection", then a connection name, a provider from a searchable list, the API key, optionally the base URL, then "Save". Edit and "Delete" are actions on the "Agent" page.
- **Complaints:** OpenHands/OpenHands#16690 "Agent Canvas EXTREMELY slow and unusable >3 conversations and ECONN REFUSED error"; #12485 "Enhancement: Display conversation history immediately while sandbox is waking up"; #12704 "Resizing browser window triggers slow reload in long V1 conversations".

## Cross-product vocabulary notes for Stratum

| Concept | Cline | Roo Code | Coder | OpenHands |
|---|---|---|---|---|
| Unit of work | task / session | task | chat (was task) | conversation |
| Machine | sandbox / worktree | local only | workspace | sandbox / backend |
| Plan step | Plan mode | Architect / Orchestrator mode | "Plan first" | agent profile |
| Approval | auto-approve checkboxes | auto-approve tiles | RBAC, no per-tool gate | backend/RBAC |
| Result | PR on GitHub | diff in editor | PR on GitHub | diff in conversation |

Recurring pattern worth borrowing for Stratum: the two cloud products that survived (Coder, OpenHands) make the machine an implicit choice the agent resolves from a catalogue, while the IDE products make it explicit and local. Coder is the closest analogue to Stratum because template parameters are a typed, defaulted form surfaced at "Create workspace", and Agent Relay keeps the credential on the self-hosted side.

## URLs used

- https://docs.cline.bot/ - Cline docs home, "Cline is joining Replit"
- https://docs.cline.bot/llms.txt - Cline full docs index
- https://docs.cline.bot/joining-replit.md - shutdown timeline, provider options
- https://docs.cline.bot/usage/cloud-agents.md - Cloud Agents flow, session limits
- https://docs.cline.bot/usage/ide.md - IDE panel, Plan/Act toggle
- https://docs.cline.bot/core-workflows/plan-and-act.md - Plan/Act modes
- https://docs.cline.bot/features/auto-approve.md - permission checkboxes, YOLO
- https://docs.cline.bot/features/subagents.md - spawn_agent behavior
- https://docs.cline.bot/mcp/mcp-overview.md - MCP servers, remote fields
- https://docs.cline.bot/usage/kanban.md - Kanban overview
- https://docs.cline.bot/kanban/core-workflow.md - board, Commit/Open PR, resume ID
- https://docs.cline.bot/kanban/remote-access.md - SSH port forward, Cloudflare fields
- https://docs.roocode.com/ - redirects to GitHub Pages
- https://roocodeinc.github.io/Roo-Code/ - archived Roo Code docs, shutdown note
- https://raw.githubusercontent.com/RooCodeInc/Roo-Code-Docs/main/docs/sunset.md - shutdown dates and reason
- https://roocodeinc.github.io/Roo-Code/features/custom-modes/ - five modes, mode form
- https://roocodeinc.github.io/Roo-Code/features/boomerang-tasks/ - Boomerang/Orchestrator
- https://roocodeinc.github.io/Roo-Code/features/auto-approving-actions - auto-approve tiles
- https://roocodeinc.github.io/Roo-Code/features/api-configuration-profiles - profile fields
- https://roocodeinc.github.io/Roo-Code/basic-usage/the-chat-interface/ - panel anatomy
- https://roocodeinc.github.io/Roo-Code/sitemap.xml - page index
- https://roomote.dev/ - Roo Code team's current product
- https://coder.com/docs - Coder nav and templates
- https://coder.com/docs/workspaces - workspace sub-nav
- https://coder.com/docs/templates - template concepts
- https://coder.com/docs/templates/parameters - parameter schema and form
- https://coder.com/docs/coder-agents - agents nav, Plan first, Summary tab
- https://coder.com/docs/coder-agents/getting-started - providers, models, Send
- https://coder.com/docs/coder-agents/models - model selector, Default badge
- https://coder.com/docs/coder-agents/tools - list_templates, create_workspace
- https://coder.com/docs/coder-agents/projects - project fields, memory
- https://coder.com/docs/agent-relay - relay flow, ephemeral workspace
- https://coder.com/docs/ai-governance - gateway, audit, firewall
- https://coder.com/blog/launch-dec-2025-coder-tasks - issue-to-PR flow
- https://docs.openhands.dev/ - product map
- https://docs.openhands.dev/llms.txt - OpenHands docs index
- https://docs.openhands.dev/openhands/usage/agent-canvas/overview.md - Agent Canvas overview
- https://docs.openhands.dev/openhands/usage/agent-canvas/conversations.md - sidebar, list, composer
- https://docs.openhands.dev/openhands/usage/agent-canvas/model-configuration.md - LLM and provider forms
- https://docs.openhands.dev/openhands/usage/agent-canvas/backends.md - backends, sandbox
- https://docs.openhands.dev/openhands/usage/llms/llms.md - LLM field labels
- https://docs.openhands.dev/openhands/usage/cloud/openhands-cloud.md - Cloud auth buttons
- https://github.com/cline/cline/issues/7899 - Cline auto-approve/MCP bug
- https://github.com/cline/cline/issues/9357 - Cline MCP approval bypass
- https://github.com/cline/cline/issues/15738 - Cline Plan mode edit bug
- https://github.com/coder/coder/issues/26874 - Coder slow sandboxes
- https://github.com/coder/coder/issues/33489 - Coder agents race startup scripts
- https://github.com/OpenHands/OpenHands/issues/16690 - Agent Canvas slowness
- https://github.com/OpenHands/OpenHands/issues/12485 - sandbox wake-up history
- https://www.reddit.com/r/CLine/comments/1te9qho/ - Cline TUI complaints
- https://www.reddit.com/r/RooCode/comments/1qcefkm/ - Roo Code prompt overhead
- https://www.reddit.com/r/RooCode/comments/1k194tp/ - Boomerang token cost
- https://www.reddit.com/r/RooCode/comments/1khuyqs/ - Orchestrator token duplication
