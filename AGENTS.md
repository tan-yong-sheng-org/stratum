# stratum — agent guide

Go 1.24 CLI that manages a fleet of coding-agent hosts from one config.
Module `github.com/tan-yong-sheng/stratum`.

## Read these first

- `README.md` — the three plugin axes (origins / components / clients),
  component kinds, verbs.
- `config/README.md` — **the config contract.** Read before touching
  `config.toml`, `component.toml`, `origin.toml`, secrets, or the schema.
  `config/schema/component.schema.json` is the source of truth for
  per-field descriptions.
- `docs/design/implemented/` — **what the code does today.** Start at
  `docs/design/implemented.md` (index), then `implemented/components.md`
  or `implemented/fleet.md` for the subsystem you are changing.
- `docs/design/capability-matrix.md` — **what works today, per domain**
  (machines, applications, executions, access), each row marked
  implemented, partial, planned or unsupported with the file that proves
  it.
- `docs/plan/` - the in-flight plan of record. Each plan is dated, states a
  verdict per open pull request and the order the work goes in, and names
  what is blocked on the owner. Read the plan for the work in front of you
  before you start it. Read it before promising a capability.
- `docs/process/worktrees.md` — **where to work.** This repo is worked on by
  several agents at once and they share one root checkout; read it before
  creating a worktree, and before removing one.

## Design docs are not current behavior

- `docs/design/proposals/` — design intent and specs for things that are
  unbuilt or partially built. Context for a maintainer, not a spec.
- `docs/adr/` — decision records (why, not what). Read only when the task
  is about that subsystem's design.
- `docs/design/open-questions.md` — open design questions.

## Conventions

- `config validate` must accept the repo's own `config/` directory; run
  `go run ./cmd/stratum config validate config` after changing manifests
  or the schema.
- The kit ships only apps that run on Linux, and stratum manages Linux
  hosts only (`docs/adr/ADR-014-linux-only-hosts.md`). A component
  whose upstream publishes no Linux build does not get shipped, whatever
  else it offers.
- An origin or a component lands in `config/` only after a live test on
  the vendor's free plan (`docs/adr/ADR-015-live-verification-before-shipping.md`).
  Sign up or sign in with the magpie-browser MCP, take the API key from
  the vendor's console, never touch billing, and run the adapter that
  is about to ship against that key. A key that does not work on the
  free plan delays the provider; its code does not land first.
- The config directory is the `[dir]` argument or `$STRATUM_CONFIG_DIR`;
  there is no `--config` flag. For a scratch config dir, `mkdir -p` it
  first, and point `STRATUM_KIT_DIR` at the repo's `config/` so the
  plugin axes resolve without an installed kit:

  ```
  mkdir -p /tmp/stratum-dev && cp config/config.toml /tmp/stratum-dev/config.toml
  STRATUM_CONFIG_DIR=/tmp/stratum-dev STRATUM_KIT_DIR=$PWD/config \
    go run ./cmd/stratum config validate
  ```
- The agent block in `component.schema.json` is `additionalProperties:
  false` — a new agent-contract field needs a schema property, a Go field
  on `AgentContract` (`internal/config/agentcontract.go`), validation in
  `ValidateAgentContract`, and a `{target.*}` entry in
  `internal/config/syncdest.go` if a sync destination should reach it.
- Agent contract directory fields today: `config_dir`, `config_path`,
  `extensions_dir`, `dotfiles_dir`, `skills_dir`, plus `route`/`package`
  command templates. Capabilities are free-form names (ADR-009); validation
  checks only the ones the kit knows.
- Tests live next to the code (`*_test.go`); the suite is
  `go test ./...` (12 packages, ~1400 tests).
- **Shipped plugin files have a token budget: 5000 tokens (20000 bytes)
  max, 4000 tokens is the warning line.** Every file the kit ships
  (`config/origins/*/`, `config/components/*/`, `config/clients/*/`,
  `config/schema/`) is measured by `TestShippedPluginFilesStayWithinBudget`
  in `internal/kit`, with one exception: generated Python bytecode
  (`.pyc`/`.pyo`) is not measured, because it is build output rather
  than source. A file over the limit fails the test suite: **split it
  into a sibling module, do not trim it** - see
  `config/components/agent-context/` for the worked example. Run
  `go run ./cmd/stratum kit budget config` to see the current standings.
- **Every file in the repository has the same token budget: 5000 tokens
  (20000 bytes) max, 4000 tokens is the warning line.** The pre-commit
  hook (`.githooks/`, enable it with
  `git config core.hooksPath .githooks`) blocks a staged file over the
  limit, and CI runs the same check on a pull request, so a commit made
  with `--no-verify` is caught too. A file that was already over the
  line at HEAD may shrink but must not grow. **Split it along a
  responsibility seam, do not trim it** - the hook prints how. The
  thresholds live in `.filesize.json`.
- `.agents/skills/verify-stratum/` drives the CLI and the local origin's
  shell verbs end to end without a real host, and is the scripted proof
  for a change that touches the CLI or a plugin's exit codes. Run
  `.agents/skills/verify-stratum/scripts/run-all.sh`.
- The server checks part of the merge gate: the `test` check has to be
  green before a pull request can merge into `develop` or `main`. See
  `docs/process/merge-queue.md`.
