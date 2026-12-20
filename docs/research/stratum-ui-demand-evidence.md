# What stratum's own evidence says about a web UI

Research question: what evidence exists inside stratum itself (issues, ADRs,
design docs, code shape, CLI surface) about operator friction a web UI would
remove, and about how much of the fleet story the CLI already covers.

Scope note: every claim below is a first-party source in this repo or the
repo's GitHub issues. No external product research is used here. Line
references are to the file as of `main` at commit f5b127a.

---

## 1. The verb inventory

Two surfaces matter: the human CLI (`cmd/stratum/`) and the origin plugin
contract (`config/origins/<name>/origin.toml`, described in
`config/README.md:257-270`).

### 1.1 CLI verbs and who calls them

The authoritative list is `cmd/stratum/main.go:70-120` (the `usage()` text),
mirrored in `README.md:38-47`.

| Verb | Human must read | Machine-readable? | Source |
| --- | --- | --- | --- |
| `config validate` | a list of problem strings, one per line | no | `cmd/stratum/main.go:139` |
| `config show` | a hand-formatted text dump of the resolved fleet (machines, origins, clients, agents, secrets) | no | `cmd/stratum/main.go:144`, printing at `cmd/stratum/main.go:180-224` |
| `kit status` / `kit sync` | text diff of installed kit vs source | no | `cmd/stratum/kit.go` |
| `plugin list` / `eject` / `diff` / `reset` | text | no | `cmd/stratum/plugin.go` |
| `plan` | an ordered step table: `MACHINE KIND TARGET DETAIL` | yes: `--json` emits the same `status.Report` envelope with `steps` | `cmd/stratum/report.go:465-480`, `internal/plan/plan.go:23-33` |
| `graph` | ordered component graph | yes: `--json` | `cmd/stratum/main.go:105` |
| `status` | a machine table `MACHINE ORIGIN RUNTIME COMP STATE` plus per-machine detail blocks | yes: `--json` emits `status.Report` | `cmd/stratum/report.go:227-336`, `internal/status/report.go:91-103` |
| `inventory` | declared-vs-vendor tables, orphans | yes: `--json` | `cmd/stratum/report.go:71` |
| `doctor` | four grouped checks (config, tools, secrets, machines) | yes: `--json` | `cmd/stratum/report.go:110` |
| `apply` | streamed human progress lines: `[ok] machine X applied`, `[skip] component Y unchanged since last apply`, `[warn] ...` | **no** - text only, and the first failing machine aborts the run (`internal/apply/machine.go:172`, `internal/apply/apply.go:63-69`) | `internal/apply/apply.go:73` |
| `update` | `[ok] X updated` / `[skip] ...` lines | no | `internal/apply/update.go:228` |
| `delete` | a y/N prompt plus `[ok] ...` lines | no | `internal/apply/delete.go:89` |
| `start` / `stop` | text, `--all` prints per-origin skips | no | `cmd/stratum/lifecycle.go` |
| `snapshot save` / `snapshot list` | **the origin's raw stdout, printed verbatim** - "The output is the payload - an id, or a JSON list - so print it as the origin wrote it rather than wrapping it in a sentence." | effectively yes for `list` if the origin emits JSON; the Go layer does not normalize it | `internal/apply/snapshot.go:59-64` |
| `version` | one line | no | `cmd/stratum/main.go:36` |

### 1.2 Origin plugin verbs (the fleet-facing surface)

`config/origins/instabox/origin.toml:36-51` enumerates the canonical verbs:
`exists`, `list`, `create`, `start`, `stop`, `delete`, `info`, `exec`, `push`,
`pull`, `ssh-config`, `url`, `snapshot`, `secrets`. The kit refuses a verb a
plugin does not declare (`config/origins/instabox/origin.toml:33-35`).

Two of these are directly UI-shaped today:

- `list [--json]` - vendor-side machines per account, already parsed by
  `stratum inventory` (`internal/status/inventory.go:279`).
- `url <name> <port>` - "public URL of a published port, publishing it first
  when missing (idempotent)" (`config/origins/instabox/origin.toml:43-44`,
  contract at `config/README.md:264-266`). This is the existing
  "give me a link a browser can open" primitive.

### 1.3 What this means for a UI

The read-only half of the CLI is already JSON-first: `internal/status/report.go:91-103`
declares `Report` as "It is data, not text: the CLI renders it once, as a
table, as JSON, or as a one-line summary." A UI could consume `status`,
`inventory`, `doctor`, `plan`, `graph` today with no CLI change.

The mutating half is not: `apply`, `update`, `delete`, `start`, `stop` print
prose and return only an exit code. `apply` also aborts at the first failing
machine (issue 49 below), so there is no "did it succeed on all hosts"
aggregate to read even in text form.

---

## 2. Operator tasks that today need a human to read long text or correlate machines

These are the UI's candidate jobs, each with its evidence.

### 2.1 "Which machine is drifted, and in what way?"

`stratum status` computes this, but the answer is spread over a table plus
per-machine detail blocks plus a summary line. The state vocabulary is
`ok / drift / blocked / missing / skipped / fail`
(`internal/status/report.go:7-16`). The settle order is "remote missing,
then missing secrets, then a failed probe, then drift, then ok"
(`docs/design/implemented/fleet.md:279-280`).

Text output shape (`cmd/stratum/report.go:227-336`): a table with headers
`MACHINE ORIGIN RUNTIME COMP STATE` (plus `REMOTE` when any row has one),
then per-machine labelled facts, then orphans, then graph, then checks, then
`problems`, then a one-line summary, then `next:`.

The summary is one line - "3 machine(s), 1 drift, 1 blocked." - computed by
`internal/status/status.go:169-199`; the drill-down is per machine, so
answering "which one" means reading down the detail blocks.

### 2.2 "Did apply succeed on all hosts?"

No. `apply` prints per-machine lines and stops at the first failure:
`internal/apply/apply.go:63-69` returns `fmt.Errorf("machine %s: %w", ...)`,
so machines after the failure are never attempted.

Issue 49 documents this exactly, on a 7-machine fleet:
> "Apply stops at the first failing machine, so the rest of the fleet is
> never attempted in the same run. Each machine had to be applied separately
> with `stratum apply --host <name>` after the cooldown lifted."

and the live evidence is a raw vendor body, not a fleet-level verdict:
> `[FAIL] instabox API exec on <machine> -> HTTP 409` followed by
> `stratum: machine work1: push exec.env: origin push exited 2`.

The issue's expected behavior asks for "at minimum continue with the
remaining machines and report the cooled-down machine as deferred instead of
aborting the fleet" (issue 49). That is a fleet-progress UI need stated in
the repo's own words.

### 2.3 "What is this machine's component state?"

`status --live` runs each component's probe on the target
(`internal/status/live.go:158`); results land in `MachineRow.Probes`
(`internal/status/report.go:41`, struct at `internal/status/report.go:19-23`).
The default view is a `COMP` count, not a component list - the per-component
detail only appears in the detail block or in `--wide`/`--json`. So the
per-machine component inventory is one verb + one drill-down.

### 2.4 "Which snapshot to roll back to?"

`stratum snapshot list --host NAME` prints the origin's raw output
verbatim (`internal/apply/snapshot.go:59-64`). There is no stratum-side
snapshot registry, no timestamp, no "last known good" marker. A human reads
whatever the vendor CLI printed and decides.

### 2.5 "Which machines exist on the vendor but not in my config?"

`stratum inventory` exists for this and is already JSON-capable; it reports
orphans and sets a `next:` hint ("add the orphan to config.toml, then
stratum delete --host <name>", `internal/status/inventory.go:49`). This job is
solved in data, waiting only for a presentation.

### 2.6 "Did my client links stay alive?"

Not modelled. Issue 19:
> "A machine can be fully provisioned, its server running, and its link dead
> - peer offline, credential revoked, environment unlinked by hand - with
> every stratum verb reporting green."

Issue 61 is the same shape: a T3 link expires after 30 days of inactivity,
but "stratum links a machine once, records it, and then skips the link
forever, so a fleet provisioned over a month ago is silently unlinked on the
T3 side while stratum still considers the link current." The upstream CLI
already returns `expiresAt`, `lastReachedAt`, `status` and `lastError` per
environment (issue 61) - stratum does not yet read them into status.

### 2.7 "Which machines are silently missing a capability the config asked for?"

Three closed issues describe "the component installed, but nothing works",
all fleet-wide to reason about:

- Issue 108: "The agent-browser component installs a browser no agent can
  reach" - the component installs, but the MCP server is never registered
  with the agents on that machine, so "agents cannot drive the browser the
  component just installed".
- Issue 70: "A provisioned T3 host cannot serve its built-in browser" - the
  failure is lazy: "`stratum apply` succeeds, `stratum status` reports the
  environment reachable, and the breakage only appears the first time
  someone opens a browser tab."
- Issue 65: "A provisioned T3 host serves no project, so its agents have
  nothing to work on" - "The only way to give the host a project today is to
  log in by hand and run `t3 project add` on the machine."

These are not "UI-shaped" problems in the dashboard sense, but they are
exactly the "every stratum verb reports green while the thing is broken"
class that a per-machine capability panel would surface.

### 2.8 "What would a fleet-wide change touch?"

`stratum plan` gives an ordered step list with `owners` per step
(`internal/plan/plan.go:23-33`, owner suffix rendered at
`cmd/stratum/main.go:231-241`). Issue 60 quantifies the per-machine cost:
for N machines, N remote invocations, N control-plane invocations, N link
records, and "a fleet apply that aborts part-way leaves machines enrolled
with no way to reuse the already-minted tokens."

---

## 3. What the repo assumes about multi-user and remote operation

The repo assumes **one operator, one control plane, one laptop**. Evidence:

- The client axis is "control-plane plugins that link hosts into
  operator-side apps" (`docs/adr/ADR-001-three-axis-config-model.md:23`):
  "Client plugins stay separate from component plugins because they live on
  the operator side, not the target host."
- Credentials live in one file on one machine:
  `~/.config/stratum/auth.json` (`cmd/stratum/main.go:127`,
  `README.md:60-63`, `config/README.md:262`).
- `docs/design/runtime-secrets.md` is the only doc that contemplates a
  service, and it is explicitly "Design proposal, not built". Its hub
  backend is still "the operator's hub" on "the laptop (control plane)"
  (`docs/design/runtime-secrets.md:3, 11, 18`), with tokens "Stored on the
  laptop in auth.json" (`docs/design/runtime-secrets.md:37-38`) and a
  "tiny `stratum-hub` service" that "binds the tailscale IP only"
  (`docs/design/runtime-secrets.md:69-70`).
- `docs/adr/ADR-008-origin-lifecycle-owned-vs-adopted.md:11` frames the
  operator as a single owner of a personal laptop: "The laptop is a pet:
  long-lived, hand-modified, holding work that exists nowhere else."
- Issue 119 assumes the operator's laptop agents are the callers:
  "Agents on the operator's laptop (Claude Code, Codex, pi) need to work on
  the remote machines that stratum manages."
- No auth, user, team, role, or session concept exists anywhere in the
  tree. `grep` for `multi-user`, `shared control plane`, `team member`,
  `another operator` across `docs/`, `cmd/`, `internal/` returns nothing.

Headless use is explicitly a goal, but headless means "no interactive
human", not "many humans". `docs/design/headless-pairing.md:45`:
> "`approve` approves it headlessly. So no path needs a human."

and `docs/design/headless-pairing.md:757-760`:
> "`--from` batch linking remains open (it would change the kit's
> one-machine-at-a-time apply loop)"

That is the repo's own admission that the apply loop is one machine at a
time.

---

## 4. Existing surfaces a UI could reuse

Already JSON-capable, no code change needed:

| Surface | Envelope | Source |
| --- | --- | --- |
| `stratum status [--live] [--wide] --json` | `status.Report` | `internal/status/report.go:91-103` |
| `stratum inventory --json [--orphans]` | same envelope, `orphans` | `internal/status/report.go:58-62` |
| `stratum doctor --json` | same envelope, `checks` | `internal/status/report.go:82-87` |
| `stratum plan --json` | same envelope, `steps` | `cmd/stratum/report.go:467-479` |
| `stratum graph --json` | same envelope, `graph` | `internal/status/report.go:65-69` |
| origin `list --json` | vendor machines per account | `config/origins/instabox/origin.toml:37` |
| origin `url <name> <port>` | published-port URL | `config/origins/instabox/origin.toml:43-44` |
| origin `info <name> --json` | machine state/address/resources | `config/origins/instabox/origin.toml:39` |
| `snapshot list` | origin's raw stdout (JSON if the origin emits JSON) | `internal/apply/snapshot.go:59-64` |

Live vs persisted state - important for a UI:

- **Persisted**: the lockfile, one per machine, at
  `<config-dir>/locks/<machine>.toml` (`docs/adr/ADR-003-lockfile-per-machine.md:29-30`,
  `internal/lockfile/lockfile.go:74-86`). It records machine, origin, kit
  version, applied timestamp, and per component the axis, version, config
  hash and applied timestamp (`docs/adr/ADR-003-lockfile-per-machine.md:14-22`).
- **Persisted**: client link records at `<state>/client-links/t3/<machine>.json`
  with `environment_id`, `url`, `label`, `linked_at` (issue 19).
- **Computed live**: every `status --live` probe, and the vendor-side
  machine list behind `inventory`. `status` without `--live` is explicitly
  config-side only: "The comparison is config-side only and never touches
  the machine, so it is safe in a plain `status`."
  (`docs/adr/ADR-003-lockfile-per-machine.md:64-66`).
- Drift kinds the UI would have to render: `config`, `unrecorded`, `stale`
  (`docs/adr/ADR-003-lockfile-per-machine.md:58-62`).

Note the lockfile is per machine, on the operator's config dir. A server-side
UI holding credentials would need a different persistence story, or it would
have to be a view onto the operator's own config directory.

---

## 5. What the repo already commits to, which a UI must honor

1. **Config is the source of truth; the CLI is not a second one.**
   `docs/design/cli-surface.md:99-100`: "Config stays declarative files
   (`config.toml` + `auth.json`); the CLI never becomes a second source of
   truth. `doctor` and `status` read, they do not write."
2. **Surface growth is deliberate and slow.** `docs/design/cli-surface.md:108-110`:
   "Do not copy magpie's monolith scale. stratum's surface stays small
   because the fleet config is small; add a verb only when a real deploy
   needs it."
3. **Verbs follow the config axes.** ADR-005: CLI verbs follow the config
   axes - `config`, `machine`, `component`, `client`, `link`, `plugin`,
   `lock`, `secret`, `origin`, `account`, `daemon` (`docs/adr/ADR-005-cli-follows-config-axes.md:13-25`).
   A UI's navigation should mirror those nouns, not invent new ones.
4. **No vendor API calls in Go.** The Go layer contains no `net/http`
   import and no HTTP client (`grep -rn "net/http" cmd internal` returns
   nothing). Every vendor interaction goes through the origin's shell
   adapter: "origin.sh - adapter: canonical verbs -> vendor's CLI"
   (`config/README.md:57`), invoked as `bash <script> <verb> ...`
   (`internal/apply/origin.go:107`). A UI cannot shortcut this; it must
   drive the same adapters or the same Go layer.
5. **The origin script contract** (`config/README.md:257-270`): stdout is
   the result, stderr is diagnostics, exit 0 is ok, `exists` returns 2 for
   API failure (never 1), `url` is idempotent.
6. **Plan/apply/snapshot semantics.** Every mutating verb prints the plan
   steps it will run first and takes `--dry-run` (which is just `plan`)
   (`docs/design/cli-surface.md:102-103`). Snapshot restore is deliberately
   absent from the CLI: "creating a machine from a snapshot stays
   declarative through `origin_settings.snapshot`, so the kit grows no second
   way to create a machine" (`docs/design/cli-surface.md:74-77`).
7. **Lockfile per machine** (ADR-003): config drift is distinguishable from
   reality drift; a secret value is deliberately not part of the config
   hash; `status` distinguishes "never applied" from "applied, then config
   changed" (`internal/status/report.go:37-41`).
8. **Secrets never appear in argv or output**; the staged-file contract
   already enforces it - "the CLI must not add a code path that bypasses
   it" (`docs/design/cli-surface.md:104-106`).
9. **Multiple agents per machine** (ADR-006): agents are components with
   `kind = "agent"`; per-machine `default_agent`; resolution order
   explicit CLI -> machine -> profile -> exactly one installed -> error
   (`docs/adr/ADR-006-multiple-agents-per-machine.md:15-30`).
10. **Origin lifecycle owned vs adopted** (ADR-008): `owned` allows
    create/update/delete; `adopted` refuses `delete` without an explicit
    override, and the lockfile records observation rather than intent
    (`docs/adr/ADR-008-origin-lifecycle-owned-vs-adopted.md:31-40`). A UI
    that offers a delete button must honor this gate.
11. **Agent capabilities** (ADR-009): agents declare capabilities, and
    components ask for a capability rather than naming an agent
    (`docs/adr/ADR-009-agent-capabilities.md:23-35`).
12. **Machine identity** (ADR-011): one machine identity, no `patch` verb,
    and the create guard with `--allow-unlisted INSTANCE:NAME`
    (`docs/adr/ADR-011-machine-identity.md`). A UI that can trigger `apply`
    must expose that guard, because it is the only thing standing between a
    config typo and a duplicate billable machine.
13. **The create guard is the safety story.** ADR-011 documents a near-miss:
    a config edit that made `stratum plan` produce 80 steps and exit 0 with
    no warning, while `apply` would have created a second machine and left
    the real one "absent from config and therefore unreachable by `status`,
    `update` and `delete`."

---

## 6. Places the repo already talks about a web UI or dashboard

Exactly three, and they point in three different directions.

**Wanted (weakly, once):** `docs/adr/ADR-011-machine-identity.md:167-169`:
> "- `stratum inventory`: vendor-side machines per origin, diffed against
> config, reporting match, missing and unlisted. Closes the `plan` blind
> spot and **gives the intended web UI its first view**."

This is the only positive statement about a web UI anywhere in the repo. It
is a follow-up note about `inventory`, not a proposal, and it is scoped to
"its first view" - i.e. the inventory job, not fleet administration.

**Ruled out (in the predecessor kit):** note that `references/` is listed in
`.gitignore:13` ("The bash kit this repo replaces. It is kept on disk as the
source the port was read from, but it is not part of the Go project"), so
these two quotes are on-disk evidence, not tracked source.

`references/README.md:39`:
> "- No interactive menus, no web console"

and `references/GUIDE.md:765`:
> "- **Web console** - removed; `status.sh` covers fleet health."  (the original uses an em dash; it is rendered here as "-" to keep this file ASCII)

The `references/` tree is the bash kit stratum replaces
(`README.md:6-7`: "It replaces a bash kit (`remote-agent-bootstrap`) that
did the same thing in shell; this is the Go rewrite of it"). So the web
console was tried in the predecessor and removed in favour of a status
script. The `references/` kit does, however, install the magpie **web
daemon** on the fleet hosts (`references/README.md:8`: "Installs the Magpie
web daemon as a systemd user service (`--web --lan`)"), which is a
vendor-hosted UI on each machine, not a stratum UI.

**Ruled out for the agent surface, deliberately:** issue 119, "Out of Scope":
> "- HTTP, SSE or streamable HTTP transport, remote hosting, OAuth, or
> per-client tokens. Stdio only."

and in the Problem Statement:
> "an MCP server that exposed fleet administration (`apply`, `delete`,
> config edits) would be a destructive, rarely used surface driven by
> agents instead of the operator"

That last sentence is the repo's clearest statement of its operator model:
fleet administration is a human activity, and stratum does not want agents
driving it.

**Not mentioned at all:** no `dashboard`, no `web UI` (beyond the ADR-011
line), no `console`, no `HTTP API`, no `daemon` of stratum's own. The word
`daemon` in the tree refers to the magpie vendor daemon on a fleet host
(`config/README.md:94`: "Installs the magpie CLI, runs the web daemon when
enabled") and to the `daemon = true` component manifest field
(`docs/adr/ADR-005-cli-follows-config-axes.md:25`).

---

## 7. Judgment on the three candidate jobs

### (a) Review/approval of fleet-wide changes, with progress and rollback point

**Best supported.** The repo has the data and the vocabulary already, and
several issues name the exact gap.

- The plan is already structured and machine-readable (`plan.Step` with
  `machine`, `kind`, `target`, `action`, `detail`, `owners`;
  `internal/plan/plan.go:23-33`). A review screen is a renderer over data
  that exists.
- The drift vocabulary a reviewer needs already exists as three typed kinds
  (`config`, `unrecorded`, `stale`;
  `docs/adr/ADR-003-lockfile-per-machine.md:58-62`) plus a separate
  "never applied" field (`internal/status/report.go:37-41`).
- Approval implies a diff of intent vs reality, which is precisely what the
  lockfile plus drift reporting compute
  (`docs/adr/ADR-010-skip-unchanged-components.md:18-21`: "That makes
  `apply` unable to answer the question an operator actually has - 'is
  anything different from what I deployed?' - in the way Terraform answers
  it.").
- Progress is a known gap with a written ask: issue 49's "continue with the
  remaining machines and report the cooled-down machine as deferred instead
  of aborting the fleet", and issue 60's fleet-scale cost of the
  one-machine-at-a-time loop.
- Rollback point: weak but present. Snapshots exist per origin
  (`config/origins/instabox/origin.toml:46`, `snapshot save|restore|list`),
  `stratum snapshot save/list` exists (`cmd/stratum/snapshot.go`), and
  `delete`/`uninstall` are per-component
  (`internal/apply/delete.go:122-140`). But `restore` is deliberately not a
  CLI verb (`docs/design/cli-surface.md:74-77`), and `snapshot list` is raw
  vendor output with no stratum-side registry
  (`internal/apply/snapshot.go:59-64`). A "rollback point" panel would need
  new state.
- Approval implies more than one person or at least a gate. The repo has no
  user or role concept, so "approval" would initially be a single operator
  reviewing their own diff - which the CLI already supports via `plan` plus
  `--dry-run`.

Caveat: the repo explicitly wants the fleet admin surface to be operator-
driven, not agent-driven (issue 119). A UI that puts `apply` behind a
click is consistent with that; an API that lets agents call `apply` is not.

### (b) Live fleet visibility dashboard

**Supported, and cheapest.** This is the job the repo has already built the
data for and even named.

- ADR-011: "`stratum inventory` ... gives the intended web UI its first
  view" (`docs/adr/ADR-011-machine-identity.md:169`). That is the repo
  pointing at this exact job.
- `status`, `inventory`, `doctor`, `graph`, `plan` all emit one JSON
  envelope (`internal/status/report.go:91-103`). A dashboard is a second
  renderer of `status.Report`.
- The unmet asks are real but each has an identified data source: link
  liveness (issue 19, issue 61 - upstream `t3 environment list --json`
  already returns `expiresAt`, `lastReachedAt`, `status`, `lastError`);
  component version lag (issue 36 - record the declared version in the
  lockfile); fleet-apply progress (issue 49).
- The ADR-011 `inventory` follow-up is already implemented as a verb
  (`internal/status/inventory.go`, `cmd/stratum/report.go:71`), so the "first
  view" already exists in the CLI; a UI would be the second view.

Weakness: `status --live` costs a remote probe per component per machine, so
a dashboard's freshness depends on a network round trip the CLI currently
makes only on demand (`internal/status/live.go:158`). And a dashboard that
is always-on implies a server, which the repo has no shape for (see (c)).

### (c) Multi-user/multi-device access holding credentials server-side

**Contradicted by the repo's evidence.** Not merely unsupported -
contradicted.

- The whole model is one config dir on one machine: `~/.config/stratum/`
  with `config.toml` + `auth.json` (`README.md:60-63`,
  `cmd/stratum/main.go:127`). A server-side credential store would replace
  that with a remote authority the repo has no concept of.
- There is no user, role, session, or auth concept anywhere. The one doc
  that sketches a service keeps it on the operator's own laptop and tailscale
  (`docs/design/runtime-secrets.md:37-38, 67-70`), and it is explicitly
  "Design proposal, not built".
- Origin lifecycle depends on knowing what the operator owns
  (`docs/adr/ADR-008-origin-lifecycle-owned-vs-adopted.md:11`: "The laptop is
  a pet"), and delete gating (`owned` vs `adopted`) is per-origin-instance
  in config, not per-user.
- Issue 119 explicitly excludes "remote hosting, OAuth, or per-client
  tokens" - "Stdio only." The nearest thing stratum has specced to be
  agent-consumable is deliberately local.
- `docs/design/cli-surface.md:99-100` forbids the CLI becoming a second
  source of truth; a server-side credential store plus a local `auth.json`
  is exactly that risk, and the repo has already hit a version of this bug
  with duplicated structure: "Defect: structure duplicated into auth.json"
  (`docs/design/accounts-and-origins.md:28-38`).

### Honest summary

The repo's own evidence supports (b) most directly, because ADR-011 names
`inventory` as "the intended web UI's first view" and the JSON envelopes
already exist. (a) is the strongest *product* job - approval, progress and
rollback are the three things the CLI cannot yet do at fleet scale
(issue 49 on progress, `internal/apply/snapshot.go:59-64` on rollback point)
- but it needs new state for rollback and new apply semantics for progress.
(c) is contradicted: the repo's model is one operator, one laptop, one
`auth.json`, and the one agent-facing surface it has specced deliberately
excludes remote hosting and per-client tokens (issue 119).

If forced to pick one: **(b) live fleet visibility**, using the existing
`status.Report` JSON, is the job the repo's evidence most supports, and it
can be built without a stratum-owned server by rendering the same JSON
locally. (a) is the job with the most *reported* pain behind it and is the
better long-term target, but the repo does not yet have the fleet-apply
progress or the rollback registry that it would need.
