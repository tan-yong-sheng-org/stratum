# Open design questions

Questions raised while building the kit that are still unanswered. Each
says what the gap is, what the kit does now, and what it should do.
Resolved questions are removed; their outcomes live in
`docs/design/implemented/` and git history.

## 1. Host capability vs component requirement

A component needs something from the host; the host may or may not have
it. `runtime` used to be the only capability-shaped field, and it was
overloaded: a component named the engine it ran in, a machine named the
engine the host had, and `[kit].default_runtime` said "usually this".
`config validate` refused a component that named an engine the machine
did not have.

ADR-016 narrowed `runtime` to the single value `bare`, so the field is no
longer capability-shaped at all - it says "this runs on the host". The
mismatch check went with it. What remains unbuilt is the requirement
half: there is no way to declare `sudo`/`kvm`-style needs, and nothing
tells the kit whether a host can satisfy one.

### The shape to build when a real component needs it

```toml
# component: what I need from the host
requires_sudo = false
requires_kvm = false

# machine (the origin already declares capabilities informationally;
# that list should become the machine-side half of this)
sudo = true
kvm = false
```

Then the kit can refuse a plan at validate/plan time instead of printing
a step that cannot run.

`runtimes/` is not an axis in v2 either: no code executes a runtime today
(`runtime` is a printed string), and an axis is warranted only when
implementations differ in *verbs*, not just binary name. Same promotion
rule for kiri and similar.

Do not build this until a real component needs sudo or kvm.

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
