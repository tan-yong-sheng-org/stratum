# Evaluation

Brief sections 3 (the scorecard), 11 (three design directions), 12 (three
iterations), 13 (usability scenarios), 14 (open risks), and 16d.

State: the baseline scorecard, the visual directions and the iterations are
done. The usability scenarios are simulated walkthroughs, not a user test.

---

## 1. What this evaluation is, and what it is not

This is a **simulated evaluation**. One reviewer - the agent that wrote this
proposal - read the current prototype, scored it against the brief's six
criteria, drew three visual directions, and walked six usability scenarios
through the wireframes in `03-wireframes.md`.

It is **not** a usability test. No person other than the designer has used
the redesign. No completion rate, time on task, or error count in this file
was observed in front of a user. Every number is a **judgement with a
citation** against the prototype's own source, so a reader can disagree with
the judgement and still know what was judged.

Where this file says a score is "projected", it means the score is what the
design intends and what the source supports. It is not a measurement, and it
must not be reported as one.

Two scorecards are given. Section 2 scores **the prototype that was audited**,
which is the baseline. Section 3 scores **the proposed redesign**, projected
against the same six criteria. The gap between them is the argument for doing
the work; it is not proof that the work succeeded. Neither scorecard describes
the surface that ships.

---

## 2. The baseline: the prototype (not the shipped surface)

> **Superseded on 2026-12-29.** This section scores the throwaway prototype in
> `prototypes/web-ui/` (PR 158), which was closed unmerged on 2026-12-27. It
> does not score the surface that ships (PR 182, branch `feat/web-ui`). The
> same six criteria and the same weights, re-scored against the shipping code
> on 2026-12-29, give **77 / 100**, not the 50 / 100 below: 19, 15, 12, 11,
> 12 and 8. The re-score is a judgement, not a measurement, and it is recorded
> on the audit page of the design canvas, not in this folder. **Do not cite
> 50 / 100 as the current score of the Stratum web surface.**

### 2.1 The scorecard

The brief's weights, unchanged:

| Criterion | Weight | Baseline | Percent of weight |
| --- | --- | --- | --- |
| Task completion and discoverability | 25 | 11 | 44% |
| Information architecture | 20 | 9 | 45% |
| Terminology and understandability | 15 | 7 | 47% |
| Configuration simplicity | 15 | 8 | 53% |
| Error prevention and recovery | 15 | 8 | 53% |
| Visual consistency and accessibility | 10 | 7 | 70% |
| **Total** | **100** | **50** | |

Baseline: **50 / 100**. The brief's bar is 85 overall and no dimension below
70%. The prototype fails both: it is 35 points short overall, and four of six
dimensions are under half of their weight.

The findings behind the nine audit subsections in `02-product-design.md`
section 3 are the evidence for these six scores. Each score below cites the
subsection it comes from and one place in the code.

### 2.2 Task completion and discoverability - 11 / 25

The four tasks a person comes to Stratum for are: see what is wrong, add a
machine, put an app on a machine, and watch an agent work. Two of the four
are well served. Two are hard to find.

**What works.**

- Home names the next thing to do and gives a button for it
  (`prototypes/web-ui/app.js:482`, the `next` row in the report card). A
  junior lands on home and is told what to do, not just what exists.
- The home list is split into "needs attention" and "in sync"
  (`app.js:503-507`), so a healthy machine is not read twice.
- Machines has a create form that refuses to submit until a provider key is
  saved (`app.js:993`, `app.js:1102`), so the first attempt cannot fail for
  a reason the user was never told.

**What does not work.**

- The rail has four items and one of them is the session layer, labelled
  `live` (`app.js:17-23`, rendered at `app.js:1613-1623`). The word "live"
  does not say "the place where my agent is working", so the surface that
  carries the product's headline capability is the hardest to find. Audit
  finding 3.7.
- The apps catalogue can only be searched by name or by kind
  (`app.js:646`). There is no way to ask "what can I install that gives me a
  browser", which is the question a person actually has. Audit finding 3.4.
- Machine detail is a drawer that opens over the list
  (`app.js:536`, `app.js:1664`), so a machine has no address of its own. A
  person cannot bookmark one, link one, or come back to one. Audit finding
  3.2.
- Creating a machine is one form with three fields plus a key
  (`app.js:1088-1106`), and the key lives somewhere else on the same page.
  The screen does exist and works, but the first run is a form the user has
  to understand before the surface tells them anything. Audit finding 3.5.

### 2.3 Information architecture - 9 / 20

The information architecture is the flat four-item rail plus a drawer.
Structurally it is consistent; conceptually it does not group anything.

- Four destinations, one of which (`live`) holds four different kinds of
  thing - a browser, a device, a terminal and an agent
  (`prototypes/web-ui/live.js:1-30`, `prototypes/web-ui/data.js:429-657`).
  The rail does not tell a person that a cloud agent and a browser are the
  same category of thing, because they are not grouped as such anywhere.
  Audit finding 3.7.
- Detail is a drawer (`app.js:1664`), so there is one detail surface for
  four different subjects. A machine, an app, an origin and a set are all
  opened the same way and look the same way. Audit finding 3.2.
- The apps screen holds the catalogue, the catalogue editor, the advanced
  table of origins and kinds, and the sets editor, in one screen
  (`app.js:625`, `app.js:751`). The summary of that `<details>` block reads
  "origins, catalog, clients and sets" (`app.js:754`), which is a list of
  Stratum's nouns, not a list of things a person wants. Audit finding 3.1.
- There is no list of sessions, so the answer to "what is running right
  now" has to be found by entering the live screen. The mock contract
  confirms the surface has no way to ask: `stratum session list --json` is
  listed as missing (`prototypes/web-ui/data.js:674`).

### 2.4 Terminology and understandability - 7 / 15

The brief's acceptance criterion is "no unexplained internal terminology in
the normal journey". Today's normal journey fails it several times.

- Every app card carries its kind as a badge: `install`, `agent`, `sync`,
  `configure`, `package` (`app.js:672`, the list at `app.js:595`). These are
  Stratum's internal plugin taxonomy, on the front of the card, with no
  explanation anywhere. Audit finding 3.3.
- The machine detail drawer names "origin" as a field (`app.js:540`).
  "Origin" is in Stratum's config, code and docs, but a person reading a
  machine page has no reason to know what an origin is.
- The machine table's column headers are "provider", "probe state" and
  "last seen" (`app.js:1108`). "Probe state" describes Stratum's
  implementation of health checking, not the machine's condition.
- The advanced section's own heading lists four internal nouns
  (`app.js:754`), and the catalogue table has a "kind" column with a
  `<select>` of the five internal kinds (`app.js:769`, `app.js:773`).

What keeps this from being 3 or 4: the top-level words are good. "home",
"machines", "apps", "hosting provider" and "machine" are already the
approved vocabulary (`prototypes/web-ui/README.md`), and the home screen's
plain-English summary sentence (`app.js:481`) is the single best piece of
copy in the surface. Audit finding 3.6.

### 2.5 Configuration simplicity - 8 / 15

- Creating a machine needs a name, a provider and a runtime
  (`app.js:1089-1101`), and a provider key saved somewhere above the form.
  A junior has to understand a credential before the form will let them
  type a name. Audit finding 3.5.
- Adding an app to a machine goes through a per-machine "add" flow whose
  target list puts machines and sets in one list (`app.js:729-742`), and
  the places an app already lives are one strip of mixed kinds
  (`app.js:709-718`).
- The catalogue's own advanced editor exposes the kind `<select>` for every
  component (`app.js:773`), so a person can change a component's kind from
  the UI. That is a configuration control with no stated purpose and no
  stated consequence.
- The sets editor (`app.js:875`, `app.js:1429-1466`) edits membership across
  machines with re-homing rules (`app.js:1366`, `app.js:1414`). This is the
  most complicated interaction in the surface and it sits one click under
  "apps".

What is right: the surface never edits a file behind your back, and it says
so (`app.js:630`: "Edits on this screen change the local mock state only").
The provenance of an edit is clear. Audit finding 3.4.

### 2.6 Error prevention and recovery - 8 / 15

The prototype is careful about some failures and blind to others.

**Careful.**

- A machine that a provider reports but Stratum does not own is shown in a
  separate "not in your list" block with a note that Stratum will not touch
  it (`app.js:512-518`). That is a destructive-action guard, done well.
- Delete is not a single click: `deleteCtl` (`app.js:977`) sets a pending
  state and `S.pendingDelete` (`app.js:25`) holds it until confirmed.
- The home screen separates checks from issues: `homeIssues`
  (`app.js:378`) lists what needs a decision, `homeChecks` (`app.js:465`)
  lists what is being verified.

**Blind.**

- There is no state for "the provider did not answer". The mock contract
  says so in as many words (`data.js:670`): `status.State` has no such
  value, so a machine on an unreachable origin renders as missing. The
  worst failure in the product - silent absence - is currently
  indistinguishable from "you do not have this machine".
- Two of the five sessions in the mock are marked flaky
  (`data.js:434`, `data.js:591`), and the live layer's treatment of a flaky
  session is a presentation question, not a recovery question. There is no
  "retry" anywhere in the surface.
- The create form disables the submit button when no provider is ready
  (`app.js:1102`) and explains why in a note. Good. But the same pattern
  is not applied to the other three form-like surfaces on the screen.

### 2.7 Visual consistency and accessibility - 7 / 10

The prototype is the most finished part of the audit.

- One shell, one rail, one icon set (`app.js:70`, the sprite in
  `prototypes/web-ui/index.html`), one set of status chips with a word
  beside every dot (`app.js:41`). The vocabulary of state is consistent
  everywhere it appears.
- The active rail item is marked by `aria-current` and by weight
  (`app.js:1616`), not by colour alone, which survives a monochrome
  screenshot and a colourblind reader.
- Every control has an `aria-label` (`app.js:1090`, `app.js:1099`,
  `app.js:774`), and the search field is a real `<input>` with a real
  placeholder (`app.js:633`).
- The search box keeps the caret. The input handler repaints the grid and
  the count and nothing else (`app.js:1956-1966`), and the render loop says
  the same thing in its own comment (`app.js:1646-1649`).
- Secrets are never shown. The drawer says "Secret names only. The surface
  never shows a secret value." (`app.js:550`), and lists names in a
  `secret_env` array. The API key field is written so that no secret scanner
  flags the word it uses (`app.js:994-996`).

**What costs it the other three points.**

- The rail is the one control group with no designed focus ring. Every other
  group has one - `.mname` (`ui.css:402`), `.pbtn` (`ui.css:422`), `.sel`
  (`ui.css:659`), `.appq` (`ui.css:724`), `.tbtn` (`ui.css:816`), `.adv >
  summary` (`ui.css:845`) - but `.screens button` (`ui.css:77-88`) has none,
  so keyboard focus on the primary navigation falls back to the browser
  default.
- The plain-English explanations are the least legible text in the product.
  `.note` (`ui.css:199`) is 12px in `--faint` (`#a1a1aa`, `ui.css:16`) on a
  white panel - a contrast ratio of about 2.5 to 1, where WCAG AA asks 4.5 to
  1 of body text. The surface uses `.note` for every explanation it offers
  (`app.js:550`, `app.js:768`, `app.js:802`).
- The apps grid is a grid of cards with no sort, no category and no count
  by kind (`app.js:657`), so the catalogue is a wall of equally weighted
  names.
- Density is high and there is no secondary level of emphasis: the home
  screen's summary sentence, the next-step row and the issue list all
  compete at the same weight (`app.js:481-493`).

### 2.8 What the baseline says

The prototype is not a bad surface. It is a faithful, careful rendering of
Stratum's internals, and its visual craft is already ahead of its
information architecture. The score of 50 is not a verdict on the work; it
is the measure of the gap between "faithful to the model" and "comprehensible
to a person".

Two findings carry most of the 35-point gap, and both are structural rather
than cosmetic:

1. The nouns on screen are the implementation (audit's third problem,
   `02-product-design.md` section 3.9).
2. The session layer - the part of the product a coding agent developer
   came for - is the hardest thing to find and has no list.

---

## 3. The proposed redesign, projected

Same criteria, same weights, same reviewer.

| Criterion | Weight | Projected | Percent of weight |
| --- | --- | --- | --- |
| Task completion and discoverability | 25 | 22 | 88% |
| Information architecture | 20 | 18 | 90% |
| Terminology and understandability | 15 | 14 | 93% |
| Configuration simplicity | 15 | 13 | 87% |
| Error prevention and recovery | 15 | 13 | 87% |
| Visual consistency and accessibility | 10 | 8 | 80% |
| **Total** | **100** | **88** | |

Projected: **88 / 100**, 3 points over the brief's bar, and no dimension
below 80% of its weight, against a floor of 70%.

### 3.1 Why each score moves

| Criterion | From | To | The change that earns it |
| --- | --- | --- | --- |
| Task completion and discoverability | 11 | 22 | Sessions become a named rail item rather than "live" (`03-wireframes.md` section 0.1), the catalogue gains a way to be browsed by what an app does (section 6), and every list has an empty state that names the action that fills it (section 0.2). |
| Information architecture | 9 | 18 | Five rail items, one noun each (`03-wireframes.md` section 0.1). Machine detail becomes a page with five tabs (screen 5) instead of a drawer. Ephemeral sandboxes become a filter on the sessions list (screen 14) instead of a fourth section. Sets move under apps (screen 15). |
| Terminology and understandability | 7 | 14 | The five internal kinds are off every card, list and button in the normal journey (`03-wireframes.md` section 0.2) and live in one advanced table on the settings screen. The mapping from the brief's words to Stratum's words is written down once (section 18). |
| Configuration simplicity | 8 | 13 | The create flow asks for a provider key before the form, not after (screen 3). App kinds are a single `<select>` in one advanced table (screen 17), not one per card. The set editor is behind an explicit "advanced" action (screen 15). |
| Error prevention and recovery | 8 | 13 | Every screen names its failure states (the twelve fields per screen). A provider that did not answer gets its own state rather than rendering as absent. A flaky session is a state with a next step, not a decoration. |
| Visual consistency and accessibility | 7 | 8 | The visual consistency of the prototype is kept deliberately (audit finding 3.8). The point is for the two things the audit found missing: a designed focus ring on the rail buttons, and legible contrast on the plain-English explanations. The search box is already a strength and is left alone. |

### 3.2 The acceptance criteria, checked

The brief sets five. Here is what the design can and cannot show.

| Criterion | Target | Status |
| --- | --- | --- |
| Overall UX score | >= 85 / 100 | **Projected 88.** Not measured. |
| No dimension below 70% of its weight | 70% | **Projected, lowest is 80%.** Not measured. |
| >= 90% unassisted completion of core onboarding tasks | 90% | **Cannot be claimed.** No user has been through it. Section 6 is six simulated walkthroughs, and six walkthroughs by the designer is not a completion rate. |
| No critical usability failures | 0 | **Not demonstrated.** Section 7 lists the failures still believed possible. |
| No unexplained internal terminology in the normal journey | 0 terms | **Met by the drawings,** and checkable line by line in `03-wireframes.md` section 0.2. This is the one criterion that is a property of the artifact rather than of its use, so it can be stated. |

The honest summary: two of the five are properties of the design and can be
checked now. Three are properties of people's behaviour and cannot be
claimed until someone else uses it.

---

## 4. The three navigation architectures, compared

These are the three **information architecture** options from
`02-product-design.md` section 4. They are not the same thing as the three
visual directions in section 5 below, and they are not mixed anywhere in
this folder.

| | A: machine-first | B: workflow-first | C: environment-first |
| --- | --- | --- | --- |
| Top level | Machines, Apps, Sessions, Settings | Set up, Deploy, Monitor, Settings | Machines, Environments, Sessions, Settings |
| Groups by | the thing you manage | the task you are doing | the scope you are in |
| Where a browser session lives | Sessions | Monitor | Sessions |
| Where an ephemeral sandbox lives | Sessions, filtered | Deploy, as a one-off | Environments |
| Cost of adding a new kind of thing | A new rail item | A new stage of a workflow | A new scope, and a context switch |
| Weakest point | a person with no machines has nothing to click | "Deploy" is a word with two meanings and the surface would need to disambiguate it forever | two levels of place for one machine, and a person can lose track of which they are in |
| Fits Stratum's model? | Yes. Machines, apps and sets are real nouns in the model | Partly. Stratum has verbs, but the human surface is read-only in v1 (issue #124), so a workflow-first nav would offer stages with nothing to do | No. Stratum has one scope, the fleet, and a "project" that is not the same as a set |

**Chosen: Option A, machine-first**, with three changes recorded in
`02-product-design.md` section 5:

1. Sessions is a rail item, because the session layer is the product's
   headline capability and `live` does not name it.
2. Activity is a tab on the machine, not a rail item. Activity that is
   always about one machine belongs on the machine.
3. Ephemeral sandboxes are a filter on Sessions, not a section. A
   throwaway machine is a session with a lifetime, and a second section
   for a subset of a list is a section a person has to learn.

The brief's proposed nav (Overview / Machines / Apps / Templates /
Executions / Settings) is six items, which is one more than the five above,
and it separates Templates from Apps and Executions from Sessions. Both
separations are already carried by the model: a set is a named group of apps
(`03-wireframes.md` screen 15), and an execution is a session
(`03-wireframes.md` screen 10). The brief's words and Stratum's words are
mapped once, in `03-wireframes.md` section 18.

---

## 5. The three visual directions

These are three **visual** directions: how the same screen looks. The
information architecture is fixed at Option A for all three, so that the
comparison is about the surface and not about the structure.

All three are drawn on the same screen, the **home** screen, because home
carries the most state of any screen in the set: a summary, a next action,
an issue list, a grouped list of machines and a table of machines Stratum
does not own. The drawings use the same ASCII format as
`03-wireframes.md`, and the same content, so the only variable is the
treatment.

### 5.1 Direction 1: developer tool

Monospace-forward, dense, hairline rules, one accent colour, status carried
by a word rather than a colour wash. The surface looks like something
between `lazygit` and `gh`. It trusts the reader to want the raw values.

```
+--------------------------------------------------------------------------+
| home                    3 need attention            live probes  [token]  |
+--------------------------------------------------------------------------+
| 4 machines, 2 need you. dev-box is failing its browser check.            |
|                                                                          |
| next  fix dev-box .......................................... [ open ]    |
+--------------------------------------------------------------------------+
| WHAT TO LOOK AT                                                           |
|                                                                           |
|  ! dev-box     browser check failed, last try 09:41          [ open ]   |
|  ! build-runner agent session ended with an error             [ open ]   |
|                                                                           |
| NEEDS ATTENTION (2)                                            IN SYNC  |
|                                                                           |
|  dev-box       ssh pi@dev-box.internal                  on  ! failed    |
|  build-runner  ssh pi@build-runner.internal              on  ! error     |
|  laptop        ssh pi@laptop.internal                    on  ok         |
|  work1         ssh pi@work1.internal                     on  ok         |
|                                                                           |
| NOT IN YOUR LIST                                                          |
|  scratch-01     instabox   on   Stratum will not touch this one.         |
+--------------------------------------------------------------------------+
```

**What it buys.** The most information per screen of the three. The raw
names are legible, the difference between "on and failing" and "off and in
sync" is a column, not a sentence. For an operator who already knows what a
machine is, nothing is hidden.

**What it costs.** A first-time reader has no idea what "probe state" or
"last seen" means, because the density assumes a reader who already does.
It is the direction most likely to fail the brief's "no unexplained
internal terminology in the normal journey" criterion, because it rewards
the raw value over the plain sentence.

### 5.2 Direction 2: infrastructure platform

The cloud-console pattern: a row of status tiles across the top, then
carded content, generous whitespace, colour-coded pills. It reads as
professional and calm, and it looks like Vercel, Supabase or Netlify.

```
+--------------------------------------------------------------------------+
| home                                                                   |
+--------------------------------------------------------------------------+
| +------------+ +------------+ +------------+ +------------+             |
| |  4         | |  2         | |  3         | |  1         |             |
| |  machines  | |  need you  | |  running   | |  not ours  |             |
| +------------+ +------------+ +------------+ +------------+             |
|                                                                          |
| +----------------------------------------------------------------------+ |
| | Next step                                                           | |
| |                                                                      | |
| |  dev-box is failing its browser check.              [ Open dev-box ]| |
| +----------------------------------------------------------------------+ |
|                                                                          |
| +----------------------------------------------------------------------+ |
| | What to look at                                                     | |
| |                                                                      | |
| |  (!) dev-box        browser check failed              [ Open ]      | |
| |  (!) build-runner   agent session ended with an error [ Open ]      | |
| +----------------------------------------------------------------------+ |
|                                                                          |
| +----------------------------------------------------------------------+ |
| | Machines                              2 need attention                | |
| |                                                                      | |
| |  dev-box        on     failed                          [ Open ]      | |
| |  build-runner   on     error                           [ Open ]      | |
| |  laptop         on     ok                             [ Open ]      | |
| |  work1          on     ok                             [ Open ]      | |
| +----------------------------------------------------------------------+ |
+--------------------------------------------------------------------------+
```

**What it buys.** The clearest possible answer to "is anything wrong?".
The tiles are glanceable, and the four tiles are exactly the four questions
the home screen should answer. Nothing is a table, so nothing needs a
legend.

**What it costs.** It hides the machine. To find out the address of a
machine, or its runtime, or which provider it is on, a person has to open
it, and opening it replaces the screen. It also spends a lot of vertical
space to say very little: the tiles repeat what the list below says. And
it is the direction most likely to be mistaken for a product Stratum is
not: a person who has used Vercel will assume the tiles are billing.

### 5.3 Direction 3: agent workspace

Activity-first. The screen is a live feed of what the agent is doing, with
fleet state demoted to a strip. This is the direction the product's story
points at - a coding agent working on your machines - and the direction the
brief's "Executions" nav item implies.

```
+--------------------------------------------------------------------------+
| home                    3 need attention            live probes  [token]  |
+--------------------------------------------------------------------------+
| ACTIVITY NOW                                                             |
|                                                                          |
|  pi        build-runner   working on the status envelope      09:41    |
|  browser   dev-box        on the checkout flow               09:38    |
|  device    laptop         on the android app                 09:22    |
|  shell     scratch-01     ephemeral, ends in 3 min           09:20    |
|                                                                          |
| +----------------+ +----------------+ +----------------+                |
| |  4 machines    | |  2 need you    | |  1 flaky       |                |
| +----------------+ +----------------+ +----------------+                |
|                                                                          |
| NEEDS ATTENTION                                                          |
|  dev-box       browser check failed, last try 09:41          [ open ]   |
|  build-runner  agent session ended with an error             [ open ]   |
+--------------------------------------------------------------------------+
```

**What it buys.** It puts the thing the product is for at the top. It also
gives the sessions a home that does not require a separate screen, which
would have simplified the navigation further than five items.

**What it costs, and it is a heavy cost.** The session layer has no
backend. `stratum session list --json` is listed as missing
(`prototypes/web-ui/data.js:674`); so is the live event channel
(`data.js:675`), the typed event envelope (`data.js:676`) and the screen
text of a stream (`data.js:677`). A design whose centre of gravity is a
feed that cannot be fetched is a design for a product that does not exist
yet. It also demotes exactly the state the home screen was already good at
(`02-product-design.md` audit finding 3.6), and the four session kinds in
one undifferentiated list reintroduce the problem section 5 was meant to
solve.

### 5.4 Comparison and choice

| | Developer tool | Infrastructure platform | Agent workspace |
| --- | --- | --- | --- |
| Information density | Highest | Lowest | Medium |
| Time to "is anything wrong?" | Fast, if you know the terms | Fastest | Fast |
| Time to "what is this machine's address?" | Fastest | Slowest | Slow |
| Works for a first-time reader | Weakest | Strongest | Mixed |
| Can be built from data that exists | Yes | Yes | **No** |
| Matches the prototype's existing craft | Closest | Furthest | Farthest |
| Risk | Rewards raw values, so internal words leak | Reads as a billing product | Centred on a missing backend |

**Chosen: Direction 1, developer tool, with one element lifted from
Direction 3.**

The reason is the brief's own priority: "prioritise usability, discoverability,
simplicity, consistency, operational clarity over visual novelty". Direction
2 is the most novel and the least clear. Direction 3 is the most product-
aligned and the least buildable. Direction 1 is the closest to what the
prototype already does well - its chips, its rail, its monospace names and
its "always a word beside the dot" rule are all Direction 1 - and the
prototype's visual craft is the one part of the audit that scored well
(section 2.7 above).

Direction 1 alone fails the first-time reader, though, and that is the
person the brief names first. So one element is lifted from Direction 3: a
compact **activity strip** on home, one line per running session, sitting
below the summary and above the machine list. It is a strip, not the page.
It gives the session layer a place on the home screen without making a
screen that cannot be built the centre of the product.

The plain-English discipline of Direction 2 is kept too, but as text, not
as tiles: the summary sentence stays above everything, and the tile row is
not adopted because it repeats the list beneath it.

So: Direction 1 as the base, Direction 2's sentences, Direction 3's strip.

---

## 6. The three design iterations

Each iteration records what was wrong, why it was wrong, what changed, why
the change is better, and what is still open. These are real changes made
during this work, not invented ones.

### 6.1 Iteration 1: the rail, from four items to five

**What was wrong.** The rail had four items and the fourth was `live`
(`prototypes/web-ui/app.js:17-23`). The session layer - a browser, a device,
a terminal and an agent - was the product's headline capability and sat
behind a word that does not name it.

**Why.** "Live" describes a property of the data (fresh, not cached) and
not the subject. A person looking for the place where their agent is
working sees "live" and cannot tell whether it is a toggle, a status, or a
destination. Meanwhile the rail's own footer has a separate toggle for
exactly that meaning, "live probes" against "cached snapshot"
(`app.js:1629-1636`), so the word is used twice on one screen for two
different things.

**What changed.** The rail became five items: home, machines, apps,
sessions, settings (`03-wireframes.md` section 0.1). "Live" became
"sessions", which is Stratum's own word for the thing, and the probe
toggle kept "live probes" for itself. The brief's word for this,
"Executions", was mapped to "session" once, in `03-wireframes.md`
section 18.

**Why better.** The word on the rail now names the thing the rail item
holds. A person who has been told "the agent works in a session" can find
the session list without being told where it is.

**Still open.** The rail is five items and the brief's own suggestion was
six. If a set ever needs to be a top-level destination rather than a
filter under apps, the rail grows. Decision deferred to
`05-implementation.md`.

### 6.2 Iteration 2: the kind badge, from every card to one table

**What was wrong.** Every app card showed its kind as a badge: `install`,
`agent`, `sync`, `configure`, `package` (`app.js:672`, list at
`app.js:595`). On the machine detail drawer, "origin" was a field
(`app.js:540`). The catalogue's advanced table had a kind `<select>` for
every component (`app.js:773`).

**Why.** These are Stratum's internal plugin taxonomy. A person reading
`kind: configure` learns nothing and cannot act on it: there is no
explanation of what a `configure` component does to the machine, and no
decision a person could make differently depending on whether it is
`configure` or `package`. The brief is explicit: hide implementation
complexity, not necessary user controls.

**What changed.** The kind badge is off the card. App cards show what the
app does, where it runs, and where it comes from. The kinds move to a
single advanced table in settings, where they are explained once and
editable in one place.

**Why better, and the challenge to it.** The challenge is real and comes
from the research, not from taste. The comparable-products study found that
the install-versus-configure split survives in fourteen of the fifteen
products it looked at - `.gitpod.yml` features against customizations,
`devcontainer.json` features against customizations, CapRover's one-click app
against App Configs (`research/comparable-platforms.md:1437-1466`). The one
exception is Supabase, where a search for a literal "Add features" label in
both the docs and the `supabase/supabase` repository finds nothing
(`research/comparable-platforms.md:1348-1352`) - and Supabase is also the
weakest-evidenced product in the study, so the exception proves less than
the pattern. If the split is near-universal, is hiding it losing a control
people need?

The answer this proposal gives is no, and it is worth being precise about
why. The split survives in those products because each one shows it in the
place where the person makes the decision: the file you edit, the dialog
you fill in. Stratum's problem is not that the split exists but that the
surface shows the **label** without the **decision it belongs to**. So the
split is kept, in the model and in the advanced table, and it is removed
from the place where it cannot be acted on.

**The cost of this answer, stated.** Because the two states are merged on
the ordinary surface, a user cannot tell "not installed" from "installed,
not configured" without opening the advanced view. The mitigation is that
the merged list carries the distinction in its own copy, as a sentence per
app rather than a badge. That mitigation is partial, and if usability testing
shows users guessing wrong at the list, the fix is to bring the split up,
not to remove the advanced table. The full argument is in
`01-research.md` section 7.3.

**Still open.** The advanced table is a proposal. If the kinds are never
explained in words a person can act on, the table should be removed rather
than kept for its own sake.

### 6.3 Iteration 3: the session list, from a screen to a filter

**What was wrong.** The brief proposed a separate Executions section, and
the session layer's own vocabulary invited four separate places: cloud
agents, remote devices, remote browsers, ephemeral sandboxes. Left alone,
that is four screens, or one screen with four unrelated filter sets.

**Why.** They are four values of one thing. A session is a thing running
now, on a machine, with a kind and a lifetime (`prototypes/web-ui/live.js:1-30`).
The mock already models them as one list of five
(`prototypes/web-ui/data.js:429-657`), two of them flaky (`data.js:434`,
`data.js:591`), one of them ephemeral with a 180-second lifetime
(`data.js:552`, `data.js:560`).

**What changed.** One Sessions list, one detail page per session, and
filters for kind. An ephemeral session is a session with a lifetime, so
"throwaway machines" is a filter on the list (screen 14), not a section.

**Why better.** One place to look for anything that is running. A person
who does not know whether what they want is an agent or a browser sees both
in the same list and can tell them apart by what the list says about each.

**Still open.** The list cannot be built. `stratum session list --json` is
missing (`data.js:674`). The screens are drawn as planned work, and the
honest answer to "can a session list be listable at all" is not known until
that verb exists. This is recorded as an open question in
`03-wireframes.md` section 21.

### 6.4 Iteration 4: the evidence discipline, caught twice

**What was wrong.** Two defects in this proposal were caught in review and
fixed, and both were the same mistake: a plausible detail that was not
checked against the artifact.

1. The first draft of the sessions wireframe listed machines named `web-1`
   and `build-1`. No such machines exist. The mock's machines are dev-box,
   build-runner, laptop, work1, work2, work3, playground and work4
   (`prototypes/web-ui/data.js:68` onward). The table was rewritten to the
   five sessions the mock actually contains.
2. The screen 11 and 12 status labels read "shipped as a prototype", a
   fourth label that the file's own header did not define, on screens whose
   backend does not exist. Both are now **planned**, which is what the
   header defines.

**Why.** Both errors had the same failure mode: a detail that reads well
and is not true. The first is a fabricated machine; the second is a status
claim the design does not support. A proposal is judged on whether its
claims can be checked, and both broke that.

**What changed.** Every screen now carries exactly one of the three
defined labels, and every screen's citation points at a line that exists.
The four status labels the header defines are three, and the check is
mechanical: seventeen screens, seventeen labels, no fourth variant.

**Why better.** It is the difference between a proposal and a fiction. A
reader can now take any claim in this folder and go look at the line.

**Still open.** The same risk applies to the scorecards in sections 2 and 3.
They are judgements with citations, not measurements, and the citations
prove what was read, not that the judgement was right.

---

## 7. Usability scenarios A to F

**These are simulated.** Each scenario was walked through the wireframes in
`03-wireframes.md` by the designer, reading them as if they were the
product, and noting where the walkthrough broke. No user was observed. No
completion rate, time on task, or error count below is observed data; each
is the designer's expectation, written down before the walkthrough so that
a failure is visible as a failure rather than rationalised.

Each scenario names the failure it is designed to catch.

### Scenario A: Persona A, first run

**Setup.** A junior developer with a hosting provider account and no
machines.

**Goal.** Get a coding agent running on a machine they made, without
reading Stratum's docs.

**Steps.** Open the surface -> home -> see "you have no machines" and a
button -> create a machine -> pick a hosting provider -> the provider
needs a key -> save the key -> create -> go to apps -> find a coding agent
-> install it on the machine -> open the session.

**Expected result.** The person never reads a word they do not need. The
key is requested before the form, not after it fails. The app catalogue
shows what the app does, not its kind.

**Failure it catches.** Asking for a credential after the action that
needs it. The research found this is the recurring complaint across every
cloud-agent product studied: credentials asked for after the click instead
of before (`research/onboarding-and-access.md:366`).

**Simulated result.** The path holds, with one break. The walkthrough went
home -> create -> key -> machine -> apps -> install -> session without a
detour, but the transition from "app installed" to "session running" is a
separate screen (`03-wireframes.md` screen 13) with no default: the person
has to choose where the session starts. The simulated expectation was one
click. **Fail on the last step.**

**Fix.** The install screen's success state names the next action
explicitly, and "start a session" is offered with a default target, because
the research found every surviving product ships a zero-config default so
the first run never asks which machine.

### Scenario B: Persona B, something is broken

**Setup.** An independent developer with five machines, one of which stopped
answering overnight.

**Goal.** Find out which machine is wrong and why, without reading logs.

**Steps.** Open the surface -> home -> "needs attention" -> the failing
machine -> what is wrong -> fix it -> confirm it is fixed.

**Expected result.** The home screen names the machine and the reason in
one line. The machine page shows the failure state, not the absence of a
row. There is a next action for each failure.

**Failure it catches.** A provider that did not answer rendering as
"missing". The mock contract says plainly that `status.State` has no value
for it (`prototypes/web-ui/data.js:670`), so this is a known, current gap,
not a hypothetical.

**Simulated result.** The home screen does name the machine and the reason.
The machine page does not exist yet - today it is a drawer
(`app.js:536`) that shows a `last seen` field (`app.js:546`) but has no
state for "did not answer". **Fail on the second step.**

**Fix.** This is why screen 5 has a distinct "unreachable" state rather
than an empty field, and why `05-implementation.md` names the state as a
backend dependency rather than a frontend nicety.

### Scenario C: Persona C, watch an agent work

**Setup.** An advanced developer running an agent on a remote machine.

**Goal.** Watch what the agent is doing, and take over if it goes wrong.

**Steps.** Open the surface -> sessions -> the running session -> read the
output -> take the terminal -> type a command -> watch the agent resume.

**Expected result.** The session list is the first thing the rail reaches.
The session detail is the session's own surface, not a generic detail
drawer. Taking over is available when the session allows it, and says so
when it does not.

**Failure it catches.** A capability that exists but cannot be found. This
is the current `live` rail item's exact failure (`app.js:17-23`), and it is
the one the brief calls the product's headline.

**Simulated result.** The walkthrough holds. Sessions is a rail item, the
list carries kind, machine and state, and the detail screen leads with the
session's own surface. The one weak point is that the terminal and the
browser are different screens (11 and 12), and a person running an agent
in a browser and then checking its shell has to leave and come back.
**Pass, with a reservation.**

**Fix.** Recorded, not designed away. The session detail page in
`03-wireframes.md` screen 10 links both; whether one session can carry two
surfaces is a backend question, because the mock's `kind` is a single value
(`data.js:429-657`).

### Scenario D: Persona A, connect a computer I already have

**Setup.** A junior with a laptop and a home server, no cloud provider.

**Goal.** Manage apps on the laptop without creating a machine anywhere.

**Steps.** Open the surface -> machines -> connect a machine -> give
Stratum the address -> confirm -> the machine appears.

**Expected result.** The form asks for the minimum needed to reach a
computer. Nothing about the provider model leaks into it.

**Failure it catches.** A person being made to learn the origin model in
order to use SSH. "Origin" appears as a field in today's drawer
(`app.js:540`).

**Simulated result.** The screen is drawn (screen 4) with the minimum
fields, and the simulation holds. But the walkthrough ends at a form,
because there is no backend for adopting a machine - no issue in the
tracker covers it. **Pass on the design, fail on the build.**

**Fix.** Recorded in `05-implementation.md` as a new issue to open. The
wireframe is drawn so the issue is not blocked on the design.

### Scenario E: Persona B, something throwaway

**Setup.** An independent developer testing an idea before committing to a
hosting provider.

**Goal.** Run something in a place that will be destroyed afterwards.

**Steps.** Open the surface -> sessions -> start an ephemeral session ->
see the lifetime -> use it -> watch it end.

**Expected result.** The lifetime is visible before the session starts, and
the user knows what is destroyed with it.

**Failure it catches.** Unstated idle death, and the data-loss warning
being absent. The brief names this one directly: "visible before creation".

**Simulated result.** The session list is reachable from the rail and the
ephemeral case is a filter on it (screen 14), so the walkthrough does not
involve finding a separate section. The lifetime is shown
(`data.js:560` gives the mock a 180-second TTL). What is not shown is
what happens to work done in the session when it ends, and the mock's own
note says the machine "exists while the session does, and it is destroyed
with it" (`data.js:556`) without saying what that means for anything the
agent wrote. **Partial fail.**

**Fix.** Open question 6 in `03-wireframes.md` section 21: whether an
ephemeral session needs its own warning, and what the warning says.

### Scenario F: Persona C, what changed here

**Setup.** An advanced developer who has been working on one machine for a
week.

**Goal.** See what has happened on one machine, and when.

**Steps.** Open the surface -> machines -> the machine -> activity -> read
the history.

**Expected result.** Activity is on the machine, not in a separate section,
because activity on one machine is a question about that machine. The
history is legible and ordered.

**Failure it catches.** Activity that cannot be scoped to a machine, which
would force a separate section and a cross-screen filter.

**Simulated result.** The walkthrough holds on structure: the machine page
has an activity tab (screen 5), and the same tab exists on the screen 16
activity view for the cross-machine case. The content does not exist: run
history is listed as later in the mock contract (`data.js:683`), and the
rollback registry with it (issue #129). **Pass on the design, fail on the
build.**

**Fix.** Recorded as a backend dependency in `03-wireframes.md` section 19,
and sequenced after the session list in `05-implementation.md`, because
activity is easier to make useful once there is something to record.

### 7.1 What the six scenarios say

| Scenario | Design | Build |
| --- | --- | --- |
| A. First run | Fail on the last step (session start has no default) | Not built |
| B. Something is broken | Fail (no "did not answer" state) | Not built |
| C. Watch an agent work | Pass, with a reservation | Not built |
| D. Connect an existing machine | Pass | Not built |
| E. Something throwaway | Partial fail (no data-loss warning) | Not built |
| F. What changed here | Pass | Not built |

Two of the six fail on the design and one partially fails. Those three are
real findings against the wireframes, not against the implementation, and
they are the ones to fix before the drawings are approved.

The pattern in all three is the same: the design is good at showing state
and weak at **transitions**. A person is told what a machine is, and told
what a session is, and told when a session ends, but is not reliably told
what to do next. That is consistent with the research: the most common
complaint across every comparable product is not a missing feature, it is
that the user cannot tell what is happening or what to do next
(`research/comparable-platforms.md`).

---

## 8. Open risks

1. **The session layer has no backend.** Five of the seventeen screens
   depend on verbs that do not exist (`prototypes/web-ui/data.js:674-678`).
   The sessions list, the session detail, the terminal, the browser and the
   ephemeral case are all planned work. If the session list never becomes
   listable, five screens have no reason to exist.
2. **The v1 surface is read-only.** Issue #124 resolved that the first
   version of the human surface exposes `inventory`, `status` and `doctor`
   only. Eight of the seventeen screens are mutating flows. This proposal
   draws them anyway, because the brief asks for them, and labels them
   planned. The risk is that a reader treats the drawings as a roadmap
   rather than as a proposal.
3. **No cost model anywhere.** The comparable-products study found that
   every platform that prices compute prices it at the point of choice,
   with the size, the memory and the price side by side
   (`research/comparable-platforms.md`, Supabase section). Stratum has
   nothing. A person choosing a machine size is choosing blind. This is
   the largest backend gap the study found and it is not addressed by any
   screen in this set.
4. **The evaluation is simulated.** Sections 2, 3 and 7 are one reviewer's
   judgement. The scores can be wrong. Only the citations make them
   checkable, and a citation proves what was read, not that the judgement
   was right.
5. **The advanced table may become a second surface.** Moving the kinds
   into one settings table (iteration 6.2) risks creating a place where
   internal vocabulary leaks back into the normal journey. The rule has to
   be enforced, not just intended.
6. **The rail may need to grow.** Five items now. A set as a top-level
   destination, or a second kind of credential, would make six. Six is
   still defensible; eight would not.
7. **Two screens, one session.** A browser session and a terminal session
   are separate screens (11 and 12), and the mock models a session's kind
   as one value (`data.js:429-657`). A person who wants to watch an agent
   and then take its shell has two screens to move between.

---

## 9. What would change this evaluation

- A person running the six scenarios in section 7, unassisted, with the
  scoring replaced by observation. That would move section 3's projections
  into measurement, or refute them.
- A working `stratum session list --json`. It would either make five
  screens real or show that a session list cannot be listable.
- A decision on the state of a machine whose provider did not answer
  (`data.js:670`). It is the difference between "missing" and "unreachable",
  which is the difference between a person trusting the surface and not.
- A cost model, without which the machine creation screen cannot tell a
  person what the machine will cost.
