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
  `internal/apply/sync.go` if a sync destination should reach it.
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
- **The same budget applies to every file in the repo, enforced by git
  hooks.** `.githooks/` holds a pre-commit hook (gofmt on the staged Go
  files, token budget on the staged files) and a pre-push hook (token
  budget over the pushed range, `go build ./...`, `go vet ./...`).
  Activate them once per clone with `git config core.hooksPath
  .githooks`. The gate is a ratchet: a file already over the limit may
  shrink but may not grow, so a legacy file is split when it is next
  touched rather than all at once. CI runs the same check, so the
  budget holds even for a commit that skipped the hooks. Files no agent
  authors are not measured: lockfiles and generated code. See `README.md`
  under "Git hooks".
- `.agents/skills/verify-stratum/` drives the CLI and the local origin's
  shell verbs end to end without a real host, and is the scripted proof
  for a change that touches the CLI or a plugin's exit codes. Run
  `.agents/skills/verify-stratum/scripts/run-all.sh`.
- The server checks part of the merge gate: the `test` check has to be
  green before a pull request can merge into `develop` or `main`. See
  `docs/process/merge-queue.md`.
