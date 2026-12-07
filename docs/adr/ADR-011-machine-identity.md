# ADR-011: One machine identity, and no patch verb

## Status

Proposed - nothing implemented yet. `rename` does not exist, the `create`
guard does not exist, and the incident below is live on the fleet.

## Context

A machine has two names: the key in `config.toml` (`[machines.<name>]`)
and the name the origin knows it by. Nothing enforces that they match.
`ensureOrigin` (`internal/apply/machine.go:232`) passes the config key to
the origin's `exists <name>` verb, and on exit 1 - the documented "no" -
falls through to `create <name>`. The tool therefore treats "the config
does not name a machine this origin holds" and "this machine does not
exist" as the same answer. They are not.

On 2026-12-07 the fleet config was edited to split one instabox account
into seven origin instances, `work1`..`work7`, each with its own API key,
and to name each machine after its instance. Six names matched a
vendor-side machine. Two did not:

| origin instance | machine on the vendor side | machine key in config |
| --- | --- | --- |
| `work1` | `build-runner` | `work1` |
| `work2` | `dev-box` | `work2` |
| `work3` .. `work7` | `work3` .. `work7` | same |

`stratum plan` over that config produced 80 steps and exited 0. It gave no
warning. `stratum apply` would have called `exists work1`, received 404,
and created a second machine on that account - while `build-runner`, the
magpie hub, kept running and kept billing, absent from config and
therefore unreachable by `status`, `update` and `delete`.

The alternative considered in the same turn was a `patch.sh` lifecycle
hook: the theory being that a machine whose contents must change should be
patched in place rather than destroyed and rebuilt. That premise is false.
`apply` already converges in place - the run logs `[ok] origin has machine
build-runner` and stops there. A machine is only ever recreated after
`delete`, or because its name changed and `exists` answered 404. A patch
hook would have fixed neither half of this incident.

## Decision

**1. One identity.** The config machine key IS the vendor-side machine
name. Where an origin can rename, the kit renames; it never resolves a
mismatch by creating a second machine.

**2. Identity changes go through an origin `rename` verb.** Added to the
canonical verb set as an optional verb, in the same tier as `snapshot` and
`secrets`: an origin whose `verbs` omit it is refused with a clear error.
An optional verb that is absent must not degrade into `create`.

**3. No `patch` lifecycle verb.** The three things "patch" was meant to
cover already have owners:

| You want | Mechanism |
| --- | --- |
| change what a machine runs | a component with `probe` + `install`, then `apply` |
| change a machine's identity | `rename` |
| a one-off change on one box | `apply --component NAME --force`, or a script outside stratum, outside converged state |

**4. `create` is guarded on owned origins.** For an origin with
`lifecycle = "owned"` (ADR-008), before creating a machine `apply` lists
the origin. If the origin already holds a machine that the config does not
name, `apply` refuses to create and reports the mismatch, naming both
machines. Creating past that refusal requires an explicit flag, because
the operator is then asserting that the unlisted machine is disposable.
Adopted origins are untouched: the kit does not own what is there.

The guard is deliberately a refusal, not a repair. Guessing which of two
names is the machine the operator meant is exactly the inference that
produced this incident.

## Consequences

- `rename` maps to `PATCH /v1/machines/{id}` with `{"name": ...}` on
  instabox. The vendor's contract, read from `api.instabox.sh/v1/openapi.json`,
  is that `name` renames in any state, including while an operation runs;
  the ID, public port URLs and SSH certificates stay the same; the old
  name stops resolving at once; and the guest hostname (`instabox-<name>`)
  follows at the machine's next start or resume. No recreate is needed to
  move the fleet to positional names.
- The lockfile is keyed by machine name (ADR-003), so a rename leaves the
  machine with no records under its new name and the next `apply` runs its
  components in full instead of skipping them (ADR-010 cannot match a
  record that does not exist). The cost is one idempotent apply of the
  renamed machines. Accepted: it is bounded and known, where recreate
  costs a full rebuild plus whatever was on the disk.
- A rename does not move anything the machine holds: repositories, agent
  sessions, `~/MACHINE.md` (rewritten at the next start from stopped), and
  the tailscale node name (which follows the guest hostname, so it needs a
  start or resume). `status --live` is unaffected, since it probes by the
  name the config uses.
- `plan` cannot detect any of this. It reads the config, never the vendor
  inventory, which is why it reported 80 steps and exit 0 over a config
  that would have created two paid machines. Until `inventory` exists
  (follow-up below), the `create` guard is the only safety net.
- The naming scheme itself is not changed by this ADR. Positional names
  (`work1`..`work7`, one instance per machine) and role names
  (`build-runner`, `dev-box`) are both acceptable. What is no longer
  acceptable is a config that changes scheme without renaming the machines
  it already owns.
- Rejecting `patch` keeps the property that makes the lockfile worth
  reading: everything that changes a machine goes through a step that
  `plan` can order and `apply` can record. The magpie daemon on
  `build-runner` is the cautionary case - the component probed `magpie
  --version`, reported unchanged, and no service was ever installed. That
  blind spot is a probe that reads a binary instead of an outcome, and it
  is repaired by writing better probes. A patch hook would have made
  unrecorded mutation the normal path instead.

## Follow-ups, not decided here

- `stratum inventory`: vendor-side machines per origin, diffed against
  config, reporting match, missing and unlisted. Closes the `plan` blind
  spot and gives the intended web UI its first view.
- Components whose `probe` checks the outcome rather than the binary, so a
  declared `daemon = true` that never installed reports drift.
