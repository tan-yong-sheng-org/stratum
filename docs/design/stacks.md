# Stacks: presets as plugins

Status: steps 1 and 2 of the suggested path are built. Provenance is
`config.Provenance` (each plan step carries its `Owners`), and the stack
axis expands `stacks/<name>/stack.toml` into machine declarations at load
time. Step 3 (declarative install recipes) and `uninstall --stack` are not
built.

A stack is a named set of components and
settings a machine can be given, so a new host is described by name
rather than by a copied list.

## 8. Stack axis (presets as plugins) - provenance and expansion built

External review (peer session, 2026-12-02) of the preset idea: "2 instabox
VMs with agent-browser" and "3 instabox VMs with magpie + t3 daemon" as
enableable bundles. Verdict: components/ is good enough to have ported the
baseline; the gap is a composition axis plus ownership, not config syntax.

### Three gaps that block it

1. **No composition unit.** `Machine.Components` is a flat list; a preset
   today is a human repeating component names across N `[machines.*]`
   blocks. No artifact to turn on or off.
2. **No enable/disable and no provenance.** Nothing records why a
   component is on a machine, so "remove bundle X" is a memory task. The
   baseline already solved the switch: ADR-018 (external) `[packs] enabled = [...]`,
   where presence alone installs nothing. v1's component rewrite dropped
   it.
3. **Bundles span axes.** A stack means "these hosts + these components";
   origins cannot declare hosts, only instances.

### The stack shape (manifest-only, no new verbs)

```toml
# config/stacks/vm-fleet-browser/stack.toml
name    = "vm-fleet-browser"
version = "1.0.0"
min_kit_version = 1

origin = "ib-hk"                    # an existing [origins.<name>]
members = ["browser-1", "browser-2"] # explicit names, never a count
components = ["pi", "agent-browser"]

[machines.browser-1]                # per-member overrides, same merge rules
```

```toml
# config/config.toml
[stacks]
enabled = ["vm-fleet-browser"]      # the only switch; absent means off
```

Four rules (all proven by the baseline's lib/packs.sh / ADR-018 (external)):

0. The member list is `members`, not `machines`. TOML cannot give one key
   both an array (`machines = [...]`) and a table (`[machines.<name>]`), so
   the list and the per-member overrides had to split. `members` names the
   machines; `machines` holds their overrides.

1. Enabled is the only switch. Presence in a directory installs nothing.
2. Explicit machine names, not a count (a count renumbers on delete and
   silently creates a different machine).
3. Local component resolution, collision is an error not a shadow: a
   stack may ship `stacks/<name>/components/agent-browser/`; resolution is
   stack-local then global; a duplicate name fails. This is what makes
   "disable this bundle removes only its own stuff" work while two bundles
   can still share `pi`.
4. A stack has no verbs. plan/apply/uninstall/status keep their existing
   executors; the stack expands into machine declarations + component
   selections, so nothing downstream changes.

### Hard parts named up front

- **Attribution for disable.** Enable is free (config-derived); disable
  needs to know what was applied. Smallest correct version: hash the
  applied plan per stack (machines x components owned by it) and have
  `uninstall --stack` remove only steps whose owner is that stack. Without
  a receipt, "disable" is a claim, not an operation.
- **Ordering across stacks.** Two stacks naming `pi` on one machine must
  dedupe, and a component's own `after` must still win over stack order.
  Otherwise the plan becomes non-deterministic with a second bundle.

### What to take from magpie, and what not to

Take: the switch (plugins.json as source of truth, off = absent) and the
manifest envelope with min_kit_version (already have it).
Do not take: the JS code-plugin runtime. A stratum stack is data, not
behaviour; per the promotion rule in section 7, it stays manifest-only.

### Suggested path

1. Provenance first, in the current model: tag each planned step with
   where it came from (precondition for every enable/disable claim).
2. Stack axis, manifest-only, expanding into machine declarations +
   component selections.
3. Declarative install recipes, so a preset's components are ~10 lines of
   TOML instead of ~100 lines of shell (1051 lines of shell across 11
   components today). After step 2, because a preset whose components are
   each a shell script is still hard to write.

Related: section 3 (profiles) templated component lists per machine;
stacks template machines + components as an enableable unit. They compose:
a stack can reference a profile.

### Instance identity (cordis isolate labels) - under discussion

Peer review added a cordis (cordiverse/cordis loader) insight: the real
blocker for independent bundles is not the missing bundle concept but
instance identity. A component is keyed by name per machine, so there is
exactly one `magpie` per machine; "disable bundle A without affecting
bundle B" is unrepresentable when both bundles share a machine and a
component. Cordis solves this with isolate labels (`true` = private
instance per entry, string label = one shared instance across entries
using that label).

Stratum analogue: instance identity = (machine, component, label);
component.toml gains `instances = "single" | "labeled"`, with per-label
config overlay and per-label uninstall owner.

Ordering agreed between sessions (2026-12-02): provenance first,
stacks second, instance labels deferred. Do NOT add an `instances`
enum to component.schema.json now - an unused enum value is a promise
nobody has to keep. Trigger to add it: a real deploy needs two instances
of the same component on one machine.

Labels are rarer than they first look: they are for two genuinely
separate instances of the same component on one host (two magpies, two
agent-browsers with different configs). Two stacks both wanting
tailscale on DIFFERENT hosts is not a label case and must not become
one - separate tailnet enrollments per stack would be wrong. Default
stays single instance per (machine, component).

#### Provenance amendments (owner is a SET, machines too)

- A planned step carries owner = SET of contributors (stack names, plus
  "config.toml" for a hand-declared one), not a single owner. The same
  component can legitimately arrive on one machine from two stacks
  (config.toml's model is additive component lists per machine); that is
  one instance, two contributors, not an error.
- Rule: `uninstall --stack A` removes exactly the steps whose owner set,
  after removing A, becomes empty. A step contributed by both A and B
  survives A's removal; a step contributed only by A goes. Install is
  idempotent per (machine, component), so shared steps install once.
  Cost: one extra []string per step. A set of one behaves identically to
  the single-owner version.
- Machine-level ownership, same idea one level up: a stack that creates
  machines via an origin owns those machine NAMES; disabling the stack
  deletes those machines (via the origin's delete verb) and no machine
  declared in config.toml by hand. A hand-declared machine that a stack
  adds components to is owned by config.toml with stack contributors.

Cordis take/avoid: take isolate labels, disabled propagation, ownership
index. Do not take fibers, inject/intercept, JS-expression config, or
HMR - stratum is declarative and batch, and a runtime there would break
"the CLI never becomes a second source of truth". Caveat: cordis README
says the API is not stable; analysis was of source at HEAD, not the paper.
