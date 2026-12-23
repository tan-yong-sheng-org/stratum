# stratum - configuration and plugin layout

The kit source. An install splits it in two: plugin code goes to
`~/.stratum/kit/`, fleet intent to `~/.config/stratum/`.

```
config/{origins,components,clients}/   built-in plugins  -> ~/.stratum/kit/
config/schema/                         JSON Schemas      -> ~/.stratum/kit/
config/config.toml                     fleet intent      -> ~/.config/stratum/
config/auth.example.json               secret template   -> cp to auth.json, fill in
```

Copying this whole directory to `~/.config/stratum/` still works - a config
directory that carries plugin directories is treated as its own kit home -
but it keeps fleet config mixed with plugin code (ADR-002 splits them apart).

The template is `auth.example.json`, NOT `auth.json`. A whole-directory copy
must never produce a file named `auth.json`: that file holds live secret
values, and a template copy would overwrite them with `REPLACE_ME`
placeholders. Deploy with `cp config/auth.example.json
~/.config/stratum/auth.json` (mode 0600) and fill in real values.

## Layout

`~/.config/stratum/` holds fleet config and state only. Plugin code lives in
`~/.stratum/`.

```
config.toml              # fleet intent: origin instances, machines, secret sources
auth.json                # secret values only, mode 0600, never commit
locks/<machine>.toml     # what was actually applied, per machine (ADR-003)
client-ssh/              # ssh config files for client links (runtime state)
```

The kit also writes these INTO each managed machine's `~/.config/stratum/`,
never on the control plane:

```
machine.env              # machine-wide secret_env landing (mode 0600)
stratum.json             # landing record: paths, mode, hash (never a secret)
```

Built-in plugins ship with the kit under `~/.stratum/kit/`; user-authored
plugins live under `~/.stratum/plugins/` and are referenced as `user/<key>`
(ADR-002).

```
~/.stratum/
  kit/
    origins/<plugin>/    origin.toml (manifest), origin.sh (adapter)
    components/<name>/   component.toml (manifest), config.toml (your values),
                          install.sh, uninstall.sh
    clients/<name>/      client.toml (manifest), link.sh + unlink.sh (local),
                          remote-link.sh + remote-unlink.sh (target)
    schema/              JSON Schemas (same as config/schema)
  plugins/               user-authored, namespaced user/<key>
```

Each built-in plugin ships a manifest that names it and describes what it
does; component manifests also state their kind. So
`ls config/{origins,components,clients}/` is the inventory.

## The rules

1. **One place per kind of thing.** Machines and secret *sources* live in
   `config.toml`; origin *plugins* in `origins/`; component *settings* in
   `components/<name>/`; secret *values* in `auth.json` (or wherever
   `[secrets.<name>].source` points). Nothing appears twice.

2. **Three plugin axes, one pattern.** `origins/<plugin>/` gets a machine,
   `components/<name>/` fills it, `clients/<name>/` points at it from your
   laptop. Each resolves bare names to built-ins, then through the
   `[kit].origin_sources` / `component_sources` / `client_sources` keys, as
   `source/name`. A source entry is `name=path:/dir` or
   `name=git:<url>[@ref]` (a bare path also works); the directory holds
   plugin subdirs with the usual manifests.

3. **Instances select plugins.** `[origins.<name>] type = "<plugin>"`. A
   machine names an *instance* (`origin = "work"`), never a plugin. You need
   an instance per account, or when the plugin takes settings.

   ```toml
   [origins.work]
   type = "instabox"
   region = "auto"

   [machines.dev-box]
   origin = "work"        # the instance, not the plugin
   ```

3a. **An origin instance is an ACCOUNT; a machine is a ROLE.** What differs
   between two machines of one account belongs on the machine, not the
   instance: sandbox template, size, disk, region override. The instance
   holds what the account has (region, team, org). `[machines.<name>.
   origin_settings]` overrides instance defaults and reaches the adapter as
   `STRATUM_ORIGIN_<KEY>`, same mechanism as instance settings. Merge order:
   `origin.toml [settings]` <- `[origins.<i>]` <-
   `[machines.<m>.origin_settings]`.

   So `template = "agent-browser"` belongs to the machine that wants a
   desktop, not to the account that pays for it: an instance default for
   `template` silently puts a full desktop on every machine you create.

4. **Merge order for component settings:** `component.toml [config]` defaults
   <- `components/<name>/config.toml` <-
   `[machines.<name>.overrides.<name>]` (only keys in the component's
   `per_machine` list). The kit exports the merged result to install.sh as
   `STRATUM_COMPONENT_<KEY>` env vars.

5. **One secret registry, split by responsibility.** `config.toml`
   `[secrets.<name>].source` says where a secret's VALUE comes from. The
   component that consumes it says WHERE it lands, in its own
   `component.toml` `[secret_bindings]` (env var and/or file). The fleet
   never repeats a consumer's binding, and a component never names a
   source. A secret that is bound but not registered is a config error.

   | Source | Meaning |
   |---|---|
   | `auth.json://secrets.<name>` | the kit's own store (default) |
   | `env://VAR` | an environment variable on the kit host |
   | `file:///abs/path` | a file on the kit host |

   Secrets reach install.sh as staged files under `$STRATUM_SECRETS_DIR`, at
   the path the binding names, mode 0600, never in argv or logs. A provider
   may declare a `secrets` capability (instabox does, altare does not), but
   provider-side delivery is not wired into `apply`: component secrets are
   staged on the machine's disk.

   **Machine-wide env vars.** `[machines.<name>.secret_env]` maps an env var
   name on the VM to a `[secrets]` registry name - the key is the env var,
   the value is the registry name, never the secret itself:

   ```toml
   [machines.build-runner.secret_env]
   GH_TOKEN = "github-token"
   ```

   `stratum apply` resolves those values into `~/.config/stratum/machine.env`
   on the VM (mode 0600) and appends an idempotent source line to
   `~/.profile`. The values never appear in argv or output. The landing is
   recorded in `~/.config/stratum/stratum.json` (paths, mode, hash, the
   exact .profile line - never a secret value), so `stratum delete
   --uninstall-first` and `--uninstall-only` remove exactly those files, and
   an `apply` whose config dropped `secret_env` removes the stale landing.
   Apply also deletes its `/tmp/stratum-<id>` scratch dir (staged secrets)
   on success and on failure.

6. **Runtime per service.** `component.toml runtime` = bare | podman |
   docker; the SERVICE's runtime wins, then the machine's, then
   `[kit].default_runtime` as the floor. A service that must run on the host
   (tailscale, t3) says `bare` and is not moved into a container by a
   machine-level default. Container runtimes read `[container]` and own
   pull/run/stop/remove - install.sh is only the bare fallback.

7. **Plain env is recorded, not applied.** `[machines.<name>.env]` holds
   plain values only (never secrets). The kit records them and shows the
   names in `stratum status --wide`; it does not pass them to the machine or
   to the origin adapter.

8. **Provenance is derived, not declared.** A plugin's origin is whichever
   source resolved its name - built-in or a named entry in `*_sources`.
   Nothing in a manifest claims an author it didn't earn.

9. **Plugins declare their own floor.** Every manifest carries `version` and
   `min_kit_version`. The kit refuses a plugin whose `min_kit_version` is
   newer than the kit itself, instead of failing halfway through a deploy.

## Plugin contracts

Components. `install.sh` runs on the target machine as the deploy user.

- `$1` = upstream artifact version from `component.toml install_version`
- `STRATUM_COMPONENT_<KEY>` env = merged settings
- `$STRATUM_SECRETS_DIR/<file>` = staged secret files, mode 0600, at the path
  each `[secret_bindings]` entry names
- idempotent; never puts a secret in argv or logs

`uninstall.sh` is optional. It runs with no argument, no merged settings and
no staged secrets; it gets `STRATUM_PURGE=true` when the run purges
(`stratum delete --host NAME --uninstall-first --purge`), and a package
also gets `STRATUM_COMPONENT_SOURCE` plus the agent command and CLI when
they resolve.

`update.sh` is optional. When present, `stratum update` upgrades an
installed component in place, with the same inputs as `install.sh` ($1,
`STRATUM_COMPONENT_*`, `STRATUM_COMPONENT_SOURCE` for packages,
`STRATUM_SECRETS_DIR`). The kit runs it ONLY when the component's probe
passes, and re-runs the probe after - a probe failure after a successful
script is the real failure signal. `configure` and `sync` cannot declare
`update`: their "update" is re-running `install.sh`, which `apply` already
does. `stratum update` skips components without `update`, and components
whose probe fails (not installed or unhealthy - run `apply` first).

Origins. `origin.sh` runs with `$1` = verb and the remaining args
verb-specific; the canonical verbs and their exit codes are in
`origins/README.md`.

- `STRATUM_ORIGIN_<KEY>` env = instance settings, with the machine's
  `origin_settings` merged over them
- credentials via the vendor CLI's own env vars (e.g. `INSTABOX_API_KEY`)
- stdout = result, stderr = diagnostics, exit 0 = ok

Clients. The kit runs `remote_link` on the target through the origin and
pipes its stdout into `link` on the control plane.

- the remote half prints one tab-separated line: `URL<TAB>TOKEN<TAB>EXPIRES`
  (earlier `SERVE_STATE:` diagnostics lines are allowed; `link.sh` picks the
  line that contains a tab)
- the kit resolves the URL before calling the remote half, control-plane
  side: a client `public_url` override wins, else a `port` override asks the
  origin's `url` verb for the published-port URL, else the remote half
  discovers it itself (t3's tailscale flow)
- the kit passes `ttl label public_url` as argv to `remote_link` and
  `access label` to `link`; the merged `[config]` plus per-machine overrides
  feed both

## Validation

`schema/` holds a JSON Schema for every file the kit reads:

| File | Schema |
|---|---|
| `config.toml` | `schema/config.schema.json` |
| `origins/<p>/origin.toml` | `schema/origin.schema.json` |
| `components/<n>/component.toml` | `schema/component.schema.json` |
| `clients/<c>/client.toml` | `schema/client.schema.json` |
| `stacks/<n>/stack.toml` | `schema/stack.schema.json` |
| both plugin envelopes | `schema/plugin.schema.json` |

A config that parses but violates a schema is a config error, not a runtime
surprise. The kit validates before it changes anything.

`schema/validate.py` runs parse, schema, and cross-references (every
machine's origin instance, component list and secrets exist; every override
key is in the service's `per_machine` list; every secret binding is
registered). It needs `jsonschema` and `referencing`:

```sh
python3 -m venv .venv && .venv/bin/pip install jsonschema referencing
.venv/bin/python config/schema/validate.py ~/.config/stratum   # from the repo root
```

It prints `clean` and exits 0, or lists every problem and exits 1.

## Field reference - where each key lives

`config.toml` only. Plugin manifest fields live in
`schema/origin.schema.json`, `schema/component.schema.json` and
`schema/client.schema.json`.

| Key | File | Meaning |
|---|---|---|
| `kit.version` | config.toml | Config format version |
| `kit.default_runtime` | config.toml | Runtime floor: bare/podman/docker |
| `kit.kit_source` | config.toml | Directory the built-in plugins sync from; empty to infer it |
| `kit.origin_sources` / `component_sources` / `client_sources` | config.toml | Named plugin sources (`source/name`) |
| `deploy.max_parallel_creates` | config.toml | Machines created at once per provider type |
| `deploy.create_interval` | config.toml | Minimum spacing between two creates, as a Go duration |
| `origins.<i>.type` | config.toml | Which plugin this instance uses |
| `origins.<i>.lifecycle` | config.toml | `owned` (default) or `adopted`; adopted machines are never deleted without `--force` |
| `origins.<i>.region` / `template` / `team` / `location` | config.toml | Named instance fields; they win over `settings` |
| `origins.<i>.<setting>` | config.toml | Instance settings -> `STRATUM_ORIGIN_<KEY>` |
| `machines.<m>.origin_settings` | config.toml | Per-machine origin settings, override the instance ones |
| `machines.<m>.origin` | config.toml | Origin instance, or absent for ssh |
| `machines.<m>.address` | config.toml | `user@host[:port]` for ssh |
| `machines.<m>.runtime` | config.toml | Runtime for this machine |
| `machines.<m>.components` | config.toml | Which components run here |
| `machines.<m>.default_agent` | config.toml | Which installed agent is this machine's default |
| `machines.<m>.clients` | config.toml | Which local apps link this host |
| `machines.<m>.secrets` | config.toml | Extra machine-wide secrets |
| `machines.<m>.secret_env` | config.toml | Env var name -> `[secrets]` name, landed as `machine.env` |
| `machines.<m>.env` | config.toml | Plain env values (never secrets) |
| `machines.<m>.overrides.<name>` | config.toml | Per-machine component settings |
| `machines.<m>.profile` | config.toml | Profile this machine inherits; its own fields win |
| `profiles.<p>.origin` | config.toml | Origin instance for a machine that names none |
| `profiles.<p>.components` | config.toml | Components every inheriting machine gets |
| `profiles.<p>.agents` | config.toml | Agent components added on top of those |
| `profiles.<p>.default_agent` | config.toml | Agent a machine that names none uses |
| `secrets.<n>.source` | config.toml | Where the value comes from |
| `stacks.enabled` | config.toml | Names of stacks under `stacks/` to switch on |

## Known gaps in this drop

- `magpie-agent-routing`'s uninstall does not unroute: magpie's verb for
  removing a routing group is not known, so it reports that the routing is
  left in place rather than guessing.
- `agent-browser`'s bare-runtime install is a stub - it fails with a message
  pointing at the container runtimes.
- `instabox provider rm` is unverified: it appears in a comment in the old
  kit's `scripts/provider.sh`, but the CLI's own help was not confirmed
  against it.
- `altare` has no recursive file copy and no provider-side secrets, so the
  kit falls back to `exec` + `tar` for file transfer there.
