# Machine environment reaches systemd user services

This is the fleet-side behaviour of the systemd environment step: what a
machine declares, what the kit writes, and what the operator can rely
on. The component side is in
[`components.md`](components.md).

Issue #57: `machine.env` is sourced by `.profile`, and a `systemd --user`
unit is not started by a login shell, so the variables never reached the
services stratum runs as units.

- `[machines.<m>.systemd_env]` is the opt-in list of variable names that
  may reach a service. A `secret_env` variable reaches a service only
  when it is named here; `env_policy` (deny wins over allow) is applied
  on top, so a denied name is stripped even when opted in. A name with
  no value fails the apply rather than silently running without it.
- `[machines.<m>.service_units]` names systemd user units the machine
  runs that stratum does not own (the magpie daemon, herdr). The kit
  writes the drop-in but never restarts them.
- `service_unit` in a component manifest names the unit the component
  owns (t3 -> `t3code.service`, t3-transport -> `t3-transport.service`).
  The kit restarts an owned unit so the new values take effect.
- `apply` and `update` both run the wiring after the components and
  before the lockfile write, so a failed wiring is retried and never
  recorded as applied. Component-owned units win over a machine-level
  name for the same unit, and the restart flag follows ownership.
- The values land in `~/.config/stratum/systemd.env` (mode 0600), a
  second copy written in systemd's format - no `export` prefix, because
  `EnvironmentFile=` reads `export FOO` as a variable literally named
  "export FOO" (verified against systemd 255 via `systemd-run --user`).
  Each unit gets `~/.config/systemd/user/<unit>.d/stratum-env.conf`
  with `EnvironmentFile=%h/.config/stratum/systemd.env`, then
  `daemon-reload`, then a restart for owned units only. Values never
  appear in argv, the unit file, or kit output.
- A machine with no `service_units` and no component `service_unit` gets
  no file and no drop-in. A machine whose selection comes out empty has
  its earlier drop-ins removed, so a stale drop-in cannot fail a unit on
  its next start. `delete --uninstall` removes the drop-ins and the env
  file with the other kit landings. Every teardown removes the drop-in
  of every unit the kit wired, the ones the config names now and the
  ones it no longer names: the teardown deletes the env file, and a
  drop-in that points at it fails its unit on the next start.
- The kit records which units it wired in
  `~/.config/stratum/systemd-state.json` (mode 0600, names only - never
  values). Without it a unit dropped from the config keeps its drop-in
  forever, because the kit no longer knows the unit exists; with it, the
  next apply removes the drop-in of every unit it wired that the config
  no longer names, and a machine that ends up with no units runs the
  teardown so the env file does not outlive its last reader.
- A restart follows a change, not an apply. The env file and each
  drop-in are compared with what is on disk (`cmp -s`) and an owned unit
  is restarted only when one of them differs, so an unchanged apply does
  not interrupt a live session. A rotated value counts as a change even
  when the drop-in is unchanged. The teardown reloads the manager after
  the files are gone: a unit still carrying the deleted
  `EnvironmentFile=` in the manager's memory would otherwise fail its
  next start. The same ordering holds in an apply: the stale drop-ins
  are removed BEFORE the reload, or a dropped unit would keep its old
  `EnvironmentFile=` in memory and read the env file the same apply
  just wrote with fresh secret values.
- A failed restart is recorded, not swallowed. The restart only runs
  when a file changed, so a failure that was swallowed would never be
  retried: the service would keep its old environment while every later
  apply reported success. The failure writes
  `~/.config/stratum/systemd-restart-pending`, which makes the next
  apply restart even when nothing changed. The record is cleared only
  when EVERY restart of the run succeeded - cleared per unit, a failure
  would be lost as soon as a later unit succeeded, and the next apply
  would skip the unit that never got its new environment. The teardown
  removes the record too: it is the kit's own file, and a teardown that
  left it behind would make the next apply restart a unit the teardown
  just unwired.
- The env file's mode is 0600 on every apply, not only when its content
  changed. A file that was copied or chmodded wider would otherwise
  stay world-readable with the secret values in it.
- A policy that strips every opted-in name is an error, not a silent
  "nothing to hand over": the two declarations contradict each other,
  and treating it as empty would quietly tear the drop-in down and leave
  the service without the variables the operator asked for.
- Unit names reach shell commands. The install path validates them, and
  so do the removal and teardown paths - a name read back from the state
  file on the machine is dropped rather than spliced into the command.
  It is dropped rather than refused: the state file is deleted only by
  the teardown, so refusing to run over one bad name would leave every
  later apply failing with no way out but hand-editing the machine.
- Hosts with no usable `systemctl --user` (no user D-Bus) skip the whole
  step quietly, the same guard `t3-transport/install.sh` already uses.

Verified: unit tests cover selection (opt-in, policy deny, missing
value), the systemd file format against a real user manager when one is
available (including proof that `export` lines are dropped), the
drop-in and install/teardown scripts, unit ownership and dedup, config
validation of both new fields and `service_unit`, and stack merges. Each
test fails against the pre-change code where a mutation applies.
