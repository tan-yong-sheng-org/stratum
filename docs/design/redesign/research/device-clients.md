# Remote device / remote browser clients - UX reference

Primary sources only (official repos, official docs, official pricing/support pages). ASCII only.

---

## 1. scrcpy web clients

### 1a. ws-scrcpy (NetrisTV/ws-scrcpy)

The closest analogue to a self-hosted remote-device web view, and the least productised.

**Navigation.** There is no dashboard. The app opens on a single page titled "Device list" (`protected title = 'Device list'`, table id `base_device_list`). No sidebar, no settings page, no account area. Everything else is a panel inside the stream view.

**How a user gets a device.** A list, not a button. The server tracks adb devices and renders one row per device: manufacturer + model, serial (udid), Android release version, SDK version, and a state dot whose tooltip is `State: ${device.state}`. Each row offers action buttons whose titles are "Start server" and "Kill server", plus a "Last update on <date> at <time>" title and a "proxy over adb" dropdown option. Clicking a device opens the player in a new tab (`target="_blank"`, `rel="noopener noreferrer"`) with a hash URL of the shape `#!hostname=..&port=..&action=stream`. There is no "Connect to device" button, no token, no QR code, no login.

**Vocabulary.** device, device list, server, player, stream. No session concept at all.

**Start/stop.** There is no session to stop. "Kill server" stops the on-device scrcpy server; the stream view has a "Disconnect" button in the more-box. No TTL, no idle timeout, no countdown, no credits, no concurrency limit, no cost.

**How the user knows it is live.** Only the state dot in the list. The stream view has no LIVE chip.

**What the user sees to use it.** An embedded live video canvas in the browser (MSE, Broadway, TinyH264 or WebCodecs decoder), plus a toolbar. The Android toolbox (`GoogToolBox.ts`) has exactly: "Power", "Volume up", "Volume down", "Back", "Home", "Overview", and a "Capture keyboard" checkbox (can start enabled). The more-box (`GoogMoreBox.ts`) has "Send as keys", fields labelled "Bitrate:", "Max fps:", "I-Frame Interval:", "Max width:", "Max height:", buttons "Fit" and "Reset", a screen-power "Mode <mode>" toggle, a "Show quality stats" checkbox, and "Disconnect". There is no screenshot button and no record button in the toolbox; screenshots and APK push live in separate panels (file listing, drag-and-drop APK push, remote shell via xterm.js, WebView devtools).

**Multi-user control.** None. No claim, no lock, no owner. Anyone who can reach the server can open any device, and because there is one scrcpy server per device a second viewer collides with the first. Issue #386 ("Add option to bind server to specific IP address") exists because the default bind exposes the adb proxy to the network.

**Connection failure.** Weak. GitHub issue #348 "Blank video screen, adb shell works fine" (WebCodecs error), #385 "What to do when my iPhone/iPad says there's a connection error?", #373 "Monitoring the status of the device being locked for a long time without operation", #372 "Unlock screen status for device initialization". There is no error state in the UI itself.

**Auth.** None. No accounts, no tokens, no QR code. Reaching the server URL is the entire credential.

### 1b. Other web scrcpy clients

- **ws-scrcpy-web** (bilbospocketses/ws-scrcpy-web): direct descendant of ws-scrcpy, shipped as a Docker image (`bilbospocketses/ws-scrcpy-web`, mirrored on ghcr). WebCodecs-only decoding. Adds an mDNS scan, device labels, sleep/wake, and notably `embed.html` plus a public `WsScrcpy.startStream()` library for embedding a live stream into another app.
- **ws-scrcpy-docker** (Shmayro): the same client packaged for Docker.
- **scrcpy-web** (robotfishe): runs scrcpy plus a VNC server in Docker, so the web view is a noVNC canvas.
- **scrcpy-webrtc** (waowave): WebRTC transport, beta.

---

## 2. DeviceFarmer STF

The most complete reference for a multi-tenant remote device console.

**Top-level navigation** (AppLayout.tsx): **Control** (IconDeviceMobile), **Devices** (IconSitemap, access key "1"), **Groups** (IconLayoutGrid), **Settings** (IconSettings). Header also has Mail, Help, an admin-mode toggle, a language switcher, and Sign Out.

**How a user gets a device.** A device list plus a per-row status button. The list page has an icons/details segmented control, a search field, column chooser, filters and sorting. The primary action is a coloured pill button on each row whose label is derived from device state (`statusNameAction`): "Use" on an available device, "Stop Using" when you hold it, and read-only labels "Connected", "Disconnected", "Offline", "Unauthorized", "Preparing", "Busy", "Automated", "Maintenance". Clicking "Use" claims the device and navigates to `#/control/<serial>`.

**Vocabulary.** device, device list, groups, control, automation, Inspector, Logs, Screenshots, File Explorer, Advanced, Info, ADB Keys, Access Tokens, reservation, booking, partition, lease.

**Start/stop.** Claim = "Use". Release = "Stop Using" (row and control toolbar), "Release reservation", "Release device", and in admin mode a "Busy" button that releases a device from its owner after a confirm. There is a real TTL: a device is released when its owner stops using it or when it is inactive longer than its timeout, default 900 seconds (provider `--group-timeout`, API value `timeout: 900000` ms). Separately, a device rebooted with keepOwnership is "claimed" for up to 2 minutes (`claimExpiresAt`). Leave reasons are surfaced verbatim: "You (or someone else) kicked the device.", "Someone stole your device.", "Device was kicked by automatic timeout.", "Device is not present anymore for some reason."

**Cost / quota.** No credits. Quota is expressed as group allocation: a group has a class ("standard" / "bookable"), a schedule, and a booked/available state. Admins partition device sets to projects or organisations indefinitely. API automation leases renew on a timer (`POST /api/v1/user/devices/{serial}/automation/renew` with `timeout: 180000` ms, up to 73 minutes) and must be explicitly released.

**How the user knows a session is live.** A colour-coded state chip on every row, plus a websocket-driven page that updates live. Colours (`device-state.ts`): using = blue, automation = violet, busy = orange, available = green, present = gray, preparing = yellow, unauthorized = red, offline = orange, absent = gray, maintenance = red. Socket banners read "Connected successfully.", "Socket connection was lost", "Reconnecting...".

**What the user sees to use it.** An embedded live screen (device media over WebSocket, H.264) with a toolbar: group selector dropdown, "Portrait" / "Landscape" (with "Current rotation: N"), "Rotate Left", "Rotate Right", "Hide Screen" / "Show Screen", "Stop Using". Device control keys on the screen: Menu, Back, Home, App switch, plus Power, Camera, Volume, Advanced Input, Special Keys, and foldable postures "Fold" / "Unfold" / "Follow hinge". Other panes: Dashboard, Logs, Screenshots, Inspector, Automation, Advanced, File Explorer, Info. The Inspector has "Select element" (highlights only, does not click) and "Capture the UI hierarchy to browse elements and copy their locators."

**Multi-user control.** Exactly one owner at a time. Everyone else sees "Busy" with the owner's name linked to their profile. Admins can still open and control, and can release. Automation leases (`usage: "automation"`) are a second hold mode with a "Stop Automation" button.

**Connection / authorisation.** Account sign-in ("Sign in to continue", optional LDAP), plus Settings -> ADB Keys ("Add ADB Key", "Add Key") and Access Tokens (bearer token for the REST API). Remote adb access goes through a separate ADB gateway and the standalone `stc` CLI, which lists devices, reserves a free one, and tunnels local adb over HTTPS + WebSocket through the STF origin; each tunnel ends one hour after it is opened. Devices can also be reached with plain `adb connect` (`POST /api/v1/user/devices/{serial}/remoteConnect`).

**Usage reporting.** `GET /api/v1/usage` returns per-user usage; `?format=csv` attaches `stf-usage.csv` with columns `id,serial,model,manufacturer,platform,provider,email,name,usage,automation,start,end,durationSeconds,endReason`.

**Failure and empty states.** A "Nothing to show" component on an empty device list; the sign-in form; "Socket connection was lost"; admin-mode toast "Admin mode has been enabled."

**Real complaints.** GitHub issues: "Android screen stream falls behind when a WebSocket viewer cannot keep up"; "The touch point on screen does not match the real devices screen"; "UI Touch Events Ignored and ADB Authentication Failure Across Multiple Devices"; "Closing the control session with a device focuses on the Search field"; "[UI/UX] Clicking on a user's Name in Settings -> Users triggers `mailto:` instead of the Email column"; "WebSocket connection failed"; "Socket connection was lost".

---

## 3. Airtest (NetEase / AirtestProject)

**Navigation / vocabulary.** AirtestIDE is a desktop IDE, not a console. Top-level platform tabs: **Game**, **Windows**, **Android**, **iOS**. Workflow: create -> run -> report. Objects are called devices, device farms, cabinets, clusters, scripts/tasks, and reports (HTML with screen recordings). Poco is the companion framework for the UI widget hierarchy.

**How a user gets a device.** The device panel in the IDE. USB: connect cable, accept the phone prompt, press the **"refresh ADB button"**, select the device, press **"Connect"**. Remote: press the **"Remote Device Connection button"**, type `adb connect ip:port` into the address field, press the **"connect button"**. Wireless: run `adb tcpip 5555`, then `adb connect <phone IP>:5555`. If the wireless link drops, rerun `adb connect`.

**Fields.** Only the remote adb address (`ip:port`) and port 5555. There is no OS/browser/region/headless/timeout/proxy/viewport form in the IDE - it is a device list, not a provisioning form.

**Failure.** Documented fallbacks rather than error screens: press the **"restart ADB button"** when USB detection fails; an "Android Connection FAQ" page.

**Cloud / farm.** NetEase builds **AirLab** on top of Airtest: a cloud test lab where you "only need to prepare testing resources and submit task configurations". **DeviceFarm** is the cluster product: cabinets of physical devices plus **DeviceKeeper**, the device management system, which shows cluster online status, batch maintenance and monitoring. Its docs state that "the well-known real device cloud is integrated with our DeviceKeeper management system, making it convenient for testers to perform some manual testing work remotely on the web". Private devices are accessible only by their project team. There is no public pricing: procurement is a quote, "confirm the quotation and sign the contract", deposit first, payment after inspection.

**Note.** No NetEase primary source mentions a product called "Pony". It may be a mis-remembering of **Poco**. I found no evidence for it and am not inventing one.

---

## 4. redroid (remote-android)

**There is no UI.** The project ships images and docs only (the `remote-android/redroid` repo does not exist; `remote-android/redroid-doc` is the source of truth, with `remote-android/device_redroid` holding device/product definition).

**How a user gets a device.** By running a container:
```
docker run -itd --rm --privileged --pull always -v ~/data:/data -p 5555:5555 redroid/redroid:12.0.0_64only-latest
```
plus `modprobe binder_linux devices="binder,hwbinder,vndbinder"` and `modprobe ashmem_linux` on the host.

**Connection.** `adb connect localhost:5555` (or the host IP), then `scrcpy -s localhost:5555` from the operator's own machine. The docs explicitly warn against publishing the adb port on a public network. An HTML5 / WebRTC frontend is only described as a planned port of Cuttlefish's streaming stack - it does not exist, so there is no web console, no list, no button.

**Instance config via container args.** `androidboot.redroid_width=1080`, `androidboot.redroid_height=1920`, `androidboot.redroid_dpi=480`. Defaults 720x1280 at 320 dpi; 30 fps with GPU acceleration, 15 fps without.

**Lifetime / cost.** Wholly container lifecycle: the container is the instance. `--rm` deletes it on exit. No TTL, no credits, no status chip, no live indicator beyond adb's own device list.

---

## 5. Genymotion SaaS (Genymobile)

The reference for commercial "device as a service" pricing and sharing.

**Navigation.** Docs sidebar: **Home**, **Get Started** (Genymotion Desktop / Genymotion SaaS / Genymotion PaaS), **Usage** (Overview, Quickstart, Administration, Pricing, Deploy Applications, Customization, Collaboration Features, Connect to ADB, Automation Features), **Features**, **Tools & Plugins**, **Changelog**, **Help and Feedback**. Inside the SaaS app: Profile, Datacenter, **Virtual devices**, **Recipes**, **Hardware profiles**, **Images**, Documentation, API, Support, Administration, Status.

**How a user gets a device.** The **Virtual devices** dashboard (historically "launchpad", reachable at cloud.geny.io/launchpad). A **recipe** = a hardware profile + an image. Filters: "All Recipes" / "Official Recipes" / "Custom Recipes", the same three for hardware profiles, and "All images" / "Official Images" / "Custom Images". A "Start button" starts a device from the dashboard; from a recipe card you pick a recipe and press **"START"**. Row actions on a running device: **"Display"**, **"Stop"**, **"Save recipe"**, **"Message owner"**.

**Vocabulary.** virtual device, recipe, hardware profile, image, Live session, group, token, datacenter.

**Start/stop.** Start = the start button; stop = "Stop". The live view's left menu has **"Start Live session"** (then enter participant emails and press "Start Live session" again to send invitations), **"Invite"** to add participants, and **"Stop Live session"**. The session also ends when the virtual device stops. Shared custom recipes expose a **"direct access link"** that the recipient pastes into the address bar to launch the device.

**Cost / quota.** Pay-As-You-Go is $0.06 per minute per running virtual device with no recurring fee; Unlimited monthly is $219/month per virtual device, annual $179/month (18% off); Premium is custom. Default PAYG concurrency is **2 devices simultaneously**, more only via support; recipes are unlimited. Administration shows **"Current usage:"** and **"Usage history:"**, the latter exporting "number of instances started and total runtime used per user" for a date range as **CSV or XLSX**. Group quotas use the labels **"Allocated devices per group:"**, **"Use organization resources pool"** and **"Use parent resources pool"**, set with a slider.

**Authorisation.** Sign up at account.geny.io/signup, click **"VERIFY EMAIL ADDRESS"**, accept the T&C, sign in at account.geny.io/signin, then **"Plans & Billing" -> "SUBSCRIBE NOW"**. Default datacenter **"North America"**, changeable in Administration. A free 60-minute trial is available on request. **"Create a new Token"** / **"Revoke a Token"** in the API section; a "Connect to ADB" doc for adb access.

**Failure.** The canonical failure string is **"Connecting to your virtual device..."** that never resolves. Known causes: Safari 18+ (use Chrome/Chromium on macOS), and AI coding tools that cannot hold the WebRTC connection. Fixes: Ctrl+F5 force refresh, clear the Chrome cache, then "Request Technical Support". A separate support article covers "The Virtual device takes a very long time to boot and is very slow".

**Empty state / onboarding.** A "Get Started" section with a 60-minute trial, plus a Quickstart page in Usage.

---

## Cross-product notes for the redesign

1. Only Genymotion has real cost and quota language (per-minute rate, concurrency limit, usage export). STF has time (900 s default timeout, 2-minute claim, 1-hour adb tunnel) and allocation (groups, bookable classes). ws-scrcpy and redroid have nothing.
2. Two credible live indicators: STF's colour-coded state chip on every row (11 named states) and Genymotion's live session tab. ws-scrcpy has only a state dot.
3. The most reusable toolbar vocabulary comes from STF and ws-scrcpy: Home, Back, Menu, App switch, Power, Volume up/down, Rotate left/right, Portrait/Landscape, Show/Hide Screen, Stop Using.
4. Every product that must survive a dropped link shows the same two strings: a socket banner ("Socket connection was lost", "Reconnecting...") and a stuck-forever loader ("Connecting to your virtual device...").
5. Nobody ships a QR code for a remote device in this set. QR belongs to the other direction of the same problem (phone controlling the browser), not to browser controlling the phone.
6. Complaint themes are consistent: stream lag under a slow viewer, touch coordinates not matching the real screen, and losing keyboard focus when a control session closes.

---

## URLs used

- https://github.com/NetrisTV/ws-scrcpy - ws-scrcpy repo README
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/googDevice/toolbox/GoogToolBox.ts - toolbar buttons
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/googDevice/toolbox/GoogMoreBox.ts - more-box fields
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/client/BaseDeviceTracker.ts - device list and stream URL
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/googDevice/client/DeviceTracker.ts - device row rendering
- https://github.com/NetrisTV/ws-scrcpy/blob/master/config.example.yaml - server config
- https://github.com/NetrisTV/ws-scrcpy/issues/348 - blank video screen complaint
- https://github.com/NetrisTV/ws-scrcpy/issues/354 - request for web-side adb connect
- https://github.com/NetrisTV/ws-scrcpy/issues/386 - bind to specific IP request
- https://github.com/bilbospocketses/ws-scrcpy-web - ws-scrcpy successor README
- https://github.com/robotfishe/scrcpy-web - scrcpy plus VNC in Docker
- https://github.com/DeviceFarmer/stf - STF README and app source
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/ui/AppLayout.tsx - top-level navigation
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/device-list/cells.tsx - status button labels
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/core/devices/enhance.ts - state to label tables
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/ui/device-state.ts - state colour mapping
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/control/ControlPage.tsx - control pane tabs
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/control/device-control/DeviceToolbar.tsx - control toolbar
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/control/device-control/DeviceControlPanel.tsx - device key buttons
- https://github.com/DeviceFarmer/stf/blob/master/res/common/lang/po/stf.de.po - exact English UI strings
- https://github.com/DeviceFarmer/stf/blob/master/doc/device-states.md - state semantics and 900s timeout
- https://github.com/DeviceFarmer/stf/blob/master/doc/API.md - reservations, leases, usage export
- https://github.com/DeviceFarmer/stf/blob/master/doc/adb-gateway.md - stc tunnel, one-hour TTL
- https://github.com/AirtestProject/Airtest - Airtest README, Airlab, AirtestIDE
- https://github.com/AirtestProject/Poco - Poco README
- https://airtest.doc.io.netease.com/en/ - Airtest docs index
- https://airtest.doc.io.netease.com/en/IDEdocs/3.2device_connection/1_android_phone_connection/ - IDE connect buttons
- https://airtest.doc.io.netease.com/en/commercial/commercial/ - DeviceFarm, DeviceKeeper, Airlab
- https://github.com/remote-android/redroid-doc - redroid docs, only repo
- https://docs.genymotion.com/saas/ - SaaS console menu
- https://docs.genymotion.com/usage/saas/basic_steps/ - virtual devices dashboard, recipes
- https://docs.genymotion.com/usage/saas/collaboration - Start/Stop Live session, direct access link
- https://docs.genymotion.com/usage/saas/admin_interface - usage, group quotas
- https://www.genymotion.com/pricing/ - SaaS per-minute pricing
- https://support.genymotion.com/hc/en-us/articles/15006454206877-How-many-devices-can-I-run-simultaneously - concurrency limit
- https://support.genymotion.com/hc/en-us/articles/29894365250845-The-display-is-stuck-at-Connecting-to-your-virtual-device-and-I-can-t-access-the-device - failure UI text
