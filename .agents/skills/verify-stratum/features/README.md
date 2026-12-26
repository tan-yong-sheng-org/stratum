# stratum verification map

This directory is the maintained source for verifying the user-facing
behavior of `stratum`. Read the index before driving the CLI, then use the
matching feature file as the recipe.

`stratum` is a CLI, and it has two more surfaces: an MCP server
(`stratum mcp`, JSON-RPC 2.0 over stdio) and a local web UI
(`stratum web`), which serves one page on 127.0.0.1 behind a one-time
token printed in its link. There is no hosted GUI and no remote port: the
web UI is served by the operator's own binary and dies with it. The
harness is a shell script that runs the built binary against a disposable
fleet config and captures stdout, stderr and exit codes as evidence.

## What this map is, and what it is not

The map owns **how to drive** a feature and **what observable end state
proves it works**. It does not own *what the feature does*: that is
`docs/design/implemented/` and `docs/adr/`. When the two disagree, the
design docs describe the behavior and this map describes the drive. A
behavior the code no longer has is a regression to report, not a map entry
to rewrite.

## Baseline preconditions

- `go` on `PATH` and the repo checkout under test.
- `scripts/harness.sh` builds the binary from the working tree, so the
  evidence describes the code as it is now, not a stale build. The
  build goes through `scripts/build-stratum.sh`, which reuses a cached
  binary only when every `.go` file, `go.mod`, `go.sum` and the
  toolchain are unchanged. A changed source always rebuilds.
- The fixture fleet config has one machine (`testbox`) on the `local`
  origin, with one component (`marker`) whose install script writes a
  file. The file is the observable side effect.
- `HOME` is redirected to the run's scratch dir when a FEATURE SCRIPT runs
  the harness, so `~/.stratum` on the operator's machine is never read or
  written. A harness sourced by hand leaves `HOME` alone, because the hand
  driver is its own shell - prefix each command with
  `HOME="$FIXTURE_HOME"` there. The user plugin home (`STRATUM_USER_HOME`)
  is redirected to the fixture in both cases, so `plugin eject` and
  `plugin reset` cannot touch the operator's real plugins.
- Every run starts from a fresh fixture. Nothing carries over between
  runs.
- Never drive an instance that this run did not start.

## Driving conventions

- Run every recipe from the baseline state unless its preconditions say
  otherwise. Re-run `scripts/harness.sh` between recipes that mutate it.
- Treat every command as literal. Keep quoted names and flags unchanged.
- Proof is the command, its stdout, its stderr and its exit code. The
  harness writes all four into the evidence directory.
- A side effect is proof only when it is observed, not when the CLI said
  `ok`. The marker file is read after the apply.
- Report an unreachable path with the attempted command and the unmet
  precondition. Do not report a skipped entry point as verified through a
  different path.
- Never weaken a recipe to make it pass. A failing recipe is a finding.
- `scripts/probe-shell-leak.sh` checks that sourcing the harness leaves
  the calling shell alone. It is not a feature recipe, but it is the
  check that keeps the hand-driving recipe safe to use. Its two check
  processes run in their own process groups, so a harness whose EXIT
  trap hangs can be killed as a group without taking the probe down;
  the groups come from bash's job control, so the probe needs no
  external helper and cannot be broken by a `setsid` that forks. Each
  check child reports the process group it really ran in, and the probe
  cross-checks that report on every run: a missing or wrong report
  means the probe cannot prove which group it would have killed, so it
  exits 2 with `INCONCLUSIVE` instead of reporting a result it did not
  earn. The
  checks are bounded at 45 s and 60 s (`SOURCE_BOUND` and
  `RESOURCE_BOUND` override them) and the markers written after each
  source decide the verdict, so a slow host yields `INCONCLUSIVE`
  rather than a false leak. The same applies to the single-source
  check: a harness killed at the source bound leaves the same traces as
  one that terminated the shell, so the probe records the expiry before
  the kill and reports `INCONCLUSIVE` instead of a leak. Evidence the
  child actually printed - `ERREXIT ON`, `HOME REDIRECTED:` and the
  rest - stays admissible even when the bound fired, so a real leak is
  never reported as `INCONCLUSIVE`. The markers
  decide the re-source check rather than the child's exit status: a
  child that exits 0 has not necessarily kept the caller's EXIT trap.
- `scripts/verify-probe.sh` regression-tests the probe itself, because
  a wrong probe fails quietly: it can call a clean harness clean, or a
  leaking harness clean. It drives the real probe script and checks
  its exit status and both output streams, and it covers the ways the
  probe has been wrong - a forking `setsid`, a child that reports the
  wrong process group, a child that reports none, and a source-bound
  kill that must not become a trap-replacement leak.
- `scripts/verify-probe-portability.sh` regression-tests the probe suite
  for the platforms it was not written on. The suite may run on macOS,
  where three constructs behave differently: `mktemp` can fail and an
  unguarded assignment empties the scratch directory, so every path
  built from it collapses to the filesystem root; `sed -i` is GNU-only,
  and BSD sed treats the substitution as a backup suffix and leaves the
  file UNMUTATED, so the case that depends on the mutation would test
  the wrong thing and pass for the wrong reason; and a Basic Regular
  Expression has no alternation, so `\|` is an undefined escape that
  matches neither alternative. Each case drives the real suite with a
  shim that reproduces the other platform's behaviour, and the shims
  are created by the test rather than committed, so there is one source
  of truth for what the suite does.
- The probe is split by responsibility, because a file that holds
  everything is a file nobody can change safely:
  `probe-shell-leak.sh` drives the checks, `probe-lib.sh` owns the
  process-group machinery, `probe-child.sh` and
  `probe-resourced-child.sh` are the shells that source the harness,
  and `probe-verdict.sh` turns what they observed into the verdict.
- The probe's regression suite is split the same way. `verify-probe.sh`
  is the runner, `verify-probe-lib.sh` is the framework it runs cases
  with, `verify-probe-driving-cases.sh` covers how the probe starts and
  confirms its check children, and `verify-probe-verdict-cases.sh`
  covers what the probe concludes from what they reported.
- The harnesses the cases drive are files, not heredocs:
  `probe-fixture-hang-at-exit.sh` blocks in the EXIT trap, so the
  source succeeds and the shell hangs later, at exit, and
  `probe-fixture-abort.sh` fails on the first source line, so the
  source itself never returns. A fixture written as a heredoc in the
  middle of a case is easy to change by accident and impossible to
  diff, and the shape of a fixture is the thing a reader needs to
  check.

## Proof and skip reporting

- Each feature script prints one `[PASS]`/`[FAIL]` line per assertion and
  ends with a tally. `scripts/run-all.sh` prints the totals per feature.
- Proof artifacts live in `.pi/verify-evidence/<run-id>/<feature>/`:
  `<step>.cmd` (the command), `<step>.stdout`, `<step>.stderr`,
  `<step>.exit`. They survive teardown; the scratch fixture does not.
- Record the feature ID and the entry point used with every artifact.
- Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the
user-visible behavior. It then uses exactly four H2 sections in this
order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists the commands a user runs.
3. `Driving it with stratum` gives the recipe, with preconditions.
4. `Gotchas` lists what makes a recipe fail and what must not be done to
   make it pass.

## Features

| File | User-visible behavior |
|---|---|
| [config.md](config.md) | validate a config directory, see the resolved fleet |
| [plan-apply.md](plan-apply.md) | preview deploy steps, run them, see the component's effect |
| [status-doctor.md](status-doctor.md) | see fleet state, run the checks, find the orphans |
| [plugins-kit.md](plugins-kit.md) | take ownership of a plugin, compare it, put it back |
| [origin-verbs.md](origin-verbs.md) | the local origin's shell verbs and their exit codes |
| [ssh.md](ssh.md) | open a terminal on one machine with the operator's own ssh client |
| [mcp.md](mcp.md) | drive the MCP server over JSON-RPC: list machines, exec, files, start and stop |
| [session.md](session.md) | open a browser, device, terminal or agent session and send input to it |
| [web.md](web.md) | drive the local web UI in a real browser: fleet, sessions, apps, agent chat |

## The feature map

`docs/feature-map.md` is the owner's list of what stratum should do, one
row per ID with the surfaces it is used from and the end state that
proves it. `scripts/verify-feature-map.sh` turns every row into a check
that runs here and prints one line per ID and surface:

```
ID      SURFACE  VERDICT  MODE   NOTE
DEP-1   CLI      PASS     fake   plan, apply and status --live agree on mapbox
```

- `VERDICT` is PASS, FAIL or BLOCKED. A BLOCKED row is a case that did
  not run, and it never counts as a PASS.
- `MODE` says what the check ran against: a real provider (live) or a
  stand-in on this host (fake). CI runs the fake mode only; live mode is
  opt-in and never runs in CI.
- The CLI and MCP rows run the built binary against disposable fleets
  whose origin is a stand-in provider (`scripts/fake/fakebox`). The web
  rows are driven by `scripts/web-map-checks.mjs`, which opens a real
  browser against the real web surface and saves a screenshot for every
  row it drives.
- The stand-ins stand in for a provider, not for the product: the checks
  drive the real CLI, the real MCP server and the real web surface, and
  only the far side of the wire is a stand-in.
- `scripts/run-all.sh` runs the feature scripts and then the map, and
  prints the map's table after the feature verdicts. A FAIL row in the
  map is a finding about stratum, not a broken check, so it is shown but
  never fails the run.

## Not covered here

- Real hosts: the `instabox` and `sandscale` origins, the hosts the `ssh`
  origin points at, and the components that install real software. Those
  need credentials and a provider account, so they are not part of the
  local pass.
- The client axis (`t3`, `herdr-app`): linking needs the vendor CLI and a
  Labs gate, so it is not part of the local pass.
- `stratum delete`: it prompts, and it destroys a machine. The feature
  map's DEP-2 row drives it against the stand-in provider with `--yes`,
  never against a real host.
- Live mode of the feature map: it needs a real fleet and a real host
  (`STRATUM_LIVE_FLEET`, `STRATUM_LIVE_HOST`), so it is opt-in and never
  runs in CI.
