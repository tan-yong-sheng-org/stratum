# Status, doctor and inventory

`stratum status` reports what state each machine is in and what to run
next. `stratum doctor` runs the checks the kit can run locally and names
the next command. `stratum inventory` compares the declared machines
against the provider account, so a machine that exists on the provider but
not in the config is visible.

## Sub-features

- `status-drift` before an apply, status says the machine was never
  applied.
- `status-ok` after an apply, status reports the machine as `ok`.
- `status-next` status names the next command to run.
- `doctor-checks` doctor runs the config, tools, secrets and machines
  checks.
- `doctor-next` doctor names the next command.
- `inventory-missing` inventory reports a declared machine the provider
  does not have.
- `start-unsupported` an origin that does not implement a verb says so
  instead of reporting success.

## How to get to it (user POV)

- `stratum status <dir>`
- `stratum status <dir> --live`
- `stratum doctor <dir>`
- `stratum doctor <dir> --host <name>`
- `stratum inventory <dir>`
- `stratum start <dir> --host <name>`

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run. The fixture's machine is not applied yet.

Recipe (`scripts/verify-status-doctor.sh`):

- **Before apply.** Run `stratum status "$FIXTURE"`. Exit code `0`;
  stdout contains `drift` and `never applied`.
- **Apply.** Run `stratum apply "$FIXTURE"`. Exit code `0`.
- **After apply.** Run `stratum status "$FIXTURE"`. Exit code `0`; stdout
  contains `testbox` and `1 machine(s), 1 ok`.
- **Doctor.** Run `stratum doctor "$FIXTURE"`. Exit code `0`; stdout
  contains `config` and `next: stratum plan`.
- **Inventory.** Run `stratum inventory "$FIXTURE"`. Exit code `1`;
  stdout contains `missing`. The `local` origin never creates machines,
  so the fixture machine is always missing there.
- **Unsupported verb.** Run `stratum start "$FIXTURE" --host testbox`.
  Exit code `1`; stderr contains `does not support`.

## Gotchas

- `inventory` exits `1` when it finds problems. That is the contract, not
  a failure of the harness.
- `status` before any apply reports `drift`, not an error. The exit code
  is still `0`.
- `stratum start`/`stop` are provider verbs. The `local` origin refuses
  them; the message says `does not support the "start" verb`.
