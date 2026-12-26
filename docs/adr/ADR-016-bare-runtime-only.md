# ADR-016: bare is the only runtime stratum runs

## Status

Accepted - 2026-12-23. The code change is in the same PR: the runtime
enum is narrowed to `bare`, the container code paths are deleted, and the
docs are corrected.

## Context

The kit carried a `runtime` field with three values: `bare`, `podman`
and `docker`. It was overloaded. On a component it meant "I am a
container". On a machine it meant "I have docker". On `[kit]` it meant
"usually this". One field, three meanings, and `config validate` had to
compare two values of the same field to catch a mismatch.

The runtime machinery itself never ran. `internal/apply/container.go`
existed and was dispatched to from `apply`, `delete` and `update`, but
no shipped component carried a `[container]` recipe and no shipped
machine named a container runtime, so the branch had never been
exercised against a real host. The only live experience the kit had
with a container runtime was a failure: `docs/process/maintenance.md`
records that "Declare bare runtime on configure components" looked right
in validation and then broke a real apply, because configure
components inherited a machine runtime with no recipe of their own.

Meanwhile the field was the only capability-shaped field in the config,
and it was carrying weight it could not carry. The open question in
`docs/design/open-questions.md` (section 1) wanted a way for a
component to declare `requires_sudo` or `requires_kvm`, and the answer
was blocked behind untangling `runtime` first.

Keeping a value the code never runs costs more than it buys. Every
place the value appeared was a place that could be wrong: the schema
enum, the `Container` config struct, the apply and delete dispatch, the
install digest, the mismatch validation, the doctor's PATH check, the
shipped manifests' comments. Each one is a branch that has to be
right and has never been run.

## Decision

`bare` is the only runtime stratum runs. The runtime field stays in the
config and in the schema, with the single allowed value `bare`, so a
manifest that says `runtime = "bare"` stays valid and readable. Every
path that could run something else is removed.

Concretely:

- The `runtime` enum in `config/schema/component.schema.json`,
  `config/schema/config.schema.json` and `config/schema/stack.schema.json`
  holds one value, `bare`.
- The `container` property is gone from `component.schema.json`, along
  with the `Container` struct in `internal/config/config.go` and the
  `Container` field on the `Component` struct in
  `internal/config/plugins.go`.
- `internal/apply/container.go` and its test are deleted. `apply`,
  `delete` and `update` refuse any runtime other than `bare` by name
  rather than by a branch.
- The install digest in `internal/config/codehash.go` covers the
  component's own recipe (its `install.sh`, and the `recipe.toml` of a
  sync or package component). The container recipe no longer has a
  digest to cover, because it no longer exists.
- The machine-versus-component runtime mismatch check in
  `internal/config/validate_machine.go` is gone. Both sides of the
  comparison now have one value, so the check can only ever pass.
- The doctor check that looked for a container engine on PATH is gone.
  There is no engine to look for.
- The shipped manifests lose their container recipes and the comments
  that described them.

A host capability that a component genuinely needs is a different
field, with a different name, and it stays open. When a real component
needs `sudo` or `kvm`, that question is answered on its own terms
rather than through an overloaded `runtime`.

## Consequences

- The config has one runtime. There is no longer a mismatch to detect,
  no container recipe to keep in sync with the schema, and no
  second runtime whose code path has never run against a real host.
- A manifest that names `podman` or `docker` is refused by
  `config validate`, with the message `value must be 'bare'`. That is
  the same shape of error as any other bad enum value, and it points at
  the line that has to change.
- `runtime = "bare"` is now redundant in a manifest. It is left in place
  because it is explicit and it costs one line; a future ADR can
  remove it if the field proves to be noise.
- Adding a container runtime back is a schema change, a code path, and
  a live test. It is not a value typed into a TOML file. That is the
  intended difficulty.
- The open question about host capabilities (sudo, kvm) is no longer
  blocked behind untangling `runtime`. It is unanswered on its own
  terms.

## Alternatives considered

**Keep the three values and fix the overloading.** Rejected: it keeps
an `apply` branch that has never run against a host, keeps a `[container]`
recipe in the schema that no shipped component uses, and keeps a
mismatch check that compares two copies of the same overloaded field.
The live failure in `maintenance.md` is the evidence: the machinery
cost a real apply before it bought anything.

**Keep the enum, delete the container code paths.** Rejected: the enum
would then advertise podman and docker as values the kit accepts and
ignores. A user who sets `runtime = "podman"` would get a config that
validates and an apply that quietly does the bare thing. That is worse
than a refusal.

**Delete the `runtime` field entirely.** Rejected for now: it is a
declared, validated, single-valued field that names the floor every
component runs on. Removing it would touch every manifest and every
schema for no behavioural gain. It stays until a later ADR says
otherwise.

**Keep `podman` and `docker` as declared-but-unimplemented values.**
Rejected: a value that is accepted and does nothing is a lie in the
schema. The refusal at validate time is the honest answer.

## Open questions

- Should `runtime = "bare"` be dropped from manifests now that it is the
  only value? Open.
- Should the doctor check for a container engine come back with the
  runtime? Open, and tied to the first ADR.
- What is the shape of the host-capability field, if a component needs
  `sudo` or `kvm`? Open - this ADR clears the ground but does not
  answer it.
