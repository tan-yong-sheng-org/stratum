# Headless pairing: t3code and herdr

Research, verified against the installed binaries and upstream source on
2026-12-03, and re-checked against the shipped kit on 2026-12-21. The
question: can a remote VM be paired into an operator-side app with no
human clicking an approval button?

## Verdict

**t3code's `t3 environment link` is the headless path. t3code's SSH
environment path is not CLI-driveable and is not an option for stratum.
herdr's `machine add` is headless-capable but is a different product axis
from t3code, not an alternative to it.**

Status: verified end to end. The t3code path was driven to completion
against a live Instabox sandbox - mint, link, live `reachable` status and
unlink - with no Tailscale and no human approval.

## t3code

### What pairing actually is

An **Environment** is a running T3 Code server, the thing you connect to.
A **Linked Environment** is a peer relationship between two environments:
this environment signed in to the peer's `/mcp` with a pairing code, so its
agents can work there. Neither carries a human click. The click people
mean lives in T3 Connect device approval, which is off by default, and
even when on it approves headlessly.

### The headless pairing flow

Target side, on the remote host:

```
t3 auth pairing create --ttl 15m --label <name> --json
```

`t3 pair` is the human-facing wrapper: it renders a QR code and has no
`--json` flag. `t3 auth pairing create` takes `--ttl`, `--label`,
`--base-url` and `--json`, and is the same command t3code's own SSH
tunnel runs. Its JSON carries `credential` (the pairing code the control
plane needs) and, with `--base-url`, a ready `pairUrl`.

The default scope set is broad (16 scopes, including `filesystem:write`,
`terminal:operate` and `settings:write`). `--scope` replaces the default
set rather than adding to it, so a caller that passes `--scope` must pass
the full list it wants. The kit's own mint
(`config/clients/t3/remote-link.sh`) passes no `--scope`, so a paired
client carries that broad default set.

Operator side, on the control plane:

```
t3 environment link <url> --pairing-code <token> --access full-access
```

Flags: `--url` (repeatable), `--pairing-code`, `--from` (a file of
`<url> <pairing-code>` lines, or `-` for stdin), `--access` (`read-only`,
`approval-required`, `auto-accept-edits`, `auto`, `full-access`).

Two vendor constraints drive the kit's shape:

- `--access` **defaults to `approval-required`**, which would leave the
  linked client needing per-action approval on the peer side. The client
  sets `full-access`.
- The peer's "Linked environments" Labs gate must be on or the peer's
  `/mcp` refuses. It is a settings-file flag, not a human approval:
  `{"linkedEnvironmentsEnabled": true}` in
  `<T3 home>/userdata/settings.json`.

### The SSH path is desktop-app-only

t3code supports SSH as a connection method and it is first class in the
source, but the remote side needs the desktop app to approve the
connection. **stratum cannot drive t3code's SSH environment path from a
script.** The headless route is the pairing route above.

### Unpairing

`t3 environment unlink <environment-id>`, with the id from `t3
environment list`. It forgets the link and ends the session on the peer.
`t3 auth pairing revoke` revokes one-time client pairing tokens.

## herdr

herdr is a terminal workspace manager for AI coding agents. Two repos
that are not interchangeable: `herdrdev/herdr` is the runtime and CLI
source, `herdrdev/herdr-app` the separate desktop app whose CLI is `hc`.

What matters for stratum is that **herdr does have a remote-machine
concept**, and that `herdr machine add <SSH_TARGET>` is scriptable.
`--remote-session` avoids the interactive session-discovery prompt, and
the remote needs herdr installed - `machine add` offers to install it
"with approval only when needed". Two limits are worth keeping:
`herdr machine reconnect` needs the user to complete SSH authentication
in their terminal, and removing a profile disconnects the client without
stopping remote sessions, so unpairing is local-only by default.

## The three blockers, and the fix

The link was attempted end to end against a live sandbox and failed twice
for reasons that were neither network nor credentials. The third blocker
is a deployment gap, not a failure of the flow.

### 1. "Linked environments" is off by default

The peer's `/mcp` refuses to register the environment until the peer's
Labs flag is on.

### 2. The server advertises its own loopback URL in OAuth metadata

The control plane follows `resource` and `authorization_servers` from the
peer's OAuth metadata to the server's advertised origin. Behind a proxy
that advertised `http://127.0.0.1:3773` - the operator's own loopback,
with nothing listening on it - and the peer answered "in a shape this
version does not understand".

**The issuer is derived from the incoming request's Host header**, with
the scheme taken from `x-forwarded-proto`. So the advertised origin is a
property of the request path, not of the server's configuration. Nothing
in `settings.json` changes it: `baseUrl`, `serverUrl`, `publicUrl` and
`origin` are all ignored, and `state.devUrl` only affects the pairing URL
the mint suggests.

### 3. Tailscale on the sandbox is not logged in

`t3 pair --tailscale` fails at the Serve step on a sandbox whose
Tailscale has a node key but has never authenticated against the tailnet.
Authenticating the target is an origin-plugin responsibility, not a
client step.

### The fix: a Host-preserving reverse proxy

Since the issuer is the request's Host header, whatever terminates the
connection must send the Host the control plane will use. Tailscale
Serve does that natively. A generic HTTPS reverse proxy does not - it
rewrites Host to the loopback address it dials, which is exactly why a
published port still advertised `https://127.0.0.1:3773`.

So the fix is a small reverse proxy on the target, between the origin's
publisher and the T3 server, that **restores the original Host** from
`X-Forwarded-Host`. The publisher already sends `X-Forwarded-Host` and
`X-Forwarded-Proto`, so the component needs no hostname configured. It
ships as `config/components/t3-transport`.

Verified live against a published port: the peer advertised the published
URL, and mint, link, live `reachable` status and unlink all succeeded
over a public HTTPS URL with no Tailscale and no human approval.

Tailscale is the better default where it is available: no extra process,
no extra port, and the tailnet hostname survives the hop natively. It
needs the target authenticated into the tailnet, which on an ephemeral
sandbox means a login key and a `tailscale up` step. The proxy removes
that dependency, at the cost of one extra published port and one extra
process on the target.

The honest framing: this is **stratum supplying the transport** that the
client axis assumes exists. The t3 client plugin should not know whether
the base URL arrives over a tailnet, a published port or a private link -
it should just be handed a reachable origin and a pairing code.

### The credential caveat

Instabox SSH certificates live about an hour. The SSH key is long-lived;
the certificate is not. `instabox ssh-config <name> --json` re-mints it
and returns `certificateExpiresAt`, and the cert file is named after the
**machine id**, not the sandbox name. A long-running stratum operation
must refresh the cert before it expires, because the failure mode is an
auth error that looks like a network failure.

## What the kit now does

The research turned into code, so the caveats it raised are handled where
the behaviour lives: `config/clients/t3/remote-link.sh` mints with
`t3 auth pairing create --json` and takes an optional `public_url`;
`config/clients/t3/link.sh` and `config/components/t3/install.sh` write
the linked-environments flag, and `link.sh` records the linked
environment id so `stratum delete --host` can unlink without re-deriving
it.

One trap is worth keeping: the liveness check uses `t3 service status`,
not `t3 serve status`. The latter exits 78 on a healthy running server,
because the status command tries to take the server-ownership lock and
fails with `ServerAlreadyRunningError`, so a naive non-zero check reports
`INACTIVE` on a working host.

## Still open

- **Batch linking.** `t3 environment link --from -` takes
  `<url> <pairing-code>` lines, which would link a fleet in one call.
  The kit still links one machine at a time.
- **Herdr is out of scope.** `herdr` and `herdr-app` are different
  products from the same developer, and `hc machine add --install` has
  herdr's own pairing model, not the T3 one.
