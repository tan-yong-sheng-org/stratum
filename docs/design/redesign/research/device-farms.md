# Device farms and remote device products - UX reference

Slice for the Stratum UI redesign. Researched 2026-12-23 against primary sources only (official docs, official console help pages, official pricing pages, official forums). Labels quoted verbatim; where a label could not be verified it is marked "not found".

---

## 1. Firebase Test Lab (Google)

**STATUS WARNING (2026-12-23): Firebase Test Lab is being shut down.** The Firebase Test Lab deprecation FAQ states executions are supported "until September 30, 2027" and "The Firebase Test Lab console and API will be shut down" after that. The named successor is Google Cloud's **Developer Device Platform**, a "managed device farm" whose parts are **Device Run**, **Device Streaming API**, **Agent skills** and **Device Catalog**. Unlike Test Lab, it requires billing.

**Nav / top level.** Firebase console left nav: **"DevOps & Engagement"** -> **"Test Lab"** (`console.firebase.google.com/project/_/testlab`). Inside Test Lab the page views are **"Tests"** and **"Results"**; a finished test opens **"Results"**, then a tab **"Screenshots"**. The onboarding path is **"Run Your First Test"** -> **"Run an Android Game Loop"**.

**How a user gets a device.** There is no device button and no live device. The user defines a **test matrix**: sections **"Devices"**, **"Android API levels"**, **"Screen orientations"**, **"Locales"**, plus **"Test matrix label (optional)"**. **"Show advanced options"** reveals **"Test timeout"**, **"Test account credentials"** and **"Additional fields"**. Test type entry buttons are **"Run an Instrumentation test"**, **"Run a Robo test"**, **"Run an Android Game Loop"**. The run button is **"Start N Tests"** where N is the number of valid matrix configurations (Game Loop uses **"Start Tests"**). Instrumentation uploads two artifacts via **"Browse"** (app APK/AAB plus test APK/AAB); Robo uploads one. Game Loop has a **"Devices"** section with physical devices checked individually, and a **"Scenarios"** field for loop numbers (e.g. `1-3, 5`).

**Vocabulary.** test, test matrix, test execution, test case, test matrix label, device, API level, locale, orientation, result, scenario, shard.

**Start / stop.** Nothing to stop by hand. A run ends when the execution finishes or hits **"Test timeout"**. There is no idle timeout and no session teardown. gcloud default `--timeout` is `15m`; hard limits are 45 minutes on physical devices and 60 minutes on virtual devices.

**Cost / quota.** Spark plan: "up to 15 test runs per day in total" (10 virtual-device runs, 5 physical-device runs). Blaze: 30 physical-device minutes and 60 virtual-device minutes included daily, then **$5/hour** per physical device and **$1/hour** per virtual device. Billing is per-minute, rounded up, and only test execution time is charged (not install or result collection). **Android Device Streaming** (the real-device path) is 30 no-cost minutes per project per month, then **15 cents** per additional minute.

**How the user knows a run is live.** Pending tests show a blue clock icon which changes to a green check icon when finished. Execution statuses are **Passed**, **Failed**, **Inconclusive** and **Skipped**; "Inconclusive" may be "possibly due to a Test Lab error".

**What the user sees to use it.** No embedded live view. Results carry "test logs, screenshots, and videos"; Robo results add an **activity map**. Results are grouped by app and only the five most recent matrices per app are shown, with an **"All Matrices"** link.

**"Interactive" / manual real-device test: not found.** No current Test Lab doc describes an Interactive test type. The interactive real-device path is **Android Device Streaming, powered by Firebase** (live device in Android Studio or the Cloud console; "Android Device Streaming is not being deprecated").

**Connection / authorisation.** Console: Google account plus Firebase project IAM, requiring **"Editor"** or **"Owner"**; granular Test Lab roles can be scoped to console/Studio vs the gcloud CLI. CLI: `gcloud auth login`, `gcloud config set project PROJECT_ID`.

**gcloud CLI flow.** `gcloud firebase test android models list` (MODEL_ID + OS_VERSION_ID), `models describe MODEL_ID`, `versions list`, `locales list`, then `gcloud firebase test android run --type robo|instrumentation|game-loop --app APP --test TEST --device model=Nexus6,version=21,locale=en,orientation=portrait --timeout 90s --client-details matrixLabel="Example matrix label"`. `--test` implies instrumentation, otherwise robo. `--results-dir` "must be unique" per matrix. Other flags: `--use-orchestrator`, `--test-targets`, `--num-flaky-test-attempts`, `--robo-directives`, `--environment-variables`, `--num-uniform-shards`, `--network-profile`, plus YAML arg files.

**Failure / empty state.** Troubleshooting lives at the Test Lab troubleshooting doc; the console surfaces quota messages, and a matrix row can sit pending. Stack Overflow complaints: "Firebase test lab displaying the message about exceeding quota"; "Recorded Robo Test fails to execute any actions"; "Firebase Services not working with Firebase Test Lab devices due to the APK is bad".

---

## 2. AWS Device Farm

**Nav / top level** (left nav panel, exact): **"Mobile device testing"** (Projects), **"Remote access"** (Sessions), **"Device catalog"** (Device characteristics), **"Automatic tests"** (Test runs), **"Private devices"**.

**How a user gets a device.** Remote access is project-scoped: console -> **Mobile device testing** -> **Projects** -> open project -> **"Remote access"** tab -> **"Create remote access session"** -> pick a device from the list or the search bar -> **"Session name"** -> optional **"Select applications"** (own app or the Device Farm Sample App; uploads from the last 30 days are reusable) -> optional **"Advanced Configuration"** with an http/s **"Device Proxy"** -> **"Confirm and start session"**. The private-device variant is **"Remote access"** -> **"Start a new session"** -> a **"Choose a device"** page with a **"Private device instances only"** filter -> **"Confirm and start session"**.

**Note on "Test Locust": not found.** No AWS Device Farm doc, console label or API contains that term. Device choice is a searchable device list plus **device pools** (curated pools such as "top devices"); there is no separate "device selection widget" product.

**Vocabulary.** project, test run, remote access session, session, device slot, device pool, private device instance, device proxy, artifacts.

**Start / stop.** The session "has a maximum length of 150 minutes". There is no explicit stop button documented for the session; it ends at the cap or when the device is released. **Device Farm closes the session on inactivity** - the Appium device-farm discussion reports "Session closes after 2min of inactivity".

**Cost / quota.** Pay-as-you-go is **$0.17 per device-minute** for physical Android or iOS, and the same rate for remote access. Unlimited plans cost **$250 per Android or iOS slot monthly**, where a slot is a concurrent session. Private device dedicated plans start at **$200 per month**. Trial: 1,000 free device minutes (standard trial 250 minutes). Service quotas are fixed and not adjustable: **"AWS Device Farm concurrent remote access sessions" = 5 per account**, **"device slots" = 250**, **"projects" = 250**. Retention: apps and files 30 days; session logs and captured video 400 days.

**How the user knows a session is live.** "As soon as the device that you requested for a remote access session becomes available, the console displays the device screen." There is a **"Time left"** field in the top-right corner above the device - the only explicit countdown UI found in any of these products. An actions menu sits on the left-hand side of the device.

**What the user sees to use it.** An embedded live device screen driven by mouse, touchpad and local keyboard. Android gets **Home**, **Back** and **Switch apps** buttons; iOS gets **Home**. "The swipe action works based on starting and ending coordinates of your click. This means a three or more point swipe does not work." **Device Connect for AWS Device Farm** makes the remote device appear to local adb as a local device, and Appium/WebDriver tests can be run against the remote device from a local client.

**Connection / authorisation.** AWS credentials plus IAM (create an AWS IAM policy, enable AWS Device Farm, set up the AWS CLI), scoped to a project. A Device Proxy can be injected per session for private-network reachability.

**Failure / empty state.** Known problems: AWS re:Post "Device Farm ending remote access session stuck on pending"; Stack Overflow "Failed to create WDA session issue in AWS Device Farm using appium with python"; Stack Overflow "How to install an upload/app into Device Farm remote session". Apps expire after 30 days with no obvious warning in the flow.

---

## 3. Samsung Remote Test Lab (Samsung Developer)

**Nav / top level.** Site side menu: **"My Test Lab"**, **"Reservations"**, **"Usage History"**. **"Device List"** expands to **"All Devices"**, **"Galaxy A"**, **"Galaxy S"**, **"Galaxy Z"**, **"Galaxy F / M / Note"**, **"Galaxy Tab"**, **"Galaxy Watch"**, **"16KB Page Size"**, **"TV"**. Docs menu: **"About Remote Test Lab"**, **"FAQ"**, **"Get Started with Web Client"**, **"Tests on Devices"**, **"Device View"**, **"Remote Test Lab for TV"**, **"SDB Guide"**.

**How a user gets a device.** The product page lists devices from all locations by default. "To filter the devices by location, select 1 or more locations from the buttons above the device list" (for latency, pick a location close to you). A **"Search bar"** filters by model name. **"All Devices"** gives a list view with filters for location, display type, model name, OS version and device name. To reserve: "select the device and OS version you want to test, and define the reservation duration. To begin the testing session, select **Start**."

**Vocabulary.** device, device location, reservation, session, credit, OS version, web client, logs.

**Start / stop.** The reservation length is chosen up front; there is no idle auto-stop and no per-session stop button. "The RTL Web Client opens in a new window", and "If you have reserved multiple devices, each device opens within its own tab in the RTL Web Client window." Application-level start/stop exists in the **Applications** panel: **"Start"** runs the selected app, **"Stop"** ends the process and "The device returns to its home screen."

**Cost / quota.** "20 credits are provided to each Samsung Developer user every day." "With 1 credit, users can use the Remote Test Lab service for 15 minutes." **Minimum reservation: 30 minutes (2 credits)**. **Maximum reservation: 10 hours a day (40 credits)**. Unused time is refunded: "If you end your session before the full time of your reservation, credits proportional to the unused time are returned to you." There is no cash charge.

**How the user knows a session is live, and what the user sees.** The web client shows the live device screen; the listed capability is "Screen streaming and event injection in real-time". The side menu shows **Device Information** (model, firmware version, screen resolution, OS version), **Languages**, **Applications** and **Clipboard**. The settings bar holds **Input Mode**, **Rotate**, **Folding**, a **Screen Quality** slider, and a **Logs** button that opens the device log. **Input Mode** switches Touch / S Pen (S Pen button press = Ctrl key, hover = Shift key). **Rotate** turns the device 90 degrees counterclockwise per click. **Folding** switches a foldable between folded, unfolded and Flex Mode. The **Applications** panel supports **"Install App"** (browse for an APK, or drag and drop an APK from the computer onto the device screen), **"Uninstall"**, **"Start"**, **"Stop"**, **"Refresh"**. Installing apps that need device-admin permission is disabled.

**Connection / authorisation.** A Samsung Developer account ("available to all users of the Samsung Developers Forum"); Google Chrome is the recommended browser. No API key in the flow. There is a separate **SDB Guide** for the device bridge.

**Failure / empty state.** Samsung states it plainly: "Sometimes, the connection with the device will be interrupted, which may seem like the connection with the device is disconnected." Restrictions: no peripherals, and quality is affected by distance from the server, data rate, traffic and local firewall policy. Samsung also asks users to uninstall their app when finished "to ensure confidentiality and security". Forum complaint: "Samsung Remote Test Lab: USA and UK servers malfunctioning. Support not helping". Stack Overflow: "Connection stuck while using Samsung Remote Test Lab".

---

## 4. Extra: LambdaTest / TestMu AI Real Device Cloud (partial)

**Nav.** Left sidebar -> **"Real Time"** -> **"App Testing"** -> **"Virtual Mobile"**; the link **"Switch to Real Devices"** is the entry point into the real device cloud. **"Device Selection Panel"** filters by OS, manufacturer and model; **"Operating System Tabs"** switch between Android and iOS. App source options are **"Provide a URL"**, **"Upload from Local System"** and **"Tunnel"** (for staging or local, non-public environments). The primary button is **"Start"**, "Located on the right side of the URL field". Free plan: **1 parallel session** and **2-minute live sessions** that renew.

**Gap:** the page fetched documents the virtual-mobile dashboard only. The real-device selection page, the interactive device view and its toolbar, real-device session limits and the real-device failure states were **not** captured.

**HeadSpin: not covered.** `ui.headspin.io/docs` is a client-rendered shell that returned "Loading..."; no HeadSpin UI labels are asserted here.

---

## Cross-product notes for the redesign

- **Nouns split three ways.** "Session" for hands-on device time (Device Farm, Samsung RTL), "test run" for automation (Device Farm), "test matrix" for a matrix of executions (Firebase). A run/matrix is a batch; a session is one device one human.
- **Two start idioms.** Firebase and Samsung start from a device list - pick device, pick duration, press one button - and the device arrives immediately or not at all. Device Farm starts from a project wizard that ends in "Confirm and start session".
- **Cost display is inconsistent.** Device Farm is explicit and per-minute ($0.17/device-minute, 5 concurrent sessions). Samsung is credit-based with a hard daily ceiling (20 credits, max 10 h/day) and proportional refunds, so remaining credit is a first-class display. Firebase hides money behind a run count (15 runs/day on Spark).
- **Countdown appears once.** Only Device Farm surfaces an explicit "Time left". Samsung shows duration at reservation time. Firebase shows nothing while a run is in flight.
- **Live-ness needs a waiting state.** Device Farm shows the screen only once the device becomes available, so "queued for device" is a real state that must be designed. Samsung opens a new window/tab per device, which is a different interaction shape from an embedded panel.
- **Onboarding is thin everywhere.** The only real first-run surfaces found are Firebase's "Run Your First Test" wizard and Samsung's filterable device catalog.
- **Failure language is opaque.** "Inconclusive", "stuck on pending", "the connection with the device will be interrupted" - each product hides its own failure mode behind a generic string.

---

## URLs used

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
- https://stackoverflow.com/questions/62120012/firebase-test-lab-displaying-the-message-about-exceeding-quota - quota complaint
- https://stackoverflow.com/questions/64670658/recorded-robo-test-fails-to-execute-any-actions - Robo recorded test complaint
- https://ui.headspin.io/docs - HeadSpin docs shell, content not rendered
