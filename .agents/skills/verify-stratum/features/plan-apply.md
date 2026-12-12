# Plan and apply

`stratum plan` prints the ordered deploy steps for the fleet without
touching anything. `stratum apply` runs them: it ensures the machine
exists on its origin, installs each component, and records what it
applied in a lockfile so an unchanged component is skipped next time.

## Sub-features

- `plan-steps` prints the ordered steps per machine.
- `plan-json` prints the same steps as machine-readable JSON.
- `plan-no-side-effect` planning installs nothing.
- `apply-installs` apply runs the component's install script.
- `apply-effect-observed` the installed component leaves its file behind.
- `apply-skip-unchanged` a second apply skips an unchanged component.
- `apply-dry-run` a dry run prints the plan and changes nothing.
- `apply-force` `--force` reinstalls a component the lockfile says is
  unchanged.

## How to get to it (user POV)

- `stratum plan <dir>`
- `stratum plan <dir> --json`
- `stratum apply <dir>`
- `stratum apply <dir> --dry-run`
- `stratum apply <dir> --force`
- `stratum apply <dir> --component <name>`

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run. The fixture has one machine `testbox` on
  the `local` origin with the `marker` component.
- The marker component's install script writes `$STRATUM_MARKER_DIR/marker.txt`.
  That file is the observable side effect.

Recipe (`scripts/verify-plan-apply.sh`):

- **Preview.** Run `stratum plan "$FIXTURE"`. Exit code `0`; stdout
  contains `testbox` and `component  marker`. The marker file does not
  exist afterwards.
- **Machine-readable.** Run `stratum plan "$FIXTURE" --json`. Exit code
  `0`; stdout contains `"kind": "component"`.
- **Apply.** Run `stratum apply "$FIXTURE"`. Exit code `0`; stdout
  contains `[ok] component marker installed`. The marker file exists and
  contains `marker installed`.
- **Skip unchanged.** Run `stratum apply "$FIXTURE"` again. Exit code
  `0`; stdout contains `unchanged since last apply`.
- **Dry run.** Delete the marker file, run `stratum apply "$FIXTURE"
  --dry-run`. Exit code `0`; the marker file is still absent.
- **Force.** Run `stratum apply "$FIXTURE" --force`. The marker file
  exists again.

## Gotchas

- The dry run does not roll the lockfile back. After a dry run, a plain
  apply still skips the component: the lockfile already records it. Use
  `--force` to reinstall.
- `apply` needs `auth.json` in the config directory. Without it the apply
  fails with `auth.json: open ...: no such file or directory`.
- The order of the steps is the component graph order, not the order of
  the `components` list in `config.toml`.
