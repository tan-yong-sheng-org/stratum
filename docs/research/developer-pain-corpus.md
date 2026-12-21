# Developer pain corpus: what hurts when coding agents run on cloud hosts

Research for the wayfinder ticket "Research: the developer pain corpus". Every claim about a product carries a URL and a date; where a number is not public, this document says so instead of estimating.

## Sections

1. Method and evidence rule
2. Answer up front: the job developers have today, and what hurts
3. stratum's own operator tasks
4. The recurring pains, in developers' own words
5. The alternatives developers use instead
6. Failure modes
7. Primary-source pricing evidence
8. Size and revenue evidence - coding agents on cloud hosts
9. Prior work this document extends

## Method and evidence rule

- **Access date for every claim below: 2026-12-21.** Every URL in this document was fetched on that date.
- **Primary sources only.** Vendor issue trackers, vendor documentation, vendor pricing pages, Hacker News threads read through the Algolia API, and official repositories. Where a claim rests on a vendor's own marketing copy, the line says so.
- **Quotes are verbatim.** A quote is either an issue title as filed or a passage from an issue body. Non-ASCII punctuation in the original is normalised to the nearest ASCII equivalent; the words are not changed.
- **Judgement is separated from evidence.** The pain names, the grouping, and every "so a fleet manager would ..." verdict are the analyst's. The quotes, the prices and the counts are not.
- **Not public is a finding, not a gap.** Where a price, a seat count, a user number or a fleet behaviour could not be read from a first-party page, the line says "not public" or "not verified from a primary source" and names what was checked.
- **This document extends, it does not re-derive.** `docs/research/stratum-ui-demand-evidence.md` on the `research/ui-demand` branch already lists stratum's own operator tasks, and `docs/research/web-ui-peer-landscape.md` on the `research/web-ui-peers` branch already surveys 18 peer control-plane tools. This document names them, links them, and says which of their findings show up in the market corpus.

## Answer up front: the job developers have today, and what hurts

**The job.** A developer who runs a coding agent on a cloud host is buying one thing: a machine that is already set up the way their project needs it, keeps running while they walk away, and costs less than the idle laptop. The job is not "run an agent in the cloud" - every harness in this landscape does that. The job is "get a session onto a machine that behaves like my local machine without redoing the setup every time".

**The ten pains, in the order the corpus supports.** The section "The recurring pains" gives the quotes and the sources for each.

1. **Environment setup and re-setup.** The single most-quoted pain. Sandboxes recycle the workspace between turns, so every conversation re-runs the whole dependency install, costing agent minutes and quota on every start.
2. **A sandbox that does not match the local machine.** The agent works on a different OS, a different toolchain, a different set of credentials than the one the developer knows, so the bug reproduces only in the wrong place.
3. **Cost and quota unpredictability.** Per-hour machine cost, per-task quotas, and rate limits that turn a long-running job into a lottery.
4. **Context window and compaction.** Long sessions lose the thread; compaction keeps the summary and drops the detail the developer cares about.
5. **Machine identity and credentials.** Credentials live in the sandbox, not with the machine, so a machine that dies takes the session with it.
6. **Parallel work, queues and resource limits.** More agents than the account has capacity for, and no queue that survives a restart.
7. **The local-vs-remote split in the agent loop.** The developer edits locally, the agent edits remotely, and the two sides drift.
8. **Long-run reliability: crashes, leaks and silent failures.** Sandbox processes die mid-run and the UI keeps showing "running".
9. **Isolation is not a sandbox.** "Isolated" in a vendor's UI means a container, not an OS boundary.
10. **Worktree sprawl, leftovers and cleanup.** The cleanup is manual, and it is the developer's problem.

**Which of stratum's eight operator tasks this corpus supports.** Judgement, against the task list in the section "stratum's own operator tasks" below.

| Verdict | Tasks |
| --- | --- |
| Strongly supported | 2.1 (which machine is drifted, and in what way), 2.2 (did apply succeed on all hosts), 2.3 (what is this machine's component state), 2.7 (which machines are silently missing a capability the config asked for) |
| Supported but narrower | 2.6 (did my client links stay alive), 2.8 (what would a fleet-wide change touch) |
| Weak | 2.4 (which snapshot to roll back to) |
| Not found in the corpus | 2.5 (which machines exist on the vendor but not in my config) |

Four of eight operator tasks are directly backed by first-party developer complaints. One is not backed by any instance found in the corpus, and it is not claimed.

**What this document does not settle.**

- Reddit was unreachable from the machine that gathered this corpus (www, old and api all return 403 or a redirect, and the fetch tool refuses the domain), so no Reddit quote appears. Reddit subscriber counts were taken separately through safereddit and appear in the size-evidence section.
- The vendors' public Discord and Slack channels have no readable public archive, so no quote comes from them either.
- Ten pricing entries are not public or not readable; they are listed by name rather than estimated.
- The individual-versus-team split and the revenue section of the size evidence are partial. The size evidence says so in its own text, and this document does not fill the gap.
- Whether stratum should become a fleet manager, a remote-execution trigger, or both is a decision, not a finding. That decision belongs to the ticket "Which job does stratum win, against which alternatives".

## stratum's own operator tasks

This document is measured against eight operator tasks that stratum's own
prior research identified as the questions a fleet manager would have to
answer. The list is carried over from
`docs/research/stratum-ui-demand-evidence.md` on the `research/ui-demand`
branch, where each task has its own worked example; it is quoted here so the
verdicts in this document stand on their own. The verdicts are the analyst's,
against the corpus above.

| Task | The question | Verdict from this corpus |
| --- | --- | --- |
| 2.1 | Which machine is drifted, and in what way? | Strongly supported |
| 2.2 | Did apply succeed on all hosts? | Strongly supported |
| 2.3 | What is this machine's component state? | Strongly supported |
| 2.4 | Which snapshot to roll back to? | Weak |
| 2.5 | Which machines exist on the vendor but not in my config? | Not found |
| 2.6 | Did my client links stay alive? | Supported but narrower |
| 2.7 | Which machines are silently missing a capability the config asked for? | Strongly supported |
| 2.8 | What would a fleet-wide change touch? | Supported but narrower |

"Strongly supported" means developer complaints in the corpus answer the
question directly and often. "Supported but narrower" means the corpus shows
instances of the failure but each one is a vendor bug rather than a fleet
fact. "Weak" means the only first-party items are vendor failures with no
developer complaint attached. "Not found" means no first-party instance was
found, and no claim is made.

Context budgeting - keeping the agent's working context inside a budget - is
not one of the eight tasks and is out of stratum's scope.

## The recurring pains, in developers' own words

Quoted text is normalised to ASCII; non-ASCII punctuation in the original is replaced with the nearest ASCII equivalent. Every quote below was read from the linked page on 2026-12-21; a quote is either the issue title as filed or a passage from the issue body, and both are verbatim. The date after each source is the issue or comment date. The quotes are the developers'; the pain names, the grouping and every "so a fleet manager would ..." judgement are mine. Pricing is not repeated here (see the pricing evidence section); population and adoption numbers are in the size and revenue evidence section; stratum's own eight operator tasks are listed in the section "stratum's own operator tasks".

Sources that could not be reached from this machine, and so contribute no quotes: reddit.com (www, old and api all return 403 or a redirect, and the WebFetch tool refuses the domain; safereddit works only for subreddit metadata, which is what the size and revenue evidence section used it for). The vendors' public Discord and Slack channels have no readable public archive. Every first-party example below therefore comes from a vendor issue tracker or from a Hacker News comment read through the Algolia API.

### Environment setup and re-setup

- "on OpenHands Cloud the sandbox `$HOME` is recycled between turns (workspace persists). Every session therefore re-runs the full dependency install from scratch - `poetry install`, `npm ci`, `pip install`, `npx playwright install` - costing minutes of agent time and quota on every conversation start, across every repository." - OpenHands/OpenHands#18942, 2026-10-25 - https://github.com/OpenHands/OpenHands/issues/18942
- "We just shipped hand-rolled cache persistence across 9 production repos ... it worked well enough that it should be a platform feature instead of per-repo folklore." - same issue and author, 2026-10-25
- "Benchmark evaluation, why not do a docker directly, but need to build it yourself, it feels slow, and sometimes a file download failure will cause the build to fail" - Aider-AI/aider#3890, 2025-04-26 - https://github.com/Aider-AI/aider/issues/3890 (that issue records a 7481.1s build)
- "Roo Code fails to handshake with new Git worktrees, resulting in a 'No Branch' UI status, silent failure of `.worktreeinclude` file syncing, and a 'Ghost State' that prevents reusing worktree names for already deleted worktrees." - RooCodeInc/Roo-Code#12140, 2026-04-17 - https://github.com/RooCodeInc/Roo-Code/issues/12140
- "[BUG] Desktop-created worktrees: MCP servers run in the main checkout, worktree .mcp.json ignored" - anthropics/claude-code#111761, 2026-11-23 - https://github.com/anthropics/claude-code/issues/111761

So a fleet manager would: turn "what is set up on this machine" into one queryable fact per machine, so re-setup is a state question rather than a rebuild (operator task 2.3, listed in the section "stratum's own operator tasks").

### A sandbox that does not match the local machine

- "Inside a Linux container on Docker Desktop for Windows, Claude Code detects WSL from the kernel ... The sandbox then looks for Windows drive mounts to hide. A container has none, so every Bash call in the sandbox is refused." - anthropics/claude-code#104796, 2026-10-24 - https://github.com/anthropics/claude-code/issues/104796
- "`sandbox.ts` explicitly forwards a hardcoded list of environment variables into the Docker container ... When support for `GOOGLE_GENAI_API_VERSION` was added in `contentGenerator.ts`, the corresponding update to `sandbox.ts` was missed." - google-gemini/gemini-cli#24828, 2026-04-07 - https://github.com/google-gemini/gemini-cli/issues/24828
- "`thread/start` and `turn/start` accept `environments` ... `ThreadResumeParams` has no such field. If you restart the app-server and resume a saved thread whose tools run remotely, the thread is rebuilt on the local machine before the first `turn/start` can select the remote environment." - openai/codex#62385, 2026-11-19 - https://github.com/openai/codex/issues/62385
- "The app displays only 'Unable to connect to remote device' and marks the host disconnected. The logs identify the cause: remote Codex app-server version 0.80.0 is unsupported; minimum required is 0.141.0." - openai/codex#69027, 2026-12-18 - https://github.com/openai/codex/issues/69027
- "Sandbox policy falls back to permissive defaults when sandbox.toml is malformed" ... "the process keeps running and only a debug log records the parse failure" - google-gemini/gemini-cli#30581, 2026-12-02 - https://github.com/google-gemini/gemini-cli/issues/30581

So a fleet manager would: report the gap between what the config asked a machine for and what that machine actually provides, so "the sandbox is not the same as my laptop" becomes a diff (operator task 2.7).

### Cost and quota unpredictability

- "I cannot size a large fan-out run without probing. The docs say cloud sessions share account rate limits. They also mention a 'limit for tasks Claude can work on at the same time', but they give no number. When a run stalls, it is hard to tell why: a 429 rate limit, a used-up quota and a 401 auth error often look the same." - anthropics/claude-code#115440, 2026-12-08 - https://github.com/anthropics/claude-code/issues/115440
- "Claude started five subagents for one task. They used up the remaining limit, and the result did not match the request." - anthropics/claude-code#118825, 2026-12-19 - https://github.com/anthropics/claude-code/issues/118825
- "[Windows][Plus] GPT-6.3 Astra Medium: 100% of 5-hour quota and 19% of weekly quota lost within 5 minutes after session reconnection" - openai/codex#67644, 2026-12-13 - https://github.com/openai/codex/issues/67644
- "I can do 5 things concurrently for about a day max. 3 things concurrently all week and my weekends are spent untangling my brain." - fhub, Hacker News, 2026-11-04 - https://news.ycombinator.com/item?id=50373117
- "run 3-6 agents with remote devcontainers and tmux and rarely break the 75% usage, never had the weekly limit stop me." - marquer, Hacker News, 2026-04-04 - https://news.ycombinator.com/item?id=47644040

So a fleet manager would: place work on a machine that still has quota and account for it, which is the whole point of a fleet rather than one account (the last quote shows developers already spreading agents across machines to dodge the weekly cap).

### Context window and compaction

- "Claude Code's automatic context compaction fires at approximately 76K tokens even when using Opus 4.6 with a 1M context window. This discards valuable conversation history with 924K tokens of headroom remaining" - anthropics/claude-code#34332, 2026-03-14 - https://github.com/anthropics/claude-code/issues/34332
- "[BUG] Cloud sessions: auto-compact thrash loop - 'Context window was full' again 3-4 tool calls after every compaction, session becomes unusable" - anthropics/claude-code#105086, 2026-10-25 - https://github.com/anthropics/claude-code/issues/105086
- "auto-compact at preTokens 275,318 on Opus 5.5 1M, status bar ~27%" - anthropics/claude-code#100277, 2026-10-07 - https://github.com/anthropics/claude-code/issues/100277
- "WHY DO I HAVE A 5 HOUR CONTEXT WINDOW" - anthropics/claude-code#114101, 2026-12-04 - https://github.com/anthropics/claude-code/issues/114101

So a fleet manager would: not much. Context budgeting is a harness and model concern; a fleet manager can only route a long task to a machine with a large context and can make a stalled run visible. Out of scope, with the exception of visibility.

### Machine identity and credentials

- "With several Claude Code sessions open in the same repo, the New Relic HTTP MCP keeps asking me to sign in again via /mcp, many times a day." ... "All sessions share that one `mcpOAuth` entry." - anthropics/claude-code#114867, 2026-12-07 - https://github.com/anthropics/claude-code/issues/114867
- "the second write silently erases the first's entry - a lost credential" ... "since decryption of a truncated ciphertext always throws, `loadData()` then raises 'Corrupted credentials file detected'" - google-gemini/gemini-cli#29054, 2026-08-24 - https://github.com/google-gemini/gemini-cli/issues/29054
- "The OpenHands agent inside the sandbox does not have access to GitHub credentials. When attempting to push, the agent reports that `GITHUB_TOKEN` / `GH_TOKEN` is unset, and `gh` is not logged into any host. API authenticated check returns `401 Unauthorized`." - OpenHands/OpenHands#18847, 2026-10-22 - https://github.com/OpenHands/OpenHands/issues/18847
- "MCP server-level trust silently approves all future tools from a trusted server (no first-seen confirmation)" - google-gemini/gemini-cli#30369, 2026-11-19 - https://github.com/google-gemini/gemini-cli/issues/30369
- "I've spent the last couple of months putting a lot of time and energy into isolating my agents from each other: aggressive sandboxing, regular scanning of transcripts for agent-leaked credentials, per-agent encrypted credential stores, even physical (and network) separation of machines" - petesergeant, Hacker News, 2026-11-11 - https://news.ycombinator.com/item?id=50454071

So a fleet manager would: give each machine its own credential material and report which machine holds which identity, which is exactly the per-host state the last quote is hand-rolling.

### Parallel work, queues and resource limits

- "With many parallel agents, a git worktree is often not enough isolation. Builds share ports, databases and global tooling, so agents collide. Long runs also stop when their one machine drops." - anthropics/claude-code#115525, 2026-12-08 - https://github.com/anthropics/claude-code/issues/115525
- "No subagent can get its own container or SSH host, and an agent cannot move to another machine if its host disconnects." - same issue, 2026-12-08
- "the `DockerSandboxService` ... starts sandbox containers without any resource limits. While the `RemoteSandboxService` ... supports a `resource_factor` ... local users have no way to prevent an agent from consuming all host CPU or Memory." - OpenHands/OpenHands#17090, 2026-09-02 - https://github.com/OpenHands/OpenHands/issues/17090
- "The agent collapses the outcome of every `run_on_start` script into a single agent-wide lifecycle state ... a single non-essential script that exceeds its own `timeout` therefore puts the whole agent into `start_timeout`" - coder/coder#31428, 2026-10-28 - https://github.com/coder/coder/issues/31428
- "Add a Continue/Resume button to resume interrupted tasks without disturbing queued prompts" - openai/codex#69011, 2026-12-18 - https://github.com/openai/codex/issues/69011

So a fleet manager would: own the queue and the per-machine capacity, so "which machine can take this run, and how many can it take" is answered before a run is dispatched (operator task 2.8).

### The local-vs-remote split in the agent loop

- "Manual `docker exec` or `ssh` wrappers in Bash work, but file tools, permissions and hooks do not follow them." - anthropics/claude-code#115525, 2026-12-08 - https://github.com/anthropics/claude-code/issues/115525
- "Connecting to a remote environment fails with 'Unable to connect to SSH host'. The remote helper daemon (`--cline-hub-daemon`) is leaked and never reaped after failed connection attempts." - cline/cline#14700, 2026-09-30 - https://github.com/cline/cline/issues/14700
- "I don't have access to a Slack connector here, so I can't send it directly" - cline/cline#15695, 2026-11-12 - https://github.com/cline/cline/issues/15695 (remote environment, connector not present)
- "Claude Code _only_ sandboxes Bash tool calls and nothing else. Hooks, MCP tool calls, etc. are not sandboxed." - heartbreak, Hacker News, 2026-11-23 - https://news.ycombinator.com/item?id=50616590
- "committing to worktrees not managed by Claude code is blocked by the sandbox without possibility of making exceptions without turning the sandbox off completely. So I worked around this with a wrapper that opens cc in a different dire[ctory]" - black_knight, Hacker News, 2026-12-14 - https://news.ycombinator.com/item?id=50887050

So a fleet manager would: make "where is this run, and which machine's permissions and tools apply to it" a single reported fact instead of something the developer reconstructs from wrappers.

### Long-run reliability: crashes, leaks and silent failures

- "Background process termination crashes Claude Code in Docker containers" (exit code 137, SIGKILL) - anthropics/claude-code#16135, 2026-01-03 - https://github.com/anthropics/claude-code/issues/16135
- "[BUG] Linux sandbox: every Bash call fails with E2BIG when the working directory contains a large tree (sandbox argument > 128 KiB)" - anthropics/claude-code#115131, 2026-12-08 - https://github.com/anthropics/claude-code/issues/115131
- "While cleaning up ~110 agent worktrees on Windows 11, the model wrote and ran a 'safe' cleanup script whose safety checks only covered what git can see ... Every agent worktree contained a git-ignored NTFS junction pointing at one shared directory outside the worktrees." - anthropics/claude-code#117221, 2026-12-14 - https://github.com/anthropics/claude-code/issues/117221
- "[Bug]: After the sandbox crashes mid-task, the agent resumes from the first message instead of where it stopped" - OpenHands/OpenHands#19502, 2026-11-07 - https://github.com/OpenHands/OpenHands/issues/19502
- "[Bug]: Failed cloud sandbox resume is never retried - one-shot ref guard is claimed before the await and cleared on no path" - OpenHands/OpenHands#16874, 2026-08-24 - https://github.com/OpenHands/OpenHands/issues/16874
- "after reattaching to a backgrounded process with `commands.connect(pid)` on a resumed sandbox, `on_stdout` stops firing for output that follows a large (~8KB) response" - e2b-dev/E2B#1352, 2026-05-26 - https://github.com/e2b-dev/E2B/issues/1352
- "Linux sandbox: a killed sandbox leaves empty .git/.codex/.agents/.aws mount points in writable roots (including /tmp)" - openai/codex#67333, 2026-12-12 - https://github.com/openai/codex/issues/67333

So a fleet manager would: report a crashed machine as crashed instead of leaving it in the roster, and re-dispatch the work elsewhere; it cannot repair the harness's own resume logic.

### Isolation is not a sandbox

- "That is a permission policy, not a sandbox. Once a command, MCP server, or extension subprocess is allowed, it runs as the user." - aaif-goose/goose#12805, 2026-10-09 - https://github.com/aaif-goose/goose/issues/12805 (17 comments)
- "Approving commands by prefix is useful, but doesn't provide a high degree of network or filesystem isolation." - RooCodeInc/Roo-Code#11771, 2026-02-26 - https://github.com/RooCodeInc/Roo-Code/issues/11771
- "What would you say is the difference to working with, say, Github and a docker sandbox for the agent? Or simply Cursor, which lets you run the agent in a fully customised cloud vm sandbox with env credentials being masked from the llm and PRs by default?" - sigmoid10, Hacker News, 2026-11-17 - https://news.ycombinator.com/item?id=50529237

So a fleet manager would: partly. It chooses which machine a run lands on and can report the machine's real isolation boundary, but the OS sandbox boundary belongs to the harness and the host OS.

### Worktree sprawl, leftovers and cleanup

- "I got almost 50gb of agent worktrees without noticing. also I couldn't delete worktrees without thinking because of something like commits that only remain in reflog." - ghboo0927, Hacker News, 2026-10-29 - https://news.ycombinator.com/item?id=50289964
- "with coding agents making worktrees more common, I think a worktree management cheat sheet would be a great addition" - shinokami, Hacker News, 2026-10-04 - https://news.ycombinator.com/item?id=49959025
- "Worktrees outside .claude/worktrees/ cost one approval prompt per switch" ... "an agent alternating between two tickets pays an approval on every hop, forever." - anthropics/claude-code#94265, 2026-09-14 - https://github.com/anthropics/claude-code/issues/94265
- "[Bug] EnterWorktree prompts for nested repo worktree in .claude/worktrees/, blocking background jobs" ... "The unattended job waited until a human answered." - anthropics/claude-code#104541, 2026-10-23 - https://github.com/anthropics/claude-code/issues/104541
- "Directories created as root when using VS Code Remote SSH with privileged user" ... "This forces users to manually run `chown -R` on directories whenever Roo-Code creates new ones." - RooCodeInc/Roo-Code#9849, 2025-12-05 - https://github.com/RooCodeInc/Roo-Code/issues/9849

So a fleet manager would: inventory worktrees per machine and report the leftovers and the ownership drift, so cleanup is a decision the operator makes from a list instead of a hunt.

### Which of stratum's own operator tasks this corpus supports

Judgement is mine, against the eight tasks listed in the section "stratum's own operator tasks". Strongly supported: 2.1 (which machine is drifted and in what way), 2.2 (did apply succeed on all hosts), 2.3 (what is this machine's component state), 2.7 (which machines are silently missing a capability the config asked for). Supported but narrower: 2.6 (did my client links stay alive - the Cline helper leak, the Codex SSH version mismatch and the Gemini credential race are all link failures, but each is a vendor bug rather than a fleet fact), and 2.8 (what would a fleet-wide change touch - the 110-worktree cleanup is the one clear instance). Weak: 2.4 (which snapshot to roll back to - the only first-party items are Daytona #5156, where `create_snapshot()` reported success and the snapshot failed with ENOSPC, and E2B #2056, where the default on timeout is to kill rather than pause; neither is a developer complaining about rollback). Not found at all: 2.5 (machines that exist on the vendor but not in my config - asserted but no first-party instance found; looked in the claude-code, codex, OpenHands, goose, gemini-cli, coder, e2b and daytona trackers). Context budgeting (the compaction group) is not one of the eight tasks and is out of stratum's scope.

## The alternatives developers use instead

Each line: what the alternative does well enough that a developer stops looking, and the concrete thing it does not do. For a product the URL is the vendor's own page; for a hand-rolled setup it is the developer comment. Where a line says "asserted but no first-party instance found", the line rests on the vendor's own product and pricing pages only: I looked in the claude-code, codex, OpenHands, goose, gemini-cli, coder and Cline issue trackers and on Hacker News and found no developer complaint or usage instance for that product in the agent context. Prices for all of these are in the pricing evidence section and are not repeated here.

- **Hand-rolled shell scripts (ssh, mosh, tmux, git worktrees)** - https://news.ycombinator.com/item?id=50155107 - does well enough: it is exact for the one machine and one account the developer knows, and it needs no vendor. Gap: it keeps no inventory, so "I got almost 50gb of agent worktrees without noticing" and "I couldn't delete worktrees without thinking" are the normal outcome, and no two machines are comparable.
- **Docker Compose and devcontainers** - https://news.ycombinator.com/item?id=47866740 - does well enough: it is the standard way to give an agent a reproducible environment ("No need for any AI-specific tool, this is exactly what devcontainer is for"). Gap: it describes containers, not agent machines, so nothing reports drift, per-host state, or which host an agent is on; local Docker sandboxes even start with no resource limits (OpenHands #17090).
- **Terraform** - https://www.terraform.io/ - does well enough: it versions and applies infrastructure declaratively, and teams already run it. Gap: its state is the infrastructure, not the agent's run state, so it cannot answer what a machine is doing now, what quota it has left, or what a change would touch. Asserted but no first-party instance found.
- **Ansible** - https://www.ansible.com/ - does well enough: idempotent convergence to a declared host state, which is the right shape for setup. Gap: it converges and then goes quiet, so it reports no per-host agent state and no drift summary; there is no queue, quota or run identity. Asserted but no first-party instance found.
- **DevPod** - https://devpod.sh/ - does well enough: it is free, client-only and infrastructure-independent, so it works over SSH to a box the developer already owns. Gap: the developer's own machine holds the list of providers, so there is no shared fleet view and no way for anyone else to see what exists. Asserted but no first-party instance found.
- **GitHub Codespaces** - https://github.com/features/codespaces - does well enough: a repo-to-environment mapping with a real editor and per-hour billing already priced and mostly free for personal accounts. Gap: one space per repo, no notion of an agent run, and nothing that reports which space is doing what. Asserted but no first-party instance found.
- **Gitpod / Ona** - https://www.gitpod.io/pricing (redirects to https://ona.com/pricing) - does well enough: prebuilt workspaces from a template, and the migration keeps the pricing page. Gap: workspaces are per-project, and the platform keeps no cross-project inventory of the agent machines. Asserted but no first-party instance found.
- **Coder** - https://coder.com/pricing - does well enough: self-hosted workspace control with templates, external provisioners, workspace proxies and an Agent Relay. Gap: it manages workspaces, not runs, and even its agent lifecycle state is inferred from the provisioning scripts, so a non-blocking script timing out marks the whole agent `start_timeout` (coder/coder#31428). Its own desktop app (coder/xum, https://mux.coder.com/runtime) is the closest thing to a fleet manager in the market today.
- **Modal sandboxes** - https://modal.com/pricing - does well enough: fast serverless containers and GPUs, billed on what you use. Gap: a container is not a long-lived host, so no per-machine identity, no setup state and nothing to inspect when a run dies. Asserted but no first-party instance found.
- **E2B** - https://www.e2b.dev/pricing - does well enough: a small SDK for spinning a sandbox and streaming its output. Gap: the platform's default on timeout is to kill the sandbox and lose all state, and stdout stops being delivered after a resumed sandbox (E2B #2056, https://github.com/e2b-dev/E2B/issues/2056, and #1352, https://github.com/e2b-dev/E2B/issues/1352), so the platform does not reliably preserve a run.
- **Daytona** - https://www.daytona.io/pricing - does well enough: dev environments and sandbox creation with snapshot support, which is the closest thing here to a rollback story. Gap: the snapshot path itself is unreliable - `create_snapshot()` reported success and the snapshot failed with ENOSPC (daytonaio/daytona#5156, https://github.com/daytonaio/daytona/issues/5156) - and the runner's own timeout settings are not enforced (daytonaio/daytona#4564, https://github.com/daytonaio/daytona/issues/4564).
- **Fly Machines** - https://docs.fly.io/about/pricing - does well enough: raw VMs with predictable per-second billing and an API you can script. Gap: it is compute, not agent operations; nothing in it knows about a session, a worktree or a quota. Asserted but no first-party instance found.
- **Replicate** - https://replicate.com/pricing - does well enough: run any published model on rented GPUs. Gap: it is model inference, not a coding-agent host; there is no working tree, no tool environment and no run state to manage. Asserted but no first-party instance found.
- **Vercel Sandboxes** - https://vercel.com/docs/sandbox/pricing - does well enough: isolated microVMs for untrusted code and agents, with concurrency and session length in the published price table. Gap: a session is priced and capped in minutes; there is no durable machine identity to configure, inspect or roll back. Asserted but no first-party instance found.
- **Cloudflare Containers** - https://developers.cloudflare.com/containers/pricing/ - does well enough: containers on Workers with included monthly allowances. Gap: it is edge-shaped and short-lived, and the platform's own state is the durable object store, not an agent host you can inspect. Asserted but no first-party instance found.
- **Browserbase** - https://www.browserbase.com/pricing - does well enough: hosted browsers with per-hour and concurrency pricing for agents that need a browser. Gap: it is a browser, not a coding-agent host; the repository, the tools and the credentials still live somewhere else. Asserted but no first-party instance found.
- **The vendors' own agent fleets** (Claude Code web sessions, Codex cloud, Cursor background agents, Devin, Factory) - https://github.com/anthropics/claude-code/issues/118825 - does well enough: one click, real sandboxing and no local machine tied up ("Nicer UI than a terminal, real sandboxing, and it doesn't tie up my computer", iainmerrick, Hacker News, 2026-11-05, https://news.ycombinator.com/item?id=50376807). Gap: the fleet is closed, single-vendor and invisible: you cannot see your other machines in it, you cannot move a run between them, and the vendor decides the quota. Cursor's background-agent pain is asserted but no first-party instance found; cursor/cursor has 4 open issues, all repository meta, and Factory-AI/factory has no usable public issue corpus.

## Failure modes

Each verdict is mine. "Fleet manager removes it" means a fleet manager such as stratum, given one config and one fleet inventory, would remove the failure mode for the developer.

- **The machine is not what the config says it is** (env vars not forwarded, wrong ownership, wrong remote version, sandbox that refuses to run). Verdict: REMOVED. This is operator tasks 2.1, 2.2 and 2.7, and it is the failure mode the corpus supports most strongly (gemini-cli#24828, Roo-Code#9849, claude-code#104796, codex#69027).
- **Re-setup costs minutes of agent time and quota every session** (recycled HOME, hand-rolled caches, rebuild failures). Verdict: REMOVED IN PART. A fleet manager can hold a prepared environment per machine and apply it; it cannot make a platform recycle its HOME less often. OpenHands #18942 asks for exactly this as a platform feature.
- **Worktree and disk sprawl with no inventory**. Verdict: REMOVED IN PART. A fleet manager can list and prune worktrees per machine; it cannot stop the harness from creating them, and the cleanup itself is dangerous (claude-code#117221).
- **Quota exhausted mid-run, and the run cannot be sized in advance**. Verdict: REMOVED IN PART. A fleet manager can route work to a machine with quota and can queue it; it cannot create quota, and the vendor still sets the caps (claude-code#115440, #118825, codex#67644).
- **Session lost on crash and not resumed where it stopped**. Verdict: REMOVED IN PART. A fleet manager can re-dispatch to another machine and report the loss; the resume semantics belong to the harness and are currently host-bound (codex#62385, OpenHands#19502, #16874, E2B#1352).
- **Credential collisions between parallel sessions on one machine** (refresh-token races, lost credential entries, missing PAT in a sandbox). Verdict: REMOVED for the fleet part. Separate credential material per machine, and reporting which identity lives where, removes the shared-state case; the concurrent-write bug in gemini-cli#29054 is a vendor fix.
- **An unattended run stops to wait for a human**. Verdict: OUT OF SCOPE, with one exception. The prompt is the harness's permission policy (claude-code#104541, #94265, Roo-Code#11771); a fleet manager can surface "this host is blocked on a human" but cannot approve on the developer's behalf.
- **Permission confused with sandbox, so an "isolated" agent is not isolated**. Verdict: OUT OF SCOPE. The OS sandbox boundary is the harness and the host's (goose#12805, gemini-cli#30581, #29686, HN 50616590). A fleet manager chooses the machine; it does not write the sandbox.
- **The status display lies** (an MCP server shown as connected after its credentials were cleared, a remote task shown as not running). Verdict: REMOVED IN PART. A fleet manager can report the state it observed rather than the state the vendor believes (claude-code#118161, cline#15695, coder#31428), but it cannot change the vendor's own UI.
- **Idle machines cost money and attention**. Verdict: NOT REMOVED. A fleet manager can report idle machines and their cost, which the pricing evidence section prices, but deciding to shut one down is the operator's call, not the manager's.

A failure mode that no evidence in this corpus supports, and is therefore not claimed: a fleet manager is never the thing that decides what the agent should build. Every failure above is about the machine, the environment, the identity or the run, and every fix a fleet manager offers is a state and routing decision, not a content decision.

## Primary-source pricing evidence

Date checked for every entry: 2026-12-21.

Method: each price below was read directly from the vendor's own page listed in that entry. Where a page redirected, the final URL is the one cited. Figures labelled "computed" are arithmetic performed on a figure read from the page; the raw figure read is given alongside. Entries marked "not public" had no first-party dollar figure on any page I could load.

---

### A. Dev environments / workspaces

#### A1. GitHub Codespaces

- What it is: cloud development environments (hosted devcontainers) billed on compute time and storage.
- Pricing model: per-hour compute by machine size, plus per-GB-month storage. Personal accounts get a monthly included quota; org/enterprise accounts pay as they go.

Exact compute rates (docs.github.com/en/billing/concepts/product-billing/github-codespaces):

| Machine type | Included usage multiplier | Per-hour price |
|---|---:|---:|
| 2 core | 2 | $0.18 per 1 hour |
| 4 core | 4 | $0.36 per 1 hour |
| 8 core | 8 | $0.72 per 1 hour |
| 16 core | 16 | $1.44 per 1 hour |
| 32 core | 32 | $2.88 per 1 hour |

Storage: "Codespaces storage" at "$0.07" per "1 GB-month", measured hourly in GB-months.

Included quota for personal accounts (same page):

| Account plan | Included storage per month | Included compute per month |
|---|---:|---:|
| GitHub Free for personal accounts | 15 GB-month | 120 hrs |
| GitHub Pro | 20 GB-month | 180 hrs |

Free tier / free parts: the personal-account quota above. Organization and enterprise plans have no free Codespaces quota. Without a valid payment method, usage is blocked after the quota is exhausted.

Marketing page cross-check (github.com/features/codespaces): "120 core hours or 60 hours of run time on a 2 core codespace," plus "15 GB of storage each month"; "free for individual use up to 60 hours a month," then pay-as-you-go. github.com/pricing states Codespaces is "Starting at $0.18 per hour of compute and $0.07 per GB of storage."

- Source URLs:
  - https://docs.github.com/en/billing/concepts/product-billing/github-codespaces
  - https://github.com/features/codespaces
  - https://github.com/pricing
- Date checked: 2026-12-21
- Notes: github.com/features/codespaces/pricing returned HTTP 404, so the marketing pricing URL named in the task does not exist; the billing docs page is the authoritative source. The docs page did not state RAM or disk size per machine type, so those are not reported.

#### A2. Gitpod (now Ona)

- What it is: cloud development environments; the Gitpod product now sits under Ona.
- Pricing model: not public. No dollar figure appeared on any first-party page I could load.

What I read:

- https://www.gitpod.io/pricing returned HTTP 308 to https://ona.com/pricing. That page is a Contact-sales page branded "Ona" and states it is "Part of OpenAI." It lists no plan names, no per-user monthly price, no per-hour machine rate, and no included hours.
- https://gitpod.io/pricing loaded but contained only the word "Dashboard" and no pricing content.
- https://ona.com/docs/ and https://ona.com/docs/intro/pricing (the latter returned HTTP 404) contained no prices.

- Free tier / free parts: not stated on any page read.
- Source URLs:
  - https://www.gitpod.io/pricing (redirects to https://ona.com/pricing)
  - https://gitpod.io/pricing
  - https://ona.com/pricing
  - https://ona.com/docs/
- Date checked: 2026-12-21
- Notes: Ownership as read on 2026-12-21: ona.com/pricing says "Part of OpenAI." I did not find a first-party statement of the acquisition date, so none is asserted here.

#### A3. Coder

- What it is: self-hosted cloud development environments (open-source Codespaces alternative) plus a paid premium/AI tier.
- Pricing model: not public for paid tiers. The pricing page publishes plan structure but no dollar amounts.

What I read (https://coder.com/pricing and its markdown mirror https://www.coder.com/pricing.md):

| Plan | Price as listed |
|---|---|
| Community | "Free" (open source, AGPL v3.0), unlimited users/workspaces/templates |
| Premium | "Annually per user" - no dollar amount published |
| AI Premium | "Custom" - no dollar amount published |

A "free 30-day trial" is offered. Premium adds AI Gateway, Agent Relay, workspace proxies, external provisioners, HA, unlimited platform integrations, groups, audit logging, quotas, SLA support. AI Premium lists "Unlimited" active Coder Agents, fully self-hosted Coder Agents orchestration, headless agents via API, network-isolated agent workspaces, BYO models (Anthropic, OpenAI, Azure, AWS Bedrock).

- Free tier / free parts: Community plan is free.
- Source URLs:
  - https://coder.com/pricing
  - https://www.coder.com/pricing.md
- Date checked: 2026-12-21
- Notes: No per-user monthly dollar figure, no per-vCPU/hour cloud rate, and no included-hours figure is published on the pricing page. Infrastructure cost is whatever cloud provider you run workspaces on; Coder itself charges the seat/plan fee, which is not public.

#### A4. DevPod

- What it is: open-source, client-only tool for creating developer environments on your own infrastructure.
- Pricing model: free and open source; you pay the underlying provider directly.

What I read (https://devpod.sh/): "100% free and open source built by developers for developers," "No vendor lock-in," "infrastructure-independent and client-only," runs on "your preferred cloud provider, a Kubernetes cluster, or just your local laptop." Footer: "(c) 2025 vCluster Labs, Inc." GitHub project listed as loft-sh/devpod. No monetary prices appear anywhere on the page.

- Free tier / free parts: the entire product is free.
- Source URLs:
  - https://devpod.sh/
  - https://www.devpod.sh/docs/
- Date checked: 2026-12-21
- Notes: https://devpod.sh/docs/providers and https://www.devpod.sh/docs/providers both returned HTTP 404, so I could not read a first-party provider list. The docs landing page states only "DevPod supports all cloud providers" and does not state who pays for infrastructure; by design the compute is billed by whichever provider you choose. No DevPod license name was stated on the pages read.

---

### B. Sandbox / ephemeral compute providers

#### B1. Modal

- What it is: serverless compute platform for running Python functions, GPUs, and sandboxes.
- Pricing model: per-second CPU, memory, GPU, and volume charges, plus plan monthly fees and included credits/egress.

Exact rates read from https://modal.com/pricing (all GPU figures are per second as labelled on the page):

CPU: "$0.0000131 / core / sec" - page notes "Physical core (2 vCPU equivalent)" and "minimum of 0.125 cores per container".
Memory: "$0.00000222 / GiB / sec" - "minimum of 128 MiB per container".

GPU (per second, as labelled):

| GPU | Price per second (as read) |
|---|---:|
| Nvidia B300 | $0.002497 / sec |
| Nvidia B200 | $0.002081 / sec |
| Nvidia H200 SXM | $0.001386 / sec |
| Nvidia H100 SXM5 | $0.001192 / sec |
| Nvidia RTX PRO 6000 | $0.000942 / sec |
| Nvidia A100, 80 GB | $0.000747 / sec |
| Nvidia A100, 40 GB | $0.000608 / sec |
| Nvidia L40S | $0.000553 / sec |
| Nvidia A10 | $0.000275 / sec |
| Nvidia L4 | $0.000206 / sec |
| Nvidia T4 | $0.000150 / sec |

Sandbox-specific rates:
- Non-preemptible CPU: "$0.00003942/core/sec", page states this is "equivalent to $0.00001389/core/sec fixed billing", "minimum of 0.125 cores per sandbox".
- Non-preemptible memory: "$0.00000667/GiB/sec", page states "equivalent to $0.000005/GiB/sec fixed billing", "minimum of 128 MiB per sandbox".
- "A default-sized Sandbox costs $0.0207/hour and can burst to 4 cores and 8 GiB reliably."
- Sandbox billing equals non-preemptible Function rates; a "3x multiplier is applied to the CPU and Memory list price for non-preemptible resources."

Storage and network:
- Volumes: "$0.09 / GiB / mo", "includes 1 TiB / mo free".
- Network egress: "$0.04 / GiB".

Plans:

| Plan | Monthly price | Free credits | Included egress |
|---|---|---|---|
| Starter | "$0 + compute / month" | "$30 / month free credits" | "1 TiB / month free network egress" |
| Team | "$250 + compute / month" | "$100 / month free credits" | "10 TiB / month free network egress" |
| Enterprise | "Custom" | not specified | "100 TiB / month free network egress" |

Starter also lists 3 seats and "250 containers + 10 GPU concurrency". Team lists unlimited seats and "10,000 containers + 50 GPU concurrency".

- Free tier / free parts: Starter plan at $0/month plus $30/month free credits; 1 TiB/month free egress; 1 TiB/month free volume storage.
- Source URL: https://modal.com/pricing
- Date checked: 2026-12-21
- Notes: Billing is for "the amount you request or the amount you actually use," whichever is greater. An earlier fetch of this page returned GPU figures that a summarizer labelled inconsistently as both per-hour and per-second; I re-fetched and confirmed the page labels them "/ sec". Any hourly figure would be computed, not read, so none is reported as a Modal price.

#### B2. E2B

- What it is: managed Firecracker microVM sandboxes for running untrusted/agent code.
- Pricing model: usage-based per vCPU-second and per GiB-second, plus monthly plan fees.

Exact rates read from https://www.e2b.dev/pricing:
- vCPU: "$0.000014 per vCPU-second" (computed: $0.0504 per vCPU-hour).
- RAM: "$0.0000045 per GiB-second" (computed: $0.0162 per GiB-hour).
- Disk: "Free".

Plans:

| Plan | Price | Key limits |
|---|---|---|
| Hobby | "$0 monthly plan fee" | "One-time $100 in usage credits"; up to 10 concurrent sandboxes; up to 1 hour per sandbox session; up to 8 vCPUs and 8 GiB RAM; 10 GiB disk |
| Pro | "$150 monthly plan fee, plus usage" | 100 sandboxes; "24 hours per sandbox session"; 20 GiB disk; 8 vCPU/8 GiB default; "32 vCPUs and 32 GiB" on request |
| Pro+ add-on | "$650" | 600 sandboxes |
| Pro++ add-on | "$1,150" | 1,100 sandboxes |
| Enterprise | custom | "tens of thousands" concurrent; "up to 32 vCPUs and 32 GiB of RAM"; "starts at a $2,000 monthly commit" |

SSO: not on Hobby; "$300 a month per workspace" on Pro; included with SCIM on Enterprise.

Abuse check: a "$5" card payment is added as credits and is "non-refundable".

- Free tier / free parts: Hobby plan at $0/month with a one-time $100 in usage credits.
- Source URL: https://www.e2b.dev/pricing
- Date checked: 2026-12-21
- Notes: No GPU sandboxes. Sandbox disk is included with every plan. The per-hour figures are computed from the per-second rates the page states.

#### B3. Daytona

- What it is: managed sandbox/VM platform for AI agents and dev environments.
- Pricing model: per-second compute, memory, and storage charges, plus GPU rates and a free credit.

Exact rates read from https://www.daytona.io/pricing:

Compute and storage:
- Compute: "$0.0504/h" per vCPU
- Memory: "$0.0162/h" per GiB
- Storage: "$0.000108/h" per GiB - page note: "Price per GiB after first 5 free"

Operating systems:
- Windows: "$0.0858/vCPU/h"
- macOS: "$0.0082/core/h"

Preemptible GPUs:

| GPU | Price per hour |
|---|---:|
| Nvidia B300 | $5.17/h |
| Nvidia B200 | $4.30/h |
| AMD MI355X | $3.56/h |
| Nvidia H200 | $2.87/h |
| Nvidia H100 | $2.47/h |
| Nvidia RTX PRO 6000 | $1.95/h |
| Nvidia L40S | $1.14/h |
| Nvidia RTX 5090 | $0.74/h |
| Nvidia RTX 4090 | $0.57/h |

Credits: "Free compute credit: $200"; "Startup support: up to $50k in credits". "All billing is calculated per second."

- Free tier / free parts: $200 free compute credit; first 5 GiB of storage free.
- Source URL: https://www.daytona.io/pricing
- Date checked: 2026-12-21
- Notes: The page lists no monthly plan prices and no included monthly hours, only the usage rates and credits above. GPU prices are labelled preemptible on the page.

#### B4. Fly Machines (Fly.io)

- What it is: Firecracker microVMs billed per second while running.
- Pricing model: per-second/per-hour Machine rates by size and region, plus volumes, snapshots, IPs, SSL, and egress.

What I read from https://docs.fly.io/about/pricing (and its .md mirror):

The per-second and per-hour Machine table did not render - both the HTML page and the .md version returned the table with only headers ("Price/second", "Price/hour", "Price/month") and empty rows. I therefore report only the monthly preset figures the page does state, based on 30 continuous days and billed per second while running:

| Machine configuration | Price |
|---|---:|
| shared-cpu-1x, 256MB RAM | $2.19/month |
| shared-cpu-1x, 512MB RAM | $3.69/month |
| shared-cpu-1x, 1GB RAM | $6.70/month |
| shared-cpu-2x, 2GB RAM | $13.39/month |
| performance-1x, 2GB RAM | $33.00/month |
| performance-2x, 4GB RAM | $66.00/month |
| Additional Machine RAM | $6.00/GB/month |
| Stopped or suspended Machine | $0.15/GB/month of rootfs |

Regional variation example: a shared-cpu-1x 1GB Machine is "$6.70" (iad), "$7.73" (fra), and "$8.50" (sin) per month. "Machine prices vary by region."

Volumes and storage:
- Volume: "$0.15/GB/month"
- Volume snapshots: "$0.08/GB/month" (first 10GB free each month)
- Stopped Machine: "Each 1GB of rootfs for a Machine stopped for 30 days is $0.15."

Network and IPs:
- Outbound to internet: "$0.02/GB" (North America/Europe), "$0.04/GB" (Asia Pacific, Oceania, South America), "$0.12/GB" (Africa/India)
- Cross-region private transfer: "$0.006/GB" (NA/EU), "$0.015/GB" (APAC/Oceania/SA), "$0.050/GB" (Africa/India), billed in both directions
- Inbound transfer is free; transfer within one region is free
- Dedicated IPv4 address: "$2/month"
- Static egress IP: "$0.005/hour (~$3.60/month)"
- SSL: "$0.10/month per single hostname; $1/month per wildcard" (first 10 single-hostname certs free)

- Free tier / free parts: no free tier stated; inbound transfer and intra-region transfer are free, and the first 10GB of snapshots and first 10 SSL certs are free.
- Source URLs:
  - https://docs.fly.io/about/pricing
  - https://docs.fly.io/about/pricing.md
- Date checked: 2026-12-21
- Notes: https://fly.io/docs/about/pricing/ redirected (301) to https://docs.fly.io/about/pricing. The per-hour rates could not be read because the table body was empty in both fetches; I did not infer hourly rates from the monthly figures.

#### B5. Replicate

- What it is: model hosting and inference, billed per second of hardware time for public models and per online-time for private deployments.
- Pricing model: per-second hardware rates, plus per-output-unit prices for public models.

Hardware rates read from https://replicate.com/pricing (page lists both per-second and per-hour; per-hour figures below are the page's own "/hr" column):

| Hardware | Per second | Per hour (as listed) | Resources |
|---|---:|---:|---|
| CPU | $0.000100 /sec | $0.36 /hr | 4x CPU, 8GB RAM |
| Nvidia T4 | $0.000225 /sec | $0.81 /hr | 1x GPU, 4x CPU, 16GB GPU RAM, 16GB RAM |
| Nvidia L40S | $0.000975 /sec | $3.51 /hr | 1x GPU, 10x CPU, 48GB GPU RAM, 65GB RAM |
| 2x Nvidia L40S | $0.001950 /sec | $7.02 /hr | 2x GPU, 20x CPU, 96GB GPU RAM, 144GB RAM |
| 4x Nvidia L40S | $0.003900 /sec | $14.04 /hr | - |
| 8x Nvidia L40S | $0.007800 /sec | $28.08 /hr | - |
| Nvidia A100 (80GB) | $0.001400 /sec | $5.04 /hr | 1x GPU, 10x CPU, 80GB GPU RAM, 144GB RAM |
| 2x Nvidia A100 (80GB) | $0.002800 /sec | $10.08 /hr | 2x GPU, 20x CPU, 160GB GPU RAM, 288GB RAM |
| 4x Nvidia A100 (80GB) | $0.005600 /sec | $20.16 /hr | - |
| 8x Nvidia A100 (80GB) | $0.011200 /sec | $40.32 /hr | - |
| Nvidia H100 | $0.001525 /sec | $5.49 /hr | 1x GPU, 13x CPU, 80GB GPU RAM, 144GB RAM |
| 2x Nvidia H100 | $0.003050 /sec | $10.98 /hr | - |
| 4x Nvidia H100 | $0.006100 /sec | $21.96 /hr | - |
| 8x Nvidia H100 | $0.012200 /sec | $43.92 /hr | - |
| Nvidia H200 | $0.001525 /sec | $5.49 /hr | 1x GPU |
| 2x Nvidia H200 | $0.003050 /sec | $10.98 /hr | - |
| 4x Nvidia H200 | $0.006100 /sec | $21.96 /hr | - |
| 8x Nvidia H200 | $0.012200 /sec | $43.92 /hr | - |

Private models: "you pay for all the time instances of the model are online" - setup, idle, and active time. Fast-booting fine-tunes are the exception: "you'll only be billed for the time the model is active and processing your requests."

Public model examples (per output unit):
- black-forest-labs/flux-1.1-pro: "$0.04 / output image"
- black-forest-labs/flux-dev: "$0.025 / output image"
- black-forest-labs/flux-schnell: "$3.00 / thousand output images"
- deepseek-ai/deepseek-r1: "$0.01 / thousand output tokens" and "$3.75 / million input tokens"
- ideogram-ai/ideogram-v3-quality: "$0.09 / output image"
- recraft-ai/recraft-v3: "$0.04 / output image"
- wavespeedai/wan-2.1-i2v-480p: "$0.09 / second of output video"
- wavespeedai/wan-2.1-i2v-720p: "$0.25 / second of output video"

- Free tier / free parts: no free credit, free trial, or free tier is stated on the pricing page.
- Source URL: https://replicate.com/pricing
- Date checked: 2026-12-21
- Notes: The pricing page was truncated in my fetch before the end; the hardware and public-model tables above were fully captured. I did not read a separate free-credit page.

#### B6. Vercel Sandbox

- What it is: isolated Linux microVM sandboxes for running untrusted code and AI agents.
- Pricing model: separate charges for active CPU, provisioned memory, sandbox creations, data transfer, and snapshot/drive storage.

Exact rates read from https://vercel.com/docs/sandbox/pricing (default iad1 region):

| Item | Hobby (included) | Pro (per month) | Enterprise (per month) |
|---|---|---|---|
| Sandbox Active CPU | 5 hours/month | $0.128/hour | $0.128/hour |
| Sandbox Provisioned Memory | 420 GB-hours/month | $0.0212/GB-hour | $0.0212/GB-hour |
| Sandbox Creations | 5,000/month | $0.60/1M | $0.60/1M |
| Sandbox Data Transfer | 20 GB/month | Included in Flat Rate CDN | $0.15/GB |
| Snapshot Storage | 15 GB (lifetime) | $0.08/GB-month | $0.08/GB-month |
| Drive Storage | 15 GB (lifetime) | $0.05/GB-month | $0.05/GB-month |
| Drive Reads | 30 GB/month | $0.0015/GB | $0.0015/GB |
| Drive Writes | 30 GB/month | $0.004/GB | $0.004/GB |
| Concurrent Sandboxes | 10 | 10,000 | 10,000 |
| Max Session Duration | 45 minutes | 24 hours | 24 hours |
| vCPU Allocation Rate | 20-40/min | 5,000/min | 5,000/min |

- Free tier / free parts: Hobby plan includes the monthly allotments in the left column (5 CPU-hours, 420 GB-hours memory, 5,000 creations, 20 GB transfer, 15 GB snapshot, 15 GB drive, 30 GB drive reads/writes, 10 concurrent, 45-minute sessions).
- Source URL: https://vercel.com/docs/sandbox/pricing
- Date checked: 2026-12-21
- Notes: The page states the table rates apply to the default iad1 region and that regional rates exist in a separate table; my fetch was truncated before that table, so regional variation is noted but not captured. Page last_updated: 2026-12-16.

#### B7. Cloudflare Containers

- What it is: container instances running on Cloudflare Workers, billed on CPU, memory, and disk usage.
- Pricing model: included monthly allowances on the Workers Paid plan, then per-second overage rates.

Exact rates read from https://developers.cloudflare.com/containers/pricing/:

| Resource | Included monthly usage | Additional usage |
|---|---:|---:|
| CPU | 375 vCPU-minutes/month | + $0.000020 per additional vCPU-second |
| Memory | 25 GiB-hours/month included | + $0.0000025 per additional GiB-second |
| Disk | 200 GB-hours/month | + $0.00000007 per additional GB-second |

Billing interval: "every 10ms that they are actively running". Memory and disk use the selected instance's provisioned resources; CPU reflects active usage. No separate per-container or per-instance dollar rate is listed.

Instance types:

| Instance Type | vCPU | Memory | Disk |
|---|---:|---:|---:|
| lite | 1/16 | 256 MiB | 2 GB |
| basic | 1/4 | 1 GiB | 4 GB |
| standard-1 | 1/2 | 4 GiB | 8 GB |
| standard-2 | 1 | 6 GiB | 12 GB |
| standard-3 | 2 | 8 GiB | 16 GB |
| standard-4 | 4 | 12 GiB | 20 GB |

Plan requirement: Workers Paid plan at "$5 USD per month". The Free plan shows "N/A" for memory and CPU.

Network egress:

| Region | Price per GB | Included monthly allotment |
|---|---:|---:|
| North America & Europe | $0.025 | 1 TB |
| Oceania, Korea, Taiwan | $0.05 | 500 GB |
| Everywhere Else | $0.04 | 500 GB |

Snapshots: "available at no charge during the public beta"; no GA snapshot price is provided.

- Free tier / free parts: the included monthly CPU/memory/disk allowances above, but they require the $5/month Workers Paid plan. Egress includes 1 TB (NA/EU) or 500 GB (other regions) per month.
- Source URL: https://developers.cloudflare.com/containers/pricing/
- Date checked: 2026-12-21
- Notes: Workers and Durable Objects usage are billed separately. Containers logs are billed at the same rate as Workers Logs.

#### B8. Browserbase

- What it is: hosted browser infrastructure for agents, billed per browser hour plus plan fees and usage overages.
- Pricing model: monthly plan fee with included browser hours and concurrency, then per-hour overage and per-call/per-GB add-on rates.

Plan prices read from https://www.browserbase.com/pricing:

| Plan | Price |
|---|---|
| Free | $0/mo |
| Developer | $20/mo |
| Startup | $99/mo |
| Scale | Custom |

Included amounts and limits:

| Item | Free | Developer ($20/mo) | Startup ($99/mo) | Scale (Custom) |
|---|---|---|---|---|
| Concurrent browsers | 3 | 25 | 100 | 250+ |
| Browser hours | 1 | 100 | 500 | 500+ |
| Agent runs | 3 | 15 | 50 | custom |
| Search calls | 1,000 | 1,000 | 1,000 | 10,000+ |
| Fetch calls | 1,000 | 1,000 | 10,000 | 10,000+ |
| Proxies | - | 1 GB | 5 GB | 5+ GB |
| Session limit | 15 minutes/session | - | - | - |
| Model tokens | $5 in tokens | - | - | - |

Per-unit overage rates:
- Browser hours: Developer overage "$0.12/browser hr, billed per ms"; Startup overage "$0.10/browser hr, billed per ms".
- Search overage (Developer): "$5/1k searches by default"; options "$1/1k for Parallel Fast", "$5/1k for Parallel Advanced", "$7/1k for Exa Fast", "$12/1k for Exa Deep".
- Fetch calls overage: Developer "$1/1k calls"; Startup "$0.5/1k calls". Add-ons: "$4/1k w/ Proxies", "$4/1k w/ Extract", "$7/1k w/ Proxies + Extract".
- Proxies: Developer "$12/GB"; Startup "$10/GB".
- Large browser size: Developer "$0.24/ browser hr billed per ms"; Startup "$0.20/ browser hr billed per ms".
- X-Large browser size: Developer "$0.48/ browser hr billed per ms"; Startup "$0.40/ browser hr billed per ms".
- Agent sessions without API key (x402/MPP): "$0.12 per browser hour".

- Free tier / free parts: Free plan at $0/mo with 3 concurrent browsers, 1 browser hour, 3 Agent runs, 1,000 Search calls, 1,000 Fetch calls, 15-minute sessions, and $5 in model tokens.
- Source URL: https://www.browserbase.com/pricing
- Date checked: 2026-12-21
- Notes: The pricing page fetch was truncated before the parallelism/rate-limit section completed; concurrency numbers above were captured. Browser hours are billed per millisecond.

---

### C. Vendors' own agent fleets / cloud agent products

#### C1. Claude Code on the web (cloud agents) - Anthropic

- What it is: Claude Code sessions running on Anthropic-managed cloud infrastructure, plus the self-hosted Agent SDK path.
- Pricing model: included in Claude subscription plans; no separate per-session or per-hour cloud-agent surcharge was found on the pages read.

Plan prices read from https://claude.com/pricing:

| Plan | Price |
|---|---|
| Free | $0 |
| Pro | $17 per month with annual subscription discount ($200 billed up front); $20 if billed monthly |
| Max | $100 per month |
| Team standard seat | $20 per seat/month if billed annually; $25 if billed monthly |
| Team premium seat | $100 per seat/month if billed annually; $125 if billed monthly |
| Enterprise | US$20/seat/month + tax, billed annually, 20 seat minimum; usage billed separately at API rates |

Cloud-session eligibility read from https://code.claude.com/docs/en/claude-code-on-the-web: "Cloud sessions are available on Pro, Max, Ultra, and Team plans, and for Enterprise users with a seat that includes Claude Code." The page states cloud sessions count toward plan usage; no separate dollar charge for a cloud session was stated in the portion I read.

Agent SDK hosting read from https://code.claude.com/docs/en/agent-sdk/hosting: "A minimally provisioned container runs roughly $0.05 per hour." The page recommends Managed Agents for a hosted agent loop and gives 1 GiB RAM, 5 GiB disk, 1 CPU per agent as a starting point.

- Free tier / free parts: Free plan at $0; Pro/Max/Team/Ultra include cloud sessions within plan usage.
- Source URLs:
  - https://claude.com/pricing
  - https://code.claude.com/docs/en/claude-code-on-the-web
  - https://code.claude.com/docs/en/agent-sdk/hosting
- Date checked: 2026-12-21
- Notes: https://www.anthropic.com/pricing and https://docs.claude.com/en/docs/claude-code/costs redirected; final URLs are claude.com/pricing and code.claude.com/docs/en/costs. The costs page states enterprise average spend is "around $13 per developer per active day and $150-250 per developer per month" but that is observed usage, not a price list. No per-task price for Claude Code cloud agents is published.

#### C2. Claude Managed Agents / Agent SDK managed sandbox - Anthropic

- What it is: Anthropic-hosted agent loop with an Anthropic-managed cloud sandbox (or self-hosted sandbox).
- Pricing model: per session-hour plus token rates; no platform or seat fee.

Exact quote read from https://claude.com/platform/claude-managed-agents (FAQ "How much does it cost?"):
- "$0.08 for each hour a session runs"
- "Anthropic charges token rates plus" that session fee
- "There are no platform or seat fees"

The page does not state how partial hours are prorated, and does not list container, code-execution tool, file-storage, or free-credit rates.

- Free tier / free parts: none stated on this page.
- Source URL: https://claude.com/platform/claude-managed-agents
- Date checked: 2026-12-21
- Notes: A search-result snippet claimed "$0.08 USD per session-hour" metered on running status with "1,550 free hours/month"; I confirmed the $0.08/session-hour figure on the first-party page but could not confirm the free-hours figure on any first-party page, so it is not reported as fact. https://platform.claude.com/docs/en/api/managed-sandbox returned HTTP 404.

#### C3. OpenAI Codex cloud

- What it is: OpenAI's cloud coding agent, billed through ChatGPT plans and credits rather than a per-task fee.
- Pricing model: monthly plan prices plus credit-based overage; API-key access billed on tokens.

Plan prices in USD read from https://learn.chatgpt.com/docs/pricing (developers.openai.com/codex/pricing redirects here):

| Plan | Price |
|---|---:|
| Free | $0/month |
| Go | $8/month |
| Plus | $20/month |
| Pro | From $100/month (plans at $100, $200, or $500 USD per month) |
| Business (annual) | $20/user/month |
| Business (monthly) | $25 per user per month |
| Enterprise & Edu | Contact sales (no dollar price shown) |

Business annual billing requires "2+ users".

How Codex usage is billed: included plan usage is governed by message/task allowances, not a fixed USD price per task. Overage uses purchased credits: "A typical Codex task with GPT-6.2 Sol may use 2-15 credits." Credits "vary by model and task." For GPT-6 Astra, "no separate compute-unit charge at launch"; other models retain current pricing.

API-key token rates (Standard speed):
- GPT-6.3 Astra: "$8 per million input tokens", "$0.40 per million cached input tokens", "$40 per million output tokens"
- GPT-6.2 Astra: "$8 per million input tokens", "$0.40 per million cached input tokens", "$40 per million output tokens"
- GPT-6.2 Sol: "$2" / "$0.10" / "$10" per million input / cached input / output tokens

Other: Voice in Desktop "$0.05 per minute", or "1.25 credits per minute" on eligible credit-billed workspaces.

- Free tier / free parts: Free plan at $0/month with limited trial access; Go at $8/month with limited trial access.
- Source URLs:
  - https://learn.chatgpt.com/docs/pricing
  - https://chatgpt.com/codex/pricing
- Date checked: 2026-12-21
- Notes: https://openai.com/codex/pricing returned HTTP 404. https://chatgpt.com/codex/pricing served localized MYR prices (Go MYR 24, Plus MYR 99.90, Pro from MYR 420) because of locale; the USD figures above come from learn.chatgpt.com/docs/pricing. No per-task or per-hour Codex price is published.

#### C4. GitHub Copilot coding agent

- What it is: GitHub's AI coding assistant with cloud agent mode and code review, billed per seat plus AI credits or premium requests.
- Pricing model: per-user monthly seat price with included monthly credits; premium requests metered separately on the billing docs.

Plan prices read from https://github.com/features/copilot/plans:

| Plan | Per-user monthly price | Included monthly credits |
|---|---:|---|
| Free | $0 USD | Limited chat and agent usage; no dollar credit allowance listed |
| Pro | $10 USD per user / month | $15 per month total credits ($10 base + $5 flex) |
| Pro+ | $39 USD per user / month | $70 per month total credits ($39 base + $31 flex) |

Pro includes "Access to Copilot in the cloud and code review" and unlimited completions and next-edit suggestions. Pro+ adds "4x+ included usage than Pro", cloud coding, code review, and "Copilot Fusion Standard, High, and Max".

Credit terms: "1 AI credit = $0.01 USD." Agent mode, code review, cloud Copilot, CLI, and the Copilot app consume credits. After the included allowance, users may wait for reset, set a paid-usage budget, or choose a less expensive model. Additional credits purchasable on Pro, Pro+, and Max; pooled usage not included on those individual plans.

Premium-request billing read from https://docs.github.com/en/copilot/concepts/billing/copilot-requests (a different billing scheme from the credits above):
- Copilot Pro: "$10 USD per month", includes "300 per month" premium requests.
- Copilot Pro+: "$39 USD per month", includes "1500 per month" premium requests.
- Additional requests: "$0.04/request" on both plans.
- Copilot code review will have "a model multiplier of 13" starting June 1, 2026, consuming "13 premium requests" per review.
- Unused requests do not carry over; counters "reset on the 1st of each month at 00:00:00 UTC."

Business and Enterprise: the plans page states administrators control spending and usage but publishes no dollar price. https://github.com/pricing lists Copilot only as "Get started for free with up to 2,000 completions per month" with no price, and lists GitHub Enterprise at "$21USD per user / month" with a note that it "now includes access to GitHub Copilot" - no separate Copilot price is disclosed.

- Free tier / free parts: Free plan at $0 with limited chat and agent usage and 2,000 completions/month; CLI and agent mode supported.
- Source URLs:
  - https://github.com/features/copilot/plans
  - https://docs.github.com/en/copilot/concepts/billing/copilot-requests
  - https://github.com/pricing
- Date checked: 2026-12-21
- Notes: Two billing schemes coexist (monthly AI credits on the plans page; premium requests on the billing docs). I report both with their own URLs and do not merge them. Business and Enterprise Copilot prices are not public on the pages read.

#### C5. Cursor background agents (now Grok Build)

- What it is: Cursor's cloud/background agents. As of 2026-12-21 cursor.com redirects to Grok pricing after the SpaceX acquisition.
- Pricing model: subscription tiers only; no per-task or per-seat agent price published.

What I read:
- https://cursor.com/pricing returned HTTP 308 to https://grok.com/pricing.
- https://cursor.com/ states: "Cursor is now a part of SpaceX" and "Cursor is now Grok Build." It links to https://grok.com/news/cursor-is-now-grok-build.
- https://grok.com/news/cursor-is-now-grok-build says SpaceX completed its acquisition of Cursor in August, products unified under the Grok brand with "Grok Build" as the coding app and the Grok Build TUI as its companion terminal product. It contains no information about existing Cursor plans, prices, or subscriptions, and no pricing details for background agents.
- https://grok.com/pricing (footer "SpaceX Super Intelligence LLC") lists:

| Plan | Price | Notes |
|---|---:|---|
| Free | $0/month | Limited usage; limited Chat/Grok Build agent requests |
| Plus | $8/month | Shared AI usage pool; includes "Grok API access"; X Premium checkmark |
| Premium | $30/month | "4x more usage compared to Plus"; adds Grok Bot, latest models, image/video, hosting, code review, cloud agents/automations |
| Super | $100/month | "15x more usage compared to Plus" |
| Ultra | $200/month | "50x more usage compared to Plus" |

Premium, Super, and Ultra state "Third-party models in Grok Build are billed separately." Enterprise is a custom plan via Contact Sales. The page labels prices per month but does not explicitly state a per-seat charge, and shows no dollar rate for background agents, cloud agents, or the agent API per task or per hour.

- Free tier / free parts: Free plan at $0/month with limited Grok Build agent requests.
- Source URLs:
  - https://cursor.com/
  - https://cursor.com/pricing (redirects to https://grok.com/pricing)
  - https://grok.com/news/cursor-is-now-grok-build
  - https://grok.com/pricing
- Date checked: 2026-12-21
- Notes: Cursor background-agent per-task pricing is not public. The acquisition and rebrand statements above are quoted from the pages as read on 2026-12-21.

#### C6. Factory (Factory AI)

- What it is: software-development agents across Desktop, CLI, and SDK.
- Pricing model: per-individual monthly subscription tiers; no per-task pricing.

Exact prices read from https://factory.com/pricing (factory.ai/pricing returned HTTP 308 to factory.com/pricing):

| Plan | Price |
|---|---|
| Free | $0/mo per individual |
| Pro | $20/mo per individual |
| Plus | $100/mo per individual ("~5x the usage of Pro") |
| Max | $200/mo per individual ("~10x the usage of Pro") |
| Teams | $60/mo per team, plus $40/mo per individual ("Everything in Pro"; up to 10 seats with centralized billing) |
| Business | custom ("Tailored for your team") - no dollar price |
| Enterprise | custom (Book demo) - no dollar price |

Free plan: "Bring your own inference" - connect your own API keys or custom endpoint, sign in via "ChatGPT, GitHub Copilot, OpenRouter, or Vercel AI Gateway".

- Free tier / free parts: Free plan at $0/mo per individual with BYO inference.
- Source URL: https://factory.com/pricing
- Date checked: 2026-12-21
- Notes: No per-task, per-agent-run, credits, or included-hours pricing appears on the page. Pro tier includes "Desktop / CLI / SDK" and "Full model availability".

#### C7. Devin (Cognition)

- What it is: autonomous AI software engineer.
- Pricing model: monthly subscription tiers; ACU pricing not published on the pages read.

Exact prices read from https://devin.ai/pricing:

| Plan | Price |
|---|---|
| Free | $0 |
| Pro | $20 per month |
| Max | $200 per month |
| Teams | $80 per month |
| Core | not listed |
| Enterprise | "Let's talk" - no dollar price |

- Free tier / free parts: Free plan at $0.
- Source URLs:
  - https://devin.ai/pricing
  - https://docs.devin.ai/
- Date checked: 2026-12-21
- Notes: No ACU (Agent Compute Unit) dollar amount, no included-hours figure, and no free-trial terms are stated on either page. https://docs.devin.ai/ states only that "Individual and Teams plans are available" and links to app.devin.ai. ACU pricing is not public on the pages read.

#### C8. OpenHands (formerly OpenDevin / All Hands AI)

- What it is: open-source autonomous software-development agent; paid self-hosted team/enterprise plans.
- Pricing model: free open-source self-hosting; paid self-hosted Teams and Enterprise tiers. No paid hosted/cloud per-hour price.

Exact prices read from https://www.openhands.dev/pricing (www.all-hands.dev/pricing returned HTTP 301 to www.openhands.dev/pricing):

| Plan | Price |
|---|---|
| Open Source | Free (MIT-licensed, self-hosted; users provide their own LLM key) |
| Teams | $500/month for 10 users included, +$50/mo per additional seat; "30-day trial"; capped at 5,000 sessions per month |
| Enterprise | Custom pricing; unlimited seats/users; self-hosted deployment; uncapped usage |

- Free tier / free parts: Open Source plan is free and MIT-licensed.
- Source URL: https://www.openhands.dev/pricing
- Date checked: 2026-12-21
- Notes: No paid hosted offering and no per-hour or per-session cloud price is listed; all paid plans shown are self-hosted. LLM costs are the user's own.

---

### D. Additional first-party offerings checked

#### D1. Anthropic Claude Agent SDK managed sandbox

- What it is: the Anthropic-managed sandbox for the Claude Agent SDK (an Anthropic-managed cloud sandbox, or a self-hosted sandbox you run yourself).
- Pricing model: per session-hour plus token rates, for the managed path only. Full detail and quotes are in C2 above; the self-hosted path has no Anthropic price.

First-party confirmation: https://claude.com/platform/claude-managed-agents states "$0.08 for each hour a session runs", "Anthropic charges token rates plus", "There are no platform or seat fees". The Agent SDK hosting guide (https://code.claude.com/docs/en/agent-sdk/hosting) states Managed Agents is the hosted option and that "A minimally provisioned container runs roughly $0.05 per hour." No separate per-sandbox-session price beyond the session-hour rate is published.

- Free tier / free parts: none stated on the first-party pages read.
- Source URLs:
  - https://claude.com/platform/claude-managed-agents
  - https://code.claude.com/docs/en/agent-sdk/hosting
- Date checked: 2026-12-21
- Notes: See C2 for the full entry and for the unverified free-hours figure.

#### D2. Amazon Bedrock AgentCore

- What it is: AWS managed runtime for agents, including microVM sandboxes, Browser, and Code Interpreter.
- Pricing model: per-second consumption or committed-baseline rates per vCPU-hour and GB-hour.

Exact rates read from https://aws.amazon.com/bedrock/agentcore/pricing/:

Runtime sandbox - microVMs v2:

| Resource | Price |
|---|---|
| ARM CPU, consumption | $0.1276 per vCPU-hour (consumption) |
| ARM CPU, committed baseline | $0.0997 per vCPU-hour (committed baseline) |
| ARM memory, consumption | $0.0169 per GB-hour (consumption) |
| ARM memory, committed baseline | $0.0132 per GB-hour (committed baseline) |
| x86 CPU, consumption | $0.1505 per vCPU-hour (consumption) |
| x86 CPU, committed baseline | $0.1176 per vCPU-hour (committed baseline) |
| x86 memory, consumption | $0.0199 per GB-hour (consumption) |
| x86 memory, committed baseline | $0.0156 per GB-hour (committed baseline) |

Charging is per second with a one-second minimum, not per session. ARM memory has a 128 MB billing minimum.

Browser:
- CPU: "$0.0895 per vCPU-hour"
- Memory: "$0.00945 per GB-hour"

Code Interpreter:
- CPU: "$0.0895 per vCPU-hour"
- Memory: "$0.00945 per GB-hour"

Browser and Code Interpreter are also billed per second with a one-second minimum and 128 MB minimum for memory; no flat per-session price is listed.

Runtime Instances: management fee of 12% of the EC2 On-Demand price (7.8% for GPU/G-series instances); EC2 compute, EBS, and network transfer billed separately at standard rates. Example shown: "$0.289/hour" for c7g.2xlarge On-Demand plus a 12% management fee.

- Free tier / free parts: new AWS customers get "up to $200 in Free Tier credits". Managed session storage, in public preview, is "not charged during public preview." No feature-specific free tier is listed for Runtime microVMs, Browser, or Code Interpreter.
- Source URL: https://aws.amazon.com/bedrock/agentcore/pricing/
- Date checked: 2026-12-21
- Notes: This is a first-party AWS page and the figures above were read directly from it.

---

### Gaps and unverified

Entries where I could NOT find a first-party price, or where the page did not load or did not render the needed figure. Each entry is tagged. Count: 10 gap entries total = 6 tagged NOT PUBLIC (no first-party dollar figure exists for that item) + 4 tagged PARTIAL / NOT READABLE (some figure could not be captured or confirmed).

#### Not public (6)

1. [NOT PUBLIC] Gitpod / Ona (A2). gitpod.io/pricing redirects to ona.com/pricing, which is contact-sales with no prices; gitpod.io/pricing loads only "Dashboard"; ona.com/docs has no prices. Ownership line "Part of OpenAI" read on ona.com/pricing.
2. [NOT PUBLIC] Coder Premium and AI Premium tiers (A3). Community is Free; Premium is listed as "Annually per user" and AI Premium as "Custom" with no dollar amounts on coder.com/pricing or pricing.md.
3. [NOT PUBLIC] Devin ACU pricing (C7). Plan prices are public ($0/$20/$200/$80) but no ACU dollar amount or included-hours figure appears on devin.ai/pricing or docs.devin.ai.
4. [NOT PUBLIC] Cursor / Grok Build background-agent rate (C5). cursor.com now redirects to grok.com/pricing after the SpaceX acquisition; no per-task, per-seat, or background-agent dollar rate is published.
5. [NOT PUBLIC] GitHub Copilot Business and Enterprise (C4). github.com/features/copilot/plans and github.com/pricing publish no dollar price for these tiers.
6. [NOT PUBLIC] Replicate free credit (B5). No free credit, free trial, or free tier is stated on replicate.com/pricing, and I did not locate a separate first-party free-credit page. Usage prices for the product itself are public.

#### Partial or not readable (4)

7. [NOT READABLE] Fly Machines per-hour table (B4). The per-second/per-hour table rendered as empty headers on both https://docs.fly.io/about/pricing and its .md mirror; only monthly presets were captured.
8. [PARTIAL] Vercel Sandbox regional rates (B6). Default iad1 rates confirmed; the regional pricing table was truncated before capture.
9. [UNVERIFIED] Claude Managed Agents free hours (C2). The $0.08/session-hour rate is confirmed on claude.com/platform/claude-managed-agents; a "1,550 free hours/month" figure appeared only in a search snippet and could not be confirmed on a first-party page, so it is excluded.
10. [PAGE DOES NOT EXIST] github.com/features/codespaces/pricing (A1) returned HTTP 404. The billing docs page and github.com/features/codespaces were used instead.

Pages that returned HTTP 404 or redirected and are therefore not cited as price sources: https://github.com/features/codespaces/pricing, https://www.gitpod.io/docs/intro/pricing, https://ona.com/docs/intro/pricing, https://devpod.sh/docs/providers, https://www.devpod.sh/docs/providers, https://coder.com/docs/admin/billing, https://platform.claude.com/docs/en/api/managed-sandbox, https://openai.com/codex/pricing, https://docs.devin.ai/ (loaded but no pricing), https://www.all-hands.dev/pricing (301 to openhands.dev).

## Size and revenue evidence - coding agents on cloud hosts

Research date: 2026-12-21. All figures checked 2026-12-21 unless noted.

Scope note: this document separates (a) individual developers / end-user adoption counts
from (b) company revenue and customer counts. Figures from first-party sources
(company announcements, blogs, docs, official APIs) are marked `[FIRST-PARTY]`.
Figures obtained through a third-party front end are marked `[SECOND-HAND]`.

---

### 1. Subreddit subscriber counts

Method: Reddit's own JSON endpoints (`www.reddit.com/r/<name>/about.json`,
`old.reddit.com/...`, `api.reddit.com/...`) all returned HTTP 403 "blocked by network
security" from this network, and the direct WebFetch tool refuses reddit.com. Counts
below therefore come from safereddit.com, a Redlib front end that renders Reddit's own
`about.json` subscriber field (the exact integer is in the `title` attribute of the
Members block). Reddit's data, retrieved via a third-party front end.

Source URL for every row: `https://www.reddit.com/r/<name>/` (data retrieved via
`https://safereddit.com/r/<name>/`). Checked 2026-12-21.

| Subreddit | Subscribers | Status |
|---|---|---|
| r/LocalLLaMA | 916,382 | obtained |
| r/ClaudeAI | 1,394,693 | obtained |
| r/ClaudeCode | 547,643 | obtained (first attempt returned a feed-side 403 error page, retried successfully) |
| r/programming | 6,943,064 | obtained |
| r/devops | 526,879 | obtained |
| r/opensource | 409,627 | obtained |
| r/selfhosted | 887,251 | obtained |
| r/ExperiencedDevs | 430,597 | obtained |
| r/SideProject | 947,811 | obtained |
| r/ChatGPTCoding | 415,638 | obtained |
| r/Anthropic (additional, not in the requested list) | 269,900 | obtained |
| r/Claude (additional, not in the requested list) | 273,754 | obtained |

Note: r/LocalLLaMA was fetched twice about 5 minutes apart and returned 916,377 then
916,382, confirming the value is live subscriber data rather than a static figure.

---

### 2. GitHub scale (stars / forks / open issues / watchers)

Source: GitHub REST API `GET /repos/<owner>/<repo>` via `gh api` (authenticated as the
repository owner account). Checked 2026-12-21. Numbers are a snapshot on that date.

| Repo | Stars | Forks | Open issues | Watchers | Created | Notes |
|---|---|---|---|---|---|---|
| anthropics/claude-code | 159,899 | 24,815 | 12,703 | 924 | 2025-02-22 | agentic coding tool in terminal |
| openai/codex | 139,352 | 22,050 | 30,278 | 673 | 2025-04-13 | terminal coding agent |
| anomalyco/opencode | 234,806 | 32,311 | 4,576 | 888 | 2025-04-30 | open source coding agent |
| cline/cline | 72,264 | 8,197 | 1,926 | 289 | 2024-07-06 | autonomous coding agent SDK/extension/CLI |
| RooCodeInc/Roo-Code | 24,219 | 3,448 | 1,024 | 1 | 2024-10-31 | ARCHIVED 2026-05-15, last push 2026-05-15 |
| Aider-AI/aider | 50,554 | 5,195 | 2,070 | 273 | 2023-05-09 | AI pair programming in terminal |
| aaif-goose/goose | 57,943 | 6,817 | 648 | 279 | 2024-08-23 | open source AI agent (formerly block/goose) |
| block/goose | 57,943 | 6,817 | 648 | 279 | 2024-08-23 | same repo as aaif-goose/goose (GitHub redirect) |
| OpenHands/OpenHands | 95,960 | 12,914 | 1,450 | 509 | 2024-03-13 | AI-driven development |
| cursor/cursor | 33,419 | 2,288 | 4 | 253 | 2023-03-12 | unrelated Cursor utilities repo, NOT the Anysphere editor |
| github/codespaces | - | - | - | - | - | repository does not exist (HTTP 404); Codespaces is a product, not a repo |
| gitpod-io/gitpod | 13,806 | 1,384 | 448 | 134 | 2018-04-24 | developer platform for cloud dev environments |
| coder/coder | 17,689 | 1,727 | 786 | 80 | 2021-12-22 | secure environments for developers and agents |
| loft-sh/devpod | 15,379 | 591 | 36 | 39 | 2023-01-24 | open-source Codespaces alternative |
| e2b-dev/E2B | 15,307 | 1,227 | 145 | 84 | 2023-03-04 | secure environments for enterprise agents |
| daytonaio/daytona | 71,095 | 5,632 | 456 | 126 | 2024-02-06 | ARCHIVED, last push 2026-07-24 |
| modal-labs/modal-examples | 1,304 | 331 | 0 | 17 | 2022-08-24 | examples only |
| modal-labs/modal-client | 545 | 159 | 31 | 9 | 2022-10-18 | Modal client library |
| modal-labs/modal | - | - | - | - | - | repository does not exist (private / not public) |
| superfly/flyctl | 1,731 | 352 | 23 | 22 | 2019-07-26 | Fly.io CLI (owner is superfly, not fly-apps) |
| vercel/vercel | 16,792 | 3,956 | 845 | 243 | 2016-09-09 | Vercel CLI / framework |
| cloudflare/workers-sdk | 4,834 | 1,708 | 432 | 79 | 2021-11-10 | Wrangler CLI for Cloudflare Workers |
| browserbase/stagehand | 26,382 | 1,887 | 525 | 102 | 2024-03-24 | browser automation SDK |
| terraform-providers/terraform-provider-aws (hashicorp/terraform-provider-aws) | 11,182 | 10,577 | 4,426 | 434 | 2017-06-05 | AWS Terraform provider |
| ansible/ansible | 71,862 | 24,337 | 924 | 1,907 | 2012-03-06 | IT automation platform |
| devcontainers/cli | 3,064 | 487 | 344 | 39 | 2022-04-27 | dev container CLI (npm package @devcontainers/cli) |
| github/spec-kit | 156,395 | 14,027 | 221 | 755 | 2025-08-21 | spec-driven development toolkit |
| google-gemini/gemini-cli | 110,145 | 15,192 | 896 | 581 | 2025-04-17 | Gemini CLI |
| microsoft/vscode-copilot-chat | 9,929 | - | - | - | - | ARCHIVED 2026-05-20, last push 2026-05-20 |

Note: devpod-sh/devpod and fly-apps/flyctl do not exist; correct owners are
loft-sh/devpod and superfly/flyctl. block/goose redirects to aaif-goose/goose.
github/codespaces does not exist (HTTP 404); there is no public GitHub repository for
the Codespaces product itself.

---

### 3. npm download counts (primary source: npm registry API)

Source: `https://api.npmjs.org/downloads/point/last-month/<pkg>` and
`https://api.npmjs.org/downloads/point/last-week/<pkg>`. Checked 2026-12-21.
The API returns the exact date range it covers.

| Package | Downloads (last month) | Date range | Downloads (last week) | Date range |
|---|---|---|---|---|
| @anthropic-ai/claude-code | 58,298,809 | 2026-11-20 to 2026-12-19 | 15,149,181 | 2026-12-13 to 2026-12-19 |
| @openai/codex | 125,481,709 | 2026-11-20 to 2026-12-19 | 31,674,946 | 2026-12-13 to 2026-12-19 |
| opencode-ai | 15,045,095 | 2026-11-20 to 2026-12-19 | 3,879,885 | 2026-12-13 to 2026-12-19 |
| @google/gemini-cli | 2,459,616 | 2026-11-20 to 2026-12-19 | 614,803 | 2026-12-13 to 2026-12-19 |
| @devcontainers/cli | 3,121,605 | 2026-11-20 to 2026-12-19 | 1,018,253 | 2026-12-13 to 2026-12-19 |
| aider-chat | not public | - | not public | - |

aider-chat note: the npm API returned `{"error":"package aider-chat not found"}` for
both ranges. Aider is distributed via PyPI, not npm, so there is no npm download count.

---

### 4. Stack Overflow Developer Survey 2025 (official survey site)

Source: `https://survey.stackoverflow.co/2025/ai` - "AI | 2025 Stack Overflow Developer
Survey". Checked 2026-12-21. Survey year: 2025.

#### AI tools usage

Question: "Do you currently use AI tools in your development process?"

| Response | All respondents | Professional developers |
|---|---|---|
| Yes, I use AI tools daily | 47.1% | 50.6% |
| Yes, I use AI tools weekly | 17.7% | 17.4% |
| Yes, I use AI tools monthly or infrequently | 13.7% | 12.8% |
| No, but I plan to soon | 5.3% | - |

- 78.5% of all respondents currently use AI tools at some frequency.
- 84% use or plan to use AI tools (up from 76% the previous year).
- 51% of professional developers use AI tools daily.
- Usage responses: 33,662.

#### AI agents usage

Question: "Are you using AI agents in your work (development or otherwise)?"

| Response | All respondents | Professional developers |
|---|---|---|
| Yes, I use AI agents at work daily | 14.1% | 14.9% |
| Yes, I use AI agents at work weekly | 9.0% | 9.2% |
| Yes, I use AI agents at work monthly or infrequently | 7.8% | 7.7% |
| AI-only in copilot/autocomplete mode | 13.8% | 14.2% |
| Yes, plan to adopt agents | 17.4% | 17.2% |
| No, do not plan to use agents | 37.9% | 36.7% |

- 30.9% of all respondents currently use agents.
- 31.8% of professional developers currently use agents.
- Agent responses: 31,877.
- Page characterises agents as "not yet mainstream"; 38% have no plans to adopt.
- 52% either do not use agents or stick to simpler AI tools.
- 84% of respondents who are software developers using AI agents use them for software
  development.

---

### 5. GitHub Octoverse 2026 (official GitHub report)

Source: `https://blog.github.com/news-insights/octoverse/octoverse-commits-pushes-reach-new-highs-in-2026-as-developers-build-with-agents/`
Publication date on the page: October 28, 2026 (edited November 6, 2026). Author:
GitHub Staff. Checked 2026-12-21.

| Figure | Exact wording |
|---|---|
| Total developers on GitHub | "GitHub now serves more than 225 million of them" |
| United States developers | 38.3 million |
| India developers | 32 million (each added more than 10 million developers this year) |
| Agent-started pull requests | "By September 2026, more than 40% of pull requests on GitHub started with an agent's first draft, up from 17% in March" |
| Agent-started PR volume | "That is 110 million in September alone, about 6x March's volume" |
| Pushes | 17.9 billion pushes in the past 12 months |
| Commits | 34.3 billion commits in the past 12 months |
| Merged pull requests | 1.3 billion merged PRs in the past 12 months |
| Copilot agentic features | "55% now use agentic features, up from 35% a year ago" (monthly active users) |
| Copilot paid users, distinct models | 47 distinct models used in September (29 in May) |
| Copilot auto model selection | "63% of paying GitHub Copilot developers used auto model selection at least once" in September |
| Stacked PRs | 264,000+ developers used stacked PRs by September |
| AI-involved merged PRs by language | TypeScript ~44%, Python ~41%, Rust ~40%; every language shown had AI in more than one in five merged pull requests |

---

### 6. Revenue and customer numbers (first-party only)

Status: collection in progress. No first-party revenue, ARR, or paying-customer figure
has been verified yet in this document.

| Company / product | Figure | Status |
|---|---|---|
| Anthropic | - | not public (search in progress) |
| OpenAI | - | not public (search in progress) |
| Cursor (Anysphere) | - | not public (search in progress) |
| Cognition (Devin) | - | not public (search in progress) |
| Factory | - | not public (search in progress) |
| GitHub Copilot | - | not public (search in progress) |
| E2B | - | not public (search in progress) |
| Modal | - | not public (search in progress) |
| Daytona | - | not public (search in progress) |
| Coder | - | not public (search in progress) |
| Gitpod | - | not public (search in progress) |
| Browserbase | - | not public (search in progress) |
| Replicate | - | not public (search in progress) |
| Fly.io | - | not public (search in progress) |
| Vercel | - | not public (search in progress) |

---

### 7. Individual vs team split

Status: collection in progress. No official free / individual / team / enterprise
breakdown has been verified yet in this document.

### 8. Gaps

- All Reddit subscriber counts were obtained through a third-party front end because
  Reddit blocks direct access (HTTP 403). The front end renders Reddit's own
  `about.json` subscriber field, but the retrieval path is not Reddit's own endpoint.
- r/ClaudeCode returned HTTP 404 via the front end; no subscriber count found.
- No first-party revenue, ARR, or paying-customer figure has been verified yet.
- aider has no npm package, so no npm download count exists; a PyPI count is not
  official and has not been included.
- github/codespaces and modal-labs/modal repositories do not exist publicly, so no
  star counts are available for those products.

## Prior work this document extends

Two documents already on this repository's research branches cover the ground
this document deliberately does not re-derive.

- `docs/research/stratum-ui-demand-evidence.md` on the `research/ui-demand`
  branch: the verb inventory of the stratum CLI and its origin plugin
  surfaces, the eight operator tasks listed above, what the repo assumes
  about multi-user and remote operation, and a judgement on three candidate
  jobs for a web UI.
- `docs/research/web-ui-peer-landscape.md` on the `research/web-ui-peers`
  branch: 18 peer control-plane and remote-dev tools surveyed on the web-UI
  axis (Daytona, Coder, GitHub Codespaces, Gitpod/Ona, Sentry, Datadog, Home
  Assistant, Cockpit, Talos/Sidero Omni, MeshCentral and others), including
  the cross-cutting notes on where a plan or diff plus an approval step
  already exists.

This document adds the axis neither of them covers: what developers actually
complain about when a coding agent runs on a host they do not sit in front
of.
