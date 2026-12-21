# Stacks: presets as plugins

A stack is a named set of components and settings a machine can be given, so
a new host is described by name rather than by a copied list.

Status: expansion and provenance are built. `config.Provenance` gives each
plan step its owners, and the stack axis expands `stacks/<name>/stack.toml`
into ordinary machine declarations at load time. Declarative install
recipes and `uninstall --stack` are not built.

## Why a stack axis at all

External review (peer session, 2026-12-02) of the preset idea: "2 instabox
VMs with agent-browser" and "3 instabox VMs with magpie + t3 daemon" as
enableable bundles. Verdict: components/ is good enough to have ported the
baseline; the gap is a composition axis plus ownership, not config syntax.

Three gaps blocked it:

1. **No composition unit.** `Machine.Components` is a flat list; a preset
   today is a human repeating component names across N `[machines.*]`
   blocks. No artifact to turn on or off.
2. **No enable/disable and no provenance.** Nothing recorded why a
   component is on a machine, so "remove bundle X" was a memory task.
3. **Bundles span axes.** A stack means "these hosts + these components";
   origins cannot declare hosts, only instances.

## The five rules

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
   selections, so nothing downstream changes. A stratum stack is data, not
   behaviour, so the kit gains no plugin runtime.

The manifest shape lives in `config/schema/stack.schema.json`, not here.

Not built: declarative install recipes, and `uninstall --stack`. Removing a
stack needs a receipt - which steps the stack actually applied - so
"disable this bundle removes only its own stuff" cannot be a claim until
the kit can prove what it applied.
