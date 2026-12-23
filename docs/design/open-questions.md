# Open design questions

Questions raised while building the kit, recorded rather than answered.
Each says what the gap is and what it should do. Nothing here is a defect
unless it is marked **defect**.

## 1. Host capability vs component requirement

Raised in two forms:

- "Some origins have sudo and some hosts may not have sudo for their user.
  Should a component declare `need_sudo` / `support_kvm`?"
- "Is `runtimes/` (bare, podman, docker) another axis? What about kiri?"

These are one question. A component needs something from the host; the host
may or may not have it. v1 has no way to say either half.

`runtime` is the only capability-shaped field, and it is overloaded: on a
component it means "I am a container", on a machine "I have docker", and
`[kit] default_runtime` means "usually this". `effectiveRuntime` resolves
component first, then machine, then kit, so a component's implementation
choice outranks the host's actual capability. The one half that is
mechanical is now checked - `config validate` refuses a component that names
a container engine the machine does not have - but the field is still
overloaded, so the kit can refuse a declared contradiction and cannot infer
a requirement from a component that leaves `runtime` unset.

### What v2 should do

Split the overloaded field into requirement and capability.

```toml
# component: what I need from the host
isolation = "container"          # "container" | "host"

# machine: what the host actually has
container_engine = "podman"      # "podman" | "docker" | absent
```

Then the kit can refuse a plan at validate/plan time instead of printing a
step that cannot run:

```
error: machines.dev-box runs agent-browser, which needs a container,
       but the host has no container_engine
```

`bare` stops being an enum value and becomes the absence of a requirement,
which is what it already means everywhere in the code.

### Why `runtimes/` is not an axis in v2 either

An axis in this kit means: a directory of plugins, each with a manifest and
an adapter script, called through canonical verbs, resolvable by name. That
is warranted when the set is open and third-party.

Container engines are neither:

- The set is small and stable, and podman/docker take the same CLI for
  every verb the kit needs. One engine field covers both.
- **No code executes a runtime today.** `grep -rn "podman run\|docker run"
  internal/ cmd/` returns nothing. `runtime` is a string that gets
  printed. A plugin axis for behaviour that does not exist yet is
  scaffolding for an unknown design.
- kiri and similar are `not now`. When one arrives, it is a third value
  on `container_engine` if it takes a normal CLI, and only becomes
  `runtimes/<name>/` if it needs its own verbs (image build, snapshot,
  VM boot) that the kit has to call differently.

Promotion rule: an axis needs at least two implementations that differ in
*verbs*, not just in binary name.

### The larger capability list

`sudo` and `kvm` belong in the same mechanism, not two mechanisms:

```toml
# component
requires_sudo = false
requires_kvm = false

# machine (or origin, since the origin knows what it provisioned)
sudo = true
kvm = false
```

The origin already declares `capabilities = ["snapshots", "gpu", ...]`
informationally. That list should become the machine-side half of this, so
one place says what a host has and one place says what a component needs.

Do not build this until a real component needs sudo or kvm. When one does,
the shape above is the shape to build.

## 2. OS-user accounts

The only real unmodelled gap. A machine has one deploy user today, hard
assumed. Multiple users with different component ownership is not
expressible.

Belongs inside `[machines.<name>]`, not a new axis: a user is a property
of a machine, not a plugin.

## 3. Component version tracking

Nothing records WHICH version a component is at. The `probe` reports "is it
working" (exit code), not "which version", and `status --live` prints the
probe command but discards its output.

For v1 this is acceptable: the vendor update verbs are idempotent and
self-limiting - `magpie update` checks for updates itself, `t3 update`
downloads a newer one, `pi update --self` updates. `update.sh` calls the
verb and lets it decide. Correctness does not need version tracking.

What version tracking buys is REPORTING: `stratum update --dry-run` saying
"magpie 0.1.5538 -> latest" instead of "magpie: would update". That is
worth having, but it changes the shape of the code, so it is a follow-up,
not v1.

Two candidate designs, to settle before implementing the reporting half:

1. **`version_probe` field** - a second probe whose stdout IS the version.
   `status --live` prints it, `update --dry-run` compares it to upstream.
   Cost: every component needs a second command, and parsing vendor version
   strings is fragile.
2. **State file at install/update time** - `update.sh` (or the kit after it)
   writes `~/.stratum/state/<component>.json` with the version it just
   installed. Cost: a new on-host artifact to create, own, and tear down;
   overlaps with the receipt mechanism sync components already use.

Recommendation: defer both. Ship with no version reporting, then decide
based on whether "would update" (no version) is actually annoying in
practice.
