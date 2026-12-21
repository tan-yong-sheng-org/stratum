# stratum surface prototype (throwaway)

A mockup of the local web surface that stratum is expected to grow.
It exists to make the **UI/UX logic** legible and arguable, not to work.

Two layers, one page:

- the **fleet layer**: the read-only view of the estate (machines, origins,
  components, checks).
- the **live layer**: the sessions the machine-scoped MCP server is running
  right now, rendered as they happen.

- Nothing here is wired to the Go code. There is no backend, no fetch, no
  socket. The live layer is a scripted mock, not a stream.
- The data in `data.js` is mocked. Some of it is copied from this repo's real
  `config/`; the rest is invented to make the states visible.
- This branch is never merged. See "Branch policy" at the bottom.

## What question this answers

Not "does this product work" but:

- What is the information architecture of a stratum surface?
- How does an operator drill from "the fleet" to "this one machine"?
- How is state presented, and in what order?
- How is "the origin did not answer" distinguished from "the machine is gone"?
- Is the surface a terminal, a dashboard, or a map?
- When a person drives stratum through the MCP server, what does that look
  like on screen? (see "The live layer")

The answer is not one design. It is three, so the choice can be made by looking.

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
| variant bar, bottom right | switch the three variants |
| `1` `2` `3` | switch the three variants |
| `Esc` | clear the selected machine |
| top nav | `fleet` `inventory` `doctor` `config` `diff` `live`. Not on the live screen; that page has its own way back |
| `live probes` chip | toggle live vs cached (mocked, see issue 130) |
| click a machine | open the detail drawer, or select the row (console variant) |
| click a session (live screen) | select that session on the page |
| `live` screen | the four pillars, live |

State lives in the URL: `?variant=board|console|topology`,
`?screen=fleet|inventory|doctor|config|diff|live`, and on the live screen
`&session=s-3f2a` picks the session on the page.

## The three variants

All three render the same mocked envelope and differ only in how the fleet is
laid out and navigated. They are not skins over one another.

### board

A triage board. One "needs attention" list at the top, ordered worst first,
then a card per machine.

- The job of the first screen is to answer "what needs me".
- The worst machine is one glance away; the healthy ones are below the fold.
- Drill-down is a drawer, so the fleet stays visible behind it.
- Supports: the operator has many machines and cares about the exceptions.

### console

A terminal-shaped surface with a persistent verb rail down the left.

- The rail lists the **real CLI verbs** (`status`, `inventory`, `doctor`,
  `config show`, `diff`), so the surface reads as the CLI, not as a different
  product wearing the CLI's data.
- The rail is the only control surface in this variant; the app chrome steps
  aside, so there is exactly one way to move around.
- The fleet renders as a table of `MACHINE / ORIGIN / RUNTIME / COMP / STATE`,
  one row per machine.
- Clicking a machine selects the row rather than opening a drawer.
- Supports: the operator thinks in commands and wants the CLI's shape on screen.

### topology

Origins as containers, machines inside them, a component matrix on the right.

- The origin is the container, so the shape of the fleet is the shape of the
  origins.
- An origin that did not answer is drawn as a box that says so, with the
  machine it owns inside it marked `unreachable`. It is not an empty box.
- The matrix answers "which machines have which components" in one view.
- Supports: the operator's mental model is the estate, not a task list.

## The screens

| Screen | CLI verb | Shows |
| --- | --- | --- |
| fleet | `status` | the machine list, in the variant's layout |
| inventory | `inventory` | machines, orphans, and the next hint |
| doctor | `doctor` | the checks, with their summaries |
| config | `config show` | origins, components, clients, stacks |
| diff | `diff` | dimmed. There is no `diff` verb in the CLI yet (issue 132) |
| live | none | the sessions the MCP server is running. Not a CLI verb - see below |

`diff` is rendered but marked `soon`, so the shape can be argued about before
the backend can support it.

## The live layer

One screen. One work surface. **The session is the page.** There is no nav, no
prototype banner, no row of session chips and no meta row around it. The page
opens on the thing that is happening right now.

From the top down, one column:

```
<header>  pillar | title | state | elapsed      [N sessions] [fleet]
<p>       the one line of plain English saying what is happening
<p>       the caption: the machine, the origin, the state
<surface> the pillar's own view: chat, terminal, or the remote picture
<footer>  [show the N events]                     mock data
```

That is the whole page.

This is the third shape of this screen. The first was three columns - session
list, stage, event log - and it was too much to read at once. The second was
one column but still carried the nav, a banner, a chip strip and a meta row
around the stage. Chrome around the answer is still chrome. The operator's
question is "what is happening right now", and the page should be that answer
and nothing else.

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
  session ends and the machine is destroyed with it - the fleet screen keeps it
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

The live layer was split out of `app.js` so the fleet screens and the live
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
| `origins[]` | real names and capabilities from `config/origins/` |
| `componentAxis[]` | the real component list and kinds from `config/components/` |
| `clientAxis` | the real client list from `config/clients/` |
| `stacks[]` | a stack example, shaped like `config/stacks/` |
| `machines[]` | **invented.** names, runtimes and states are made up to show every state |
| `orphans[]`, `checks[]` | invented, shaped like the envelopes in `internal/status/report.go` |
| `diffStates{}` | the diff vocabulary from issue 132, not from code |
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

The bottom panel of every variant lists what the stratum binary would have to
give the surface. It is split into `ready`, `needed` and `later`, and it is
updated as the prototype changes.

- The read half is JSON-ready. `internal/status/report.go` already defines the
  envelope the fleet screen renders: `Report{Verb, Machines, Orphans, Graph,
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
| 124 | the surface does not own fleet-admin operations | no apply, update or delete anywhere |
| 125 | one operator, a team, or other devices | one local token chip, no login |
| 126 | how the surface is served | served from the binary on 127.0.0.1 |
| 132 | what the fleet-wide diff compares against | the diff screen's state vocabulary |

## Deliberately out of scope

- **Apply, update, delete.** Closed as out of scope for v1 (issue 124). The
  approval UI is a separate piece of work; this prototype does not pre-empt it.
- **Run history and rollback** (issue 129). The CLI needs it first.
- **A fleet-wide apply aggregate.** `apply` aborts at the first failing
  machine, so there is no fleet result to render yet.
- **Any write path.** There is no button here that changes anything.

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
   one the fleet screen draws from is not settled.
5. **How many variants.** This prototype offers three because the point is the
   choice. The real surface will be one.
6. **Sessions-first or fleet-first.** With the live layer in, the surface has
   two halves that want to be the front door. The pick in this prototype is
   the **live screen as the home surface** and the fleet as the inventory
   view: the reason the operator has the surface open is that something is
   happening. But the fleet is the denser information, and an operator who
   only ever looks at estate will want it first. This is the question to
   answer on issue 120.
7. **How many sessions at once.** The page shows one session; the picker
   holds the rest. Whether the page should split into several frames at once
   is unanswered, and it is the question that decides how much screen the
   browser and device pillars need.

## Keyboard

`1` `2` `3` switch variants. `Esc` clears the selected machine.

## Branch policy

This lives on the `prototype/web-ui` branch and is **never merged into
`main`**. It is a primary source for the arguments above, not a step toward
shipped code. The validated decisions belong in the real code and in the
issues, not here.

Nothing in this directory is imported by the Go build, and the Go build does
not know it exists.
