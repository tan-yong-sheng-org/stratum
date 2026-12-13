# Config validate and show

`stratum config validate` tells the operator whether a config directory is
usable before anything else runs, and `stratum config show` prints the
fleet that directory resolves to: the origins, the machines, the
components on each machine and where the secret values come from.

## Sub-features

- `config-validate-ok` accepts a valid config directory and says `ok`.
- `config-validate-bad` refuses an invalid config with the offending
  property named, and exits non-zero.
- `config-show-fleet` prints the resolved fleet: origins, machines,
  components, secrets.
- `config-show-components` shows which components a machine carries.

## How to get to it (user POV)

- `stratum config validate <dir>`
- `stratum config show <dir>`

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run and the fixture is at `$FIXTURE`.
- `STRATUM_BIN` points at the built binary and `HOME` points at the
  run's scratch home.

  The harness leaves `HOME` alone when it is sourced by hand, so these
  commands want `HOME="$FIXTURE_HOME"` in front of them.

Recipe (`scripts/verify-config.sh`):

- **Valid config.** Run `stratum config validate "$FIXTURE"`. Exit code
  `0`, stdout starts with `ok: `.
- **Invalid config.** Copy the fixture to `$RUN_DIR/bad-config`, set
  `kit.version` to a string, and run `stratum config validate` on it.
  Exit code `1`, and the message names `version`.
- **Resolved fleet.** Run `stratum config show "$FIXTURE"`. Exit code `0`;
  stdout contains `testbox` and `marker`.

## Gotchas

- A config directory without a `schema/` directory fails to validate with
  `schema: open ...: no such file or directory`. Copy `config/schema/`
  into the fixture.
- `config.toml` needs all four top-level tables (`kit`, `origins`,
  `machines`, `secrets`) even when `secrets` is empty. A missing
  `secrets` table is a schema error, not a default.
- `auth.json` must exist next to `config.toml` before `apply` runs, even
  when no secret is used. Write `{}`.
