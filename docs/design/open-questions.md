# Open design questions

Questions raised while building the kit, recorded rather than answered.
Each says what the gap is, what the kit does now, and what it should do.
Nothing here is a defect unless it is marked **defect**.

## 1. Host capability vs component requirement

Raised in two forms:

- "Some origins have sudo and some hosts may not have sudo for their user.
  Should a component declare `need_sudo` / `support_kvm`?"
- "Is `runtimes/` (bare, podman, docker) another axis? What about kiri?"

These are one question. A component needs something from the host; the
host may or may not have it. v1 has no way to say either half.

### What v1 does now

`runtime` is the only capability-shaped field, and it is overloaded:

| Where | Field | Actually means |
|---|---|---|
| component | `runtime = "podman"` | "I am a container" |
| machine | `runtime = "docker"` | "I have docker" |
| `[kit]` | `default_runtime` | "usually this" |

`effectiveRuntime` resolves component first, then machine, then kit. So a
component's *implementation choice* outranks the host's *actual
capability*:

```toml
# config.toml
[machines.dev-box]
runtime = "docker"        # the host has docker

# components/agent-browser/component.toml
runtime = "podman"        # the component names an engine
```

```
$ stratum plan
  3. component agent-browser  install   runtime podman, version 0.36.0
```

The plan asks for podman on a docker-only host and says nothing about
the mismatch. **This is a defect in v1**, not just a missing feature: the
precedence order is backwards for this field.

**Status (2026-12-08): the silent half is fixed.** `config validate` now
refuses a component that names a container engine the machine does not
have, naming the machine, the component, the required engine and the
declared one, so `plan` and `apply` stop before a step that cannot run:

```
config.toml: machines.dev-box.runtime = "docker" but component "t3" requires "podman"
```

The field is still overloaded: the check compares two values of the same
field, so it can refuse a declared contradiction but cannot infer a
requirement from a component that leaves `runtime` unset. The v2 split
below is still the shape to build when a real component needs the
requirement half.

### What v2 should do

Split the overloaded field into requirement and capability.

```toml
# component: what I need from the host
isolation = "container"          # "container" | "host"

# machine: what the host actually has
container_engine = "podman"      # "podman" | "docker" | absent
```

Then the kit can refuse a plan at validate/plan time instead of printing
a step that cannot run:

```
error: machines.dev-box runs agent-browser, which needs a container,
       but the host has no container_engine
```

`bare` stops being an enum value and becomes the absence of a
requirement, which is what it already means everywhere in the code.

### Why `runtimes/` is not an axis in v2 either

An axis in this kit means: a directory of plugins, each with a manifest
and an adapter script, called through canonical verbs, resolvable by
name. That is warranted when the set is open and third-party.

Container engines are neither:

- The set is small and stable, and podman/docker take the same CLI for
  every verb the kit needs. One engine field covers both.
- **No code executes a runtime today.** `grep -rn "podman run\|docker run"
  internal/ cmd/` returns nothing. `runtime` is a string that gets
  printed. A plugin axis for behaviour that does not exist yet is
  scaffolding for an unknown design.
- kiri and similar are `not now`. When one arrives, it is a third value
  on `container_engine` if it takes a normal CLI, and only becomes
  `runtimes/<name>/` if it needs its own verbs (image build, snapshot,
  VM boot) that the kit has to call differently.

Promotion rule: an axis needs at least two implementations that differ in
*verbs*, not just in binary name.

### The larger capability list

`sudo` and `kvm` belong in the same mechanism, not two mechanisms:

```toml
# component
requires_sudo = false
requires_kvm = false

# machine (or origin, since the origin knows what it provisioned)
sudo = true
kvm = false
```

The origin already declares `capabilities = ["snapshots", "gpu", ...]`
informationally. That list should become the machine-side half of this,
so one place says what a host has and one place says what a component
needs.

Do not build this until a real component needs sudo or kvm. When one
does, the shape above is the shape to build.

---
---

## 3. Fleet templating

**Built (2026-12-09, issue #11).** `[profiles.<name>]` declares
`origin`, `components`, `agents` and `default_agent`; a machine
names one with `profile = "<name>"` and adds
only its own deltas. The profile's lists are added to the machine's
(duplicates dropped); every other field is a default the machine's own
value replaces. Profiles are a plain list, not a hierarchy, and expand
at load time, so a plan, a status report and a validation message show
what the machine resolved to. An unknown profile is a config error that
names its inheritors. See `docs/design/implemented/fleet.md` for the
merge rules and examples.

---
---

## 4. OS-user accounts

The only real unmodelled gap. A machine has one deploy user today, hard
assumed. Multiple users with different component ownership is not
expressible.

Belongs inside `[machines.<name>]`, not a new axis: a user is a property
of a machine, not a plugin.

---
---

## 5. Live-deploy unknowns

Verified-by-reading only, never executed:

- `instabox provider rm` - the verb the baseline's `delete.sh` relies on.
- Magpie's unroute verb (the inverse of `magpie pi <group>`).
- `agent-browser` bare-runtime install (the script fails by design: no
  bare installer defined, container only).

First real deploy should treat these as unproven.

### Live-test pass (first run against the real fleet config)

Run against `~/.config/stratum` with the real `auth.json`:

- `config validate` / `config show` / `plan` all green: 2 origins,
  3 machines, 20 steps.
- `instabox` adapter `list` works (fleet is empty: `[]`). **Defect
  found and fixed:** `exists` returned exit 2 (API failure) for absent
  machines because instabox CLI 0.8.279 reports `"code": "not_found"`
  (underscore) and the adapter only matched `"not found"` / `"404"`.
  After adding `not_found` to the match, `exists` correctly returns 1.
- `ssh` origin to `me@laptop-vm.tailnet` returns exit 2: the name does
  not resolve on the tailnet (no device named `laptop-vm` in
  `tailscale status`). Config or environment issue, not an adapter bug -
  the adapter correctly refuses to call an unreachable host "absent".
- `magpie-sync/install.sh` (later dropped) exercised locally against a
  fake `magpie` binary: the three credentials landed correctly, and a
  missing `secret-access-key` file failed the deploy. This caught a real
  porting bug first: the original had `access_key_id` as plaintext config
  plus `secret_access_key` as a secret; the first port merged them into
  one file.

### instabox adapter rewritten to the REST API (2026-12-02)

The adapter no longer wraps the `instabox` CLI for lifecycle verbs. It
talks to `https://api.instabox.sh/v1` directly (OpenAPI at
`/v1/openapi.json`), so there is no CLI version dependency and no
fragile error-text matching. `ssh-config`, `snapshot`, `secrets` still
wrap the CLI (API shapes not yet mapped). Live-tested end to end:

- `exists` / `list` / `info` / `exec` (with `STRATUM_*` env forwarding)
  / `push` / `pull` all verified against a real sandbox.
- `create` + `delete` verified with a throwaway sandbox (operation
  polling via `GET /v1/operations/<id>` until `succeeded`/`failed`).
- build-runner was deleted and recreated through the cycle; it is back
  (running, guest tys203831, auto-suspend 1800, metadata `stratum=
  build-runner`). No components were installed on it, so nothing lost.

Quirks found (all now handled in `origin.sh`):

1. **Mutations need the machine UUID, not the name.** GET and exec
   accept names; `stop`/`start`/`delete`/`files` return 404 for names.
   The adapter resolves name -> UUID (`machine_id`) before those verbs.
   The first delete "succeeded" because the adapter treated 404 as
   idempotent-absent - the machine was still there. Fixed.
2. **`Idempotency-Key` header required** on create/start/stop (delete
   already had it). Missing -> 400 `bad_request`.
3. **Sandbox sizes are fixed** on this plan: create with
   `vcpus`/`memMiB`/`persistentDiskGiB`/`rootDiskGiB` -> 400
   `spec_not_allowed`. Leave sizes out.
4. **Free plan `autoSuspendAfterSeconds` is fixed at 1800** (or omit);
   300 -> 400. `maxRunMinutes` -> 403 (managed on free plan). The
   adapter passes opts through; the API errors are explicit, which is
   correct for a thin adapter. config.toml sets no spec fields today.
5. **Free plan quota: 1 sandbox per org.** Create with one running ->
   429 `quota_exceeded`. Delete-then-create is the only way to test.
6. Exec timeout: API `timeoutSeconds` max 600; adapter defaults to
   600, override with `STRATUM_ORIGIN_EXEC_TIMEOUT`.

### Axis separation: already independent, one naming trap (2026-12-02)

Asked whether origins/components/clients should be split into fully
independent modules. Checked the actual coupling, not the layout:

- No origin script names a component or client.
- No component script names an origin or client.
- No client script names a component.
- The only cross-links are comments (and one deliberate pairing: the
  `t3` component on the target and the `t3` client on the laptop are
  two halves of one feature - already split into component.toml and
  client.toml, with the kit owning the transport between them).

So the three axes ARE already independent modules: separate
directories, separate schemas, separate manifests, separate name
spaces, no shared state, and the only coupling is through
`config.toml` (a machine lists component and client names) and the
kit's env contract (`STRATUM_COMPONENT_*`, `STRATUM_ORIGIN_*`,
`STRATUM_SECRETS_DIR`). Nothing needs to move.

The one real hazard is NAMING, not structure: the instabox TEMPLATE
`agent-browser` (a sandbox image) and our COMPONENT `agent-browser`
(Chromium automation on the host) are unrelated things with the same
name. `template = "agent-browser"` inside `[machines.*.origin_settings]`
sits one line away from `components = ["agent-browser"]`. Worth a
vocabulary note in the README so a reader does not assume the template
installs the component.

### Origin settings belong to the machine, not the instance (2026-12-02)

Found while recreating build-runner: `template = "agent-browser"` sat
in `[origins.work]` (the ACCOUNT), so every machine created from that
account silently got a full desktop (Chromium, VNC, Xfce). A template
is a property of a ROLE, not of an account that pays for it.

Fix, implemented:

- `[machines.<name>.origin_settings]` - per-machine origin settings,
  reaching the adapter as `STRATUM_ORIGIN_<KEY>`.
- Merge order: `origin.toml [settings]` <- `[origins.<i>]` <-
  `[machines.<m>.origin_settings]`. The machine wins.
- `Origin.OriginSettings()` flattens the named instance fields
  (region/template/team/location) plus `[settings]`; named fields win.
- The instabox adapter's `create` reads `STRATUM_ORIGIN_TEMPLATE` when
  `--template` is not given; empty means the vendor default.
- `plan` shows the merged settings on the origin step, so a template
  that only one machine sets is visible in the plan.
- Validation: `origin_settings` without `origin` is a config error
  (an address-reached machine has no adapter to receive them).

Live result: `create` with `STRATUM_ORIGIN_TEMPLATE=minimal` -> API
400 `template minimal is not on it` - the free plan only allows
agent-browser / android / omarchy / ci. So both machines are
agent-browser today, but now it is a stated per-machine choice instead
of an account-wide accident, and switching to minimal/universal/t3 is
one config line when the plan upgrades.

Naming trap: the instabox TEMPLATE `agent-browser` and our COMPONENT
`agent-browser` are unrelated things that share a name. Do not let a
reader conflate them.

---

## 6. Browser-driven live testing

Question: should a fleet machine be able to run a browser against its own
service, and if the browser is remote, how does it reach that service?

### What the kit does now

`agent-browser` is a component (`kind = "install"`, pinned to 0.36.0) with
`per_machine = []` and an empty `[config]`. `dev-box` carries it beside
`t3`, so the browser and the dev server sit on the same host and reach
each other over `localhost`. Nothing is published.

The pinned build's upstream README for 0.36.0 (read 2026-12-28, not
executed) documents five cloud browser providers - browserbase,
browserless, browseruse, kernel, agentcore - selected with
`-p <provider>` / `AGENT_BROWSER_PROVIDER`, and a remote browser over CDP
with `--cdp`; it documents no `AGENT_BROWSER_CDP` env var. `agent-browser
mcp` starts an MCP server over stdio, so as a subprocess of its client it
would inherit the machine environment. On that interface, a provider and
its key are a `[machines.<name>.env]` entry for the provider name plus a
`secret_env` and `[secrets]` entry for the key - a config change, not a
code change.

### The gap: `url` is an origin verb, and only `instabox` has one

`config/schema/origin.schema.json` lists `url` among the canonical verbs,
and the client-link contract resolves a public URL through it: the client
`public_url` override wins, else a `port` override asks the origin's
`url` verb, else the remote half discovers one on the tailnet.
`instabox` implements it (`verb_url` in
`config/origins/instabox/verbs/remote.sh`). `ssh` and `local` do not -
neither lists `url` in its `verbs` - so a client link to a machine on
those origins cannot resolve a published URL.

That gap is real and it has nothing to do with browsers. Fix, when wanted:
mirror `verb_url` in the `ssh` and `local` adapters.

### Not a new axis

"Local to public URL" is not a fourth axis. The origin is what knows how
to publish a port, so the granularity is per-origin, not per-machine, and
the concept already has a home: the `url` verb. ADR-001 (three axes) and
the `runtimes/` precedent in section 1 both say a new concern folds into
an existing axis rather than becoming one.

### Ruled out, and why (2026-12-28)

Researched on 2026-12-28: remote browser services with free monthly
credits, code sandboxes that publish a service over a public URL, and
tunnels (Cloudflare Tunnel, Tailscale Funnel, ngrok).

Ruled out as a work item: a browser reaching the fleet through a public
tunnel. `dev-box` already runs the browser beside the dev server, so a
tunnel would add a public exposure surface, an auth proxy in front of
it, and a second transport to debug, to solve a problem the fleet does
not have. ngrok Free is not a pick either: it puts an interstitial
warning page in front of HTML traffic, so a headless browser sees the
warning instead of the app.

Kept as options, not commitments:

- A cloud browser provider for the pinned `agent-browser` - config only,
  as above.
- A code sandbox that runs the service and the browser in one place.
  Upstash Box ships a shell, git, a preview URL and a Chromium in the
  same box, with a free tier.

### Open

- Should an origin publish a port at all, beyond `instabox`?
- If a remote browser is wanted: which provider, and who holds the key?
- If the browser stays local on the host, is anything missing today?
