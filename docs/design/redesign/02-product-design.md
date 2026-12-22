# Product design

Brief section 3 (personas and goals), section 4 (information architecture) and
section 16b (personas, JTBD, current UI/UX audit, three alternative IAs,
recommended navigation, journey maps).

State: the audit is done. The personas are done. The three navigation options
and the recommendation are done, and they are written down here. The
wireframes that follow from them are in `03-wireframes.md`, the evaluation
in `04-evaluation.md`, and the build plan in `05-implementation.md`.

---

## 1. Who the users are

The personas are drawn from what the repo actually contains, not from a
template. Stratum's own README and design docs describe an operator who
declares machines and apps in config files and lets a tool apply them. The
users below are the same operator at three levels of comfort with that model.

### Persona A: Junior developer

- Has used GitHub Codespaces or a dev container once or twice. Has not written
  a Dockerfile, has never read a lockfile, does not know what an "origin" is.
- Goal: get a working environment with their editor, a terminal and a coding
  agent on it, today, without reading docs.
- Fails when: the UI asks a question whose answer is in Stratum's internals
  ("which origin should own this?", "which runtime?", "what kind is this
  component?").
- Success looks like: created a machine, installed two apps, opened a
  terminal, and can say what is running and where.

### Persona B: Independent developer

- Ships one product, pays for one hosting provider, works across a laptop and
  two remote machines. Wants the browser and the CLI to agree.
- Goal: add an app to one machine without touching the others; see what
  changed; recover from a failed install.
- Fails when: an action applies to every machine by default, or when a failure
  says "probe failed" without saying which check failed or what to do.
- Success looks like: an app is installed on exactly one machine, the change
  is visible, and a failure names the machine and the step.

### Persona C: Advanced developer

- Uses Stratum as a fleet control plane. Reads the config files directly.
  Cares about drift, probes, the lockfile and the difference between an
  adopted and an owned origin.
- Goal: see the whole estate at a glance, catch drift, and keep the config
  files the source of truth.
- Fails when: the UI hides state they need to reason about, or when the UI
  invents a model that does not match the config files.
- Success looks like: the UI shows the same nouns as the config files, and
  anything the UI cannot show is one click from an advanced panel.

### What all three share

Nobody wants to think about the three plugin axes. A machine is a computer you
can reach. An app is something that runs on it. A hosting provider is the
company that runs it. The rest is detail that should be one click away, not
in the way.

---

## 2. Jobs to be done

| Job | Statement | Surface that should own it |
| --- | --- | --- |
| Prepare a machine | When I need somewhere to work, give me a machine I can reach, without knowing how it is provisioned. | Machines, create and connect |
| Equip it | When I need a tool on that machine, install it and tell me if it worked. | Apps, install flow |
| Use it | When I want to work, open a terminal or a browser on the right machine and see that the connection is live. | Machine, Access tab |
| Manage its life | When I am done, stop it, delete it, or let it expire, and see what I will lose. | Machine, Settings tab |
| Know what is happening | When something is wrong, tell me what is wrong, on which machine, and what to do next. | Home, "what needs attention" |
| Know what I have | When I look at the surface, tell me what exists, what is on, and what is out of date. | Home, machine list |

---

## 3. Audit of the current surface

Every finding cites the file and the line in `prototypes/web-ui/` on branch
`prototype/web-ui`.

### 3.1 Navigation

The surface has four destinations and they are named by noun, except the last
one which is named by mechanism (`app.js:17-23`):

```
{ id: "home",    label: "home",    icon: "home",    verb: "status" }
{ id: "machines", label: "machines", icon: "machines", verb: "machines" }
{ id: "apps",    label: "apps",    icon: "apps",    verb: "config show" }
{ id: "live",    label: "live",    icon: "live",    verb: "sessions", group: "streams" }
```

Problems:

- **"live" is a mechanism, not a job.** It exists because the MCP server
  streams sessions. A user does not have a job called "live". The three
  surfaces it contains (terminal, browser, device) are three different
  access methods for one job: reach the machine.
- **The three jobs in the table above map onto the four entries badly.**
  "Prepare a machine" and "Manage its life" both live in `machines`, split
  across a provider key panel, a create form and a table.
- **There is no first-run destination.** Nothing in the nav is "get started".
- **A machine has no page.** The nav has no per-entity route. The closest is
  `?screen=home` plus a highlighted row.

### 3.2 Detail is a drawer, not a place

`renderDrawer` (`app.js:1664`) puts machine detail in a right-hand panel over
whatever screen you are on. Consequences:

- No URL to send to a colleague.
- No browser back. The back button leaves the surface.
- One drawer for every kind of detail. A machine's apps, its secrets, its
  probes and its access methods all have to share one panel, so it grows
  into a scroll of unrelated sections.
- The panels behind it stay visible, so the eye has two competing surfaces.

### 3.3 Internal words on screen

Counted across `app.js`, `live.js`, `surfaces.js` and `data.js`:

| Word | Hits | Where the user sees it |
| --- | --- | --- |
| origin | 190 | the raw origin name printed beside the provider name on every machine row (`app.js:1111`), and the advanced block |
| stack | 153 | the "sets" section on the apps screen |
| probe | 63 | the column header "probe state" (`app.js:1108`), the section "probes" (`app.js:575`), the label "live probe" (`app.js:547`) |
| set | 53 | the section title on the apps screen |
| drift | 44 | the section "drift" on the machine detail (`app.js:582`) |
| orphan | 24 | hidden behind the good translation "not in your list" (`app.js:514`) |
| verb | 20 | the contract panel, which is a developer panel |

Specific problems:

- **`kind` is on every app card** (`app.js:672`). The values are `install`,
  `agent`, `sync`, `configure`, `package`. Three of those five describe how
  Stratum implements the app, not what the app is. A junior reads "sync" and
  assumes it synchronises their files.
- **The machines table has a column called "probe state"** (`app.js:1108`).
  The plainest name for it is "working" or "checked". The surface already
  knows better elsewhere: `PLAIN_STATE` maps the internal states to plain
  words (`app.js:490`).
- **The provider and the origin are both printed on the same row**
  (`app.js:1111`), so a machine on instabox reads "instabox instabox". The
  second one is the origin name, which is the internal term.
- **"apply" leaks into user copy**: "it goes live on the next apply"
  (`app.js:629`) and "apps stay unapplied until the next apply"
  (`app.js:1104`).

### 3.4 The Apps screen is a catalog, not a marketplace

`appsBody` (`app.js:625-639`) is a heading, a sentence, a notice, a search
box, a count, a grid and the advanced block. What it does not have:

- **No categories or filters.** `appList` (`app.js:643-648`) matches the
  query against the name and the kind only. A junior searching "browser"
  misses an app called "agent-browser" if the description says what it does
  but the name does not. Searching for a job ("I need a terminal") returns
  nothing.
- **No compatibility.** Nothing on a card says whether the app can run on the
  machines the user has, or needs something that is not there.
- **No requirements.** No card says "needs a provider key" or "needs
  another app first". The `after = ["pi"]` relation exists in the component
  manifest and never reaches the surface.
- **No install flow.** There is no plan, no review, no progress, no
  verification, no history. `addAppToMachine` mutates the mock state.
- **No status.** The catalog is the same grid whether the app is installed on
  one machine, five machines, or none.
- **The empty state is a failed search only** (`app.js:660`). A first-time
  user who has never installed anything sees a full grid and no hint.

### 3.5 Machine creation is a three-field form

`machinesBody` (`app.js:1058-1124`) in order: heading, a sentence about two
axes, four power counts, the provider key panel, the create form, the table,
a notice.

- **The page opens with a credentials form.** `providerBlock()` is called
  before the machine table (`app.js:1076`). A user who already has a key
  reads past it every time. A user who does not have a key is asked for one
  before seeing any machines.
- **The create form is three inputs** (`app.js:1088-1106`): name, provider,
  runtime. The runtime dropdown offers `podman` and `bare`
  (`app.js:1099`) with no explanation of what either means, and no size,
  region, template, disk, or cost.
- **The copy is internal**: "declares the machine", "apps stay unapplied
  until the next apply" (`app.js:1104`).
- **There is no path to "connect a machine I already have."** The domain
  model has an `ssh` origin and the `local` origin, and the machines screen
  can show adopted origins, but there is no "connect existing machine"
  action. This is the second most common first job after "create one".

### 3.6 Home is good, and could be better

The home screen is the strongest part of the surface. Three patterns in it
should survive the redesign unchanged:

- **"what to look at"** (`app.js:488-493`): each entry has a plain state
  chip, a one-line summary, a detail line and a jump action. This is the
  right shape for an issue list.
- **"needs attention" and "in sync"** (`app.js:503`, `app.js:507`): a user
  does not need to read the healthy machines twice, so they are grouped.
- **"not in your list"** (`app.js:514-515`): the plain-language translation
  of "orphan", with a sentence that says Stratum will not touch them.

What it gets wrong:

- **There is no "get started" state.** On a fresh estate the summary is
  "Nothing to do. Everything matches what you asked for." (`app.js:372`),
  and nothing on the page offers to create the first machine.
- **"next" is a single line** (`app.js:482`). It cannot carry a sequence of
  steps, so a new user with three things to do sees one of them.
- **The home machine row is a row, not a place.** Everything about a machine
  is behind the drawer.

### 3.7 The access surfaces are illustrations, and the session layer is the
real find

`surfaces.js` does not render access surfaces. It draws pictures of them:
`SURF.frames` holds a browser size and a phone size (`surfaces.js:19`), and
`SURF.picture` (`surfaces.js:132`) composes a diagram out of text and boxes.
`live.js` invents sessions, events and chat messages in `data.js`.

So: the current surface has no working terminal, no working browser and no
working device view. Whatever the redesign does with access, it starts from
nothing. The `live` screen is a mock of a design, not a design of a feature.

That is the bad news. The good news is what `live.js:1-30` says about what
the layer is for. Read as a whole, it describes the third pillar of the
product, and it describes it better than any of the fleet screens do:

> The fleet screens answer "what is the state of my machines". This layer
> answers "what is happening right now": a browser, a device, an ephemeral
> terminal or a cloud agent, driven through the machine-scoped MCP server
> and rendered as it runs.

Four session kinds exist in the mock data (`data.js:429-657`):

| Kind | Line | What it is | What the operator sees |
| --- | --- | --- | --- |
| browser | `data.js:432` | A page an agent is driving | A picture, drawn from the lines the agent reads |
| device | `data.js:494` | An android device an agent is driving | A picture, in a phone frame |
| terminal | `data.js:552` | A shell, on a throwaway machine with a TTL of 180 seconds | Text, one line per speaker |
| agent | `data.js:589` | An agent working on the status envelope | Text, and a composer, because it takes a message |

Two distinctions in that header comment carry real design weight, and both
are lost if the layer is flattened into "remote access":

- **A media session is a picture, a terminal session is text.** The picture
  is drawn from the very lines the agent reads, so the picture and the agent
  can never disagree about what is on the screen.
- **An agent session takes a message. An ephemeral terminal does not.** It
  only shows the commands the agent ran, because there is nobody to type
  into it.

And the ephemeral terminal already carries a lifetime. `data.js:552-580`
gives it `ttl_seconds: 180` and a source line that says the machine "exists
while the session does, and it is destroyed with it". So the brief's
"ephemeral sandbox" is not a new concept to design from scratch. It is a
terminal session with a TTL, on an orphan machine.

The consequence for the navigation is large. The brief asks whether cloud
agents, remote devices, remote browsers and ephemeral sandboxes should be
separate sections. They should not, and the prototype has already answered
why: they are four values of one thing, a session. `live.js:16-24` is the
authority, and it says "a session is one of two surfaces, and the kind
decides which".

### 3.8 What is already right and must not be lost

| Keep | Where |
| --- | --- |
| The issue list shape: state, summary, detail, jump | `app.js:488-493` |
| The healthy/unhealthy split | `app.js:503`, `app.js:507` |
| Plain-language state names | `PLAIN_STATE`, used at `app.js:490` |
| "not in your list" instead of "orphan" | `app.js:514` |
| The provider key panel names the env vars and the login command, and never keeps the value | `README.md` section "The hosting providers on the machines screen" |
| The explicit "this changes the mock state only" notice | `app.js:630` |
| Power and check state kept as two separate axes | `app.js:1068` |
| The icons, the sprite and the general density | `index.html`, `ui.css` |

### 3.9 Summary of the audit

The current surface is not badly made. It is a faithful rendering of
Stratum's internals: origins, components, kinds, probes, sets and applies
are all on screen because they are all in the model. A junior cannot build a
mental model of those nouns in an afternoon, and the brief's acceptance
criterion "no unexplained internal terminology in the normal journey" is
failed by the apps screen, the machines table and the create form.

The three problems that matter, in order:

1. **Detail has no home.** A drawer over four screens means there is no
   machine page, no app page and no install page.
2. **The catalog has no behaviour.** Apps cannot be browsed by what they do,
   cannot show what they need, and cannot be installed with feedback.
3. **The nouns are the implementation.** Origins, kinds, probes and sets are
   the words on the buttons.

---

## 4. Three navigation architectures

Section 4 of the brief asks for at least three options, evaluated on
advantages, disadvantages, learning curve, junior suitability and fit with
the domain model.

### Option A: Machine-first

Everything hangs off a machine. The nav is Machines, plus a global Apps
catalog and a global Activity view.

```
Machines            list of every machine, new machine, connect existing
  Machine            Overview / Apps / Access / Activity / Settings tabs
Apps                catalog; install flow starts here, machine chosen in the flow
Activity            every change across the estate
Settings            provider keys, defaults
```

- Advantages: one entity owns everything about it, tabs keep the drawer
  problem away, and it matches "prepare, equip, use, manage" exactly.
- Disadvantages: the catalog is not machine-specific, so "what can I install
  here?" needs a jump. A user who only wants to browse apps has to think
  about machines first.
- Learning curve: low. A machine is a computer you can reach.
- Junior: good. The first action is "create a machine", which is the first
  thing they have to do anyway.
- Domain fit: good. A machine is a first-class entity in the config model
  (ADR-011 on machine identity).
- Weakness: Activity is a second-class global that has to exist to answer
  "what did you just do".

### Option B: Workflow-first

The nav is a sequence of tasks, not objects.

```
Get started          a checklist that walks a new user to a working machine
Machines             the same as above, for people who know what they want
Apps                 the catalog
Activity             what changed
Settings             keys and defaults
```

- Advantages: "Get started" carries the first-run burden that the current
  surface dumps on the user. The workflow is visible.
- Disadvantages: a workflow-first nav usually duplicates the objects it
  references, and the duplication is where confusion comes from. It also
  collapses once the user knows the product, and then it is a wrapper around
  Option A.
- Learning curve: lowest for the first ten minutes, then the wrapper
  becomes a step through a door.
- Junior: best on day one, no better on day two.
- Domain fit: neutral. It is a view over the domain, not a change to it.
- Weakness: two entry points for the same job. This is the classic trap.

### Option C: Environment-first

The nav is organised by the environment you are in, not by the machine.

```
Environments         named sets of machines and apps (the domain calls these stacks)
  Environment        machines, apps, access, activity
Apps                 the catalog
Settings             keys and defaults
```

- Advantages: closest to how teams actually work ("the staging environment",
  "the review environment"), and it gives "sets" a first-class home instead
  of an advanced block.
- Disadvantages: a beginner has no environment yet. The first thing they see
  is a list of environments that are all empty. It also makes the entity that
  matters least the primary one.
- Learning curve: high for the target user. "Environment" is a concept the
  brief itself warns about, and it collides with "dev environment", which
  people use for the machine.
- Junior: worst of the three.
- Domain fit: excellent. Stacks are a real, documented concept
  (`docs/design/stacks.md`, ADR-001) and are currently hidden.
- Weakness: it makes the most advanced concept the primary one.

### The recommendation

**Option A, machine-first, with three changes.**

1. Add a first-run checklist on Home rather than a separate nav entry. This
   borrows Option B's one good idea without giving it a permanent place in
   the nav. The checklist is a view of the same Home screen, not a fifth
   destination.
2. Promote Activity from a hidden drawer to a real tab on the machine
   detail page, and keep a single global Activity entry for the estate.
3. Promote the session layer from a screen nobody can find to a rail item,
   and put the four session kinds behind one word.

The third change is the one the brief forced. The brief asks whether cloud
agents, remote devices, remote browsers and ephemeral sandboxes should be
separate sections, and it offers "Executions" as a nav item. The answer the
prototype already gives is no to the four sections and yes to one: they are
four values of one thing, and `live.js:16-24` says so in as many words.

Reasoning: Option A is the only one where the entity the user acts on (a
machine) is the entity that owns the work. Option B's checklist is a
transient onboarding view, not a destination. Option C promotes the domain's
most advanced concept over its most basic one, which is backwards for the
persona the brief names first.

The full comparison and the per-screen consequences are in `04-evaluation.md`.
The wireframes in `03-wireframes.md` implement Option A.

---

## 5. Recommended navigation structure

Five items in the rail. No more.

```
stratum
|
+- Home                what needs attention, what is running, what to do next
|
+- Machines            every machine you can reach
|  +- Machine          Overview / Apps / Access / Activity / Settings
|  +- New machine      create on a hosting provider
|  +- Connect machine  bring one you already have
|
+- Apps                the catalog
|  +- App              what it does, what it needs, where it runs
|  +- Install          pick app, pick machine, set what it needs, review, install, verify
|  +- Set              a named bundle of machines, apps and settings
|
+- Sessions            what is happening right now
|  +- Session          a browser, a device, a terminal or an agent, running
|  +- New session      what kind, where, how long
|  +- Ephemeral        sessions with a countdown
|
+- Settings            hosting provider keys, defaults, advanced reference
```

Two things are deliberately absent from the rail: **Activity**, which
became a tab on the machine page, and **Sandboxes**, which is a filter on
the Sessions list rather than a resource of its own.

Mapping to the current surface:

| New | From |
| --- | --- |
| Home | `home` (`app.js:475`) plus the first-run checklist |
| Machines | `machines` (`app.js:1058`) |
| Machine | the drawer (`app.js:1664`), promoted to a page with tabs |
| New machine / Connect machine | the create form (`app.js:1088`), split in two |
| Apps | `apps` (`app.js:625`) |
| App | the app card (`app.js:668`), promoted to a page |
| Install | new. No equivalent exists today |
| Set | the `stack` concept, under the word the UI already uses |
| Sessions | the `live` screen (`app.js:17-23`), promoted to a rail item |
| Session | the `live` screen's surface, drawn per session kind |
| New session | new. No equivalent exists today |
| Activity | `homeIssues` (`app.js:378`), moved to the machine page |
| Settings | the provider key panel (`providerBlock`) and the advanced block (`advSection`) |

The brief's own section names, and where each one lives:

| The brief says | Where it is in Stratum |
| --- | --- |
| Overview | Home |
| Machines | Machines |
| Apps | Apps |
| Templates | Apps -> Set |
| Executions | Sessions |
| Settings | Settings |

That mapping is recorded once, here, and in the vocabulary table in
`03-wireframes.md` section 18. It is not repeated as an alternative
anywhere else in these documents.

---

## 6. Journey maps

### Journey A: first-time setup

| Step | Surface | What the user does | What the surface must do |
| --- | --- | --- | --- |
| 1 | Home | arrives | sees a checklist with three steps, not an empty report |
| 2 | Settings | saves a hosting provider key | is told which env var and which login command, in that order |
| 3 | New machine | names it, picks a provider | is given a size and a region with defaults, and a price |
| 4 | Home | waits | sees the machine appear with "starting", not "missing" |
| 5 | Apps | installs a coding agent | is told what will happen before it happens |
| 6 | Machine, Access | opens a terminal | sees the machine name, the method, and that it is connected |

### Journey B: install a coding agent onto one machine

| Step | Surface | What the user does | What the surface must do |
| --- | --- | --- | --- |
| 1 | Apps | searches "agent" | results match descriptions, not just names |
| 2 | App | opens a card | reads what it does, what it needs, where it runs |
| 3 | Install | picks the machine | only eligible machines are listed, others say why |
| 4 | Install | fills in what it needs | fields are labelled in plain words; the secret field never shows the value |
| 5 | Install | reviews | sees exactly what will be installed where, and what it will change |
| 6 | Install | confirms | sees progress per step |
| 7 | Install | sees the result | sees "verified" or a named failure with a next action |

### Journey C: recover from a failure

| Step | Surface | What the user does | What the surface must do |
| --- | --- | --- | --- |
| 1 | Home | sees a red item | the summary says which machine and what is wrong |
| 2 | Machine, Activity | opens the item | sees the failing step, its output, and the last good state |
| 3 | Machine, Apps | tries again | the retry is scoped to the machine and the app |
| 4 | Home | sees the result | the item leaves "needs attention" only when it is really fixed |

### Journey D: connect an existing machine

| Step | Surface | What the user does | What the surface must do |
| --- | --- | --- | --- |
| 1 | Machines | picks "connect existing" | is told what will be read from the machine and what will be written |
| 2 | Connect machine | gives the address and the user | is told which credentials are needed and where they go |
| 3 | Connect machine | confirms | sees the connection test result |
| 4 | Machine | lands | the machine appears with "connected" and no apps, and the next step is offered |

### Journey E: create a temporary sandbox

See `03-wireframes.md`, screen 14 (Ephemeral sessions) and screen 13 (Start
a session). A throwaway machine is a session with a lifetime, not a
resource of its own.

### Journey F: browse the estate without changing anything

| Step | Surface | What the user does | What the surface must do |
| --- | --- | --- | --- |
| 1 | Home | arrives | sees counts and the machines in plain words |
| 2 | Activity | opens | sees what changed and when, newest first |
| 3 | Machine | opens | sees the overview tab, no editing required |
| 4 | Home | leaves | nothing was changed, and nothing needed a save |

### Journey G: start an execution and watch it

| Step | Surface | What the user does | What the surface must do |
| --- | --- | --- | --- |
| 1 | Sessions | opens | sees every session running or finished, with its kind and machine |
| 2 | New session | picks a kind | hears what each kind is for in one line, in plain words |
| 3 | New session | picks where | an existing machine, or a throwaway one that will be destroyed |
| 4 | New session | reviews | sees what will run, where, and for how long, and what is lost |
| 5 | Session | watches | sees the live surface and the machine it is on |
| 6 | Session | intervenes | types a message, if the session takes messages; takes the pointer, if it is a picture |
| 7 | Session | reads the events | sees what happened, without losing the surface |
| 8 | Session | sees it end | sees it end, and sees that a throwaway machine went with it |

The distinction that has to survive the journey: an agent session takes a
message and an ephemeral terminal does not, and a media session is a
picture while a terminal session is text. A user should learn that from
the screen, not from a manual.

---

## 7. Ten design principles

These are the rules the rest of the proposal is answerable against. Every
screen in `03-wireframes.md` should be checkable against them, and the
scorecard in `04-evaluation.md` is built out of the same concerns. Each one
names the thing it prevents, so a reviewer can disagree with a principle
rather than with a taste.

1. **The user's word, not ours.** A word appears on screen only if a user
   would use it in conversation. "Home", "apps", "machine", "set",
   "session" qualify. "Component", "origin", "stack" and "instance" do not:
   they stay in the code and in the config, and the config is a legitimate
   place for them. The prototype already leaks this, on the machine drawer
   (`prototypes/web-ui/app.js:540`) and on the app card
   (`prototypes/web-ui/app.js:672`).

2. **One question per screen.** A screen that needs two headings to
   describe itself is two screens. Machine details is the one place with
   tabs, because a machine genuinely has five kinds of question about it
   (what is it, what is on it, how do I reach it, what happened, how is it
   configured).

3. **Every state is a sentence, not a colour.** A machine that has drifted
   says "the config changed and the machine has not" in words. A badge
   alone fails the persona in `01-research.md` section 5 who is checking
   their estate between two meetings.

4. **Say who owns what.** Stratum does not touch a machine or an app it was
   not told about. The surface has to say so, in the place where the user
   is deciding whether to act. The prototype has the block but no name for
   it (`prototypes/web-ui/app.js:512-518`).

5. **Nothing destructive without a preview.** Create, delete and install
   each show what will happen, on what, before the button is live. Dokploy
   gates destructive actions behind a shared confirm dialog
   (`research/comparable-platforms.md:560`), and the corpus lists a typed
   confirm as a pure-UI change Stratum can copy
   (`research/comparable-platforms.md:620`).

6. **Read-only until it is not.** The first version of the surface shows
   and only shows. Issue #124 decided that, so every control that would
   change state is labelled with the thing it needs rather than drawn as
   if it worked. A control that does nothing yet is worse than a missing
   control.

7. **The empty state teaches.** An empty machine list explains what a
   machine is, why there is none, and how to make one, with the button
   next to the sentence. The audit found the current empty state is a
   single line (`prototypes/web-ui/app.js:660`).

8. **Failure is a first-class screen.** When the hosting provider does not
   answer, that is a state with a next action, not a spinner, a red dot or
   a stale value. This needs the backend, and `05-implementation.md`
   section 6.1 says so and names the issue.

9. **Ephemeral means ephemeral.** Anything that will be destroyed says so,
   says when it will go, and says what is lost, before it starts. The
   prototype's terminal session carries a 180-second lifetime
   (`prototypes/web-ui/data.js:429-657`) and the redesign keeps the
   countdown visible. That is the exception in the reference set, not the
   rule: among remote-access products only AWS Device Farm shows remaining
   time, and the corpus calls it the most-scorned-for, least-shipped
   element (`research/remote-browser-device.md:23-25`). E2B shows a live
   countdown in its sandbox header
   (`research/ephemeral-sandbox.md:108-111`).

10. **Advanced is not a cupboard.** Anything moved behind "advanced" stays
    reachable, stays named, and stays documented. The ordinary surface may
    be simpler; it may not be incomplete. This is the price of the
    install-versus-configure decision recorded in `01-research.md`
    section 7.3, and it is the constraint that keeps that decision honest.

