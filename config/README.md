# stratum - configuration and plugin layout

This directory is the kit source. It holds two different things, and an
install splits them apart:

```
config/{origins,components,clients}/   built-in plugins  -> ~/.stratum/kit/
config/schema/                         JSON Schemas      -> ~/.stratum/kit/
config/config.toml                     fleet intent      -> ~/.config/stratum/
config/auth.example.json               secret template   -> cp to auth.json, fill in
```

Copying this whole directory to `~/.config/stratum/` still works, because a
config directory that carries plugin directories is treated as its own kit
directory. It just keeps the fleet config mixed with plugin code, which is
the layout ADR-002 splits apart.

The secret file is `auth.example.json`, NOT `auth.json`, on purpose. A
whole-directory copy must never produce a file named `auth.json`: that file
holds live secret values, and a template copy would overwrite them with
`REPLACE_ME` placeholders. Deploy with `cp config/auth.example.json
~/.config/stratum/auth.json` (mode 0600) and fill in real values. A copy
that predates this rename and carried `config/auth.json` was the root cause
of the placeholder-rewriting incident: the deploy script copied the template
over the live secrets.

## Layout

`~/.config/stratum/` holds fleet config and state only. Plugin code lives
in `~/.stratum/` (see below).

```
config.toml              # fleet intent: origin instances, machines, secret sources
auth.json                # secret values only, mode 0600, never commit
locks/<machine>.toml     # what was actually applied, per machine (ADR-003)
client-ssh/              # ssh config files for client links (runtime state)
README.md                # this file
```

The kit also writes these INTO each managed machine's `~/.config/stratum/`,
never on the control plane:

```
machine.env              # machine-wide secret_env landing (mode 0600)
stratum.json             # landing record: paths, mode, hash (never a secret)
```

Plugin code is NOT here. Built-in plugins ship with the kit under
`~/.stratum/kit/`; user-authored plugins live under `~/.stratum/plugins/`
and are referenced as `user/<key>` (ADR-002).

```
~/.stratum/
  kit/
    origins/<plugin>/    # built-in: how a machine comes to exist
      origin.toml          manifest: verbs, capabilities, auth, settings
      origin.sh            adapter: canonical verbs -> vendor's CLI
    components/<name>/   # built-in: what is on a machine
      component.toml       manifest: kind, how it installs, config schema
      config.toml          YOUR values for [config] keys (kit reads, never writes)
      install.sh           install / sync / configure script (contract below)
      uninstall.sh         removal
    clients/<name>/      # built-in: what points at a machine from your laptop
      client.toml          manifest: requires, link scripts
      link.sh / unlink.sh      local side
      remote-link.sh / remote-unlink.sh   target side
    schema/              # JSON Schemas (same as config/schema)
  plugins/               # user-authored, namespaced user/<key>
    origins/ components/ clients/
```

The three plugin axes keep their old meaning: `origins/<plugin>/` answers
"how does a machine come to exist?", `components/<name>/` answers "what is
on it?", `clients/<name>/` answers "what points at it from my laptop?".

Resolution order for a plugin reference: a **self-contained config
directory** (one that still carries `origins/`, `components/` or `clients/`)
is used as its own kit home, so a repo checkout keeps working; otherwise
`$STRATUM_KIT_DIR`, then `~/.stratum/kit/`. User plugins are always
`user/<key>` under `~/.stratum/plugins/` (`$STRATUM_USER_HOME` overrides).

Verbs: `stratum config` prints the fleet, `plan` the ordered steps,
`apply` executes them, `update` upgrades components that ship `update.sh`,
`delete` removes a machine, `graph` prints the component ordering without
secrets, `status` reports config-level and lockfile drift, and `doctor`
validates config, origin CLIs, runtimes, client binaries and secret
availability. `status`/`doctor`/`graph` are read-only.

Components shipped in this drop:

| Component | Kind | What it does |
|---|---|---|
| `tailscale` | install | Installs Tailscale, joins the tailnet with a staged auth key |
| `magpie` | install | Installs the magpie CLI, runs the web daemon when enabled |
| `magpie-hub-provider` | configure | Registers the hub gateway as a provider inside magpie |
| `magpie-agent-routing` | configure | Points the coding agents at the hub's routing group |
| `pi` | agent | Installs the pi coding agent via its upstream installer |
| `codex` | agent | Installs the OpenAI Codex CLI from its release asset |
| `pi-packages` | package | Pi packages Pi installs itself (git sources, own postinstall) |
| `t3` | install | Installs T3 Code, runs `t3 serve` as a systemd user service |
| `t3-transport` | install | Host-preserving reverse proxy that publishes a loopback-bound `t3 serve` |
| `herdr-core` | install | Installs the herdr-core CLI (`hc`) and its headless server |
| `agent-browser` | install | Headless Chromium + browser MCP (container recipe) |
| `agent-device` | install | Installs the agent-device CLI for driving a phone, tablet or TV |

Clients shipped in this drop (`clients/<name>/`):

| Client | What it links |
|---|---|
| `t3` | T3 Code on the control plane to the host's `t3 serve` |
| `herdr-app` | the herdr desktop app to the host's `hc` machine registry |
| `orca` | the Orca app on the control plane to the host's Orca runtime |

## The rules

1. **One place per kind of thing.** Machines and secret *sources* live in
   `config.toml`. Origin *plugins* live in `origins/`, component
   *settings* in `components/<name>/`, secret *values* in `auth.json` (or
   wherever `[secrets.<name>].source` points). Nothing appears twice.

2. **Three plugin axes, one pattern.** `origins/<plugin>/` answers "how
   does a machine come to exist?" `components/<name>/` answers "what is on
   it?" `clients/<name>/` answers "what points at it from my laptop?" Each
   resolves bare names to built-ins, then through `[kit].origin_sources` /
   `component_sources` / `client_sources`, as `source/name`. A source entry
   is `name=path:/dir` or `name=git:<url>[@ref]` (a bare path also works);
   the directory holds plugin subdirs with the usual manifests.

3. **Instances select plugins.** `[origins.<name>] type = "<plugin>"`.
   A machine names an *instance* (`origin = "work"`), never a plugin.
   You need an instance per account, or when the plugin takes settings.

3a. **An origin instance is an ACCOUNT; a machine is a ROLE.** Anything
   that differs between two machines of the same account belongs on the
   machine, not the instance: sandbox template, size, disk, region
   override. The instance holds what the account has (region, team,
   org). `[machines.<name>.origin_settings]` overrides the instance
   defaults and reaches the adapter as `STRATUM_ORIGIN_<KEY>`, same
   mechanism as instance settings - the adapter decides what a key
   means. Merge order: `origin.toml [settings]` <- `[origins.<i>]` <-
   `[machines.<m>.origin_settings]`.

   Concretely: `template = "agent-browser"` belongs to the machine that
   wants a desktop, not to the account that pays for it. An instance
   default for `template` silently puts a full desktop on every
   machine you create.

4. **Merge order for component settings:**
   `component.toml [config]` defaults <- `components/<name>/config.toml`
   <- `[machines.<name>.overrides.<name>]` (only keys in the
   component's `per_machine` list). The kit exports the merged result to
   install.sh as `STRATUM_COMPONENT_<KEY>` env vars.

5. **One secret registry, split by responsibility.** `config.toml`
   `[secrets.<name>].source` says where a secret's VALUE comes from. The
   component that consumes it says WHERE it lands, in its own
   `component.toml` `[secret_bindings]` (env var and/or file). The fleet
   never repeats a consumer's binding, and a component never names a
   source. A secret that is bound but not registered is a config error.

   Value sources:

   | Source | Meaning |
   |---|---|
   | `auth.json://secrets.<name>` | the kit's own store (default) |
   | `env://VAR` | an environment variable on the kit host |
   | `file:///abs/path` | a file on the kit host |

   `when = "linux"`, `"macos:>=15"`, `"!linux:nixos"` gates a secret to
   a platform. `required = false` downgrades a missing value to a
   warning.

   Secrets reach install.sh as staged files under `$STRATUM_SECRETS_DIR`, at
   the path the binding names, mode 0600, never in argv or logs. Where a
   provider has a `secrets` capability (instabox does, the others do not),
   the kit prefers provider-side delivery so the value never touches
   the machine's disk.

   **Machine-wide env vars.** `[machines.<name>.secret_env]` maps an env
   var name on the VM to a `[secrets]` registry name (the key is the env
   var, the value is the registry name, never the secret itself):

   ```toml
   [machines.build-runner.secret_env]
   GH_TOKEN = "github-token"
   ```

   `stratum apply` resolves those values and writes them to
   `~/.config/stratum/machine.env` on the VM (mode 0600), then appends an
   idempotent source line to `~/.profile`. The values never appear in
   argv, plan output, or apply output. This is the machine-wide landing;
   a component-scoped binding still uses `secret_bindings`.

   The kit records the landing in `~/.config/stratum/stratum.json`
   (mode 0600; paths, mode, hash, and the exact .profile line - never a
   secret value). `stratum delete --uninstall-first` and
   `--uninstall-only` remove exactly those files after component
   uninstalls, and remove the .profile line only when it still matches
   byte-for-byte. An `apply` on a machine whose config dropped
   `secret_env` removes the stale landing. Apply also deletes its
   `/tmp/stratum-<id>` scratch dir (staged secrets) when it ends, on
   success and on failure.

6. **Runtime per service.** `component.toml runtime` = bare | podman |
   docker; the SERVICE's runtime wins, then the machine's, then
   `[kit].default_runtime` as the floor. A service that must run on
   the host (tailscale, t3) says `bare` and is not moved into a
   container by a machine-level default. Container runtimes read
   `[container]` and own pull/run/stop/remove - install.sh is only
   the bare fallback.

7. **Environment is filtered, not inherited blindly.**
   `[machines.<name>.env]` holds plain values only. `env_policy` has
   `allow` (when non-empty, ONLY matching vars pass) and `deny` (always
   stripped). Both use glob patterns. The kit always strips reserved
   names (`PATH`, `HOME`, `SHELL`, `LD_PRELOAD`, `NONO_*`) regardless.

8. **Output is redacted.** `[kit].redact_env` lists env var name
   patterns whose values are replaced with `[redacted]` in kit output.
   This is output hygiene, not enforcement: it changes what the kit
   prints, never what the process can read.

   The origin environment is redacted on the same rule, because an
   adapter that prints its environment on a bad request would
   otherwise put the operator's key into the agent transcript. The
   rule holds on the path where the call worked too: the transcript
   is the durable copy, and the operator never asked for a setting
   to be written down. Every value of the origin environment is
   replaced wherever it appears - a credential from `auth.json`, a
   setting, and a host variable exported under a name that says it
   holds a secret (`TOKEN`, `KEY`, `SECRET`, `PASSWORD`, `PASSWD`,
   `CREDENTIAL`).

   What the name does not decide is how short a value may be. A
   credential is replaced from three characters on. An ordinary
   setting - a region, a port - is replaced from eight characters on,
   because a shorter one is an ordinary word often enough ("auto",
   "us-iad", "22") that replacing it would rewrite the text around it.
   Name it in `[kit].redact_env` to have it replaced however short it
   is.

9. **Provenance is derived, not declared.** A plugin's origin is
   whichever source resolved its name - built-in or a named entry in
   `*_sources`. Nothing in a manifest claims an author it didn't earn.

10. **Plugins declare their own floor.** Every manifest carries
    `version` and `min_kit_version`. The kit refuses a plugin whose
    `min_kit_version` is newer than the kit itself, instead of failing
    halfway through a deploy.

## install.sh contract (components)

- `$1` = upstream artifact version from `component.toml install_version`
- `STRATUM_COMPONENT_<KEY>` env = merged settings
- `$STRATUM_SECRETS_DIR/<file>` = staged secret files, mode 0600, at the path
  each `[secret_bindings]` entry names
- Runs on the target machine as the deploy user; must be idempotent;
  never puts a secret in argv or logs.

## update.sh contract (components)

`update.sh` is optional. When present, `stratum update` upgrades an
already-installed component in place. It receives the same inputs as
`install.sh` ($1, STRATUM_COMPONENT_*, STRATUM_COMPONENT_SOURCE for
packages, STRATUM_SECRETS_DIR). The kit runs it ONLY when the
component's probe passes, and re-runs the probe after - a probe
failure after a successful script is the real failure signal.

`configure` and `sync` cannot declare `update`: their "update" is
re-running `install.sh`, which `apply` already does. `stratum update`
skips components without `update` silently and components whose probe
fails (not installed or unhealthy - run `apply` first).

## origin.sh contract (origins)

- `$1` = verb, remaining args verb-specific
- `STRATUM_ORIGIN_<KEY>` env = instance settings, with the machine's
  `origin_settings` merged over them
- Credentials via the vendor CLI's own env vars (e.g. `INSTABOX_API_KEY`)
- stdout = result, stderr = diagnostics, exit 0 = ok
- `exists` returns **2** when the API failed, distinct from 1 (absent) -
  the kit must never create a duplicate because a network blinked.
- `url <name> <port>` (origins that publish ports, e.g. instabox) prints
  the public URL of one published port, publishing it first when missing.
  It is idempotent, so a client plugin can call it on every link.

## client link contract (clients)

- The kit runs `remote_link` on the target through the origin and pipes
  its stdout into `link` on the control plane.
- The remote half prints one tab-separated line:
  `URL<TAB>TOKEN<TAB>EXPIRES` (earlier `SERVE_STATE:` diagnostics lines
  are allowed; `link.sh` picks the line that contains a tab).
- The kit resolves the URL before calling the remote half, control-plane
  side: a client `public_url` override wins, else a `port` override asks
  the origin's `url` verb for the published-port URL, else the remote
  half discovers it itself (t3's tailscale flow).
- The kit passes `ttl label public_url` as argv to `remote_link` and
  `access label` to `link`; the merged `[config]` plus per-machine
  overrides feed both.

## Validation

`schema/` holds JSON Schemas for every file the kit reads:

| File | Schema |
|---|---|
| `config.toml` | `schema/config.schema.json` |
| `origins/<p>/origin.toml` | `schema/origin.schema.json` |
| `components/<n>/component.toml` | `schema/component.schema.json` |
| both plugin envelopes | `schema/plugin.schema.json` |

A config that parses but violates a schema is a config error, not a
runtime surprise. The kit validates before it changes anything.

`schema/validate.py` runs the whole check - parse, schema, and
cross-references (every machine's origin instance, component list and
secrets exist; every override key is in the service's `per_machine`
list; every secret binding is registered). It needs `jsonschema` and
`referencing`:

```sh
python3 -m venv .venv && .venv/bin/pip install jsonschema referencing
.venv/bin/python config/schema/validate.py ~/.config/stratum   # from the repo root
```

It prints `clean` and exits 0, or lists every problem and exits 1.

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
| `kit.default_runtime` | config.toml | Runtime floor: bare/podman/docker |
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
| `runtime` / `per_machine` | component.toml | Runtime default, overridable keys |
| `install` / `uninstall` / `install_version` / `update` | component.toml | Bare-runtime scripts + upstream version + optional upgrade path |
| `daemon` / `probe` / `after` | component.toml | Background service, health check, ordering |
| `source` / `destination` / `mode` / `receipt` / `backup` / `targets` | component.toml | Sync components: archive/git/s3 source, target path, mirror/copy, per-target receipt+backup |
| `targets` / `source` | component.toml | Package components: the agent that installs it, and the spec it installs |
| `program` / `agent` | component.toml | Configure program and agent contract |
| `capabilities` | component.toml | What the component offers a machine; free-form names (ADR-013) |
| `config` | component.toml | Setting defaults |
| `secret_bindings` | component.toml | Where each secret lands (env/file) |
| `container` | component.toml | Image, command, volumes, ports, env |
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
- `agent-browser`'s bare-runtime install is a stub - it fails with a
  message pointing at the container runtimes.
- `instabox provider rm` is unverified: it appears in a comment in the
  old kit's `scripts/provider.sh`, but the CLI's own help was not
  confirmed against it.
