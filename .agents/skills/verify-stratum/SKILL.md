---
name: verify-stratum
description: "Drive the stratum CLI and the local origin's shell verbs the way an operator does, and capture proof (stdout, stderr, exit code, side effect). Use for /verify-stratum, 'verify stratum', 'prove the CLI behaves', or when a change touches cmd/stratum, internal/apply, internal/plan, internal/status, or config/origins/*."
---

# Verify stratum

`stratum` is a Go CLI that manages a fleet of coding-agent hosts from one
config directory. Its user-visible surface is the command line: verbs,
their output, their exit codes, and the side effects they leave on a
host. The plugins under `config/` are shell scripts whose exit codes are
a contract with the Go kit.

This skill proves that surface without a real host, a real provider
account or any credential: the `local` origin is the operator's own
machine, so a whole fleet config can be driven locally.

Read `features/README.md` before driving anything. It is the index, and
it holds the preconditions, the proof standard and the feature list.

## Launch and drive

Run the whole pass:

```
.agents/skills/verify-stratum/scripts/run-all.sh
```

Run one feature:

```
.agents/skills/verify-stratum/scripts/verify-plan-apply.sh
```

The `probe` feature regression-tests the shell-leak probe itself, so a
broken probe cannot pass unnoticed:

```
.agents/skills/verify-stratum/scripts/verify-probe.sh
```

The `probe-portability` feature regression-tests the probe suite for
the platforms it was not written on, so a suite that only works on
GNU/Linux cannot pass unnoticed:

```
.agents/skills/verify-stratum/scripts/verify-probe-portability.sh
```

The `ssh` feature drives the interactive terminal with the operator's own
ssh client, against a fake ssh client on `PATH`: the point is the
contract - the command line, the config file, the exit code - not a
real session.

```
.agents/skills/verify-stratum/scripts/verify-ssh.sh
```

The feature map is the owner's list of what stratum should do, one row
per ID with the surfaces it is used from and the end state that proves
it. `scripts/verify-feature-map.sh` turns every row into a check that
runs here and prints a table: ID, surface, PASS / FAIL / BLOCKED, and
whether the check ran against a real provider (live) or a stand-in on
this host (fake). A BLOCKED row is a case that did not run, and it never
counts as a PASS.

```
.agents/skills/verify-stratum/scripts/verify-feature-map.sh
```

`run-all.sh` runs the feature scripts and then the map, and prints the
map's table after the feature verdicts. A FAIL row in the map is a
finding about stratum, not a broken check, so it is shown but never
fails the run. The map script exits non-zero only when the harness
itself could not run.

The CLI and MCP rows run the built binary against disposable fleets
whose origin is a stand-in provider (`scripts/fake/fakebox`). The web
rows are driven by `scripts/web-map-checks.mjs`, which opens a real
browser against the real web surface and saves a screenshot for every
row it drives. The stand-ins stand in for a provider, not for the
product: the checks drive the real CLI, the real MCP server and the
real web surface, and only the far side of the wire is a stand-in.

Live mode runs the same script against a real fleet. It is opt-in,
never runs in CI, and every row that can drive a real provider does:

```
STRATUM_VERIFY_MODE=live STRATUM_LIVE_FLEET=<fleet dir> \
  STRATUM_LIVE_HOST=<machine name> \
  .agents/skills/verify-stratum/scripts/verify-feature-map.sh
```

`STRATUM_LIVE_FLEET` must name a dedicated test fleet, never the
operator's own config dir - the script refuses the default config dir
outright, because DEP-2's CLI row deletes the machine it is given and
live sessions and records accumulate under the fleet. Each row may name
its own host so one machine can carry more than one capability:
`STRATUM_LIVE_HOST_DEP1`, `_DEP2`, `_AGENT`, `_BROWSER`, `_DEVICE` and
`_MCP` all default to `STRATUM_LIVE_HOST`. DEP-2's CLI row needs
`STRATUM_LIVE_HOST_DEP2` set on purpose - a disposable machine on an
owned origin, never the same as `STRATUM_LIVE_HOST` - because the check
deletes it. `STRATUM_LIVE_AGENT_COMMAND` overrides the agent session's
command when the machine's agent is not `pi`. WEB rows stay BLOCKED in
live mode: the browser driver applies the fleet it is given, which is a
mutation a live fleet must not take. Rows whose capability is not built
yet (DSK-1, BOX-1, the MCP session and device tools) run the same check
they run in fake mode and report FAIL until the feature lands. CI runs
the fake mode only.

The scripts are the harness. They build the binary from the working
tree, lay out a disposable fixture, drive the CLI, and write proof
artifacts. There is nothing to install first. The fixture lives in a
`mktemp` directory that the feature scripts remove when they exit, so a
full `run-all.sh` pass leaves nothing in `/tmp`; proof artifacts are the
only thing that survives. The operator's own `HOME` is never touched:
a feature script points `HOME` at the fixture before it runs the CLI.

`scripts/harness.sh` sets the environment the feature scripts read:

| Variable | Meaning |
|---|---|
| `STRATUM_REPO` | the repo under test |
| `STRATUM_BIN` | the binary built from it |
| `FIXTURE` | the disposable fleet config directory |
| `FIXTURE_HOME` | the fake `HOME` the CLI runs against |
| `STRATUM_USER_HOME` | the user plugin home the CLI reads and writes |
| `MARKER_DIR` | where the fixture component's side effect lands |
| `EVIDENCE_DIR` | where proof artifacts are written |

To drive a command by hand with the same fixture, source the harness
rather than running it, so the variables land in your shell:

```
. .agents/skills/verify-stratum/scripts/harness.sh
. "$RUN_DIR/env.sh"
HOME="$FIXTURE_HOME" "$STRATUM_BIN" status "$FIXTURE"
```

Sourcing the harness deliberately does **not** change your shell: it does
not turn on `-euo pipefail`, and it does not repoint `HOME`. Pass
`HOME="$FIXTURE_HOME"` per command, as above, so the CLI reads the
fixture instead of your real dotfiles while the rest of your shell keeps
working normally.

The one thing the harness does point somewhere is the user plugin home.
`plugin eject` writes there and `plugin reset` deletes from there, so the
harness sets `STRATUM_USER_HOME` to the fixture's plugin directory. That
way those two verbs are safe to drive by hand even if you forget the
`HOME=` prefix.

That promise is checkable, so check it rather than trusting it. Run it
from the repo root, like the commands above:

```
.agents/skills/verify-stratum/scripts/probe-shell-leak.sh
```

It exits 0 when sourcing the harness leaks nothing into the calling
shell, 1 when it does, and 2 when it cannot tell. It checks every
shell option a harness could leak - `errexit`, `nounset` and
`pipefail` - and whether `HOME` was repointed at the fixture. Point it
at an older harness to see the leak:

```
git show <old-sha>:.agents/skills/verify-stratum/scripts/harness.sh \
  > /tmp/old-harness.sh
STRATUM_REPO=$PWD .agents/skills/verify-stratum/scripts/probe-shell-leak.sh \
  /tmp/old-harness.sh
```

The probe runs its two check processes in their own process groups, so
a harness whose EXIT trap hangs leaves a grandchild holding the output
pipe open without hanging the probe itself and leaving it able to
report nothing at all. The groups come from bash's job control: the
probe turns job control on for the moment the check child is started,
so the pid it holds IS the child's process-group id - known before the
child runs an instruction, with no read to race. Job control is turned
back off straight after, so the probe's own output, exit status and
terminal foreground group are untouched. No external helper is
involved, so there is nothing to be missing and nothing that can be
wrapped: the probe cannot be broken by a `setsid` that forks.

Each check child reports the process group it really ran in, and the
probe cross-checks that report on EVERY run, not only after a bound
kill. A missing or wrong report means the probe cannot prove which
group it would have killed, so it exits 2 with `INCONCLUSIVE` rather
than reporting a clean result it did not earn. The probe never treats
a check it could not run, or could not verify, as a pass.

The probe never kills a
process group whose id is its own, and never the id `0`, which to
`kill(2)` means "the caller's own group".

Both checks are bounded, because each source of the real harness runs a
`go build` and a cold build cache can take several seconds per source.
The harness reuses a cached binary when every `.go` file, `go.mod`,
`go.sum` and the toolchain are unchanged, so a normal pass builds once
and reuses it; a changed source always rebuilds.
The bounds are 45 seconds for the single-source check and 60 seconds
for the re-source check (`SOURCE_BOUND` and `RESOURCE_BOUND` override
them). The bound alone does not decide the verdict: the child writes a
marker after each source returns and one from its EXIT trap, so the
three markers separate a shell that reached its exit from one that was
killed while still working, and from one whose trap then hung. A slow
host must never turn a correct harness into a reported leak; where the
check could not observe what it set out to observe it reports
`INCONCLUSIVE` and exits 2.

That applies to the single-source check too. A harness that is merely
slow is killed at the source bound, and a killed child leaves the same
traces as one that terminated the shell - the "source did not finish"
file is still there, and its EXIT-trap marker is still missing because
it was killed rather than replaced. The probe records the bound expiry
before the kill and uses that to tell the two apart, so the slow
harness yields `INCONCLUSIVE` and exit 2 rather than a reported leak.

The bound expiry only discards the conclusions that depend on an
ABSENCE - a missing marker, a missing "reached the end", a source line
that never returned. Evidence the child actually printed stays
admissible: if it printed `ERREXIT ON` or `HOME REDIRECTED:`, it really
did observe that, and being killed afterwards does not un-observe it.
So a harness that leaks an option and then hangs is still reported as
a leak, not as `INCONCLUSIVE`. A definite leak always wins over an
inconclusive check, whichever check found it.

The markers decide the re-source check, not the child's exit status. A
child that exits 0 has not necessarily kept the caller's EXIT trap: a
harness that replaces that trap on the second source leaves the child's
own trap unrun and still exits 0, because the replacement returns
cleanly. So the probe consults the markers first, on every branch, and
reads "both sources finished but the child's EXIT trap never ran" as a
leak whatever the exit status was.

Sourcing the harness by hand also fails loudly. The caller's shell has
no `errexit`, so the harness checks the build and the fixture setup
itself: if `go build` fails, the harness reports the failure and
returns 1 instead of printing "fixture ready" and leaving
`STRATUM_BIN` pointing at a binary that was never produced. The
operator's shell survives that failure; only the harness stops.

`harness.sh` prints the path of `env.sh` as its last line, so a script
that cannot source it can do:

```
ENV_FILE=$(.agents/skills/verify-stratum/scripts/harness.sh | tail -1)
. "$ENV_FILE"
HOME="$FIXTURE_HOME" "$STRATUM_BIN" status "$FIXTURE"
```

Cleanup differs between the two hand-driving forms. Sourcing
`harness.sh` sets an `EXIT` trap, so the fixture goes when that shell
exits. Running it as a command cannot clean up after itself - `env.sh`
has to outlive the process - so that form leaves one directory behind.
Remove `$RUN_DIR` by hand when you are done with it.

## The fixture

One machine, `testbox`, on the `local` origin, with one component,
`marker`. The marker component's install script writes
`$STRATUM_MARKER_DIR/marker.txt`. That file is the observable side
effect: proof that the apply path really ran the script, not just that
the CLI printed `ok`.

Every run starts from a fresh fixture. Nothing carries over.

## Proof standard

- The command, its stdout, its stderr and its exit code are the proof.
  The harness writes all four to
  `.pi/verify-evidence/<run-id>/<feature>/<step>.{cmd,stdout,stderr,exit}`.
- A side effect is proof only when it is observed afterwards, never when
  the CLI said `ok`.
- A recipe that fails is a finding. Never weaken a recipe to make it
  pass, and never narrow a precondition to hide a failure.
- Report an unreachable path with the attempted command and the unmet
  precondition. A skipped entry point is not a verified one.
- Exit codes are part of the contract. `1` is often "problems found"
  (`inventory`) and is not a crash.
- A verifier that reports success must be shown able to fail. A check
  that has never gone red is not evidence that the thing it checks
  works - it may be evidence that the check cannot fail. Prove each new
  check against the unfixed code first, and keep that proof next to the
  check so it can be re-run.

  The failure this catches is the harness reporting success while the
  thing it claimed to have built was not there: a binary path pointing
  at a file that was never produced, a probe that checked one condition
  and missed the two next to it. Both of those shipped here once, in
  the form of a "fixture ready" message printed after a build that had
  failed, and a leak probe that looked at `errexit` and passed a
  harness that also leaked `nounset` and `pipefail`.

## What this skill does not cover

Real hosts (`instabox`, `sandscale`, and the hosts the `ssh` origin points
at), the components that install real software, the client axis (`t3`,
`herdr-app`), and `stratum delete`.
Those need credentials, a provider account or a prompt, so they are not
part of the local pass. Drive them by hand when a change touches them,
and say in the report that the local pass did not cover them.

## When a recipe fails

1. Read the evidence artifact, not the summary line.
2. Decide whether the product broke or the recipe did. A recipe that
   asserts an output shape the product never promised is a recipe bug:
   fix the recipe and say so.
3. A product failure is a regression to report, not to patch from here.
4. Never edit product code from a verification run.
