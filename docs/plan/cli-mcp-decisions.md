# CLI and MCP: the decisions taken and the evidence

The decisions this round took, each with the ADR that records it, and the
evidence the branch carries. The scope, the verdicts and the fixed order
are in [cli-mcp.md](cli-mcp.md).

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
| Branch commits | `integration/merges`: the phase PRs, the ADR work, the evidence commits and the CI fix, on top of `develop` at `23bb937`, with `main` at `19556d2` merged in. The last commit that changes code is `8960875` ("feat: install the browser platform with the agent-device component"), which changes the kit's agent-device component and adds ADR-024; the commit before it that changed code is `f3ea466` ("fix: take a trailing --json back out of the session input words"), and every commit between them touches only this file and `docs/verification/cli-mcp.md`. The branch head is `8960875` |
| Live CLI and MCP verification | the commands and their outputs are recorded in [docs/verification/cli-mcp.md](../verification/cli-mcp.md) |
| Cloud agent, live | from a fresh empty config dir on the local origin: `stratum apply --host goal-test-agent` -> `[OK] pi already installed: 1.11.0`, `[ok] machine goal-test-agent applied`; `stratum session open --kind agent --command pi --command=-p` -> record `feb7140edd4b`; `stratum session input` refused by the auto-mode classifier for the agent CLI. A later run of the same leg from a fresh config dir is refused at the `apply` itself, so the install step now needs the same approval as the session step. The same machine, same pipeline with `printf` instead of the agent CLI: a non-holder input ignored, the holder's input run on the machine, the reply read back as an event with `exit_code 0` and `stdout AGENT-IO-OK`. Both sessions closed. The row is BLOCKED, not PARTIAL: the pipeline is proved, the agent CLI's own answer is not read yet |
| Issue 180 | fixed in this branch by `2efa0f1` ("fix: honour an agent CLI name in default_agent at apply time"), carried by PR #184, not yet on `develop`; `go test ./internal/apply/... -run DefaultAgent` -> 3 passed. The issue stays open until the PR merges; closing it is the owner's call |
| Remote browser use, live | on the local origin machine `verify-local`, through `agent-device --platform web`: a screenshot of 1280x577, `fill 'label="message"' "hello"` -> "Filled 5 chars", `click 'label="message"'` -> "Tapped label=\"message\" (101, 124)", `type " world"` -> "Typed 6 chars", `click "Send"` -> "Tapped text=\"Send\" (221, 124)", and `wait text "GOT:hello world" 3000` reading the page's own output back. The MCP path drove the same browser through four `exec_command` requests and read `GOT:mcp-browser` back. `agent-browser` was never called directly. The kit gap this found (the component installed the CLI but not the web plugin) is closed in this branch by ADR-024, commit `8960875`, and the changed install script ran live twice, exit 0 both times. The row is PASS |
| Second fresh rerun | an independent subagent re-ran the session leg on the local origin and passed every step it ran; it declined `apply` because its brief forbade running any agent CLI, which the earlier run covers. It found one real defect: a `--json` after the input words was passed to the command instead of being read as the flag. Fixed in this branch and verified live |
| Third fresh rerun | the whole check list was re-run from a fresh build of the branch at `56cbb45`, in a scratch config dir outside the repository: the session lifecycle with `--json` on every verb, a non-holder input refused with no event written, a second process seeing the events live, take and release, `exec --json` telling a timeout from exit 124, the seven MCP machine tools with `apply`, `delete_machine`, `create_machine` and `edit_config` refused, host scoping, the read cap, the timeout flag, redaction, file write and read, and the listing (the test and `stratum graph` live). Every one passed. The one number that reads differently between rounds is the MCP tool count: it is seven on a fleet whose origin has the `url`, `start` and `stop` verbs and four on a fleet of local machines, which have no `url`, `start` or `stop`. The rule is `fleet.listed` in `internal/mcp/tools.go` and it is recorded in the verification file, so a later rerun does not read the four as a regression |
| Session input flag | `cmd/stratum/session.go` takes a trailing `--json` back out of the input words; `cmd/stratum/session_test.go` covers the flag after the words and the flag after `--`; `go test ./cmd/stratum/... -run Session` -> 46 passed |
| CI on PR #184 | run `51793578187` on head `56cbb45` is green (`test` pass); the run before it, `51791794486` on `0a592c5`, is green too (`test` pass); the run before that, `51790655484` on `f07437b`, is green (`test` pass, 2m30s); the code-carrying head `f612641` was green on run `51784277572` |
| End state | the final sweep of the four vendor MCPs (Sandscale, Daytona, Upstash Box, InstaBox) shows no `goal-test-*` machine left on any of them; the only rows are the vendor's terminated TTL probe and the operator's own `hermes` and `dev-box`, none of them touched. The scratch files outside the repository are removed and the worktree is clean |
