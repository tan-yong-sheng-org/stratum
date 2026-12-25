# DeviceRouter: the provider set and the feature set

Research ticket #195, child of #185 (Map: the tailnet and the operator surface).

This note answers two questions about **DeviceRouter**, the hosted device-router service at
`https://router.agent-device.dev` run by Callstack: **which providers does it actually route to,
and what can a caller actually do through it?** The map on #185 names five providers
(Expo, Limrun, Run Cloud, Revyl, SSimlock) and the operator names a different five
(expo, revyl, limrun, ADC, simlock). Both lists are partly wrong; section 4 settles each name
against a primary source. Section 2 splits each capability into "DeviceRouter's own feature" and
"the underlying vendor's feature", because the device view ticket's claim that a provider pool
"routes device sessions across vendors by price, fails over when a vendor is full, and bills per
minute" is a mixture of the two.

DeviceRouter is evidence only. Whether stratum should support cloud-hosted devices is out of
scope here.

## Sources and method

Primary sources only. The vendor's own site and the vendor's own repository are the source for
every claim about DeviceRouter. Each named provider's own site is the source for what that
provider is. No claim here rests on a search snippet, a third-party round-up, or an inference
from a name.

| What | Where it came from |
| :--- | :--- |
| DeviceRouter product site | `https://router.agent-device.dev` (home), `/providers`, `/pricing`, `/docs/quickstart`, `/docs/ci`, `/vendors`, `/legal/*`. Fetched 2026-12-26. The site is a Next.js app with prerendered HTML, so the pages carry their content in the markup. |
| DeviceRouter machine-readable spec | `https://router.agent-device.dev/llms.txt` (published by Callstack, linked from the site's own pages). It is the most complete statement of the public API, the billing rules and the routing rules. |
| DeviceRouter live API | `GET https://router.agent-device.dev/v1/vendors` and `POST https://router.agent-device.dev/v1/sessions` answer `{"error":"unauthorized"}` with HTTP 401 and `content-type: application/json`; unlisted paths such as `/v1/providers` and `/v1/devices` answer `{"error":"not_found"}` with HTTP 404. Confirms a real authenticated `/v1` JSON API behind the site. |
| The router's own repository | `https://github.com/callstack/agent-device` (public, MIT, default branch `main`, homepage `https://agent-device.dev`, 5.9k stars, last push 2026-12-25). Read at commit `81692888c0b3244e9a9f545463eb55bc5bb97394` (2026-12-25). |
| Router package source | `packages/router/src/vendors.ts`, `packages/router/README.md`, `packages/contracts/src/provider-plugin-catalog.ts` |
| CLI source that drives the router | `src/cli/connection/cloud-session-api.ts`, `src/cli/connection/cloud-catalog.ts`, `src/cli/connection/cloud-readiness.ts`, `src/cli/commands/connection-presentation.ts` |
| Router docs in-repo | `website/docs/docs/device-clouds.md`, `website/docs/docs/commands.md`, `website/docs/docs/adc.md`, `website/docs/docs/limrun.md`, `website/docs/docs/revyl.md`, `website/docs/docs/capabilities.md`, `website/docs/docs/error-reasons.md` |
| Router copy in-repo | `website/src/site/content.ts` (the `/router` and `/cloud` page source, including the hosted-provider table) |
| Router decisions in-repo | `docs/adr/0021-simlock-leased-devices.md` |
| Provider: Expo | `https://docs.expo.dev/eas/simulators/introduction/` (the URL `https://docs.expo.dev/preview/simulators/introduction/` redirects here), `https://docs.expo.dev/agents/agent-device.md` |
| Provider: Limrun | `https://lim.run` (redirects to `https://limrun.com/`), `https://docs.limrun.com/`, repo doc `website/docs/docs/limrun.md` |
| Provider: Revyl | `https://revyl.ai` (redirects to `https://revyl.com/`), repo doc `website/docs/docs/revyl.md` |
| Provider: run.cloud | `https://run.cloud/`, `https://run.cloud/pricing`, npm metadata for `@run-cloud/agent-device` |
| Provider: ADC | `https://platform.callstack.com/docs/device-cloud`, `https://github.com/callstackincubator/adc` (README), `packages/provider-adc/src/client.ts:51` |
| Provider: Simlock | `https://github.com/callstackincubator/simlock` (README), `https://incubator.callstack.com/simlock/docs/introduction`, `docs/adr/0021-simlock-leased-devices.md` |
| npm registry | `https://registry.npmjs.org/<package>` for `agent-device`, `@agent-device/router`, `@agent-device/adc`, `@agent-device/limrun`, `@agent-device/revyl`, `@run-cloud/agent-device` |

## 1. The provider set

### 1.1 What DeviceRouter is

DeviceRouter is a hosted service by **Callstack**, the company behind `agent-device`. The footer
of `https://router.agent-device.dev` reads "DeviceRouter by Callstack"; `agent-device.dev` is
Callstack's site (`gh api repos/callstack/agent-device` -> `"homepage": "https://agent-device.dev"`).
The site's own FAQ states: "One API for cloud iOS simulators and Android emulators, for CI and
AI agents. One API key and one prepaid balance cover several providers. Callstack runs it."

It is in **paid Early Access**: a human requests access at `https://router.agent-device.dev/#waitlist`
and waits for an invitation (`llms.txt`). It is for business use only. All devices are
simulators and emulators; no physical devices (`llms.txt`, home page FAQ).

The public API base is `https://api.agent-device.dev`; the CLI defaults to
`https://cloud.agent-device.dev`. Both hosts and the router site forward the same session and
catalog routes (`llms.txt`).

### 1.2 The five cloud providers

The router site's home page states: "DeviceRouter connects five cloud providers and your own
Simlock pool." The comparison page is titled "5 providers" (`https://router.agent-device.dev/providers`).
The in-repo source agrees: `website/src/site/content.ts:470-476` lists exactly five hosted
providers.

The router's public comparison table gives, per provider, the price per minute, the median time
to connect, whether the provider can build your app, and a capability matrix. Rates below are
that table, read on 2026-12-26.

| Provider (router label) | Repo label | Vendor id (`--vendor`) | Platforms | Rate per minute | Median connect | Isolation as stated by the router |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| ADC | ADC | `adc` | Android, Android TV, OpenHarmony | $0.000594 (Android) | 3.5 s (Android) | "VM (declared)"; "Each Android session runs in its own Hetzner VM. Each OpenHarmony session uses a fresh ARM64 server." |
| Run Cloud | run.cloud | `runcloud` | iOS, Android | $0.02 | 4.0 s iOS, 3.9 s Android | "Not listed" |
| Limrun | Limrun | `limrun` | iOS, Android | $0.08 iOS, $0.04 Android | 3.7 s iOS, 4.0 s Android | "Not listed" |
| Revyl | Revyl | `revyl` | iOS, Android | $0.06 iOS, $0.04 Android | 11 s iOS, no data for Android | "VM (declared)"; "The provider reports a virtual machine for each session, which we have yet to verify." |
| Expo | Expo Simulators | **NOT VERIFIED** | iOS, Android | $0.10 | no connect time yet | "VM"; "Start each session on a new virtual machine that is deleted when you finish." |

Provider ids come from `packages/contracts/src/provider-plugin-catalog.ts:67` (`adc`),
`:71` (`revyl`), `:72-76` (`runcloud`) and `:48-64` (`limrun`). Expo has no plugin, so it has no
entry in that catalog; the id it accepts under `--vendor` is **NOT VERIFIED** from the sources
read here.

#### Expo (repo name: Expo Simulators)

- **What it is**: Expo's hosted simulator service. Expo's own documentation is titled
  "Introduction to Expo Simulators" and says: "Run and control remote Android Emulators and iOS
  Simulators on Expo infrastructure from the CLI, REST API, an AI agent, or a browser."
  (`https://docs.expo.dev/eas/simulators/introduction/`). Expo's docs also carry a page for
  driving Expo Simulators with `agent-device` (`https://docs.expo.dev/agents/agent-device/`).
- **Who runs it**: Expo (the EAS platform). The router's own repo describes it as "Expo
  Simulators, the remote iOS Simulators and Android Emulators on EAS"
  (`website/src/site/content.ts:304`).
- **Good for**: a remote iOS simulator from Linux or Windows, Android emulators, a shareable
  browser preview, and Expo Go on iOS without building an app (router `/providers` capability
  list: "Expo Go, iOS only - Preview compatible projects in Expo Go without building an app").
- **How the router reaches it**: with no plugin at all. "Expo Simulators and Simlock pools need
  no plugin" (`website/docs/docs/device-clouds.md:45`); "Out of the box `connect cloud` routes to
  providers agent-device supports natively (Expo Simulators)"
  (`website/docs/docs/device-clouds.md:69`).
- **Note on the name**: this is the Expo company's product, not "the expo.dev mobile framework"
  as a peer of other cloud vendors. It is the same company as the framework; the product is
  Expo Simulators on EAS.

#### Limrun

- **What it is**: a serverless compute product for agents that rents iOS and watchOS simulators
  and Android emulators. Its own site (fetched at `https://lim.run`, which redirects to
  `https://limrun.com/`) is titled "Limrun | Serverless compute for agents" and leads with
  "iOS as a service".
- **Who runs it**: Limrun, a separate company (Y Combinator, per the site).
- **Good for**: iOS and Android sessions with a live viewer, Metro/Fast Refresh over a private
  connection, GPU acceleration on Android, 60 Hz on iOS, and **builds**: "Builds iOS simulator
  apps. Runs on your own Limrun account and is billed by Limrun" (router `/providers`).
- **How the router reaches it**: the `@agent-device/limrun` plugin, shipped inside
  `@agent-device/router` (`packages/router/src/vendors.ts:2`,
  `packages/contracts/src/provider-plugin-catalog.ts:48-64`).

#### Run Cloud

- **What it is**: a hosted iOS simulator and Android emulator service. Its own site is titled
  "Run Cloud | iOS Simulators, Android Emulators and Linux Sandboxes" and states: "Run Cloud
  gives your agents real iOS simulators and Android emulators at $0.02 per active minute, Linux
  sandboxes billed per second, and free Xcode builds" (`https://run.cloud/`). Its own pricing page
  confirms "$0.02 / minute" per iOS simulator minute and per Android emulator minute
  (`https://run.cloud/pricing`).
- **Who runs it**: Newly. The npm package `@run-cloud/agent-device` declares
  `"repository": {"url": "git+https://github.com/newly-app/newly.git", "directory": "run-cloud/agent-device-plugin"}`
  and is maintained by `timothylindblom`; the `newly-app` GitHub org hosts
  `newly-app/run-cloud-agent-device` ("run.cloud provider plugin for agent-device") and
  `newly-app/run-cloud-examples`.
- **Good for**: the cheapest hosted iOS in the router's table at $0.02/min, with a live viewer and
  GPU acceleration on Android.
- **How the router reaches it**: the `@run-cloud/agent-device` plugin, pinned to a release the
  Callstack maintainers vetted (`packages/router/src/vendors.ts:4`,
  `packages/router/README.md`, `packages/contracts/src/provider-plugin-catalog.ts:72-76`).
- **Not Fly.io**: the router's "Run Cloud" is the `run.cloud` product above. It is unrelated to
  Fly.io's Machines product, and the npm package name `@run-cloud/agent-device` and the
  `run.cloud` homepage are the link that settles it. (There is also an unrelated "RunCloud"
  tunnelling product with a different domain; **NOT VERIFIED** which one the ticket meant, but
  the router's provider is the `run.cloud` one.)

#### Revyl

- **What it is**: a cloud verification platform. Its own site (fetched at `https://revyl.ai`,
  which redirects to `https://revyl.com/`) is titled "Revyl | Verification infrastructure for
  cloud agents" and lists "iOS simulators", "Android emulators", "macOS workspaces" and
  "Web browsers" under Platform > Runtimes.
- **Who runs it**: Revyl.
- **Good for**: agent verification and test automation. Inside the router it is the one provider
  with no live viewer and no builds, and it has the slowest median connect time in the table
  (11 s on iOS). "Revyl | iOS and Android | `app-install`; no viewer and no start-time app URL"
  (`website/docs/docs/device-clouds.md:53`).
- **How the router reaches it**: the `@agent-device/revyl` plugin
  (`packages/router/src/vendors.ts:3`).

#### ADC

- **What it is**: **Callstack's own** Android device cloud, sold as "Cloud Devices" on the
  Callstack Platform and driven by the `adc` CLI. Callstack's platform documentation
  (`https://platform.callstack.com/docs/device-cloud`) is titled "Device Cloud" and says:
  "Android phones and TVs in the cloud that behave like a device on your desk." The `adc` CLI
  README (`https://github.com/callstackincubator/adc`) says: "Use Cloud Devices from your
  terminal, GitHub Actions, or an MCP client."
- **Who runs it**: Callstack. Evidence: the plugin `@agent-device/adc` is published from
  `packages/provider-adc` in the Callstack repository and maintained by a Callstack maintainer;
  the API origin is Callstack's own, `https://api.agentdevicecloud.xyz`
  (`packages/provider-adc/src/client.ts:51`); the credential is an "ADC workspace key" under
  "Cloud Devices" on `platform.callstack.com` (`website/docs/docs/adc.md`).
- **Good for**: Android phones and Android TVs, and OpenHarmony 7.0 ARM64 phones. It is the only
  provider in the router with OpenHarmony, and the only one whose isolation statement names the
  actual host: "Each Android session runs in its own Hetzner VM."
- **How the router reaches it**: the `@agent-device/adc` plugin
  (`packages/router/src/vendors.ts:1`).
- **Not Genymotion**: no occurrence of "Genymotion" or "Android Device Cloud" exists anywhere in
  the `callstack/agent-device` repository (`gh api search/code q='Genymotion repo:callstack/agent-device'`
  -> 0 results; same for `"Android Device Cloud"`). Nothing on the router site or the Callstack
  platform pages I read links Genymotion. **The acronym is not expanded by any first-party source
  read here**; see section 5.

### 1.3 Simlock: your own pool, not a cloud provider

Simlock is **not** one of the five cloud providers. It is the way you connect a pool of devices
you own.

- The router site labels it "Your own pool" and lists it separately from the five cloud
  providers (`https://router.agent-device.dev`, provider signature list).
- The in-repo source calls it "Your own device pool, through Simlock"
  (`website/docs/docs/device-clouds.md:43`).
- **What it is**: Callstack's open-source local device pool. The `simlock` repository
  (`https://github.com/callstackincubator/simlock`) is titled "Simlock" and its README opens:
  "Turn your Mac into a simulator cloud that manages itself." Its docs are at
  `https://incubator.callstack.com/simlock/docs/introduction`.
- **What it does**: "Simlock prevents parallel agents from competing for one simulator or
  emulator. Its simulators reside in a device set that Xcode does not read, and its emulators
  register with Simlock's own adb server, which is what stops another tool from erasing a leased
  device." (`docs/adr/0021-simlock-leased-devices.md:24-25`).
- **How the router treats it**: routing never picks it on its own, and its sessions cost $0 per
  minute. "Routing never picks it on its own: you name it with `--vendor`" (router FAQ,
  "Can I use my own machines?"). The catalog always lists your own pool servers, even when the
  account has an approved-provider list that hides the hosted vendors (`llms.txt`). A pool
  server's row declares `zero-data-retention` and `dedicated-host` (`llms.txt`), and reports
  `single_tenant` isolation with `source: owner_declared`: "it is your own hardware, not our
  verification" (`llms.txt`).

### 1.4 The origin of the name "SSimlock"

The map's "SSimlock" is a transcription artifact, not a vendor. In the router site's provider
signature list, Simlock is rendered with a letter tile instead of a logo mark:

```html
<li><b class="provider-signature"><span class="vendor-tile vendor-tile--simlock" aria-hidden="true">S</span>Simlock</b><small>Your own pool</small></li>
```

Every other provider in that list gets a mark: Expo, Limrun, Run Cloud and Revyl get inline SVG
tiles (`vendor-tile--expo`, `--limrun`, `--runcloud`, `--revyl`) and ADC gets a raster image
(`<img class="vendor-tile-image" src="/vendors/adc.jpg">`). The Simlock entry is the odd one
out, and it appears three times on the page in that letter form (a fourth Simlock tile, on the
network map, does use an SVG). A text scrape of the page therefore yields "S" followed by
"Simlock". The string "SSimlock" appears nowhere in the router site, nowhere in the
`callstack/agent-device` repository
(`gh api search/code q='"SSimlock" repo:callstack/agent-device'` -> 0 results), and nowhere in
the Simlock repository itself.

## 2. The feature set

Each capability below is tagged **DeviceRouter's own** (the hosted router implements it) or
**the vendor's** (it is a capability of the underlying provider, and the router only surfaces
and routes it).

### 2.1 Pick a device type

**DeviceRouter's own.** The catalog is a router API:

- `GET {API_BASE}/v1/vendors` returns one row per vendor and platform, with the price per minute,
  capabilities, traits and availability (`llms.txt`).
- `GET {API_BASE}/v1/catalog/view` returns the same content in a grouped view
  (`src/cli/connection/cloud-catalog.ts:76`; `llms.txt`).
- The CLI exposes it as `agent-device connect cloud list --platform ios|android|harmonyos
  [--json]`, with `--live` to add a fresh availability check
  (`website/docs/docs/commands.md:2927-2929`).

The catalog's grouping, labels and ordering are the cloud service's choice, not the client's
(`website/docs/docs/commands.md:3057`). Device types are phones, tablets and TVs; the site
advertises "29 device profiles", "8 OS releases", "18 phones", "10 tablets", "1 TV", with a
catalog snapshot dated "Dec 11, 2026" (`https://router.agent-device.dev`, network coverage
section). A caller can also narrow by `--device <id> --os "<OS N>"` and by required capabilities
via `--needs` (`llms.txt`, safe loop).

### 2.2 Start a session

**DeviceRouter's own.** The public session API is:

| Route | Purpose | Source |
| :--- | :--- | :--- |
| `POST /v1/sessions` | Book a session | `src/cli/connection/cloud-session-api.ts:85` |
| `POST /v1/sessions/preloaded` | Book a session with the app already installed | `src/cli/connection/cloud-session-api.ts:86` |
| `POST /v1/sessions/bounded` | Book a session capped by a spend limit | `src/cli/connection/cloud-session-api.ts:87` |
| `GET /v1/sessions/readiness` | Check whether the account may start a session, and why not | `src/cli/connection/cloud-readiness.ts:35` |
| `POST /api/control-plane/cli-session/refresh` and `DELETE /v1/cli-session` | CLI token refresh and session revocation | `src/cli/auth-session.ts:19`, `src/cli/auth-session-logout.ts:98` |

The request body carries `platform`, `vendor`, `accepts`, `needs`, `maxMinutes`, `maxUsdMicros`,
`device`, `os` and `app` (`src/cli/connection/cloud-session-api.ts:122-132`). The response
carries the grant, the binding, the attachment, an optional `viewerUrl`,
and an optional `fallbackFrom` list (`src/cli/connection/cloud-session-api.ts:76-81`). Creates are
idempotent with an `Idempotency-Key` header (`src/cli/connection/cloud-session-api.ts:314`) and
use a long timeout, "Long enough for the broker's longest provider allocation"
(`src/cli/connection/cloud-session-api.ts:91-92`).

The site's own FAQ says the simulator "runs on a remote Mac" for iOS, and the CLI is the
normal driver: `agent-device connect cloud --session <name>` then ordinary `agent-device`
commands with the same session name (`llms.txt`, safe loop).

### 2.3 Drive or view it

**Split.**

- **Driving the device is `agent-device`'s job, not a router feature**: "Use the device with
  normal `agent-device` commands and the same `--session <name>`" (`llms.txt`, safe loop).
  `agent-device` is the open-source CLI/MCP/Node API (`gh api repos/callstack/agent-device`).
- **The live view is the vendor's.** "Live view" is a `--needs` token and a per-provider
  capability column on `/providers` ("Watch the device screen live in your browser"). The router
  returns the provider's `viewerUrl` (`src/cli/connection/cloud-session-api.ts:79`). Which
  providers offer it is a vendor property: Revyl has none
  (`website/docs/docs/device-clouds.md:53`), while ADC, Limrun, run.cloud and Expo do (router
  `/providers`).
- Builds are the vendor's too, and are billed by the vendor, not by the router: "Builds run on
  your own account with that provider, not on DeviceRouter credit" (router `/providers`, "What
  these mean" section).

### 2.4 Watch cost

**DeviceRouter's own.**

- A per-session spend cap: `--max-usd` on the CLI, `maxUsdMicros` in the API, enforced by the
  `bounded` session route. "The prompt's `--max-usd 0.50` caps the whole session" (`llms.txt`).
- A duration request: `--max-minutes <n>`, minimum 5 minutes; the cloud service requires at least
  5 (`website/docs/docs/commands.md:3127`; `llms.txt`: "The balance must cover a hold of at
  least 5 minutes at the device's price before a session starts").
- Refusals name the numbers: `budget_exceeded` (HTTP 422) returns `maxUsdMicros` and
  `minimumUsdMicros`; `insufficient_balance` (HTTP 402) returns `requiredUsdMicros`,
  `availableUsdMicros` and `shortfallUsdMicros` (`llms.txt`).
- A team and account view: "Your usage and spend in one place. Every session, minute and dollar
  across providers, in one dashboard for your team" (router home page), with billing at
  `https://router.agent-device.dev/app/billing` (`llms.txt`).

### 2.5 Fail over between vendors

**DeviceRouter's own.** This is the clearest case.

- The site's own words: "If a provider is full or offline, automatic routing tries the next match
  for a new session. Existing sessions stay with their original provider" (router home page,
  "Route around outages").
- The machine-readable spec is stronger: "Automatic routing skips the provider on that platform,
  and a create that names it there gets HTTP 503 `vendor_unavailable` with `reason: "outage"`,
  the `platform` and a `Retry-After` header at once. The router lifts the pause by itself when
  the provider answers again." (`llms.txt`).
- The price order is the router's: "DeviceRouter tries matching providers in order of price per
  minute, lowest first" (`llms.txt`); "We try matching providers from lowest to highest rate"
  (router home page).
- The failover trail is returned to the client: `fallbackFrom` on the create response
  (`src/cli/connection/cloud-session-api.ts:80`), rendered by
  `src/cli/commands/connection-presentation.ts:182-183`.
- Concurrency is also the router's: "The default limit is 10 hosted devices per account,
  including sessions still starting" (router FAQ); "Each account has an overall limit across all
  vendors, 10 by default, and a vendor may also have a per-account limit" (`llms.txt`). When a
  pin blocks failover, "Without `--vendor`, routing first tries the other matching vendors"
  (`llms.txt`, concurrency section).

### 2.6 Wait for capacity

**NOT VERIFIED as a DeviceRouter feature, and the site's own copy points the other way.**
DeviceRouter has no queue and no wait-for-capacity product.

- "Capacity comes from several providers, not one vendor's queue"
  (`website/src/site/content.ts:500`).
- What it does publish is an **advisory** live signal, not a wait: `GET
  {API_BASE}/v1/vendors?availability=live` adds `availability: {state, reason, checkedAt, scope}`
  where `state` is `available`, `unavailable` or `unknown` and `reason` can be
  `sessions_paused`, `vendor_disabled`, `vendor_unconfigured`, `vendor_outage`,
  `broker_capacity` or `capacity_unknown`. "The check applies across the vendor's platforms and
  is advisory. A concurrent request or provider queue can change whether a session starts."
  (`llms.txt`). The CLI exposes it as `--live`; "The signal is advisory: it does not promise
  stock for a device model, and a session request can still fail"
  (`website/docs/docs/commands.md:2929`).
- A live row may also carry `capacity: high | normal | low`, which "is the share of the vendor's
  capacity on that platform still free for every account, never a count. `low` means a session
  may queue or fall back to another vendor." (`llms.txt`). Any queueing there is the **vendor's**
  queue; the fallback to another vendor is the router's.
- The one thing the client does wait for is **account readiness**, not device capacity: a new
  `connect cloud` checks `GET /v1/sessions/readiness` and, if the account is blocked, names
  every blocker at once (unfinished setup, balance below the session minimum, `account_throttled`,
  `concurrency_limit`), prints each with its link, and "checks again every 5 seconds ... for up
  to 30 minutes" (`website/docs/docs/commands.md:2980`). That wait is in the CLI, and it is for
  money and account state, not for a device to free up.
- The site's "#waitlist" anchor is an **access gate**, not a capacity queue: "DeviceRouter is in
  Early Access. A human requests early access at https://router.agent-device.dev/#waitlist.
  Approved people sign in at https://router.agent-device.dev/login." (`llms.txt`).

### 2.7 Summary

| Capability | Whose feature | One-line evidence |
| :--- | :--- | :--- |
| Pick a device type | DeviceRouter's own | `GET /v1/vendors`, `GET /v1/catalog/view`; `connect cloud list` (`llms.txt`, `cloud-catalog.ts:76`) |
| Start a session | DeviceRouter's own | `POST /v1/sessions`, `/v1/sessions/preloaded`, `/v1/sessions/bounded` (`cloud-session-api.ts:85-87`) |
| Drive the device | `agent-device`'s (the CLI over the router's grant) | "Use the device with normal `agent-device` commands" (`llms.txt`) |
| View the device live | The vendor's | "Live view" per-provider column; `viewerUrl` in the create response (`cloud-session-api.ts:79`) |
| Build the app | The vendor's, billed by the vendor | "Builds run on your own account with that provider, not on DeviceRouter credit" (router `/providers`) |
| Watch cost | DeviceRouter's own | `--max-usd`, `--max-minutes`, `budget_exceeded`, `insufficient_balance`, spend dashboard (`llms.txt`) |
| Fail over between vendors | DeviceRouter's own | "If a provider is full or offline, automatic routing tries the next match for a new session" (router home); `fallbackFrom` (`cloud-session-api.ts:80`) |
| Wait for capacity | **NOT VERIFIED**; the router has no queue | "Capacity comes from several providers, not one vendor's queue" (`content.ts:500`); `capacity` signal is advisory (`llms.txt`) |
| Waits for account readiness | `agent-device`'s, over the router's readiness API | "checks again every 5 seconds ... for up to 30 minutes" (`commands.md:2980`) |

## 3. The billing model

The router's own words: "Each session costs the provider's list price per minute, with no
markup, paid from a prepaid balance. Each provider bills per second or per started minute. A
top-up adds a card processing fee as a separate line at checkout." (router FAQ; also
`https://router.agent-device.dev/pricing`: "You pay the provider's rate with no markup", and
`llms.txt`: "Each session costs the provider's list price per minute, with zero markup").

- **Prepaid balance.** One balance shared across providers. "Share one balance across providers",
  "Unused credit never expires" (`/pricing`). "Credits are non-refundable unless the law requires
  a refund or Callstack approves one" (`/pricing`).
- **Metering unit is the provider's.** "Each provider bills per second or per started minute."
  Per-second billing charges 1.5 minutes for a 90-second session ($0.03 at $0.02/min);
  per-started-minute billing rounds the same session up to 2 minutes ($0.04) (`/pricing`). The
  catalog row carries the provider's `billingUnit` and its `usdMicrosPerMinute` and `minMinutes`
  (`llms.txt`; `commands.md:2927`).
- **Minimum hold and release.** "The balance must cover a hold of at least 5 minutes at the
  device's price before a session starts." (`llms.txt`). The hold is not a charge: "a session
  pays only for the time used, rounded to the row's `billingUnit`, and the rest of the hold is
  released" (`llms.txt`). The charge status moves `pending` -> `provisional` -> `final` while
  the provider's own figure settles (`llms.txt`). The quickstart prompt reserves $0.10 for 5
  minutes at $0.02/min and releases the remainder (`/pricing`).
- **Card top-up.** "Add $1.00 to $1,000.00 at a time." The example: $20.91 before tax for $20.00
  of credit plus a $0.91 processing fee, shown separately at checkout (`/pricing`).
- **Allowances and caps.** A per-provider-and-platform monthly allowance, reset each calendar
  month in UTC, applied to billed time first ("You still need enough credit for the hold")
  (`/pricing`). Separately, `account_cap_exceeded`, `key_budget_exceeded`,
  `sponsored_budget_exceeded` and, on a team, `member_budget_exceeded` with `resetsAt`
  (`llms.txt`).
- **Enterprise.** "Run sessions across your team and pay for usage afterward on one monthly
  invoice from Callstack", with an agreed credit limit and payment terms (`/pricing`).
- **Access.** Paid Early Access, business use only, requested through the waitlist form
  (`llms.txt`; router FAQ).
- **Vendor-side charges are not DeviceRouter charges.** Builds run on your own account with that
  provider and are billed by that provider (router `/providers`).

## 4. Adjudication of the disputed names

The map on #185 lists "Expo, Limrun, Run Cloud, Revyl, SSimlock". The operator names "expo,
revyl, limrun, ADC, simlock". Measured against the router's own sources:

| Name | Verdict | What it actually is |
| :--- | :--- | :--- |
| **Expo** | **Confirmed, as a provider**, but the label is incomplete | One of the five cloud providers. Expo's hosted **Expo Simulators** on EAS (`https://docs.expo.dev/eas/simulators/introduction/`). The router labels it "Expo"; the repo calls it "Expo Simulators" (`content.ts:471`). Needs no plugin. |
| **Limrun** | **Confirmed** | One of the five cloud providers. Limrun's serverless iOS/Android simulator service (`https://limrun.com/`). Provider id `limrun`. |
| **Run Cloud** | **Confirmed, with the identity pinned** | One of the five cloud providers. **run.cloud**, the iOS simulator / Android emulator service at `https://run.cloud/`. Built by **Newly** (npm `@run-cloud/agent-device` -> `github.com/newly-app/newly`). Provider id `runcloud`. **Not** Fly.io's product, and **not** the unrelated RunCloud tunnelling service. |
| **Revyl** | **Confirmed** | One of the five cloud providers. Revyl's cloud verification platform (`https://revyl.com/`). Provider id `revyl`. No live viewer inside the router. |
| **SSimlock** | **Wrong - not a vendor name that exists** | A transcription artifact. The router site renders the Simlock logo tile as the letter `S` followed by the label `Simlock`, so a text scrape yields "S"+"Simlock". The string "SSimlock" appears in no source read here. |
| **ADC** | **Confirmed, and the map is missing it** | One of the five cloud providers, and **Callstack's own**: "Cloud Devices" on `platform.callstack.com`, driven by the `adc` CLI (`github.com/callstackincubator/adc`), API at `api.agentdevicecloud.xyz`. Provider id `adc`. **Not** Genymotion's Android Device Cloud - see below. |
| **simlock** | **Confirmed, but it is not a cloud provider** | Callstack's open-source local device pool (`github.com/callstackincubator/simlock`). The router lists it as "Your own pool"; routing never selects it on its own, you name it with `--vendor`, and its sessions cost $0 per minute. |

**The corrected list.** The map's list should read: **Expo (Expo Simulators), Limrun, Run Cloud
(run.cloud), Revyl, ADC** - five cloud providers - plus **Simlock** as the separate
self-hosted-pool option. The map has four of the five right (Expo, Limrun, Run Cloud, Revyl),
omits ADC, and has one name ("SSimlock") that no source uses.

**On the Genymotion hypothesis.** No first-party source read here links ADC to Genymotion. The
`callstack/agent-device` repository contains zero occurrences of "Genymotion" and zero of
"Android Device Cloud" (GitHub code search on the repo). ADC's plugin, CLI, API host and
platform account are all Callstack's. The router's own `/providers` page gives ADC's isolation as
"Each Android session runs in its own Hetzner VM", which is a Callstack-side hosting fact, and
Callstack's platform documents it as the "Device Cloud" product. **Genymotion's Android Device
Cloud is NOT VERIFIED as ADC; the evidence points the other way.**

## 5. What is NOT VERIFIED

- **The expansion of "ADC".** No first-party source read here spells the acronym out. The
  nearest first-party facts are the Callstack product name "Device Cloud"
  (`platform.callstack.com/docs/device-cloud`), the CLI name `adc`
  (`github.com/callstackincubator/adc`), the credential `ADC_API_KEY` / "ADC workspace key", and
  the API host `api.agentdevicecloud.xyz` (`packages/provider-adc/src/client.ts:51`). Whether it
  stands for "Android Device Cloud" or "Agent Device Cloud" is **NOT VERIFIED**; that ADC is
  Callstack's own product is verified.
- **The `--vendor` id for the Expo provider.** The other four ids are in
  `packages/contracts/src/provider-plugin-catalog.ts`; Expo has no plugin entry, so the id the
  router accepts for it is **NOT VERIFIED**.
- **A DeviceRouter capacity queue or wait-for-capacity feature.** Not present in any source.
  See section 2.6.
- **The Genymotion / Android Device Cloud identification of ADC.** No supporting evidence; see
  section 4.
- **Which "RunCloud" the ticket's operator had in mind**, if it was the unrelated tunnelling
  service rather than `run.cloud`. The router's provider is `run.cloud`; the identity of any
  other product the operator might have meant is **NOT VERIFIED**.
- **The exact DeviceRouter server-side routing algorithm.** The router service is closed: the
  public `packages/router` in `callstack/agent-device` contains only the vendor plugin
  registry (`packages/router/src/vendors.ts`), `run-cloud.d.ts` and a test. The price-order and
  failover behaviour is documented in `llms.txt` and on the site, but the implementation is
  **NOT VERIFIED** (not public).
- **Per-provider metered connect times beyond the median** shown on `/providers`; the site shows
  a 7-day median per provider and says "no connect time yet" where it has no data
  (`llms.txt`, router `/providers`).
- **Whether the run.cloud tunnelling service (a different product with a similar name) shares
  ownership with `run.cloud`.** **NOT VERIFIED**; the two are treated as separate here.
