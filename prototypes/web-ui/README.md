# stratum surface prototype (throwaway)

A mockup of the read-only local web surface that stratum is expected to grow.
It exists to make the **UI/UX logic** legible and arguable, not to work.

- Nothing here is wired to the Go code. There is no backend, no fetch, no server.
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
| top nav | `fleet` `inventory` `doctor` `config` `diff` |
| `live probes` chip | toggle live vs cached (mocked, see issue 130) |
| click a machine | open the detail drawer, or select the row (console variant) |

State lives in the URL: `?variant=board|console|topology` and `?screen=fleet|inventory|doctor|config|diff`.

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

`diff` is rendered but marked `soon`, so the shape can be argued about before
the backend can support it.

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
- The mutating half is not, and is not being asked for.

The `ENVELOPE` panel next to it prints the actual JSON the current screen
rendered, so the contract claim can be checked against what was drawn.

## Decisions this implements

| Issue | Decision | Where it shows |
| --- | --- | --- |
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

## Keyboard

`1` `2` `3` switch variants. `Esc` clears the selected machine.

## Branch policy

This lives on the `prototype/web-ui` branch and is **never merged into
`main`**. It is a primary source for the arguments above, not a step toward
shipped code. The validated decisions belong in the real code and in the
issues, not here.

Nothing in this directory is imported by the Go build, and the Go build does
not know it exists.
