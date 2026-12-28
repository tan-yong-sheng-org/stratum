# The web UI

`stratum web` serves one local page: a fleet overview, an app and
machine editor, and a session workbench for terminal, agent and
browser sessions on the fleet's machines. It binds loopback only
(default `127.0.0.1:8790`) and prints a one-time token in its URL;
the token is minted per run, held in memory only, and never written
to disk. The page is embedded assets (`internal/webui/assets`)
fed by the `/api/...` routes in `internal/webui/webui.go`. Four
screens sit behind a hash router: Home, Apps, Machines, Sessions.

The page is a view, a config editor and a session driver. It does
not deploy, start, stop or delete machines (ADR-021: it shows the
`stratum plan` / `stratum apply` commands instead), and it cannot
open a device or desktop session because those kinds are not built.
The one thing it really does on a machine is run a session: input
goes through `sessionrun.Run` to the machine's own command.

## Sub-features

- `web-token-loopback` binds 127.0.0.1, localhost or ::1 only,
  refuses a non-local Host or Origin, and takes the token from
  `?token=`, a Bearer header or the cookie the first visit sets.
  (live)
- `web-screens` the four screens are reached with
  `button[data-act="nav"]`. (live)
- `web-dep1-show-command` fleet forms write config.toml and show
  `stratum plan` / `stratum apply <name>`; they do not run them.
  DEP-1, web surface. (fake)
- `web-dep2-view-only` Machines lists machines with an Open button
  and nothing else; no start, stop or delete exists. DEP-2, web
  surface. (fake)
- `web-agt1-agent` an `agent` session opens a chat workbench;
  `#w-text` in `#w-form` sends one message, the reply streams over
  the session websocket. AGT-1, web surface. (fake)
- `web-brw1-browser` a `browser` session shows the screen picture
  (`img#w-pic`); snapshot/click/fill/get text drive `agent-device`
  verbs on the machine. BRW-1, web view. (fake)
- `web-dev1-device` not built: the Sessions screen marks device
  unavailable with no Start button, and `POST /api/sessions`
  `kind:"device"` answers 501 "A device screen is not built yet".
  DEV-1, web surface. (not built)
- `web-dsk1-desktop` not built: nothing on any screen, machine or
  app mentions a desktop, VNC or TailRemote. DSK-1, web surface.
  (not built)
- `web-box1-sandbox` not built: nothing on any screen offers a
  sandbox. BOX-1, web surface. (not built)
- `web-ux1` UX-1 needs a person: an unaided junior run cannot be
  automated; the map reports it BLOCKED. (needs a person)
- `web-driver` `scripts/web-map-checks.mjs` opens the token URL in
  headless Chrome over CDP, clicks the real selectors, writes one
  PNG per row. (fake)

## How to get to it (user POV)

- `stratum web [--addr HOST:PORT] [--session-ttl DURATION]`
- The config directory is `$STRATUM_CONFIG_DIR`; `web` takes no
  directory argument and refuses one.
- On start it prints `stratum web is on
  http://127.0.0.1:<port>/?token=...`; open that link. SIGINT or
  SIGTERM stops it.

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run and `STRATUM_BIN` points at the built
  binary. The web rows are not a `verify-web.sh` of their own: they
  are the WEB rows of `scripts/verify-feature-map.sh`, driven by
  `scripts/web-map-checks.mjs`, which needs `node` and a Chrome
  binary (`CHROME_PATH`, or google-chrome/chromium on `PATH`).
- The map fleet's machine (`mapbox`) sits on the `fakebox` stand-in
  origin; `map_fake_path` puts the fake `pi` and `agent-device`
  stand-ins on `PATH`, so replies and pictures are fakes.

Recipe:

- **Serve the page.** `STRATUM_CONFIG_DIR="$FIXTURE" "$STRATUM_BIN"
  web --addr 127.0.0.1:8790` prints the token URL on stdout.
- **Drive the rows.** `node scripts/web-map-checks.mjs --repo
  "$STRATUM_REPO" --fleet <fleet-dir> --kit <kit-dir> --bin
  "$STRATUM_BIN" --out <results.json> --shots <dir>` starts `stratum
  web` itself, reads the token URL, opens headless Chrome and runs
  the seven checks (DEP-1, DEP-2, AGT-1, BRW-1, DEV-1, DSK-1,
  BOX-1), writing `map-<id>-web.png` per row plus the JSON report.
  DEV, DSK and BOX always report `ok:false` "not built"; that is
  the expected verdict, not a failure.
- **The map.** `scripts/verify-feature-map.sh` prints
  `ID SURFACE VERDICT MODE NOTE` for every feature-map row on every
  surface. It is not in `run-all.sh`'s feature list, so run it
  directly; it exits 0 with findings, non-zero only when the
  harness cannot run.

Selectors the checks click (all in `internal/webui/assets/app.js`):
`button[data-act="nav"]`, `data-act="start"`/`data-kind`,
`data-act="open"`, `data-act="stop"`/`stop-confirm`, `#w-text`,
`#w-form`, `img#w-pic`, `data-act="browse"`/`browse-pic`/
`browse-ref`/`browse-fill`, `data-act="fleet-machine"`/`fleet-app`
(`#fm-name`, `#fm-origin`, `#fleet-result`), `#cfg-text`,
`cfg-check`/`cfg-save`/`cfg-reload`.

## Gotchas

- The token is per-run, in memory only; a restart mints a new one.
  The first visit sets an HttpOnly, SameSite=Strict cookie and
  redirects to the clean URL. Loopback only: `Listen` refuses a
  non-loopback `--addr`; the guard answers 403 to a non-local Host
  or Origin and 401 to a missing token.
- DEP-1 is show-only (ADR-021) and machine lifecycle is not on the
  web: the page writes config.toml and prints the deploy commands;
  the only destructive control is session End (`data-act="stop"`
  then `stop-confirm`).
- The device kind renders unavailable with no Start button; the API
  answers 501. Desktop and sandbox kinds do not exist on any
  surface.
- Browser and device sessions need `agent-device` on the machine's
  PATH or the kind is marked unavailable; agent sessions run
  `pi --mode json -p`. The fixture ships neither; the fakes
  `scripts/fake/agent-device` and `scripts/fake/pi` answer instead.
- The usage line says sessions default to 15m, but the flag default
  is zero and `internal/session` treats zero as no expiry. Session
  records live under `<config-dir>/sessions/`; the web holds holder
  tokens in-process only.
