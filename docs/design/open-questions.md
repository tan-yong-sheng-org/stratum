# Open design questions

Questions raised while building the kit that are still unanswered. Each
says what the gap is, what the kit does now, and what it should do.
Resolved questions are removed; their outcomes live in
`docs/design/implemented/` and git history.

## 1. Host capability vs component requirement

A component needs something from the host; the host may or may not have
it. `runtime` is the only capability-shaped field, and it is overloaded:

| Where | Field | Actually means |
|---|---|---|
| component | `runtime = "podman"` | "I am a container" |
| machine | `runtime = "docker"` | "I have docker" |
| `[kit]` | `default_runtime` | "usually this" |

`config validate` now refuses a component that names a container engine
the machine does not have, so `plan`/`apply` stop before a step that
cannot run. What remains unbuilt is the requirement half: the check
compares two values of the same field, so it cannot infer a requirement
from a component that leaves `runtime` unset, and there is no way to
declare `sudo`/`kvm`-style needs.

### The shape to build when a real component needs it

```toml
# component: what I need from the host
isolation = "container"          # "container" | "host"
requires_sudo = false
requires_kvm = false

# machine (the origin already declares capabilities informationally;
# that list should become the machine-side half of this)
container_engine = "podman"      # "podman" | "docker" | absent
sudo = true
kvm = false
```

Then the kit can refuse a plan at validate/plan time instead of printing
a step that cannot run. `bare` stops being an enum value and becomes the
absence of a requirement.

`runtimes/` is not an axis in v2 either: the engine set is small and
stable, no code executes a runtime today (`runtime` is a printed string),
and an axis is warranted only when implementations differ in *verbs*,
not just binary name. Same promotion rule for kiri and similar.

Do not build this until a real component needs sudo, kvm, or an inferred
engine requirement.

## 2. OS-user accounts

The only real unmodelled gap. A machine has one deploy user today, hard
assumed. Multiple users with different component ownership is not
expressible.

Belongs inside `[machines.<name>]`, not a new axis: a user is a property
of a machine, not a plugin.

## 3. Live-deploy unknowns

Still unproven, never executed:

- Magpie's unroute verb (the inverse of `magpie pi <group>`).

Everything else from the first live-test pass either verified or was
fixed: the instabox adapter now talks to the REST API directly
(`exists`/`list`/`info`/`exec`/`push`/`pull`/`create`/`delete` all
live-tested), `config validate`/`plan`/`apply` ran green against the
real fleet config, and per-machine `origin_settings` replaced the
account-wide template accident. See git history for the defect details.
