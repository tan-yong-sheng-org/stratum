# Runtime secrets fetch

Design proposal, not built. Fetch a secret from the control plane at
run time instead of staging it at apply time.

### Goal

Secrets never persist on the VM. Values are fetched at runtime from the
operator's hub, so there is no `machine.env`, no staged copies, and
nothing to tear down.

### Scope

v1 covers `machine.secret_env` (the machine-wide runtime env) only.
Component install-time `secret_bindings` stay staged-and-deleted during
apply: they are transient, operator-initiated, and the laptop (control
plane) already holds the values. Moving install-time fetch to runtime is
a later phase.

### Config shape (kit-level, config.toml)

```toml
[secrets_backend]
type = "local"        # local | hub ; default local = today's machine.env behavior
# hub:
url = "http://<tailscale-host>:3425"   # tailscale-only bind
```

`local` keeps the current behavior (machine.env + receipt + teardown).
`hub` makes apply skip the machine.env landing entirely.

### What apply does under hub

1. Mints or reuses a per-machine token: random, scoped to secret read,
   revocable. Stored on the laptop in auth.json (new `machine_tokens`
   section - it is a secret value, so auth.json is the right home).
2. Pushes the token to `~/.config/stratum/machine-token` (0600) and writes
   `~/.config/stratum/backend.json` (0644, NON-secret): type, url,
   token_file path.
3. `.profile` gets helper lines instead of secret values (see below).
4. The kit receipt records the token file + backend.json so teardown
   removes them. That is the same receipt `applySecretEnv` writes today
   in `internal/apply/landings.go`, and `kitTeardownScript` in the same
   file is what turns the receipt into the teardown script.

### The consumption problem (the real design tension)

The staged `machine.env` landing file exists because agents need env
vars in EVERY shell. (The config field is `machines.<name>.secret_env`; the
`machine.env` file is the landing it produces.) A fetch-on-demand
helper does not give transparent env. Two patterns:

- **Explicit helper** (v1, simple): `.profile` defines
  `stratum-secret NAME` (curl + bearer token, prints the value) and
  `stratum-secrets-load` (fetches all, exports into the current shell).
  Works for agents that call it deliberately; does NOT give `gh`/`git`
  the var transparently.
- **Tmpfs cache + refresh** (parity with machine.env): a refresh writes
  `/run/user/$UID/stratum-env` (tmpfs, RAM-only, mode 600) and `.profile`
  sources it. Values never touch disk; a PROMPT_COMMAND/precmd hook or a
  small timer refreshes every N minutes. Hub-unreachable = stale cache
  within TTL, or fail closed - open question.

Recommendation: build the helper first (it is the same curl call either
way), then the tmpfs cache as the parity layer. Note the existing gap
this inherits: `.profile` only reaches login shells; non-login agent
shells need the same treatment machine.env already relies on.

### Hub service (laptop side)

A tiny `stratum-hub` service: binds the tailscale IP only,
`GET /v1/secrets/<name>` with `Authorization: Bearer <machine-token>`,
reads values from the laptop's auth.json `[secrets]` registry, returns
the raw value. Token-to-machine mapping lives in auth.json; revocation =
delete the token. Alternative: add the endpoint to magpie upstream -
heavier, couples stratum to the magpie release cycle. Recommend
standalone first; magpie can adopt it later.

### Bootstrap / auth options

- **A. Per-machine token on disk (0600)** - simple, revocable, scoped. A
  stolen token reads only what that machine may read. Recommended for v1.
- **B. Tailscale identity (whois)** - no token on disk at all; the hub
  trusts the tailnet node. Phase 2, needs hub-side tailscale integration.
- **C. Fetch via origin exec channel** - no persistent credential, but
  only works when the operator runs stratum; rejected for runtime use.

### Offline behavior

v1 fails closed with no cache (a cache reintroduces persistence). Agents
see missing env and degrade. The tmpfs cache above is the deliberate
exception: RAM-only, TTL-bounded.

### Migration

Kit-level setting; per-machine override later (fleet templating
pattern). local -> hub: next apply removes machine.env via the existing
receipt teardown, writes token + pointer. hub -> local: reverse.

### Code touch points (when built)

- `internal/config`: `SecretsBackend` type, validation, schema.
- `applySecretEnv` (`internal/apply/landings.go`): branch on backend
  (local = today, hub = token + pointer + receipt entries).
- `kitTeardownScript` (`internal/apply/landings.go`): remove
  token/backend.json entries.
- New: hub service, `.profile` helper template, `stratum-hub` auth.json
  section.

---
