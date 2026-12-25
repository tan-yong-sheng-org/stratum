# TailRemote's device and browser surface

Research ticket #187, child of #185 (Map: the tailnet and the operator surface).

This note answers one question: **what does TailRemote actually require and provide?**
It is evidence for an information-architecture decision about a future stratum web UI.
TailRemote is evidence only. Whether stratum should adopt TailRemote, or any device or
browser product, is explicitly out of scope.

## Sources and method

Primary sources only. The upstream repository is the canonical source for every claim
about TailRemote; Tailscale's own documentation is the source for every claim about
Tailscale.

| What | Where it came from |
| :--- | :--- |
| Upstream repository | `https://github.com/LewisOrton/tailremote` (public, default branch `main`, verified via `gh repo view LewisOrton/tailremote`; homepage `https://tailremote.com`). The URL in the ticket still resolves; no rename or move was found. Cloned read-only at commit `HEAD` of `main` on 2026-12-26. |
| Upstream docs in-repo | `README.md`, `SKILL.md`, `SECURITY.md`, `CHANGELOG.md`, `docs/DEVELOPMENT.md`, `linux/README.md` |
| Upstream release notes | `CHANGELOG.md`, which states at `CHANGELOG.md:4` that each release section is "the single source of truth for GitHub Release notes". The current release at the time of writing is v2.5.0, dated 2026-12-25 (`CHANGELOG.md:6`). |
| Upstream source | `linux/src/host/`, `linux/src/cli/`, `linux/src/panel/`, `linux/src/tr_tailscale.c`, `linux/src/tr_settings.c`, `macos/Sources/TailRemote/`, `windows/host/`, `tailrtc/`, `web/` |
| Vendor docs | Tailscale's own documentation, fetched directly. The older `tailscale.com/kb/<id>` paths now redirect into `tailscale.com/docs/...`; the canonical destinations are cited here: `https://tailscale.com/docs/how-to/set-up-https-certificates` (HTTPS Certificates), `https://tailscale.com/docs/features/tailscale-serve` and `https://tailscale.com/docs/reference/tailscale-cli/serve` (`tailscale serve`), `https://tailscale.com/docs/features/tailscale-funnel` (Funnel), `https://tailscale.com/docs/features/access-control/auth-keys` (auth keys), `https://tailscale.com/docs/features/access-control/acls` (ACLs and grants), `https://tailscale.com/docs/features/magicdns` (MagicDNS), `https://tailscale.com/docs/features/sharing` (node sharing), `https://tailscale.com/pricing` (plan tiers), `https://tailscale.com/docs/reference/tailscale-cli/up` and `https://tailscale.com/docs/reference/tailscale-cli` (CLI reference), `https://tailscale.com/changelog`. |
| Vendor-hosted issue threads | `https://github.com/LewisOrton/tailremote/issues`, cited inline where used. The tracker was read in full (357 issue files fetched); the threads that answer a question the in-repo docs leave open are cited individually below. |

Repository paths below are relative to the upstream repo root. Line numbers refer to
the files as cloned on 2026-12-26.

**A note on quoting.** Upstream `README.md` and `SKILL.md` use typographic punctuation
(an em dash, middle dots, and the `->` arrow in one place). Every quotation in this
note is normalised to plain ASCII. Where a quoted line uses `->`, that is the upstream
text itself and is already ASCII.

---

## 1. What TailRemote is

### 1.1 The host agent

TailRemote is a **remote desktop host**, not a control plane. There is no vendor
account, no cloud service, and no relay server.

- It ships as a single native binary per platform, roughly 0.5 MB: `README.md:71-73`
  lists a 0.50 MB macOS `.dmg`, a 0.53 MB Windows installer, and a ~0.32 MB Linux
  package.
- Three host platforms, three separate implementations: pure AppKit on macOS, pure
  Win32/Direct2D on Windows, and pure C11 on Linux (Wayland). `README.md:140`:
  "pure AppKit and `Network.framework` on macOS, pure Win32/Direct2D and Winsock2 on
  Windows ... and pure C11 Wayland Hub UI, PipeWire audio, Wayland/portal capture &
  input, clipboard, automatic display wake & sleep inhibit, and Wake-on-LAN on Linux".
  No WebView, no FFmpeg, no bundled runtime.
- The host does two jobs at once: it runs an HTTP server that serves the static web
  viewer assets plus a JSON API, and it captures and encodes the local screen and
  streams it to a browser.
- The host's own configuration surface is small and per-machine. `linux/src/host/tr_host.h:11-20`
  defines the whole runtime config struct:

  ```c
  typedef struct {
      uint16_t port;              /* HTTP listen port (0 = ephemeral, default 7442) */
      uint16_t https_port;        /* Tailscale serve HTTPS port (default 7443) */
      const char *web_dir;        /* Path to static web/ assets */
      bool headless;              /* Ensure a headless Hyprland output if no display exists */
      bool direct_mode;           /* Listen on 0.0.0.0 with session token auth instead of Tailscale Serve */
      const char *direct_token;   /* Optional pre-set Direct Network token (auto-generated if NULL) */
      bool no_serve;              /* Skip running `tailscale serve` automatically */
      bool allow_local_offer;     /* Allow /api/offer from 127.0.0.1 (for local testing) */
  } tr_host_config_t;
  ```

  Every field describes **this one host**. None of them names another host.

### 1.2 The HTTP surface the host exposes

The host serves the viewer UI and the JSON API from the same listener. Routes are
registered in `linux/src/host/tr_host_http.c`:

| Route | Line | Purpose |
| :--- | :--- | :--- |
| `POST /api/auth` | 446 | Exchange the Direct Network access code for a session |
| `POST /api/unlock` | 512 | Remote unlock (lock screen / SAS) |
| `GET /api/device` | 518 | Small identity probe used to detect another TailRemote host |
| `GET /api/status` | 523 | Full host status (see below) |
| `GET /api/peers` | 528 | Other TailRemote hosts discovered on the tailnet |
| `POST /api/update/install` | 537 | Trigger the self-update |
| `POST /api/wake` | 542 | Wake-on-LAN relay |
| `POST /api/direct` | 547 | Toggle / read Direct Network settings |
| `POST /api/control-state` | 557 | Read and change the control handoff state |
| `POST /api/offer` | 562 | WebRTC signalling: the browser posts an SDP offer, the host answers |
| `GET/POST /api/displays`, `/api/displays/virtual` | 572 | Enumerate displays, create a virtual display |
| `GET/POST /api/drop-target` | 577 | Drag-and-drop target folders |
| `GET/POST /api/clipboard` | 581 | Clipboard sync |
| `POST /api/files/upload`, `GET /api/files/download` | 585, 592 | File transfer |

`GET /api/status` is the operator-facing snapshot. `linux/src/host/tr_host_status.c:61-91`
writes these fields: `name`, `platform`, `deviceType`, `language`, `url`,
`screenRecording`, `accessibility`, `codecs` (`H265`, `H264`), `sameDevice`,
`localSettings`, `displays`, `connections`, `networkError`, `launchAtLogin`,
`remoteUnlock`, `canUnlock`. It reports **one machine**: its own name, its own displays,
its own active session count.

### 1.3 How it streams

Streaming is a browser-driven WebRTC session, established against the host.

1. The browser loads the viewer from the host's HTTP listener and calls
   `GET /api/status` (`web/index.html:41-43`, `web/api.js:70-78`).
2. The browser builds an SDP offer and posts it to `POST /api/offer`
   (`web/session.js:576`: `const answer = await api('/api/offer', 'POST', request);`).
   The host answers with its own SDP (`linux/src/host/tr_host_offer.c`).
3. Media and the input/clipboard data channel run over **TailRTC**, an in-tree pure
   C11 WebRTC host engine written for this project. `tailrtc/README.md:3`:
   "**TailRTC** is an independent, pure C11 WebRTC host engine created by [the
   TailRemote author] for TailRemote to stream a macOS, Windows, or Omarchy / Arch
   Linux desktop directly to standard browsers (Chrome, Safari, Firefox). It is not a
   general-purpose WebRTC SDK." (The author's name is bracketed out of the quote;
   the same person is credited at `README.md:276` and `SKILL.md:8`.)
4. What TailRTC implements (`tailrtc/README.md:9-14`): SDP BUNDLE, dual-stack IPv4/IPv6
   ICE/STUN, DTLS 1.2 with `use_srtp`, SRTP/SRTCP, RTP/RTCP, and SCTP with RFC 8832
   DCEP for the reliable ordered data channel (up to 262 KiB fragmented messages).
5. What it deliberately does not implement (`tailrtc/README.md:16`):
   "Multi-party SFU/MCU, Simulcast/SVC, TURN relay | Yes | **No** (point-to-point over
   Tailscale / LAN)". There is no relay anywhere in the path.
6. ICE candidates are restricted to Tailscale address space inside the C engine, not
   merely by SDP filtering (`tailrtc/README.md:14`): "Tailscale-only transport
   enforcement | Application-level SDP filtering | **C engine enforced**
   (`100.64.0.0/10`, `::ffff:100.64.0.0/106`, `fd7a:115c:a1e0::/48`)".

**Transport split, verified in source (not assumed).** Two different network paths
carry the session:

- The **web UI and signalling** use `tcp:7443`. `README.md:79`:
  "the web UI uses `tcp:7443`, while WebRTC media uses ephemeral peer-to-peer UDP
  (`udp:*`)".
- The **media** uses ephemeral peer-to-peer UDP. `README.md:79` continues: "Allow both
  from viewer to host so ICE does not stall at `checking`."

The default HTTPS port constant is `7443` (`linux/src/tr_tailscale.h:12`:
`#define TR_TS_DEFAULT_HTTPS_PORT 7443`). The local HTTP listener defaults to `7442`
and the Direct Network port to `7444` (`linux/src/tr_settings.h:13`:
`#define TR_DIRECT_DEFAULT_PORT 7444`).

### 1.4 The two network modes

**Tailscale mode (default).** The host shells out to the local `tailscale` CLI.

- It reads the local node's identity with `tailscale status --json`
  (`linux/src/tr_tailscale.c:207`:
  `const char *argv[] = { ts_bin, "status", "--json", NULL };`) and takes the node's
  `Self.DNSName` and `Self.TailscaleIPs` (`linux/src/tr_tailscale.c:230-238`).
- It then publishes the local HTTP listener to the tailnet by running
  `tailscale serve --bg --https=<https_port> http://127.0.0.1:<local_port>`
  (`linux/src/tr_tailscale.c:325-330`):

  ```c
  snprintf(https_arg, sizeof(https_arg), "--https=%u", (unsigned)https_port);
  snprintf(target_arg, sizeof(target_arg), "http://127.0.0.1:%u", (unsigned)local_port);
  const char *argv[] = { ts_bin, "serve", "--bg", https_arg, target_arg, NULL };
  ```

- The resulting operator URL is `https://<machine>.ts.net:7443`
  (`README.md:77`), or `https://<machine>.ts.net` when the port is 443
  (`linux/src/tr_tailscale.c:241-243`).
- `tr_host_config_t.no_serve` (`linux/src/host/tr_host.h:18`) lets the operator run
  `tailscale serve` themselves instead.

**The transport is tailnet-scoped, not internet-facing.** TailRemote uses Serve, not
Funnel, and the vendor keeps the two apart: Serve is "available only within the
tailnet", Funnel is "available within the tailnet and to the public"
(`https://tailscale.com/docs/features/tailscale-funnel`). The consequence for
TailRemote is that the port it publishes is private: "The same port number cannot be
used for Serve ... and Funnel ... at the same time. If the most recent command to
configure the port was `serve`, then the port will be completely private."
(`https://tailscale.com/docs/features/tailscale-serve`). The URL Serve hands back
carries the tailnet's domain: "DNS names are restricted to your tailnet's domain
name" (`https://tailscale.com/docs/features/tailscale-serve`).

**Funnel is blocked on purpose, not by accident.** The upstream tracker asked
whether the viewer could be published over Funnel so a browser without Tailscale
could reach it. The maintainer's answer: Funnel "puts a host listener within reach
of the public internet. Today the host rejects every Funnel request", and the
feature was closed as out of scope
(`https://github.com/LewisOrton/tailremote/issues/355`). The host therefore keeps
its own check that rejects Funnel traffic on the shared port, and a "separate
listener, the sign-in check and the connection limits" were judged not enough to
close the risk. That is a deliberate, documented security boundary of the product.

**What TailRemote takes from Tailscale, in the maintainer's own words.** On the
question of bundling another peer-to-peer transport, the answer was: "TailRemote
already has a direct LAN/VPN mode without Tailscale, and I rely on Tailscale for
auth, TLS, and NAT traversal so I don't plan to bundle a separate P2P transport"
(`https://github.com/LewisOrton/tailremote/issues/5`). Three dependencies in one
sentence: identity and access, the certificate, and hole punching.

**Port choice is not free.** Serve's HTTPS listener defaults to 443
(`tailscale serve --https=<port>`, where "Default https port to 443." in the
client's `cmd/tailscale/cli/serve_v2.go`), and Funnel is documented as limited to
ports "443, 8443, and 10000" (`https://tailscale.com/docs/features/tailscale-funnel`).
TailRemote deliberately uses 7443
(`linux/src/tr_tailscale.h:12`: `#define TR_TS_DEFAULT_HTTPS_PORT 7443`), which keeps
it off the default port so the operator URL is explicit. Nothing in the vendor docs
restricts which port a certificate may be used on, so a non-default Serve port is
legitimate.

**Direct Network mode (LAN / VPN).** The host skips Tailscale and listens on
`0.0.0.0` with its own token instead (`linux/src/host/tr_host.h:16`). The token is
either a long random token or a **6-character short code**
(`linux/src/host/tr_host.c:66`: `#define TR_SHORT_DIRECT_TOKEN_LEN 6`). The share URL
is `http://<ip>:7444/t/<code>` for the short code, or
`http://<ip>:7444/?token=<token>` for the long token
(`macos/Sources/TailRemote/DirectNetwork.swift:232-237`). The viewer strips the token
from the address bar and converts it to a session cookie
(`web/index.html:36-40`; the Linux host sets
`Set-Cookie: tr_auth=<token>; HttpOnly; SameSite=Lax; Path=/; Max-Age=31536000`
at `linux/src/host/tr_host_http.c:408`).

**This mode is not TLS.** `SECURITY.md:8`: "Serves the web UI, authentication, and
signaling over plain HTTP (no built-in TLS) using a host-generated access token,
per-IP rate limiting, and `HttpOnly`/`SameSite` session cookies, with WebRTC DTLS/SRTP
for media and data."

**The fallback.** If Tailscale is not installed at all, the host enables Direct
Network automatically on all three platforms (`CHANGELOG.md:33`, v2.4.0: "Automatically
enables Direct Network on macOS, Windows, and Linux when Tailscale is not installed,
persists Direct Network session cookies across restarts, and advertises
`_tailremote._tcp` over mDNS for native apps"). That mDNS advertisement is for
TailRemote's own native viewer apps on iOS, Android, and Steam Deck, not for a fleet
of hosts.

---

## 2. Hard requirements

### 2.1 From Tailscale

| Requirement | Source |
| :--- | :--- |
| The `tailscale` CLI must be installed on the host and runnable by the host user. If it is missing, the host reports the literal error `tailscale CLI not found`. | `linux/src/tr_tailscale.c:202`, `linux/src/tr_tailscale.c:321`; the Linux panel surfaces the same string as a distinct UI state (`linux/src/panel/tr_panel_layout.c:591`) |
| The host must already be logged into a tailnet. TailRemote does not create tailnets or nodes; it reads the existing local login. | `linux/src/tr_tailscale.c:207` (`tailscale status --json`); `SKILL.md:12` asks the agent to ask the user for "account login" |
| Tailscale must be in the `Running` backend state. | `linux/src/tr_tailscale.c:226-228`: `out->running = (strcmp(state, "Running") == 0);` |
| HTTPS Certificates must be enabled for the tailnet in the Tailscale admin console. This is not a TailRemote convention; it is the vendor's own prerequisite for the mechanism TailRemote uses. | `README.md:76`: "**Enable HTTPS Certificates** in your [Tailscale Admin Console](https://login.tailscale.com/admin/dns)". The vendor side of that switch: "Under **HTTPS Certificates**, select **Enable HTTPS**" and "Tailscale will automatically request a certificate for this machine on this domain, using Let's Encrypt." (`https://tailscale.com/docs/how-to/set-up-https-certificates`). The same page states the precondition for Serve directly: "Tailscale Serve requires you to enable HTTPS certificates in your tailnet." (`https://tailscale.com/docs/features/tailscale-serve`). The certificate covers the machine's own tailnet DNS name, so the operator URL is `https://<machine>.<tailnet>.ts.net`; enabling it means "your machine names and your tailnet DNS name will be published on a public ledger" (`https://tailscale.com/docs/how-to/set-up-https-certificates`). |
| The certificate and MagicDNS are hard prerequisites, not preferences: without them the host has no device list and shows an explicit error. | The upstream tracker records the exact failure text the host emits when the cert domains are missing: `networkError = Enable MagicDNS and HTTPS Certificates in your Tailscale Admin Console` and an empty "My Devices" list (`https://github.com/LewisOrton/tailremote/issues/140`). The reporter's own setup confirms the pairing: "Connect two desktops to a Headscale network with MagicDNS enabled and no HTTPS certificate domains" produced that error. So the requirement is a tailnet state, not a per-host setting: the host reads `CurrentTailnet.MagicDNSEnabled` and the cert domains of the logged-in node. |
| The certificate's lifetime and renewal are the vendor's, not TailRemote's. | "The certificates provided by Let's Encrypt have a 90 day expiry and require periodic renewal" and the DNS-01 challenge is completed with a `*.ts.net` TXT record (`https://tailscale.com/docs/how-to/set-up-https-certificates`). Note that `*.ts.net` here is a validation TXT record, not a wildcard certificate: no wildcard issuance is documented anywhere in the vendor docs, and the certificate is per-machine FQDN. |
| The viewing device must be able to reach the host on the tailnet: `tcp:7443` for the web UI and signalling, and ephemeral peer-to-peer UDP for the media. | `README.md:79`; `SKILL.md:38`. Serve "lets you route traffic from other devices on your Tailscale network (known as a tailnet) to a local service running on your device" (`https://tailscale.com/docs/features/tailscale-serve`), so the port is a tailnet-internal port, not a public one. The tailnet's default policy permits it: "When you first create your tailnet, the default tailnet policy file enables communication between all devices within the tailnet" (`https://tailscale.com/docs/features/access-control/acls`). |
| The Serve target TailRemote uses is exactly the one the vendor documents as supported: a loopback URL. | `linux/src/tr_tailscale.c:325-330` builds `http://127.0.0.1:<local_port>`. The vendor's Serve reference states the target "can be a port number (for example, `3000`), a partial URL (for example, `localhost:3000`), or a full URL including a path" and, importantly, "Note that only `http://127.0.0.1` is supported for proxies" (`https://tailscale.com/docs/reference/tailscale-cli/serve`). |
| Access control on the served URL is Tailscale's, and TailRemote adds nothing to it. | `https://tailscale.com/docs/features/tailscale-serve`: "access control rules apply to Serve just like any other service. If you have access control rules that restrict access to certain devices or users, those rules will also apply to the services you're sharing with Serve." `SECURITY.md:15` says TailRemote "intentionally does not add per-session approval prompts or secondary account matching on top of Tailscale." |
| No auth key is required by TailRemote itself. `SKILL.md` and `README.md` never mention an auth key; the host assumes an existing, human-logged-in tailnet. | `SKILL.md` (full text, no `authkey` occurrence); `README.md` (no `authkey` occurrence). For contrast, the vendor's unattended-registration mechanism is an auth key passed as `tailscale up --auth-key=<key>`, which "authenticates a device as the user who generated the key" and lets a device "register ... without needing to sign in using a web browser" (`https://tailscale.com/docs/features/access-control/auth-keys`). TailRemote does not use it: it reads an existing login with `tailscale status --json` (`linux/src/tr_tailscale.c:207`). |

### 2.2 From the host machine

| Requirement | Source |
| :--- | :--- |
| macOS 14.0+ on Apple Silicon (macOS 13 via the `.zip` build). Intel Macs have no prebuilt binary. | `README.md:71`; `SKILL.md:11` |
| macOS: Screen Recording and Accessibility permissions granted to the host app. | `README.md:76` (Quick Start step 1) |
| Windows x64, 10 or 11. The installer adds the host to `PATH` and creates the Windows Firewall rule. | `README.md:72`; `SKILL.md:23` |
| Linux: **Wayland only**. X11 sessions are not supported. | `linux/README.md:44-46`; `SKILL.md:11` |
| Linux: PipeWire, `xdg-desktop-portal` (a one-time GNOME/KDE approval prompt), `wl-clipboard`, and a systemd user service (`tailremote-host.service`). | `linux/README.md:46-47`; `docs/DEVELOPMENT.md:28-36`; `SKILL.md:24` |
| The Linux host firewall is deliberately left untouched by the installer. | `SKILL.md:24` |
| On Windows, Remote Unlock needs Tailscale Unattended Mode (`tailscale set --unattended`) so the node is online before Windows login. | `SKILL.md:32` |
| The host needs an actual display, or a virtual one: `Displays` must be non-zero, or the operator adds a HiDPI virtual display on headless macOS / uses `--headless` on Hyprland or Sway. | `SKILL.md:26` |

---

## 3. The device view

"The device view" is the **native window the host draws on the device itself**. It is
TailRemote's operator console. It is a local UI on the machine being controlled, not a
remote page.

### 3.1 What it is

- macOS and Windows: "Opens as a frameless desktop app window on macOS and Windows"
  (`README.md:141`).
- Linux: "a native Wayland Hub UI on Linux" (`README.md:141`), implemented in
  `linux/src/panel/` (`tr_panel_draw.c`, `tr_panel_events.c`, `tr_panel_layout.c`,
  `tr_panel_state.c`, and peers at `tr_panel_peers.c`, `tr_panel_peer_actions.c`).
- macOS equivalent: `macos/Sources/TailRemote/UI/MainWindow.swift`,
  `MainWindowComponents.swift`, `MainWindowController.swift`, and the state model
  `macos/Sources/TailRemote/UI/HubViewModel.swift`.

### 3.2 What the operator sees there

`macos/Sources/TailRemote/UI/HubViewModel.swift:4-45` defines the whole `HubState`:

```swift
struct HubState: Equatable {
    let languageCode: String
    let deviceName: String
    let remoteURL: String?
    let networkError: String?
    let displayError: String?
    let screenRecording: Bool
    let accessibility: Bool
    let launchAtLogin: Bool
    let lockScreenAccess: Bool
    let connections: Int
    let peers: [DesktopPeer]
    ...
    let directEnabled: Bool
    let directPort: UInt16
    let directToken: String
    let directInterfaces: [DirectNetworkInterface]
    ...
    let appVersion: String
}
```

In plain terms, the device window shows:

- The device name and the **remote URL** plus a QR code encoding it
  (`SKILL.md:29`: "Open the desktop window ... so the user sees the QR code, status,
  and built-in `Grant` / `Open Console` buttons").
- Permission state: Screen Recording, Accessibility, lock-screen access.
- Network state, including the Tailscale error string if the tailnet is not ready.
- **A peer list.** `HubState.peers` holds `DesktopPeer` entries. This list is
  *discovered*, not configured - see section 6.
- Direct Network state: enabled flag, port, token, and the local interfaces it can be
  reached on.
- Version and update state.
- Buttons: `Grant` (screen recording permission prompt, `macos/.../MainWindowComponents.swift:324,346`)
  and `Open Console` (`macos/.../AppLanguageStrings.swift:74`).

### 3.3 What it exposes

The device window is a **view of one machine**. It exposes that machine's own status,
its own permissions, its own URL, and the peers it can see. It exposes no fleet
object, no membership list, and no cross-host policy.

The peer list it shows has concrete, documented limits, which matter for anyone
comparing it to a fleet view:

- It is a **live sweep, not a cache with a contract**. On macOS the tracker records
  that the Hub window probes online tailnet peers on `/api/device` over TCP 7443
  roughly every eight seconds, and the maintainer confirmed that this is by design:
  "The 8-second probe only runs while the main window is open and stops completely
  once you close it" (issue #204, closed,
  `https://github.com/LewisOrton/tailremote/issues/204`). On Linux the sweep is
  request-driven instead: the host holds a worker thread that waits for a refresh
  request and sweeps on demand (`linux/src/host/tr_host_peers.c:207-228`).
- It is **bounded, but the bound is applied after filtering**. `linux/src/tr_tailscale.h:11`
  defines `TR_DISCOVERY_MAX_PEERS 64`, and the sweep keeps at most 64 result rows
  (`linux/src/host/tr_host_peers.c:119`, `linux/src/host/tr_host_peers.c:338`). The
  status parser itself stores every peer `tailscale status --json` reports
  (`linux/src/tr_tailscale.c:262-295`), and Mullvad exit nodes and non-desktop
  operating systems are skipped before anything is probed
  (`linux/src/host/tr_host_peers.c:85`, `linux/src/panel/tr_panel_peers.c:73`).
  That ordering is the fix for issue #243 ("Shipped in v2.5.0",
  `https://github.com/LewisOrton/tailremote/issues/243`), where the reporter
  described the old behaviour as: "Mullvad nodes therefore take up most of the 64
  slots, and real devices further down the list are never probed". A tailnet with
  more than 64 real desktop peers would still show only the first 64.
- It shows **no name of your choosing**. The maintainer, asked for custom device
  names, chose not to add a rename UI: "keep the OS computer name by default (so
  Mac/Unicode names stay clean), and automatically show the Tailscale machine name
  whenever a device has been renamed in Tailscale"
  (`https://github.com/LewisOrton/tailremote/issues/173`). The name in the list is
  therefore whatever Tailscale says it is, and there is no alias field.

### 3.4 How it is reached

Three ways, all local to the device:

1. Launch the app (`open -a TailRemote`, `TailRemote.exe`, or `tailremote` with no
   arguments, per `SKILL.md:29` and `CHANGELOG.md:163`).
2. On Linux, `tailremote panel` opens the Wayland Hub UI
   (`linux/src/main.c:701`).
3. The agent-facing CLI, which the `SKILL.md` uses instead of clicking:
   `tailremote start` (Linux: `tailremote up`), `tailremote status`,
   `tailremote wake <peer|mac>`, `tailremote direct`, `tailremote update`,
   `tailremote stop`. Command dispatch is `linux/src/main.c:675-710`; the macOS and
   Windows equivalents live in `macos/Sources/TailRemote/CLI.swift` and
   `windows/host/cli/Cli.cpp`.

`tailremote status` prints plain-text `Key: Value` output that expands version,
displays, active sessions, and tailnet peers (`CHANGELOG.md:163`). The CLI is the
machine-readable-ish surface, and it is the one the shipped skill uses.

---

## 4. The browser view

"The browser view" is the **remote-desktop viewer web app that the host serves**. It is
the thing a human uses to actually see and control the device.

### 4.1 What it is

A static single-page app in `web/` (`index.html`, `app.js`, `session.js`, `input.js`,
`transfer.js`, `panels.js`, `overlay.js`, `codec.js`, `rtc-stats.js`, and more),
served by the host's own HTTP listener. It is not a hosted app and not a vendor
product: `README.md:77` - "no TailRemote viewer app needed".

When the host opens it for the user, it opens Chromium in `--app=` mode, that is, a
chrome-less window rather than a tab in an ordinary browser session
(`SKILL.md:37`: "TailRemote opens Chromium in `--app=` mode"). The same line is a
troubleshooting hint about the viewer's fragility as a *user* surface: browser
extensions can intercept keys before the page sees them, so the skill tells the agent
to test in Incognito or a clean profile first.

### 4.2 What the operator sees there

From the viewer's own i18n key list (`web/i18n.js`), the browser view offers:

- **Connection**: connect, connecting, reconnect, cancel; an access-code prompt for
  Direct Network (`conn.authPrompt`, `conn.authPlaceholder`, `conn.badToken`); no
  display connected (`conn.noDisplay`); no WebRTC support (`conn.noWebRTC`); missing
  screen permission (`conn.needScreenPerm`); locked session (`conn.sessionLocked`);
  another tab already connected (`conn.activeOtherTab`).
- **Direction / control handoff**: `conn.switchDirection`, `conn.reverseControl`
  ("{name} is controlling this device. Switching will disconnect its remote desktop
  sessions with this device."), `conn.sameDevice`.
- **Displays and virtual displays**: `toolbar.display`, `panel.displays`,
  `conn.addVirtual`, `panel.addVirtualTitle`, `panel.removeVirtual`, plus a
  display-match feature (`mode.match`, `mode.matchedSize`, `mode.useVirtual`,
  `mode.restore`).
- **Stream controls**: `Maxxing` and `Data Saver` modes (`panel.streamMode`,
  `panel.streamModeDesc`), HDR, scale, fit, data saver, swap Ctrl/Cmd.
- **Input**: mouse and keyboard controls, special keys, soft keyboard, touch.
- **Transfer**: file upload/download, clipboard sync, drag-and-drop target folders.
- **Diagnostics**: ICE state and decoder diagnostics (`conn.diagIce`, `conn.diagDecode`),
  stats HUD, and a **"Copy for AI"** button that puts a redacted diagnostic bundle on
  the clipboard (`web/i18n.js:53`, `web/overlay.js:575,665,677`).
- **Wake-on-LAN**: an "Offline devices on this LAN" section with per-device wake
  (`web/i18n.js:122`, `web/panel-stream.js:172-185`).
- **Remote unlock**: `sas.requiresUnlock` for lock-screen / SAS control.

### 4.3 What it exposes

The browser view exposes **one session against one device**, plus the LAN devices that
device can wake. It does not enumerate other TailRemote hosts as a list to connect to.

That is verifiable from the viewer source: the only API endpoints the web app calls
are `/api/auth`, `/api/clipboard`, `/api/displays` (and `/api/displays/virtual/mode`),
`/api/offer`, `/api/sessions/`, `/api/status`, `/api/unlock`, `/api/update/install`,
`/api/wake`, and `/api/files/upload` (`web/api.js`, `web/session.js`). The
`/api/peers` endpoint exists on the host but the viewer never calls it. The
"Offline devices on this LAN" section the viewer does show is the Wake-on-LAN cache
(`web/panel-stream.js:172-185`; the host fills `wakeablePeers` from
`tr_wol_cache_load_alloc`, `linux/src/host/tr_host_status.c:188-248`), not a list of
TailRemote hosts to connect to.

### 4.4 How it is reached

- **Tailscale mode**: `https://<your-machine>.ts.net:7443` (`README.md:77`), or by
  scanning the QR code shown in the device window. The viewing device must have
  tailnet access (`README.md:77`).
- **Direct Network mode**: `http://<ip>:7444/t/<code>` or
  `http://<ip>:7444/?token=<token>` (`macos/Sources/TailRemote/DirectNetwork.swift:232-237`).
- The Linux Hub UI can also launch a local browser pointed at the viewer. That is
  only a convenience launcher: `linux/src/panel/tr_panel_browser.h` models a browser
  choice as `TR_PANEL_BROWSER_NATIVE` or `TR_PANEL_BROWSER_FLATPAK`, used to decide
  which local browser binary to open.

**Reaching it is not the same as being allowed to use it.** The host validates the
request's origin against its own notion of the requester's host, and that check is
strict. The upstream tracker documents the Direct Network listener as plain HTTP
only (`windows/host/HostAuth.cpp:222`: `const bool isHTTPS = false;`; no TLS code
in `linux/src/host/`), and states that "the expected `Origin` is hard-coded to
`http://` + Host on all three hosts, so non-GET requests coming from an `https://`
page are rejected unless the proxy rewrites the `Origin` header"
(`https://github.com/LewisOrton/tailremote/issues/61`). Someone who put the viewer
behind Nginx Proxy Manager with a Let's Encrypt certificate had to "rewrite the
Origin header from HTTPS to HTTP to satisfy TailRemote's origin validation"
(`https://github.com/LewisOrton/tailremote/issues/103`). There is a related family
of 403s that are TailRemote's own same-origin and host checks rather than anything
to do with certificates: `{"error":"Private same-origin connection required"}`
(`https://github.com/LewisOrton/tailremote/issues/11`) and `Unknown host`
(`https://github.com/LewisOrton/tailremote/issues/145`,
`https://github.com/LewisOrton/tailremote/issues/188`).

**A stratum surface that fronts a device view inherits this.** Any layer that
terminates TLS in front of the host has to reproduce the origin the host expects,
or rewrite it. That is a constraint on the surface's shape, not an implementation
detail of TailRemote.

### 4.5 How it differs from an agent-side browser control

This is the distinction the ticket asks for, and it is a real one.

| | TailRemote's browser view | An agent-side browser control |
| :--- | :--- | :--- |
| Who drives it | A human operator, or a human-directed agent acting on a human's behalf | The agent itself, through a tool call |
| What it is | A remote-desktop view of a physical device's screen and input surface | A headless or sandboxed browser the agent controls, typically to scrape or automate a web page |
| Who owns the browser process | The operator's own browser, on the operator's own device | The agent's browser, under the agent's control |
| What the agent is given | A URL, a QR code, and an access code - all handed to a human | A tool that returns page content, DOM, screenshots, and console output to the agent |
| What the shipped skill says | Nothing. `SKILL.md` never drives the browser; it installs the host and hands the URL to the user | N/A |
| Transport | The agent-facing skill's transport is the CLI and the host's JSON API (`tailremote status`, `tailremote --help`) | Agent tool calls |

The decisive evidence is what the shipped skill does *not* contain. `SKILL.md` has no
step in which an agent opens the viewer, injects input, reads a DOM, or takes a
screenshot. Its "Handoff" step is explicitly to the human: "Open the desktop window ...
so the user sees the QR code, status, and built-in `Grant` / `Open Console` buttons.
Share the URL/QR and explain viewer requirements: viewers need **no TailRemote app**
(just a browser on the same LAN/VPN, or Tailscale signed into the same account)"
(`SKILL.md:29-30`).

So TailRemote's browser view is a **human-operated remote control surface for a
physical device**. An agent-side browser control is a **tool the agent calls**. The
two are not interchangeable, and TailRemote does not ship the latter.

---

## 5. What the agent-facing SKILL.md tells an agent

`SKILL.md` at the repository root is a Claude-style skill: YAML frontmatter with
`name: tailremote` and the description "Autonomously install, configure networking,
start, inspect, and troubleshoot TailRemote remote desktop host via CLI."
(`SKILL.md:1-4`). It is a **host-management playbook**, and its target is the machine
the agent is already running on.

### Principles (`SKILL.md:10-13`)

- Reply in the user's language. Detect OS, CPU architecture, and Linux display server
  first; fail fast only on truly unsupported environments (X11-only Linux, 32-bit).
- "Be fully agentic: Install, configure, verify, and troubleshoot autonomously. Ask
  the user only for account login, OS permission/UAC prompts, network choice, or
  system network changes."
- "ELI5 when needed: Explain in one sentence that TailRemote has no relay server, so
  access outside Wi-Fi uses a free private 'virtual LAN cable'."

### Section 1, Network Choice (`SKILL.md:15-18`)

- "Reuse any active VPN/mesh (Tailscale -> Tailscale mode; others -> Direct Network)."
- "Otherwise, **ask the user to choose**: (1) **Local LAN only** (Direct Network, no
  VPN) or (2) **Remote access via Tailscale** (free personal tier, automatic HTTPS)."
- Configure the host and remind the user to join their viewing device to the same
  network.

### Section 2, Install and Configure (`SKILL.md:20-26`)

- Inspect live release assets and `SHA256SUMS.txt` at
  `https://api.github.com/repos/LewisOrton/tailremote/releases/latest`; verify SHA256
  and the OS signature (`codesign --verify` on macOS, `Get-AuthenticodeSignature` on
  Windows) before installing; "abort immediately if verification fails".
- Platform-specific install steps, including `systemctl --user enable --now
  tailremote-host.service` on Linux, and the note that the Linux host firewall is left
  untouched.
- "Discover commands via `tailremote --help` and read plain-text `Key: Value` output;
  **never hand-edit `settings.json`**" (`SKILL.md:25`).
- "Start host, enable `direct` mode if not using Tailscale, add a HiDPI virtual
  display on headless macOS if `Displays` is `0` (or `--headless` on Hyprland/Sway),
  and verify `tailremote status`" (`SKILL.md:26`).

### Section 3, Handoff (`SKILL.md:28-33`)

- Open the desktop window so the user sees the QR code, status, and the `Grant` /
  `Open Console` buttons.
- Share the URL/QR and explain that viewers need no TailRemote app.
- Note that launch-at-login is automatic; stream modes are `Maxxing` and `Data Saver`;
  optional Remote Unlock enables Lock Screen / UAC control.
- On Windows, always offer to enable Tailscale Unattended Mode
  (`tailscale set --unattended`) together with Remote Unlock.
- Optionally, on a fresh first-time install only, ask once whether the user wants the
  upstream repo starred, and never star automatically (`SKILL.md:33`). This is the one
  place the skill asks the agent to act on the user's GitHub account, and it is worth
  noting that the skill spells out the exact call it may run
  (`gh api -X PUT /user/starred/LewisOrton/tailremote`).

### Section 4, Troubleshooting (`SKILL.md:35-45`)

- "**Page loads but ICE stalls at `checking`**: Web UI uses `tcp:7443`, while WebRTC
  media uses ephemeral UDP (`udp:*`). Check restrictive Tailscale ACLs/grants or host
  firewalls" (`SKILL.md:38`).
- The skill also tells the agent to search the upstream issue tracker before
  escalating.

### Section 5, Escalating Suspected Code Bugs (`SKILL.md:47-51`)

- "**Ask before reading source**: Offer (a) read-only static inspection of
  `https://github.com/LewisOrton/tailremote` via GitHub API to pinpoint the suspected
  location, or (b) file the redacted report immediately. **Never** clone, build, or
  write/attach code patches or PRs (clean-room repo; external PRs auto-close)."
  (`SKILL.md:49`)
- "**Redact everything sensitive**: Replace all IPs, Tailnet DNS names, emails, and
  Direct `?token=` values with `<redacted>`" (`SKILL.md:50`).

**Two things the skill does not do.** It never drives the viewer in a browser, and it
never manages more than the one host it is installed on. There is no step that adds a
second machine to a list, no credential to mint for a fleet, and no membership to
assign.

---

## 6. What TailRemote does NOT model

This is the point of the ticket, so the claims are stated concretely and each is
backed by a source.

### 6.1 No fleet

There is no fleet object anywhere in the product. A grep across the upstream source
for `fleet`, `inventory`, `managed_hosts`, `servers.json`, `hosts.yaml`, and
`fleet.yaml` returns nothing.

The maintainer says so directly. Asked for "Enterprise authentication, user
consent, session visibility, and a centralized console", the answer was:
"Enterprise IT and helpdesk management features are outside the scope of
TailRemote, which stays focused on minimal personal remote access"
(`https://github.com/LewisOrton/tailremote/issues/227`). The same thread records
the proposed reference point the requester had in mind, and it is the thing
TailRemote does not have: "one web console from which administrators can manage and
access multiple computers" (quoting MeshCentral in the same thread).

The product surface agrees with the maintainer. Two long-open tracker requests are
for **adding a host to the device list by hand**, and neither is answered with a
shipped feature:

- "I'd like to avoid adding Tailscale as I already have a proper Wireguard network
  setup, so is it possible to add a devices manually for Direct Network mode?"
  (`https://github.com/LewisOrton/tailremote/issues/96`). The maintainer:
  "I actually have a much cleaner solution planned for this in a future major
  release rather than manual host entry. I'll keep this open until it ships!"
- LAN peer discovery so that "Direct-mode machines never appear" in My Devices
  (`https://github.com/LewisOrton/tailremote/issues/208`). The maintainer: "I
  actually have a much cleaner plan for this already on my roadmap, so I'll keep
  this open until it ships."

So the "no fleet" claim is not merely an absence nobody noticed. Declaring a set of
hosts was requested at least twice, deliberately deferred, and the device list is
specified to contain only what tailnet discovery returns.

What exists instead is **peer discovery**, and it is worth being exact about because
it is the closest TailRemote comes to a device list:

- The host enumerates its own tailnet peers with `tailscale status --json`
  (`linux/src/tr_tailscale.c:207`).
- It filters them to online desktop-OS nodes
  (`linux/src/host/tr_host_peers.c:37-46,85`): `is_desktop_os()` accepts
  `macos`/`windows`/`linux` only, and the sweep skips peers that are offline or are
  Mullvad exit nodes.
- It then probes each survivor concurrently, 16 at a time with a 2.2 s timeout
  (`linux/src/host/tr_host_peers.c:92-112`), at
  `https://<peer-dns-or-ip>:7443/api/device` - that is, it asks each peer "are you a
  TailRemote host?" (`linux/src/host/tr_host_peers.c:92`):

  ```c
  snprintf(m->probe_url, sizeof(m->probe_url), "https://%s:%u/api/device",
           target, (unsigned)TR_TS_DEFAULT_HTTPS_PORT);
  ```

- The resulting rows carry `id`, `name`, `dns`, `os`, `url`, `deviceType`,
  `available`, `canWake`, `viewing`, `mac`, `broadcast`, `subnet`, `latencyMs`,
  `networkPath`, `lastSeen` (`linux/src/host/tr_host_peers.c:14-30`).

This is not a Linux-only quirk: the same probe-and-list shape is implemented on the
other two platforms. macOS probes `api/device` on each candidate URL
(`macos/Sources/TailRemote/PeerDiscovery.swift:55-56,476`) and builds the peer URL as
`https://<dns>:<TSAccess.remotePort>` (`macos/Sources/TailRemote/PeerDiscovery.swift:510`).
Windows connects to port 7443 and requests `/api/device`
(`windows/host/Peer.cpp:82-85`) and sets the peer URL to `https://<dns>:7443`
(`windows/host/Peer.cpp:97`).

So the peer list is a **runtime, opportunistic view of whoever else happens to be on
the same tailnet**. It is:

- **Not declared.** It is rebuilt from the local Tailscale client on every sweep. It
  is not read from any TailRemote file.
- **Not stable.** A peer appears or disappears as the tailnet changes. There is no
  "desired state".
- **Not a fleet.** A fleet has declared membership, a shared identity, and a
  controller that owns the set. TailRemote has none of the three. Each host is
  autonomous, identical, and interchangeable; no host knows it is "the" fleet
  controller.
- **Symmetric.** Every host discovers every other host. There is no manager/agent
  relationship.

The addresses in that list work without any registration step because Tailscale
supplies them: MagicDNS gives every tailnet device a fully qualified name of
`<machine>.<tailnet>.ts.net`, and "any device signed in to your network can access
other devices by using their machine name"
(`https://tailscale.com/docs/features/magicdns`). The tailnet's default policy is
permissive enough to allow it: "the default tailnet policy file enables
communication between all devices within the tailnet"
(`https://tailscale.com/docs/features/access-control/acls`). TailRemote adds no
membership check of its own on top of that; `SECURITY.md:15` says it
"intentionally does not add per-session approval prompts or secondary account
matching on top of Tailscale."

### 6.2 No fleet-scoped key

There is no TailRemote credential at all, let alone one scoped to a set of hosts.

- `SECURITY.md:7`: "... with no third-party relay servers and **no TailRemote
  account**."
- `README.md:100` (comparison table): "**No account / paywall** | **Yes** (AGPL-3.0,
  P2P)".

The only credentials in play are:

| Credential | Scope | Lifetime | Source |
| :--- | :--- | :--- | :--- |
| The Tailnet node identity | One machine, one tailnet | As long as the local `tailscale` login | Inherited from the local `tailscale` client; TailRemote never creates it |
| The Tailscale ACL / grant policy | The whole tailnet | Managed in the Tailscale admin console, outside TailRemote | `SECURITY.md:15` |
| The Direct Network access code | One host, one LAN | Host-generated, rotatable | `linux/src/host/tr_host.c:66`, `macos/Sources/TailRemote/DirectNetwork.swift:232-237` |

A fleet-scoped key would be a credential that many hosts accept and that a
controller could revoke centrally. TailRemote has nothing of that shape. Access is
governed entirely by the tailnet's own membership and ACLs.

**This is a decision, not an omission.** Six separate upstream threads asked for a
custom per-host key, password, or second factor, and the maintainer closed them all
as not planned, each time pointing at Tailscale ACLs and node sharing instead:

- Issue #80 ("Support custom authentication key / password"), closed as not planned:
  "Direct Network already persists its host-generated code across restarts, and I'd
  rather avoid weak user-chosen passwords or extra auth complexity"
  (`https://github.com/LewisOrton/tailremote/issues/80`).
- Issue #131 ("add custom password function"), closed as a duplicate of #80:
  "I do not plan to add custom passwords since generated access tokens and Tailscale
  auth (including Tailscale ACLs and node sharing for per-user access control) are
  much safer and simpler"
  (`https://github.com/LewisOrton/tailremote/issues/131`).
- Issue #280, closed the same way, and the thread states the credential model
  outright: "TailRemote uses generated Direct Network tokens (persisted in
  settings.json, and Linux also accepts --token) alongside Tailscale ACLs and node
  sharing rather than custom passwords or manual access-control schemes"
  (`https://github.com/LewisOrton/tailremote/issues/280`).
- Issue #291 and issue #302 were closed as duplicates of #80, both repeating that
  Direct Network uses the generated persistent access code and Tailscale mode relies
  on ACLs and node sharing
  (`https://github.com/LewisOrton/tailremote/issues/291`,
  `https://github.com/LewisOrton/tailremote/issues/302`).
- Issue #142 asked for optional TOTP for shared computers in Direct Network mode,
  and was closed with: "I still won't add TOTP or one-time password flows here, as
  they make the experience clunky"
  (`https://github.com/LewisOrton/tailremote/issues/142`).

The consequence for stratum is worth stating plainly: the closest thing TailRemote
has to a scoped credential is a Tailscale ACL or grant rule, and that lives in the
Tailscale admin console, not in any TailRemote file. There is nothing on the
TailRemote side for a stratum surface to read, display, or revoke.

### 6.3 No membership

Membership is delegated to Tailscale and is explicitly not modelled by TailRemote.

`SECURITY.md:15` states this as a design boundary, not an oversight:

> **Tailnet peer trust**: In Tailscale mode, access control is delegated to Tailscale
> ACLs and node sharing. TailRemote is designed for unattended access and
> intentionally does not add per-session approval prompts or secondary account
> matching on top of Tailscale.

Concretely, TailRemote has no concept of:

- a user, a user account, or a session identity beyond the transport peer address;
- roles or permissions (viewer vs controller vs admin);
- a per-user allowlist for who may connect;
- approval prompts or consent gates at connect time.

The single control-flow gesture in the direction of access management is a **control
handoff** between viewers of one host, not a membership model: `GET/POST
/api/control-state` (`linux/src/host/tr_host_http.c:557`) and the viewer's
`conn.reverseControl` message ("{name} is controlling this device. Switching will
disconnect its remote desktop sessions with this device."). That arbitrates between
two viewers of the *same* device. It says nothing about who is allowed to reach the
device at all.

### 6.4 Nothing a config could express

TailRemote's entire persisted state is one per-host JSON file.

- macOS: `~/Library/Application Support/TailRemote/settings.json`
  (`docs/DEVELOPMENT.md:19`; the path is built in
  `macos/Sources/TailRemote/DirectNetwork.swift:411`).
- The keys are: `directNetwork` (with `enabled`, `port`, `token`),
  `skippedUpdateVersion`, the Wake-on-LAN `wolPeers` cache, and `shareTab`
  (`linux/src/tr_settings.c:265-302`, `macos/Sources/TailRemote/DirectNetwork.swift:419-449`,
  `macos/Sources/TailRemote/WakeOnLAN.swift:396-409`).

Every one of those describes **this host's own behaviour**. Not one of them names
another host, a group of hosts, a credential to use against another host, or a policy
for who may connect.

And the shipped skill tells agents not to write there anyway: "Discover commands via
`tailremote --help` and read plain-text `Key: Value` output; **never hand-edit
`settings.json`**" (`SKILL.md:25`). The CLI is the intended configuration surface:
`tailremote direct`, `tailremote update`, `tailremote wake` (`linux/src/main.c:692-698`).

There is no fleet-scoped configuration file, because there is no fleet.

### 6.5 The summary line

One host. One operator. One tailnet identity, borrowed from Tailscale. Other hosts are
seen, not declared. Authority lives in the Tailscale admin console, not in
TailRemote.

---

## 7. What a stratum surface would have to show

If stratum wanted to expose a device or a browser, TailRemote's shape sets the
minimum bar. This is a statement about what a surface would have to show, not a
recommendation to build it.

**Per device, a stratum surface would have to show:**

1. **Identity and reachability**: the device name, the platform and device type, and
   the URL that reaches it. TailRemote's analogue is `HubState.deviceName` /
   `HubState.remoteURL` plus the QR code, and `/api/status`'s `name`, `platform`,
   `deviceType`, `url` (`linux/src/host/tr_host_status.c:61-65`).
2. **Whether the device is usable right now**: permission state (screen recording,
   accessibility, lock-screen), display count, active session count, and the network
   error if the tailnet is not ready. TailRemote shows these in the device window and
   in `/api/status` (`linux/src/host/tr_host_status.c:66-91`).
3. **The session, not just the device**: who is connected, on what codec, at what
   ICE state. TailRemote tracks a single controller per device with a handoff
   (`/api/control-state`).
4. **The credentials that actually gate access**, and where they live. TailRemote's
   answer is "they live in Tailscale" (`SECURITY.md:15`). A stratum surface that
   wanted fleet-scoped credentials would have to state where they live too, because
   a device that inherits its authority from an external system cannot show
   membership it does not have.
5. **Whether a listed device is a declared member or merely a discovered
   neighbour.** TailRemote's peer list is rebuilt from `tailscale status --json`
   and cannot be edited by hand. The two upstream requests to add a host manually
   are still open, and both point at a different mechanism rather than manual
   entry: "I actually have a much cleaner solution planned for this in a future
   major release rather than manual host entry" (issue #96,
   `https://github.com/LewisOrton/tailremote/issues/96`) and "I actually have a
   much cleaner plan for this already on my roadmap" (issue #208,
   `https://github.com/LewisOrton/tailremote/issues/208`). A stratum surface backed
   by a config file can declare membership, but then it owns the credential that
   admits a device, which TailRemote's does not.

**For the browser view specifically, a stratum surface would have to distinguish two
things that TailRemote keeps apart and the ticket explicitly asks about:**

- a **browser a human drives** to see and control a device (TailRemote's viewer,
  reached by URL or QR, authenticated by the tailnet or by a short access code); and
- a **browser an agent drives with a tool**, which TailRemote does not have at all.

If a stratum surface showed only a "browser" tile without saying which of the two it
is, an operator would not know whether they are looking at a remote screen they can
type into, or at a tool the agent can call. TailRemote avoids the ambiguity by only
shipping the first.

**And the honest gap.** TailRemote's UI shows a *device list*, but that list is
discovered from the tailnet, not declared. A stratum surface that shows a fleet would
be showing something TailRemote does not have: a declared set of hosts with
identities, membership, and a credential scope. Porting TailRemote's device view
shape into stratum would import the presentation without the model, and the missing
model is exactly what stratum's config would have to supply.

**Where authority lives, stated as a single fact.** In TailRemote, authority lives in
the Tailscale admin console: HTTPS Certificates, MagicDNS, ACLs and node sharing, and
the tailnet's node list are all configured there, and the host's own error message
when that is missing is "Enable MagicDNS and HTTPS Certificates in your Tailscale
Admin Console". Every "device" in the Hub UI is a node in that tailnet, and
retiring a device means retiring the node. A stratum surface has to make the same
choice explicitly: either it owns the membership model in its own config and
therefore owns the credential that admits a device, or it defers to an external
identity system and is honest that the list it renders is a read-only view of
someone else's data. TailRemote is the second case, and it declines to pretend
otherwise.

---

## 8. Caveats and open questions

- **The repository URL in the ticket is current.** `https://github.com/LewisOrton/tailremote`
  resolves and is the canonical repo; no redirect, fork rename, or move was found.
  The upstream skill points at the same tracker (`SKILL.md:49,51`,
  `README.md:248`), so there is no second repo in play.
- **Line numbers are for `main` as of 2026-12-26** and will drift. The symbol names
  are given alongside the line numbers so the claims can be re-checked.
- **Upstream issue states are as of 2026-12-26.** Twenty upstream issues are cited
  by number and URL. The custom-credential family (#80, #131, #142, #280, #291,
  #302) is closed as not planned, which is the point being made: the maintainer has
  declined those on purpose, not overlooked them. Two of the cited issues are still
  open and are the ones that could still change: #96 and #208, both asking for a
  host to be added to the device list by hand, where the maintainer says a different
  mechanism is on the roadmap. #140, the report that captures the exact host error
  when HTTPS Certificates are missing, is also still open. Everything else cited is
  closed.
- **Tailscale behaviour claims are cited to Tailscale's documentation**, not to
  TailRemote's description of Tailscale, wherever the two could disagree.
- **`tailscale serve` and HTTPS Certificates.** The upstream requirement is stated at
  `README.md:76` ("Enable HTTPS Certificates in your Tailscale Admin Console"). The
  Tailscale-side detail is in section 2.1, cited to
  `https://tailscale.com/docs/how-to/set-up-https-certificates` and
  `https://tailscale.com/docs/features/tailscale-serve`.
- **NOT VERIFIED: the plan tier for HTTPS Certificates and for `tailscale serve`.**
  No primary source states one. The HTTPS how-to page gives only two prerequisites
  (MagicDNS enabled, "Enable HTTPS") and never mentions Personal versus Premium.
  `https://tailscale.com/pricing` lists neither HTTPS Certificates nor Serve in any
  tier row (Personal $0 with up to 6 users, Standard $8/user/month, Premium
  $18/user/month, Enterprise custom). Other features *are* explicitly tiered, which
  shows the absence is a gap rather than an implicit "all plans": "Tailscale Funnel
  is available for all plans" (`https://tailscale.com/docs/features/tailscale-funnel`),
  "Auth keys are available for all plans"
  (`https://tailscale.com/docs/features/access-control/auth-keys`), and the ACLs
  page's "Availability by plan" table showing Personal, Premium, and Enterprise all
  "Yes" (`https://tailscale.com/docs/features/access-control/acls`). So the honest
  statement is: no plan gate is documented for either, and no "available on all
  plans" statement was found for either.
- **Upstream's own claim about the tier.** The upstream skill tells the agent to
  offer "Remote access via Tailscale (free personal tier, automatic HTTPS)"
  (`SKILL.md:17`). That is TailRemote's assertion, not Tailscale's, and it is not
  contradicted by any vendor page checked: `https://tailscale.com/pricing` lists
  Personal at $0 and mentions neither feature. It is recorded as an upstream claim
  only.
- **`tailscale serve` scope is the tailnet.** Serve "lets you share a local service
  securely within your Tailscale network (known as a tailnet)" and "Serve
  automatically resumes sharing"; `tailscale funnel` is the separate mechanism to
  "expose your service publicly, open to the entire internet"
  (`https://tailscale.com/docs/features/tailscale-serve`,
  `https://tailscale.com/docs/features/tailscale-funnel`). TailRemote uses Serve,
  not Funnel (`linux/src/tr_tailscale.c:325-330`), so its operator URL is
  tailnet-scoped.
- **Tailnet reachability, on the vendor's own terms.** The default tailnet policy is
  permissive: "When you first create your tailnet, the default tailnet policy file
  enables communication between all devices within the tailnet" and "If you don't
  define any access control policies, Tailscale applies the default allow all ACL
  policy" (`https://tailscale.com/docs/features/access-control/acls`). The literal
  default is documented as
  `{"acls":[{"action":"accept","src":["*"],"dst":["*:*"]}]}`
  (`https://tailscale.com/docs/reference/examples/acls#allow-all-default-acl`), that
  is, all ports. MagicDNS gives each device a fully qualified name of
  `<machine>.<tailnet>.ts.net` and "any device signed in to your network can access
  other devices by using their machine name"
  (`https://tailscale.com/docs/features/magicdns`). That is the reason TailRemote's
  peer discovery works with no configuration: any tailnet member can be reached by
  name. Note that a TailRemote deployment that shares a node to another tailnet
  changes this, since "accessing devices shared with you requires using the full
  domain name" (`https://tailscale.com/docs/features/magicdns`), and shared machines
  are "quarantined by default" (`https://tailscale.com/docs/features/sharing`).
- **Auth key lifetime, for contrast.** The vendor states an auth key's expiry is
  "between 1 and 90 inclusive" days, that "Tailscale automatically revokes one-off
  keys after they are used", and that "If an auth key expires, any device authorized
  by it remains authorized until its node key expires", with node keys expiring "every
  180 days" by default (`https://tailscale.com/docs/features/access-control/auth-keys`).
  None of this applies to TailRemote, which never creates a node; it is recorded
  because a stratum surface that provisions hosts would inherit these lifetimes.
- **The LocalAPI is an alternative TailRemote does not use.** Tailscale's daemon
  exposes a local HTTP API on the `local-tailscaled.sock` host with endpoints such as
  `GET /localapi/v0/status`, `GET /localapi/v0/cert-domains`, and
  `GET /localapi/v0/cert/{domain}` for the machine's TLS certificate
  (`https://github.com/tailscale/tailscale/blob/main/ipn/localapi/localapi.go`,
  `https://github.com/tailscale/tailscale/blob/main/ipn/localapi/cert.go`). The
  client marks it unstable: "API maturity: this method is not considered a stable API
  and is subject to change between releases."
  (`https://github.com/tailscale/tailscale/blob/main/client/local/local.go`). It is
  recorded because a stratum surface that wanted certificate and node status would
  have a machine-readable path here that TailRemote does not use: TailRemote shells
  out to the `tailscale` CLI instead (`linux/src/tr_tailscale.c:207,325-330`).
- **Not verified**: whether TailRemote can be pointed at a Headscale, NetBird,
  ZeroTier, or plain WireGuard deployment. `README.md:76` lists those as alternatives
  for the *Direct Network* mode, but the source reads the local `tailscale` CLI
  specifically (`linux/src/tr_tailscale.c:207,330`), so a non-Tailscale mesh is
  presumably handled by Direct Network mode rather than by a pluggable Tailscale
  client. This was not tested and is not claimed here.
- **Release-note evidence.** `CHANGELOG.md` is described as "the single source of truth
  for GitHub Release notes" (`CHANGELOG.md:4`). The relevant entries are
  `CHANGELOG.md:6` (v2.5.0, 2026-12-25, the current release at the time of writing),
  `CHANGELOG.md:15` ("streamlined the 3-OS Hub panels with a unified inline Tailscale
  install link"), `CHANGELOG.md:33` (v2.4.0: "Automatically enables Direct Network on
  macOS, Windows, and Linux when Tailscale is not installed"), and `CHANGELOG.md:57`
  (v2.3.1: a "macOS Tailscale Serve 403 regression" fixed by accepting the Mac App
  Store Tailscale code signature). The last of these shows that the `tailscale serve`
  path has had real, vendor-side compatibility friction.
- **What the release notes confirm about the shape of the product.** The peer list is
  the same list that the changelog calls "My Devices" (`CHANGELOG.md:41`, "preferred
  renamed Tailscale machine names in My Devices (#173)"). "My Devices" is a view of
  tailnet peers, and the release notes describe no fleet, group, or membership
  feature anywhere.
