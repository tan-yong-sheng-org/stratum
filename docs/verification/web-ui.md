# Verification: the `stratum web` surface

Code under test: `8047259` (branch `feat/web-ui`, base `develop`, pull request
#182, open and not merged). The pull request's `test` check passed on
`8047259` (GitHub Actions run 51864628130, conclusion success). The workflow
fires on the `pull_request` event, so the commit that carries this file gets a
run of its own, and that run is the gate for the file.

## Where this branch sits against PR #184

The branches fork at `574d0cf`. The web branch contains the CLI/MCP session
work that was already present there, including `internal/session`. The web
surface and CLI use that one session model and share the `internal/sessionrun`
runner; `internal/webui` has no second session model.

PR #184 is still open at `7aae2ea`. Since `574d0cf`, it adds four commits:
`8960875` installs the browser platform for the agent-device component,
`5acad69` and `5f56d36` update docs, and `7aae2ea` removes the pi-packages
component. None changes Go files. The web branch does not contain those four
commits. Relative to `7aae2ea`, the web branch adds its UI and shared session
runner work. `internal/session` and `internal/mcp` match PR #184's head; the
CLI session command is refactored here to use `internal/sessionrun`, which is
also used by the web surface.

The branches both change `README.md`, so that file needs attention when the
PRs are integrated. Neither head is an ancestor of the other. The merge-base
is `574d0cf`; the order they merge in is the owner's call. Neither merge is
done here.

Everything below was observed on this branch.

## How to run it

```sh
go build -o /tmp/stratum ./cmd/stratum
STRATUM_CONFIG_DIR=<fleet-dir> /tmp/stratum web --addr 127.0.0.1:8790
```

In a sandbox with a read-only Go cache and a read-only `/tmp`, build with
`GOCACHE="$TMPDIR/go-build"` and write the binary under `$TMPDIR`.

The verb takes no directory argument. The config directory is
`$STRATUM_CONFIG_DIR`, else `$XDG_CONFIG_HOME/stratum`, else
`~/.config/stratum` - the same directory the session verbs read, so a session
opened in the terminal is live in the surface and one opened in the surface is
drivable from the terminal. It has to hold a fleet
the schema accepts: `config.toml` with a `machines` table (an empty table is
fine, but the key may not be missing), and the built-in plugins, either
copied into that directory or reached through `STRATUM_KIT_DIR`. The verbs take no
`--help`; `stratum` on its own prints the list.

The server prints one URL
with a token in it; the token is minted per run and never written to disk. The
first load sets an HttpOnly cookie and redirects to `/`, so the token stays out
of the page and out of the browser history after that.

## Build checks

```
== gofmt ==
(no files listed)
== vet ==
vet ok
== test -race ==
Go test: 2036 passed in 19 packages
```

`gofmt -l .` printed nothing, `go vet ./...` was clean, and `go test -race
./...` passed 2036 tests in 19 packages. All of it on the host at `8047259`, on
the tree the pull request carries.

Assets are embedded: `internal/webui/webui.go` has `//go:embed assets`, and
`internal/webui/assets/` holds `index.html`, `app.js`, `app.css`, `xterm.js`
and `xterm.css`. A grep for a remote `src=`, `href=`, `url()`, `@import` or
`fetch()` in that folder finds nothing, so no file is fetched from a CDN and
the binary serves the whole page. The only absolute URLs in the folder are two
licence links inside a comment in `xterm.css` and the `ws:` / `wss:` switch in
`app.js`.

## Browser check (end to end)

The harness is `internal/webui/e2e/webui_e2e.mjs` (Node, no npm packages),
driven by `internal/webui/e2e_test.go`, which runs only when `STRATUM_E2E=1`.
It starts the real binary against a scratch fleet, opens Chrome over the
DevTools protocol, and checks the surface at three widths (360, 768, 1280) in
both themes.

The result is written to `docs/verification/e2e-report.json`. The run was on
the host (Chrome, Node v24.18.1) with `-count=1`, so the result could not come
from Go's test cache:

- 129 checks, 0 failures
- 0 console messages of any kind
- 35 screenshot paths in `docs/verification/shots/`

Every width and theme is checked for horizontal overflow and for console
errors on all four screens (home, machines, apps, sessions), and the
keyboard-only path is checked too ("keyboard keyboard reaches controls",
"keyboard focus is visible").

The first-run assertion is "the first screen names one next action". On an
empty fleet the home screen says "Add your first machine" and offers one
button, "Open Machines"; the machines screen says the fleet has no machine and
offers the add form. The check name is in the report and the screen is in
`docs/verification/shots/e2e-first-run-home.png`.

Twelve screenshots were opened and read by eye, not only counted:

- `e2e-first-run-home.png` - one next action, "Add your first machine", with an
  "Open Machines" button.
- `e2e-360-light-home.png` - the narrow layout, next action "Open a terminal",
  no overflow.
- `e2e-360-dark-home.png` - the same screen in the dark theme.
- `e2e-768-light-sessions.png` - the sessions screen with the Terminal, Agent,
  Browser and Device rows.
- `e2e-1280-light-apps.png` - the apps screen with its three views and a
  "Show the change" button.
- `e2e-1280-dark-sessions.png` - the sessions screen in the dark theme, with
  the browser note and the device note spelled out.
- `e2e-fleet-save-refused.png` - a refused guided save: "You have unsaved
  changes in the config editor on the Home screen. ... Nothing was written."
- `e2e-fleet-app.png` - the apps screen with the "PUT AN APP ON A MACHINE"
  form, the machine chips and the app cards.
- `e2e-gateway-form.png` - the gateway slot with an address in it and no key
  value anywhere on the page.
- `e2e-overlay-editor.png` - a component's own config overlay with its Check,
  Save, Reload and Close controls.
- `cli-session-live.png` - the work surface of a session opened in the
  terminal: "Sessions | e2e-box - Terminal - you", the Release and Reconnect
  buttons, the command that was typed and its stdout.
- `live-browser-click.png` - the frame a live browser session returned after a
  click and a typed line.

## Live checks against a real machine

The live checks against a real machine - the session opened in the terminal is
live in the surface, the input from a client that does not hold the session is
refused, the holder's input lands, and one input per viewer lands on the live
machines - are in [web-ui-live.md](web-ui-live.md).

## The run repeated by a first-time user

With an empty fleet, the first screen says one thing to do next: "Add your
first machine", with one button, "Open Machines". The machines screen then
says the fleet has no machine and offers the add form. The form offers the
fleet's origins and the kit's agents, and the first machine is proposed before
anything is written: the new table, the CLI command that would do it, and the
note that nothing was written yet. Saving it puts the machine into the fleet
config, and the machine then shows on the machines screen with its agent
listed.

That path is the run of checks in the report, from "the first screen names one
next action" through "saving the first machine writes it into the fleet
config", "the first machine shows on the machines screen" and "the first
machine lists its agent".

## Evidence table

| What was checked | Where the proof is |
| --- | --- |
| gofmt, vet, race tests | this file, "Build checks" |
| 129 browser checks, 0 failures, 0 console messages | `docs/verification/e2e-report.json` |
| the first-run next action | `docs/verification/shots/e2e-first-run-home.png` |
| a refused guided save | `docs/verification/shots/e2e-fleet-save-refused.png` |
| the gateway form, with no key on the page | `docs/verification/shots/e2e-gateway-form.png` |
| the component overlay editor | `docs/verification/shots/e2e-overlay-editor.png` |
| a session opened in the terminal, live in the surface | `docs/verification/shots/cli-session-live.png` |
| a click and a typed line on a live browser session | `docs/verification/shots/live-browser-click.png` |
| invalid config not written, stale edit refused | the `internal/webui` tests named below |
| the key value never comes back | `TestGatewayValueNeverComesBack`, `TestCredentialHintNeverShowsTheValue` |
| a bad token, Host and Origin refused | `TestNoTokenIsRefused`, `TestForeignHostIsRefused`, `TestForeignOriginIsRefused` |
| a non-holder's input dropped, the holder's input kept | `TestInputFromAnotherClientIsDropped`, `TestTakenSessionAcceptsInput` |

## The done conditions, one by one

1. `gofmt -l`, `go vet ./...` and `go test -race ./...` are clean. PASS:
   "(no files listed)", "vet ok", "Go test: 2036 passed in 19 packages".

2. `STRATUM_E2E=1` passes at 360, 768 and 1280 px in light and dark, with no
   console errors, no horizontal overflow and a working keyboard-only path. A
   first-run assertion checks the next action. PASS: 129 checks, 0 failures,
   0 console messages, 35 screenshots. The first-run assertion is "the first
   screen names one next action". Twelve screenshots were opened and read;
   they are listed above.

3. The tests show that an invalid config is not written, a stale edit is
   refused, the overlay and gateway writes land, the key value appears in no
   page or response, and a bad token, Host and Origin are rejected. PASS, in
   `internal/webui`:
   - invalid config is not written: `TestInvalidConfigNeverOverwritesTheFile`,
     `TestOverlaySaveRefusesTextThatIsNotToml`
   - a stale edit is refused: `TestOverlaySaveRefusesAFileThatChangedSince`,
     `TestStaleConfigNeverOverwritesTheFile`, `TestGatewayKeepsAnEditMadeElsewhere`
   - the overlay and gateway writes land:
     `TestOverlaySaveCreatesTheFileThatWasNotThere`,
     `TestGatewaySetWritesTheThreePlaces`
   - the key value appears in no page or response:
     `TestGatewayValueNeverComesBack`, `TestCredentialHintNeverShowsTheValue`
   - a bad token, Host and Origin are rejected: `TestNoTokenIsRefused`,
     `TestForeignHostIsRefused`, `TestForeignOriginIsRefused`
   - a write that fails halfway is put back:
     `TestGatewayPutsBackTheValueWhenTheComponentConfigCannotBeWritten`,
     `TestGatewayPutsBackAnAuthFileItChanged`,
     `TestTrackedWriterPutsBackWhatItWrote`

4. A session opened in the CLI appears live in the web UI; input from a client
   that does not hold the session creates no input event, and the holder's
   input does. PASS: session `7077605db510`, opened with `stratum session
   open`, shows in the surface held by "another client"; the non-holder's
   input was refused with 409 and wrote no event; after the take, the
   holder's input wrote event seq 3 with `exit_code 0` and `stdout
   "holder-input-ran\n"`. The tests are `TestCLIOpenedSessionIsAnotherClients`,
   `TestInputFromAnotherClientIsDropped` and `TestTakenSessionAcceptsInput`.

5. On live machines, one input per viewer, with the readback. PASS: the
   terminal on `work4` printed "stratum-webui-live-terminal-3", the browser on
   `laptop` opened https://example.com and then reported "you typed:
   stratum-webui-live-browser-typed", and the agent on `laptop` answered
   "stratum-webui-live-agent-ok". The readbacks are in
   [web-ui-live.md](web-ui-live.md).

6. This file matches the results, and the pull request is pushed with CI
   passing. The code under test is `8047259` and its CI run 51864628130
   finished with conclusion success. The commit that carries this file is
   pushed on the same branch, and the workflow gives it a run of its own.

## Known defects

- `agent-device` targets written as `@ref` fail on this host with "Ref @eN
  has no usable bounds. Not dispatched." The same call was reproduced from the
  plain `agent-device --platform web` CLI, outside the web UI, so it is an
  upstream agent-device web-backend limit here and not a defect in this
  surface. The browser checks use coordinates and selectors instead, and those
  work.
- The device viewer is not built. The sessions screen says "No origin in this
  fleet offers a device screen to watch and type into yet.", and opening a
  device session is refused with "A device screen is not built yet, so a
  device session cannot be opened." (`TestDeviceSessionIsRefused`). There is
  no frame source for a device, so it is a separate piece of work.
- The browser kind follows the machine: it is offered when a machine carries
  the agent-device component (`TestBrowserKindIsOfferedWhenAMachineCarriesTheComponent`)
  and is not offered when the only machine that had it is gone
  (`TestBrowserKindIsNotOfferedWhenTheOnlyMachineIsGone`).
- The free route `opencode-zen-free/deepseek-v4.1-flash-free` answered HTTP
  429 (rate limited). The agent run used `opencode-zen/iceman-free`, which
  costs 0.

## What was not done, and why

- Neither pull request was merged. #182 and #184 are siblings that diverge at
  `574d0cf`, and neither head is an ancestor of the other, so the merge order
  is the owner's call.
- The device screen was not built. It has no frame source, so it is a
  separate goal, and the surface says so rather than pretending.
- No machine was added, deleted or repurposed to make a check pass. The fleet
  edit checks write into a scratch fleet, and the live checks used the
  machines that were already there.
- The model runs cost nothing: the agent run used the free route
  `opencode-zen/iceman-free`.
