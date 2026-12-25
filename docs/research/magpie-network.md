# Magpie's network surface, and what its placement is worth

Research ticket: stratum #188, a child of #185 ("Map: the tailnet and the operator
surface"). The question this file answers: what does magpie's network surface
actually contain, and is its placement worth copying as a precedent for where a
fleet-wide network concern belongs in stratum's surface.

## Sources, and how they were read

- The magpie repository, read from a clone at commit `73e1b036` (authored
  2026-12-25 19:39 UTC): <https://github.com/yetone/magpie>. Every `path:line`
  below is in that tree at that commit, unless a line says otherwise. The repo
  was not moved or renamed: `yetone/magpie` is the canonical URL, it is
  public, it is not archived, and it was last pushed 2026-12-25T19:55:46Z
  (`gh api repos/yetone/magpie`).
- Magpie's own documentation in the same tree: `docs/reference.md`,
  `docs/subsystems/gateway-routing.md`, `docs/subsystems/sync-backup.md`,
  `docs/integrating.md`.
- Vendor documentation for the three tunnel products, cited inline in
  section 3.3.
- Stratum's own files, for the contrast in sections 4 and 5: `GLOSSARY.md`,
  `docs/adr/ADR-001-three-axis-config-model.md`,
  `docs/adr/ADR-005-cli-follows-config-axes.md`, `config/README.md`,
  `config/components/tailscale/component.toml`,
  `config/components/tailscale/install.sh`, and the web UI plan on
  `origin/feat/web-ui` (`git show origin/feat/web-ui:docs/plan/web-ui.md`).

Scope note: everything about magpie below is read from the source, not from a
description of it. The ticket's premise about the command names checked out
(section 1.1); the premise about what an answer tunnel is needed the gateway's
own rule to pin down (section 3).

## 1. The command surface

### 1.1 There is no `magpie tunnel` command

The ticket's premise is confirmed by the source. There is no `magpie tunnel`
command, and no `tunnel` verb anywhere in magpie's CLI.

Three independent checks:

1. **The source.** `grep -rn '"tunnel"' --include='*.go' .` over the magpie
   tree returns nothing. The only near-misses are a comment in
   `internal/settings/proxies.go:59` ("an SSH server magpie tunnels through")
   and a list of process names in `internal/clientapp/clientapp.go:116`
   (`socat`, `nc`, `ncat`, `cloudflared`, `ngrok`, `frpc`, `tailscaled`,
   `tailscale`, `caddy`, `nginx`, `haproxy`, `envoy`), which is the set of
   programs that "stop the search" when magpie works out which app a running
   program belongs to (`internal/clientapp/clientapp.go:100-117`). Neither
   starts or manages a tunnel.
2. **The dispatch.** `internal/cli/main.go:573` is the only place the `lan`
   verb is routed (`if len(args) > 0 && args[0] == "lan" { return lanCmd(args[1:]) }`).
   The top-level usage string, `const usage` at `internal/cli/main.go:75`,
   lists every top-level verb magpie has and has no `tunnel` among them.
3. **The docs.** `grep -rn 'magpie tunnel'` over the tree's `.md`, `.go` and
   `.js` files finds no such command.

The commands that exist are `magpie lan`, with the subcommands
`magpie lan tunnels on` and `magpie lan tunnels off`. There is no separate
`tunnel` verb, and `magpie lan tunnels` is a subcommand of `lan`, not a
sibling of it.

### 1.2 `magpie lan`, in full

Every form, from `internal/cli/lan_cli.go:15-31` (`const lanUsage`) and the
three dispatch functions in the same file:

| Command | What it does | Setting it writes | Source |
| --- | --- | --- | --- |
| `magpie lan` | prints the status of the three network settings and where the gateway listens | none | `internal/cli/lan_cli.go:33-55`, status at `:105-132` |
| `magpie lan on` | shares the gateway on the local network; other computers on this network reach it with a gateway key | `settings.LAN` | `internal/cli/lan_cli.go:46` (`access.ConfigureLAN`) |
| `magpie lan off` | keeps the gateway on `127.0.0.1` only | `settings.LAN` | `internal/cli/lan_cli.go:46` |
| `magpie lan status` | the same print as bare `magpie lan` | none | `internal/cli/lan_cli.go:49` |
| `magpie lan tunnels on` | answers requests that arrive through a tunnel or proxy running on this computer | `settings.Tunnels` | `internal/cli/lan_cli.go:66` (`settings.SetTunnels`) |
| `magpie lan tunnels off` | stops answering them | `settings.Tunnels` | `internal/cli/lan_cli.go:66` |
| `magpie lan tunnels status` | the same print as bare `magpie lan` | none | `internal/cli/lan_cli.go:69` |
| `magpie lan localkey on` | asks a key of this computer's own callers too, and hands the key to every agent magpie connected | `settings.LocalKey` | `internal/cli/lan_cli.go:87` (`agent.SetKeyHere`, `library.KeyHereChanged`) |
| `magpie lan localkey off` | stops asking | `settings.LocalKey` | `internal/cli/lan_cli.go:87` |
| `magpie lan localkey status` | the same print as bare `magpie lan` | none | `internal/cli/lan_cli.go:97` |

Flags: there are none. `lanCmd` takes positional arguments only; no flag
parsing happens anywhere in `internal/cli/lan_cli.go`. `--help` is not a flag
but an unknown value: it prints the usage and writes nothing
(`internal/cli/lan_cli_test.go:33-40` proves both the usage error and that no
setting changed). `magpie lan on off` (two arguments) is a usage error too
(`internal/cli/lan_cli.go:40-42`).

Two details worth naming:

- `status` is accepted everywhere but is not in the usage string. The usage
  line reads `usage: magpie lan [on|off|tunnels [on|off]|localkey [on|off]]`
  (`internal/cli/lan_cli.go:15`), while the code has a `case "status":` in
  each of the three functions (`internal/cli/lan_cli.go:49`, `:69`, `:97`).
- `magpie lan on` does not rotate the key: `access.ConfigureLAN(args[0] ==
  "on", false)` (`internal/cli/lan_cli.go:46`) passes `rotate = false`, so
  the named key survives a sharing off/on cycle
  (`internal/access/access.go:1225-1227`).

### 1.3 What the CLI prints

`lanStatus` (`internal/cli/lan_cli.go:105-132`) prints, in order:

```
Share on local network: on
Answer tunnels on this computer: on (a gateway key is required)
Require a key on this computer: on
```

then, if `MAGPIE_ADDR` is set and the gateway is on the network, a warning
that the env var has the gateway listen on the network whatever the setting
says, and finally either `the gateway listens on <addr> (<serves>, pid <n>)`
or `no magpie serves the gateway now`.

### 1.4 Two neighbouring verbs that also expose the gateway

- `magpie web [--addr host:port] [--lan] [--no-open] [--gateway]
  [--tls-cert <file> --tls-key <file>]` (`internal/cli/main.go:82-88`). The
  `--lan` flag binds the *page* to `0.0.0.0:<port>` instead of `127.0.0.1`
  (`internal/cli/web_cli.go:52-56`).
- `magpie daemon install --web --lan` takes the same `--lan` flag
  (`internal/cli/daemon_cli.go:60`).

Neither is part of the `lan` verb, and neither writes a settings key.

The page is its own exposure surface, with its own local-or-lan choice and its
own key: "local" listens on `127.0.0.1` alone, for a tunnel or an SSH forward
to reach, and "lan" on every address, for other computers on the network; its
port and key live in `web-page.json` beside `settings.json`, this computer's
alone (`internal/gui/apppage.go:33-41`).

## 2. Settings > Network and sharing

### 2.1 It is a tab inside a Settings screen, not a top-level screen

Confirmed from the markup. `internal/gui/assets/index.html:189-198` is a
single tab list for the Settings surface:

```html
<div class="row-head set-head"><div class="warm-tabs set-tabs" id="setTabs" role="tablist" aria-label="Settings">
  <button type="button" role="tab" id="setTab-general" ...>General</button>
  <button type="button" role="tab" id="setTab-usage" ...>Allowances</button>
  <button type="button" role="tab" id="setTab-network" data-set="network" aria-controls="setPage-network" data-t>Network and sharing</button>
  <button type="button" role="tab" id="setTab-models" ...>Models</button>
  <button type="button" role="tab" id="setTab-privacy" ...>Privacy &amp; Security</button>
  <button type="button" role="tab" id="setTab-otel" ...>Observability</button>
  <button type="button" role="tab" id="setTab-sync" ...>Sync and backup</button>
  <button type="button" role="tab" id="setTab-plugins" ... hidden>Plugins</button>
  <button type="button" role="tab" id="setTab-about" ...>About</button>
```

The panel it controls is `<section class="set-page" id="setPage-network"
role="tabpanel" aria-labelledby="setTab-network">` at
`internal/gui/assets/index.html:524`.

So "Network and sharing" is one of nine peer tabs inside a single Settings
surface, one of which (`Plugins`) is hidden by default. It is a settings
subsection, and its placement is below the Settings heading, alongside eight
peers that have nothing to do with the network.

### 2.2 The tree, entry by entry

The tab's contents, in the order they appear in
`internal/gui/assets/index.html:524-572`. Each section is a `row-head` label
followed by a list that the settings code fills in. The lists with an empty
body in the markup (the gateway port, the local network rows, the addresses,
the certificates, the browser access, the passkeys, the remote magpie and the
Advanced rows) are filled by JavaScript, so their rows are cited by the
renderer that draws them.

| Section | Entry | What it does | Where it lives |
| --- | --- | --- | --- |
| (no head) | Proxy | the proxy magpie's own outbound calls take | `index.html:526-529`, `#proxySegs` |
| (no head) | Plugin downloads | the proxy plugin downloads take | `index.html:530-533`, `#pluginProxySegs` |
| (no head) | App updates | the proxy app updates take | `index.html:534-537`, `#updateProxySegs` |
| (no head) | Sync and backup | the proxy sync and backup take | `index.html:538-541`, `#syncProxySegs` |
| Proxies | the saved proxies | named proxies kept by name and picked wherever a proxy can be chosen; a proxy can be an `http://`, `https://`, `socks5://` or `ssh://` address, or a failover group of saved proxies | `index.html:543-544` (`#proxiesList`); `internal/settings/proxies.go:13-57` |
| GitHub | the GitHub token | the token requests to GitHub carry | `index.html:545-546` (`#githubList`); `internal/gui/assets/githubtoken.js:9` |
| Gateway | the port the gateway listens on | the gateway's own port and address | `index.html:547-548` (`#portList`); `internal/gui/assets/plugins/gateway/settings.js:42` |
| Gateway | Model ids without the provider | the gateway's model list names each model by its own id | `index.html:550-553` (`#bareIdsRow`) |
| Local network | Share on local network | whether the gateway listens on the local network, and the address it does | `index.html:555-556` (`#lanList`); `internal/gui/assets/plugins/gateway/settings.js:827`, `:832`, `:837`, `:877` |
| Local network | Address | the address other computers reach the gateway on, with a note when that address is on the internet rather than on this network; the row is drawn only while sharing is on | `internal/gui/assets/plugins/gateway/settings.js:834`, `:837`, `:877` |
| Local network | Join with a password | a password another computer types at `<address>/join` to get a gateway key of its own and the setup for its agents; only a salted PBKDF2-SHA256 hash of the password is kept, in `join.json` beside `settings.json` | `internal/gui/assets/plugins/gateway/settings.js:885-918`; `internal/access/join.go:22`, `:43-44`, `:77-104` |
| Local network | Join link | the `<address>/join` link, with a copy button; drawn only while sharing is on | `internal/gui/assets/plugins/gateway/settings.js:925-931` |
| Local network | Allowed addresses | the IPs and CIDR ranges other computers may reach the gateway from at all; any other is refused 403 even with a gateway key | `index.html:557` (`#allowList`); `internal/gui/assets/plugins/gateway/settings.js:286`, `:304`; `internal/settings/settings.go:490-496` |
| Local network | mTLS | the gateway and magpie web's page served over TLS with magpie's own CA; a remote request without a good certificate is refused | `index.html:558` (`#mtlsList`); `internal/gui/assets/plugins/gateway/settings.js:363`; `internal/settings/settings.go:497-503` |
| Local network | HTTPS | serves the gateway and the page to other computers over https, with the certificate imported in Settings or one magpie's own CA signs for this computer's names and addresses | `index.html:559` (`#httpsList`); `internal/gui/assets/plugins/gateway/settings.js:449`; `internal/settings/settings.go:519-525` |
| Web pages | Web pages that may call magpie | the web pages and browser extensions whose scripts may call the gateway from a browser; none by default | `index.html:560-561` (`#corsList`); `internal/gui/assets/plugins/gateway/settings.js:216`, `:238`; `internal/settings/settings.go:483-489` |
| Browser access | Open magpie in a browser, Link, Port, Not encrypted | the page's own address and the key its link carries, and the warning that over plain HTTP anyone on the network can read that key | `index.html:562-563` (`#webPageList`); `internal/gui/assets/plugins/gateway/settings.js:947`, `:973`, `:989`, `:1002`, `:1004` |
| Passkeys | (hidden by default) | the passkeys the gateway will accept | `index.html:564-565` (`#passkeyList`, `hidden`); `internal/gui/passkey.go:29` |
| Another magpie | Address, Key | opens one other magpie's page in a window of its own; the address and key live in `remote-magpie.json` beside `settings.json`, 0600, and never in `settings.json`, so a sync or a backup never carries the key elsewhere | `index.html:566-567` (`#remoteList`); `internal/gui/assets/plugins/gateway/settings.js:1036`, `:1080`; `internal/gui/remote.go:24-35` |
| Advanced | Answer tunnels on this computer (gateway key required) | see section 3 | `index.html:568-571` (`#netMore`, `#netMoreList`); `internal/gui/assets/plugins/gateway/settings.js:746-769` |
| Advanced | Require a key on this computer | on loopback the gateway answers only with the key magpie made for this computer, which it writes into every agent it connected, or a gateway key | `internal/gui/assets/plugins/gateway/settings.js:771-793`; `internal/settings/settings.go:512-518` |
| Advanced | what this magpie is called | the name this magpie is called on the network | `internal/gui/assets/instancename.js:9`, which writes into `#netMoreList` |

`Advanced` is a `<details class="adv-fold prefs-more" id="netMore">` with a
`<summary>Advanced</summary>` (`internal/gui/assets/index.html:568-569`), so it
is a fold, not a row of its own.

Two of these rows are conditional:

- The tunnels row is not drawn at all when sharing is on, or when the gateway
  is on the network: "Sharing on, or MAGPIE_ADDR on the network, answers
  tunnels already, so the row isn't drawn then"
  (`internal/gui/assets/plugins/gateway/settings.js:746-757`).
- The Share on local network row becomes a disabled control that reads "On"
  when `MAGPIE_ADDR` puts the gateway on the network whatever the switch says
  (`internal/gui/assets/plugins/gateway/settings.js:823-830`).

### 2.3 The three settings, their keys, their CLI twins and their API

| Setting | Settings key | CLI | API | Where the setting is stored |
| --- | --- | --- | --- | --- |
| Share on local network | `settings.LAN` | `magpie lan on\|off` | `POST /api/settings/lan` | `settings.json` |
| Answer tunnels on this computer | `settings.Tunnels` | `magpie lan tunnels on\|off` | `POST /api/settings/tunnels` | `settings.json` |
| Require a key on this computer | `settings.LocalKey` | `magpie lan localkey on\|off` | `POST /api/settings/localkey` | `settings.json` |

The CLI/API pairs are listed in magpie's own parity table,
`internal/cli/settings_parity_test.go:264-271`.

All three live in one file, `settings.json`, under the user's own config
directory (`internal/settings/settings.go:6` and `:2983`: "The file is
`~/.config/magpie/settings.json`").

### 2.4 Every one of these settings is machine-scoped, by magpie's own comment

Magpie's settings file can be synced between the user's own computers, and
magpie marks its network settings as "this computer's own", meaning they are
excluded from that sync:

- `LAN`: "This computer's own (KeepOwn; Lullaby on Discord: sharing turned on
  at home came on at work too)" (`internal/settings/settings.go:474-481`).
- `MTLS`: "This computer's own (KeepOwn), as LAN is"
  (`internal/settings/settings.go:497-503`).
- `Tunnels`: "This computer's own (KeepOwn), as LAN is"
  (`internal/settings/settings.go:504-511`).
- `LocalKey`: "This computer's own (KeepOwn), as LAN is"
  (`internal/settings/settings.go:512-518`).

`AllowIPs` is the same: "This computer's own (KeepOwn), as LAN is: the
addresses are of the network this computer is on"
(`internal/settings/settings.go:490-496`).

Only the *key* travels, not the switch: "LANKey and LANKeyID name the default
key, which rides the synced gateway-key store, so they follow the folder:
turned on on another computer, sharing there takes up the same key"
(`internal/settings/settings.go:477-480`).

### 2.5 Magpie has no fleet

There is no fleet concept in magpie. `grep -rn '\bfleet\b' --include='*.go'
internal/` finds the word only in `internal/agent/openmausbot.go`, where it
means a saved map of model endpoints for one agent.

The nearest thing to a second machine is "Another magpie"
(`internal/gui/remote.go:24-35`): one address and one key, held on this
computer alone, opening one other magpie's page in a window. It is a pointer
to one peer, hand-entered, not a managed set.

## 3. What an answer tunnel is

### 3.1 Magpie does not run the tunnel

This is the load-bearing part of the term, and the source is explicit.
Magpie never starts, configures, or stops a tunnel. No non-test Go file
execs cloudflared or ngrok; the only one that execs any of the three vendor
binaries is `internal/proc/holder.go:77` `TailscaleServes`, which runs
`tailscale serve status --json` (`:83`) read-only, to work out whether
Tailscale's serve or funnel is answering on the gateway's port and so who is
holding it (`internal/gateway/portbusy.go:49`, `:109`, `:119`). That is a status
query about a port, not a tunnel magpie owns. The rest of the mentions are
comments and the process-name list in
`internal/clientapp/clientapp.go:116`, which is about working out which app a
running program belongs to.

What magpie does is *answer* a tunnel the operator has already run. From
`docs/reference.md:1151-1157`:

> To serve magpie through a Cloudflare Tunnel (a named one or a quick
> `cloudflared tunnel --url http://127.0.0.1:3425`), Tailscale Funnel or
> ngrok, to a cloud agent for instance, turn on **Answer tunnels on this
> computer** (`magpie lan tunnels on`), add a gateway key for each client,
> point the tunnel's service at `http://127.0.0.1:3425`, and give clients the
> tunnel's address with that key.

So the operator's job is: run the tunnel client themselves, point it at
`http://127.0.0.1:3425` (the gateway's own port on loopback), create a
gateway key per client, and hand out the tunnel's address with that key.

### 3.2 What "answer" means in the gateway

The gateway's rule is `keyedFrom` (`internal/gateway/lan.go:188-194`):

```go
// keyedFrom: r, from another machine, is answered with an enabled gateway
// key - while the gateway is shared or listens on the network
// (remoteKeyed), or r came through a tunnel on this computer while
// Settings -> Network and sharing -> Advanced takes tunnels in
// (tunnelKeyed).
func keyedFrom(r *http.Request) bool { return remoteKeyed() || tunnelKeyed(r) }
```

`tunnelKeyed` (`internal/gateway/lan.go:196-211`) is the whole of the
"answer tunnel" behaviour:

```go
func tunnelKeyed(r *http.Request) bool {
	if !settings.Shared().Tunnels || viaPagePort(r) || !proxied(r) {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback()
}
```

Read plainly: a request that arrived on loopback, carrying a proxy's
forwarding header, is treated as if it came from another machine and is
answered with a gateway key instead of being refused. The gateway still
listens on loopback alone.

The headers that mark a request as proxied are listed at
`internal/gateway/lan.go:1233-1242`: `Cf-Connecting-IP` and
`X-Forwarded-For` (cloudflared), `Cf-Ray` and `Cdn-Loop` (Cloudflare's own
marks), `Tailscale-Funnel-Request` (a Funnel request carries no
`Tailscale-User-Login`), and `X-Forwarded-Host` and `Via`. An agent calling
magpie sends none of them.

The consequences magpie documents:

- A tunnel that forwards bare TCP (`frp`'s `tcp`, `ssh -R`, `socat`) adds no
  header and cannot be told from an agent on this computer. Point it at this
  computer's LAN address with sharing on, not at loopback
  (`docs/reference.md:1162-1164`).
- No header's value makes a request local: a client behind a tunnel can write
  `X-Forwarded-For: 127.0.0.1` itself (`docs/reference.md:1170-1174`).
- A proxy here that signs its own clients in can be trusted with
  `MAGPIE_TRUST_PROXY=1` (`docs/reference.md:1164-1166`).
- A tunnel to `magpie web`'s page port still needs sharing on, because that
  port may listen on the network and passes on whoever reached it with an
  `X-Forwarded-For` (`docs/reference.md:1160-1161`).

One more thing magpie does not do: it never learns the tunnel's public URL.
The only public URL it knows is `MAGPIE_PUBLIC_URL` or a LazyCat box's
`LAZYCAT_APP_DOMAIN` (`internal/gateway/lan.go:93-101`); a tunnel's own
hostname is not something magpie resolves or stores. The operator holds that
address and hands it out with a key.

The summary row magpie keeps for it, `docs/subsystems/gateway-routing.md:160`:

> Tunnels | A request on loopback that carries a forwarding header
> (`proxied`: cloudflared, Tailscale Serve or Funnel, ngrok, frp, nginx) is
> another machine's, refused unless one from elsewhere is answered (#1022).
> Settings -> Network and sharing -> Advanced -> Answer tunnels on this
> computer (settings `Tunnels`, `POST /api/settings/tunnels`, `magpie lan
> tunnels on|off`; ZhenZhi on Discord, a cloud agent through a Cloudflare
> Tunnel) answers it with an enabled gateway key while sharing is off, and
> the gateway keeps listening on loopback (`tunnelKeyed`).

### 3.3 The three vendors, from their own documentation

Magpie names three products in the `Tunnels` setting's own comment
(`internal/settings/settings.go:504-505`): "cloudflared, Tailscale Funnel,
ngrok". All three are one-daemon-on-one-host publishers: a local port on the
operator's machine, published at one public URL, over an outbound-only
connection to a vendor's edge. None of them joins a set of machines into a
shared private network. That is the point of the section below, and it is the
reason magpie's switch can be per-computer.

**Cloudflare Tunnel**

- What it exposes: "To publish an HTTP application on the public Internet, use
  Cloudflare Tunnel." (<https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/>).
  A published application is "a hostname-to-service mapping defined in your
  tunnel configuration", and "The tunnel route maps a public hostname to a
  local service" (<https://developers.cloudflare.com/tunnel/routing/>). The
  private form is different: private network routes "direct traffic for
  private hostnames, IP addresses, or network ranges through the tunnel"
  (<https://developers.cloudflare.com/tunnel/routing/>). The daemon
  "creates outbound-only connections to Cloudflare's global network"
  (<https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/>),
  so the origin needs no public IP.
- What the operator sets up: the `cloudflared` binary on the machine running
  the service, a tunnel token, `cf tunnels run --token <TUNNEL_TOKEN>`, a
  published-application route whose Service URL is "the local address and port
  of your application", and a proxied CNAME to `<TUNNEL_ID>.cfargotunnel.com`
  (<https://developers.cloudflare.com/tunnel/get-started/>). The throwaway
  path needs neither account nor domain: "You do not need a Cloudflare account
  or domain" (<https://developers.cloudflare.com/tunnel/get-started/quick-tunnels>).
- Who may use it: "If you do not have an Access application in place, the
  published application will be available to anyone on the Internet."
  (<https://developers.cloudflare.com/cloudflare-one/access-controls/applications/http-apps/self-hosted-public-app>).
  The tunnel forwards; the application still has to enforce its own key, which
  is exactly what magpie's gateway key does.
- Cost and scale: Zero Trust Free is "$0 forever" with a "50 user limit", and
  "App connector (tunnels)" is "Included" on every plan
  (<https://www.cloudflare.com/plans/zero-trust-services/>). The account limits
  are "`cloudflared` tunnels per account | 1,000" and "Active `cloudflared`
  replicas per tunnel | 25"
  (<https://developers.cloudflare.com/cloudflare-one/account-limits/>).

**Tailscale Funnel**

- What it exposes: "Tailscale Funnel lets you route traffic from the broader
  internet to a local service" running "on a device in your Tailscale network
  (known as a tailnet)", and "Funnel exposes a local resource to the internet
  through a unique Funnel URL."
  (<https://tailscale.com/kb/1223/funnel>). The private half of the same
  product is Tailscale Serve: "If you'd like to share local services only with
  other devices in your tailnet, use Tailscale Serve instead."
  (<https://tailscale.com/kb/1223/funnel>). The public URL is
  `https://<device-name>.<tailnet-name>.ts.net`.
- What the operator sets up: `tailscale funnel 3000`, which proxies to
  `http://127.0.0.1:3000`; MagicDNS, HTTPS certificates and a `funnel` node
  attribute in the tailnet policy file; and one of three ports only: "Funnel
  can only listen on ports `443`, `8443`, and `10000`."
  (<https://tailscale.com/docs/features/tailscale-funnel.md>).
- Cost: "Tailscale Funnel is available for all plans.", and it "is currently
  in beta"; "Traffic sent over a Funnel is subject to non-configurable
  bandwidth limits", with no figure published
  (<https://tailscale.com/kb/1223/funnel>, <https://tailscale.com/pricing>).

**ngrok**

- What it exposes: "Put localhost on a public URL with one command."
  (<https://ngrok.com/docs/>). "An ngrok Endpoint is the network address
  clients use to reach a service through ngrok", and "The ngrok agent and Agent
  SDKs forward traffic that your endpoints receive to upstream services."
  (<https://ngrok.com/docs/gateway/endpoints>,
  <https://ngrok.com/docs/gateway/endpoints/http>).
- What the operator sets up: the agent installed next to the service, an
  authtoken from the dashboard (`ngrok config add-authtoken`), then
  `ngrok http 8080` (<https://ngrok.com/docs/start>). The public URL is read
  from the local agent API.
- Cost: the free plan's own limits are "Concurrent agents | 3", "Online
  endpoints | Up to 3", "Data transfer out | 1 GB / month", "HTTP requests |
  20,000 / month", "Development domains | 1", and "Free endpoints have no
  timeout" (<https://ngrok.com/docs/pricing-limits/free-plan-limits>).
  ngrok's own traffic policy is an optional extra layer: "Traffic Policy is
  optional for Agent Endpoints", and HTTPS "doesn't decide which callers may
  use your application" (<https://ngrok.com/docs/gateway/endpoints/http>).

**The contrast that matters for stratum**

None of the three has a fleet-membership concept; each one's inventory is
per-account or per-plan. What joins many machines into one private network is
a different product: "A Tailscale network (known as a tailnet) is a secure,
interconnected collection of users, devices, and resources", where "Each time
you (or another user in your organization) authenticate a device with
Tailscale, it adds that device to the tailnet"
(<https://tailscale.com/docs/concepts/tailnet>), and headscale is "an open
source, self-hosted implementation of the Tailscale control server"
(<https://headscale.net/stable/>).

So: the publishers are how one machine is reached from outside; the tailnet is
how many machines reach each other. Magpie's `Tunnels` switch sits on the
first kind of fact, and it sits on it per computer because the tunnel is per
computer.

## 4. What a settings-subsection placement gets right and wrong for a fleet-scoped fact

### 4.1 The shape of the fact

Magpie's network facts are machine-scoped. The gateway, the keys, the local
address, the certificates, the allowed addresses all describe *this
computer*. Magpie says so in its own comments, four times over: "This
computer's own (KeepOwn), as LAN is"
(`internal/settings/settings.go:474-481`, `:490-496`, `:497-503`,
`:504-511`, `:512-518`). The file that holds them is
`~/.config/magpie/settings.json` (`internal/settings/settings.go:6`,
`:2983`).

Stratum's tailnet is fleet-scoped, and stratum already models it that way.
The tailscale component carries `per_machine = []`
(`config/components/tailscale/component.toml:19`), so its configuration is
fleet-wide rather than per machine, and it binds exactly one secret,
`[secret_bindings.tailscale-auth-key]`, staged to `tailscale/auth_key`
(`config/components/tailscale/component.toml:35-37`). One auth key, one
tailnet, every machine. The component's own description is "Tailscale mesh
VPN: puts the machine on the tailnet"
(`config/components/tailscale/component.toml:10`), and its install script
joins the tailnet with that staged key
(`config/components/tailscale/install.sh`).

Stratum's merge order is the formal statement of the split:
`component.toml [config]` defaults, then `components/<name>/config.toml`, then
`[machines.<name>.overrides.<name>]` for keys in the component's `per_machine`
list (`config/README.md:146-150`). A component with an empty `per_machine`
list has no per-machine override, so its configuration and its secret are
one fleet-wide fact.

### 4.2 What the settings-subsection placement gets right

- **One door for the network.** The operator does not hunt for a network
  screen. The tab is where the proxy, the gateway's address and the local
  network are, together, under one heading.
- **Network facts next to each other, not scattered.** In magpie's tab, "Share
  on local network", "Allowed addresses", mTLS, HTTPS, "Web pages that may
  call magpie", "Browser access" and "Another magpie" are one column. That
  grouping is what a fleet-wide "join every machine to one tailnet" fact
  wants too: the tailnet, the addresses it grants, and the way to reach a
  machine are one subject.
- **A fold for the sharp edges.** Magpie's Advanced fold holds the two
  settings that only make sense once the reader has the basic picture
  (`internal/gui/assets/index.html:568-569`). A tailnet setup flow has the
  same shape: the ordinary state, then the details.
- **A switch that says what it does.** Magpie's rows carry a sentence, not a
  label: "Agents on other computers on this network, or through a tunnel to
  this one such as Cloudflare Tunnel, can use magpie's models with a gateway
  key from Gateway"
  (`internal/gui/assets/plugins/gateway/settings.js:832`).

### 4.3 What it gets wrong for a fleet-scoped fact

- **A subsection cannot show a fleet's worth.** A settings tab is about *this
  install*. "Every machine is on the tailnet" is a fact about a set. It has
  no per-install setting to hold: it is either true for the fleet or it is
  not, and the surface that shows it has to be able to say "12 of 14 machines
  are on the tailnet". A row in a settings tree cannot say that, because a
  settings tree is one install's.
- **The peer problem.** Magpie's Network and sharing tab sits beside General,
  Allowances, Models, Privacy & Security, Observability, Sync and backup,
  Plugins and About (`internal/gui/assets/index.html:190-198`). Eight peers,
  none of which is a fleet question. A tailnet tab placed among peers inherits
  that: it reads as one more per-install preference, and the operator has no
  reason to believe it describes the whole fleet. Placement is what tells a
  reader what scope a fact has.
- **A per-machine surface for a per-fleet fact invites the wrong action.**
  Magpie's `magpie lan on` writes this computer's setting. The tailnet
  equivalent is not "turn on the tailnet here", it is "apply the join to
  every machine that is not on it". A control that reads like the first, in a
  place that reads like the first, invites the first.
- **Stratum's surface has no Settings tree to put a subsection into.**
  `docs/plan/web-ui.md` on `origin/feat/web-ui` names four screens, Home,
  Machines, Apps and Sessions, with Apps carrying three views (Apps, Setup,
  Code). There is no Settings screen, and no settings tab. The nearest thing
  is a per-component settings editor, opened from an app card
  (`docs/plan/web-ui.md`, "A component's own settings"), and a config editor
  for the fleet's text. So magpie's placement has no host here to be copied
  into; the question "which subsection of which settings screen" does not
  exist in stratum's surface yet.
- **Magpie's setting is per-machine even when magpie can sync.** Magpie can
  sync its settings between the user's own computers, and still marks the
  network settings "this computer's own" and keeps them out of the sync. The
  lesson is that a machine-scoped fact is machine-scoped on purpose. A
  fleet-scoped fact in stratum is fleet-scoped on purpose too, and putting it
  in a per-machine place would contradict the model stratum already has.
- **The key magpie syncs is not the switch magpie keeps.** Magpie's own
  comment says the *key* rides the synced gateway-key store while the switch
  does not (`internal/settings/settings.go:477-480`). A fleet fact that is
  one thing shared by many (one tailnet, one auth key) is exactly the shape
  that a naive settings copy would split apart.

### 4.4 What carries over, and what does not

| Carries over | Does not carry over |
| --- | --- |
| One place for the whole network subject, so the operator reads it once | That the subject lives in a *settings* subsection; stratum has no Settings tree |
| Network facts grouped with each other (tailnet, addresses, reachability) | That each entry is a per-install switch an operator flips |
| A fold for the sharp edges under the ordinary state | That the sharp edges are the only part worth designing |
| A plain sentence under each row saying what the fact does | That the fact is about this install |
| The row hiding itself when the fact is already implied elsewhere | That hiding it is right: in a fleet, "12 of 14" is worth showing |
| The CLI twin of every row, so the same fact is settable from a terminal | That the CLI twin writes this machine's copy |

## 5. What stratum should not copy, and the one thing worth copying

### 5.1 Not to copy

- **Do not copy the placement as it is.** Magpie puts a network concern under
  a Settings heading, among nine peers, in a per-install tree
  (`internal/gui/assets/index.html:189-198`). Stratum's planned surface has
  no Settings tree at all (`docs/plan/web-ui.md`), so copying the placement
  would mean inventing a Settings tree to hold one fact.
- **Do not copy the per-machine switch.** `magpie lan tunnels on` writes
  `settings.Tunnels` for one computer
  (`internal/cli/lan_cli.go:66`). The stratum equivalent is a fleet-wide
  fact: one tailnet, one auth key, every machine
  (`config/components/tailscale/component.toml:19`, `:35-37`).
- **Do not copy the tunnel-operator's workload.** Magpie's answer tunnel
  leaves the operator to run cloudflared, ngrok or tailscale by hand, point
  it at `127.0.0.1:3425`, mint a key per client and hand out the address
  (`docs/reference.md:1151-1157`). Stratum already does the better thing:
  the component installs Tailscale and joins the machine to the tailnet with
  a staged key (`config/components/tailscale/install.sh`). A stratum
  "answer tunnel" that asks the operator to hand-configure each machine
  would be a step backwards from what the component already does.
- **Do not copy the header-sniffing.** Magpie decides a request is proxied by
  looking for forwarding headers
  (`internal/gateway/lan.go:1233-1242`), and magpie itself notes that a
  client behind a tunnel can write `X-Forwarded-For: 127.0.0.1` itself
  (`docs/reference.md:1170-1174`). Header sniffing is a fine way to accept
  a proxy the user runs; it is not a way to decide who is on a tailnet.
- **Do not copy the "one other magpie" pointer.** A single address and key
  to one peer, kept in `remote-magpie.json` beside the settings
  (`internal/gui/remote.go:24-35`), is not a model for a fleet's mesh.

### 5.2 The one thing worth copying

**Group the whole network subject under one heading, and give every entry a
plain sentence that says what it does and for whom.**

Magpie's Network and sharing tab is a good piece of information architecture
even though its scope is wrong for stratum. It puts every network fact in one
column, writes each row as a claim rather than a label ("Agents on other
computers on this network, or through a tunnel to this one such as Cloudflare
Tunnel, can use magpie's models with a gateway key from Gateway",
`internal/gui/assets/plugins/gateway/settings.js:832`), folds the sharp
edges under "Advanced", and gives every row a terminal twin
(`internal/cli/settings_parity_test.go:264-271`).

That grouping and that voice are worth copying into whatever surface the
tailnet ends up in. What is not worth copying is the scope: the fact must
be presented at the fleet's level, not as one install's preference, and the
surface it lands on has to be chosen so that its scope reads correctly. That
is the decision issue #190 has to make.
