# Stratum's own evidence for a human surface

Status: resolved
Type: research

## Question

What in stratum itself argues for a human-facing surface: which operator tasks are long, which outputs are not machine-readable, and what the ADRs and docs already say about a web UI.

## Comments

### Resolution

Research ticket, resolved AFK. Findings file: `docs/research/stratum-ui-demand-evidence.md` on branch `research/ui-demand` (commit d467bfd). Primary sources only: repo issues, ADRs, design docs, CLI and internal code, README, and the on-disk predecessor bash kit under `references/`.

Headline answers:

- The verb inventory is mostly already machine-readable: `plan`, `graph`, `status`, `inventory`, `doctor` emit one shared JSON envelope (`internal/status/report.go:91-103`). The mutating verbs (`apply`, `update`, `delete`, `start`, `stop`) are text-only and streamed as `[ok]`/`[skip]`/`[warn]` lines. `snapshot list` prints the vendor's raw output verbatim (`internal/apply/snapshot.go:59-64`).
- The operator tasks that force a human to read long text: "did apply succeed on all hosts" (no such answer exists; apply aborts at the first failing machine, `internal/apply/apply.go:63-69`, issue 49), "which machine is drifted and in what way" (status computes `ok/drift/blocked/missing/skipped/fail` but renders a flat table, `cmd/stratum/report.go:227-336`), "which snapshot to roll back to" (no stratum-side registry), "which links are dead" (issues 19 and 61), and silently missing capabilities (issues 108, 70, 65).
- Multi-user or remote operation is contradicted, not merely unsupported: one config dir and one `auth.json` (`cmd/stratum/main.go:127`), no user, role or session concept anywhere in `cmd/` or `internal/`, ADR-008's ownership gate is per-origin-instance rather than per-user, the only service ever sketched stays on the operator's own laptop and is marked "Design proposal, not built" (`docs/design/runtime-secrets.md:67-70`), and issue 119 explicitly excludes "remote hosting, OAuth, or per-client tokens. Stdio only." `docs/design/cli-surface.md:99-101` also forbids a second source of truth, which a server-side credential store would risk.
- ADR-011:169 is the only positive statement about a web UI in the repo: `inventory` "gives the intended web UI its first view", scoped to the inventory job, not fleet administration.
- The predecessor bash kit this repo replaces already had a web console and removed it (`references/GUIDE.md:765`: "Web console - removed; `status.sh` covers fleet health"). The `references/` tree is gitignored, so that is on-disk evidence only, but it is a direct precedent for a CLI-first decision.
- Judgment: (b) live fleet visibility is what the repo's own evidence supports most directly, because the JSON envelopes exist and ADR-011 names it. (a) review and approval of fleet-wide changes has the most reported pain behind it (issue 49 on progress, snapshot output on rollback) but needs new fleet-apply semantics and a new rollback registry. (c) multi-user access is contradicted by the repo's model.
- Commitments a UI must honour: config is the only source of truth (`docs/design/cli-surface.md:99-101`), verbs follow the config axes (ADR-005), no vendor API calls in Go (every remote call goes through `bash origin.sh`), the origin script contract (`config/README.md:257-270`), plan/apply/snapshot semantics, the per-machine lockfile (ADR-003), ADR-006 multiple agents per machine, ADR-008 owned versus adopted delete gating, ADR-009 agent capabilities, and ADR-011's create guard `--allow-unlisted`, which is the only thing standing between a config typo and a duplicate billable machine.
