# stratum surface prototype (throwaway)

A mockup of the local web surface that stratum is expected to grow.
It exists to make the **UI/UX logic** legible and arguable, not to work.

Two layers, one page:

- the **home layer**: the view of the estate (machines, origins, components,
  checks) and the surface where apps are installed.
- the **live layer**: the sessions the machine-scoped MCP server is running
  right now, rendered as they happen.

- Nothing here is wired to the Go code. There is no backend, no fetch, no
  socket. The live layer is a scripted mock, not a stream.
- The data in `data.js` is mocked. Some of it is copied from this repo's real
  `config/`; the rest is invented to make the states visible.
- This branch is never merged. See "Branch policy" at the bottom.

## The first-run surface (v2)

This README describes the first prototype. There is a second one, built to
answer a sharper question: can a person who has never seen stratum get from
"I have nothing" to "an agent is running in a terminal" without reading an
instruction?

Open <http://127.0.0.1:8899/v2.html> (add `?new=1` for the empty first-run
state). Its notes, before/after comparison and scorecard are in
[V2.md](V2.md). The rest of this file is about the earlier prototype, which
is still served at `index.html` so the two can be compared.

## What question this answers

Not "does this product work" but:

- What is the information architecture of a stratum surface?
- How does an operator drill from "home" to "this one machine"?
- How is state presented, and in what order?
- How is "the origin did not answer" distinguished from "the machine is gone"?
- Is the surface a terminal, a dashboard, or a map?
- When a person drives stratum through the MCP server, what does that look
  like on screen? (see "The live layer")

The answer is one layout: a light, single-panel surface in the spirit of
magpie - one screen at a time, a left sidebar, and rows inside a white panel
rather than a dashboard of cards.

This prototype used to ship three variants (board, console, topology) so the
choice could be made by looking. They were removed: the comparison did its job,
and the surviving layout is the one the operator asked for. The other two are
recoverable from git history if the argument ever needs them back.

## How to run it

No build step, no dependency, no package manager. One command:

```sh
cd prototypes/web-ui
python3 -m http.server 8899
```

Then open <http://127.0.0.1:8899/index.html>.

The page also opens directly from the filesystem (`file://`), but the server is
what the backend-contract notes assume.

### Controls

| Control | Effect |
| --- | --- |
| `Esc` | clear the selected machine |
| sidebar | `home` `machines` `apps` `live`. It stays on the live screen too, because it is the way back |
| `live probes` chip | toggle live vs cached (mocked, see issue 130) |
| click a machine | open the detail drawer |
| click a session (live screen) | select that session on the page |
| `live` screen | the four pillars, live |

State lives in the URL: `?screen=home|machines|apps|live`,
and on the live screen `&session=s-3f2a` picks the session on the page.
`?screen=fleet` still works and lands on home.

## The layout

One light theme, one panel per screen. The left sidebar is the only
navigation: an icon and a label per view, the chosen one a tinted pill. There
is no variant switcher and no second chrome layer. Below 900px the sidebar
collapses to the icons alone.

- **home** is a list, not a grid of cards: a plain-language summary and the next
  step at the top, then one row per machine split into "needs attention" and
  "in sync", then the orphans an origin reports. Clicking a row opens the detail
  drawer over the page.
- **machines** is where the estate's power lives: the hosting providers and the
  keys they need, then power on/off, create, delete. Power is a separate axis
  from probe state, and the two are never merged into one chip.
- **apps** is the install surface: a searchable grid of the component catalog
  where each card carries its kind, what it does, and where the code comes from.
  Adding an app picks a machine or a set. The sets stay in an advanced section.

## The screens

| Screen | CLI verb | Shows |
| --- | --- | --- |
| home | `status` | the summary in plain words, the next step, one row per machine, the orphans |
| machines | none | the hosting providers and their keys, power on/off, create, delete. Power is a separate axis from probe state |
| apps | `config show` | the component catalog as an install grid, with descriptions and source links, plus the sets |
| live | none | the sessions the MCP server is running. Not a CLI verb - see below |

There were three more screens once: `inventory`, `doctor` and `diff`. They
went because they were read-only reports that repeated what the home screen
already said, and a screen you cannot change is a screen you do not use. Their
useful parts moved: the orphans are on `home`, and the failing checks are
folded into `what to look at` there. The catalog and the sets are on `apps`.
`diff` has no CLI verb yet (issue 132), so it was dropped rather than shipped
dimmed.

Edits on `apps` and `machines` change the local mock state only. Nothing is
written back to a config file, and nothing survives a reload.

## The words the surface uses

The surface is for a person, not for the CLI. The vocabulary is plain:

| On screen | Means | Not called |
| --- | --- | --- |
| home | the estate, and what needs attention on it | overview, dashboard |
| apps | the catalog you install from | plugins, marketplace |
| hosting provider | the company that runs your machines | vendor, platform |
| machine | one computer you can reach | host, node, server, instance |
| set | a named bundle of apps and machines | stack, group |

The screen says "hosting provider" where the operator picks the company that
runs a machine. `origin` stays in the code, in the config files and in the
advanced reference tables, because that is what this repo calls it.

### The apps screen

The catalog is a grid of cards, the way a plugin page reads. Each card says
what the app is (kind), what it does (description), and where the code comes
from (a link to the source, the way a GitHub URL does). The search box filters
the grid without losing the keystroke.

`+ Add` is the whole install flow: pick the machine to install on, or pick a
set of machines, and the app is declared there. It stays separate from
applying it, because declaring and applying are two different acts and the
surface says so.

The sets (what the config calls stacks) sit in a collapsed advanced section,
with one line saying how they relate to the rest.

### The hosting providers on the machines screen

Before a remote machine can exist, the company that runs it has to be
reachable, and that takes a key. So the machines screen opens with the
providers: the name, a link to their site, whether a key is saved, and a box to
type it in.

The value is never shown again and never kept: the prototype remembers only
that a key was saved, and the screen says so. A provider with no key cannot be
chosen for a new machine, and the create button says why instead of failing
quietly.

## The live layer

One screen. One work surface. **The session is the page.** The sidebar stays,
because it is the way back to the other views, but there is no prototype
banner, no row of session chips and no meta row around it. The page opens on
the thing that is happening right now.

From the top down, one column:

```
<header>  pillar | title | state | elapsed      [N sessions]
<p>       the one line of plain English saying what is happening
<p>       the caption: the machine, the origin, the state
<surface> the pillar's own view: chat, terminal, or the remote picture
<footer>  [show the N events]                     mock data
```

That is the whole page.

This is the third shape of this screen. The first was three columns - session
list, stage, event log - and it was too much to read at once. The second was
one column but still carried a nav, a banner, a chip strip and a meta row
around the stage. Chrome around the answer is still chrome. The operator's
question is "what is happening right now", and the page should be that answer
and nothing else. The one exception is the sidebar, which stays on every
screen because it is how you get back to the other views.

The session picker (the `N sessions` button) is a disclosure, not a panel. The
other sessions are one click away and out of the way until you ask.

The unit is a **session**, not a machine and not a component. A session is one
thing happening right now on one machine, and it is owned by whoever started
it (an operator, or an agent through the MCP server).

### The four pillars

The four things stratum is being asked to offer are four renderers of the
same session, not four screens.

| Pillar | What produces it | What the UI shows |
| --- | --- | --- |
| cloud agent | the agent component on the machine (`pi`), driven through the machine-scoped MCP server | a chat: what the agent said, the tool calls it made, and a composer you can type into |
| device | a device attached to a machine (an android device over `adb`) | the device screen with the tap marker on it, and the app in front |
| browser | the GUI desktop of the origin template (Chromium over VNC), driven over CDP | the browser window, its URL, the page, the cursor |
| ephemeral terminal | a machine that exists while the session does | the shell scrollback and a countdown on the machine's life |

### Three surfaces, three wires

Each pillar shows the thing itself, and each thing arrives over a different
wire. The prototype stands in for the wire; the wire is the part that has to
be right when this gets built for real.

| Pillar | What you see | The wire | What the prototype draws |
| --- | --- | --- | --- |
| cloud agent | a chat you can type into | ACP v2: `session/prompt`, then `session/update` carries `agent_message_chunk` and `tool_call_update` | a real focusable composer and a scripted transcript |
| ephemeral terminal | the bash it ran, live | a PTY stream over a websocket | the session output in a real xterm.js terminal |
| browser use | the page, frame by frame | CDP `Page.startScreencast` | a drawn picture of the page |
| device use, android | the phone screen, live | `adb exec-out screencap`, or scrcpy H.264 | a drawn phone screen |
| device use, linux VM | the VM desktop | xrdp + guacd, or noVNC + websockify | a drawn desktop frame |

One correction, because it is the one people get wrong: **browser use does not
go over RDP.** RDP is for a full Linux VM desktop. A browser page comes over
CDP screencast, and an android screen comes over adb.

### The MCP render path

This is the shape borrowed from stitch: **the MCP server is the API, the web
UI is the viewer.** The agent calls an MCP tool; the server does the work and
publishes what happened; the surface renders it. The surface does not need to
be open for the work to happen.

One exception, and it is deliberate: the cloud agent's composer sends a
message back to the agent. Everything else on the page is a viewer.

The event log makes that path visible. It sits behind the `show the N events`
button in the foot, and its first line is always the call that started the
stream:

```
mcp: stratum.browser.navigate -> s-3f2a frame 148
```

Everything below it is what came back.

### The honest parts

- **The GUI desktop is a template fact, not a component fact.** The
  `agent-browser` component today is headless Chromium over CDP; the GUI
  (Chromium, VNC, Xfce) comes from the **origin template**. The prototype
  shows the GUI because the product wants it, but the component config does
  not promise it yet.
- **A stopped stream is a state, not an empty pane.** `s-0c22` ended when its
  MCP client disconnected. It keeps its last frame, greys out, and says why.
  Losing the connection is a different fact from "nothing is happening".
- **The ephemeral terminal has a bounded life.** `s-8e17` runs on `scratch-01`,
  a machine that exists only for that session. When the time runs out the
  session ends and the machine is destroyed with it - the home screen keeps it
  as an orphan until the next `status` run. That is the point of the pillar.

### Where it stands

The live screen is scripted. `live.js` advances a clock and pushes fake frames
and fake events; there is no socket and no server. What the prototype is
really arguing is the shape: one session at a time, filling the page, with the
other sessions one click away and the event log folded away until it is asked
for.

Each session carries a scripted sequence (`seq` in `data.js`), so the browser
pointer, the device tap and the agent's step list actually move. A mock that
does not move cannot tell a live stream from a dead one.

Two things on the page are genuinely interactive, not scripted:

- the **chat composer**. You can type into it and send, and the agent answers.
  It is a real focusable input, it keeps your text when the send fails, and it
  says what went wrong and what to do next.
- the **pointer handoff**. Press it and the agent hands the pointer over; press
  it again and you hand it back. The handoff takes a moment, so the button
  rests while it is on its way and the line says so.

Both fail on the first attempt for one seeded session, so the failure state is
reachable without a debugger.

### The live screen's own files

The live layer was split out of `app.js` so the home layer screens and the live
screen could be argued about separately.

| File | What it holds |
| --- | --- |
| `live.js` | the live state, the paint loop, the three surfaces, the composer |
| `surfaces.js` | how each pillar's output is drawn into rows and elements |
| `terminal.js` | the xterm.js terminal for the ephemeral terminal pillar |
| `live.css` | the live screen's own styles, kept out of `ui.css` |
| `vendor/` | xterm.js 5.5.0, vendored (MIT, see `vendor/xterm-LICENSE`) |

**Why xterm.js and not wterm.** The repo has no bundler, no package manager
and no JS toolchain, so anything the browser loads has to be a plain `<script>`
tag. xterm.js ships a UMD bundle and a UMD `addon-fit`, so it is three tags
and a stylesheet. wterm is the better long-term renderer (a Zig/WASM VT core
drawing DOM text rows), but its published `@wterm/dom` is ESM-only against a
separate WASM core, so it needs a bundler or an import map this repo does not
have. If a build step ever arrives, wterm is the upgrade.

### The state matrix

`states.csv` is the design-qa state matrix for the live screen: which surface
has which interaction state, and where the evidence is. `qa/` holds the
captures it points at.

| Surface | Kind | States |
| --- | --- | --- |
| Cloud agent transcript | data_view | 5 |
| Cloud agent composer | form | 6 |
| Send message | action | 6 |
| Take the pointer | action | 6 |
| Session picker | control | 5 |
| Remote picture | media | 3 |
| Ephemeral terminal | data_view | 5 |
| Live session page | page | 3 |

The checker passes it clean:

```
design-qa state matrix: COMPLETE  (8 surfaces, 100% of required states covered; 0 blocker, 0 high, 0 warn)
```

The states a mock cannot reach are marked `NA` with the reason, not marked
`DONE`. There is no fetch, so the transcript has no loading state and no empty
state; there is no invalid message, so the composer has no validation error
state; the picker is never disabled. The focus states are evidenced from a
browser check, because the collector could not read computed focus styles.

## The data (mocked, and here is exactly how much)

`data.js` holds one global `MOCK` object. It is not generated and it is not
read from disk.

| Part | Source |
| --- | --- |
| `origins[]` | real names and capabilities from `config/origins/`, plus the key each one needs and where to get it |
| `componentAxis[]` | the real component list and kinds from `config/components/`, plus the description and the source URL shown on the app card |
| `clientAxis` | the real client list from `config/clients/` |
| `stacks[]` | a stack example, shaped like `config/stacks/` |
| `machines[]` | **invented.** names, runtimes and states are made up to show every state |
| `orphans[]`, `checks[]` | invented, shaped like the envelopes in `internal/status/report.go` |
| `sessions[]` | **invented.** machine and origin names are real, the sessions and frames are made up |

The sessions use real names on purpose: `dev-box`, `build-runner` and
`laptop` sit on real origins, and the components they run (`agent-browser`,
`pi`) are real components. Only the session ids, the frames and the event
texts are invented.

Two deliberate additions sit on top of the real data:

- `here` is an **adopted** origin (ADR-008) holding the local machine.
- `personal` is an origin that **did not answer**, so `work4` is `unreachable`.

The second one is the point of the whole prototype. `status.State` has no
value for "the origin did not answer", so today that machine renders as
`missing` - the same as a machine whose remote is really gone. The prototype
shows what the surface should do instead, and the backend contract panel lists
the missing state as a `needed` item.

**No secret values appear anywhere.** Secret *names* appear (for example
`github-token` on a blocked machine). No values, no `auth.json`.

## The backend contract

The bottom panel lists what the stratum binary would have to give the surface.
It is split into `ready`, `needed` and `later`, and it is updated as the
prototype changes.

- The read half is JSON-ready. `internal/status/report.go` already defines the
  envelope the home screen renders: `Report{Verb, Machines, Orphans, Graph,
  Checks, Steps, Summary, Next, Problems}`.
- The live half is **planned, not built**, and it is the bigger of the two
  gaps. The live screen needs `stratum session list --json`, a live event
  channel from the machine-scoped MCP server over the local listener and token
  (issues 126 and 131), a typed event envelope that every stream kind shares,
  frame delivery for the browser and device pillars, and a bounded lifetime
  for the ephemeral terminal. All of those are listed as `needed` in the
  contract panel. Nothing on the live screen is wired to the Go code: every
  session, frame and event on it is invented in `data.js`.
- The mutating half is not, and is not being asked for.

The `ENVELOPE` panel next to it prints the actual JSON the current screen
rendered, so the contract claim can be checked against what was drawn. On the
live screen it prints the session list instead, with the same shape of claim:
here is the JSON the surface would need to draw this.

## Decisions this implements

| Issue | Decision | Where it shows |
| --- | --- | --- |
| 119 | the machine-scoped MCP server is the source of the live streams | the live screen, and the `mcp:` line at the head of every event log |
| 123 | the surface is human-facing, local, single operator | the whole prototype |
| 124 | the surface does not own fleet-admin operations | no apply, update or delete. The apps screen edits the local mock state only, and says so on the page |
| 125 | one operator, a team, or other devices | one local token chip, no login |
| 126 | how the surface is served | served from the binary on 127.0.0.1 |
| 132 | what the fleet-wide diff compares against | not built yet. There is no diff screen until the verb exists |

## Deliberately out of scope

- **Apply, update, delete.** Closed as out of scope for v1 (issue 124). The
  approval UI is a separate piece of work; this prototype does not pre-empt it.
- **Run history and rollback** (issue 129). The CLI needs it first.
- **A fleet-wide apply aggregate.** `apply` aborts at the first failing
  machine, so there is no fleet result to render yet.
- **Any write path to the estate.** The apps and machines screens change the
  local mock state only. Nothing is written to a config file and nothing is
  sent to a machine.

## Open questions this surfaces

1. **Live vs cached** (issue 130). A `last-seen` time per machine is needed to
   label a cached row honestly. The chip in the top bar is the placeholder.
2. **The local token** (issue 131). The top bar shows `127.0.0.1 + local
   token`; how that token is minted and where it lives is still open.
3. **The missing state.** "The origin did not answer" has to become a real
   state, or the surface has to infer it from the origin's reachability. Both
   are defensible; the prototype picks the first and says so.
4. **Component detail inside the status envelope.** The envelope carries a
   component count; the per-component list lives in the graph envelope. Which
   one the home screen draws from is not settled.
5. **Sessions-first or estate-first.** With the live layer in, the surface has
   two halves that want to be the front door. The pick in this prototype is
   the **home screen as the front door** and the live layer as the
   running view: the operator starts at home because it says what the
   estate looks like, and the next step points at the machine or
   setting that has to change first. A surface that only reports and never
   acts is a dead end, so the home summary carries the next step as a
   click, not as CLI wording.
6. **How many sessions at once.** The page shows one session; the picker
   holds the rest. Whether the page should split into several frames at once
   is unanswered, and it is the question that decides how much screen the
   browser and device pillars need.

## Keyboard

`Esc` clears the selected machine.

## Branch policy

This lives on the `prototype/web-ui` branch and is **never merged into
`main`**. It is a primary source for the arguments above, not a step toward
shipped code. The validated decisions belong in the real code and in the
issues, not here.

Nothing in this directory is imported by the Go build, and the Go build does
not know it exists.
