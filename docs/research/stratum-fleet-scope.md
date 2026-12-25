# Research: what stratum's model says about a fleet-scoped resource

Ticket: issue #186, a child of the wayfinder map #185 ("Map: the tailnet and
the operator surface").

Question: what does stratum's model already say about a fleet-scoped
resource, and what would each candidate model have to change?

## Scope, sources and method

Primary sources only: this repository's own files, schema, ADRs and history.

Two trees are cited:

- `main` files are cited by repo-relative path and line number. The tree read
  was the branch base `origin/main` at commit `19556d2`, which is what the
  research branch is cut from. Paths are relative to the repo root.
- Files that exist only on the open PR #182 branch are cited as
  `origin/feat/web-ui:<path>:<line>`. That branch is based on `develop`, not
  `main` (`origin/feat/web-ui:docs/plan/web-ui.md:3`), so the diff scope
  numbers below use `origin/develop...origin/feat/web-ui` (94 files), not
  `origin/main...origin/feat/web-ui` (464 files, inflated by `main` being
  behind `develop`).

Vocabulary is stratum's own (`GLOSSARY.md`): **Machine**, **Origin**,
**Component**, **Probe**, **Step**, **Plan**, **Apply**, **Lockfile**.

## 1. The short answer

Stratum has no first-class "fleet-scoped resource" type. What it has is a
per-machine override whitelist, and fleet scope is the default.

A fact is fleet-scoped in stratum exactly when no machine is allowed to
override it. That is expressed negatively: a component lists the `[config]`
keys a machine may override in `per_machine`, and every key it does not list
is fleet-wide. The tailscale component lists none, so its `up_flags` and
`serve` are one value for the whole fleet.

The consequence for the operator surface is that a fleet-scoped fact is
already expressible, already stored fleet-wide, and already secret-safe
without any model change. What the model does not have is a way to show one
fleet-wide change as one thing: `plan`, the lockfile and `status` are all
keyed by machine.

## 2. What the model already expresses about a fleet-scoped fact

### 2.1 The config file is the fleet's; components are how it reaches machines

`config/config.toml:1-15` states the division of labour directly:

```
# stratum - fleet config
#
# This file is deliberately thin. It says:
#   - which origin PLUGINS exist        origins/<name>/origin.toml
#   - which origin INSTANCES you have  [origins.<name>]  (type selects the plugin)
#   - which machines exist             [machines.<name>]
#   - what is ON each machine          machines.<name>.components
#   - which local apps link to a host  machines.<name>.clients
#   - where secret VALUES come from    [secrets.<name>]
#
# It does NOT hold:
#   - origin credentials -> auth.json (origins.<instance>.*)
#   - component settings -> components/<name>/component.toml + config.toml
#   - secret VALUES       -> auth.json (secrets.<name>.*)
#   - where a secret LANDS -> components/<name>/component.toml ([secret_bindings])
```

The top level of the fleet config is `additionalProperties: false`
(`config/schema/config.schema.json:7`) with required `kit`, `origins`,
`machines`, `secrets` (`config/schema/config.schema.json:8-13`). The
top-level tables are:

| Table | Line | Scope |
| --- | --- | --- |
| `kit` | `config/schema/config.schema.json:15-66` | fleet |
| `deploy` | `config/schema/config.schema.json:67-85` | fleet ("Fleet-wide create pacing", line 70) |
| `origins` | `config/schema/config.schema.json:86-92` | fleet (origin instances) |
| `machines` | `config/schema/config.schema.json:93-99` | fleet (the machine list) |
| `profiles` | `config/schema/config.schema.json:100-106` | fleet (reusable sets machines inherit) |
| `secrets` | `config/schema/config.schema.json:107-113` | fleet ("The ONE secret registry", line 109) |
| `stacks` | `config/schema/config.schema.json:114-...` | fleet |

So the precedent for a fleet-scoped concept in the config is strong:
`[deploy]`, `[profiles]`, `[stacks]` and `[secrets]` are all fleet-scoped
tables that already live in `config.toml` without being a new plugin axis.
ADR-001 (`docs/adr/ADR-001-three-axis-config-model.md:13-17`) keeps three
axes (`origins/`, `components/`, `clients/`), and its consequence at line 22
is that component `kind` absorbs new concepts "without inventing new
top-level axes". A new fleet-scoped *table* is not a new axis; a new
fleet-scoped *plugin directory* would be.

### 2.2 `per_machine` is the whole scope switch

The schema states the rule in one line
(`config/schema/component.schema.json:26-31`):

```
"per_machine": {
  "type": "array",
  "items": { "type": "string" },
  "default": [],
  "description": "[config] keys a machine may override. Anything else in overrides is a config error."
},
```

The Go side is `internal/config/plugins.go:79`
(`PerMachine []string \`toml:"per_machine"\``), and the merge is
`internal/config/componentconfig.go:35-73`:

```
35	func (d *Doc) ComponentConfig(m Machine, c *Component) (map[string]any, error) {
36		merged := map[string]any{}
37		for k, v := range c.Config {
38			merged[k] = v
39		}
...
60		for k, v := range m.Overrides[c.Name] {
61			if !contains(c.PerMachine, k) {
62				continue
63			}
64			merged[k] = v
65		}
```

The merge order is documented at `internal/config/componentconfig.go:23-28`:
manifest `[config]`, then the component's own `config.toml` overlay, then
the machine's per-component overrides for the keys the component declares as
per-machine.

There is a discrepancy worth naming precisely, because both halves are
correct and the schema wording alone would mislead a reader.

- The schema says an override of a non-`per_machine` key "is a config
  error" (`config/schema/component.schema.json:30`). The validator enforces
  that: `internal/config/validate_machine.go:162-193` rejects it with
  "`%s.overrides.%s.%s is not in that component's per_machine list`"
  (line 178).
- The merge function *skips* such a key rather than failing
  (`internal/config/componentconfig.go:61-63`), which is why the test is
  named `TestComponentConfigIgnoresNonPerMachineOverride`
  (`internal/apply/apply_test.go:93`). That is defence in depth for a config
  that never reached the validator.

So: an override of a fleet-wide key is rejected at validation time, and
ignored at merge time if it somehow got through.

### 2.3 The fleet secret registry and `auth.json`

The registry and the store are two different things, and that split is the
whole reason a fleet-scoped secret works today.

The registry, in the fleet config:

```
config/schema/config.schema.json:107-113
"secrets": {
 "type": "object",
 "description": "The ONE secret registry: name -> where the value comes from.",
 "additionalProperties": { "$ref": "#/$defs/secret" }
}
```

The store, next to the config, holding the values:
`internal/apply/auth.go:21-24`

```
type authFile struct {
	Secrets map[string]string         `json:"secrets"`
	Origins map[string]map[string]any `json:"origins"`
}
```

The resolution path is `internal/apply/origin.go:21-57`:

- `internal/apply/origin.go:26-29`: an empty `source` defaults to
  `auth.json://secrets.` plus the name.
- `internal/apply/origin.go:31-45`: `auth.json://secrets.<name>` reads
  `auth.json` and returns `auth.Secrets[<name>]`.
- `internal/apply/origin.go:46-53`: `env://<VAR>` and `file://<path>` are
  the other two supported sources.

Two scopes meet here. The secret NAME and its source are fleet-wide (one
registry, one `auth.json`). Where the value LANDS is per machine: a
component's `[secret_bindings]` names the registry entry and where to put it
(`config/schema/component.schema.json:145-157`, whose description at line
147 reads "WHERE this component needs a secret. The fleet's
`[secrets.<name>]` registry says where the value comes from."), and a
machine may add registry names of its own via `machines.<name>.secrets`
(`config/schema/config.schema.json:261-268`) and `secret_env`
(`config/schema/config.schema.json:269-275`).

The staging contract keeps the value off every command line.
`internal/apply/secrets.go:1-6`:

```
// Secrets: staging a secret value as a file on the target, and turning
// the secret_env map into machine environment.
//
// A secret value is never passed as an argument: an argument is visible in
// the machine's process table. It is written to a file with mode 0600 and
// the path is passed instead.
```

`internal/apply/secrets.go:19-62` resolves each binding
(`internal/apply/secrets.go:27`), pushes the value to
`<secretsDir>/<file>` (`internal/apply/secrets.go:31-35`), chmods the
secrets dir to 700 (`internal/apply/secrets.go:48`), and chmods the staged
files to 600. `internal/apply/preflight.go:25-53` proves every secret
resolves BEFORE the origin creates anything, and
`internal/apply/preflight.go:23-24` states the rule: "It never prints a
secret value: resolveSecret is used only for its error, and the origin check
looks at key PRESENCE, not content."

The binding must name a real registry entry:
`internal/config/validate_component.go:18-20` builds the registered set from
`cfg.Secrets`, and `internal/config/validate_component.go:53-58` reports
"secret_bindings.%s is not in the fleet [secrets] registry".

The CLI already surfaces the fleet registry without the value.
`cmd/stratum/main.go:212-219`:

```
	fmt.Println("\nsecrets")
	for _, name := range sortedKeys(cfg.Secrets) {
		source := cfg.Secrets[name].Source
		if source == "" {
			source = "auth.json://secrets." + name
		}
		fmt.Printf("  %-20s %s\n", name, source)
	}
```

### 2.4 What `plan`, the lockfile and `status` can say

Everything downstream is keyed by machine. This is the load-bearing fact for
the candidates below.

- `internal/plan/plan.go:22-33`: `Step` has `Machine string` as its first
  field (line 24) and its kinds are `origin`, `component`, `client`
  (`internal/plan/plan.go:16-20`). There is no fleet step kind.
- `internal/plan/plan.go:36-38` and `41-48`: `Options` has one narrowing
  field, `Host`; `Build` iterates machines and emits one `originStep` plus
  one component step per component per machine.
- `internal/lockfile/lockfile.go:79`: `Path(configDir, machine)`, so the
  lockfile is per machine. ADR-003 (`docs/adr/ADR-003-lockfile-per-machine.md:14`)
  says the same, and line 29 gives the path `<config-dir>/locks/<machine>.toml`.
- `internal/status/drift.go:40-46`: `Drift` is `Machine`, `Component`,
  `Kind`, `Detail`. The three kinds are `config`, `unrecorded`, `stale`
  (`internal/status/drift.go:28-38`).

The config hash that drives drift covers the MERGED config, and a secret
value is deliberately not part of it
(`docs/adr/ADR-003-lockfile-per-machine.md:49-53`):

```
The config hash covers the component's MERGED configuration: the manifest's
`[config]`, the component's own `config.toml` overlay and the machine's
per-machine overrides, because that is what the install script actually
saw. A secret value is deliberately NOT part of the hash. A rotated secret
must not read as config drift, and a secret must never reach a file.
```

The code matches: `internal/status/drift.go:136-145` compares
`lockfile.ConfigHash(merged)` with the recorded hash and reports
`DriftConfig` per machine per component.

### 2.5 The CLI surface

`cmd/stratum/main.go:30-59` is the verb list: `version`, `config`, `kit`,
`plugin`, `plan`, `apply`, `update`, `delete`, `graph`, `status`,
`inventory`, `doctor`, `start`, `stop`, `snapshot`.

`stratum plan` narrows with `--host` only (`cmd/stratum/main.go:243-247`).
There is no fleet-level target and no `--fleet` flag.

ADR-005 (`docs/adr/ADR-005-cli-follows-config-axes.md:13-27`) says the CLI
should mirror the config model rather than invent a separate taxonomy, and
line 27 says "Machine/component/client scoping stays explicit via `--host`
and `--component`". Note the ADR's status: "Proposed - captured in the
Stratum CLI/config artifact v4/v5; approval and implementation pending"
(`docs/adr/ADR-005-cli-follows-config-axes.md:5`). It constrains a new
concept as intent, not as a settled gate.

## 3. The tailscale component, read exactly

`config/components/tailscale/component.toml` in full (38 lines):

```
 9	name = "tailscale"
10	description = "Tailscale mesh VPN: puts the machine on the tailnet."
12	version = "1.0.0"
13	min_kit_version = 1
14	kind = "install"
16	runtime = "bare"
18	# Nothing fleet-specific here today.
19	per_machine = []
21	daemon = true
23	probe = "tailscale version"
25	install = "install.sh"
26	uninstall = "uninstall.sh"
27	install_version = "latest"
29	[config]
30	# Extra `tailscale up` flags, e.g. --accept-dns=false.
31	up_flags = []
32	# Extra `tailscale serve` targets. Empty = no serve configuration.
33	serve = []
35	[secret_bindings.tailscale-auth-key]
36	env = "TAILSCALE_AUTH_KEY"
37	file = "tailscale/auth_key"
```

The header comment (`config/components/tailscale/component.toml:6-7`) says
why the key is a file: "The auth key is read from a staged file, never from
a command line, so it never shows up in `ps` output on the target."

### 3.1 The scope consequence

`per_machine = []` means:

- The install itself is per machine. It is a `kind = "install"` component
  (`config/components/tailscale/component.toml:14`), so the plan emits one
  `install` step per machine that carries it
  (`internal/plan/plan.go:134-145` maps the default kind to `install`).
- `up_flags` and `serve` are fleet-wide. They are `[config]` keys
  (`config/components/tailscale/component.toml:29-33`) and they are not in
  `per_machine`, so no machine may override them
  (`internal/config/componentconfig.go:60-65`,
  `internal/config/validate_machine.go:162-193`). There is exactly one
  `up_flags` value and one `serve` value for the whole fleet.

The component schema does not enumerate `[config]` keys:
`config/schema/component.schema.json:140-144` types it as
`"additionalProperties": true`, with the description "Setting defaults.
Merged: these <- components/<name>/config.toml <- per-machine overrides."
So `up_flags` and `serve` are legal because the schema leaves `[config]`
open; their meaning is fixed by the component's own script.

### 3.2 Where the values go

`internal/apply/component.go:37-40` merges the config for the component on
the machine, and `internal/apply/component.go:47-50` exports each merged key
as an environment variable:

```
47		env := map[string]string{"STRATUM_SECRETS_DIR": secretsDir}
48		for k, v := range merged {
49			env["STRATUM_COMPONENT_"+envKey(k)] = envValue(v)
50		}
```

So `up_flags` reaches the script as `STRATUM_COMPONENT_UP_FLAGS`.

`config/components/tailscale/install.sh:76-78` consumes it:

```
76	while IFS= read -r flag; do
77	  [ -n "$flag" ] && up_args+=("$flag")
78	done < <(printf '%s\n' "${STRATUM_COMPONENT_UP_FLAGS:-}" | tr ',' '\n' | sed 's/^ *//;s/ *$//')
```

and `config/components/tailscale/install.sh:87` passes the flags to
`tailscale up` together with a file-backed key:

```
87	if ! sudo tailscale up "${up_args[@]}" --auth-key="file:$ts_key" > "$ts_login_out" 2>&1; then
```

### 3.3 Finding: `serve` is declared but never consumed

`serve` appears in the manifest (`config/components/tailscale/component.toml:33`)
and nowhere else. `grep -n "serve" config/components/tailscale/install.sh
config/components/tailscale/uninstall.sh` returns exactly one hit, and it is
a comment:

```
config/components/tailscale/install.sh:94:# t3's pairing step writes a Serve mapping as the machine user, and tailscaled
```

Nothing reads `STRATUM_COMPONENT_SERVE`. The manifest declares a fleet-wide
`serve` setting that no script consumes, and no schema or validator catches
it, because `[config]` is open (`config/schema/component.schema.json:143`).
This is the one concrete defect the tailscale component carries today, and
it is independent of any question about fleet-scoped models.

### 3.4 The auth key path, end to end

1. The fleet config registers the secret by name. The example fleet config
   says so at `config/config.toml:214-231`, with
   `[secrets.github-token] source = "auth.json://secrets.github-token"`
   (lines 228-229).
2. The component binds the name to a file on the machine
   (`config/components/tailscale/component.toml:35-37`).
3. Apply resolves the name to a value through the registry
   (`internal/apply/origin.go:21-45`) and stages it as a file at mode 0600
   (`internal/apply/secrets.go:31-35`, `internal/apply/secrets.go:52-62`).
4. The script reads the staged file, copies it to a 0600 temp file and
   hands `tailscale up` a path, not a value
   (`config/components/tailscale/install.sh:64-73`, `80-87`):

```
64	# The key arrives staged, mode 0600, at the path the binding names.
65	key_file="${secrets_dir:+$secrets_dir/tailscale/auth_key}"
...
71	ts_key="$(mktemp "${TMPDIR:-/tmp}/.ts_key.XXXXXX")"
72	chmod 600 "$ts_key"
73	cat "$key_file" > "$ts_key"
...
80	# --auth-key=file: reads the key from disk, so the key never appears in
81	# `tailscale up`'s own argv.
```

So the auth key is fleet-scoped in the sense that matters: one value in one
`auth.json`, named by one registry entry, used by every machine that runs
the component, and never present in a command line on any machine.

## 4. The web UI plan's secret write path

### 4.1 What the plan says

The plan's answer F (`origin/feat/web-ui:docs/plan/web-ui.md:160`):

> F | What does the gateway form write for one key? | The url into the
> provider's config, the secret name into the fleet table, and the value into
> `auth.json`. The page shows where a value comes from, never the value
> itself.

And the implementation note at `origin/feat/web-ui:docs/plan/web-ui.md:179-190`:

> The value into `auth.json`. The gateway form writes for one key: the url
> into the provider's config, the secret name into the fleet table
> `[secrets.<name>]`, and the value into `auth.json`.
>
> ... The three texts are composed in memory and checked before anything is
> written, and the write order is the fleet config, then the overlay, then
> `auth.json` last, so a refusal leaves the files as they were.
>
> ... the page shows where a value comes from, as `auth.json://secrets.<name>`,
> and never the value itself: it is in no answer, no page and no log line.

### 4.2 What the code does

The handler is `apiGatewaySet`
(`origin/feat/web-ui:internal/webui/gateway.go:397-540`). Its own header
comment (`origin/feat/web-ui:internal/webui/gateway.go:391-396`) says it
"writes the address into the component's own config, the secret's name into
the fleet's secrets table, and the value into the fleet's auth.json. Every
text is composed and checked before anything is written, so a change that
does not pass leaves the fleet as it was."

Step by step, with the branch line numbers:

1. Lock the config directory (`origin/feat/web-ui:internal/webui/gateway.go:434-435`).
2. Read the fleet config and `auth.json`
   (`origin/feat/web-ui:internal/webui/gateway.go:437-448`).
3. Compose the VALUE into `auth.json`, in memory, and refuse before any
   write if the composition fails or a value already exists
   (`origin/feat/web-ui:internal/webui/gateway.go:450-469`):
   - `auth.withSecret(target, req.Value)` at line 463,
   - the "there is already a value for ... This page does not replace one."
     conflict at lines 458-462.
4. Compose the SECRET NAME into the fleet table
   (`origin/feat/web-ui:internal/webui/gateway.go:471-492`), using
   `composeSecretTable` (`origin/feat/web-ui:internal/webui/gateway.go:288-298`),
   which inserts the block:

   ```
   block := []string{"[secrets." + name + "]", "source = " + tomlString(source)}
   ```

   It only adds the table when the secret is not already in the file
   (`origin/feat/web-ui:internal/webui/gateway.go:285-287`, and the
   early return at lines 291-293). The fleet config is then checked before
   and after (`origin/feat/web-ui:internal/webui/gateway.go:475-484`).
5. Compose the ADDRESS into the component's own `config.toml`
   (`origin/feat/web-ui:internal/webui/gateway.go:494-513`), using
   `composeOverlayURL` (`origin/feat/web-ui:internal/webui/gateway.go:310-...`),
   which puts it under the `[config]` table the kit merges over the
   manifest. The overlay is checked at line 506.
6. Write, in this order
   (`origin/feat/web-ui:internal/webui/gateway.go:515-533`):

   ```
   516		// config next, and the value last: a failure halfway leaves the value
   517		// unwritten, which is the one thing the operator cannot see.
   518		if fleetChanged {
   519			if err := writeFileAtomic(fleetPath, []byte(fleetText), fileMode(fleetPath)); err != nil {
   ...
   524		if err := writeOverlayFile(overlayPath, []byte(overlayText)); err != nil {
   ...
   528		if authText != nil {
   529			if err := writeFileAtomic(filepath.Join(s.dir, authFileName), authText, 0o600); err != nil {
   ```

   The value goes into `auth.json` at mode `0o600` (line 529).
7. Answer (`origin/feat/web-ui:internal/webui/gateway.go:534-539`):

   ```
   534		writeJSON(w, map[string]any{
   535			"ok":     true,
   536			"secret": binding,
   537			"source": source,
   538			"file":   overlayFileName,
   539		})
   ```

   The answer carries the secret NAME and its SOURCE. It does not carry the
   value.

### 4.3 Atomicity: three ordered atomic file writes, not one step

Each individual write is atomic. `writeFileAtomic`
(`origin/feat/web-ui:internal/webui/configedit.go:253-278`) writes a temp
file next to the target, fsyncs, chmods, and renames it over the target:

```
253	// writeFileAtomic writes a file by writing a temporary one next to it and
254	// renaming it over. A reader sees either the old file or the new one.
...
277		return os.Rename(name, path)
```

But the three writes are NOT one transaction. The order is deliberate and
the code says why: the value is written LAST, "so a failure halfway leaves
the value unwritten, which is the one thing the operator cannot see"
(`origin/feat/web-ui:internal/webui/gateway.go:515-517`). The plan's
stronger phrasing ("a refusal leaves the files as they were",
`origin/feat/web-ui:docs/plan/web-ui.md:186-187`) is exact for the
compose-and-check phase, which happens entirely before the first write
(`origin/feat/web-ui:internal/webui/gateway.go:450-513`). It is not exact
for a write failure after the first write: a failure at the overlay step
leaves the fleet config already written. The narrower claim in the code is
the accurate one.

### 4.4 What the page shows

- The value comes back from the server never. `gatewayRequest`
  (`origin/feat/web-ui:internal/webui/gateway.go:383-389`) carries the value
  INBOUND; no response type carries it OUTBOUND. The `GatewayForm` struct
  (`origin/feat/web-ui:internal/webui/gateway.go:40-56`) has fields for the
  key, the url key, the url, the secret name, the source, the place and a
  state (`set`, `missing`, `template`, `elsewhere`, lines 52-56), and no
  value field. `gatewayForm`
  (`origin/feat/web-ui:internal/webui/gateway.go:149-179`) fills the state
  from presence, never from content.
- The source string is the `auth.json://secrets.<name>` form. The prefix is
  the constant `authSecretPrefix = "auth.json://secrets."`
  (`origin/feat/web-ui:internal/webui/gateway.go:37`), and
  `secretSource` returns it as the default when the registry has no explicit
  source (`origin/feat/web-ui:internal/webui/gateway.go:124-131`).
- The page renders the source and the name, and states the rule in its own
  comment (`origin/feat/web-ui:internal/webui/assets/app.js:1099-1100`):
  "the fleet's auth.json, and the value never comes back to the page: the
  answer says where the value went, not what was typed."
- The place is described in words rather than as a raw path.
  `secretPlace` (`origin/feat/web-ui:internal/webui/state.go:659-671`)
  returns "the auth.json file in <dir>" plus the key, and
  `secretPlaces` (`origin/feat/web-ui:internal/webui/state.go:625-647`)
  groups secrets that share one place.

### 4.5 What the branch does NOT change

PR #182 does not change the config model:

- `config/schema/config.schema.json` is untouched.
- `config/schema/component.schema.json` is untouched.
- The only schema change is one line in `config/schema/origin.schema.json`,
  adding `"desktop"` to the origin plugin's verb enum.
- The CLI gains exactly one verb, `stratum web`
  (`cmd/stratum/web.go`, wired at `cmd/stratum/main.go`).
- `internal/plan/plan.go` changes by 27 lines, all of it a `Detail` string
  for sync steps, not a new step kind.

So the web-ui plan is a READ of the existing model plus three approved
writes to files that already exist. It proposes no new fleet-scoped concept
and no new component kind.

## 5. The three candidates

### 5.1 Candidate (a): a new fleet-scoped concept in the config

A new top-level table in `config.toml`, for example `[tailnet]`.

Schema:

- `config/schema/config.schema.json` is `additionalProperties: false`
  (line 7), so a new top-level key must be added there, with its own
  `additionalProperties: false` object and a description. The `[deploy]`
  table (lines 67-85) is the shape to copy.
- If the concept needs to be referenced from a component manifest, then
  `config/schema/component.schema.json` gains a key too, and the component
  schema's `allOf` conditionals (lines 171-229) may need a rule.

Config loader and validator:

- `internal/config/config.go`: a new field on the top-level config struct.
- A new validator in `internal/config/validate*.go` that checks the new
  table against the rest of the config, in the style of
  `internal/config/validate_component.go:53-58`.

Plan, lockfile and drift:

- `internal/plan/plan.go:22-33`: `Step` requires a `Machine`. A
  fleet-scoped step has no machine, so either `Machine` becomes optional
  (and every consumer of `Step` must handle that) or a new `Kind` is added
  (`internal/plan/plan.go:16-20`). Every consumer of `plan.Step` changes.
- `internal/lockfile/lockfile.go:79`: the lockfile path is per machine.
  A fleet-scoped record needs a new file, a new record type, or a reserved
  machine name.
- `internal/status/drift.go:40-46`: a drift finding is `Machine` plus
  `Component`. A fleet-scoped drift finding needs a new kind and a new
  shape, and `DriftSummary` (lines 182-...) has to count it.

CLI:

- ADR-005 (`docs/adr/ADR-005-cli-follows-config-axes.md:13-26`) puts new
  nouns on the list, and line 27 says scoping stays explicit via `--host`
  and `--component`. A fleet-scoped fact needs either a new noun (`tailnet`)
  or a `--fleet` narrowing that the plan does not currently support
  (`internal/plan/plan.go:36-38` has only `Host`).

Surface:

- The web-ui would need a place to show it. The plan's four screens
  (`origin/feat/web-ui:docs/plan/web-ui.md:25-32`) have no fleet-settings
  screen; Home is "what the fleet is, and the one next action" (line 29).

Cost: the largest of the three. It touches the schema, the config loader,
the validator, the plan step type and every consumer of it, the lockfile
format, the drift model and the CLI. It also has to answer ADR-001's
question: is the new concept an axis, or does it live inside one?

What it buys: a place to hang a fact that is about the fleet AND is not
about any component and not a secret. The honest question is whether such a
fact exists. For the tailnet, the candidates are the auth key (already a
fleet secret), the `up_flags` and `serve` settings (already fleet-wide
component config), and the tailnet's ACLs or DNS settings (not modelled at
all today). Only the last group would need candidate (a).

### 5.2 Candidate (b): a new component kind

A component kind such as `fleet` or `tailnet`.

Schema:

- `config/schema/component.schema.json:13-17`: add the value to the `kind`
  enum.
- `config/schema/component.schema.json:171-229`: add an `allOf` conditional
  that requires the fields the new kind needs and forbids the fields it
  must not carry, in the style of the `configure` conditional at lines
  207-218.

Go:

- `internal/config/config.go:33-42`: a new `Kind` constant.
- `internal/plan/plan.go:134-145`: `actionFor` maps a kind to the verb the
  kit uses; a new kind needs a new verb or falls through to `install`.
- `internal/plan/plan.go:231-246`: `componentDetail` describes a component
  per kind.
- `internal/apply/component.go:17`, `59-66`: the apply dispatch is by kind.
- `internal/apply/update.go:169`, `211`; `internal/apply/skip.go:44`;
  `internal/apply/delete.go:261`, `287`: each has a kind branch.
- `internal/config/validate_component.go:66-123`: the per-kind validation
  switch.

Docs:

- `GLOSSARY.md:18` states the kinds: "The kinds are install, agent, sync,
  configure and package."
- `config/config.toml:23-28` lists the five kinds in the same place.

Cost: comparable to (a) in files touched, but it does not fit the model.
ADR-001 (`docs/adr/ADR-001-three-axis-config-model.md:15-16`) defines the
`components/` axis as "what is on the target host". A tailnet is not on a
target host; it is the thing the hosts are on. A `kind` also implies a
place in the machine's component list (`machines.<name>.components`), and
the plan builds one step per machine per component
(`internal/plan/plan.go:51-68`), so a fleet-scoped kind would either be
listed on every machine and produce N duplicate steps, or be listed on none
and never be planned.

### 5.3 Candidate (c): no model change; the surface describes what the components already do

The fleet-scoped facts the tailnet needs are already expressible:

- a shared secret: one fleet `[secrets]` entry plus one `auth.json` value;
- a shared setting: one `[config]` key on a component whose `per_machine`
  list does not name it.

Schema: no change. `config/schema/component.schema.json:140-144` already
leaves `[config]` open, `config/schema/config.schema.json:107-113` already
holds the fleet secret registry, and `config/schema/component.schema.json:26-31`
already encodes the scope rule.

CLI: no change. `stratum config show` already prints the fleet secret
registry with its source and never the value
(`cmd/stratum/main.go:212-219`). `stratum plan`, `stratum apply` and
`stratum status` already cover the rest.

Surface: the web-ui plan already does the work. The gateway form writes
exactly the three things, at the right permissions, and shows the source
rather than the value (section 4 above). What the surface would add for a
tailnet view is a way to say "this value applies to every machine", which
it can read straight from the component's `per_machine` list.

Cost: near zero on the model. The work is in the surface: read
`per_machine`, show which settings are fleet-wide, and group the N
per-machine plan steps and drift findings that one fleet-wide change
produces.

What it does NOT solve, and candidate (c) must say so plainly:

- A fleet-wide change is still N changes in the plan, N lockfile hash
  updates and N drift findings (`internal/plan/plan.go:51-68`,
  `internal/lockfile/lockfile.go:79`, `internal/status/drift.go:40-46`).
  Nothing in the model says "one change to seven machines". The surface can
  group them, but only by comparing the merged configs of different
  machines, which the model does not do.
- `serve` is declared and never consumed (section 3.3). That is a component
  bug, not a model gap.

### 5.4 Verdict

Candidate (c), with one narrow exception.

The model already has a fleet scope, and it is the default: a fact is
fleet-scoped when no machine may override it (`per_machine` is the whole
knob). A fleet-scoped secret already has its home (the `[secrets]`
registry plus `auth.json`) and already has its never-on-a-command-line
contract (`internal/apply/secrets.go:1-6`, the tailscale script's
`--auth-key=file:`). The web-ui plan's write path demonstrates that the
surface can produce and consume a fleet-scoped secret without touching the
schema.

Candidate (a) is worth doing only when a fact appears that is about the
fleet, is not a component setting, and is not a secret. For the tailnet that
would be things like ACLs or shared DNS settings, which stratum does not
model today and which this ticket does not establish a need for.

Candidate (b) fits the model worst. A component kind means "a piece of
software the fleet manages" (`GLOSSARY.md:17-18`) and lives on a machine.
A fleet-scoped resource is neither.

## 6. What is fleet-scoped today, with no new model

1. The secret registry `[secrets.<name>]` in the fleet config
   (`config/schema/config.schema.json:107-113`), whose entries point at
   `auth.json://secrets.<name>`, `env://<VAR>` or `file://<path>`
   (`internal/apply/origin.go:26-56`).
2. The secret VALUES in `auth.json` (`internal/apply/auth.go:21-24`,
   `internal/apply/auth.go:26-36`). One store for the whole fleet; the
   landing site is per machine.
3. Any `[config]` key of a component whose `per_machine` list does not name
   it. For tailscale that is `up_flags` and `serve`
   (`config/components/tailscale/component.toml:29-33`), and for the other
   components: `t3` and `agent-browser` also declare `per_machine = []`
   (`config/components/t3/component.toml:22`,
   `config/components/agent-browser/component.toml:22`).
4. The component's own `config.toml` overlay, which sits between the
   manifest and the machine overrides in the merge
   (`internal/config/componentconfig.go:41-58`). It is one file for the
   whole fleet.
5. `[deploy]`, the fleet-wide create pacing table
   (`config/schema/config.schema.json:67-85`), and `[profiles]` and
   `[stacks]`, which machines inherit
   (`config/schema/config.schema.json:100-106`,
   `config/schema/config.schema.json:114-...`).
6. The origin instances `[origins.<name>]`
   (`config/schema/config.schema.json:86-92`) and the origin credentials in
   `auth.json` under `origins` (`internal/apply/auth.go:23`).

## 7. Not verified / open

- The example fleet has three machines: `dev-box`
  (`config/config.toml:129`), `build-runner` (`config/config.toml:165`) and
  `laptop` (`config/config.toml:209`). Tailscale is on `dev-box`
  (`config/config.toml:133`) and on `build-runner`
  (`config/config.toml:171`), and not on `laptop`
  (`config/config.toml:211`). So in this example N is 2, which is enough for
  a fleet-wide change to show up as two separate plan steps and two separate
  drift findings, but it is small. The "N machines" in the drift discussion
  stays a shape, not a measurement.
- `docs/design/runtime-secrets.md:22-29` proposes a `[secrets_backend]`
  kit-level table in `config.toml`. That document is explicitly "Design
  proposal, not built" (`docs/design/runtime-secrets.md:3`). It is the
  closest existing precedent for candidate (a), and it is not implemented.
- The web-ui plan is a plan on a branch in flight. The behaviour described
  here is what the branch's code does today, not a settled contract.
- I did not run the Go test suite. Every claim here is from reading the
  files cited.
