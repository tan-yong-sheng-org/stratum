# Component update path

Design proposal, not built. Give components an upgrade path so `stratum` can
move a host from "installed at X" to "installed at Y", which `apply` cannot do
today.

> **Historical (2026-12-26).** The `pi-packages` component was removed from the
> kit at the owner's request, so the `pi-packages` rows below describe a
> component that no longer ships. The `update` path itself was built; see
> `docs/design/implemented/components.md`.

## The gap

`install.sh` is written to skip when the component is already present:

```bash
if ! command -v magpie >/dev/null 2>&1; then
  ... install ...
else
  echo "[OK] magpie already installed: $(magpie --version ...)"
fi
```

That is correct for install - it is idempotent and must not clobber a magpie
the operator installed themselves - but it means re-running `stratum apply`
never upgrades anything. There is no path from "installed at X" to "installed
at Y".

## Upstream already has the verb

Checked on this machine (2026-12-04):

| Component | Update verb | Scope |
|---|---|---|
| magpie | `magpie update` | magpie only |
| t3 | `t3 update` | t3 + its background service |
| pi | `pi update --self` | pi binary only |
| pi-packages | `pi update --extension <source>` | one package |
| tailscale | `tailscale update` | tailscale only |

So an `update.sh` per component is a thin wrapper: call the vendor's own
updater, then let the component's `probe` verify the result. The kit does not
reimplement upgrade logic.

### The pi scope trap

`pi update` defaults to `--self`. `pi update --extensions` (plural) updates
EVERY package in `~/.pi/agent/settings.json`, including ones the operator
installed by hand and ones stratum does not manage. The scoped verb is
`--extension <source>`, which updates one package.

`pi-packages` already passes its source as `STRATUM_COMPONENT_SOURCE`, so
precise targeting costs nothing - the same channel install and uninstall
already use:

```bash
pi update --extension "$STRATUM_COMPONENT_SOURCE"
```

`pi` and `pi-packages` are two components sharing one binary with disjoint
update scopes. That is a clean split, not a conflict: each component owns its
own upgrade path and neither knows about the other.

## Proposed config change

### Manifest: one optional field

`component.toml` gains `update`, a sibling of `install` / `uninstall`:

```toml
name = "magpie"
kind = "install"
runtime = "bare"
install = "install.sh"
uninstall = "uninstall.sh"
update = "update.sh"        # optional; absent = no upgrade path
install_version = "latest"
```

Schema: add `"update": {"type": "string"}` to `component.schema.json`
properties. No kind requires it.

Which kinds allow it:

| Kind | `update` | Reason |
|---|---|---|
| install | yes | magpie, t3, tailscale, agent-browser |
| agent | yes | pi |
| package | yes | pi-packages |
| configure | no | install.sh IS the converge; re-running it is the update |
| sync | no | install.sh re-syncs from source; the source is the truth, not a version |

`configure` and `sync` are excluded on purpose: their "update" is already
"re-run install.sh", which `apply` does. Giving them an `update.sh` would be a
second name for the same thing.

### Script contract

`update.sh` receives the same inputs as `install.sh`:

- `$1` = `install_version` (e.g. `latest`)
- `STRATUM_COMPONENT_*` env from merged `[config]`
- `STRATUM_COMPONENT_SOURCE` for `kind = "package"`
- `STRATUM_SECRETS_DIR` when the component has secret bindings

Semantics:

1. `update.sh` runs ONLY when the component is already present (its `probe`
   passes). It does not install from scratch; install stays the "not there
   yet" path.
2. It upgrades in place and exits non-zero on failure.
3. After it runs, the component's `probe` runs again. A probe failure after a
   successful update is the real failure signal - much better than "the script
   exited 0".

### CLI: a new verb, not a flag

```
stratum update [dir] [--host NAME] [--component NAME] [--dry-run]
```

A separate verb, not `apply --update`, because the intents differ: apply means
"make it match the config", update means "make it newer than it is". They
share ordering (`OrderComponents`), preflight, and origin handling, but update
filters to components that declare `update` and skips the rest.

`--dry-run` prints which components would be updated, without touching the
host - the same shape as `apply --dry-run`.

### Plan surface

`stratum plan` does NOT gain an update action. Update is a different intent
with a different trigger (operator asks for it), so it gets its own verb and
its own dry-run. `stratum update --dry-run` is the "what would change" view.

## Version tracking: the open question

Nothing records WHICH version a component is at. The `probe` reports "is it
working" (exit code), not "which version". `status --live` prints the probe
command but discards its output.

For v1 this is acceptable: the vendor update verbs are idempotent and
self-limiting - `magpie update` checks for updates itself, `t3 update`
downloads a newer one, `pi update --self` updates. `update.sh` can just call
the verb and let it decide. Correctness does not need version tracking.

What version tracking buys is REPORTING: `stratum update --dry-run` saying
"magpie 0.1.5538 -> latest" instead of "magpie: would update". That is worth
having, but it changes the shape of the code, so it is a follow-up, not v1.

Two candidate designs, to settle before implementing the reporting half:

1. **`version_probe` field** - a second probe whose stdout IS the version.
   `status --live` prints it, `update --dry-run` compares it to upstream.
   Cost: every component needs a second command, and parsing vendor version
   strings is fragile.
2. **State file at install/update time** - `update.sh` (or the kit after it)
   writes `~/.stratum/state/<component>.json` with the version it just
   installed. Cost: a new on-host artifact to create, own, and tear down;
   overlaps with the receipt mechanism sync components already use.

Recommendation: defer both. Ship v1 with no version reporting, then decide
based on whether "would update" (no version) is actually annoying in practice.

## What v1 ships

1. `component.schema.json`: `update` property; allowed for install/agent/
   package, forbidden for configure/sync.
2. `config.Component.Update` field + validation.
3. `update.sh` for `magpie`, `t3`, `pi`, `pi-packages` (the four with a clean
   vendor verb). tailscale and agent-browser deferred: tailscale's update path
   depends on how it was installed (apt vs. script), and agent-browser is
   container-based where update means re-pull, a different mechanism.
4. `stratum update [dir] [--host NAME] [--component NAME] [--dry-run]`.
5. Docs: `config/README.md` field reference + component table.

## Non-goals

- Version reporting / "X -> Y" in dry-run (follow-up, see above).
- Updating configure or sync components (re-run install.sh is the update).
- tailscale, agent-browser (deferred, different mechanisms).
- Kit self-update (stratum updating itself) - separate item, separate trigger.
