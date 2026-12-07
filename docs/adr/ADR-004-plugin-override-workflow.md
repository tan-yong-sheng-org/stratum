# ADR-004: Eject/reset plugin overrides instead of in-place mutation

## Status

Accepted - implemented for `eject`, `diff` and `reset`. `new`, `validate`
and `source` are deferred; see "Deferred verbs" below.

## Context

OpenCLI-style local overrides are useful, but silently mutating bundled plugins makes upgrades and debugging painful. Stratum needs a safer workflow for user-owned plugin variants.

The kit directory holds the built-in plugins (ADR-002). The user plugin home
holds user-authored ones, registered as `user/<key>`. A user plugin shadows
a built-in only when the config names it explicitly with the `user/` prefix,
so a user edit can never silently change what a machine gets.

## Decision

Support explicit plugin maintenance verbs:

- `plugin eject`
- `plugin new`
- `plugin diff`
- `plugin validate`
- `plugin reset`
- `plugin source`

Overrides are whole-bundle copies under the user plugin home, not file overlays.

### Eject

`stratum plugin eject <axis>/<name> [key]` copies the built-in plugin into
the user plugin home as `user/<key>` (default: the built-in's own name).

- The copy is a whole bundle: every file the built-in has.
- The manifest's `name` field is rewritten to the key, so the manifest and
  the directory agree. This is the one edit the copy makes.
- The built-in is not touched. Both continue to exist; only a config that
  says `user/<key>` uses the copy.
- Ejecting a plugin that is already ejected fails, rather than overwriting
  the user's work. `plugin reset` is the way to start over.

### Diff

`stratum plugin diff <axis>/<name>` compares an ejected plugin with the
built-in it came from, file by file. It reads only; it changes nothing.

- A plugin that is not ejected reports that and exits 0. Nothing to compare
  is not an error.
- The comparison is against the built-in of the same name, which is the
  only sensible origin for a copy made by eject.

### Reset

`stratum plugin reset <axis>/<name>` deletes an ejected plugin, so the
built-in takes over again.

- It deletes only the user's copy. The built-in is untouched.
- The config is not edited. A config that still says `user/<key>` then
  names a plugin that is gone, and `config validate` says so.

### Deferred verbs

- `plugin new` creates a plugin from a template. It has no caller yet and
  no agreed template set; adding it would be scaffolding.
- `plugin validate` duplicates `config validate`, which already validates
  user plugin manifests. Kept out until there is a case where the user
  plugin home holds something the config does not reference.
- `plugin source` would manage the `source/` plugin layer. That layer
  exists in the loader but nothing writes it yet, so a verb over it would
  have nothing to act on.

## Consequences

- Local customization is visible and reversible.
- `doctor` can warn when a user shadow hides a built-in.
- Repair workflows can be bounded to local plugin copies.
- A user plugin shadows a built-in only when the config says so, so an
  ejected plugin that nothing references changes nothing.
