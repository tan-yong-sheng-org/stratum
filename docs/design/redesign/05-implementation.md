# Implementation proposal

What would have to change, in the prototype, in the CLI and in the product, to
turn the proposal in `03-wireframes.md` into a surface a person can use.

This is a proposal. Nothing described here has been built. The thing being
audited is the throwaway prototype in `prototypes/web-ui/` (branch
`prototype/web-ui`, PR 158). The short version: keep the craft, replace the
information architecture, and build the mutating screens only when the verbs
they call exist.

## 0. The one constraint that shapes everything else

The redesign cannot start from the mutating screens the wireframes draw,
because the tracker has already decided what the first version of the human
surface is allowed to do.

Issue #120, "Map: stratum human-facing surface", scopes a read-only local
surface and puts apply, update, delete, create, config edits, component
install and snapshot explicitly out of scope for v1.

Issue #124, "Does the human surface own fleet-admin operations", was closed
with this resolution:

> the human surface does not own fleet-admin operations in the first version.
> It is read-only... The surface exposes `inventory`, `status` and `doctor`
> only.

and

> The durable half of "review and approval" is therefore pulled out of the UI
> and into the CLI

So the roadmap below runs in two tracks.

- **Track A** ships against the CLI as it is today: `status`, `inventory`,
  `doctor`, `plan`, `graph`, `config show` (`docs/design/cli-surface.md:38-40`).
- **Track B** ships when a named backend issue lands. Every Track B row names
  the issue it waits on.

This is not a reason to draw fewer screens. The wireframes draw all seventeen
so the design can be judged as a whole, and every screen carries a status
label saying whether it is shipped, planned or a proposal. What changes here
is only the order of the work.

## 1. What already exists and should be reused

Most of the prototype's craft is worth keeping. The audit in
`02-product-design.md` section 3.8 says the same thing: the visual craft is
ahead of the information architecture.

### 1.1 From the prototype

| Keep | Where | Why |
|---|---|---|
| The shell: fixed sidebar, one main column, one screen of reading | `prototypes/web-ui/index.html:47-61`, `app.js:1639-1661` | one shell for seventeen screens is the cheapest consistency there is |
| One icon set, drawn as an SVG sprite | `app.js:70`, `index.html:13` | a mixed icon set reads as a mixed product |
| One status chip vocabulary, a word beside every dot | `app.js:41` (`stChip`) | the state vocabulary is already consistent everywhere it appears |
| The plain-English explainer, "why" next to "what" | `app.js:182` (`why`), `app.js:222` (`plainWhy`) | the single best idea in the surface, and the one the redesign leans on hardest |
| The home summary sentence | `app.js:293` (`homeSummary`) | it says what happened, in one sentence, to a person |
| The next-step row with a button | `app.js:336` (`homeNext`) | a junior lands on home and is told what to do |
| The empty state that names what is missing | `app.js:660` | one line, one sentence, no illustration |
| A search field that keeps the caret | `app.js:1956-1966`, comment at `app.js:1646-1649` | the input handler repaints the grid alone |
| The drawer shell, if a detail still fits in a drawer | `app.js:1664` | a drawer is the right shape for a short peek, not for a page |
| Delete as a two-step action, not a single click | `app.js:977` (`deleteCtl`), `app.js:25` (`S.pendingDelete`) | destructive actions get a confirmation that costs one click |
| The hosting provider key block | `app.js:993` (`providerBlock`) | the credential is asked for before the form, not after |
| The whole live layer: terminal, browser and device surfaces | `live.js`, `surfaces.js`, `terminal.js` | the session layer is the product's headline capability and it is already drawn |

### 1.2 From the CLI and the backend

| Use | Where | Notes |
|---|---|---|
| `stratum status --json` | `internal/status/report.go` | the envelope the whole surface reads from. It carries per-machine name, origin, runtime, component count, state, missing secrets, drift, unapplied, probes, client links and notes (`internal/status/report.go:49-82`) |
| The report envelope | `internal/status/report.go:119-131` | one struct for every read-only verb: machines, orphans, graph, checks, steps, summary, next, problems |
| The state vocabulary | `internal/status/report.go:10-15` | six words: `ok`, `drift`, `blocked`, `missing`, `skipped`, `fail`. There is no "did not answer" (see section 6.1) |
| `stratum inventory --json` | `internal/status/` | machines and their components |
| `stratum doctor --json` | `internal/status/` | the checks behind home's "being verified" list |
| `stratum plan --json`, `stratum graph --json` | `internal/plan/` | what the config intends, before anything runs |
| `stratum config show --json` | `internal/config/` | the app catalogue and the axes behind it |
| The client link health record | `internal/status/report.go:38` | already displayable, and already safe: it excludes pairing codes and the full client record |
| The per-origin capability matrix | `config/origins/README.md:80` | each origin's supported verbs are already written down as a table. Publishing it in the UI is presentation, not backend work |
| The `ssh-config` command | `config/origins/README.md:35` | `ssh-config <name>` already prints a `~/.ssh/config` Host block, so "give me a shell" is close to free |

## 2. The design system, as a short list

Not a component library. Eight changes to the stylesheet and the markup, and
nothing else. The audit found three real gaps and the research found five
patterns worth copying.

**Fix, because the audit found them.**

1. A focus ring on the rail. `.screens button` (`prototypes/web-ui/ui.css:77-88`)
   is the only control group without one, while `.mname` (`ui.css:402`),
   `.pbtn` (`ui.css:422`), `.sel` (`ui.css:659`), `.appq` (`ui.css:724`),
   `.tbtn` (`ui.css:816`) and `.adv > summary` (`ui.css:845`) all have one.
   Keyboard focus on the primary navigation falls back to the browser default
   today.
2. Legible explanations. `.note` (`ui.css:199`) is 12px in `--faint`
   (`#a1a1aa`, `ui.css:16`), about 2.5 to 1 against a white panel where WCAG
   AA asks 4.5 to 1 of body text. Every plain-English explanation in the
   product uses this class.
3. An emphasis hierarchy on home. The summary sentence, the next-step row and
   the issue list are the same weight today (`app.js:481-493`).

**Add, because the research asked for it.**

4. A state for "the provider did not answer". Nothing in the surface can say
   this, because no such state exists in the vocabulary. This one needs the
   backend (section 6.1).
5. A countdown on an ephemeral session. Among the remote-access products,
   AWS Device Farm is the only one that shows remaining time on screen, and
   the corpus calls it the most-scorned-for, least-shipped element:
   "every other product hides the expiry and users discover it by being
   disconnected" (`research/remote-browser-device.md:23-25`). It is not a
   fringe idea outside that family either: E2B shows a live countdown in the
   sandbox detail header (`research/ephemeral-sandbox.md:108-111`), and
   Codespaces renders a deadline inline, "Expiring in 4 days", with a Keep
   action beside it (`research/codespaces.md:384-388`).
6. A "not in your list" row that says Stratum will not touch it. The
   prototype already has this block (`app.js:512-518`); the redesign keeps it
   and gives it a name a person can find.
7. A row that says why a machine cannot be cleared by hand. A machine a set
   carries is owned by the set (`app.js:701-702`), and today the UI shows the
   fact with no sentence attached.
8. One plain-English sentence per state, taken from `plainWhy`
   (`app.js:222`). This is the pattern that makes the internal vocabulary
   survivable.

## 3. Track A: work that needs no backend change

Everything in this section can be built against the CLI as it stands, inside
the prototype or in whatever the surface becomes.

| # | Change | Touches | Size |
|---|---|---|---|
| A1 | Rename the `live` rail item to `sessions`, and add `settings` as the fifth item | `app.js:17-23`, `app.js:1613-1623` | half a day |
| A2 | Move the kind badge off every app card and into one advanced table | `app.js:668-698` (`appCard`), `app.js:751` (`advSection`) | half a day |
| A3 | Replace "origin" with the hosting provider's name on every machine row, and keep the origin in the advanced table | `app.js:1111` | two hours |
| A4 | Replace "probe state" with a word a person can act on | `app.js:1108` (table header) | two hours |
| A5 | Fix the focus ring and the note contrast | `ui.css:77-88`, `ui.css:199`, `ui.css:16` | two hours |
| A6 | Add the emphasis hierarchy on home | `app.js:475-531` | half a day |
| A7 | Give every list an empty state that names the action that fills it | `app.js:660` is the pattern | half a day |
| A8 | Turn the machine drawer into a page with five tabs, built from the same envelope | `app.js:536-590`, `app.js:1664` | two days |
| A9 | Rewrite the Apps screen as a marketplace: an icon tile, a category, the source URL, what the app does, one primary action | `app.js:625-638`, `app.js:668-698` | two days |
| A10 | Add a session list and a session detail, drawn from the live layer | `live.js`, `data.js:429-657` | two days |
| A11 | The settings screen: hosting provider keys, the advanced table, the catalogue | `app.js:993-1029`, `app.js:751-817` | two days |
| A12 | Publish the per-origin capability matrix and the `ssh-config` output | `config/origins/README.md:80`, `config/origins/README.md:35` | two hours |

About thirteen days of work, in the order above. That is the whole of what a
read-only surface needs to become the redesign.

## 4. Track B: work that needs a backend or CLI change

| # | What the screen needs | The verb or endpoint | Blocked on | Screens |
|---|---|---|---|---|
| B1 | Create a machine | a create verb | issue #124 puts it out of scope for v1 | 3 |
| B2 | Adopt a machine that already exists | a connect path that survives a restart | **no issue covers this**. Section 7 opens one | 4 |
| B3 | Install an app | the mutating `apply` verb | issue #124 | 8 |
| B4 | Configure an app | a way to write settings back to a component | issue #124 | 9 |
| B5 | List the open sessions | `stratum session list --json` | the mock contract marks it "needed" (`data.js:674`) | 10, 11, 12 |
| B6 | See a session as it runs | a live event channel over the local listener and token | issues #126 and #131 | 11, 12 |
| B7 | Add a new kind of surface | one typed event envelope, so a renderer does not need a new endpoint | the mock contract marks it "needed" (`data.js:676`) | 12 |
| B8 | Know when an ephemeral session ends | a session with a bounded lifetime | the mock contract marks it "needed" (`data.js:678`) | 14 |
| B9 | Read the screen text of a stream | the text of a stream, not only the picture | `data.js:677` | 12 |
| B10 | Per-component state in the machine page | per-component state inside the envelope | `data.js:671` | 5 |
| B11 | Say "the provider did not answer" | a new state in the vocabulary | `data.js:670` | 5, 13 |
| B12 | Say when a machine was last seen | a last-seen time per machine | issue #130 | 5 |
| B13 | Show what would change | `stratum diff` | issue #132 | 5, 9 |
| B14 | Read the run history | run history and a rollback registry | issue #129 | 16 |
| B15 | Talk to the agent | the machine-scoped MCP server | issue #119 | 12, 13 |
| B16 | Show what an action cost | a cost model | **Stratum has none at all**. Section 6.2 | 3, 5 |
| B17 | Restore a snapshot | a restore verb | the origins README advertises `snapshot save\|restore\|list` (`config/origins/README.md:36`), but only `SnapshotSave` (`internal/apply/snapshot.go:28`) and `SnapshotList` (`internal/apply/snapshot.go:34`) exist. There is no restore anywhere in the tree | 16 |
| B18 | Stop an ephemeral session without discarding it | a session pause that keeps its files | E2B ships Pause beside a destructive Kill, so "stop it and keep the state" is a different verb from "throw it away" (`research/ephemeral-sandbox.md:137-154`). A Stratum session has one `ttl_seconds` and no manual stop, so the two are the same action today | 8 |
| B19 | A catalogue the UI can render: a category, a project link and the fact flags per app | the catalogue in the JSON form of `stratum config show`, carrying `category` and `homepage` | `Component` already parses `homepage` (`internal/config/plugins.go:74`) and no component sets it; `category` is a new key, one line per component. `stratum config show` has no `--json` flag today (`cmd/stratum/main.go:144`), so the catalogue needs one first | 6, 7 |

## 5. Architecture, if the surface graduates

The prototype has no server, no build step and no persistence. That is right
for a prototype and wrong for a product. If this surface becomes real, four
things change, and none of them are in the UI layer.

**One process, one source of truth.** The surface is a local client of the
CLI. It does not talk to a hosting provider, does not read the config
directory directly, and does not reimplement any of the state logic. Every
read is a CLI invocation with `--json`; every write is a CLI invocation that
mutates, when and if #124 allows it. Issue #126 settled the serving shape:
127.0.0.1 with a local token.

**One envelope, one renderer.** The report envelope
(`internal/status/report.go:119-131`) is the contract. The mock's own
contract table says the same thing in plain words (`data.js:660-687`): the
envelope is "ready", the rest is "needed" or "later". A screen that needs a
field the envelope does not have must wait for the envelope, not patch around
it.

**One event envelope for every stream kind.** A browser, a device, a terminal
and an agent are different surfaces over one typed event stream
(`data.js:676`). The live layer already works this way: the picture is
"drawn from the very lines the agent reads, so the picture and the agent can
never disagree about what is on the screen"
(`prototypes/web-ui/live.js:1-30`). Adding a renderer must not add an
endpoint.

**The surface never mutates in v1.** Not because it is forbidden, but because
the durable half of review and approval lives in the CLI. When the browser
does get a mutating verb, it gets the same confirmation the CLI has, and it
gets it before the action, not after.

## 6. The three product gaps the research exposed

### 6.1 There is no state for "the provider did not answer"

The vocabulary has six words (`internal/status/report.go:10-15`): `ok`,
`drift`, `blocked`, `missing`, `skipped`, `fail`. There is no word for "the
origin did not answer". The mock contract says so in as many words
(`data.js:670`).

The consequence is the worst failure in the product: a machine on an
unreachable origin renders as missing, and "missing" is
indistinguishable from "you do not have this machine". Every comparable
product separates the two, and the UI cannot draw a state the data cannot
express. This is one new `State` constant, one new column in the report, and
one new chip.

### 6.2 There is no cost model

Every managed platform in the reference set prices at the point of choice.
Supabase, Vercel, Fly.io, Render and Codespaces all show the cost of a
compute size next to the size itself, in the same screen where the person
picks it (`research/supabase.md`, `research/vercel.md`,
`research/managed-paas-vendors.md`).

Stratum has no cost model at all. There is no price on a machine, no price
per hour, no price per app. "Create a machine" therefore cannot show a
price, and a person cannot tell whether the thing they are about to make
costs them money.

This is not a UI task and it is not in scope for the redesign. It is named
here because a machine-creation screen without a price is the one screen
where the redesign will look incomplete for a reason that has nothing to do
with the redesign.

### 6.3 A capability is advertised that does not exist

`config/origins/README.md:36` lists `snapshot save|restore|list` as an
optional origin capability. The implementation has `SnapshotSave`
(`internal/apply/snapshot.go:28`) and `SnapshotList`
(`internal/apply/snapshot.go:34`), and no restore function anywhere in the
tree. If the UI ever publishes the capability matrix, it will publish this
one too, so the gap has to be closed or the row has to say "not yet".

## 7. The one issue to open

Nothing in the tracker covers the flow in wireframe screen 4: adopting a
machine that already exists. The nearest neighbour is #59, "Draft: enroll
stratum hosts into T3 Connect", and it is deferred. Usability scenario D in
`04-evaluation.md` fails on exactly this step.

Proposed issue:

**Title:** Adopt a machine that already exists

**Body:**

> A person who already has a computer - a laptop, a home server, a VM they
> set up themselves - has no path into Stratum. The surface can create a
> machine through a hosting provider (`app.js:1058-1123`), and it can list
> machines it knows about, but there is no way to say "this machine, the one
> I am typing at, is mine now".
>
> The connect path has to survive a restart. A machine that has to be
> re-adopted every time Stratum starts is not adopted, and the failure mode
> is silent: the machine disappears from the list and the person is left
> guessing whether they did something wrong.
>
> What is needed:
>
> - a way to register an existing machine, over SSH or the same local
>   transport the origin plugins already use
> - a durable record that survives a restart
> - a state for "this machine is not answering", which is the same gap as
>   `data.js:670`
> - a way to remove it again, with the same confirmation the delete button
>   already has (`app.js:977`)
>
> Related: #59 (deferred), #120, #124.

## 8. A prioritised roadmap

### Track A, read-only, ships against today's CLI

| Order | Work | Depends on | Roughly |
|---|---|---|---|
| 1 | A5, the focus ring and the note contrast | nothing | two hours |
| 2 | A1, the five-item rail | nothing | half a day |
| 3 | A3, A4, the internal words off the machine screen | A1 | half a day |
| 4 | A2, the kind badge off the app cards | nothing | half a day |
| 5 | A12, the capability matrix and the ssh-config output | A1 | two hours |
| 6 | A6, A7, the emphasis hierarchy and the empty states | A1 | one day |
| 7 | A9, the Apps screen as a marketplace | A2, and B19 for the category and the source link | two days |
| 8 | A8, the machine details page | A3 | two days |
| 9 | A10, the session list and detail | nothing | two days |
| 10 | A11, the settings screen | A2 | two days |

### Track B, one row at a time, each gated on its issue

| Order | Work | Gated on |
|---|---|---|
| 1 | B19, the catalogue the Apps screen renders | a `--json` form of `stratum config show` |
| 2 | B5, B6, the session list and the live stream | #126, #131, and a `session list` verb |
| 3 | B11, the "did not answer" state | a new `State` constant |
| 4 | B10, B12, per-component state and last-seen | #130 |
| 5 | B2, adopting an existing machine | the new issue in section 7 |
| 6 | B13, `stratum diff` | #132 |
| 7 | B17, snapshot restore | a new verb |
| 8 | B3, B4, install and configure | #124, if and when it is reopened |
| 9 | B1, create a machine | #124 |
| 10 | B14, B15, the run history and the MCP server | #129, #119 |
| 11 | B18, pausing an ephemeral session | a session pause that keeps its files |

## 9. The 8-hour allocation

The brief asks for 8 hours as a planning target for the design work, not for
the build. This is where those hours went, and what is left.

| Block | Hours | What it bought |
|---|---|---|
| Reading the repo and the prototype | 1.0 | the audit in `02-product-design.md` section 3, every claim with a file and a line |
| Comparative research | 3.0 | 29 research files, 25,852 lines, 2,232 distinct sources, in `research/` |
| Information architecture | 1.0 | three navigation options and the choice, `02-product-design.md` section 4 to 5 |
| Wireframes | 2.0 | seventeen screens with their states, `03-wireframes.md` |
| Evaluation | 0.75 | the baseline scorecard, the three visual directions, the three iterations, six usability scenarios, `04-evaluation.md` |
| This document | 0.25 | the two tracks, the roadmap, the one new issue |

Left undone, and named rather than hidden: no one has run the prototype with a
person. Every score in `04-evaluation.md` is a simulated evaluation. The
first hour of real work is a usability session with one person from each
persona, against wireframes 3, 4, 8 and 10.

## 10. What this proposal deliberately does not do

- It does not remove a backend capability to make the UI simpler. The
  install-versus-configure split survives in fourteen of the fifteen products
  in the reference set (`research/comparable-platforms.md:1437-1466`); it is
  moved out of the app card and kept in one advanced table, not deleted. The
  cost of merging it on the ordinary surface is stated in
  `01-research.md` section 7.3.
- It does not replace the CLI. The durable half of review and approval stays
  in the CLI where #124 put it.
- It does not invent cost data, session data or a state the backend does not
  have. Every screen says which.
- It does not build the mutating screens early, dressed as if they worked.
- It does not touch `prototypes/web-ui/` until the design is approved. The
  brief says to begin only after approval, and the wireframes are the thing
  being approved.

## 11. What would make this wrong

- If #124 is reopened, Track A stops being the whole first version and the
  mutating screens move forward. The design does not change; only the order
  does.
- If the surface graduates to a real application, section 5 applies and the
  prototype's "one file, no build step" shape is replaced. The wireframes and
  the vocabulary survive that change; the code does not.
- If a person in a usability test cannot find the session list in ten
  seconds, the rail is wrong, not the copy.
