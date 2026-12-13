# T3 telemetry is off unless the operator asks for it

What the `t3` component does about upstream T3 Code's product telemetry,
and why the value it writes is `false`/`true` and not `off`/`on`.

Issue #85: upstream T3 Code enables product analytics by default outside
CI. `apps/server/src/telemetry/AnalyticsService.ts` computes
`enabledByDefault = !isCiEnvironment(hostEnvironment)`, and
`packages/shared/src/otelEnvironment.ts` treats only `CI`,
`GITHUB_ACTIONS`, `GITLAB_CI` and `JENKINS_URL` as CI. A stratum
provisioned VM has none of them, so every machine the kit provisioned ran
T3 Code with telemetry ON, and the operator had no way to say otherwise:
`grep -ri telemetry` over the repo returned nothing.

## What the kit does

- The `t3` component gains a `telemetry` config key: `off` (default),
  `on`, or `unset`.
- `off` writes `T3CODE_TELEMETRY_ENABLED=false` into
  `{T3CODE_HOME}/service.env`, `on` writes `true`, `unset` writes
  nothing.
- The key goes through the same ownership path as the bind address
  (`~/.rb-t3-service-env` lists the keys stratum added), so
  `stratum delete` removes it again and a key the operator set themselves
  is never overwritten or removed.
- `telemetry` is a `per_machine` key, so a fleet can run one machine with
  telemetry on and the rest off. It is also listed in the `t3` CLIENT's
  `ignored_overrides`: the client linker never reads it, and a
  component-only change must not change the client's link hash and force
  the environment to pair again.
- The decision lives in `config/components/t3/telemetry.sh`, its own
  script, so the file stays under the per-file size budget and the
  behaviour can be tested by running the script.

## Why the value is "false", not "off"

This is the part that is easy to get wrong. Upstream reads the flag with
effect's `Config.Boolean("T3CODE_TELEMETRY_ENABLED")`, which accepts only
`true` and `false`. Any other word - including `off`, `no` and `0` - is
an invalid value, the config falls back to "absent", and the server then
uses `enabledByDefault`, which outside CI is ON.

Upstream's OTHER flag helper (`flag()` in `otelEnvironment.ts`) does
understand `["false", "no", "off", "0", "n"]`, so the two grammars
disagree. Writing `off` would have looked right and left telemetry on.
The script writes only `true` and `false`, and the test
`TestT3TelemetryWritesAValueUpstreamCanParse` pins that.

## Why service.env reaches the flag at all

Upstream's `readServiceEnvironment` (`apps/server/src/serviceLauncher.ts`)
reads `{baseDir}/service.env` and merges it into the process
environment, skipping only the managed names `PATH`, `T3CODE_HOME`,
`T3_BOOT_SERVICE_UNIT` and `T3_SERVICE_LAUNCHER_CONTEXT`.
`T3CODE_TELEMETRY_ENABLED` is not one of them, so the key reaches the
server.

`baseDir` is `T3CODE_HOME` when the operator set one, else `~/.t3` -
which is why the file is written where the bind address is written
(issue #72 was about writing it to the wrong directory).

## What the operator sees

- `off` (the default): the apply log says
  `[OK] T3CODE_TELEMETRY_ENABLED=false in service.env`.
- `unset` on a host where an earlier deploy wrote the key: the key is
  removed and the log says upstream's default applies. A key the
  operator set themselves is left alone and reported as such.
- Anything else: the install FAILS with a message naming the setting and
  its accepted values. A typo that silently left telemetry on is the
  failure this key exists to prevent.

The server reads the flag at startup, so the change takes effect on the
next start of `t3code.service`. `t3 service install` re-renders and
starts the unit, so a fresh apply picks it up; on a host where the unit
was already running, the operator restarts it (`t3 service restart`) to
apply the new value.
