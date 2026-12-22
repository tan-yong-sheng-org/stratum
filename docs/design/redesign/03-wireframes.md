# Wireframes

Brief sections 5 to 10 (apps, machines, remote access, sandbox, interaction
system, wireframes) and section 16c (the wireframes themselves, the workflows
between them, and their states).

State: all seventeen screens are drawn below, with the states and the flows.

The screens are drawn against what Stratum has today, and each one carries a
status label. Three labels are used:

- **shipped** - the screen renders from data that exists today.
- **planned** - the screen is drawn in full because the brief asks for it,
  and it names the backend work it depends on. Nothing on a planned screen
  is presented as working.
- **proposal** - the screen depends on a capability that does not exist and
  whose design is not decided yet.

Sections 2.3 and 2.4 of `01-research.md` state what exists and what does
not. Section 19 of this file lists the backend each planned screen needs.

---

## 0. How to read these wireframes

Each screen is drawn in ASCII at the desktop width the prototype uses
(1280 x 800), then given the twelve fields the brief asks for: purpose,
primary task, information hierarchy, component placement, primary action,
secondary actions, navigation behaviour, empty state, loading state, success
state, error state, responsive behaviour.

Rules the drawings follow:

- The vocabulary is the one in `prototypes/web-ui/README.md`: **home**,
  **apps**, **hosting provider**, **machine**, **set**. "Origin", "component",
  "probe" and "lockfile" appear only in the advanced reference tables on
  Settings.
- A screen never shows an internal kind. `install`, `agent`, `sync`,
  `configure` and `package` do not appear on a card, a list or a button.
- Every mutating action shows what it will do before it does it.
- Every state that can fail has a named failure and a next step.

### 0.1 The shell

One shell on every screen. Left rail with icons and labels, a top bar that
names where you are, and a main column that never exceeds one screen of
reading.

```
+--------------------------------------------------------------------------+
| [S] stratum                                                  [? herdr]  |  top bar
+----------+---------------------------------------------------------------+
|          |                                                               |
|  HOME    |                                                               |
|  MACHINES|                    main column                                |
|  APPS    |                                                               |
|  SESSIONS|                                                               |
|  SETTINGS|                                                               |
|          |                                                               |
|----------|                                                               |
| + Add a |   <- the one global "make something" action, bottom of the rail
|   machine|
+----------+---------------------------------------------------------------+

nav item:  icon, label, 11px label, 44px tall, 3px left accent bar when active
```

Rules for the rail:

- Five items, no more. There is no "Sets" item and no "Sandboxes" item:
  sets live under Apps, and an ephemeral sandbox is a session, so it lives
  under Sessions.
- The brief offers "Executions" as a nav item. Stratum's own word for it is
  **session**, and that word is what the surface uses (see section 10). The
  mapping is recorded once, in the terminology table in section 18, and is
  not repeated as an alternative anywhere else.
- Icons come from one set, drawn at 16px on a 20px grid, same weight, same
  corner radius. A mixed set of icons is a bug, not a style.
- The active item is marked by a left accent bar and by weight, not by colour
  alone, so it survives a colourblind reader and a monochrome screenshot.
- The rail is 208px wide, the main column is centred with a 1120px max and
  24px gutters.

### 0.2 The shapes every screen reuses

| Shape | Where it appears | What it carries |
| --- | --- | --- |
| Page header | every screen | Title in plain words, one line of plain-English purpose, one primary action on the right |
| Card | Home, Machine, Apps | Title, status, one action. Never a card inside a card |
| Table | Machines, Activity, Apps installs | Sortable header, one row per thing, a right-aligned action column |
| Row of stat text | Home | Three numbers max, each one clickable to the thing it counts |
| Status dot | everywhere | Green working, amber attention, grey stopped, red failed. Always with a word beside it |
| Steps | Install | A numbered path with the current step named |
| Empty state | every list | One sentence saying what will fill this, and the button that fills it |

Progress, in a machine or an install, is always a bar plus a sentence. A bar
with no sentence is a spinner.

---

## 1. Home

**Status: shipped.** Renders from `stratum status --json`, which exists today (`prototypes/web-ui/data.js:662`).

**Purpose.** Tell the operator what needs attention, what is running, and what
to do next, in one screen, without opening anything.

**Primary task.** Work out what to do next and do it.

**Information hierarchy.**

1. The next action. One line, one button. Never a list of next actions.
2. What needs attention. Things that are failed, drifted, missing a key, or
   waiting on a plan.
3. What is running. A count and a short list.
4. What is not in your list. Machines the tool knows about but you have not
   declared.

**Layout.**

```
+--------------------------------------------------------------------------+
| Home                                              [ Add a machine ]      |
| Everything you own, and the one thing worth doing next.                 |
+--------------------------------------------------------------------------+
| +----------------------------------------------------------------------+ |
| | NEXT                                                                 | |
| | 3 machines are behind your last apply.        [ Review the change ]  | |
| +----------------------------------------------------------------------+ |
|                                                                          |
| WHAT NEEDS ATTENTION (2)                                                 |
| +----------------------------------------------------------------------+ |
| | !  web-1   probe failed 2 min ago    Tailscale is not running        | |
| |    [Look at web-1 ]                                   [Retest]        | |
| +----------------------------------------------------------------------+ |
| | !  laptop   no hosting provider key    instabox cannot create machines| |
| |    [Add a key ]                                                      | |
| +----------------------------------------------------------------------+ |
|                                                                          |
| RUNNING (4)                                                              |
|   web-1   build-1   db-1   laptop         [ See all machines ]          |
|                                                                          |
| NOT IN YOUR LIST (1)                                                    |
|   old-box   [ Add it ]  [ Ignore ]                                       |
+--------------------------------------------------------------------------+
```

**Primary action.** The button on the next-action line. Its label is the verb:
"Review the change", not "Continue".

**Secondary actions.** Retest a failed check. Add a key. Add a machine that
the tool found but you have not declared. Ignore a machine.

**Navigation behaviour.** The rail is the same on every screen. Home has no
tabs. Clicking a machine name anywhere on Home opens the machine page, not a
drawer.

**Empty state.** "No machines yet." Then the three sentences that matter:
a machine is a computer you can reach, you can create one on a hosting
provider or connect one you already have, and here are the two buttons.

```
+----------------------------------------------------------------------+
|  No machines yet.                                                     |
|                                                                      |
|  A machine is one computer you can reach. You can create one on a   |
|  hosting provider, or connect a computer you already have.           |
|                                                                      |
|  [ Create a machine ]        [ Connect a machine ]                   |
+----------------------------------------------------------------------+
```

**Loading state.** The skeleton is the same shape as the loaded page with
every value blanked. No spinner over the whole page.

**Success state.** After an apply finishes, the next-action line changes to
"All 3 machines match what you asked for." and the button becomes "See what
changed".

**Error state.** If the estate cannot be read, the page says which machine
could not be reached and offers "Retry". Machines that did answer are still
listed. A total failure shows one sentence, not a stack.

**Responsive.** Below 900px the rail collapses to a 56px icon strip. Below
640px it becomes a bottom bar of five icons. The next-action line and the
"needs attention" cards keep their order; the stat row wraps to one line.

---

## 2. Machines

**Status: shipped.** Renders from `stratum inventory --json`, which exists today (`prototypes/web-ui/data.js:663`).

**Purpose.** Every machine you can reach, in one table, with the state of
each and a way in.

**Primary task.** Find a machine and get to it.

**Information hierarchy.**

1. The count. "4 machines. 1 needs attention."
2. The table. One row per machine.
3. The creation entry points, below the table.

**Layout.**

```
+--------------------------------------------------------------------------+
| Machines                                            [ Create ][ Connect ]|
| Every computer you can reach, and what state it is in.                 |
+--------------------------------------------------------------------------+
| 4 machines. 1 needs attention.                                          |
|                                                                          |
| MACHINE      PROVIDER      STATE        LAST SEEN       APPS   ACTIONS   |
| ---------------------------------------------------------------------- |
| web-1        instabox      running      2 min ago       5      Open  ... |
| build-1      instabox      running      4 min ago       2      Open  ... |
| db-1         instabox      stopped      3 days ago      4      Open  ... |
| laptop       this computer running      now             3      Open  ... |
|                                                                          |
| [ Create a machine ]  [ Connect a machine you already have ]           |
+--------------------------------------------------------------------------+
```

**Primary action.** "Create a machine", top right, opening screen 3.

**Secondary actions.** Per row: open, start, stop, rename, remove. The row
menu holds everything that is not "open", so the table stays scannable. For
`laptop`, which Stratum adopted rather than created, start and stop are
disabled with the reason "this machine was adopted, Stratum does not manage
its power".

**Navigation behaviour.** Clicking the machine name opens screen 5. The rail
keeps "Machines" active. Rows are not links to a drawer.

**Empty state.** "No machines yet." plus the create and connect buttons.

**Loading state.** Table header renders immediately, rows fade in as each
machine answers. A machine that has not answered yet shows a grey "asking"
state rather than a blank row, so the row count never changes under the
reader.

**Success state.** After a create, the new machine appears in the table with
a "just created" note and the row is briefly highlighted. After a delete, the
row is removed and a toast says which machine went, with Undo offered for ten
seconds.

**Error state.** A machine that failed to be created stays in the table with
a red "failed" state, and the reason under it. The provider cooldown case is
named specifically: "instabox is limiting new machines right now. You can try
again in 2 minutes." with a Retry button that is disabled until then.

**Responsive.** At 900px the table becomes a list of cards, one per machine,
each showing name, provider, state and the open action. The columns that drop
are last seen and apps; both move into the card's second line.

---

## 3. Create a machine (new)

**Status: planned.** Needs a create verb, which issue #124 puts out of scope for the first version.

**Purpose.** Create a machine on a hosting provider, with the provider
credentials handled before anything else.

**Primary task.** Say where the machine comes from, and what it is called.

**Information hierarchy.**

1. Which hosting provider. With its key state. A provider without a key is
   listed but not selectable, and says why.
2. The machine's name.
3. The size and region, with defaults already filled in.
4. A review line that states what will be created and what it will cost, in
   words.

**Layout.**

```
+--------------------------------------------------------------------------+
| Create a machine                                       [Cancel] [Create]|
| A new computer on a hosting provider you have a key for.                |
+--------------------------------------------------------------------------+
| HOSTING PROVIDER                                                        |
| (o) instabox     key saved        [Use a different key]                |
| ( ) altare       key saved                                           |
| ( ) local        this computer                                        |
|                                                                          |
| NAME                                                                    |
| [ web-2                                                    ]            |
|                                                                          |
| SIZE                     REGION                                         |
| [ small (2 CPU, 4 GB) ]  [ us-iad ]                                    |
|                                                                          |
+--------------------------------------------------------------------------+
| This will create a machine called web-2 on instabox, in us-iad,         |
| with 2 CPU and 4 GB memory.                                             |
+--------------------------------------------------------------------------+
```

**Primary action.** "Create". Disabled until a provider with a key, a name
and a size are chosen; when disabled it says which one is missing rather than
staying silently greyed.

**Secondary actions.** "Use a different key" (opens the Settings key panel
inline). Cancel. Change size or region.

**Navigation behaviour.** A three-step indicator at the top:
"1 Pick a provider, 2 Name it, 3 Create". Cancel returns to Machines with
nothing lost except what was typed.

**Empty state.** Not applicable. The form is never empty in a meaningful way:
provider and size both have defaults.

**Loading state.** "Create" becomes "Creating" with a spinner, and the form
locks. Nothing else on the page changes.

**Success state.** The screen is replaced by a progress line: "Creating web-2
on instabox", then "Waiting for it to come up", then "Ready". The machine
name is a link to screen 5.

**Error state.** The provider refused. The message names the cause: "instabox
is limiting new machines right now, you can try again in 2 minutes", or
"the key was refused by instabox, check it in Settings", or "the name web-2 is
already taken". Every error leaves the form filled in.

**Responsive.** Single column, 640px max, at every width. No two-column form
on mobile.

---

## 4. Connect a machine you already have

**Status: planned.** Needs a connect path that survives a restart.

**Purpose.** Adopt a computer that already exists, so Stratum can manage apps
on it without creating anything.

**Primary task.** Give Stratum enough to reach the computer.

**Information hierarchy.**

1. How to reach it: SSH, or the local computer.
2. Which computer: a host and a user.
3. What Stratum may do there, stated as a sentence.
4. A check that it worked, run before the screen closes.

**Layout.**

```
+--------------------------------------------------------------------------+
| Connect a machine                                     [Cancel][Connect] |
| Use a computer you already have. Stratum will not create it.           |
+--------------------------------------------------------------------------+
| HOW TO REACH IT                                                         |
| (o) Over SSH                                                             |
| ( ) This computer (localhost)                                           |
|                                                                          |
| HOST                    USER          PORT                                |
| [ 10.0.0.4          ]   [ deploy  ]  [ 22 ]                             |
|                                                                          |
| KEYFILE (optional)                                                       |
| [ ~/.ssh/id_ed25519                                       ] [Browse]     |
|                                                                          |
+--------------------------------------------------------------------------+
| Stratum will run installs and configuration on 10.0.0.4 as deploy, and   |
| will not change anything outside the apps you install.                  |
+--------------------------------------------------------------------------+
| [ Check the connection ]                                                |
+--------------------------------------------------------------------------+
```

**Primary action.** "Connect", enabled after the connection check passes.

**Secondary actions.** "Check the connection" (runs first, on its own).
Cancel. Browse for a keyfile.

**Navigation behaviour.** Cancel returns to Machines. If the check fails the
screen stays with the error attached to the field that caused it.

**Empty state.** Not applicable.

**Loading state.** "Checking" replaces "Check the connection". The result
line appears under the button.

**Success state.** A green line: "Reached 10.0.0.4 as deploy. Stratum can
install apps there." and the Connect button lights up.

**Error state.** Each failure is specific: "the host refused the connection,
check the address and the port"; "the key was refused, check the keyfile";
"the user could not be reached". The connection check is the empty state of
this screen, so the failure copy is the most important copy on it.

**Responsive.** Single column. The host, user and port fields stack.

---

## 5. Machine details

**Status: planned.** Needs per-component state in the envelope (`data.js:671`) and a last-seen time (`data.js:672`, issue #130).

**Purpose.** Everything about one machine, in one place, with the machine's
apps, its access methods, its history and its settings as tabs.

**Primary task.** Work with this machine.

**Information hierarchy.** Five tabs, and the order is the order of the
operator's questions: what is it, what is on it, how do I reach it, what
happened, how do I change it.

```
+--------------------------------------------------------------------------+
| web-1  instabox  us-iad                                        [ Start ]|
| running. 2 CPU, 4 GB. 3 apps.                       [ Rename ][ Remove ]|
+--------------------------------------------------------------------------+
| [ Overview ] [ Apps ] [ Access ] [ Activity ] [ Settings ]              |
+--------------------------------------------------------------------------+
|  ... tab body ...                                                        |
+--------------------------------------------------------------------------+
```

**Tab: Overview.** A definition list, not a dashboard: state, provider,
region, size, created, last seen. Then "Needs attention" if anything is
wrong. Then the three most relevant apps. No charts, no gauges.

**Tab: Apps.** The apps installed on this machine, one row each, with the
version and the state. "Add an app" goes to the install flow with this
machine pre-selected. A row whose version is behind the app version says
so, "1.3.0, 1.4.0 available". One line under the list says that updating
and removing an app are not in the web UI yet, because the human surface
is read-only (issue #124); there is no button that does nothing.

**Tab: Access.** How to reach this machine: a terminal, a browser, a copyable
SSH command, and a copyable install command. Each shows whether it works
right now.

**Tab: Activity.** What happened on this machine, newest first: applies,
installs, failed checks, power changes.

**Tab: Settings.** The machine's declaration in plain words, plus the
advanced block with the literal config, collapsed.

**Primary action.** Per tab. Overview: the next action the machine needs.
Apps: "Add an app". Access: "Open terminal". Settings: "Save".

**Secondary actions.** Rename, remove, start, stop, copy commands.

**Navigation behaviour.** The machine page is a real page with a URL, not a
drawer. The tab is part of the URL, so a machine's Access tab can be linked
to. The breadcrumb is "Machines / web-1".

**Empty state.** Per tab. Overview with no apps: "No apps on this machine
yet." with "Add an app". Activity with no history: "Nothing has happened on
this machine yet."

**Loading state.** The header shows the machine name and a skeleton state
word, "asking". The tab body loads independently, so a slow Activity query
does not block the Overview.

**Success state.** Per action. After an apply: "web-1 now matches what you
asked for." After a rename: the new name is in the header with no other
change on the page.

**Error state.** The header carries a red "could not reach this machine" with
the reason and a Retry. The tab bodies show their last known values, marked
"from 5 minutes ago", rather than blanking.

**Responsive.** Below 900px the tabs become a horizontal scroller. Below
640px they become a select. The header stacks: name, then state, then
actions.

---

## 6. Apps

**Status: planned.** Needs `stratum config show --json`; today it is a text dump (`data.js:669`).

**Purpose.** The catalogue. Everything Stratum can put on a machine, in
words a person would use.

**Primary task.** Find an app and understand it before installing it.

**Information hierarchy.**

1. Search and filter.
2. The grid of app cards.
3. Sets, collapsed, at the bottom.

**Layout.**

```
+--------------------------------------------------------------------------+
| Apps                                                                [ + ]|
| Things you can put on a machine.                                         |
+--------------------------------------------------------------------------+
| [ Search apps...        ]  [ All ] [ Coding agents ] [ Browsers ] ...    |
|                                                                          |
| 11 apps                                                                  |
| [M] magpie             | [P] pi                 | [T] tailscale          |
| AI gateway             | Coding agents          | Networking             |
|                        |                        |                        |
| One endpoint for every | The pi coding agent    | Puts the machine on    |
| provider, with keys,   | CLI.                   | the tailnet.           |
| routing and quota.     |                        |                        |
|                        |                        |                        |
| github.com/            | pi.dev                 | tailscale.com          |
| yetone/magpie          |                        |                        |
|                        |                        |                        |
| on 5 machines          | on 8 machines          | on 5 machines          |
| needs a secret         | you run it in a        | needs a secret         |
| needs tailscale first  | terminal               | runs in the background |
| runs in the background |                        |                        |
|                        |                        |                        |
| + Add                  | + Add                  | + Add                  |
|                                                                          |
| v Sets (1)                    named bundles of apps and machines         |
+--------------------------------------------------------------------------+
```

**What is on a card.** Seven fields, and every one of them has a source a
reader can check:

| Field | What the user sees | Where it comes from |
| --- | --- | --- |
| Icon | a monogram tile | drawn from `name`; nothing is fetched |
| Name | the app's name | `name` in `config/components/<app>/component.toml` |
| Category | one label, or two | a new `category` key in `component.toml` |
| Description | the description, minus the product's own name | `description` in `component.toml` |
| Source | the link to the project | `homepage` in `component.toml`, which no component sets yet; today the link comes from the mock's `source` (`data.js:366-386`) |
| Facts | up to three chips | `daemon`, `runtime`, `after`, `[secret_bindings]`, the agent contract |
| Where it is | "on 5 machines" | the status report; the mock puts magpie on five of its eight machines (`data.js:68-308`) |

There is no kind badge. `install`, `agent`, `configure` and `package` are
Stratum's words for how a component is delivered, not what it gives the
user, and the current card shows them as a badge (`app.js:672`). What
replaces the badge is the fact chips, which say what the app does for you
and nothing about how it is wired.

**The icon.** No manifest field carries an image today, so the tile is
drawn from the name: one monogram in one tinted square, the same shape
for every app. Nothing is fetched from the network, so no third party can
put a picture on the page. A component that ships `icon.svg` later
replaces the tile, and that needs the kit to publish the path.

**The category.** A short list owned by the kit: coding agents, browsers,
networking, AI gateway, code servers, tools. An app can carry more than
one, so `magpie-agent-routing` is both an AI gateway and a coding agent
tool. This is deliberately not a taxonomy the user is asked to invent. The
CapRover catalogue tried that and the issue is still open four years
later, because the hard part is not the tags, it is who gets to design
the nomenclature (`research/self-hosted-paas.md:627-646`). Stratum ships
eleven first-party components, so the kit can own the list, and an app
that fits none of it carries no category rather than a wrong one.

**The chips.** At most three, and they are the things that change what the
user has to do next, not background colour:

1. "needs a secret", when the app has a `[secret_bindings]` entry.
2. "needs tailscale first", when the app has an `after` entry, naming the
   first dependency.
3. "you run it in a terminal", when the app is one you drive yourself:
   `daemon` is false and the app declares an agent contract.
4. "runs in the background", when `daemon` is true.
5. "runs in a container", when `runtime` is not `bare`.

A secret changes what they must do before installing. A dependency changes
which machine they can pick. The rest is context, and context comes last.
The chip says how you drive the app. What the app can be asked to do is on
its own page, in the words the kit already uses
(`internal/config/agentcontract.go:29-54`), not in a chip on a card.

**Primary action.** "Add" on a card, which opens the install flow with that
app chosen.

**Secondary actions.** Open the card for details. Filter by category. Search.
Open a set.

**Navigation behaviour.** A card click opens the app page (screen 7). "Add"
stays on the Apps screen and opens the install flow (screen 8). The rail
keeps "Apps" active.

**Empty state.** No search results: "No apps match 'x'." plus "Clear the
search". No apps at all: "No apps are installed on this computer yet." with
a link to the catalogue.

**Loading state.** The grid renders as a set of card skeletons with the
right aspect ratio, so the page does not jump when the cards arrive.

**Success state.** After an install starts, the card gains a state line:
"Installing on web-1". The card never reorders.

**Error state.** If the catalogue cannot be read: "The app list could not be
loaded." with Retry. A card whose details cannot be read shows the name and
"details unavailable" rather than disappearing.

**Responsive.** Four columns at 1280px, three at 1024px, two at 760px, one
below 640px. The filter row becomes a select below 640px.

---

## 7. App details

**Status: planned.** Same dependency as screen 6, plus per-app metadata that only the JSON form carries.

**Purpose.** Explain one app: what it does, what it needs, where it runs.

**Primary task.** Decide whether this app is right for your machine, and
install it.

**Information hierarchy.**

1. What it is: name, one-line description, source link.
2. What it does: two or three sentences in plain English.
3. What it needs: the required settings, marked required or optional.
4. Where it can run: which machines it is compatible with.
5. Where it already is: which machines have it, and at what version.

**Layout.**

```
+--------------------------------------------------------------------------+
| magpie                                                     [ Add to ... ]|
| Runs your AI agent gateway on the machine, so agents can reach you.      |
| [ needs a secret ] [ runs in the background ]                            |
+--------------------------------------------------------------------------+
| WHAT IT DOES                                                             |
| Magpie installs a small gateway on the machine. Your coding agent talks  |
| to it instead of talking to you directly, so it can ask you questions   |
| while you are away from the keyboard.                                   |
|                                                                          |
| SOURCE   github.com/yetone/magpie        LICENSE  Apache-2.0             |
| VERSION  1.4.0                                                          |
|                                                                          |
| WHAT IT NEEDS                                                            |
|  tailscale       required   must already be on the machine               |
|  gateway key    required   a secret, set on the machine   [How to set]   |
|  log level      optional   how much it writes             [Advanced]     |
|                                                                          |
| WHERE IT RUNS                                                            |
|  4 machines can run this. 2 already have it.                            |
|  web-1  1.3.0, 1.4.0 available    build-1  1.4.0    db-1  -  laptop  -  |
|                                                                          |
| [ Add to a machine ]                                                    |
+--------------------------------------------------------------------------+
```

**Primary action.** "Add to a machine", which opens the install flow with
this app chosen.

**Secondary actions.** Open the source. Expand "Advanced" to see every
setting. Open a machine that already has it.

**What it can do.** An app that declares an agent contract says what it
can be asked to do, in the words the kit already uses
(`internal/config/agentcontract.go:29-54`): pi can be pointed at a gateway
group, install packages itself, load extensions, keep a tracked dotfiles
tree, read skills, read MCP servers from a config file, and run hooks from
its config. An app with no agent contract has no such list, and the page
says nothing rather than inventing one. The capability names are open, so
one the kit does not know is shown as it was written, in lowercase.

**Inspection, update and removal.** Inspection is this screen. Update and
removal are not in the first version: the human surface is read-only
(issue #124), so there is no button that does nothing. The screen states
the facts instead. A machine running an older version says so in its row,
"1.3.0, 1.4.0 available", and one line under "where it runs" says that
updating and removing an app are not in the web UI yet. The components are
ready for it: all eleven ship an `uninstall.sh`, and seven ship an
`update.sh`, so this is a surface question, not a backend one.

**Navigation behaviour.** Breadcrumb "Apps / magpie". Back returns to Apps
with the search text preserved.

**Empty state.** Not applicable. If the app is not installed anywhere, the
"where it runs" section lists the compatible machines with an empty state
per row.

**Loading state.** The name and description appear first, then the settings
and the machine list.

**Success state.** Not applicable. This is a read screen.

**Error state.** If the app's details cannot be read: the name still shows,
with "details unavailable" and Retry. If the machine list cannot be read:
"Installed on 5 machines" is still true, and the list is replaced by a
retryable line.

**Responsive.** Single column, 800px max. "What it needs" and "Where it
runs" stack under the description on narrow screens.

---

## 8. Install an app

**Status: planned.** Needs the mutating `apply` verb, which issue #124 puts out of scope for the first version.

**Purpose.** Take the user from "I want this app" to "it is on the machine
and working", showing what will happen before it happens.

**Primary task.** Install an app on a machine, safely, with nothing
surprising.

**Information hierarchy.** Four steps, in order, always visible as a path.

```
[ 1 App ] -> [ 2 Machine ] -> [ 3 Settings ] -> [ 4 Review ]
```

**Step 1, App.** The app is already chosen. One line confirming it, and a
link to change it. This step exists so the user always knows what they are
installing.

**Step 2, Machine.** The list of machines, each with a compatibility line and
a checkbox. Incompatible machines are listed but not selectable, and say why.

```
+--------------------------------------------------------------------------+
| Install magpie                                                           |
| [ 1 App ] -> [ 2 Machine ] -> [ 3 Settings ] -> [ 4 Review ]            |
+--------------------------------------------------------------------------+
| Where should this go?                                                    |
|                                                                          |
| (o) web-1        instabox, running          can run this                 |
| ( ) build-1      instabox, running          can run this                 |
| (-) db-1         instabox, stopped         needs the machine running    |
| (-) laptop       this computer              needs a key you do not have |
|                                                                          |
| [ Next ]                                                                 |
+--------------------------------------------------------------------------+
```

**Step 3, Settings.** Only the settings the app actually needs, in a form,
with the required ones marked. Optional settings are behind an "Advanced"
toggle, never hidden.

**Step 4, Review.** A plain-English summary of what is about to happen.

```
+--------------------------------------------------------------------------+
| Review                                                                   |
| [ 1 App ] -> [ 2 Machine ] -> [ 3 Settings ] -> [ 4 Review ]            |
+--------------------------------------------------------------------------+
| This will:                                                               |
|   install magpie 1.4.0 on web-1                                         |
|   set gateway key (a new secret) on web-1                               |
|   ask instabox to keep web-1 running                                    |
|                                                                          |
| It will not:                                                             |
|   change any other machine                                               |
|   change any setting you did not touch here                             |
|                                                                          |
| Takes about 2 minutes.                                                   |
|                                                                          |
| [ Back ]                                            [ Install on web-1 ] |
+--------------------------------------------------------------------------+
```

**Primary action.** "Install on web-1" on the review step. The label names
the machine, because the review is about that machine.

**Secondary actions.** Back. Edit settings. Cancel.

**Navigation behaviour.** Steps are addressable by URL. Back within the flow
keeps earlier answers. Leaving the flow loses it, and the flow says so when
you try.

**Empty state.** No machines: step 2 says "There are no machines yet. You
will need one before you can install an app." with a link to create one, and
the flow cannot advance.

**Loading state.** Review's Install button becomes "Installing" with a
progress line. The progress line names the current step: "Downloading
magpie", "Setting the gateway key", "Checking that it started".

**Success state.** A green confirmation with the version installed and two
buttons: "Open the machine" and "Install on another machine". Not a toast
that vanishes.

**Error state.** A failed step names the step and says what to do: "The
install failed while setting the gateway key. The rest of web-1 was not
changed." with "Try again" and "See what went wrong". A failure never leaves
the user on a blank page.

**Responsive.** One column throughout. The review list becomes a stack. The
step path becomes "Step 2 of 4: Machine" below 640px.

---

## 9. App configuration

**Status: planned.** Needs a way to write settings back to a component; issue #124 rules out config edits in the first version.

**Purpose.** Change the settings of an app that is already installed on one
machine.

**Primary task.** Change one setting and know what the change does.

**Information hierarchy.**

1. Which app, on which machine. Stated at the top, because the pair is the
   unit of configuration.
2. The settings, grouped by what they affect, required ones first.
3. What each setting does, in one line, on the field itself.
4. The effect of the change, before it is saved.

**Layout.**

```
+--------------------------------------------------------------------------+
| magpie on web-1                                          [ Save changes ]|
| These settings are on web-1 only. Other machines are not affected.      |
+--------------------------------------------------------------------------+
| ACCESS                                                                   |
|  gateway key    required   a secret the agent uses to reach you          |
|                 [ Change ]  set on 12 Dec, never shown                    |
|                                                                          |
| BEHAVIOUR (advanced)                                                    |
|  log level      optional   how much it writes   [ info ]                 |
|  port           optional   which port it uses   [ 3774 ]                 |
|                                                                          |
+--------------------------------------------------------------------------+
| Saving this will restart the magpie service on web-1. It will be down   |
| for about 5 seconds.                                                     |
+--------------------------------------------------------------------------+
```

**Primary action.** "Save changes", top right, disabled until something
changed.

**Secondary actions.** "Change" on a secret field, which opens a write-only
input. "Advanced" toggle. "Reset to the app's default" per field.

**Navigation behaviour.** Reached from the machine's Apps tab, by clicking
an app's name. Breadcrumb "Machines / web-1 / magpie". Leaving with unsaved
changes asks once.

**Empty state.** An app with no settings says so: "This app has no settings
to change." rather than showing an empty form.

**Loading state.** The app name and machine appear first; the fields fade in
as they load. A secret field shows "loading" instead of an empty box, so the
user does not think it is unset.

**Success state.** "Saved. magpie restarted on web-1." The old value of a
changed field is not shown.

**Error state.** "Could not save: the machine did not answer." or "The
service refused to restart, the old setting is still in use." The form keeps
the user's changes so nothing is retyped.

**Responsive.** Single column, 640px max. The advanced group stays collapsed
at every width.

**Why this screen is small.** The brief asks whether an optional advanced
configuration panel is enough instead of a full configuration surface. The
answer in this design is yes: the whole screen is required settings plus one
collapsed advanced group. A separate "advanced mode" app would be a second
place to learn, and Stratum's `configure` kind exists precisely to carry
these settings, so nothing is lost by not giving them a separate world.

---

## 10. Sessions

**Status: planned.** The list of sessions is the one screen in this set whose
backend does not exist at all: `stratum session list --json` is listed as
needed and not available in the mock's own contract table
(`prototypes/web-ui/data.js:674`). The prototype's `live` screen renders a
handful of scripted sessions and is the shape this screen takes.

The brief calls this section **Executions**. Stratum's own word is
**session**, and `live.js:8-24` uses it carefully: a session is one stream
somebody opened through the machine-scoped MCP server. The mapping is
recorded once, in the terminology table in section 18.

**Purpose.** Every session that is open or finished, in one list, so the
operator can see what is running and jump into it.

**Primary task.** Find the session you care about and open it.

**Information hierarchy.**

1. The count, split by state: running, ended, failed.
2. The table.
3. A way to start a new one, when that is possible.

**Layout.**

```
+--------------------------------------------------------------------------+
| Sessions                                            [ Start a session ]   |
| Things that are running, or ran, on your machines.                      |
| PLANNED - the session list does not exist yet.                           |
+--------------------------------------------------------------------------+
| 4 running, 1 finished                                                   |
|                                                                          |
| KIND        MACHINE       WHAT                       STATE     ACTIONS   |
| ---------------------------------------------------------------------- |
| terminal    scratch-01    ephemeral shell            running   Open  ... |
| browser     dev-box       checkout flow              running   Open  ... |
| device      laptop        android app, tap and swipe running   Open  ... |
| agent       build-runner  pi on the status envelope  running   Open  ... |
| browser     dev-box       docs search                finished  Look  ... |
|                                                                          |
| [ Show finished sessions ]                                               |
+--------------------------------------------------------------------------+
```

The rows above are the five sessions the mock already carries
(`data.js:429-657`), with their own kinds, machines and titles. Two of them
are marked `flaky` in the mock (`data.js:434`, `data.js:591`), so the
failure states below have something to fail on.

**Primary action.** Clicking a row opens the session (screens 11 and 12).

**Secondary actions.** "Start a session" (screen 13). "Show finished
sessions". Per row: open, and a row menu with "show the events" and "stop".

**Navigation behaviour.** A rail item, so the operator can always get back to
it. A session is also addressable by URL, so a link can point at one
session rather than at the list.

**Empty state.** "No sessions are running." then the two sentences that
matter: a session is something an agent is doing on a machine, and it is
shown here while it runs.

**Loading state.** The table header first, then rows. A session that is
still connecting shows "starting" rather than an empty cell.

**Success state.** Not applicable. This is a read screen.

**Error state.** "The session list could not be loaded. [Retry]". A single
session whose detail cannot be read stays in the list with "details
unavailable" next to it, because a session that is running does not stop
existing because the surface lost it.

**Responsive.** The table becomes cards at 900px, with the kind and the
machine on the first line and the state on the second. The brief asks for
responsive adaptations, but issue #125 parked mobile: the surface is served
on `127.0.0.1` for one operator on one laptop. The adaptations below are
therefore drawn, not scheduled.

---

## 11. A terminal session

**Status: planned.** The prototype's live layer already draws this shape
(`live.js`, rendered by `surfaces.js`). The backend that would feed it does
not exist.

**Purpose.** Show what is happening in a shell on a machine, live, and let
the operator take part if the session allows it.

**Primary task.** Read what the session is doing, and intervene when the
session allows intervention.

**Information hierarchy.** The shape the live layer already uses, and which
is worth keeping: a header that names the session, one line in plain
English, a caption naming the machine, the session surface, and the events
one click away.

**Layout.**

```
+--------------------------------------------------------------------------+
| agent | pi on the status envelope | build-runner | running | 12 min      |
|                                                         [ 3 events ]    |
+--------------------------------------------------------------------------+
| An agent is working through the status envelope on build-runner.        |
| work. running since 09:42.                                              |
+--------------------------------------------------------------------------+
| +----------------------------------------------------------------------+ |
| | you:      check what is on build-runner                              | |
| | agent:    reading the inventory                                       | |
| | output:   4 machines, 1 needs attention                               | |
| | agent:    build-runner is behind your last apply. want me to apply?   | |
| | you:      yes                                                       | |
| +----------------------------------------------------------------------+ |
| [ you can type here ]                                                   |
+--------------------------------------------------------------------------+
```

**Primary action.** The composer, when the session takes messages.

**Secondary actions.** "Show the N events" in the header, which opens the
event list under the surface. Copy the output.

**The distinction that must not blur.** Two different session types share
this screen, and `live.js:18-24` is explicit about the difference:

- An **agent session** takes a message from the operator. It has a composer.
- An **ephemeral terminal** does not. It only shows the commands the agent
  ran, and there is no composer at all.

The screen must make that visible without making the operator learn the
rule. An ephemeral terminal's composer is replaced by a line that says
"This session does not take messages. It ends when the work is done."

**Navigation behaviour.** A full page, not a drawer, so it can be linked to.
Coming from Sessions or from the machine's Access tab. The session survives
a reload while the machine is up.

**Empty state.** Before the session starts: "Starting on web-1". The
surface is blank, not a spinner over the page.

**Loading state.** The header appears first with the state word
"connecting". The surface fills as output arrives.

**Success state.** The state word reads "running" and the elapsed time
counts up.

**Error state.** Each failure is named and has a next step:
- "The machine was stopped. [Start it]"
- "The connection dropped after 12 seconds. [Reconnect]"
- "Stratum is not authorised for this machine. [Reconnect the machine]"

A dropped session keeps the output it had and shows a bar above it. It
never blanks.

**Responsive.** The surface fills the viewport. The composer stays above
the keyboard on a narrow screen.

---

## 12. A browser or device session

**Status: planned.** Same source as screen 11: the prototype's live layer
draws the shape, the backend that would feed it does not exist.

**Purpose.** Show the screen the agent is looking at, and let the operator
take over if they want to.

**Primary task.** See the page, and take control of it if you need to.

**Information hierarchy.**

1. What the session is looking at.
2. That the picture and the agent cannot disagree.
3. The picture itself.
4. The control that hands over the pointer.

**Layout.**

```
+--------------------------------------------------------------------------+
| browser | checkout flow on dev-box | running | 4 min        [ 3 events ]  |
+--------------------------------------------------------------------------+
| The agent is on the checkout page. You can take the pointer at any time.  |
| work. running since 09:41.                                               |
+--------------------------------------------------------------------------+
| +----------------------------------------------------------------------+ |
| |  ( browser picture, 1280 x 800, drawn from the lines the agent reads )  | |
| |                                                                        | |
| |      the element the agent is acting on wears a ring                   | |
| |                                                                        | |
| +----------------------------------------------------------------------+ |
+--------------------------------------------------------------------------+
| [ Take the pointer ]                                     [ Open in a tab ]|
+--------------------------------------------------------------------------+
```

**Primary action.** The picture. It is a picture, not a second browser: it
is drawn from the very lines the agent reads, so the operator and the agent
can never be looking at different pages.

**Secondary actions.** "Take the pointer" (or give it back). "Open in a
tab" where the provider allows it. "Show the N events".

**Devices.** A device session is the same screen with a phone frame instead
of a browser frame. The device is reached through the machine, and it is a
target on the machine's Access tab, not a place in the navigation. This is
deliberate: a separate Devices section would be a section for something
that is, to the operator, one more way to reach a machine they already
have.

**Navigation behaviour.** A full page, linked by URL, reached from Sessions
or from the machine's Access tab.

**Empty state.** "The session has not opened the page yet."

**Loading state.** The header first, then the frame once the page text
arrives.

**Success state.** The picture is live and the header reads "running".

**Error state.**
- "The agent is on a page that no longer exists. [Show the last page]"
- "The page could not be read. [Show the events]"
- "This session lost the machine. [Reconnect]"

**Responsive.** On a narrow screen the browser frame becomes a 360 x 780
device frame, and the toolbar collapses to two buttons. As above, drawn and
not scheduled.

---

## 13. Start a session

**Status: proposal.** Starting a session needs a create endpoint that does
not exist, and the ephemeral option needs the bounded lifetime the contract
table says is missing.

**Purpose.** Start something on a machine: an agent, a terminal, a browser
or a device, and optionally have it clean itself up.

**Primary task.** Say what should run, and for how long.

**Information hierarchy.**

1. What kind of session, in plain words.
2. Where: an existing machine, or a throwaway one.
3. How long it should live, if it is throwaway.
4. A review, because this creates something and costs something.

**Layout.**

```
+--------------------------------------------------------------------------+
| Start a session                                          [Cancel][Start]|
| Something an agent does on a machine, while you watch.                 |
| PROPOSAL - starting a session is not built yet.                         |
+--------------------------------------------------------------------------+
| WHAT                                                                     |
| (o) An agent working on the machine                                      |
| ( ) A terminal you can type into                                         |
| ( ) A browser the agent drives                                           |
| ( ) A device                                                             |
|                                                                          |
| WHERE                                                                    |
| (o) An existing machine    [ web-1 v ]                                   |
| ( ) A throwaway machine, made for this and destroyed with it             |
|                                                                          |
| LIFETIME (throwaway only)                                                |
|  [ 30 minutes (default) ]                                               |
|                                                                          |
+--------------------------------------------------------------------------+
| This starts an agent on web-1. If you pick the throwaway machine,        |
| Stratum creates one, it exists only while the session does, and it is   |
| deleted when the session ends. Anything you save inside it is lost.      |
+--------------------------------------------------------------------------+
```

**Primary action.** "Start", which opens the session screen and stays
there.

**Secondary actions.** Cancel. Change the kind. Change the machine. Change
the lifetime.

**Navigation behaviour.** A three-step path: "1 What, 2 Where, 3 Review".
Leaving loses the form and says so.

**Empty state.** Not applicable. Kind, where and lifetime all have
defaults.

**Loading state.** "Starting" with a progress line, then the session
screen opens.

**Success state.** The session screen, with the countdown visible in the
header for the whole time the session lives.

**Error state.** "The machine could not be reached. [Retry]". "A throwaway
machine could not be created. [Retry]". "The session could not be started
and the throwaway machine was destroyed again." That last one matters: if
the session fails to start, the temporary machine must not be left behind.

**Responsive.** Single column. The lifetime control is a select on a narrow
screen.

**What the backend would need.** A create verb for sessions, the bounded
lifetime the contract table lists as missing, and a way to start an agent
on a machine.

---

## 14. Ephemeral sessions

**Status: planned.** The list of throwaway sessions, and the thing the
brief calls "sandbox management".

**Purpose.** See the sessions that will clean themselves up, how long they
have left, and stop one before it goes.

**Primary task.** Know what is about to disappear.

**Information hierarchy.**

1. The list, each row with its remaining time.
2. A warning for anything about to end.
3. A way to extend or to end it now.

**Layout.**

```
+--------------------------------------------------------------------------+
| Ephemeral sessions                                      [ Start one ]    |
| Sessions that clean themselves up when they end.                        |
| PLANNED - the session list does not exist yet.                           |
+--------------------------------------------------------------------------+
| NAME              MACHINE      ENDS IN       STATE       ACTIONS       |
| ---------------------------------------------------------------------- |
| perf-test         scratch-01   18 m          running     Open  ...     |
| fix-1234          scratch-02   2 h 04 m      running     Open  ...     |
+--------------------------------------------------------------------------+
```

**Primary action.** "Start one", which opens screen 13 with the throwaway
option chosen.

**Secondary actions.** Per row: open, extend by 30 minutes, end it now.

**Navigation behaviour.** A filter on the Sessions screen rather than a
separate screen, because it is the Sessions list with one column changed.
It is drawn separately here because the brief asks for it.

**Empty state.** "No ephemeral sessions. A throwaway machine exists only
while the session that uses it does."

**Loading state.** The table header first, then rows.

**Success state.** After a session ends on its own, the row leaves the list
and the toast says "perf-test ended and its machine was deleted."

**Error state.** "This session could not be cleaned up. Its machine is still
running and still costing money. [Try again]". The row stays in the list
until it is really gone. A stuck session is exactly the case where hiding
it is worst.

**Responsive.** The table becomes cards at 900px, with the countdown on the
first line.
---

## 15. Sets (what the config calls stacks)

**Status: planned.** Reading a set comes from `config show --json` (`data.js:669`); applying one needs `apply` (issue #124).

**Purpose.** A named bundle of machines, apps and settings, applied in one
go. This is the brief's "templates" screen, under the word Stratum already
uses in the UI.

**Primary task.** Apply a whole bundle, or see what a bundle contains before
applying it.

**Information hierarchy.**

1. The list of sets.
2. For the open set: what it contains, in plain words.
3. What applying it would do.
4. The literal config, collapsed, for the advanced reader.

**Layout.**

```
+--------------------------------------------------------------------------+
| Sets                                                                      |
| Named bundles of machines, apps and settings.                            |
+--------------------------------------------------------------------------+
| v example                        3 machines, 5 apps                      |
|    (o) web-1      instabox                                          |
|    ( ) build-1    instabox                                          |
|    ( ) laptop     this computer                                      |
|    apps: pi, magpie, tailscale                                       |
|    [ Apply this set ]                          [ Show the config ]     |
|                                                                          |
| v prod                                                                   |
|    2 machines, 4 apps                                [ Apply this set ]  |
+--------------------------------------------------------------------------+
```

**Primary action.** "Apply this set", which opens a review identical in
shape to the install review (screen 8, step 4).

**Secondary actions.** Expand a set. "Show the config", which reveals the
literal TOML in a read-only block.

**Navigation behaviour.** Sets live under Apps, not in the rail. The brief's
"templates" is the concept; the word on screen is "set", because that is
what the product already calls it and because a stack and a set read
differently to a junior.

**Empty state.** "No sets yet." with the advanced note that a set is a
named bundle you can apply in one go.

**Loading state.** Each set's contents load under the set name.

**Success state.** "Applied. 3 machines match the set." with the same
before-and-after wording as every other apply in the product.

**Error state.** "This set could not be applied. 1 of 3 machines was
changed. [See which]". Partial application is named, never hidden.

**Responsive.** Sets are a list of collapsible blocks at every width. On
mobile the machine list inside a set is truncated to three with a count.

---

## 16. Activity and logs

**Status: planned.** Needs run history and a rollback registry, which the mock contract lists as later (`data.js:683`, issue #129).

**Purpose.** One history of what happened across the estate, and the details
of any single event.

**Primary task.** Find out what happened, and when.

**Information hierarchy.**

1. A filter row: machine, kind of event, time.
2. The event list, newest first.
3. The detail of the selected event, including its log output.

**Layout.**

```
+--------------------------------------------------------------------------+
| Activity                                                    [ Refresh ]   |
| Everything that happened, newest first.                                 |
+--------------------------------------------------------------------------+
| [ All machines v ] [ All events v ] [ Last 24 hours v ]                 |
|                                                                          |
| 09:14   web-1    install    magpie 1.4.0        failed                 |
|         The install failed while setting the gateway key.               |
|                                                                          |
| 09:02   build-1  apply      2 changes applied    ok        [Details]    |
| 08:41   web-1    check      Tailscale            failed                |
| 08:12   laptop   adopt      connected as this computer      ok          |
+--------------------------------------------------------------------------+
```

**Primary action.** Clicking an event opens its detail.

**Secondary actions.** Filter. Refresh. Copy the log. Open the machine the
event is about.

**Navigation behaviour.** The same data as the machine's Activity tab, with
the machine filter preset. An event deep link opens the detail.

**Empty state.** "Nothing has happened yet." with "This will show installs,
applies, failed checks and power changes."

**Loading state.** The filter row renders first; events appear as they
arrive, so a slow query shows the first ten rows instead of a blank page.

**Success state.** Not applicable. This is a read screen.

**Error state.** "The activity history could not be loaded. [Retry]". A
single event whose log is missing shows "the log for this event is not
available" rather than an empty box.

**Responsive.** The filter row wraps to two lines at 900px and becomes a
single "Filter" button at 640px. The detail opens as a full page rather than
a side panel.

**What is not here.** No raw stack traces by default. No internal verb
names. The technical detail is one click away, under "technical detail",
never the default view.

---

## 17. Settings

**Status: planned.** Needs the settings to be readable and writable as data, not as config text (`data.js:669`).

**Purpose.** The things that apply to everything: provider keys, defaults,
and the reference material for advanced users.

**Primary task.** Add a provider key, or change a default.

**Information hierarchy.**

1. Hosting provider keys. One block per provider.
2. Defaults. Size, region, lifetime.
3. Advanced reference. The origin, component and client reference tables,
   collapsed, plus the raw config.

**Layout.**

```
+--------------------------------------------------------------------------+
| Settings                                                                 |
| Things that apply to every machine.                                     |
+--------------------------------------------------------------------------+
| HOSTING PROVIDER KEYS                                                    |
|                                                                          |
|  instabox    key saved       [Use a different key]      [Remove key]   |
|  altare      no key          [Add a key]                               |
|  instabox    key saved       [Use a different key]      [Remove key]   |
|                                                                          |
+--------------------------------------------------------------------------+
| DEFAULTS                                                                 |
|  Machine size      [ small (2 CPU, 4 GB) v ]                             |
|  Region            [ us-iad v ]                                         |
|                                                                          |
+--------------------------------------------------------------------------+
| v Advanced reference                                                     |
|   origins, components and clients, the raw config, and the command line  |
+--------------------------------------------------------------------------+
```

**Primary action.** "Add a key" or "Use a different key".

**Secondary actions.** "Remove key". Change a default. Expand the advanced
reference.

**Navigation behaviour.** A single page with three blocks. Each block is
addressable by anchor so the machines screen can link straight to the key
block.

**Empty state.** A provider with no key says exactly what happens without
it: "Without a key, instabox cannot create machines on your behalf." The
value of a key is never shown after it is entered, and never stored in the
browser.

**Loading state.** The key block shows "checking" while it asks whether a
key is saved, so the page never shows "no key" when it means "not yet
known".

**Success state.** After a key is saved: "instabox key saved." and nothing
else. The key itself is not echoed anywhere.

**Error state.** "That key was refused by instabox. Check it and try again."
The typed value is cleared.

**Responsive.** Single column, 720px max. Each provider is a row that
stacks its name, state and buttons.

---

## 18. Vocabulary

The brief uses words that Stratum does not use. This is the one place the
mapping is recorded. Everywhere else in these documents, the Stratum word
is used.

| Brief says | Stratum says | Why |
| --- | --- | --- |
| Overview | home | The home screen answers "what is the state of my fleet". "Overview" is a tab word, and the only tab that can carry it is the one on a machine. |
| Dashboard | home | Same thing, other word. |
| Marketplace | apps | The brief's word describes the intent; the surface calls it apps. "Marketplace" implies buying and selling, which Stratum does not do. |
| Templates | set | Stratum already calls a named bundle of machines, apps and settings a set. `config/stacks/` is the directory; the word on screen is set. |
| Executions | session | `live.js:8-24` uses session for one stream opened through the machine-scoped MCP server: a browser, a device, a terminal or an agent. |
| Sandbox | ephemeral session | A throwaway machine with a lifetime is a session on a machine that exists only while it does. It is not a second resource type. |
| Host, node, server, instance | machine | The glossary says the word to avoid is host. |
| Hosting provider, vendor, platform | hosting provider | The origin plugin is the provider. |
| Plugin | app | A component is the code. An app is what it does for the operator. |
| Install, sync, configure, package | (not shown) | Internal component kinds. A screen never shows one of these. |

Two words are deliberately left out of the normal journey entirely:

| Word | Where it survives |
| --- | --- |
| origin | The config files, the code, and the advanced reference table on Settings. |
| component | The same. The catalogue in the UI is apps. |

---

## 19. The workflows

The screens are only useful if they connect. These are the nine paths a
person actually walks, drawn screen to screen. Each one starts at a rail
item and ends somewhere that is not a dead end.

### Workflow A. First time setup

```
  Home (empty)
     |  "Create a machine"
     v
  Create a machine  ->  pick provider  ->  name it  ->  Create
     |
     |  provider has no key -> jump to Settings, key block, come back
     v
  Progress: creating, waiting, ready
     |
     v
  Machine page (web-1)
     |
     |  "Add an app"
     v
  Apps  ->  magpie card  ->  App details  ->  "Add to a machine"
     |
     v
  Install: App -> Machine -> Settings -> Review -> Install -> Verify
     |
     v
  Machine page (web-1)  with magpie in the Apps tab
     |
     |  "Open terminal"
     v
  Terminal on web-1
```

Where this can fail, and what happens: the provider refuses the key (jump to
Settings, the form keeps what was typed); the provider is rate-limiting
(wait, the Retry button shows the time); the install fails at the secret
step (the machine page shows what changed and what did not).

### Workflow B. Install a coding agent

```
  Apps  ->  search "pi"  ->  pi card
     |
     v
  App details (what it does, what it needs, where it runs)
     |
     |  "Add to a machine"
     v
  Install step 2: Machine  (compatible machines only, the rest say why)
     |
     v
  Install step 3: Settings  (only what pi needs)
     |
     v
  Install step 4: Review  ("this will ... it will not ...")
     |
     v
  Install progress  ->  Success
     |
     v
  Machine page, Apps tab: pi 1.4.0, running
     |
     |  "Open terminal"
     v
  Terminal on web-1  ->  run pi
```

Note where the complexity went: the user sees the app, the machine, the
settings that matter, and a review. They never see the word "agent" as a
kind, never see a plan, and never have to learn what `apply` means.

### Workflow C. Recover from a failure

```
  Home: "web-1, check failed, Tailscale is not running"
     |
     |  "Look at web-1"
     v
  Machine page, Overview: what is wrong, in one sentence
     |
     |  "Open terminal"
     v
  Terminal on web-1
     |
     |  fix it
     v
  Back to Home: "Retest"
     |
     v
  Home: "web-1 is fine now"
```

The rule this workflow depends on: the failure is named in the first screen
you land on, in a sentence a junior can act on. "Tailscale is not running"
is actionable. "probe failed" is not. The internal word appears only after
the user has decided to look at the technical detail.

### Workflow D. Connect a machine you already have

```
  Machines  ->  "Connect a machine"
     |
     v
  Connect a machine  ->  how to reach it  ->  host, user, port
     |
     |  "Check the connection"
     v
  Result: reached, or a specific failure
     |
     v
  Connect  ->  machine appears in the table
     |
     v
  Machine page (web-1), Access tab
```

### Workflow E. Browse without changing anything

```
  Home  ->  "See all machines"  ->  Machines table
     |
     |  click a machine
     v
  Machine page, Overview (read only)
     |
     |  click an app
     v
  App details (read only)
```

No step of this path changes a machine. That is the test the brief sets for
an information architecture: a person who only wants to look should be able
to look, end to end, without meeting a form.

### Workflow F. Start an execution and watch it

This is the path the brief calls "start an execution". It is the same path
for every kind of session, and the only thing that changes is the first
choice.

```
  Sessions  ->  "Start a session"
     |
     v
  Start a session  ->  what kind  ->  where  ->  lifetime  ->  review
     |
     v
  The session screen, live, with the machine named in the header
     |
     |  the operator types a message, if the session takes messages
     v
  The agent works; the output arrives line by line
     |
     |  "Show the N events"
     v
  The event list under the surface
     |
     v
  The session ends; the screen says so, and stays readable
```

Where this can fail, and what happens: the machine is not reachable (the
session screen opens with the failure named and a "Start it" button); the
session is not allowed to take messages (the composer is replaced with
"This session does not take messages. It ends when the work is done"); the
connection drops (the output that arrived stays, a bar says it dropped, and
the operator can reconnect).

### Workflow G. Run something on a throwaway machine

```
  Sessions  ->  "Start a session"  ->  throwaway machine
     |
     v
  The review says: it exists only while the session does, and anything
  saved inside it is lost
     |
     v
  The session runs, with the countdown in the header
     |
     v
  The session ends; the machine goes with it; the toast says both
```

### Workflow H. Create a sandbox (proposal)

This is the brief's sandbox flow. It is workflow G, and it is drawn here as
a separate box only because the brief lists it separately. It is not a
separate resource and not a separate place in the navigation.

```
  Sessions  ->  "Start a session"  ->  throwaway machine
     |
     v
  Start a session  ->  what for  ->  how long  ->  review
     |
     v
  Terminal, with the countdown visible
     |
     v
  The session ends, the machine is deleted, with a warning before it goes
```

### Workflow I. Read what happened on a machine

```
  Machines  ->  click a machine  ->  Activity tab
     |
     v
  The event list, newest first, with the machine named
     |
     |  click an event
     v
  The event detail, with what it changed and what it did not
```

This path is read only and never touches a machine. It is the path that
turns "something went wrong" into a specific line.

### The backend each screen needs

Every screen that is not marked **shipped** depends on work that does not
exist yet. The list is here so that no planned screen can be mistaken for
a working one.

| Screen | Needs |
| --- | --- |
| 3. Create a machine | A create verb. The mock contract lists `apply, update, delete` as later (`prototypes/web-ui/data.js:681`), and issue #124 resolved that the first version of the human surface is read-only: no create, apply, update, delete, config edit, component install or snapshot. |
| 4. Connect a machine | A connect path that survives a restart. No issue in the tracker covers adopting a machine that already exists; the nearest, #59 (T3 Connect), is deferred. |
| 5. Machine details | Per-component state inside the envelope (`data.js:671`), a state for an origin that did not answer (`data.js:670`), and a last-seen time per machine (`data.js:672`, issue #130). |
| 8. Install an app | The mutating `apply` verb, which issue #124 puts out of scope for v1. Issue #128 drew the review and approval view, but #124's resolution moved that half into the CLI, so the browser does not get it in v1. |
| 9. App configuration | A way to write settings back to a component. Same #124 constraint: no config edit in v1. |
| 10. Sessions | `stratum session list --json`, with kind, machine, origin, who started it and whether it is still running (`data.js:674`). Behind it sits issue #119, the machine-scoped MCP server (`data.js:684`), and issue #131, the local token the listener needs (`data.js:675`). |
| 11. A terminal session | A live event channel (`data.js:675`, issues #126 and #131) and a typed event envelope that carries every stream kind (`data.js:676`). |
| 12. A browser or device session | The same channel, carrying the screen text of a stream instead of output (`data.js:677`). |
| 13. Start a session | A create verb for sessions, and the machine-scoped exec path from issue #119 that the create would drive (`data.js:684`). |
| 14. Ephemeral sessions | A session with a bounded lifetime, so the surface knows when the session will be destroyed (`data.js:678`). |

---

## 20. What is deliberately not a screen

The brief asks to challenge every section, field and button. These were
considered and rejected, with the reason:

| Rejected | Why |
| --- | --- |
| A "Plans" or "Diff" screen | The diff belongs to the action that produced it, next to the button that causes it. A separate screen makes the user go looking for it. |
| A "Components" screen | That is the Apps screen under a different name. One catalogue, one name. |
| A "Clients" screen | Client links are how one thing reaches another. They belong on the machine's Access tab. |
| An "Origins" screen in the rail | Origins are the provider and machine types. They are a provider choice on the create screen, and an advanced reference table on Settings. |
| A separate "Devices" section | A device is a target on a machine, not a place in the navigation. |
| A separate "Sandboxes" section | A throwaway machine is a session with a lifetime. It is a filter on the Sessions list (screen 14), not a second resource and not a second nav item. |
| A "Graph" or "Topology" view | The estate is a list of machines and what is on them. A graph is a debugging tool, not a task. |
| A dashboard of charts | Numbers without a next action are decoration. Home has three numbers, each one a link. |

---

## 21. Open questions for the wireframes

These are not resolved by the drawings. Each one names what would resolve it.

1. **Where does the install flow live today?** The prototype has an "Add"
   button that leads to a drawer, not a wizard. Whether the wizard replaces
   that button or sits behind it is an implementation decision for
   `05-implementation.md`.
2. **Can the machine page be five tabs, or is that too many?** Five tabs
   fits the operator's five questions. If a sixth arrives, the machine page
   needs a different shape. Watch for it after the first real use.
3. **Does the review step need to exist for a single-app install?** It is
   the step that makes the product safe to hand to a junior, so it stays,
   but it must be short enough that nobody skips it.
4. **How much of Activity is worth showing to a junior?** The proposal
   filters it to installs, applies, checks and power. Whether "applies" is
   itself too technical for persona A is untested.
5. **The ephemeral session lifetime default.** Four hours is a guess. It
   should be whatever the common job turns out to need, which is unknown.
6. **Does an ephemeral session need its own warning?** The countdown in the
   header may be enough, or a throwaway machine may need a warning before
   it goes, the way a deletion does. Which one is a decision for the first
   real use of screen 14.
7. **Is a session listable at all, or only linkable?** The mock contract
   asks for `stratum session list --json`. If sessions turn out to be
   reachable only by link, screen 10 becomes a list of recent links rather
   than a live table.

