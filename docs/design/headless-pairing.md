# Headless pairing: t3code and herdr

Research, verified against the installed binaries and upstream source on
2026-12-03. This document replaces the assumption that t3code's SSH path is
CLI-driveable and that herdr has no remote concept. Both were wrong.

## The question

Pair a remote VM into an operator-side app with no human clicking an
approval button. Two candidates: t3code (already half-integrated as
`clients/t3/`) and herdr (the terminal workspace manager, `herdr` CLI).

## Verdict

**t3code's `t3 environment link` is the headless path. t3code's SSH
environment path is not CLI-driveable and is not an option for stratum.
herdr's `machine add` is headless-capable but is a different product axis
from t3code, not an alternative to it.**

Both can be done. They are not the same thing, and stratum should treat them
as two independent client plugins if both are wanted.

**Status: verified end to end.** The t3code path has been driven to
completion against a live Instabox sandbox - mint, link, live
`reachable` status, and unlink - with no Tailscale and no human
approval. See "The fix: a Host-preserving reverse proxy" below for the one
mechanism that made it work.

## t3code

### Environment vs Linked Environment

These are not two flavours of one thing:

- **Environment** = a running T3 Code server. The thing you connect to.
- **Linked Environment** = a peer relationship between two environments
  (`packages/contracts/src/peerLink.ts`). This environment signed in to the
  peer's `/mcp` with a pairing code, so its agents can work there.

Neither carries the human click. The click people mean lives in **T3 Connect
device approval** (`docs/user/remote-access.md`): with "Require approval for
new devices" on, a new device presents a 10-minute code that you approve from
an existing device or via `t3 auth connect-device approve <code>`. That
setting is **off by default**, and even when on, `t3 auth connect-device
approve` approves it headlessly. So no path needs a human.

### The headless pairing flow (verified)

Target side, on the remote host:

```
t3 pair --ttl 15m --label <name>
```

prints a Pairing URL, a Token and an expiry. Verified flags: `--scope`
(repeatable), `--ttl` (default 5m), `--label`, `--tailscale`,
`--tailscale-serve-port`.

**There is a machine-readable form.** `t3 auth pairing create` takes
`--ttl`, `--label`, `--base-url` and `--json` ("Emit JSON instead of
human-readable output"). This is the same command the SSH tunnel script
runs (`packages/ssh/src/tunnel.ts`, `REMOTE_PAIRING_SCRIPT`):

```sh
"$RUNNER_FILE" auth pairing create --base-dir "$PAIRING_BASE_DIR" --json
```

So the robust headless flow is `t3 auth pairing create --json` on the
target, not `t3 pair` (which renders a QR code and has **no** `--json`
flag - verified). `t3 pair` is the human-facing wrapper.

Operator side, on the control plane:

```
t3 environment link <url> --pairing-code <token> --access full-access
```

Verified flags: `--url` (repeatable), `--pairing-code`, `--from` (a file of
`<url> <pairing-code>` lines, or `-` for stdin - useful for a fleet),
`--access` (choices: `read-only`, `approval-required`, `auto-accept-edits`,
`auto`, `full-access`).

Two things worth knowing:

- `--access` **defaults to `approval-required`**, which means the linked
  client needs per-action approval on the peer side. `clients/t3/client.toml`
  already sets `access = "full-access"`, which is correct for headless.
- The peer's "Linked environments" Labs gate must be on, or the peer's `/mcp`
  refuses (`apps/server/src/mcp/McpHttpServer.ts`). It is a local
  settings-file flag, not a human approval, and `clients/t3/link.sh`
  already writes `~/.t3/userdata/settings.json`.

### The SSH path is desktop-app-only

t3code does support SSH as a connection method, and it is first class in the
source: `packages/ssh/`, `DesktopSshEnvironmentTarget`
(`packages/contracts/src/ipc.ts:405`), and `packages/ssh/src/tunnel.ts`,
which contains `REMOTE_PAIRING_SCRIPT` - t3code SSHes into the remote box,
runs `t3 auth pairing create` there over the wire, and gets a credential
back. That primitive is exactly what a headless kit wants.

**But it is only reachable through the desktop app's IPC bridge**
(`resolveSshHost`, `connectSshEnvironment` in `packages/contracts/src/ipc.ts`).
There is no `t3` CLI verb for it. Verified against the installed binary:
`t3 environment --help` lists exactly three subcommands - `link`, `list`,
`unlink` - and `t3 --help` has no SSH-environment verb. The `sshHelper.ts`
in the server CLI is `t3 __ssh-helper`, an internal command, not a user
verb.

**Conclusion: stratum cannot drive t3code's SSH environment path from a
script.** The headless route is `t3 pair` + `t3 environment link`.

### A correction to the existing stratum implementation

`clients/t3/remote-link.sh` runs `t3 pair --tailscale` and hard-requires a
healthy Tailscale. The `--tailscale` flag only chooses the pairing URL's
topology (tailnet HTTPS instead of LAN/loopback). The Tailscale dependency
is stratum's own added constraint, not t3code's requirement. Without it,
`t3 pair` prints a LAN or loopback URL, which is enough for a control plane
on the same network and removes the tailscale component from the pairing
dependency chain. Worth revisiting, but not required for headless to work.

### Unpairing

`t3 environment unlink <environment-id>`, with the id from
`t3 environment list`. Verified: "Forget a linked environment here, and end
its session there when that environment answers." The peer can also revoke
it under Settings -> Sharing & access, and `t3 auth pairing revoke` revokes
one-time client pairing tokens.

## herdr

### What it actually is

herdr is a terminal workspace manager for AI coding agents - a
mouse-first, agent-aware multiplexer. There are two distinct repos, and
they are not interchangeable:

- `herdrdev/herdr` (formerly `ogulcancelik/herdr`, which redirects) is the
  runtime / CLI source - "the runtime your coding agents live on".
- `herdrdev/herdr-app` is a separate repo, "herdr desktop app".

The product surface a kit would drive is the `herdr` CLI (0.9.5
installed) plus `herdr-core`. An earlier draft of this doc called
`herdr-app` "a Figma design file, not source"; that was wrong - it is a
real repository for the desktop app.

### herdr DOES have a remote-machine concept

This is the finding that matters. The CLI has:

```
herdr machine add <SSH_TARGET> [--label <LABEL>] [--remote-session <NAME>]
herdr machine list [--json]
herdr machine status [<LABEL_OR_ID>] [--json]
herdr machine rename <profile-id> --label <NAME>
herdr machine enable|disable <profile-id>
herdr machine remove <profile-id>
herdr machine reconnect <LABEL_OR_ID>
herdr --remote <ssh-target> [--session <name>]
```

`machine add` "prepares the remote Herdr server and saves an SSH machine":
it checks the remote installation's capabilities, installs or updates with
approval only when needed, starts the requested session's background server,
then saves the profile.

### Headless conditions

From the herdr skill file (`skills/herdr/SKILL.md`) and the docs:

- "non-interactive setup uses the remote default session unless
  `--remote-session` is explicitly supplied" - so `machine add` is
  non-interactive when the remote already has a compatible herdr, and
  `--remote-session` avoids the interactive session-discovery prompt.
- "Setup asks before stopping an incompatible server and defaults [to
  No]" - a running but incompatible remote server is the one case that
  needs a human.
- "**`herdr machine reconnect` needs the user to complete SSH
  authentication in their terminal; do not run it for them.**" - this is an
  explicit instruction in the skill file. `reconnect` is for a *human* to
  complete auth, so it is not part of an automated flow.
- "Removing a profile disconnects the client but does not stop remote
  sessions." Unpairing is therefore local-only by default; stopping the
  remote herdr server is a separate step.
- `machine add` never enables experimental handoff implicitly.

Verified state: `herdr machine list --json` -> `[]`, `herdr machine status
--json` -> `[]`. No saved machines yet.

### The remote needs herdr installed

Probed the live Instabox sandbox: `command -v herdr` -> not found;
`command -v t3` -> not found (though `~/.local/bin` does contain `t3` - the
PATH in a non-login SSH exec is minimal). So a herdr client needs a herdr
install on the remote, which `machine add` will offer to install "with
approval only when needed".

## A bug this research found in the existing client

`clients/t3/remote-link.sh` checks the remote with:

```bash
SERVE_OUT="$(t3 serve status 2>&1)"
SERVE_RC=$?
if [ "$SERVE_RC" -ne 0 ]; then
  echo "SERVE_STATE: INACTIVE"
  ...
  exit 3
fi
```

**On the live sandbox, `t3 serve status` exits 78 while the server is
running.** Verified:

```
serve status rc=78
t3 status rc=0
t3 service status rc=0
```

The 78 comes from the server-ownership lock: a T3 Code server already owns
`~/.t3/userdata`, and the status command tries to take that ownership and
fails with `ServerAlreadyRunningError` ("A T3 Code server already owns
.../userdata. Stop that server, or use a separate T3 home and pair with it,
then retry. No server was stopped."). So the exact case the check exists to
detect - a running server - is the case it misreports as down. stratum
would report `SERVE_STATE: INACTIVE` and refuse to pair a perfectly healthy
host.

The working checks on the same host:

- `t3 status` -> rc 0, prints `Service  installed - t3@0.1.13`
- `t3 service status` -> rc 0, prints the unit path
  (`~/.config/systemd/user/t3code.service`)

Neither is `serve status`. The fix is to use `t3 service status` (or
`t3 status`) for the liveness check.

Note `t3 service status` also reported `Status: needs an update or repair`
on this host, because the installed service unit predates the current
runtime version. That is a separate condition from "not running", and the
check should not conflate the two.

## The JSON shape of a minted token

Verified on the live sandbox:

```
$ t3 auth pairing create --json
{
  "id": "3e7abad5-d4bc-4fed-b797-b5d9ca4247fa",
  "credential": "UB2ETLV45MXU",
  "scopes": [
    "orchestration:read",
    ...
    "relay:write"
  ],
  "expiresAt": "2026-12-03T20:50:09.970Z"
}
```

So the machine-readable mint gives `id`, `credential`, `scopes` and
`expiresAt`. The pairing code the control plane needs is `credential`. The
`--base-url` flag adds a ready `/pair#token=...` link to the output.

The default scope set is broad (16 scopes, including `filesystem:write`,
`terminal:operate` and `settings:write`). `--scope` replaces the default
set rather than adding to it, so a caller that passes `--scope` must pass
the full list it wants.

### The JSON has no URL, but the human form does

`t3 pair` prints a pairing URL, an app link, a token and an expiry, and
nothing else in machine form:

```
Pairing with instabox-build-runner (http://127.0.0.1:3773).
<QR code>
Pairing URL: http://127.0.0.1:3773/pair#token=38KRYFZTW6D5
App link: t3code://pair?pairingUrl=http%3A%2F%2F127.0.0.1%3A3773%2Fpair%23token%3D38KRYFZTW6D5
Token: 38KRYFZTW6D5
Expires: 2026-12-03T20:53:26.555Z

Note: This URL is only reachable from this machine. To reach it from your
other devices, run `t3 up`, or re-run with --tailscale.
```

Two traps in that output:

- The QR block is a large block of half-block characters. Any parser must
  anchor on `Pairing URL:` / `Token:` / `Expires:`, never on line
  positions.
- **`App link:` carries a DIFFERENT token than `Token:`.** In the run
  above, `Token:` and the URL fragment agreed, but the `App link:` held a
  second token - visible in the link as the percent-encoded
  `%3D38KRYFZTW6D5`, not the `38KRYFZTW6D5` that `Token:` printed. They
  are not interchangeable: `Token:` is the pairing code for
  `t3 environment link --pairing-code`, and the app link's token is not.

The control plane needs a URL, and the JSON does not carry one - it must
come from the peer's reachable address (LAN, tailnet, or T3 Connect). On
the sandbox the URL was `http://127.0.0.1:3773`, loopback, which is
unreachable from the operator's machine - hence the note and hence
`--tailscale`. **The URL is a deployment concern, not a pairing-token
concern**, and stratum must supply it.

## The control plane side

Verified shapes:

```
$ t3 environment list --json
[{"environmentId":"41821516-8365-4569-8092-b697a2a28f59",
  "label":"huaweilaptop-BOHK-WAX9X",
  "urls":["https://huaweilaptop-bohk-wax9x.tail3260f2.ts.net"],
  "access":"approval-required",
  "linkedAt":"2026-12-02T12:35:26.079Z",
  "expiresAt":"2027-01-01T12:35:26.079Z",
  "lastReachedAt":"2026-12-02T12:35:26.079Z",
  "lastError":null,
  "status":"reachable"}]
```

So the linked-environment record carries `environmentId`, `label`, `urls`,
`access`, `linkedAt`, `expiresAt`, `lastReachedAt`, `lastError` and
`status`. `environmentId` is what `t3 environment unlink` takes, and
`status` is what makes `status --live` meaningful for t3 links (a link
that exists but is unreachable is a different problem from no link).

## The URL problem, solved by `--base-url`

The open question at the end of this doc has been answered. `t3 auth
pairing create` takes a `--base-url` flag, and when it is given, the JSON
carries a ready link:

```
$ t3 auth pairing create --json --base-url "https://3773-....instabox.tech" --ttl 10m --label stratum
{
  "id": "094f2eb5-ce78-46de-a3f5-cd9a2a593463",
  "credential": "S3V4RULCG98K",
  "label": "stratum",
  "scopes": [ ... 16 scopes ... ],
  "expiresAt": "2026-12-03T21:49:38.599Z",
  "pairUrl": "https://3773-....instabox.tech/pair#token=S3V4RULCG98K"
}
```

`pairUrl` is the field to read. The pairing code the control plane needs
is `credential`. So the mint is fully machine-readable once the kit knows
the peer's reachable base URL.

The remaining question was always: **where does that base URL come from?**
For an Instabox host it comes from publishing the port:

```
$ instabox port publish build-runner 3773 --json
{
  "id": "pv-rpv3rfjmlzcinzjq7wj2ziql2u",
  "machineId": "m_agrdpsbmdeu372podam3m6naty",
  "port": 3773,
  "protocol": "http",
  "url": "https://3773-agrdpsbmdeu372podam3m6naty.instabox.tech",
  "access": "public",
  "expiresAt": null
}
```

The URL is stable ("publishing it again keeps its URL") and public by
default, or private with `--private` for a token-gated link. The
Instabox proxy reaches a server bound to loopback - verified: publishing
port 3773 returned `HTTP=200` and the app's HTML, while the neighbouring
port 3774 (nothing listening) returned `HTTP=502`. So T3's loopback bind
is not a problem when the proxy is in front of it.

**This is Instabox's own documented T3 flow.** From the Instabox docs
(use-cases/ade/t3-code):

```bash
code=$(instabox exec t3-dev -- sh -c 't3 pair --base-dir ... --label "Instabox client"' | sed -n 's/^Token: //p')
url=$(instabox port publish t3-dev 3774 --json | jq -r .url)
open "t3code://pair?$(jq -rn --arg u "$url/pair#token=$code" '"pairingUrl=" + ($u|@uri)')"
```

Stratum's version differs in one way: it uses `t3 auth pairing create
--json` instead of scraping `Token:` out of the human output, and it links
through the CLI (`t3 environment link`) instead of opening a desktop deep
link.

## Two things block the link, and both are fixable in the kit

The link was attempted end to end against the live sandbox and failed twice
for reasons that were neither network nor credentials. Both are now
identified.

### 1. "Linked environments" is off by default (a settings flag)

The first failure was explicit:

```
ERROR
  The peer refused to register this environment: Linked environments is off on
  that machine. Turn it on in its Settings -> Labs, or without a desktop, set
  "linkedEnvironmentsEnabled": true in userdata/settings.json in its T3 home
  (~/.t3 by default).
```

So this is a **settings-file flag, not a human approval** - the same
conclusion the earlier research reached, now confirmed against the running
binary. The kit writes the flag:

```sh
printf '%s' '{"linkedEnvironmentsEnabled": true}' > "$HOME/.t3/userdata/settings.json"
```

After that, the error changed - which is how the second blocker was found.

### 2. The server advertises its own loopback URL in OAuth metadata

The second failure was:

```
ERROR
  This server only issues tokens for https://127.0.0.1:3773/mcp.
```

The peer is reached over the published URL, but it advertises a different
one. The OAuth metadata it serves is the giveaway:

```
$ curl https://3773-....instabox.tech/.well-known/oauth-protected-resource/mcp
{"resource":"https://127.0.0.1:3773/mcp",
 "authorization_servers":["https://127.0.0.1:3773"],
 "scopes_supported":["orchestration:read","orchestration:operate"],
 "bearer_methods_supported":["header"],
 "resource_name":"T3 Code"}
```

The control plane follows `resource` / `authorization_servers` to
`https://127.0.0.1:3773`, which on the *operator's* machine is the
operator's own loopback - nothing is listening there. Hence "answered in a
shape this version does not understand".

This is not a proxy artefact: the same loopback metadata is served
directly from the target (`http://127.0.0.1:3773/...`).

**Correction (2026-12-03, verified from the shipped bundle).** The earlier
reading of this section - that the server derives its advertised origin
from its bind configuration and that nothing can change it - was wrong.
The OAuth issuer is derived from the **incoming request's Host header**.
From the bundled server source:

```js
requestUrls$1 = (request) => {
  const origin = match$9(requestUrl(request), {
    onNone: () => "http://localhost",
    onSome: (url) => url.origin
  });
  return { issuer: origin, resource: `${origin}/mcp` };
};
```

and `requestUrl` is:

```js
requestUrl = (request) => toURL(
  request.headers["x-forwarded-proto"] === "https" && request.protocol !== "https"
    ? request.modify({ protocol: "https" })
    : request
);
```

So the scheme comes from `x-forwarded-proto` and the host from the Host
header. That makes the advertised origin a property of the **request
path**, not of the server's configuration. Verified directly:

```
$ curl -s http://127.0.0.1:3773/.well-known/oauth-protected-resource/mcp
{"resource":"http://127.0.0.1:3773/mcp", ...}

$ curl -s -H "Host: peer.example.com" \
    http://127.0.0.1:3773/.well-known/oauth-protected-resource/mcp
{"resource":"http://peer.example.com/mcp", ...}
```

What was tried and did **not** change the advertised origin:

| Attempt | Result |
|---|---|
| `settings.json` `"baseUrl"` | ignored |
| `settings.json` `"serverUrl"` / `"publicUrl"` / `"origin"` | ignored |
| `t3 serve --mode web` | ignored |
| `T3CODE_MODE=web` + `T3CODE_HOST=<url>` in the unit | ignored |
| `t3 up --lan --yes` | server binds `0.0.0.0` but still advertises `http://127.0.0.1:3773` |
| `t3 serve --dev-url <url>` | a *dev proxy* mode, not a public-origin override |

`--dev-url` and `state.devUrl` are not the lever here. `devUrl` only
changes the **pairing URL** the mint suggests (and switches the state
directory to `dev/`); it does not change the OAuth issuer. The issuer is
the request's Host header, full stop.

The consequence is the fix: **whatever terminates the connection must
send the Host the control plane will use.** Tailscale Serve does that
natively (the tailnet hostname reaches the backend intact). A generic
HTTPS reverse proxy does not - it rewrites Host to the loopback address it
dials. That is exactly what Instabox's port publisher does, which is why
the published URL still advertised `https://127.0.0.1:3773`.

### 3. Tailscale on the sandbox is not logged in

```
$ tailscale status --json | jq .BackendState
"NeedsLogin"
```

The operator's tailnet is fine (`BackendState= Running`, and the peer list
includes other machines). The Instabox sandbox's Tailscale has a node key
but has never authenticated against the tailnet, so `t3 pair --tailscale`
fails at the Serve step:

```
ERROR (#2): TailscaleServeFailedError: tailscale serve failed for HTTPS port 443.
```

and the target's tailnet IP is unreachable from the operator
(`100.76.183.79:3773` -> timeout).

So Tailscale-only pairing works in principle but needs the target's
Tailscale authenticated into the tailnet first - `tailscale up` with a
login key, which is an origin-plugin responsibility (a component step,
not a client step).

## The fix: a Host-preserving reverse proxy

Since the issuer is the request's Host header, the fix is a small
reverse proxy on the target that sits between Instabox's publisher and
the T3 server, and **restores the original Host** from
`X-Forwarded-Host`.

```
control plane --HTTPS--> instabox publisher --HTTPS--> :3774  [proxy] --HTTP--> :3773  [t3]
                          (rewrites Host to             (restores Host from
                           127.0.0.1:3774,               X-Forwarded-Host,
                           forwards X-Forwarded-Host)    which the publisher
                                                        already sends)
```

Two properties of the Instabox publisher were verified live (2026-12-03)
and they simplify the design:

1. **It rewrites Host to `127.0.0.1:<port>`** but **forwards the
   original hostname in `X-Forwarded-Host`** and the scheme in
   `X-Forwarded-Proto: https`. The backend advertises loopback because
   it reads Host, not because the information is lost. A proxy that
   restores Host from X-Forwarded-Host is enough - it does not need the
   public hostname configured.
2. **It does not forward `Content-Encoding`.** The backend gzips some
   responses; dropping the header hands the client gzip bytes it tries
   to parse as text. The proxy requests plain bytes
   (`Accept-Encoding: identity`), which is simpler and was what worked.

The proxy is ~100 lines of stdlib Python (`http.server` +
`http.client`), which matters because the Instabox sandbox has `python3`
but no nginx, caddy or socat. It is now a real stratum component,
`components/t3-transport` (`kind = "install"`), installed alongside
the t3 component on machines that need the published-port fallback.

### Verified end to end

With the proxy running on the target and port 3774 published:

```
$ curl -s https://3774-<machine>.instabox.tech/.well-known/oauth-protected-resource/mcp
{"resource":"https://3774-<machine>.instabox.tech/mcp",
 "authorization_servers":["https://3774-<machine>.instabox.tech"], ...}

$ curl -s https://3774-<machine>.instabox.tech/.well-known/t3/environment
{"environmentId":"5ce7f625-c551-43f9-b456-857af9f7d6fb",
 "label":"instabox-build-runner","serverVersion":"0.1.14-nightly.20261203.5677", ...}
```

Mint, link, and unlink all succeed:

```
$ t3 auth pairing create --json --base-url https://3774-<machine>.instabox.tech \
    --ttl 30m --label stratum-test
{ "credential": "S6XFZHFA2VMR", ..., "pairUrl": "https://3774-<machine>.instabox.tech/pair#token=..." }

$ t3 environment link https://3774-<machine>.instabox.tech --pairing-code <cred> \
    --access approval-required
Linked instabox-build-runner (5ce7f625-c551-43f9-b456-857af9f7d6fb) with approval-required access, until 2027-01-02T22:15:54.770Z.

$ t3 environment list
instabox-build-runner (5ce7f625-c551-43f9-b456-857af9f7d6fb)
  reachable, access approval-required, expires 2027-01-02T22:15:54.770Z
  https://3774-<machine>.instabox.tech

$ t3 environment unlink 5ce7f625-c551-43f9-b456-857af9f7d6fb
Forgot 5ce7f625-c551-43f9-b456-857af9f7d6fb and ended its session there.
```

**This is a complete, headless link/unlink round trip over a public
HTTPS URL with no Tailscale and no human approval.** The `reachable`
status comes from the control plane's own live probe of the peer.

### The other probe endpoint

The control plane decides "is this a T3 environment" by fetching
`/.well-known/t3/environment`:

```js
EnvironmentMetadataHttpApi = class extends make$2("metadata").add(
  get("descriptor", "/.well-known/t3/environment", { success: ExecutionEnvironmentDescriptor })
) {};
```

and the descriptor carries `environmentId`, `serverVersion`,
`orchestrationProtocolVersion` and a `capabilities` map. The probe is
tolerant of extra fields but not of a missing descriptor, which is why
the SPA HTML served for unknown paths produced:

```
ERROR
  https://3774-<machine>.instabox.tech answered, but not as a T3 Code
  environment this version understands.
```

The `capabilities` map also gates linking: `linkLimitsHold` requires
`mcpModeLimitHeader` and `linkFence` to both be true.

### Two corrections to this doc's earlier claims

- **"The peer's advertised origin cannot be changed without
  Tailscale."** False. It is the request's Host header, so a proxy that
  sets it works, and that is what the Instabox path needs.
- **`state.devUrl` is the supported way to set the public origin.** Also
  false, for the issuer. `devUrl` only affects the pairing URL the mint
  suggests and switches the state directory to `dev/`.

### What this changes for the kit

The Tailscale route is still the better default where it is available -
it needs no extra process and no extra port, and the tailnet hostname
survives the hop natively. But it requires the target's Tailscale to be
authenticated into the tailnet, which on an ephemeral Instabox sandbox
means a login key and a `tailscale up` step.

The Host-preserving proxy removes that dependency, at the cost of:

- one extra published port and one extra process on the target;
- the proxy being a stratum-owned component, not a t3code feature.

The proxy does not need the public hostname configured: the Instabox
edge proxy forwards it in `X-Forwarded-Host`, which the component reads
to restore the Host header. This was verified live on 2026-12-03.

The honest framing: this is **stratum supplying the transport** that
the client axis assumes exists. The t3 client plugin should not know
whether the base URL arrives over a tailnet, a published port, or a
private link - it should just be handed a reachable origin and a pairing
code.

### The credential caveat, restated with evidence

The SSH certificate really is short-lived. During this session an SSH
connection to the sandbox died mid-run with:

```
Connection closed by 32.186.94.41 port 2222
```

and the certificate on disk had:

```
expiresAt = 2026-12-03T22:34:36Z
```

`instabox ssh-config <name> --json` re-mints it (and returns
`certificateExpiresAt`), so refresh is a re-run, but any long-running
stratum operation must re-mint on demand rather than cache a
connection. The durable alternative is `instabox ssh-token`, which
returns a keyless `ssh -p 2222 <token>@host` command with its own
`expiresAt` and a `hostKeyFingerprint`, TTL 7 days by default.

## Instabox credentials: the key question, answered

The open question was whether Instabox needs a separate key-download step
beyond `ssh-config`. It does not.

`instabox ssh-config <name> --json` returns everything needed, including
the credential paths:

```json
{
  "sandbox": "build-runner",
  "id": "m_agrdpsbmdeu372podam3m6naty",
  "host": "instabox-build-runner",
  "hostName": "ssh.instabox.sh",
  "port": 2222,
  "user": "m_agrdpsbmdeu372podam3m6naty",
  "certificateFile": "~/.config/instabox/ssh/m_agrdpsbmdeu372podam3m6naty-cert.pub",
  "certificateExpiresAt": "2026-12-03T21:30:33Z",
  "config": "Host instabox-build-runner\n  HostName ssh.instabox.sh\n ..."
}
```

The `config` field is a ready-to-append `~/.ssh/config` block with
`IdentityFile`, `CertificateFile`, `IdentitiesOnly yes`, a dedicated
`UserKnownHostsFile` and `StrictHostKeyChecking yes`.

**Verified live**: SSH with `BatchMode=yes` and those exact parameters
reaches the sandbox non-interactively:

```
ssh -o BatchMode=yes -o ConnectTimeout=10 -p 2222 \
  -i ~/.config/instabox/ssh/id_ed25519 \
  -o CertificateFile=~/.config/instabox/ssh/<machine-id>-cert.pub \
  -o IdentitiesOnly=yes \
  -o UserKnownHostsFile=~/.config/instabox/ssh/known_hosts \
  -o StrictHostKeyChecking=yes -o UpdateHostKeys=no \
  <machine-id>@ssh.instabox.sh 'echo SSH_OK'
```

Result: `SSH_OK`, `Linux 6.18.60-instabox x86_64`, `whoami` -> `user`,
exit 0. No password, no prompt, no approval.

Two practical notes:

- The cert is short-lived: the live one was valid
  `2026-12-04T04:29:33` to `2026-12-04T05:30:33` (about one hour). The
  SSH key is long-lived; the certificate is not. A long-running stratum
  client must refresh the cert before it expires or the connection starts
  failing with an auth error, not a network error. **The kit should record
  `certificateExpiresAt` and refresh ahead of it.**
- The cert file is named after the **machine id**, not the sandbox name, so
  the kit must resolve the id from `ssh-config --json` rather than
  globbing the directory.

`~/.ssh/config` currently has no `instabox-*` entry - the block from
`ssh-config` has not been appended - which is why a plain
`ssh instabox-build-runner` fails to resolve. The kit should append the
block itself rather than depend on the operator having done it.

## Proposal

### 1. Keep `clients/t3/`, and fix its transport

> **Status (2026-12-04, commit 3dc8afd): partially implemented.** The
> heads-up: `remote-link.sh` takes an optional `public_url` argv; when the
> kit supplies one (client `public_url` override, or the instabox origin's
> new `url <name> <port>` verb which ensures the port is published and
> prints its URL), the tailscale flow is skipped and the token is minted
> headless via `t3 auth pairing create --json`. `build-runner` links t3
> through published port 3774 this way; `dev-box` keeps the tailscale
> flow. Status update (2026-12-05): `link.sh` now records the
> linked environment id in `<state>/client-links/t3/<machine>.json` after a
> successful link, and `unlink.sh` prefers that id, falling back to matching
> the machine name against `t3 environment list --json`. A client from a
> named source keeps its records in `<state>/client-links/<source>-<client>/`
> (2026-12-08), so two same-named clients do not share one directory.
> `--from` batch
> linking remains open (it would change the kit's one-machine-at-a-time
> apply loop); the liveness-check note is moot because the script already
> uses `t3 service status`.

The existing two-sided split is already the right shape:
`remote-link.sh` on the target mints a token, `link.sh` on the control plane
consumes it. What needs changing:

- **Drop the hard Tailscale requirement** from `remote-link.sh`, or make it
  a config option. It is stratum's constraint, not t3code's. The base
  URL is whatever transport the origin resolved - a tailnet URL, or a
  published-port URL behind the Host-preserving proxy.
- **Switch the remote half to `t3 auth pairing create --json`.** The
  existing script parses Token / Pairing URL / Expires out of the
  human-rendered `t3 pair --tailscale` output. A JSON form exists and is
  what t3code's own SSH tunnel uses, so parse that instead of scraping
  text. The pairing code is the `credential` field, and with
  `--base-url` the JSON also carries `pairUrl`.
- **Fix the liveness check.** `t3 serve status` exits 78 on a healthy
  running server, so the current `SERVE_STATE: INACTIVE` path fires on a
  working host. Use `t3 service status` (rc 0) instead.
- **Turn on linked environments.** Write
  `{"linkedEnvironmentsEnabled": true}` into
  `<T3 home>/userdata/settings.json` on the target. Without it the peer
  refuses the link outright. This is a file write on the target, so it
  belongs in the t3code component, not in the client plugin.
- **Add `--from` batch support** for fleet-scale linking: one
  `t3 environment link --from -` call with `<url> <code>` lines.
- **Unlink**: `t3 environment unlink <environment-id>`, id from
  `t3 environment list --json`. Verified working: it forgets the link
  and ends the session there.
- **Record the linked environment id** after a successful link, so
  `stratum delete --host` can unlink without re-deriving it.

### 2. Add an SSH transport to the client axis

Both t3code's SSH path and herdr's `machine add` need to reach the remote
over SSH. That is a new capability for stratum: today `origins/` describes
how to *create and exec* a machine through a cloud API, and the `ssh`
origin exists but the client axis has no transport of its own.

The concrete shape: a client plugin declares a `transport = "ssh"` and the
kit provides the SSH connection, using credentials resolved from the
origin's `ssh-config --json`. The client plugin never speaks SSH itself -
same rule the t3 client already follows ("A client plugin never speaks SSH
itself, and never sees the transport"). The `clients/t3/client.toml`
comment states this rule, but no SSH transport exists in the kit yet. This
is the missing piece.

### 3. herdr as a separate client plugin (optional)

If herdr pairing is wanted, it is a new `clients/herdr/` plugin, not an
alternative to `clients/t3/`:

- remote side: install herdr on the target (herdr's own install path),
  start its background server.
- control side: `herdr machine add <ssh-target> --label <name>
  --remote-session <name>`.
- unlink: `herdr machine remove <profile-id>`, id from
  `herdr machine list --json`. Note this does **not** stop the remote
  sessions; if the kit owns the remote herdr server it should stop it too.

**Do not script `herdr machine reconnect`.** The skill file is explicit that
the user must complete SSH authentication in their terminal. For Instabox
that is a non-issue (key+cert, `BatchMode=yes`, verified above), so
`machine add` should just work; `reconnect` is the human's escape hatch when
it does not.

### 4. Credential refresh

Instabox SSH certificates live about an hour. The kit must:

- resolve the machine id and cert path from `ssh-config --json`;
- record `certificateExpiresAt`;
- refresh before expiry, since the failure mode is an auth error that
  looks like a network failure.

### 5. What this does NOT need

No human approval, on either tool, once the Instabox SSH credentials are in
place. That was the original constraint, and the evidence clears it.

## Open questions

- **The peer's advertised origin: SOLVED.** The issuer is the request's
  Host header, and a Host-preserving reverse proxy on the target makes
  the published URL advertise itself. Verified end to end
  (mint -> link -> reachable -> unlink). The proxy is now a real
  stratum component (`components/t3-transport`), not a probe script.
  It restores Host from `X-Forwarded-Host`, which the Instabox edge
  proxy already sends - verified live: the publisher forwards
  `X-Forwarded-Host: <original-host>` and `X-Forwarded-Proto: https`,
  so the component needs no hostname configuration.
- **Tailscale vs published port as the default transport.** Both work
  now. Tailscale needs the target authenticated into the tailnet (a
  login key + `tailscale up`); the published port needs no tailnet at
  all but costs an extra port, an extra process, and a public URL. The
  user's stated preference is Tailscale-primary with a fallback; this
  research makes the fallback real rather than theoretical.
- **Herdr is out of scope.** `herdr` (the CLI/runtime) and `herdr-app`
  (the desktop app, whose command is `hc`) are different products with
  different commands, from the same developer. The `hc` CLI does have
  `hc machine add --install`, which is explicitly "for scripts, without
  asking" - but its pairing model is herdr's own and is not the T3
  environment-linking model stratum's client axis is built around. It
  stays out of scope until the t3 path works.
- Instabox's `ssh-tokens` API is not mapped in the origin adapter yet
  (`config/origins/instabox/origin.sh` wraps the vendor CLI for
  `ssh-config`, `snapshot` and `secrets` because "the API equivalents
  (ssh-tokens, snapshots, secrets) are not yet mapped"). Cert refresh
  likely wants that API rather than re-running the CLI. Note that
  `instabox ssh-token <name> --json` is a *different* credential with a
  much longer life: it returns a plain `ssh -p 2222 <token>@host` command
  with no key file, `expiresAt`, and a `hostKeyFingerprint`, and its TTL
  is 7 days by default (30 days max, or `never`). The short-lived thing
  is the *certificate* (`POST /v1/machines/{id}/connections`, ~1 hour);
  the SSH *token* is the durable one. Re-minting the certificate is
  `instabox ssh-config <name> --json`, which returns
  `certificateExpiresAt`; the connection dying mid-run with
  `Connection closed by <ip> port 2222` is the symptom of not doing so.
- **Where the "linked environments" flag belongs.** It is a file write
  to `<T3 home>/userdata/settings.json`, so it is a component step on
  the target (next to installing t3code), not a client step. It also
  overwrites the file rather than merging into it, so the kit should
  read-modify-write it rather than replace it.
