# ADR-011: One machine identity, and no patch verb

## Status

Partially implemented - 2026-12-08. The `create` guard (decision 4) is
implemented and verified against the live fleet: `internal/apply/createguard.go`,
the `--allow-unlisted INSTANCE:NAME` flag on `apply` and `update`. The `rename`
verb (decision 2) does not exist yet.

The incident below is no longer live. The config was reverted to the
vendor-side names on 2026-12-07, and the guard was built afterwards, so
the near-miss could not recur while the `rename` verb is still missing.

## Context

A machine has two names: the key in `config.toml` (`[machines.<name>]`)
and the name the origin knows it by. Nothing enforces that they match.
`ensureOrigin` (`internal/apply/machine.go`) passes the config key to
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

## Implementation notes: the create guard

The guard lives in `internal/apply/createguard.go` and runs inside
`ensureOrigin`, before the create, on owned origins only.

`guardCreate` refuses when the origin holds a machine that config.toml
does not name for THAT origin instance. The rules, in order:

- Adopted origins are untouched. The kit does not own what is there
  (ADR-008), so an unlisted machine on an adopted origin is normal.
- An origin with no `list` verb cannot be guarded, so the kit refuses
  rather than creating blind. An unguarded create is the incident.
- A `list` that fails, or whose output cannot be read, is unknown - not
  empty. Unknown means refuse. A plugin that returns an error and the kit
  reads it as "no machines" would fail open, which is the bug being
  fixed.
- The comparison is per origin instance, not fleet-wide: the question is
  only whether THIS origin holds a machine THIS config does not account
  for.

The `list` output is read as either a JSON array of objects with a `name`
field (the instabox shape) or plain lines, one name each. Any other shape
is an error, not an empty list.

That shape is a contract every origin plugin must meet, and today only
instabox has been checked against it. `sandscale` prints a JSON array of
objects with a `name` field and `local` prints plain lines, one name
each; both match the shape by inspection but have not been run through
the parser. A plugin that emits an object, JSON-lines or a table has
every create on that origin refused. That fails closed, but it breaks
the feature for that plugin. Verifying each origin that ships a `list`
verb against the parser is a follow-up.

The guard reads stdout only. A plugin that prints its answer on stderr
leaves stdout empty, which the guard treats as unknown - not as an
empty fleet - when stderr carries diagnostics.

The override is `--allow-unlisted INSTANCE:NAME`, and it must name EVERY
unlisted machine on that origin instance. It is not a global boolean:
an operator who says "work1:build-runner is disposable" has said nothing
about the next machine that shows up, and the instance prefix keeps the
same machine name on two origins two separate assertions.

Verified against the live fleet on 2026-12-08: with a config that
reintroduced the incident (machine key `work1` on origin `work1`, whose
vendor machine is `build-runner`), `stratum apply` refuses and names both
machines. No machine was created.

## Follow-ups, not decided here

- `stratum inventory`: vendor-side machines per origin, diffed against
  config, reporting match, missing and unlisted. Closes the `plan` blind
  spot and gives the intended web UI its first view.
- Verify every origin that ships a `list` verb against the parser
  contract above (sandscale and local first).
- Components whose `probe` checks the outcome rather than the binary, so a
  declared `daemon = true` that never installed reports drift.
