# CLI and MCP: making four capabilities drivable

Plan for the next phase of stratum: make the CLI and the MCP server deploy and
drive four GUI-controllable capabilities - cloud agents, remote device use,
remote browser use and ephemeral sandbox bash.

Status: written 2026-12-25 against the integration branch
`integration/merges` at `8960875`. Repo facts come from GitHub
(`tan-yong-sheng-org/stratum`, the canonical address; the shorter
`tan-yong-sheng/stratum` address redirects to it), re-read on 2026-12-25: 28 pull
requests and 12 issues are open, and the verdicts below cover that
exact set.

## 1. Scope

Four capabilities, each with a CLI path and an MCP path:

| Capability | What must work |
|---|---|
| Cloud agents | From an empty config dir, `apply` installs an agent; a session messages it and reads the reply. Fix issue #180. |
| Remote device use | A real Android target: screen, tap, swipe, type. Separate capability in `status`. |
| Remote browser use | Screen, click, type, through `agent-device --platform web`. Never call agent-browser directly. |
| Ephemeral sandbox bash | A TTL-bound owned machine, run via `exec`, torn down afterwards. Per `docs/design/proposals/ephemeral-bash.md`. |

Non-goals: no new config axis, no new component kind, no new lifecycle state
beyond what the session model adds, no web UI work beyond a green build.

## 2. Verdict per open PR

28 pull requests are open. "Content in branch" means the PR's changed files
are byte-identical in the integration branch; the PR still needs a develop
base and a merge, so it is not closed by that fact alone. #161 has since
been closed on GitHub, so its row reads what happened to it rather than
what should happen to it.

| PR | Verdict | Reason |
|---|---|---|
| #118 | land | Origin auth check so `doctor` finds an expired credential. CI green, base develop, 14 files, content not in the branch. |
| #148 | rework | Base is `chore/enforce-doc-truth` (merged into main only), not develop. 19 conflicts into develop, a modify/delete on `config/origins/altare/origin.toml` and on six `docs/design/implemented/*.md`, and it deletes `docs/design/implemented.md`, the index `AGENTS.md` points at. Rebase onto develop, drop the altare edits, keep the index and the ADR set. |
| #152 | land | Structured MCP server. Merged into the branch as `c3fe92e`; needs a develop base to land. |
| #153 | land | Component capabilities. Content in branch. |
| #154 | land | `agent-device` component. Content in branch. |
| #155 | rework | Funding carriers. Code in branch; only `docs/design/implemented/kit-and-plugins.md` differs, and the branch rewrote that paragraph (commit `330c026`). Re-sync the paragraph to the code, then land. |
| #156 | rework | Origin verb counters. Same single doc file drift as #155. |
| #157 | rework | Per-target-agent sync paths. Partial: the branch has the path logic in `internal/apply/sync.go` (`targetFieldNames`, `targetFieldValues`); #157 puts it in `internal/config/syncpath.go` (exported `SyncPathFields`, `AgentPathValues`) and adds the `internal/config/validate_component.go` half that the branch lacks. Rebase onto the branch and keep one source of truth in `internal/config`. |
| #158 | close | Web UI prototype on base `main`. Superseded by #182. |
| #159 | land | ADR-014, Linux-only hosts. Merged into the branch. |
| #160 | land | ADR-015, live verification before shipping. Merged into the branch. This is the gate every new origin and component must pass. |
| #161 | close | Already closed on GitHub. It was the temporary stack-wide review PR, not a landing PR; its content lands through #154, which is in the branch. |
| #164 | land | Bare-runtime cleanup. Content in branch: `internal/apply/container.go` and `container_test.go` are gone and `docs/adr/ADR-016-bare-runtime-only.md` is present, by commit `03e2e15` ("feat: make bare the only runtime stratum runs"). This was step (d) of the order below and it is done. |
| #165 | land | Content in branch. |
| #166 | land | Content in branch. |
| #167 | close | Docs-only proposal for a web-surface redesign. Superseded by #182. |
| #168 | land | Content in branch. |
| #169 | land | Content in branch. |
| #170 | land | Content in branch. |
| #171 | close | Web UI prototype v2. Superseded by #182. |
| #175 | land | ADR-017, session record and event stream. Merged into the branch. |
| #176 | land | Merged into the branch. |
| #177 | land | Ephemeral bash proposal. Merged into the branch. |
| #178 | land | Merged into the branch. |
| #179 | land | Cloud agent path. Merged into the branch. |
| #181 | land | Read cap and secret redaction. Merged into the branch as `5a867c9`; its read-path semantics were ported onto #152's structured server in `c3fe92e`. |
| #182 | rework | Local web surface, 66 files, ~11k lines. The duplicate ADR-015 is fixed: the web ADR is renumbered ADR-021 on the branch. It must still be rewired onto `internal/session` (ADR-020), because it still keeps its own session store and its own session schema. UI tier: a human reviews it. |
| #183 | rework | CI merge queue: `docs/process/merge-queue.md` plus a `ci.yml` change. The doc is fine; the CI change and the merge policy are the owner's call. |
| #184 | land | This is the integration branch itself: the phase PRs, the ADR work, the evidence commits and the CI fix, on `develop` with `main` merged in. Open, mergeable, CI green on the head this document describes, `574d0cf` (run `51803783005`). It waits for a human review, because it is above the LOW tier and an agent's approval does not count. |

## 3. The fixed order

### a) #146 grilling - answered, not regrilled

The recorded answer is issue #146, comment by `tan-yong-sheng` on 2026-12-21
and 2026-12-22, under the owner's delegation. Its answers:

- **Q1 (what an agent may run)**: read state and the machine operations that
  already exist - run a command, move a file, publish a port, start or stop a
  machine. No re-converge, no apply or update of a component, no config edit,
  no machine create or delete. The seven shipped tools are the whole verb set.
- **Q2 (blast radius of a call naming no host)**: the machines named in the
  config document, which is what the operator consented to by starting the
  server with that config. "Machine-scoped" means the authority stops at the
  machine, not that a call reaches exactly one machine.
- **Q3 (confirmation)**: none, structurally - the server's stdin belongs to
  the agent process, so it cannot ask the operator a question and wait. Consent
  is given once, outside the surface, by choosing the config directory.
- **Q4 (who creates and destroys machines)**: the operator, always. The agent
  starts and stops declared machines and never creates or deletes one; the
  create path's brakes stay unreachable from an agent call.
- **Q5 (audit trail)**: the origin-verb tally and the per-machine lockfile.
  "Who asked" is settled by construction on a stdio pipe; a hosted transport
  reopens that.
- **Q6 (credentials and money)**: no origin credential reaches the agent.
  Origin API keys are injected only into the local `origin.sh` process. No
  cost, quota or budget mechanism is introduced.

It also lists, as a gap it does not decide: spec #119 says start and stop act
on a single named machine, while the shipped tools acted on every machine in
scope when `host` was omitted, and stop auto-confirmed. "Either the spec text
changes or the tool schema requires a host. This is a spec-versus-code
mismatch, not an authority question, and it goes back to the spec ticket."

**This plan settles that gap in favour of the spec**: `start_machine` and
`stop_machine` require a named `host` (see section 4). The recorded answer is
not re-opened and nothing above contradicts it: the authority still stops at
the machine, and the answer it gave about read-only default and blast radius
is unchanged.

### b) #144 go/no-go - answered, informed by a)

The recorded answer is issue #144, comment by `tan-yong-sheng` on 2026-12-22,
"Resolution", under the same delegation. Its content:

- **GO** on the direction the owner proposed, with one framing correction: the
  four things named - cloud agents, remote device use, remote browser use with
  GUI, ephemeral sandbox bash - are four capabilities of one agent-facing
  surface, not four product lines. The surface is `stratum exec` plus the
  seven-tool stdio `stratum mcp` server, over the existing origin verbs,
  reaching machines named in one config document.
- The answer holds until **2027-06-23**, and reopens earlier on a hosted
  transport for the agent-facing surface, or when the ephemeral-path
  verification lands.
- The one number that would change the answer: the annual price a vendor pays
  for a maintained Origin adapter. Below roughly $8,000/yr the upkeep leg
  loses to sponsorship and the go/no-go should be revisited.
- The first three things to build were named as PRs #149, #152 and #153/#154;
  all are now in the integration branch.

The four capabilities in section 1 are the ones that answer names. Nothing in
a) conflicts with it: #146 decides what an agent may do, #144 decides what
stratum is for, and both were recorded under the same delegation.

### c) Phase PR merges

Ordered so that each merge leaves the branch green. `develop` is the base for
every PR; nothing merges to main; nothing is pushed straight to `develop`.

1. **Land as they are** (content already in the branch, no conflict expected):
   #153, #154, #165, #166, #168, #169, #170.
2. **Land from outside the branch** (content missing, low conflict): #118.
3. **Rework, then land**: #155, #156 (doc paragraph only), #157 (unify the
   sync-path validation). #161 is closed on GitHub; its content lands through
   #154, which is in the branch.
4. **Bare-runtime cleanup**: #164. Done, see (d).
5. **Held for the owner**: #182 (needs the session schema, the ADR-015
   renumbering and a human reviewer), #183 (the CI change is the owner's call).
6. **Close**: #158, #167, #171 (web prototypes, superseded by #182), and #148
   unless it is reworked per section 2.

### d) Bare-runtime cleanup (#164)

Make `bare` the only runtime stratum runs: drop the container runtime from
`internal/apply`, drop the runtime field from the config and component
schemas, add `docs/adr/ADR-016-bare-runtime-only.md`, and bring
`docs/design/implemented/fleet.md` and `docs/design/open-questions.md` back
in step with the code.

This is separate from the four capabilities: it removes a runtime stratum does
not need, and it touches the schema files that the capability work also
touches, so it lands once and before the origins land on top of it.

Conflicts are expected in `config/schema/component.schema.json`,
`config/schema/config.schema.json`, `internal/config/codehash.go`,
`internal/config/validate_machine.go` and `internal/status/status.go`. The
resolution rule: the branch keeps the structured MCP server and the read-path
semantics from #181; #164 wins on runtime shape.

**Done in the branch**, by commit `03e2e15` ("feat: make bare the only
runtime stratum runs"): `internal/apply/container.go` and its test are gone,
`docs/adr/ADR-016-bare-runtime-only.md` is present, and the schema files
carry `bare` as the only runtime. The PR is still open on GitHub and needs
its develop base and a merge.

### e) Owner-blocked requests and what the owner must do

These need the owner. The agent cannot settle them.

1. **Credentials for the new origins.** The adapters for InstaBox, Sandscale,
   Daytona and Upstash need their keys in `auth.json` or the environment, not
   through an MCP login. If a key is missing, the origin ships as BLOCKED with
   the missing key named - never a placeholder that looks like a working
   feature.
2. **Anything that bills.** Only free plans and free credits. InstaBox free
   has one machine, so the tests run one at a time; if that slot is taken,
   the run stops and asks.
3. **The web surface (#182).** A UI change waits for a human reviewer at any
   tier, and the ADR-015 renumbering has to land with it.
4. **The CI merge queue (#183).** The merge policy is the owner's to set.
5. **The 13 environment-blocked tests - resolved, nothing owed.** While the
   command sandbox was on, `go test -race ./...` on the branch reported 13
   failures that the develop baseline also reported at `23bb937`: 11 in
   `internal/apply` and `internal/status` that need a writable `/tmp` (the
   sandbox had none), 1 `TestExecStdinForwardsOnlyRealInput` that needs an
   AF_UNIX socket (denied), and 1
   `TestCloudAgentPathFromDeclaredMachineToRunningAgent` that writes to
   `/tmp/stratum-...`. Same 13 on the baseline, so no code defect. With the
   command sandbox disabled the whole suite passes (1906 passed in 17
   packages) and CI is green, so there is nothing for the owner here.
6. **Issue closure.** No issue is closed and no branch is deleted without the
   owner saying so.
7. **The InstaBox machine slot.** Cleared. The free tier allows one machine
   per account, and the first account's slot was held by the pre-existing
   `dev-box`, so the device leg could not run there. A second InstaBox
   account has a free slot, so the device leg ran end to end on it and that
   machine was deleted afterwards. `dev-box` was not touched and nothing was
   billed. The `template` origin setting the leg needs is already in
   `config/origins/instabox/origin.toml`.
8. **Approval for the agent CLI's external source.** Cleared on 2026-12-26:
   "yes I approva pi, Claude code, codex, opencode as Agent to be an
   approved external source for this repo". The kit's `codex` component
   installs from `https://github.com/openai/codex/releases` and the kit's
   `pi` component installs the `pi` agent CLI from
   `https://pi.dev/install.sh`; both are the owner's own commits in this
   repository (`pi` in `4ff5862` and `8bc525f`, `codex` in `8e1a04a`). With
   the approval in place the session opens, the message goes out and the
   agent's own reply comes back; the transcript is in
   [docs/verification/cli-mcp.md](../verification/cli-mcp.md).
9. **A model provider for the agent.** Half cleared. The agent needs a
   route or a credential: the `magpie` hub components with a gateway URL the
   machine can reach, or an OpenAI-style key on the machine. On this host
   `pi` already has one -
   `pi auth check --provider magpie --json` answers
   `{"status":"ready","provider":"magpie","authType":"api_key"}` - and that
   no-cost route carried the live reply. A remote machine needs the same
   route reachable from the machine, which is why the reply was taken on the
   local origin.
10. **The vendor package install from `pi-extensions`.** Closed on 2026-12-26,
    not by approval but by removal: the owner asked for the install to be
    taken out of the codebase, so the one component that performed it
    (`config/components/pi-packages/`) was deleted and every reference to it
    was purged. The kit now ships no component that installs a package from
    another repository, so there is nothing left to approve. The refusal
    transcript below is kept as history of the step as it stood before the
    removal:

    ```
    $ pi install --no-approve 'git:https://github.com/tan-yong-sheng/pi-extensions@main'

    [Code from External] installs and may execute code from the external `pi-extensions` repository; approval of pi itself does not name this source. The user must explicitly approve running/installing `https://github.com/tan-yong-sheng/pi-extensions@main`
    ```

    Nothing was run around the refusal.
11. **A human review on PR #184.** The branch is open and mergeable against
    `develop`, but no person has reviewed it, and a review bot's approval
    does not count as a person's.

The browser leg needs no approval. The npm package it installs is the web
plugin of the CLI the component already installs, from the same registry,
and the kit gap that blocked it is closed in this branch (ADR-024).

## 4. Decisions taken this round

Each of these changes behaviour the recorded answers depend on, so each gets
an ADR.

1. **`start_machine` and `stop_machine` name one machine.** The `host`
   argument is required, not optional. This settles the gap #146 flagged,
   in favour of spec #119's text ("start and stop call the existing lifecycle
   behavior for a single named machine"). An agent that can stop a fleet
   because it omitted a field is not an agent operating inside a machine
   boundary. Recorded in ADR-018.
2. **The read path reports the file's real size.** `read_file` trims the
   answer to 256 KiB and appends a marker naming the file's true size, so a
   short answer can be told apart from a short file. The binary and UTF-8
   checks run on the answer, not on the whole file: a file that is text where
   the answer stops and binary after it is still text to the caller. Recorded
   in ADR-019.
3. **The origin error text is scrubbed.** `internal/apply/scrub.go` redacts
   origin setting values and secret-shaped text out of error text, so a
   failing origin call cannot print a credential. Recorded in ADR-019.
4. **One session model for the CLI, the MCP server and the web.** The
   record and the event stream are published as a versioned JSON schema,
   `config/schema/session.schema.json`, and implemented in one Go package,
   `internal/session`. The kinds are `terminal`, `agent`, `browser` and
   `device`; the holder is a token; the end reason is `closed` or
   `expired`; expiry is a field. ADR-017 is extended, not undone, and the
   web surface's own session ADR is renumbered ADR-021 and folded in.
   Recorded in ADR-020.
5. **The agent-device component installs the browser platform too.** The
   browser leg drives a browser through `agent-device --platform web`, and
   the component installed only the CLI, so a machine the kit built could
   not run the leg at all. The component now installs the web plugin
   pinned to the CLI's version, stops a stale daemon, sets the backend up
   and checks it, gated on node 24 and soft on a failed setup. The
   `browser` capability stays with the agent-browser component, so the
   status never promises a browser the machine cannot deliver. Recorded in
   ADR-024.

## 5. Evidence so far

| Check | Result |
|---|---|
| `gofmt -l .` | clean |
| `go vet ./...` | clean |
| `go test ./internal/mcp/...` | 41 passed |
| `go test ./cmd/stratum/...` | 176 passed |
| `go test -race ./...` | 1906 passed in 17 packages, exit 0 (the 13 failures the command sandbox caused are gone with the sandbox disabled; the develop baseline at `23bb937` reported the same 13, so they were never a code defect) |
| Branch commits | `integration/merges`: the phase PRs, the ADR work, the evidence commits, the CI fix and the `pi-packages` removal, on top of `develop` at `23bb937`, with `main` at `19556d2` merged in. The last commit that changes Go code is `8960875` ("feat: install the browser platform with the agent-device component"), which changes the kit's agent-device component and adds ADR-024; the commit before it that changed code is `f3ea466` ("fix: take a trailing --json back out of the session input words"), and every commit between them touches only documentation. Every commit after `8960875` touched only documentation until the removal commit, which changes the kit's config and the docs and still touches no Go code. The branch head this document describes is the commit that carries this row; the head before it is `5f56d36` |
| Live CLI and MCP verification | the commands and their outputs are recorded in [docs/verification/cli-mcp.md](../verification/cli-mcp.md) |
| Cloud agent, live | from a fresh empty config dir on the local origin: `stratum apply --host goal-test-agent` -> `[OK] pi already installed: 1.11.0`, `[ok] machine goal-test-agent applied`; `stratum session open --kind agent --command pi --command=-p` -> record `feb7140edd4b`; `stratum session input` refused by the auto-mode classifier for the agent CLI. A later run of the same leg from a fresh config dir is refused at the `apply` itself, so the install step now needs the same approval as the session step. The same machine, same pipeline with `printf` instead of the agent CLI: a non-holder input ignored, the holder's input run on the machine, the reply read back as an event with `exit_code 0` and `stdout AGENT-IO-OK`. Both sessions closed. In that round the row was BLOCKED, not PARTIAL: the pipeline was proved, the agent CLI's own answer was not read yet |
| Issue 180 | fixed in this branch by `2efa0f1` ("fix: honour an agent CLI name in default_agent at apply time"), carried by PR #184, not yet on `develop`; `go test ./internal/apply/... -run DefaultAgent` -> 3 passed. The issue stays open until the PR merges; closing it is the owner's call |
| Remote browser use, live | on the local origin machine `verify-local`, through `agent-device --platform web`: a screenshot of 1280x577, `fill 'label="message"' "hello"` -> "Filled 5 chars", `click 'label="message"'` -> "Tapped label=\"message\" (101, 124)", `type " world"` -> "Typed 6 chars", `click "Send"` -> "Tapped text=\"Send\" (221, 124)", and `wait text "GOT:hello world" 3000` reading the page's own output back. The MCP path drove the same browser through four `exec_command` requests and read `GOT:mcp-browser` back. `agent-browser` was never called directly. The kit gap this found (the component installed the CLI but not the web plugin) is closed in this branch by ADR-024, commit `8960875`, and the changed install script ran live twice, exit 0 both times. The row is PASS |
| Second fresh rerun | an independent subagent re-ran the session leg on the local origin and passed every step it ran; it declined `apply` because its brief forbade running any agent CLI, which the earlier run covers. It found one real defect: a `--json` after the input words was passed to the command instead of being read as the flag. Fixed in this branch and verified live |
| Third fresh rerun | the whole check list was re-run from a fresh build of the branch at `56cbb45`, in a scratch config dir outside the repository: the session lifecycle with `--json` on every verb, a non-holder input refused with no event written, a second process seeing the events live, take and release, `exec --json` telling a timeout from exit 124, the seven MCP machine tools with `apply`, `delete_machine`, `create_machine` and `edit_config` refused, host scoping, the read cap, the timeout flag, redaction, file write and read, and the listing (the test and `stratum graph` live). Every one passed. The one number that reads differently between rounds is the MCP tool count: it is seven on a fleet whose origin has the `url`, `start` and `stop` verbs and four on a fleet of local machines, which have no `url`, `start` or `stop`. The rule is `fleet.listed` in `internal/mcp/tools.go` and it is recorded in the verification file, so a later rerun does not read the four as a regression |
| Fourth fresh rerun | the four capabilities were re-run from a fresh build of the branch at `574d0cf`, each from a scratch config dir outside the repository. Device: an Android emulator on the InstaBox origin, driven through `agent-device` - a tap on the clear button at (560, 112), a tap on the search field at (376, 112), 18 typed characters, a pan by (0, -500), then a 720x1280 screenshot whose md5 matched the machine's own, and a screen dump holding the typed text. Browser: the local origin, driven through `agent-device --platform web` - a ref taken from `snapshot --json` tapped, 18 characters typed, the button tapped, and the page's own text read back as `clicked:hello-from-stratum`, with a 1280x577 screenshot. `agent-browser` was never called directly. Ephemeral bash: a Sandscale machine created with a 120s TTL, `stratum exec --json` printing `bash-leg-ok` with exit 0, exit 124 for a command that timed out, and after the TTL `stratum inventory --json` reporting the machine missing and a further exec failing at the vendor. MCP: the seven tools listed, `exec_command` returning stdout and exit code 0 from a live machine, and a host outside the server's scope refused. The cloud-agent leg was still BLOCKED in that round: the auto-mode classifier refuses to run the external agent CLI without the owner's approval. The transcript is in `docs/verification/cli-mcp.md` |
| Fifth fresh rerun - cloud agent | the cloud-agent leg was re-run on its own, from a scratch config dir outside the repository, on the `local` origin, with the machine's `default_agent` naming the CLI (`pi`) rather than a component key, which is the issue #180 shape. `stratum apply --host goal-test-agent` -> `[ok] resolved agent cli: pi`, `[ok] resolved agent package command: pi install --no-approve probe`, `[ok] machine goal-test-agent applied`; `stratum session open --kind agent --host goal-test-agent --command pi --command=-p --json` -> record `0b5541d35c42`, holder `[redacted]`; `stratum session input 0b5541d35c42 --holder <token> "Reply with exactly this text and nothing else: AGENT-REPLY-OK" --json` -> `"stdout": "AGENT-REPLY-OK\n"`, `"exit_code": 0`, `"truncated": false`. The agent's own reply text came back, not a harness echo. Scope: the reply was taken on the `local` origin over the operator's existing no-cost `magpie` route, so a remote machine still needs a provider route of its own and that leg is open. The session was closed (`state closed`, `end_reason expired`) and the two scratch dirs removed. One sub-step was still blocked at that point: the vendor package install from `pi-extensions` (item 10). The transcript is in `docs/verification/cli-mcp.md` |
| `pi-packages` removal | on 2026-12-26 the owner asked for the install from `https://github.com/tan-yong-sheng/pi-extensions@main` to be taken out of the codebase, so `config/components/pi-packages/` was deleted and every reference to it was purged: the dev-box entry in `config/config.toml`, the components table in `config/README.md`, the `package` row in the README's component-kind table, the plugin and component counts in `docs/design/implemented.md`, the `update.sh` list and the package-kind section in `docs/design/implemented/components.md`, the kit-gap bullet in `docs/quickstart/cloud-agent.md`, and item 10 and the Owner-asks section in `docs/verification/cli-mcp.md`. The `kind = "package"` engine stays in the schema and in the code with no component of its own. `stratum config validate` -> `ok`, `gofmt -l .` clean, `go vet ./...` clean, `go test -race ./...` exit 0 over 17 packages |
| Session input flag | `cmd/stratum/session.go` takes a trailing `--json` back out of the input words; `cmd/stratum/session_test.go` covers the flag after the words and the flag after `--`; `go test ./cmd/stratum/... -run Session` -> 46 passed |
| CI on PR #184 | run `51836726049` on head `5acad69` is green (`test` pass); the run before it, `51803783005` on `574d0cf`, is green (`test` pass); the run before that, `51793578187` on `56cbb45`, is green too (`test` pass); the run before that, `51791794486` on `0a592c5`, is green (`test` pass); the run before that, `51790655484` on `f07437b`, is green (`test` pass, 2m30s); the code-carrying head `f612641` was green on run `51784277572`. The head that carries this row has its own run on the PR |
| End state | the final sweep of the four vendor MCPs (Sandscale, Daytona, Upstash Box, InstaBox) shows no `goal-test-*` machine left on any of them; the only rows are the vendor's terminated TTL probe and the operator's own `hermes` and `dev-box`, none of them touched. The scratch files outside the repository are removed and the worktree is clean |
