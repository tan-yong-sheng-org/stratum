# T3 default permission mode is settable, and upstream's default is Full access

What the `t3` component does about the permission mode agents start in on a
fleet machine, and why the accepted values are upstream's own RuntimeMode
literals rather than the words the issue proposed.

Issue #86: a machine provisioned by stratum ran every T3 agent with no
approval gate, and the operator had no way to lower it. The component had
no surface for the setting at all.

## What upstream actually does

The mode is `defaultRuntimeMode` in `{baseDir}/userdata/settings.json`
(`baseDir` is `T3CODE_HOME` when the operator set one, else `~/.t3`)
(`apps/server/src/serverSettings.ts`, `ServerSettings.defaultRuntimeMode`).
Its decoding default is upstream's `DEFAULT_RUNTIME_MODE`, declared in
`packages/contracts/src/providerPolicy.ts` as `"full-access"`. So a fresh
install resolves new threads to Full access - bypass approvals - unless
something writes a different value.

The accepted literals are the members of upstream's `RuntimeMode`:
`"approval-required"`, `"auto-accept-edits"`, `"auto"` and `"full-access"`.
The issue proposed `"supervised"` for the gated mode; that word is only
upstream's human-facing LABEL ("Supervised" in `managedPolicy.ts`) and is
not a value the schema accepts. Writing it would leave the setting invalid,
and an invalid `settings.json` makes upstream fall back to its defaults -
which is `full-access` again. The script therefore accepts only the four
literals, and `"unset"`.

Upstream watches `settings.json` and reloads it live
(`serverSettings.ts` registers a file watcher that revalidates and emits),
so the change takes effect without restarting the server.

## What the kit does

- The `t3` component gains a `default_runtime_mode` config key: one of the
  four literals, or `unset` (the default).
- `unset` leaves the setting alone, so upstream's default applies. A fleet
  that has not opted in keeps the behaviour it already had; stratum does
  not silently change it.
- `unset` removes a value STRATUM wrote, and only that. Stratum records
  the value it wrote in a sidecar file next to the settings
  (`{baseDir}/userdata/.stratum-default-runtime-mode`); `unset` deletes the
  key only when the sidecar still matches what is in `settings.json`. A
  value the operator set, or changed after stratum wrote it, is left alone
  and reported as such. Without that rule `unset` would delete the
  operator's own choice and quietly return the fleet to upstream's
  `full-access` default, with no approval gate.
- An EMPTY value is a mistake, not a request to unset, and the install
  FAILS on it. An absent value falls back to `unset`.
- The path is the BASE dir's userdata, not `$HOME/.t3/userdata`. Upstream
  resolves its base dir from `T3CODE_HOME` when the operator set one, so a
  write to a hardcoded `$HOME/.t3/userdata` lands in a settings.json
  upstream never opens: the install prints `[OK]` and the machine stays
  on upstream's `full-access` default with no approval gate. The same
  silent loss the service.env path fix was about (issue #72).
- A configured value is written as `defaultRuntimeMode` into
  `{baseDir}/userdata/settings.json`, through the same write-then-rename path
  the component already uses for `linkedEnvironmentsEnabled`, preserving
  the file's mode and every other key.
- `default_runtime_mode` is a `per_machine` key, so a fleet can run one
  machine supervised and the rest at full access. It is also listed in the
  `t3` CLIENT's `ignored_overrides`: the client linker never reads it, and
  a component-only change must not change the client's link hash and force
  the environment to pair again.
- The decision lives in `config/components/t3/permission-mode.sh`, its own
  script, so the file stays under the per-file size budget and the behaviour
  can be tested by running the script.

## What the operator sees

- `unset` (the default): the apply log says the key is not set and upstream's
  default applies.
- A configured mode: the apply log says
  `[OK] defaultRuntimeMode=approval-required in settings.json`.
- `unset` on a host where an earlier deploy wrote the key: the key is
  removed and the log says upstream's default applies. A value the operator
  set themselves in the T3 app is left alone and reported as such.
- Anything else: the install FAILS with a message naming the setting and its
  accepted values. A typo that silently left the fleet at full access is the
  failure this key exists to prevent.

## What is NOT in this slice

The issue also proposed an optional managed policy at
`/etc/t3code/policy.json` (`limits.maxRuntimeMode`) as an admin-enforced
ceiling. That half is deliberately not implemented: the policy file requires
an `organization` name the fleet does not have, it is written outside the
user's home (so it needs a privileged path the component does not have), and
a malformed policy makes upstream REFUSE TO START ("It will not start until
an administrator fixes this"), which is a fleet-wide outage risk if a machine
loses the file. That is a policy decision for the operator, not a default the
kit should pick. The `default_runtime_mode` key covers the reported problem -
the operator can now lower the mode - without that risk.
