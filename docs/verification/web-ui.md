# Verification: the `stratum web` surface

Code under test: `aaa73bb` (branch `feat/web-ui`, base `develop`, pull request
#182, not merged). The Go code that builds the binary has moved since
`ec4807e`: `git diff --stat ec4807e..aaa73bb -- '*.go'` is 14 files, +2210/-83,
so the earlier note that the code had not changed no longer holds. The
commits in between are `5768658` (a sync with `targets = "*"` skips an agent
that declares no `skills_dir`), `a7155cc` (the form warns and asks before a
machine that is not the laptop is added), `3ee8791` (a component's own config
overlay is edited in the browser), `4519e6c` (one writer for an agent's
`skills_dir`) and `aaa73bb` (the gateway form writes the address, the secret
name and the value into their own places). The pull request's `test` check
passed on `d3984d8` (GitHub Actions run 51694195878), on every branch head
from `100b895` (run 51696764564) to `08c272e` (run 51708049047), on
`ec4807e` (run 51770627309), on `b973d41` (run 51771400681), on `d2c60b0`
(run 51774901675), on `038a83f` (run 51777215731), on `8124798` (run
51778172289), on `7ef9494` (run 51783236915), on `25d07ea` (run 51784302481),
on `68fc356` (run 51784814166), on `8da0b7a` (run 51785303670), on `a7155cc`
(run 51794195409), on `3ee8791` (run 51800609642) and on `aaa73bb` (run
51812137994); the intermediate heads were `81e9ae0` (run 51697601198),
`9b0f27d` (run 51704889466), `51fe76a` (run 51706510767) and `607ea00`
(run 51707836363). Two of the commits since `ec4807e` have no run of their
own, `5768658` and `4519e6c`: the workflow fires on the `pull_request`
event, so a push that carries several commits gives one run for the tip of
the branch, and both of those commits are ancestors of `aaa73bb`, whose run
tested the tree that contains them.

Everything below was observed on this branch. The build checks ran in a
Linux sandbox at `ec4807e`, again on the host at `038a83f`, and once more on
the host at `aaa73bb`; the Go code has moved since the first two runs, so
the numbers in the "Build checks" section are the ones from the head. The
browser check ran on the host at `038a83f` and again at `aaa73bb`, where it
was forced to run (`-count=1`) rather than served from Go's test cache,
because the check's script is read from disk and the cache cannot see it
change. Where a check did not run, the row says so and says why. Nothing
here is a plan or an intention.

## How to run it

```sh
go build -o /tmp/stratum ./cmd/stratum
/tmp/stratum web <fleet-dir> --addr 127.0.0.1:8790
```

In a sandbox with a read-only Go cache and a read-only `/tmp`, build with
`GOCACHE="$TMPDIR/go-build"` and write the binary under `$TMPDIR`.

The fleet directory is the first positional argument. It has to hold a fleet
the schema accepts: `config.toml` with a `machines` table (an empty table is
fine, but the key may not be missing), and the built-in plugins, either
copied into that directory or reached through `STRATUM_KIT_DIR`. With no
directory at all, the verb uses the default config path: `$STRATUM_CONFIG_DIR`,
else `$XDG_CONFIG_HOME/stratum`, else `~/.config/stratum`. The verbs take no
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
Go test: 112 passed in 1 packages
Go test: 1634 passed in 14 packages
```

`gofmt -l ./cmd ./internal ./config` printed nothing, `go vet
./internal/webui/... ./cmd/stratum/...` was clean, `go test -race
./internal/webui/...` passed 112 tests in one package, and `go test -race
./...` passed 1634 tests in 14 packages. All of these ran on the host at
`aaa73bb`, on the tree the pull request carries.

The same three checks had run earlier in a Linux sandbox at `ec4807e` (90
tests in the webui package, 1605 in 14 packages) and again on the host at
`038a83f`, where `gofmt` printed nothing, `go vet` was clean and both race
runs were `ok`. The Go code has moved since then, so the sandbox numbers
belong to an older tree and the host numbers above are the ones that describe
the code under test now.

Assets are embedded: `internal/webui/webui.go` has `//go:embed assets`, and
`internal/webui/assets/` holds `index.html`, `app.js`, `app.css`, `xterm.js`
and `xterm.css`. A grep for `http://` or `https://` in the assets found
nothing, so no file is fetched from a CDN and the binary serves the whole page.

## Browser check (end to end)

The harness is `internal/webui/e2e/webui_e2e.mjs` (Node, no npm packages),
driven by `internal/webui/e2e_test.go`, which runs only when `STRATUM_E2E=1`.
It starts the real binary against a scratch fleet, opens Chrome over the
DevTools protocol, and checks the surface at three widths (360, 768, 1280) in
both themes.

Result written to `docs/verification/e2e-report.json`, at `aaa73bb` on the
host (Chrome, Node v24.18.1), run with `-count=1` so the result could not
come from Go's test cache:

- 114 checks, 0 failures
- 34 screenshots in `docs/verification/shots/`
- 0 console messages of any kind

The fleet the check drives starts empty, so the first run is part of the
check rather than something it starts from.

What the checks covered:

| Check | Result |
| --- | --- |
| the surface loads with the token | passed |
| the first screen names one next action | passed, one action on the first screen |
| the first screen says there is no machine yet | passed |
| the first screen says the fleet has no machine | passed |
| the first screen logs no error | passed |
| the machines screen on an empty fleet lists no machine | passed, 0 rows |
| the machines screen on an empty fleet says so | passed |
| the machines screen on an empty fleet has the add form | passed |
| the empty fleet screen does not overflow at 360 | passed, `scrollWidth` equals `innerWidth` |
| the empty fleet screen logs no error at 360 | passed |
| the empty fleet form offers the fleet's origins and the kit's agents | passed, origin `here`, agents `codex` and `pi` |
| the first machine proposal is shown with the new table | passed, `[machines.laptop]` with `origin`, `components` and `default_agent` |
| the first machine proposal names the CLI command | passed, `stratum plan` and `stratum apply` |
| the first machine proposal wrote nothing | passed, the file on disk is unchanged after the proposal |
| saving the first machine writes it into the fleet config | passed, the file holds `[machines.laptop]` |
| the machines screen then lists the machine | passed |
| no overflow at 360, 768, 1280 in light and dark, on Home, Machines, Apps and Sessions | passed, 24 checks, `scrollWidth` equals `innerWidth` at every width |
| no console errors at every width and theme | passed, 6 checks, 0 console entries |
| the keyboard reaches the controls | passed, 13 stops |
| the focus ring is visible | passed, 13 of 13 stops |
| a valid config edit passes the checks | passed |
| a valid config edit shows a diff | passed, 1 diff line |
| broken config text is refused | passed |
| save is closed for broken text | passed, the button is disabled |
| the add-machine form offers the fleet's origins and agents | passed |
| a machine proposal shows the text, the diff and the CLI command, and writes nothing | passed, the file on disk is unchanged after the proposal |
| saving the proposal lands the new machine and keeps the old one | passed |
| the operator's unsaved text is in the editor | passed, the editor holds the line the operator typed |
| the change can be shown again | passed, the proposal is back on the screen with its save button |
| a guided save is refused while the editor holds unsaved text | passed, the screen says the editor has unsaved changes and that nothing was written |
| the refused save wrote nothing | passed, the file on disk is unchanged |
| reloading the editor drops the pending text | passed, the editor holds the file again |
| the put-an-app form does the same for an app on a machine | passed, the proposal writes nothing and the save lands the app |
| a component with settings of its own offers an editor | passed, `agent-browser` has an "Edit config" button |
| the settings editor opens on the file | passed, the editor holds that component's own `config.toml` |
| settings check accepts a valid edit | passed, "This text passes the checks." |
| settings check shows what would change | passed, 1 diff line |
| the settings save says so | passed, "Saved. The file on disk holds this text now." |
| the settings file on disk holds the edit | passed, the file under the component's own directory holds the added line |
| settings check refuses broken text | passed, "This text does not pass the checks." with the parse error |
| save is off for broken settings | passed, the button is disabled |
| the settings file on disk still holds the good text | passed, the file is unchanged after the refused save |
| a provider with a gateway offers the form | passed |
| the form takes an address and a key | passed |
| the save is answered | passed, "Saved. The address is in this app's config.toml and the key is in auth.json under secrets.gateway-key." |
| the answer does not carry the key back | passed, the answer names the file, not the value |
| the key lands in auth.json | passed, `auth.json` holds the value under `secrets.gateway-key` |
| the address lands in the provider's own config | passed, that provider's `config.toml` holds the address |
| the page does not show the key | passed |
| no answer the page reads carries the key | passed, no answer the page read carries the value |
| the fleet config does not carry the key | passed, the fleet `config.toml` holds no value |
| the form no longer offers a key field | passed, the field is gone once a value is saved |
| the page says the key is saved | passed, "A value for gateway-key is saved. This page does not replace one." |
| the server reports the key as saved and the form closed | passed |
| a terminal session can be started | passed |
| the session list shows the started session | passed |
| the terminal view opens | passed |
| the terminal shows what the machine said | passed, the line the fake origin printed is on the screen once |
| reconnect brings the transcript back | passed, the line the machine said is on the screen after the reconnect |
| reconnect does not print the transcript twice | passed, the line the machine said is on the screen once after the reconnect, so the replay did not print it a second time |
| reconnect logs no console errors | passed |
| device sessions are blocked, not mocked | passed |

Screenshots were read by eye as well: `docs/verification/shots/e2e-360-light-home.png`,
`docs/verification/shots/e2e-360-dark-apps.png`,
`docs/verification/shots/e2e-768-dark-machines.png`,
`docs/verification/shots/e2e-fleet-machine.png` and
`docs/verification/shots/e2e-fleet-app.png` show the light and dark layout
at 360 and 768 pixels with no overflow, the Apps screen with its
Apps/Setup/Code views, a machine card with its state dot, and the two
guided fleet forms with their proposals.
`docs/verification/shots/e2e-fleet-save-refused.png` shows the refused
save: the Machines screen with the add form filled in, and the message
that the config editor holds unsaved changes and that nothing was written.

The round-10 work has two of its own:
`docs/verification/shots/e2e-overlay-editor.png` shows the Apps screen with
the "SETTINGS FOR AGENT-BROWSER" editor open on that component's own
`config.toml`, the Check, Save, Reload and Close buttons, the green "This
text passes the checks." line and the "WHAT WOULD CHANGE" block with the
one added line, and
`docs/verification/shots/e2e-gateway-form.png` shows the Apps screen with
the app cards, their "Edit config" buttons and the "PUT AN APP ON A
MACHINE" form. Neither picture holds a key or a token.

The first run has its own five: `docs/verification/shots/e2e-first-run-home.png`
shows the Home screen of an empty fleet naming one next action,
`docs/verification/shots/e2e-first-run-machines.png` shows the Machines
screen with its empty note and the add form,
`docs/verification/shots/e2e-first-run-machines-360.png` is the same screen
at 360 pixels,
`docs/verification/shots/e2e-first-run-proposal.png` shows the proposed
`[machines.laptop]` table with the diff and the CLI command, and
`docs/verification/shots/e2e-first-run-saved.png` shows the machine listed
after the save.

## Live checks against a real machine

These ran on the host against the repo's own `local` origin, with a scratch
fleet that has one machine (`laptop`, origin `here`, component `pi`). The
token was never printed; only its length was.

Terminal session on the local origin:

```
start status: 200
write file status: 200
read file status: 200
marker seen in terminal output: true
event types: ["output","output","output","output","output","output"]
terminal tail: "bash-5.2$ \nprintf live-marker-9f3c > /tmp/stratum-live-marker-9f3c\r\n\nbash-5.2$ \ncat /tmp/stratum-live-marker-9f3c\r\n\nlive-marker-9f3c\nbash-5.2$ "
```

The typed command ran on the machine, the file it wrote was read back through
the same terminal, and the marker text came back over the websocket. The file
was removed afterwards.

Agent conversation with the `pi` agent on the same machine:

```
agent start status: 200
message status: 200 {"ok":"sent"}
answered: true
event types: ["note","say","reply"]
all events:
  [note] "This is a conversation with the pi agent on laptop. Send a message to begin."
  [say] "Reply with the single word PONG and nothing else."
  [reply] "PONG"
```

The operator's message comes back as `say`, the agent's answer as `reply`, and
the agent answered `PONG`. (A first probe of this looked for the marker text
anywhere in the transcript and was fooled by the operator's own message, which
contained the marker. This probe waits for a `reply` event instead.)

Kinds the fleet cannot serve, asked for over the same API:

```
device: 501 {"error":"No origin in this fleet offers a device screen to watch and type into, so a device session has nothing to show. The browser kind works where the origin plugin offers a screen."}
browser: 400 {"error":"the origin of \"laptop\" cannot show a screen"}
```

Both are refused in plain words. Neither fakes a screen.

Security, against the same running server:

| Request | Answer |
| --- | --- |
| no token | 401, "This surface needs the token from the link it was started with." |
| a foreign `Host` header | 403, "This surface only answers on 127.0.0.1." |
| a foreign `Origin` header | 403, "This request did not come from the local page." |
| the right token | 200 |

The browser session was also live-checked earlier in this session against the
InstaBox `dev-box` desktop, which is not a machine this work created:

```
session f121f42f49e6 on dev-box
Take   -> {"controller":"human","yours":true}
Release-> {"controller":"agent","yours":false}
```

### Real browser pass (`agent-device --platform web`)

The brief asks for the surface to be tried in a real browser through
`agent-device --platform web`. That was done on the host at `aaa73bb`.

The web backend is in place: `agent-device web setup` exits 0 with "Managed
web backend installed.", `agent-device web doctor` exits 0 with "Web backend
is healthy.", and `agent-device plugins list` shows `@agent-device/web@0.22.8
(web)` installed. An earlier round of this work recorded the opposite, that
the plugin was missing and both commands exited 1; that no longer holds.

The binary was built from this worktree to `/tmp/stratum-web` and started on
`127.0.0.1:18795` against a scratch fleet at `/tmp/stratum-cloud` (the local
origin, one machine named `box`). The server's log was written with mode 600
and every `token=` value replaced by `REDACTED`, so no token was printed.

`agent-device open --platform web` answered "Snapshot: 27 nodes". The
snapshot showed the Home screen (the heading "Home", the action "Open a
terminal", the button "Open box", a "[kit]" field, "Check", and a "Save"
button that is disabled) and the Machines screen (the heading "Machines",
the machine "box", an "Open" button, the "Name" field, an origin combobox,
an agent combobox and "Show the change").

Three screenshots were taken and looked at:
`docs/verification/shots/live-agent-device-home.png` (1280 by 577),
`docs/verification/shots/live-agent-device-machines.png` and
`docs/verification/shots/live-agent-device-diff.png`. No token and no key is
visible in any of them. The diff picture renders "WHAT WOULD CHANGE" with
the fleet TOML and the added lines `+ [machines.scratch-box]` and
`+ origin = "here"`.

One thing did not work. `agent-device click @e9 --settle` answered "Ref @e9
has no usable bounds. Not dispatched.", because the refs in a web snapshot
carry no geometry. The click was made by coordinates instead and the screen
navigated to Machines. `agent-device fill @e23 "scratch-box"` typed 11
characters into the Name field, and `agent-device find text "scratch-box"
exists` answered "Found: true". "Show the change" then rendered the diff
above.

"Save to the fleet config" was not pressed. The fleet file was checked
afterwards and `grep -c "scratch-box" /tmp/stratum-cloud/config.toml` is 0,
so the proposal wrote nothing.

`agent-device close --platform web` answered "Closed: default", the server
was stopped, and `ps` reported the process gone. Nothing was left running
and no vendor machine was touched.

## The run repeated by a first-time user

A fresh agent, given only the README and this repo, repeated the run from
scratch at `ec4807e` in a Linux sandbox, at the HTTP and API level. It did
not drive the rendered page, so this is what the API does, not what the
first-run screen looks like.

It built the binary, made a scratch fleet whose `config.toml` has an empty
`[machines]` table and the local origin `here`, and started the surface on
`127.0.0.1:8791`. The first load with the token answered 302 and set the
cookie; `/`, `/api/machines`, `/api/apps` and `/api/sessions` all answered
200.

Then it walked the first-run path on the empty fleet:

```
add machine: POST /api/fleet/machine {"name":"first-box","origin":"here","agent":"pi"}
  -> 200 ok, no problems, config hash unchanged (nothing written)
save it:   POST /api/config/save
  -> 200 ok, hash changed, the file holds [machines.first-box] with
     components = ["pi"] and default_agent = "pi"
add app:   POST /api/fleet/app {"machine":"first-box","component":"agent-browser"}
  -> 200 ok, and the save left components = ["pi", "agent-browser"]
after:     /api/machines shows first-box on local/here with both components
           /api/apps shows pi and agent-browser on first-box
open a session: POST /api/sessions {"kind":"terminal","machine":"first-box"}
  -> 200, state running
type:      echo first-run-marker-$$
  -> the websocket carried back first-run-marker-2264788
stop:      DELETE /api/sessions/{id} -> 200 {"ok":"stopped"}
```

The token was 64 characters long and was never printed.

Three things stopped it before the surface was up, all in the setup rather
than the surface: an empty directory fails with
`config.toml: stat ...: no such file or directory`; a `config.toml` with no
`machines` table fails validation with `(root): missing property
'machines'`; and `stratum web --help` is not an option the verb takes. The
first two are written down under "How to run it" above and the third is in
the README, so a first-time user is not left to find them.

What this run did not cover itself: the rendered page on an empty fleet. That
agent walked the API, not the page. The browser check covers it instead: the
check drives a fleet that starts empty, and the rendered first screen, the
empty Machines screen and the form that adds the first machine are all in the
browser run above.

## Evidence table

One row per capability, with the reason for the state.

| Capability | State | Reason |
| --- | --- | --- |
| Cloud agent | live-verified | The `pi` agent on the local origin answered a message (`reply` event, text `PONG`), through the same conversation view the browser uses. |
| Remote device | blocked | No origin in the kit offers a device screen, so the device kind answers 501 with that reason. The InstaBox free tier allows one machine and the slot holds a pre-existing `dev-box` (running, template `agent-browser`, no snapshots), and Sandscale has no Android template and reports `terminal: false`. |
| Remote browser | live-verified (partly) | The browser kind started on the InstaBox `dev-box` desktop and Take/Release moved the holder. The `agent-device --platform web` route works: the plugin is installed (`@agent-device/web@0.22.8`), `agent-device web doctor` reports the backend healthy, and the surface was driven in that browser (see above). Clicking and typing into the framed picture are still not confirmed end to end: the origin's `desktop` verb has no input verb, and `internal/webui/session.go` refuses typing into a screen session. |
| Ephemeral bash | blocked | No Daytona or Upstash Box origin plugin exists in the repo, although `auth.json` holds keys of type `daytona` and `upstash`, and Sandscale reports `terminal: false`. The terminal kind itself is live-verified on the local origin, but that machine is adopted, not ephemeral. |

The vendor side of this table, with the exact reasons and the machine
inventories, is in `docs/verification/live-mcp.md`.

## The done conditions, one by one

| # | Condition | State |
| --- | --- | --- |
| 1 | `docs/plan/web-ui.md` lists the screens, states, API calls and source pull requests | done |
| 2 | First run: empty fleet to a machine, an agent, a session; one next action per screen | done. Each screen names one next action, and the actions outside the write scope show the CLI command. The Machines screen adds a machine and the Apps screen puts an app on one, both through the fleet config edit: the page shows the diff and the CLI command, and the save is the same validated path. The browser check now drives a fleet that starts empty, so the rendered first screen, the empty Machines screen and the form that adds the first machine are in the run, and the check adds the first machine through that form and sees it land in the fleet config. A first-time user walked the same path at the API level - add a machine, put an app on it, open a terminal session on the machine just added, see the marker come back, stop the session (see above). |
| 3 | Per machine: plan, status, doctor, with distinct states and a next step | done. `unreachable`, `missing`, `not_probed` and a failed probe read differently, and each machine page carries its plan and next step. |
| 4 | Terminal: xterm, resize, paste, reconnect, time left | done. xterm is vendored and served by the binary, the column count is worked out again on every resize, the time left is shown, and a paste goes through xterm's own paste handler into the machine's stdin. The session sheet has a Reconnect button: it keeps the view, opens the live connection again, and the server replays the session history. Every event carries its place in the session, and the place is kept per connection, so a frame that arrives on the connection that was replaced cannot move it, and the events already on the page are skipped and only what was missed is added; the older part of a long session is not lost. The browser check reads the text on the screen through xterm's own API and confirms the line the machine said comes back after the reconnect and is on the screen once, so the replay does not print it a second time. |
| 5 | Cloud agent: conversation view, send a message, tool calls and output | done, with the tool-call part covered by a test double. The conversation view, the send and the answer are live-verified. The runner reads the tool events the agent CLI already prints (the tool name, what it was given, what it printed, and whether it failed) and the conversation shows them as they happen. That part is proved by unit tests against a fake runner, because a live run needs paid model usage that was not authorised; the parser follows the event shape a real run of the agent CLI was observed to print. |
| 6 | Browser: live screen, click, type | partly. The screen and the holder control are live-verified, and the surface itself was driven in a real browser through `agent-device --platform web`. Clicking and typing into the framed picture are not confirmed end to end: the origin's `desktop` verb has no input verb, and `internal/webui/session.go` refuses typing into a screen session. |
| 7 | Device: live screen, tap, swipe, type | blocked. No origin offers a device screen. The kind answers 501 and the screen says so. |
| 8 | Live sessions show the holder, Take and Release, ignore non-holder input, keep the last frame and the end reason | done for the holder, Take, Release, the last frame and the end reason. Non-holder input is ignored while the agent holds the session. |
| 9 | Security: 127.0.0.1 only, a token per run, a foreign Origin refused over HTTP and WebSocket, no viewer links or keys in page scripts or logs | done, with one gap in the evidence: the HTTP refusals were observed live (401, 403, 403 above), the WebSocket refusal was observed in the unit tests. The token is minted per run and kept in memory. It is printed once on the operator's own terminal when the surface starts, because that line is the link the operator opens. It is not written into the page, into any asset, or into any log file: the first load moves it into an HttpOnly cookie and redirects to a clean URL. The gateway form was checked the same way: the value it writes is not in the page, not in any answer the page reads, and not in the fleet config. |
| 10 | Browser checks at 360, 768 and 1280, light and dark, keyboard only, visible focus, no overflow, no console errors | done, 114 checks and 0 failures, including the first run on an empty fleet. |
| 11 | `gofmt -l`, `go vet`, `go test -race` pass; assets served by the binary, no CDN | done, see the build checks above. |
| 12 | Config editing: edit, validate, diff, save; invalid or stale edits never overwrite the file | done. Broken text is refused and the save button stays closed; a stale edit is refused with 409 and the file on disk is untouched. The guided forms on the Machines and Apps screens produce the same file's text: a proposal writes nothing, and the save is the same path. A guided save is refused while the config editor holds unsaved text, and nothing is written. The edits were made against a copy of the fleet config, never the repo's own file. |
| 13 | Evidence table with one row per capability | done, see above. |

## Known defects

These are open, not fixed:

- A validation error quotes the shadow path of the file rather than a path the
  operator typed.
- The diff view can show one empty line with a `+` on it.
- The deliberate stale-edit test ends in a 409 that is logged in the browser
  console, which reads as an error even though it is the correct answer.
- The first load of a screen probes the origins and takes 7.6 to 8.6 seconds
  when an origin does not answer. `/api/apps` is 130 ms in the same run.
- Opening a machine page revalidates the whole fleet config. Every request for
  one machine compiles every JSON schema and validates every plugin manifest
  again, because the doctor list calls `status.Doctor`, which calls
  `config.Validate`, and `config.Validate` loads the config itself. The fleet
  probe is cached for ten seconds (`inventoryTTL` in `internal/webui/webui.go`),
  but the config validation behind the doctor list is not. A clean fix changes
  the `config.Validate` contract so the caller can hand over the document it
  already loaded, so it is left open here.

## What was not done, and why

- The write scope is the one Round 10 names, and all of it is built: the
  operator-edited fleet config, a component's own config overlay, the gateway
  address and secret name, and the control of a live session. Apply, create,
  delete and lifecycle are not built and are never to be: the round-10 answer
  puts them in the CLI for good. `docs/adr/ADR-021-web-surface-and-operator-sessions.md`
  records this.
- Three live rows stay blocked, and each needs a thing this work cannot
  decide on its own: a device screen needs an origin plugin that offers one,
  an ephemeral machine needs an origin plugin for Daytona or Upstash Box, and
  clicking and typing into the browser picture needs a screen that takes
  input. The reason and the next step for each are in the evidence table
  above.
- The first-time-user repeat by a fresh subagent was run. It could not open a
  page, because Chrome would not start under its sandbox and the run had no
  permission to turn the sandbox off, so its screen quotes come from the page
  source and from the JSON bodies the API returned. It found five things. Four
  are fixed; the fifth is half fixed, and the reason is stated.

  | # | What it found | State |
  | --- | --- | --- |
  | B1 | The README never mentions `stratum web`. | fixed. The README now lists the verb and says what it prints. |
  | B2 | The origin's own credential (`origins.work.api_key`) was never named on the surface, only the four `secrets.*` names were, so a fleet with all four set still failed at the origin. | partly fixed. The surface now names the key, the file and the place in it, and how to get the value, without printing the value. The gateway form now writes the address into that provider's own config and the value into `auth.json`; the value is not shown anywhere on the page, and the answer the page reads carries the file and the place, not the value. There is still no general editor for `auth.json` beyond that one form. |
  | B3 | Home's next step offered a terminal on `build-runner`, a machine the origin could not reach, so the step failed. | fixed. The next step is now picked from the machine's reach. |
  | B4 | The first session on the working machine died with `400 {"error":"auth.json: open .../auth.json: no such file or directory"}`, a raw path and no next step. | fixed. The failure now names the key and the place to put it. |
  | B5 | The machine page said the provider did not answer and pointed at `stratum doctor`, which does not ask the origin. | fixed. The wording now says to check the origin, and the doctor block says that its checks are local. |

  It also reported that `stratum web --help` answers `unexpected argument
  "--help"`. That is the whole CLI, not this surface: `plan`, `status`,
  `apply`, `doctor` and `exec` answer the same way.

- No `goal-test-*` machine was created, touched or deleted in any vendor.
  Inventories before and after are in `docs/verification/live-mcp.md`.
