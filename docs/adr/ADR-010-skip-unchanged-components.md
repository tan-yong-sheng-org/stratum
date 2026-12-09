# ADR-010: Skip unchanged components on apply

## Status

Accepted - implemented in `internal/apply/skip.go` with the rule table in
`skip_test.go`, wired into `applyMachine`, `apply --force` added.

## Context

ADR-003 records what was applied per machine in a lockfile, including a
config hash, so that config drift can be told apart from reality drift.
Until now that record was read-only in practice: `apply` re-ran every
selected component's install script on every run, relying on each script
being idempotent.

That works, but it makes `apply` unable to answer the question an operator
actually has - "is anything different from what I deployed?" - in the way
Terraform answers it. A re-apply of an unchanged fleet downloads and
reinstalls everything, so `apply` is never cheap enough to run casually,
and the lockfile's config hash buys nothing.

## Decision

`apply` skips a component's install step when the lockfile proves the
component is already in the declared state. The rule is deliberately
narrow - skip only when ALL of these hold:

- the lockfile has a record for the component (it was applied before),
- the record's `kind` equals the component's current `kind` (a component
  that changed kind must re-run; the previous script was a different
  kind of script),
- the record's `config_hash` is non-empty and equals the hash of the
  component's merged configuration as it is **now**,
- the record's `install_code_hash` is non-empty and equals the digest of
  the kit's install code for the component as it is **now** (its declared
  version, its install version, the declared install script and the
  helper files beside it, and - for a component that runs as a container
  - the container recipe: the image, the command, the volumes, the ports
  and the environment). The config hash says what the component was
  told to do; the code hash says what the kit does. A kit release that
  fixes a component's install script changes no config, so without the
  code hash the fix would never reach the hosts. The same holds for a
  container component whose only change is the recipe: the image, the
  command, the volumes, the ports and the environment are all outside the
  merged config, so hashing only the image would let a changed command
  or a changed mount read as unchanged and the new recipe would never
  reach the host.

The rule covers the INSTALL step only. A component's update code has its
own digest (`update_code_hash`), tracked separately, and a change to it
is carried by `stratum update` - not by re-running the install, which
would install the component again rather than upgrade it. A successful
update records the update digest it ran, so the host stops being reported
as behind the kit - and an update that was SKIPPED (the probe gate found
the component not installed or unhealthy) records nothing, because no
update code ran.

`stratum apply` does not advance the update digest. It did not run the
update script, so recording the current update digest would claim the
host runs update code it never ran, and an update that is still owed
would look done.

A FIRST apply is the one exception, because it has no prior digest to
carry over. A component that was never applied is installed fresh, so the
host runs the kit's current code and the current update digest is the
honest one to record. Every later apply carries the prior update digest
over instead, and only `stratum update` replaces it.

An empty hash is "unknown", and unknown never reads as unchanged. A
record written before the code hash existed has none, so it re-applies
once and then skips again.

Two bypasses and one exemption:

- **`--component NAME` bypasses the check.** Naming one component is an
  instruction to run it, not a request to reason about it. This keeps the
  partial-operation flag honest.
- **`--force` bypasses the check.** Re-run everything.
- **`configure` and `sync` kinds always run.** They are convergence steps:
  their job is to make the host match the config right now, they are
  cheap, and a host someone edited behind stratum's back is repaired by
  re-running them. Skipping them would turn `apply` into "install what is
  missing", which is not what it is for.

Client links are unaffected: they run after the component loop and are
not part of the skip decision. A client link is a control-plane fact, not
host state, and re-linking refreshes the pairing token.

## Consequences

- A second `apply` on an unchanged fleet is a no-op for installs. Live
  check on `laptop` and `build-runner`: 2 and 7 components skipped
  respectively, `magpie-agent-routing` (kind `configure`) re-ran, links
  re-ran.
- Editing one component's config re-runs that component and skips the
  rest. Verified live by changing pi's `[config]` in the kit: pi re-ran,
  codex still skipped; restoring the config made pi run once more.
- Reality drift (a host edited outside stratum) is NOT repaired by plain
  `apply`, because the config hash still matches. `status --live` reports
  it, and `apply --force` repairs it. This is the deliberate trade: the
  hash compares desired configuration, not observed host state. Reading
  the host to decide would make every apply a probe run.
- `version = "latest"` components are skipped while their config is
  unchanged. `stratum update` remains the update path; that separation
  already existed and is now load-bearing.
- A kit release that changes a component's script re-applies that
  component even though its config is unchanged. `status` reports it as
  `behind` drift, and `doctor` reports a `kit version` check, so a
  merged fix is visible without applying it.
- The install-step skip does not skip a component's config merge or its
  secret staging: preflight and secret env still run, so a rotated secret
  still reaches the host on an otherwise-skipped apply.