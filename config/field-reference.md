# stratum config: the research notes, the field reference and the dropped fields

What the outside systems contributed to the config contract, the index of
every key and the file it lives in, the fields this drop removed and why,
and the gaps that are still open. The contract itself - the layout, the
rules and the install, update, origin and client link contracts - is in
[README.md](README.md).

## What the research changed (nono, and others)

The design was cross-checked against three outside systems. What each
one contributed:

**nono** (`nolabs-ai/nono`) - the reference for a config format that
has to carry secrets safely:

| Nono | Adopted here |
|---|---|
| `env_credentials` maps a secret to an env var | `[secrets.<n>]` registry + `[secret_bindings]` |
| `source` URIs (`env://`, `file://`) | `secrets.<n>.source` - the same URI set |
| `env_var` must be explicit when a URI cannot be uppercased into a name | `secret_bindings.<n>.env` is always explicit |
| `when` platform predicates (`macos:>=15`, `!linux:nixos`) | `secrets.<n>.when` |
| `environment.allow_vars` / `deny_vars` glob filtering | `machines.<n>.env_policy.allow` / `.deny` |
| `redaction.extra_env_vars` glob patterns | `[kit].redact_env` |
| `min_nono_version` gating | `min_kit_version` on every manifest |
| JSON Schema as the source of truth, generated from the types | `schema/*.json` + `validate.py` |
| `packs` at `packages/<namespace>/<name>/` with a lockfile | `origins/` and `components/` dirs (lockfile lands with `*_sources`) |

**codex** - the `model_provider` / `[model_providers]` split: one
*name* to select, one *table* to define. Adopted as
`[origins.<instance>] type = "<plugin>"`: a machine names an
instance, an instance names a plugin.

**magpie plugins** - the namespaced `packages/<id>/` layout with a
`"magpie": {...}` manifest key. Adopted as the per-plugin directory
plus its own manifest file, so a plugin is self-describing.

**Bifrost** - `$schema` plus separated keys from definitions.
Adopted as `schema/` beside the config, and as the split between a
service's *defaults* (`component.toml [config]`) and the user's *values*
(`components/<name>/config.toml`).

## Field reference - every key and where it lives

`config/schema/component.schema.json` is the source of truth for what
each component.toml field means; this table only indexes which file a
key lives in.

| Key | File | Meaning |
|---|---|---|
| `kit.version` | config.toml | Config format version |
| `kit.default_runtime` | config.toml | Runtime floor: bare |
| `kit.origin_sources` / `component_sources` / `client_sources` | config.toml | Named plugin sources (`source/name`) |
| `kit.redact_env` | config.toml | Env patterns redacted in output |
| `origins.<i>.type` | config.toml | Which plugin this instance uses |
| `origins.<i>.lifecycle` | config.toml | `owned` (default) or `adopted`. Adopted machines are never deleted without `--force` |
| `origins.<i>.<setting>` | config.toml | Instance settings -> `STRATUM_ORIGIN_<KEY>` |
| `machines.<m>.origin_settings` | config.toml | Per-machine origin settings, override the instance ones |
| `machines.<m>.origin` | config.toml | Origin instance, or absent for ssh |
| `machines.<m>.address` | config.toml | `user@host[:port]` for ssh |
| `machines.<m>.runtime` | config.toml | Runtime for this machine |
| `machines.<m>.components` | config.toml | Which components run here |
| `machines.<m>.default_agent` | config.toml | Which installed agent is this machine's default |
| `machines.<m>.clients` | config.toml | Which local apps link this host |
| `machines.<m>.secrets` | config.toml | Extra machine-wide secrets |
| `machines.<m>.secret_env` | config.toml | Env var name -> `[secrets]` name, landed as `~/.config/stratum/machine.env` |
| `machines.<m>.env` | config.toml | Plain env values (never secrets) |
| `machines.<m>.env_policy` | config.toml | `allow` / `deny` env filters |
| `machines.<m>.overrides.<name>` | config.toml | Per-machine component settings |
| `secrets.<n>.source` | config.toml | Where the value comes from |
| `secrets.<n>.when` | config.toml | Platform predicate |
| `secrets.<n>.required` | config.toml | Missing value = error or warning |
| `name` / `description` | both manifests | Identity |
| `version` / `min_kit_version` | both manifests | Plugin version + kit compatibility floor |
| `cli` / `verbs` / `capabilities` | origin.toml | What the adapter can do |
| `auth` / `settings` | origin.toml | Credential env vars, login cmd, instance settings, signup URL |
| `auth-check` verb | origin.toml | Optional: is this origin instance's credential still accepted? Exit 0 accepted, 1 rejected (expired, revoked, wrong scope), any other code means the plugin could not tell. `stratum doctor` runs it and fails the check on a rejected credential. An instance with no credential is named in the details but not checked - `stratum apply` preflight is what stops a deploy there |
| `runtime` / `per_machine` | component.toml | Runtime (bare only), overridable keys |
| `install` / `uninstall` / `install_version` / `update` | component.toml | Bare-runtime scripts + upstream version + optional upgrade path |
| `daemon` / `probe` / `after` | component.toml | Background service, health check, ordering |
| `source` / `destination` / `mode` / `receipt` / `backup` / `targets` | component.toml | Sync components: archive/git/s3 source, target path, mirror/copy, per-target receipt+backup |
| `targets` / `source` | component.toml | Package components: the agent that installs it, and the spec it installs |
| `program` / `agent` | component.toml | Configure program and agent contract |
| `capabilities` | component.toml | What the component offers a machine; free-form names (ADR-013) |
| `config` | component.toml | Setting defaults |
| `secret_bindings` | component.toml | Where each secret lands (env/file) |
| `scripts` / `local_bin` / `per_machine` | client.toml | Local/remote link scripts, operator CLI, overridable keys |
| `[[preflight]]` | client.toml | Read-only checks run before the link and by doctor: `binary` (on PATH) or `min_version` (reports at least `min_version`), `severity` blocking or warning |

## Dropped fields (and why)

| Dropped | Reason |
|---|---|
| `[control]`, `[target]`, `[accounts.*]`, `[packs]` | Duplicated axes or unused; `components/` and `origins/` replaced them |
| `instabox_api_key` (top level) | Belongs to a provider *instance*, not the fleet |
| `[packs].disabled` | Per-machine `components` list is the opt-out mechanism now |
| `[services.magpie.sync]` (9 fields) | Dropped with the `magpie-sync` component: the hub's own library import (Remote magpie provider) carries skills, MCP servers, prompts and model names, so S3 sync is not needed |
| `[services.magpie.sync.keys]` | Secret *values* live in auth.json / a secret source |
| `deploy/<name>/` | Duplicate axis with `components/<name>/`; detail moved into `[machines.*]` + `overrides` |
| `component.toml [secrets]` (name -> auth.json path) | Duplicated the fleet registry; the binding now names the logical secret, the fleet registry names the source |
| `component.toml version` (as the upstream version) | Ambiguous with the manifest's own version; split into `version` + `install_version` |
| `[secrets.*].env` / `.file` (fleet-level delivery) | Delivery belongs to the consumer; the fleet says only where the value comes from |

## Still to come (not in this drop)

- Version reporting for `stratum update`: v1 ships update.sh with no
  version tracking - `update --dry-run` says "would update", not
  "0.1.5538 -> latest". Two candidate designs (version_probe field vs
  on-host state file) are deferred until "would update" proves annoying.
- `*_sources` git fetching has no update verb yet; path and git sources load
  manifests and register plugins as `source/name`, but there is no
  `stratum sources update`. Applied versions ARE recorded per machine in
  `locks/<machine>.toml` (ADR-003).
- Provider-side secret delivery (instabox `secrets select`) - the
  capability is declared; the kit-side wiring lands with the adapter.
- Sync uninstall covers `mode = "copy"` only: it restores the receipt's
  backups and removes the files the kit created. `mode = "mirror"` has no
  receipt, so there is nothing safe to remove by name and it is a no-op.
- No component currently uses `kind = "sync"`: the only one (`dotfiles`)
  was dropped when the dcg merge-guard workflow it supported was retired.
  The kind, schema, and uninstall path remain for a future sync component.

## Known gaps in this drop

- `magpie-agent-routing`'s uninstall does not unroute: magpie's verb for
  removing a routing group is not known, so it reports that the
  routing is left in place rather than guessing.
- `agent-browser`'s install needs `npm` on PATH; it fails with a message
  saying so when npm is missing.
- `instabox provider rm` is unverified: it appears in a comment in the
  old kit's `scripts/provider.sh`, but the CLI's own help was not
  confirmed against it.
