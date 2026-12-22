# Remote Browser / Remote Device View - Comparative UX Research

Part 2 of the Stratum UI redesign research. Focus: how remote-browser and remote-device
products let a user acquire, run, observe, and stop a remote browser or device.

All labels below are quoted from primary sources (official docs, console help pages, official
GitHub source, official pricing pages). Where a label could not be confirmed from a primary
source it is marked "not confirmed from primary source" rather than guessed.

Companion files in this folder: `device-clients.md` (ws-scrcpy, STF, Airtest, redroid,
Genymotion - full source detail) and `device-farms.md` (Firebase Test Lab, AWS Device
Farm, Samsung Remote Test Lab - full source detail).

## The 12 findings that should drive the Stratum design

1. **One noun, one idea: "session".** Every product that hides its infrastructure calls
   the thing you use a *session*, a *browser session*, a *virtual device*, an *Actor*, or a
   *device*. None of them say container, VM, worker, or node in the primary label.
2. **The status pill should be the primary button.** DeviceFarmer STF's row control is
   simultaneously the label ("Use"), the status ("Busy") and the action ("Stop Using").
   One control, three jobs, zero ambiguity about which button to press.
3. **Liveness needs three signals, not one.** A colour chip (STF's 11-colour state map,
   Browserbase's PENDING/RUNNING/COMPLETED/TIMED_OUT/ERROR), a countdown (only AWS
   Device Farm ships one: "Time left"), and a live surface (live view, stream, QR).
4. **The countdown is the most-scorned-for, least-shipped element.** Only Device Farm
   shows remaining time on screen. Every other product hides the expiry and users
   discover it by being disconnected.
5. **There is no QR code for the remote-device direction.** Not in ws-scrcpy, STF, Airtest,
   redroid, Genymotion, Device Farm, Samsung RTL or Firebase. QR belongs to the opposite
   direction (phone controlling the browser).
6. **Live view has three tiers, and the products differ on which they ship:** an
   interactive embedded view (Browserbase, BrowserStack, Sauce Labs, Device Farm, Samsung
   RTL, Genymotion, STF), a stream with a separate control panel (ws-scrcpy), or no
   live view at all (Firebase Test Lab, Playwright Workspaces - traces only).
7. **Never hide a crashed run behind a success state.** Browserbase reports a crashed
   automation script as "COMPLETED"; the termination reason is buried in a secondary
   field. The single most-complained-about class of bug in these products is "it died
   and I could not tell".
8. **Credentials come in three shapes**, and Stratum needs all three: an inline key on
   the resource's own page (Browserbase), a named revocable multi-token manager
   (Browserless "API Keys": Create / Copy / Revoke, 20-token cap), and a cloud IAM
   prerequisite (Firebase, AWS, Playwright Workspaces).
9. **The device farm bill is three different currencies** and the UI must name which:
   browser hours (Browserbase), 30-second units (Browserless), device-minutes (Device
   Farm, Genymotion), credits (Samsung RTL), test runs (Firebase Spark).
10. **"Real" vs "simulated" must be a first-class split**, not a footnote - "Mobile Real"
    vs "Mobile Virtual" (Sauce Labs), "real devices" (BrowserStack), "virtual device"
    (Genymotion). It changes what the session can prove, so the user must know before
    they start.
11. **Ownership must be transferable.** Genymotion's "Live session" + "Invite" +
    "Message owner" is the only model in this set where a second person can legitimately
    take over. ws-scrcpy has nothing, so a second viewer simply collides.
12. **Every product is bad at the same moment: when the thing did not start.** Device
    Farm sessions "stuck on pending", Sauce live tests "processing" with no ETA, Device
    Farm's 5-session cap and Sauce's device queueing have no queue UI, and a 429 or a
    401 ("no units") arrives without a hint that a quota was the cause. This is the
    clearest open design gap in the whole category.

---

## 1. Browserbase

Source of truth: docs.browserbase.com (llms.txt index plus per-page fetches).

- Nav / structure: docs sidebar sections "Browserbase Platform", "Platform", "Use cases",
  "Start building", "Reference". Product-level console tabs: "Overview dashboard",
  "Sessions", "Playground".
- What it is called: **browser session**. Docs define it as "a single browser instance
  running in the cloud". API is the "Sessions API"; SDK call is `bb.sessions.create`.
- How you get one: `POST https://api.browserbase.com/v1/sessions`. Docs page title is
  **"Create a browser session"**. The API key goes in the header `x-bb-api-key: $BROWSERBASE_API_KEY`.
  The dashboard has a "Playground" where you pick a template and press **"Run"**.
- Form fields / request body: `projectId`, `browserSettings` (contains `size`, allowed values
  "regular" (default), "large", "xlarge"), "Region", "Keep alive", "Proxy settings",
  "Viewport", "Recording" (enabled by default), "Logging" (enabled by default), plus
  "Agent Identity", "Extensions", "Browser Context", "User Metadata". Exact JSON key for
  keep-alive is `keepAlive`; timeout is `timeout` (seconds).
- Start / stop: created via API; ended by `DELETE`/release, or by reaching timeout.
  `keepAlive: true` lets you reconnect after a CDP disconnect. A CDP connection with no data
  in either direction closes after **10 minutes**; docs advise a lightweight CDP command
  (e.g. evaluating `undefined`) at least every 5 minutes.
- Lifetime / quota: project-wide default timeout configurable in "dashboard settings";
  per-session override via `timeout`. Hard limit: "The maximum session duration is 6 hours."
  Plan table (docs "Concurrency management"): Free 3 concurrent / 5 creations per 60s;
  Developer 25 / 25; Startup 100 / 50; Scale 250+ / 150+. Exact labels: **"Max Concurrent
  Browsers"** and **"Session Creation Limit"**. Over limit -> `HTTP 429 Too Many Requests`,
  with headers `x-ratelimit-limit`, `x-ratelimit-remaining`, `x-ratelimit-reset`, `retry-after`.
  Changing a project's allocation: settings -> organization -> projects -> triple-dot menu ->
  **"Update concurrency"**.
- Cost: browserbase.com/pricing. "Free Plan" $0 - "3 concurrent browsers", "1 browser hour",
  "15 minutes /session". "Developer Plan" $20 - "25 concurrent browsers", "100 browser hours",
  then "$0.12/browser hr, billed per ms". "Startup Plan" $99 - "100 concurrent browsers",
  "500 browser hours". "Scale Plan" - "250+ concurrent browsers". CTAs: "Start for free",
  "Get Developer", "Get Startup", "Contact sales", "Compare plans".
- How the user knows it is live: session **status** field with exact values
  **"PENDING"** (browser starting), **"RUNNING"** (accepts connections), **"COMPLETED"**
  (ended normally), **"TIMED_OUT"**, **"ERROR"**. There is no "ENDED" or "ERRORED".
  Retrieved via "Get a Session", filterable via "List Sessions".
- What the user sees to use it: **"Session live view"** - a real-time render you can
  "watch, click, type, and scroll in real-time". URLs come from `bb.sessions.debug(session.id)`:
  `debuggerFullscreenUrl` (default live view) and `debuggerUrl` (with borders, "mimic a real
  browser"). Embeddable in an `<iframe>` (read-only with `pointer-events: none`, read/write
  without). A top navbar gives "context and navigation"; hide with `&navbar=false`.
  On session end the view shows a disconnect message and posts a `"browserbase-disconnected"`
  message event.
- Post-hoc review: **"Session Inspector"** (opens when a session is selected) with panels
  **"Status bar"**, **"Events and pages"**, **"Stagehand"**, **"Console logs"**, **"Network logs"**,
  and **"Live view"** for running sessions. Dashboard labels replay as **"Video replay"**
  (API: "Session Replay"); player has "Playback speed control (0.5x, 1x, 2x, 4x)",
  "Timeline navigation", "Pause/resume at any point". Diagnostic strings include
  "Session terminated unexpectedly", "Selector not found", "Network request failed",
  "Bot protection issues"; CAPTCHA events "browser-solving-started" /
  "browser-solving-completed".
- Failure behaviour: "Status" field gives "Current status and termination reason if
  applicable". A crashing automation script does NOT produce "ERROR" - the session ends as
  "COMPLETED".
- Empty state / onboarding: account -> click into a project -> the "Overview dashboard" shows
  the API key "on the right side". Docs' first-run recipe: "Playground" -> pick a template ->
  "Run" -> "Live View" -> "Stop" -> "View Session". Direct session URL:
  `https://www.browserbase.com/sessions/[session-id]`.
- Complaints: r/LLMDevs "confused about browserbase product lines" - three product pages
  (Stagehand SDK, Browse CLI, browse.sh skills) open for one stack; developer burned ~40
  minutes on the wrong quickstart. r/AiAutomations - "requires more engineering investment
  than our team had bandwidth for". dev.to - "Your Quickstart Should Not Ask Me to Choose a
  Product First": one API key spans browsers, search, fetch, functions, identity, Stagehand,
  Director, Agents and MCP, so a new developer must pick a surface before a task.

---

## 2. Browserless

Source of truth: docs.browserless.io (llms.txt index plus per-page fetches).

- Nav / structure: docs sections "Account and Platform", "BAP", "BrowserQL",
  "Browsers as a Service (BaaS)", "REST APIs", "MCP", "AI Integrations", "Browserless CLI",
  "Enterprise and Self-Hosted", "API Reference". Console (browserless.io/account) sidebar
  groups: **Account** ("Home", "Dashboard", "API Keys", "Users", "Email Alerts", "Billing"),
  **Playgrounds** ("BrowserQL Editor", "BaaS Debugger", "REST API Playground"),
  **Tools** ("Logs", "Agent", "Code Generator", "Session Replay", "MCP", "Profiles",
  "Integrations", "Active Browsers", "Extensions").
- What it is called: **session** (browser session). "Session API" for explicit lifecycle
  control over REST.
- How you get one: `POST /session` on the regional host, e.g.
  `https://production-sfo.browserless.io/session?token=YOUR_API_TOKEN_HERE`, JSON body.
  Alternatively connect directly over CDP websocket:
  `wss://production-sfo.browserless.io?token=${TOKEN}` (Puppeteer `browserWSEndpoint`) or
  `chromium.connectOverCDP("wss://production-sfo.browserless.io?token=...")`.
  Native Playwright protocol paths: `/chromium/playwright`, `/firefox/playwright`
  (client version must match server version there). Docs page: **"Create a browser session"**.
- Form fields / request body: `ttl` (required, milliseconds), `processKeepAlive`
  (milliseconds, default 0, cannot exceed `ttl`), `stealth`, `headless` (default false),
  `blockAds`, `args`, `browser` ("chrome" | "chromium" | "stealth"), `url`, `replay`, `proxy`
  (object), `caCertificates`, `emulationOs`, `emulatedDevice`. Note: `timeout` is NOT a
  creation-body field - it is a websocket connection query parameter controlling one
  connection's duration.
- Start / stop: create via `POST /session`; the response carries `id` ("Unique session
  identifier") plus URLs for connect/query/stop. Stop via `DELETE` on the returned
  `session.stop` HTTPS URL; append `&force=true` to terminate immediately. Deletion is
  permanent. "Standard Sessions" are Puppeteer-only ("Standard Sessions require
  `browser.disconnect()`"); Playwright is unsupported there.
- Lifetime / quota: `ttl` in ms governs how long the session and stored data remain.
  Max session lifetime by plan: Free 1 day, Prototyping 7 days, Starter 30 days, Scale
  90 days, Enterprise custom. Standard-session connection timeouts by plan: Free 2 min,
  Prototyping 15 min, Starter 30 min, Scale 60 min, Enterprise custom.
- Cost: **units** are "the billing currency for all activity on the platform". Free plan
  gets "1,000 units/month". Browser time billed "in 30-second increments", 1 unit per 30
  seconds, rounded up (31 seconds = 2 units). Residential proxy "6 units per MB",
  Datacenter "2 units per MB". CAPTCHA "10 units" per successful solve. Smart Scrape
  plain `http-fetch` "0.5 units per 30 seconds". Overage: paid plans bill overage; Free
  plans "reject new requests". A "[spend limit]" caps spend - at the limit "new sessions
  pause while running ones finish". Out of units -> `401 Unauthorized` naming the cause.
- How the user knows it is live: console **"Active Browsers"** under Tools; Dashboard status
  cards count **"Successful requests"**, **"Timed out requests"**, **"Errored requests"**,
  **"Rejected requests"**, **"Proxy units"**, **"Captcha units"**, **"Time units"**,
  **"Peak concurrency"**. Chart windows: **"Last Hour"** (60 minutes), **"Last Day"**
  (24 hours), **"Last Week"** (7 days), with an "All API keys" token picker. Data refreshes
  every five minutes; export via **"Export Metrics"** to CSV or JSON. Sidebar bottom has a
  **"Units"** meter and a **"Manage Plan"** button that becomes **"Upgrade Plan"** when
  near or out of units. **"Cloud Subscription"** card shows units used vs allowance,
  "concurrency limit", cycle reset date. **"Forecast & alerts"** card: projected usage,
  spend limit.
- What the user sees to use it: **"BaaS Debugger"** and **"REST API Playground"** under
  Playgrounds; **"Session Replay"** under Tools.
- Connection/authorization: the credential is an **API key** (docs call it "API keys" in the
  UI; the section on the account home page is labelled **"API Key"**). Path: "API Key" ->
  **"Manage API keys"** -> **"Create API key"** -> name/label -> confirm. Up to 20 tokens;
  only owners and admins can manage them. Token shown "only once, at creation time".
  Actions on the token list: **"Create"**, **"Copy"**, **"Revoke"**. You cannot revoke your
  last remaining token. Single-token accounts use **"Change API Key"**, which causes "a few
  minutes of downtime". Token is passed as a URL query parameter `?token=...`; invalid
  tokens return HTTP 401 or 403.
- Empty state / onboarding: **"Playground"** section (BrowserQL Editor, BaaS Debugger,
  REST API Playground) plus **"Code Generator"** and **"Agent"** under Tools - the product
  itself is the tutorial.
- Complaints: Browserless units pricing and session limits are the most-cited gripe in
  third-party comparison write-ups; G2 reports low approval for the product overall.

---

## 3. Playwright Cloud (now Playwright Workspaces under Azure App Testing)

Source of truth: learn.microsoft.com Azure App Testing docs. Note the product was renamed
and moved; "playwright.cloud" is an unrelated consultancy, not Microsoft's portal.

- Nav / structure: Azure App Testing doc tree sections: "Azure Load Testing",
  **"Playwright Workspaces"**, **"Playwright Cloud Browsers MCP"**, "Load testing scenarios",
  "Configure end-to-end tests", "Analyze load test results", "Automation & CI/CD",
  "Security & access management", "Manage resources". Within Playwright Workspaces:
  "What is Playwright Workspaces?", "Try Playwright Workspaces for free", "Run end-to-end
  tests at scale", "Set up continuous end-to-end testing", "Perform advanced diagnostics
  with Playwright Workspaces reporting". Manage-resources sub-pages include "Manage
  Playwright workspaces", "Manage access tokens (Playwright)", "Manage workspace access
  (Playwright)", "Optimize regional latency".
- What it is called: **workspace** (a Playwright Workspaces resource), and **browser
  session** (the observability docs literally say "debug your Playwright Workspaces
  browser sessions"). Runs are driven by the Playwright runner - there is no console button
  that starts a browser.
- How you get one: `npm i -D @microsoft/playwright` plus `@playwright/test`; the service
  runs the tests. A **"Playwright Cloud Browsers MCP"** remote MCP server exists for
  agent-driven browser use ("Automate browsers with the remote MCP server"), with
  capability pages "Save and view browser session recordings", "Access private websites
  (preview)", "Reduce CAPTCHA challenges with Web Bot Auth (preview)".
- Regions: "Choose a browser in an Azure region that's closest to your client machine"
  ("Optimize regional latency" is its own doc).
- Auth: Azure account with an active subscription; requires "Owner", "Contributor", or
  "classic administrator roles"; "Manage access tokens (Playwright)" for tokens.
- What the user sees to use it: **"Playwright Workspaces reporting"** / observability -
  save session recordings and test reports to Azure storage and view them on the Azure
  portal. Traces, screenshots, videos, console and network logs are surfaced there.
- Failure / debug: "Troubleshoot browser session recordings" and "Troubleshoot the remote
  MCP server" are separate doc pages, i.e. the product's debugging story is artifact-based
  (trace viewer) rather than a live interactive browser.
- Empty state / onboarding: **"Try Playwright Workspaces for free"** - a free tier is the
  primary activation path, and the Azure portal resource creation flow (create a
  workspace resource, get a connection string / access token) is the setup.
- Note: Playwright Workspaces is API/CLI-driven. There is no manual "open a browser and
  click around" surface comparable to BrowserStack Live or Sauce Labs Live. That is the
  single biggest UX difference vs the Live products.

---

## 4. Selenium Grid 4 (and "GridLite")

- Correction: there is no official "Selenium Grid Lite" / "GridLite" product. Searches of
  selenium.dev release notes, blog posts, and npm turned up nothing from Selenium; the
  "Grid Lite" hits are unrelated (Infragistics, Highcharts, App Builder data grids) and
  `gridlite` on npm is an unrelated data-grid project. Selenium's shipped line is Grid 4.x
  (4.36 through 4.55 in 2025-2026). Do not design a "GridLite" screen - it does not exist
  as a named product.
- Nav / structure (from the Grid's own React SPA at `javascript/grid-ui`, verified in
  source): the left NavBar has exactly three items - **"Overview"**, **"Sessions"**,
  **"Help"**. The TopBar has an `aria-label="help"` icon button and a drawer toggle
  (`aria-label` "open drawer" / "close drawer").
- Screens (verified in source): `screens/Overview/Overview`, `screens/Sessions/Sessions`,
  `screens/Help/Help`. Components include **"LiveView"**, **"QueuedSessions"**,
  **"RunningSessions"**, **"Node"**, **"NodeDetailsDialog"**, **"NodeLoad"**,
  **"Stereotypes"**, **"TopBar"**, **"NavBar"**, **"Error"**, **"Loading"**, **"NoData"**.
- What it is called: a **session** (WebDriver session); a **node** (a browser instance on a
  machine); **"running tests and available capabilities"** is what the root URL shows.
  The Grid web UI at `http://localhost:4444` shows "running tests and available capabilities".
- How you get one: sessions are created remotely by pointing `RemoteWebDriver` at the Grid
  endpoint; **you cannot create a session from the Grid web UI**. Grid status is also
  readable at `http://localhost:4444/status` or over GraphQL. Test names can be attached
  via capability metadata prefixed `se:` (e.g. `"se:name"`), which the UI shows instead of
  a session ID.
- Live view: the UI has a **LiveView (VNC)** component; the source shows a dialog titled
  **"LiveView (VNC) Password"** and error strings **"Connection has been rejected with
  reason: "** + reason and **"New connection has been rejected"**. So the "watch a live
  browser" surface exists, is VNC-based, and is password-gated.
- Start / stop: sessions end when the client disconnects or on timeout. Grid config is
  TOML; the options page shows example values `[sessionqueue] session-request-timeout = 500`
  (seconds), `[node] max-sessions = 3` (or 2 in the Docker example),
  `[[node.driver-configuration]] max-sessions = 100`, `[relay] configs = ["5", ...]`.
  The exact dotted option names (`session.timeout`, `node.session.timeout`) and their
  **default values were not confirmed from primary source** - only the example values above
  are documented on that page.
- Auth: none on the UI by default; sessions are authenticated by the WebDriver capabilities.
- What the user sees to use it: Overview + Sessions tables, plus VNC LiveView for a live
  look at the browser.
- Empty state: the "NoData" component covers the empty-sessions case.
- Complaints: Grid's biggest known UX complaint is that the web UI is read-only - you can
  watch and inspect but not start anything, so operators still need curl against
  `/session`.

---

## 5. Apify Console

- Nav / structure (exact left-nav labels with keyboard shortcuts): **"Apify Store"** (G+O),
  **"Apify AI"**, **"Dashboard"** (G+H), **"Actors"** (G+A), **"Runs"** (G+R),
  **"Saved tasks"** (G+T), **"Integrations"** (G+I), **"Schedules"** (G+U),
  **"Development"** (G+D), **"Proxy"** (G+P), **"Storage"** (G+E), **"Billing"** (G+B),
  **"Settings"** (G+S). Press `Shift` + `?` to see every shortcut. Under "Development":
  **"My Actors"**, **"Insights"**, **"Messaging"**.
- What it is called: an **Actor** (a runnable program); an **Actor run**; a **Task**;
  a **Build**; **"Saved tasks"**; **"Schedules"**. No separate "session" concept for
  browser work - Apify hides the browser entirely inside the Actor.
- How you get one: pick an Actor from the Store, configure it on the **"Input"** tab, click
  the **"Start"** button. The docs page is titled "Run Actors". There is also an
  **"API"** button on the run page exposing the matching API endpoints.
- Dashboard contents: **"Recently viewed"** (with "Suggested Actors for you" recommendations
  appearing instead when nothing has been viewed), **"Suggested Actors for you"**,
  **"Actor runs"** (recent runs plus scheduled runs and tasks).
- Tabs on a run: **"Input"**, **"Output"** (with an **"Export"** action), and pages for
  "logs" and "storage". A dedicated **"Live view"** tab and the full status list
  (RUNNING / SUCCEEDED / FAILED / TIMED-OUT / ABORTED) plus a per-run abort control were
  **not confirmed from primary source** - the run-page tab and status enumeration was only
  partially confirmed.
- Cost: **"Billing"** ("billing information, statistics, and invoices"); **"Proxy"**
  ("proxy usage and credentials"); **"Storage"** ("stored results of your runs in various
  data formats").
- Auth: email signup with **"Sign up"**, **"Continue with Google"**, **"Continue with
  GitHub"**, **"Resend verification email"**; account auth methods under **"Login & Privacy"**.
- Empty state / onboarding: the Dashboard's **"Suggested Actors for you"** section is the
  empty-state mechanism - it recommends Actors when nothing has been run. **"Apify AI"**
  takes a job description and finds or runs the right Actor, which is the fastest
  path from zero to a live run.
- Complaints: r/apify "CANNOT ACCESS THE CONSOLE" - the Console hanging or failing to
  load; status.apify.com has published "Degraded performance of Apify Console UI" incidents.
  The recurring complaint is that a run that is "stuck RUNNING" has no obvious recovery
  path visible in the UI.

---

## 6. Sauce Labs

- Nav / structure: product left-nav has **"Live"** -> **"Cross Browser"** (web) and
  **"Live"** -> **"Mobile App"** (mobile). Results at **"Live"** -> **"Test Results"** ->
  **"Test Details"**. Mobile app page adds **"App Management"** (upload area, "choose file")
  and a **"Settings"** tab. Docs top-level product menu: "Home", "Sauce Trusted
  Connection", "App Distribution", "Mobile Apps", "Web Apps", "CI", "Test Results",
  "Insights", "Sauce AI", "IDE Plugins", "Performance", "Visual", "Low Code", "Reference".
- What it is called: a **"live testing session"**; in the results table it appears as a
  **"test"**.
- How you get one: **"Live"** -> **"Cross Browser"** -> **"Desktop"** tab -> fill the form
  -> press **"Start Test"**. For mobile, hover a device in the grid and press **"Start Test"**,
  or open the **"Device Details"** page and press **"Start Test"** there. For mobile apps:
  App Management -> **"App Builds"** tab -> the **"Start Test"** icon.
- Form fields (exact labels): Desktop: **"Website URL"**, **"Sauce Connect Proxy"**
  (optional, for private/localhost/firewalled sites), **"Browser Selection"**,
  **"Browser Version"**, **"Operating System"**, **"Screen Resolution"**. Device tabs:
  **"Desktop"**, **"Mobile Real"**, **"Mobile Virtual"**. Mobile Real grid columns:
  **"Device model"**, **"Operating system version"**, **"Availability"**. Mobile Virtual:
  **"Manufacturer"**, **"Device"**, **"OS Version"**.
- What the user sees to use it: a live embedded browser/device view in the console.
  Desktop toolbar: **"Take Screenshot"** (downloads a PNG), **"Copy to Clipboard"**.
  Mobile real device toolbar: **"Home"**, **"App Switcher"** (iOS Only), **"Developer Options"**,
  **"Take Screenshot"**, **"Rotate Device"**, **"Restart App"**, **"Device Settings"**,
  **"Tools"**, **"Throttle Network"**, **"Accessibility"**.
- Stop: click **"End"** in the toolbar -> the **"End Session"** dialog, where you set
  **"Test Name"** and **"Test Outcome"** ("Passed" or "Failed"), then save. Test name max
  "255 characters"; emojis unsupported. Editable later via "Test Results"; the pencil icon
  opens "Test Details" for editing.
- Lifetime: free tier "10 minutes from the time the session starts"; paid up to 6 hours;
  auto-end "after 15 minutes of inactivity". There is also a documented live-web-session
  idle rule: the session ends if there are "no active channels" for 90 seconds.
- Concurrency / queue: Sauce documents **"Real device queueing"** - devices are queued when
  all are in use; and "Queuing Tests on Sauce Labs" for automated runs.
- Failure behaviour: a live session that has not started can sit in a processing state
  (users report "live test status is processing"); the queue is the visible explanation.
- Auth: Sauce account; optional **"Sauce Connect Proxy"** tunnel for private networks;
  **"Virtual USB CLI"** / "Start Test Session" for physical-device file access.
- Empty state / onboarding: the platform nav is the onboarding - pick "Live" then
  "Cross Browser"; the device grid is browsable with no configuration required.
- Complaints: session timeouts and device queueing are the top complaints; "live test
  status is processing" with no ETA is a recurring confusion; real-device concurrency
  limits mean the device you want is often busy.

---

## 7. BrowserStack (Live, Automate, App Automate)

- Nav / structure: product switcher groups are **"Web Testing"** (with **"Live"**,
  **"Accessibility Testing"**, **"Test Companion"**, **"Low Code Automation"**, **"Percy"**,
  **"Custom Device Lab"**, **"Load Testing"**, **"Test Management"**, **"Test Management
  for Jira"**, **"Test Reporting & Analytics"**, and **"Automate"**) and
  **"Mobile App Testing"** (**"App Live"**, **"App Automate"**, **"App Accessibility
  Testing"**, **"Test Companion"**, **"App Percy"**, **"Custom Device Lab"**,
  **"App Low Code Automation"**, **"Test Management"**). Global: "Products", "Developers",
  "AI Agents", "Pricing", "Sign in", "Free Trial", **"Go to Dashboard"**.
- What it is called: a **"Live test session"** (Automate's unit is a test run; App
  Automate's is a run against an app build).
- How you get one (Live): sign in at browserstack.com/live, then on the Live dashboard
  select an OS/browser (desktop) or mobile OS + device + browser (mobile). Dashboard
  elements: an OS pane, an **address bar** (used to bookmark URLs), and a browser/device
  listing; hover a device to pick a browser. Docs do not expose one single canonical
  "start" button label - the session begins from the dashboard's device/browser selection
  grid.
- What the user sees to use it: the **"Live testing dashboard"**. In-session toolbar
  (desktop): **"Switch Browser"**, **"Recommendations"**, **"Local Testing"**,
  **"Record Session"**, **"Resolution"**, **"Zoom"**, **"Bookmarks"**, **"Capture a bug"**,
  **"Settings"**, **"Change Location"**, **"Screen Reader"**, **"Files & Media"**,
  **"Stop Session"**. Mobile adds **"DevTools"**, **"Show Home Screen"**, **"Rotate Device"**,
  **"Throttle Network"**, **"Device Information"**.
- Stop: **"Stop Session"** - "Stop the current test session".
- Cost / quota: browserstack.com/pricing. Live plans: **"Freelancer Plan"** $12.50/month
  (100 minutes of Live - Desktop & Mobile, 1 user/account), **"Desktop"** $29/month,
  **"Desktop & Mobile"** $39/month (marked "BEST VALUE"), **"Team"** $150, **"Team Pro"**
  $249, **"Team Ultimate"** $375, **"Volume"**, **"Enterprise"**. Pro tiers add
  "Test on 4 devices simultaneouly in one tab" (as written on the page). Automate plans
  are sold as "1 parallel test", "2 parallel tests", "5 parallel tests",
  "More than 5 parallel tests". The pricing page also lists an **"Idle Session Timeout
  Limit"** control; the exact default and the dashboard's remaining-minutes readout were
  **not confirmed from primary source**.
- Automate: the landing page says **"Welcome to Automate"**, **"New to Automate?"**,
  **"View Documentation"**, and **"Select your framework and language to proceed"** with
  framework tiles "Selenium", "Playwright", "Cypress", "JS Testing API", "Puppeteer".
  App Automate: **"Welcome to App Automate"** with "Choose a framework or device to get
  started" over "Maestro", "Appium", "Espresso", "XCUITest", "Flutter", "Detox",
  "Mobilewright".
- Auth: account plus per-product access tokens (username/access key) for the CLI/SDK path.
- Empty state / onboarding: the framework-tile selector ("Select your framework and
  language to proceed") is the empty state; the dashboard itself is a browsable grid of
  devices/browsers with no config needed for Live.
- Complaints: Live sessions are metered in minutes with an idle timeout, so long
  exploratory sessions get cut off; the device grid is large enough that finding a
  specific combination takes trial and error; users report the "Capture a bug" and
  "Bookmarks" controls are only on higher tiers.

---

## 8. ws-scrcpy and other web scrcpy clients

Full detail in `device-clients.md` in this folder. Summary of the most Stratum-relevant
findings:

- **Navigation: none.** ws-scrcpy has no dashboard. One page titled "Device list"; every
  other surface is a panel inside the stream view.
- **Getting a device: a list, not a button.** One row per adb device - manufacturer +
  model, serial, Android release version, SDK version, and a state dot whose tooltip is
  `State: <state>`. Row actions are "Start server" and "Kill server", plus a "proxy over
  adb" dropdown. Clicking a row opens the player in a new tab at
  `#!hostname=..&port=..&action=stream`.
- **Toolbar (exact):** "Power", "Volume up", "Volume down", "Back", "Home", "Overview",
  "Capture keyboard" checkbox. More-box: "Send as keys", "Bitrate:", "Max fps:",
  "I-Frame Interval:", "Max width:", "Max height:", "Fit", "Reset", screen-power
  "Mode <mode>", "Show quality stats", "Disconnect".
- **No session concept at all.** No TTL, no idle timeout, no countdown, no credits, no
  concurrency limit, no cost, no QR code, no accounts, no tokens. "Reaching the server
  URL is the entire credential."
- **No multi-user control.** No claim, no lock, no owner. Because there is one scrcpy
  server per device, a second viewer collides with the first.
- **Live view:** browser canvas decoding the scrcpy H.264 stream over one WebSocket
  (MSE, Broadway, TinyH264 or WebCodecs). No LIVE chip - only the state dot.
- **Failure:** no in-UI error state. Issue #348 "Blank video screen, adb shell works
  fine" (WebCodecs error); #385 iPhone connection error; #373 device locked after long
  idle; #372 lock-screen state at init. Issue #386 asks to bind the server to a specific
  IP because the default exposes the adb proxy to the network.
- Variants: **ws-scrcpy-web** (Docker image, WebCodecs-only, mDNS scan, plus `embed.html`
  and a public `WsScrcpy.startStream()` embed API); **ws-scrcpy-docker** (Shmayro);
  **scrcpy-web** (robotfishe, scrcpy + VNC in Docker, noVNC canvas); **scrcpy-webrtc**
  (waowave, WebRTC, beta).

## 9. DeviceFarmer STF (OpenSTF)

The most complete open-source reference for a multi-tenant remote device console.

- **Top-level nav (exact):** **"Control"**, **"Devices"** (access key "1"), **"Groups"**,
  **"Settings"**. Header adds Mail, Help, an admin-mode toggle, a language switcher and
  Sign Out.
- **Vocabulary:** device, device list, groups, control, automation, Inspector, Logs,
  Screenshots, File Explorer, Advanced, Info, ADB Keys, Access Tokens, reservation,
  booking, partition, lease.
- **Getting a device: the row status pill is the primary button.** The list page has an
  icons/details segmented control, search, column chooser, filters and sorting. Each row
  carries a pill whose label is derived from state: **"Use"** on an available device,
  **"Stop Using"** when you hold it, and read-only **"Connected"**, **"Disconnected"**,
  **"Offline"**, **"Unauthorized"**, **"Preparing"**, **"Busy"**, **"Automated"**,
  **"Maintenance"**. Clicking "Use" claims the device and routes to `#/control/<serial>`.
- **Start/stop and TTL:** claim = "Use"; release = "Stop Using", "Release reservation",
  "Release device", and (admin mode) releasing a device from its owner after a confirm.
  Default timeout **900 seconds** (provider `--group-timeout`, API `timeout: 900000` ms);
  a rebooted device stays claimed up to 2 minutes (`claimExpiresAt`); adb tunnels live
  **1 hour**. Leave reasons are shown verbatim: "You (or someone else) kicked the
  device.", "Someone stole your device.", "Device was kicked by automatic timeout.",
  "Device is not present anymore for some reason."
- **Quota:** no credits. Quota is group allocation - a group has a class ("standard" /
  "bookable"), a schedule, and a booked/available state. Automation leases renew on a
  timer (`timeout: 180000` ms, up to 73 minutes) and must be explicitly released.
- **How the user knows it is live:** an **11-colour state chip** on every row - using =
  blue, automation = violet, busy = orange, available = green, present = gray, preparing =
  yellow, unauthorized = red, offline = orange, absent = gray, maintenance = red - plus
  websocket banners **"Connected successfully."**, **"Socket connection was lost"**,
  **"Reconnecting..."**.
- **What the user sees to use it:** an embedded live screen (device media over WebSocket,
  H.264) with a toolbar: group dropdown, **"Portrait"** / **"Landscape"** (with "Current
  rotation: N"), **"Rotate Left"**, **"Rotate Right"**, **"Hide Screen"** / **"Show
  Screen"**, **"Stop Using"**. Device keys: Menu, Back, Home, App switch, Power, Camera,
  Volume, Advanced Input, Special Keys, and foldable postures "Fold" / "Unfold" / "Follow
  hinge". Other panes: Dashboard, Logs, Screenshots, Inspector, Automation, Advanced,
  File Explorer, Info. Inspector has **"Select element"** (highlights only, does not
  click) and **"Capture the UI hierarchy to browse elements and copy their locators."**
- **Multi-user:** exactly one owner. Everyone else sees "Busy" with the owner's name
  linked to their profile; admins can still open, control and release.
- **Credential step:** account sign-in ("Sign in to continue", optional LDAP), plus
  Settings -> ADB Keys ("Add ADB Key", "Add Key") and Access Tokens (bearer) for the
  REST API. Remote adb goes through a separate ADB gateway and the standalone `stc` CLI,
  which lists devices, reserves a free one, and tunnels local adb over HTTPS + WebSocket
  through the STF origin; each tunnel ends one hour after it opens.
- **Usage reporting:** `GET /api/v1/usage`, with `?format=csv` attaching `stf-usage.csv`
  (columns id, serial, model, manufacturer, platform, provider, email, name, usage,
  automation, start, end, durationSeconds, endReason).
- **Empty state / failure:** a "Nothing to show" component on an empty device list; the
  sign-in form; "Socket connection was lost"; admin-mode toast "Admin mode has been
  enabled."
- **Complaints:** "Android screen stream falls behind when a WebSocket viewer cannot keep
  up"; "The touch point on screen does not match the real devices screen"; "UI Touch
  Events Ignored and ADB Authentication Failure Across Multiple Devices"; "Closing the
  control session with a device focuses on the Search field"; "[UI/UX] Clicking on a
  user's Name in Settings -> Users triggers `mailto:` instead of the Email column";
  "WebSocket connection failed".

## 10. NetEase Airtest / AirtestIDE

- **Nav / vocabulary.** AirtestIDE is a desktop IDE, not a console. Platform tabs:
  **Game**, **Windows**, **Android**, **iOS**. Workflow: create -> run -> report. Objects
  are called devices, device farms, cabinets, clusters, scripts/tasks and reports (HTML
  with screen recordings). Poco is the companion framework for the UI widget hierarchy.
- **Getting a device:** the IDE device panel. USB: connect the cable, accept the phone
  prompt, press the **"refresh ADB button"**, select the device, press **"Connect"**.
  Remote: press the **"Remote Device Connection button"**, type `adb connect ip:port`
  into the address field, press the **"connect button"**. Wireless: `adb tcpip 5555` then
  `adb connect <phone IP>:5555`.
- **Fields:** only the remote adb address (`ip:port`) and port 5555. There is **no
  OS/region/headless/timeout/proxy/viewport form** in the IDE - it is a device list, not
  a provisioning form.
- **Failure:** documented fallbacks, not error screens - press the **"restart ADB
  button"** when USB detection fails; an "Android Connection FAQ" page.
- **Cloud / farm:** NetEase builds **AirLab** on top of Airtest (submit task
  configurations) and **DeviceFarm** (cabinets of physical devices plus **DeviceKeeper**,
  the device management system). DeviceKeeper "shows cluster online status, batch
  maintenance and monitoring", and the "real device cloud is integrated with our
  DeviceKeeper management system, making it convenient for testers to perform some
  manual testing work remotely on the web". No public pricing - procurement is a quote:
  "confirm the quotation and sign the contract", deposit first, payment after inspection.
- **Correction:** no NetEase primary source mentions a product called **"Pony"**; it is
  likely a mis-remembering of **Poco**. No evidence for "Pony" is claimed.

## 11. redroid (remote-android)

- **There is no UI.** The project ships images and docs only (`remote-android/redroid-doc`
  is the source of truth; `remote-android/redroid` does not exist).
- **Getting a device:** run a container -
  `docker run -itd --rm --privileged --pull always -v ~/data:/data -p 5555:5555 redroid/redroid:12.0.0_64only-latest`
  plus `modprobe binder_linux devices="binder,hwbinder,vndbinder"` and
  `modprobe ashmem_linux` on the host.
- **Config via container args:** `androidboot.redroid_width=1080`,
  `androidboot.redroid_height=1920`, `androidboot.redroid_dpi=480`. Defaults 720x1280 at
  320 dpi; 30 fps with GPU acceleration, 15 fps without.
- **Connection:** `adb connect localhost:5555` then `scrcpy -s localhost:5555` on the
  operator's own machine. The docs warn against publishing the adb port on a public
  network. An HTML5 / WebRTC frontend is only **planned** (a port of Cuttlefish's
  streaming stack) - it does not exist.
- **Lifetime / cost:** wholly container lifecycle; `--rm` deletes it on exit. No TTL, no
  credits, no status chip.

## 12. Genymotion SaaS

The reference for commercial "device as a service" pricing and live sharing.

- **Nav (docs sidebar):** **Home**, **Get Started** (Genymotion Desktop / Genymotion SaaS
  / Genymotion PaaS), **Usage** (Overview, Quickstart, Administration, Pricing, Deploy
  Applications, Customization, Collaboration Features, Connect to ADB, Automation
  Features), **Features**, **Tools & Plugins**, **Changelog**, **Help and Feedback**.
  In-app: Profile, Datacenter, **Virtual devices**, **Recipes**, **Hardware profiles**,
  **Images**, Documentation, API, Support, Administration, Status.
- **Getting a device:** the **Virtual devices** dashboard (historically "launchpad",
  cloud.geny.io/launchpad). A **recipe** = a hardware profile + an image. Filters: "All
  Recipes" / "Official Recipes" / "Custom Recipes" (same three for hardware profiles and
  images). Start via the "Start button" on the dashboard or **"START"** on a recipe card.
  Row actions on a running device: **"Display"**, **"Stop"**, **"Save recipe"**,
  **"Message owner"**.
- **Live view and sharing (the best-documented remote-control UX in this set):** the
  live view's left menu has **"Start Live session"**, **"Invite"**, **"Stop Live
  session"**; the owner sees a **"Live sessions"** tab on the Virtual devices dashboard;
  shared custom recipes expose a pasteable **"direct access link"**.
- **Cost / quota:** Pay-As-You-Go **$0.06 per minute per running virtual device**, no
  recurring fee; Unlimited $219/month per virtual device monthly, $179/month annual
  (18% off); Premium custom. Default PAYG concurrency **2 devices simultaneously**, more
  only via support; recipes unlimited. Administration shows **"Current usage:"** and
  **"Usage history:"**, the latter exporting "number of instances started and total
  runtime used per user" as **CSV or XLSX**. Group quotas: **"Allocated devices per
  group:"**, **"Use organization resources pool"**, **"Use parent resources pool"**.
- **Credential step:** sign up at account.geny.io/signup -> **"VERIFY EMAIL ADDRESS"** ->
  accept T&C -> sign in -> **"Plans & Billing"** -> **"SUBSCRIBE NOW"**. Default datacenter
  **"North America"**. A free 60-minute trial on request. **"Create a new Token"** /
  **"Revoke a Token"** in the API section.
- **Failure:** the canonical failure string is **"Connecting to your virtual device..."**
  that never resolves. Known causes: Safari 18+ (use Chrome/Chromium on macOS) and AI
  coding tools that cannot hold the WebRTC connection. Fixes: Ctrl+F5 force refresh, clear
  the Chrome cache, then "Request Technical Support". A separate article covers "The
  Virtual device takes a very long time to boot and is very slow".
- **Empty state / onboarding:** the Get Started hub with the 60-minute trial plus a
  Usage > Quickstart page.

## 13. LambdaTest / TestMu AI (manual real-device sessions)

- **Sidebar:** **"Real Devices"** -> **"Sessions"**. One unified history covers
  "Real Devices App Testing (App Live)" and "Real Devices Browser Testing (Browser
  Live)" on Android and iOS. The feature is newly launched; org enablement may require
  TestMu AI support.
- **List row fields (exact):** **"Test Name"**, **"Test ID"**, **"Session Type"**,
  **"Platform & Device"** (OS icon, model/name, OS version), **"Duration"**, **"Status"**,
  **"Performance Tag"**, **"Tags"**, **"Remark"**. Session Type values are "Browser
  Testing" vs "App Testing".
- **Status values:** "Passed", "Failed", "Completed" (the default when finishing).
- **Ending a session:** stop -> the **"Session Details"** modal -> **"Test Name"**,
  **"Status"**, optional **"Remark"** and **"Tag(s)"** -> **"Save & End Session"**;
  **"Cancel"** closes without terminating. The name stays renameable later; remarks and
  tags are not changeable after completion.


## 14. Firebase Test Lab (Google) - and its successor

- **Status warning (2026-12-23): Firebase Test Lab is being shut down.** Executions are
  supported "until September 30, 2027"; "The Firebase Test Lab console and API will be
  shut down" after that. The named successor is Google Cloud's **Developer Device
  Platform** - a "managed device farm" made of **Device Run**, **Device Streaming API**,
  **Agent skills** and **Device Catalog**. Unlike Test Lab, it requires billing.
- **Nav:** Firebase console left nav **"DevOps & Engagement"** -> **"Test Lab"**. Inside
  Test Lab the page views are **"Tests"** and **"Results"**; a finished test opens
  **"Results"** then a tab **"Screenshots"**. First-run path: **"Run Your First Test"** ->
  **"Run an Android Game Loop"**.
- **Getting a device: there is no device button and no live device.** You define a
  **test matrix** with sections **"Devices"**, **"Android API levels"**, **"Screen
  orientations"**, **"Locales"**, **"Test matrix label (optional)"**; **"Show advanced
  options"** reveals **"Test timeout"**, **"Test account credentials"**, **"Additional
  fields"**. Type entry buttons: **"Run an Instrumentation test"**, **"Run a Robo test"**,
  **"Run an Android Game Loop"**. The run button is **"Start N Tests"** (N = the number of
  valid matrix configurations).
- **Stop:** nothing to stop by hand - a run ends when it finishes or hits **"Test
  timeout"**. gcloud default `--timeout` is `15m`; hard limits 45 minutes on physical
  devices, 60 on virtual.
- **Cost / quota:** Spark allows "up to 15 test runs per day in total" (10 virtual, 5
  physical). Blaze adds 30 physical + 60 virtual minutes per day, then **$5/hour** per
  physical device and **$1/hour** per virtual device. Billing is per-minute, rounded up,
  and only execution time is charged. The interactive real-device path - **Android Device
  Streaming, powered by Firebase** - is 30 no-cost minutes per project per month, then
  **15 cents** per additional minute.
- **Liveness:** a pending test shows a blue clock icon that becomes a green check when
  finished. Statuses are **Passed**, **Failed**, **Inconclusive**, **Skipped**.
- **What the user sees:** no embedded live view. Results carry "test logs, screenshots,
  and videos"; Robo results add an **activity map**.
- **Auth:** Google account plus Firebase project IAM requiring **"Editor"** or
  **"Owner"**; granular Test Lab roles can be scoped to console/Studio vs the gcloud CLI.
  CLI: `gcloud auth login`, `gcloud config set project PROJECT_ID`.
- **Complaints:** Stack Overflow "Firebase test lab displaying the message about
  exceeding quota", "Recorded Robo Test fails to execute any actions", "Firebase Services
  not working with Firebase Test Lab devices due to the APK is bad".

## 15. AWS Device Farm

- **Nav (exact):** **"Mobile device testing"** (Projects), **"Remote access"** (Sessions),
  **"Device catalog"** (Device characteristics), **"Automatic tests"** (Test runs),
  **"Private devices"**.
- **Getting a device:** console -> **Mobile device testing** -> **Projects** -> open
  project -> **"Remote access"** tab -> **"Create remote access session"** -> pick a
  device -> **"Session name"** -> optional **"Select applications"** -> optional
  **"Advanced Configuration"** with an http/s **"Device Proxy"** -> **"Confirm and start
  session"**. Private devices: **"Remote access"** -> **"Start a new session"** ->
  **"Choose a device"** with a **"Private device instances only"** filter -> **"Confirm
  and start session"**.
- **Correction:** there is no "Test Locust" device-selection widget in AWS Device Farm.
  Device choice is a searchable list plus **device pools** (curated "top devices").
- **Vocabulary:** project, test run, remote access session, session, device slot, device
  pool, private device instance, device proxy, artifacts.
- **Lifetime:** the session "has a maximum length of 150 minutes"; no documented stop
  button; it also closes after **2 minutes of inactivity**.
- **Cost / quota:** **$0.17 per device-minute** for physical Android or iOS and the same
  for remote access; unlimited plans **$250 per Android or iOS slot monthly** (a slot =
  a concurrent session); private device dedicated plans from **$200 per month**; trial
  1,000 free device minutes. Fixed service quotas that cannot be adjusted:
  **"AWS Device Farm concurrent remote access sessions" = 5 per account**,
  **"device slots" = 250**, **"projects" = 250**. Retention: apps and files 30 days;
  session logs and captured video 400 days.
- **How the user knows it is live: the only explicit countdown in the whole set.** "As
  soon as the device that you requested for a remote access session becomes available,
  the console displays the device screen." A **"Time left"** field sits in the top-right
  corner above the device. An actions menu sits on the left-hand side of the device.
- **What the user sees:** an embedded live device screen driven by mouse, touchpad and
  local keyboard. Android gets **Home**, **Back** and **Switch apps**; iOS gets **Home**.
  Documented limitation: "The swipe action works based on starting and ending
  coordinates of your click. This means a three or more point swipe does not work."
  **Device Connect** makes the remote device appear to local adb as a local device.
- **Auth:** AWS credentials + IAM (create an AWS IAM policy, enable Device Farm, set up
  the AWS CLI), scoped to a project. A Device Proxy can be injected per session for
  private-network reachability.
- **Failure / complaints:** AWS re:Post "Device Farm ending remote access session stuck
  on pending"; Stack Overflow "Failed to create WDA session issue in AWS Device Farm using
  appium with python"; "How to install an upload/app into Device Farm remote session".
  Apps expire after 30 days with no warning in the flow.

## 16. Samsung Remote Test Lab

- **Nav:** site side menu **"My Test Lab"**, **"Reservations"**, **"Usage History"**,
  **"Device List"** expanding to **"All Devices"**, **"Galaxy A"**, **"Galaxy S"**,
  **"Galaxy Z"**, **"Galaxy F / M / Note"**, **"Galaxy Tab"**, **"Galaxy Watch"**,
  **"16KB Page Size"**, **"TV"**. Docs menu: "About Remote Test Lab", "FAQ", "Get Started
  with Web Client", "Tests on Devices", "Device View", "Remote Test Lab for TV", "SDB
  Guide".
- **Getting a device:** the product page lists devices from all locations by default;
  "To filter the devices by location, select 1 or more locations from the buttons above
  the device list". A **"Search bar"** filters by model name. **"All Devices"** gives a
  list view with filters for location, display type, model name, OS version and device
  name. To reserve: "select the device and OS version you want to test, and define the
  reservation duration. To begin the testing session, select **Start**."
- **Vocabulary:** device, device location, reservation, session, credit, OS version, web
  client, logs.
- **Start / stop:** the reservation length is chosen up front; there is no idle auto-stop
  and no per-session stop button. "The RTL Web Client opens in a new window", and "If you
  have reserved multiple devices, each device opens within its own tab in the RTL Web
  Client window." Application-level start/stop exists in the **Applications** panel:
  **"Start"**, **"Stop"** ("The device returns to its home screen."), **"Install App"**
  (browse for an APK, or drag and drop an APK onto the device screen), **"Uninstall"**,
  **"Refresh"**.
- **Cost / quota:** "20 credits are provided to each Samsung Developer user every day."
  "With 1 credit, users can use the Remote Test Lab service for 15 minutes." **Minimum
  reservation: 30 minutes (2 credits)**. **Maximum reservation: 10 hours a day (40
  credits)**. Unused time is refunded proportionally: "If you end your session before the
  full time of your reservation, credits proportional to the unused time are returned to
  you." No cash charge.
- **What the user sees:** live device screen with "Screen streaming and event injection in
  real-time". Side menu: **Device Information** (model, firmware version, screen
  resolution, OS version), **Languages**, **Applications**, **Clipboard**. Settings bar:
  **Input Mode** (Touch / S Pen; S Pen button press = Ctrl key, hover = Shift key),
  **Rotate** (90 degrees counterclockwise per click), **Folding** (folded / unfolded / Flex
  Mode), a **Screen Quality** slider, and a **Logs** button.
- **Auth:** a Samsung Developer account; Google Chrome is the recommended browser. No API
  key in the flow. A separate **SDB Guide** covers the device bridge.
- **Failure / complaints:** Samsung states it plainly - "Sometimes, the connection with
  the device will be interrupted, which may seem like the connection with the device is
  disconnected." Quality depends on distance from the server, data rate, traffic and
  local firewall policy. Forum: "Samsung Remote Test Lab: USA and UK servers
  malfunctioning. Support not helping". Stack Overflow: "Connection stuck while using
  Samsung Remote Test Lab".
- **Coverage gaps:** LambdaTest's real-device console UI and HeadSpin were not captured
  from primary sources (HeadSpin's docs page is an unrendered JS shell), so no labels are
  claimed for them.


---

## Cross-cutting answers

### How does a first-time user become productive?

The strongest pattern is a **runnable artifact, not a config form**.

- Browserbase: a **"Playground"** with templates; press "Run", then "Live View". The
  first-run loop is Run -> Watch -> Stop -> "View Session". One API key, right side of the
  overview dashboard.
- Browserless: three playgrounds as first-class nav items - **"BrowserQL Editor"**,
  **"BaaS Debugger"**, **"REST API Playground"** - plus "Code Generator" and "Agent".
  The product is its own tutorial.
- Apify: **"Suggested Actors for you"** fills the empty Dashboard, and **"Apify AI"**
  takes a plain-English job description and picks/starts the Actor for you.
- Sauce Labs / BrowserStack: the device+OS grid is itself the empty state. Click a device,
  get a live view. Nothing to configure first.
- Playwright Workspaces: **"Try Playwright Workspaces for free"** free tier + an Azure
  resource-creation flow; no manual browser surface at all.
- Browserless free plan: "1,000 units/month" - free tier is the activation path.
- AWS Device Farm: the wizard itself - **"Create remote access session"** with a device
  picker, a **"Session name"** field and a **"Confirm and start session"** button. It
  asks for almost nothing, which is why it is a good first-run shape.
- Samsung Remote Test Lab: **"My Test Lab"** is literally the landing page, and the
  device list is right there with a search bar. The reservation flow ("select the
  device and OS version you want to test, and define the reservation duration") is the
  only form in the product.
- Firebase Test Lab: the opposite - **"Run Your First Test"** -> **"Run an Android Game
  Loop"** is a guided path, but it configures a *test matrix*, not a device, and it
  produces artifacts rather than something you can look at.
- Selenium Grid: the counter-example. No button, no playground, no empty state. The user
  must already know the WebDriver protocol. (Selenium's own docs spend their effort on
  "Components", "Configuration", "Architecture" - infra vocabulary, not tasks.)
- STF: the device list *is* the product. The empty list says "Nothing to show" and the
  first useful action ("Use") is on the row.

Takeaway for Stratum: a first-run "Playground"-style one-click that produces a *visible
live surface* is the pattern that wins. The first 60 seconds must produce something the
user can watch, not something they configured.

### How is infrastructure hidden behind user words?

Exact word pairs, per product:

| Product | Infrastructure concept | User-facing word |
|---|---|---|
| Browserbase | container/VM running Chromium | **browser session** ("a single browser instance running in the cloud") |
| Browserless | container running Chromium | **session** / **browser session** |
| Browserless | compute time | **units** ("the billing currency for all activity") |
| Browserless | node/worker | **Active Browsers** |
| Sauce Labs | rented desktop or physical phone | **live testing session** |
| Sauce Labs | emulated device | **Mobile Virtual** vs **Mobile Real** |
| Sauce Labs | tunnel | **Sauce Connect Proxy** |
| BrowserStack | rented device/browser | **Live test session** |
| BrowserStack | device farm | **real devices** ("35,000+ real devices") |
| Apify | serverless scraper container | **Actor** / **Actor run** |
| Apify | scheduled job | **Task** / **Schedules** / **Saved tasks** |
| Selenium Grid | browser process on a host | **node**; the session is a **session** |
| Playwright Workspaces | managed browser pool | **workspace** |
| Playwright Workspaces | the run | **browser session** |
| ws-scrcpy | scrcpy server on the phone | **device** (row in a **"Device list"**) |
| ws-scrcpy | the browser player tab | **stream** (`#!hostname=..&action=stream`) |
| DeviceFarmer STF | a phone in the rack | **device**; a set of them is a **group** |
| DeviceFarmer STF | holding a device | **"Use"** / **"Stop Using"** |
| DeviceFarmer STF | a reserved slot | **reservation** / **booking** / **lease** |
| DeviceFarmer STF | the live screen | **Control** page, panes "Dashboard", "Inspector" |
| Airtest | the IDE device list | **device**; the farm is a **cabinet** / **cluster** |
| Airtest | automation | **script** / **task** / **report** |
| redroid | the container | nothing - there is no UI at all |
| Genymotion | an emulated phone | **virtual device** (built from a **recipe**) |
| Genymotion | a shared device | **Live session** with an **"Invite"** action |
| AWS Device Farm | a rented phone | **remote access session**; the hardware is a **device slot** |
| AWS Device Farm | a shelf of phones | **device pool** |
| AWS Device Farm | your own phone in the cloud | **private device instance** |
| AWS Device Farm | reaching a private network | **Device Proxy** |
| Samsung RTL | time on a device | **credit** (1 credit = 15 minutes) |
| Samsung RTL | booking a device | **reservation** |
| Firebase Test Lab | a spread of configs | **test matrix** |
| Firebase Test Lab | one run | a **test** with status Passed/Failed/Inconclusive/Skipped |

Three more patterns worth copying:
1. **Never say container, VM, or container-runtime.** Say "browser session" (Browserbase),
   "session" (Browserless), "Actor" (Apify), "virtual device" (Genymotion), "device"
   (STF). The noun should be the *thing you use*.
2. **Split "real" from "simulated" as a first-class tab, not a footnote.**
   Sauce Labs: "Mobile Real" vs "Mobile Virtual". BrowserStack: "real devices" vs
   desktop browsers. Users need to know which kind of thing they are driving *before* they
   start, because the answer changes what the session can prove.
3. **The "take this device" affordance should be the row itself.** STF's primary button
   is the state pill on the row - it is simultaneously the label ("Use"), the status
   ("Busy"), and the action ("Stop Using"). One control, three jobs. That is a very cheap
   pattern to copy and it removes the whole "which button do I click" class of confusion.

### How is "this needs a credential from you" expressed?

Per product, the exact mechanism:

- Browserbase: an inline **API key on the project overview page, on the right side**.
  Sent as a header `x-bb-api-key`. No separate connect step - the key is a dashboard
  artifact you copy.
- Browserless: an inline **"API Key"** section on the account home page with
  **"Manage API keys"** -> **"Create API key"** -> name -> confirm. Token shown
  **"only once, at creation time"**; up to 20; **"Revoke"** is explicit; you cannot revoke
  your last token. Passed as `?token=` query parameter.
- Playwright Workspaces: **Azure RBAC** - "Owner", "Contributor", or classic admin roles -
  plus **"Manage access tokens (Playwright)"**. The credential is a cloud IAM grant, and the
  docs put the role requirement in **Prerequisites**.
- Selenium Grid: **no credential at all** on the UI. WebDriver capabilities only. (Also
  no install step - `docker compose up`.)
- Apify: **OAuth at signup** ("Continue with Google", "Continue with GitHub") plus per-run
  **"API"** button that reveals the equivalent API call. The credential is implicit in the
  account; the explicit copy-paste credential is opt-in.
- Sauce Labs: account plus an **optional** **"Sauce Connect Proxy"** for private networks.
  The optionality is explicit in the form ("(Optional)"), not hidden behind a toggle.
- BrowserStack: account plus per-product access token for CLI/SDK; the Live dashboard
  needs no token at all. The console is zero-credential, the API is token-gated.
- Device farms, per product:
  - **Firebase Test Lab:** Google account + Firebase project IAM. The console needs
    **"Editor"** or **"Owner"** on the project; the CLI needs `gcloud auth login` plus
    `gcloud config set project PROJECT_ID`. The credential is a *cloud IAM grant*, and it
    appears in **Prerequisites**, not in a form.
  - **AWS Device Farm:** AWS account + IAM. The docs' own sequence is "create an AWS IAM
    policy", "enable AWS Device Farm", "set up the AWS CLI" - i.e. a documented setup
    wizard in prose, not a UI step. A separate **"Device Proxy"** is an *optional*
    per-session field for private networks.
  - **Samsung Remote Test Lab:** just a Samsung Developer account and Google Chrome. No
    API key anywhere in the flow - the lowest-credential device product of the set.
  - **LambdaTest / TestMu AI:** account plus, for some organisations, a support-enabled
    org flag before the Real Devices menu appears.
- ws-scrcpy: **no credential step at all.** The server URL is the credential - anyone who
  reaches it can drive any device. Issue #386 asks for binding to a specific IP because
  the default exposes the adb proxy. This is the cautionary tale: "no credential" is not
  a design choice to copy, it is a missing feature.
- DeviceFarmer STF: **three separate credential surfaces** - account sign-in
  ("Sign in to continue", optional LDAP), Settings -> ADB Keys ("Add ADB Key", "Add Key")
  for device trust, and Access Tokens (bearer) for the REST API. Then a **fourth**,
  entirely separate step for remote adb: the ADB gateway plus the `stc` CLI, which
  tunnels local adb over HTTPS + WebSocket through the STF origin and expires after one
  hour.
- Airtest: **adb-level trust only** - the phone's own "Allow USB debugging" prompt.
  The IDE needs no account to attach a device.
- redroid: **adb only**, and the docs explicitly warn against publishing the adb port.
- Genymotion: **signup -> "VERIFY EMAIL ADDRESS" -> accept T&C -> sign in -> "Plans &
  Billing" -> "SUBSCRIBE NOW"**, plus a datacenter choice (default "North America"),
  plus **"Create a new Token"** / **"Revoke a Token"** in the API section.
- LambdaTest / TestMu AI: account plus a session-level "Session Details" modal; the
  org-level feature may need TestMu AI to be enabled before the menu item appears.

Takeaway for Stratum: three distinct expressions exist, and the right one depends on who
the credential comes from:
1. **Inline field on the resource's own page** (Browserbase's API key next to the project).
2. **A named, revocable, multi-token manager** (Browserless "API Keys" with Create/Copy/
   Revoke and a 20-token cap) - best when several machines/services each need their own.
3. **A cloud IAM prerequisite plus a separate tunnel for the live stream** (device farms).
   The credential and the *connection* are two different things and the UI must not
   conflate them.
Optional credentials should be labelled "(Optional)" inline in the form (Sauce Labs), not
hidden behind a settings page.

### Most common onboarding complaints in these categories

Real, findable complaints:
1. **"Which product do I even start with?"** - Browserbase has one API key spanning
   browsers, search, fetch, functions, identity, Stagehand, Director, Agents and MCP.
   dev.to: "Your Quickstart Should Not Ask Me to Choose a Product First". r/LLMDevs: a
   developer burned ~40 minutes on a Stagehand quickstart before discovering the CLI path
   was what they needed.
2. **"The Console does not load."** - r/apify "CANNOT ACCESS THE CONSOLE"; Apify's own
   status page has published "Degraded performance of Apify Console UI" incidents.
3. **"My session died / my run is stuck."** - Browserbase requires a keep-alive CDP
   heartbeat every 5 minutes or the connection closes after 10 minutes idle, and a crashed
   script reports as "COMPLETED" rather than "ERROR" - so users cannot tell a crashed run
   from a clean one. Apify runs can sit in RUNNING with no obvious recovery.
4. **"I want the device/browser I want but it is busy."** - Sauce Labs documents
   "Real device queueing"; users report live tests stuck in "processing" with no ETA.
5. **"It timed out mid-exploration."** - Sauce auto-ends after "15 minutes of inactivity";
   BrowserStack sells an "Idle Session Timeout Limit" control; Browserless bills
   reconnects as new 30-second increments, so a reconnect loop silently burns units.
6. **"The live view is a picture, not a browser."** - Selenium Grid's LiveView is
   VNC-based and password-gated ("LiveView (VNC) Password"); Playwright Workspaces has
   no interactive live surface at all, only traces and recordings. For an agent-driven
   product this is the sharpest gap.
7. **"I cannot start anything from the UI."** - Selenium Grid's web UI is read-only; you
   must curl `POST /session`. Users consistently ask for a start button.
8. **Billing units are opaque.** - Browserless charges 1 unit per 30 seconds rounded up,
   plus proxy units per MB and 10 units per CAPTCHA, and rejects requests with `401` when
   out of units. The complaint is that the meter and the failure mode are in different
   places: check the "Cloud Subscription" card *before* a long run, not after a 401.
9. **Tooling drift.** - ws-scrcpy issues show the recurring friction is `adb connect`:
   users must run `adb connect <host>:<port>` manually on the server for every session
   and ask for auto-connect via a URL query parameter (NetrisTV/ws-scrcpy#47), plus
   "IOS device not listing" (#335) and "failed to spawn adb process" (#77). STF's answer
   is the `stc` CLI: "list all available android devices", "reserve a free device", and
   "tunnel local adb over HTTP and WebSocket" - the tunnel then dies after one hour and
   the device is released automatically.
10. **The device was already taken.** STF surfaces this as **"Busy"** with the owner's
    name linked to their profile, and the leave reasons are written in the user's own
    words - "Someone stole your device.", "You (or someone else) kicked the device.",
    "Device was kicked by automatic timeout." The device-console equivalent of a 429.
11. **The stream is not the screen.** STF complaints: "Android screen stream falls behind
    when a WebSocket viewer cannot keep up"; "The touch point on screen does not match
    the real devices screen"; "UI Touch Events Ignored and ADB Authentication Failure
    Across Multiple Devices"; ws-scrcpy #348 "Blank video screen, adb shell works fine".
    Users have no way to tell a latency problem from an input-mapping problem from a
    decoder problem - all three look like "the remote thing is broken".
12. **The device booted but never came up.** Genymotion's canonical failure is the
    forever-loader "Connecting to your virtual device...", with Safari 18+ incompatibility
    and AI coding tools unable to hold the WebRTC connection. The fix path (Ctrl+F5,
    clear cache, contact support) lives in a support article, not in the UI.
13. **Two people, one device.** Genymotion's answer is the best of the set: a **"Live
    session"** with **"Start Live session"** / **"Invite"** / **"Stop Live session"** and
    a **"Message owner"** row action - i.e. ownership is a first-class, transferable
    object. ws-scrcpy has nothing here at all: one scrcpy server per device means a
    second viewer simply collides with the first.
14. **The end of the session is not modelled.** Device Farm's complaint title is the
    whole problem - "ending remote access session stuck on pending" (AWS re:Post). The
    user asked to stop, and the UI cannot tell them the stop is in progress, let alone
    done. Samsung's version is "Sometimes, the connection with the device will be
    interrupted, which may seem like the connection with the device is disconnected" -
    i.e. the user cannot tell a dead link from a deliberate end.
15. **Queues and concurrency are invisible.** Device Farm caps concurrent remote access
    sessions at 5 per account and Sauce documents "Real device queueing", but neither
    surfaces a "waiting for a device" state with a position or an ETA. A queued request
    looks identical to a hung one.

The pattern across all nine: **the failure that hurts is the one the UI does not explain
at the moment it happens** - a dead session, a queued device, a silent 429, a 401 that
means "no units" rather than "bad token", a run that says COMPLETED when it actually
crashed.

---

## URLs used

### Browserbase
- https://docs.browserbase.com/ - docs index, card labels
- https://docs.browserbase.com/llms.txt - full page index
- https://docs.browserbase.com/platform/browser/getting-started/create-browser-session.md - create body fields, connect URL
- https://docs.browserbase.com/platform/browser/long-sessions/timeouts.md - timeout, keepAlive, 6-hour cap
- https://docs.browserbase.com/platform/browser/observability/session-live-view.md - live view, iframe, debugger URLs
- https://docs.browserbase.com/platform/browser/observability/observability.md - inspector panels, failure labels
- https://docs.browserbase.com/platform/browser/getting-started/manage-browser-session.md - status values PENDING/RUNNING/COMPLETED/TIMED_OUT/ERROR
- https://docs.browserbase.com/optimizations/concurrency/overview.md - concurrency limits, 429 headers
- https://docs.browserbase.com/welcome/getting-started.md - dashboard nav, playground flow
- https://www.browserbase.com/pricing - plan names, browser hours, per-session minutes
- https://www.reddit.com/r/LLMDevs/comments/1vn530v/confused_about_browserbase_product_lines - product confusion complaint
- https://www.reddit.com/r/AiAutomations/comments/1rra5ox/which_ai_automation_tools_made_it_past_the_pilot - engineering cost complaint
- https://dev.to/forefront_show_d4c7424e43/your-quickstart-should-not-ask-me-to-choose-a-product-first-4d9e - quickstart should not ask product choice

### Browserless
- https://docs.browserless.io/ - docs index and card labels
- https://docs.browserless.io/llms.txt - docs section index page
- https://docs.browserless.io/overview/llms.txt - account/platform page list
- https://docs.browserless.io/baas/quick-start.md - websocket CDP connection, token query param, regional hosts
- https://docs.browserless.io/baas/session-management/standard-sessions.md - standard session rules, plan timeouts
- https://docs.browserless.io/baas/session-management/persisting-state.md - POST /session body fields, ttl, stop URL
- https://docs.browserless.io/overview/dashboard.md - sidebar sections, status cards, Units meter
- https://docs.browserless.io/overview/api-keys.md - API key create/copy/revoke flow
- https://docs.browserless.io/overview/unit-consumption.md - units, 30-second increments, 401 on empty
- https://docs.browserless.io/overview/account - page list (404 on exact path)

### Playwright Workspaces / Azure App Testing
- https://learn.microsoft.com/en-us/azure/app-testing/ - doc tree nav, Playwright Cloud Browsers MCP
- https://learn.microsoft.com/en-us/azure/app-testing/playwright-workspaces/overview-run-playwright-tests-at-scale - parallel remote browsers, regions
- https://learn.microsoft.com/en-us/azure/app-testing/playwright-workspaces/quickstart-observability-with-playwright-workspaces - observability, session recordings, RBAC prerequisites
- https://playwright.cloud/ - checked, unrelated consultancy

### Selenium Grid
- https://www.selenium.dev/documentation/grid/ - doc nav sections
- https://www.selenium.dev/documentation/grid/getting_started/ - web UI at :4444, se: metadata
- https://www.selenium.dev/documentation/grid/configuration/ - configuration options index page
- https://www.selenium.dev/documentation/grid/configuration/toml_options/ - session-request-timeout, max-sessions examples
- https://github.com/SeleniumHQ/selenium/tree/trunk/javascript/grid-ui - grid-ui source tree
- https://github.com/SeleniumHQ/selenium/blob/trunk/javascript/grid-ui/src/App.tsx - routes Overview Sessions Help screens
- https://github.com/SeleniumHQ/selenium/blob/trunk/javascript/grid-ui/src/components/NavBar/NavBar.tsx - nav item labels
- https://github.com/SeleniumHQ/selenium/blob/trunk/javascript/grid-ui/src/components/LiveView/LiveView.tsx - LiveView VNC password dialog, rejection errors
- https://github.com/SeleniumHQ/selenium/blob/trunk/javascript/grid-ui/src/components/TopBar/TopBar.tsx - top bar aria labels
- https://www.selenium.dev/blog/2025/ - checked, no Grid Lite product

### Apify
- https://docs.apify.com/platform/console - full left-nav inventory, shortcuts
- https://docs.apify.com/actors/running - Input tab, Start, Output, Export, API
- https://docs.apify.com/actors/running/runs-and-builds - run vs build terminology
- https://docs.apify.com/platform/storage - storage types and data formats
- https://status.apify.com/incidents/wbzs7mxgjty2 - degraded console UI incident
- https://www.reddit.com/r/apify/comments/1v63ia4/cannot_access_the_console - console access complaint

### Sauce Labs
- https://docs.saucelabs.com/web-apps/ - product nav menu
- https://docs.saucelabs.com/web-apps/live-testing/live-cross-browser-testing/ - Cross Browser form fields and toolbar
- https://docs.saucelabs.com/mobile-apps/live-testing/live-mobile-app-testing - Start Test, End Session dialog, timeouts
- https://support.saucelabs.com/s/article/Real-device-queueing - real device queueing behaviour
- https://support.saucelabs.com/s/article/Time-Limits-and-Timeouts-for-Real-Devices-and-Virtual-Devices - session time limits
- https://docs.saucelabs.com/dev/error-messages - error message reference
- https://www.reddit.com/r/usertesting/comments/1wjdrsq/live_test_status_is_processing/ - live test processing status complaint

### BrowserStack
- https://www.browserstack.com/docs/live - Live product nav, feature tiles
- https://www.browserstack.com/docs/live/get-started/launch-dashboard - dashboard panes, device selection
- https://www.browserstack.com/docs/live/get-started/test-websites - in-session toolbar labels, Stop Session
- https://www.browserstack.com/docs/live/bookmarks - bookmarks, plan gating
- https://www.browserstack.com/docs/automate - Welcome to Automate, framework tiles
- https://www.browserstack.com/docs/app-automate - App Live / App Automate nav, framework tiles
- https://www.browserstack.com/pricing - Live plan names, minutes, parallel test tiers

### Open-source device clients (ws-scrcpy, STF, Airtest, redroid, Genymotion)
- https://github.com/NetrisTV/ws-scrcpy - ws-scrcpy project README page
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/googDevice/toolbox/GoogToolBox.ts - toolbar button set
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/googDevice/toolbox/GoogMoreBox.ts - more box toolbar fields
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/client/BaseDeviceTracker.ts - device row link and stream URL
- https://github.com/NetrisTV/ws-scrcpy/blob/master/src/app/googDevice/client/DeviceTracker.ts - device row rendering
- https://github.com/NetrisTV/ws-scrcpy/blob/master/config.example.yaml - server config options
- https://github.com/NetrisTV/ws-scrcpy/issues/348 - blank video screen report
- https://github.com/NetrisTV/ws-scrcpy/issues/354 - web-side adb connect request
- https://github.com/NetrisTV/ws-scrcpy/issues/386 - bind to specific IP request
- https://github.com/bilbospocketses/ws-scrcpy-web - successor client README
- https://github.com/robotfishe/scrcpy-web - scrcpy plus VNC Docker web view
- https://github.com/DeviceFarmer/stf - STF README and app source
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/ui/AppLayout.tsx - top-level nav labels
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/device-list/cells.tsx - row status button
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/core/devices/enhance.ts - state to label tables
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/ui/device-state.ts - state colour mapping
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/control/ControlPage.tsx - control pane tabs
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/control/device-control/DeviceToolbar.tsx - control toolbar buttons
- https://github.com/DeviceFarmer/stf/blob/master/res/app/src/features/control/device-control/DeviceControlPanel.tsx - device key buttons
- https://github.com/DeviceFarmer/stf/blob/master/res/common/lang/po/stf.de.po - exact English UI strings
- https://github.com/DeviceFarmer/stf/blob/master/doc/device-states.md - state semantics, timeouts
- https://github.com/DeviceFarmer/stf/blob/master/doc/API.md - reservations, leases, usage CSV
- https://github.com/DeviceFarmer/stf/blob/master/doc/adb-gateway.md - stc tunnel, one hour TTL
- https://github.com/AirtestProject/Airtest - Airtest and Airlab README
- https://github.com/AirtestProject/Poco - Poco UI automation README page
- https://airtest.doc.io.netease.com/en/ - Airtest docs index
- https://airtest.doc.io.netease.com/en/IDEdocs/3.2device_connection/1_android_phone_connection/ - IDE connect buttons and fields
- https://airtest.doc.io.netease.com/en/commercial/commercial/ - DeviceFarm, DeviceKeeper, Airlab
- https://github.com/remote-android/redroid-doc - redroid run and adb docs
- https://docs.genymotion.com/saas/ - SaaS console menu labels
- https://docs.genymotion.com/usage/saas/basic_steps/ - virtual devices dashboard, recipes
- https://docs.genymotion.com/usage/saas/collaboration - live session sharing flow
- https://docs.genymotion.com/usage/saas/admin_interface - usage and group quotas
- https://www.genymotion.com/pricing/ - SaaS per-minute pricing
- https://support.genymotion.com/hc/en-us/articles/15006454206877-How-many-devices-can-I-run-simultaneously - concurrent device limit article
- https://support.genymotion.com/hc/en-us/articles/29894365250845-The-display-is-stuck-at-Connecting-to-your-virtual-device-and-I-can-t-access-the-device - stuck loader text

### LambdaTest
- https://lambdatest.com/support/docs/real-device-cloud/ - real device cloud onboarding

### Device farms
- https://firebase.google.com/docs/test-lab/android/firebase-console - Firebase console Test Lab flow and buttons
- https://firebase.google.com/docs/test-lab/android/instrumentation-test - console path, Tests and Results tabs
- https://firebase.google.com/docs/test-lab/android/analyzing-results - execution status labels
- https://firebase.google.com/docs/test-lab/android/command-line - gcloud run flow and flags
- https://firebase.google.com/docs/test-lab/usage-quotas-pricing - quota, minutes and per-hour rates
- https://firebase.google.com/docs/test-lab/android/android-device-streaming - real device streaming setup
- https://firebase.google.com/docs/test-lab/migrate-faq - shutdown date and successor
- https://docs.cloud.google.com/sdk/gcloud/reference/beta/firebase/test/android/run - gcloud flags and timeout limits
- https://support.google.com/firebase/answer/6386654 - Firebase help redirect to instrumentation doc
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/what-is-device-farm.html - console section and tab names
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/how-to-create-session.html - remote access session steps
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/how-to-use-session.html - Time left, actions menu, device buttons
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/sessions.html - session concepts and retention
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/how-to-create-test-run.html - test run wizard labels
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/create-test-run-using-private-devices.html - private device session flow
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/devices.html - device pools, device catalog
- https://docs.aws.amazon.com/devicefarm/latest/developerguide/service-quotas.html - concurrency and slot quotas
- https://aws.amazon.com/device-farm/pricing/ - per device-minute pricing
- https://developer.samsung.com/remotetestlab/docs/get-started-with-web-client - device list, reservation, Start button
- https://developer.samsung.com/remotetestlab/docs/about-remote-test-lab - credit policy and restrictions
- https://developer.samsung.com/remotetestlab/docs/tests-on-devices - side menu and Applications panel
- https://developer.samsung.com/remotetestlab/docs/device-view - settings bar, input mode, logs
- https://developer.samsung.com/remotetestlab/docs/faq - FAQ entry list
- https://www.testmuai.com/support/docs/getting-started-with-mobile-app-real-time-testing/ - Real Time nav and Start button
- https://repost.aws/questions/QUitmyGsjFRuqNJF8FITS49w/device-farm-ending-remote-access-session-stuck-on-pending - session stuck on pending complaint
- https://stackoverflow.com/questions/69020850/failed-to-create-wda-session-issue-in-aws-device-farm-using-appium-with-python - WDA session failure complaint
- https://stackoverflow.com/questions/55965389/how-to-install-an-upload-app-into-device-farm-remote-session - app install complaint
- https://github.com/AppiumTestDistribution/appium-device-farm/discussions/1730 - session closes after 2min inactivity
- https://forum.developer.samsung.com/t/samsung-remote-test-lab-usa-and-uk-servers-malfunctioning-support-not-helping/21723 - RTL servers malfunctioning complaint
- https://stackoverflow.com/questions/51021407/connection-stuck-while-using-samsung-remote-test-lab - RTL connection stuck complaint
- https://stackoverflow.com/questions/62120012/firebase-test-lab-displaying-the-message-about-exceeding-quota - exceeding quota complaint thread
- https://stackoverflow.com/questions/64670658/recorded-robo-test-fails-to-execute-any-actions - Robo recorded test complaint
- https://ui.headspin.io/docs - HeadSpin docs shell, content not rendered
