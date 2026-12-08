# ADR-003: Lock applied state per machine and component

## Status

Accepted - implemented in `8529e4b` (lockfile package, apply integration,
drift reporting in `status`).

## Context

`apply` currently reconciles desired config to a host, but there is no durable record of what was actually applied. That makes drift detection, cheap planning, and safe updates harder than they need to be.

## Decision

Write a per-machine lockfile on successful apply, recording at least:

- machine name
- plugin / component key
- axis
- source
- manifest version
- config hash
- applied timestamp
- kit version

`status` should distinguish config drift from reality drift.

## Implementation

The lockfile lives at `<config-dir>/locks/<machine>.toml`. It is state
about the fleet, not plugin code, so it stays with the fleet config
rather than in the plugin home (see ADR-002).

```
version = 1
machine = "build-runner"
origin = "work"
kit_version = 1
updated_at = "2026-12-05T12:36:27Z"

[components.pi]
component = "pi"
kind = "agent"
axis = "components"
version = "latest"
config_hash = "e3b0c442..."
code_hash = "9f2a1c7e..."
applied_at = "2026-12-05T12:34:23Z"
```

The config hash covers the component's MERGED configuration: the manifest's
`[config]`, the component's own `config.toml` overlay and the machine's
per-machine overrides, because that is what the install script actually
saw. A secret value is deliberately NOT part of the hash. A rotated secret
must not read as config drift, and a secret must never reach a file.

`status` compares the lockfile against the current config and reports
four kinds of drift:

| Kind | Meaning |
|---|---|
| `config` | the config changed; a re-apply would change the host |
| `unrecorded` | the config asks for something never applied |
| `stale` | it was applied, but the config no longer asks for it |
| `behind` | the config is unchanged, but the kit ships newer code for it |

The `code_hash` is the digest of the kit's own code for the component:
its declared version plus the content of the scripts the kit runs
(`install.sh`, `uninstall.sh`, `update.sh`, `restart.sh`). The config
hash says what the component was TOLD to do; the code hash says what the
kit DOES. A kit release that fixes a component's install script changes
no config, so without the code hash every host reads "unchanged" and the
fix never reaches anyone.

An empty code hash is "unknown", and unknown never reads as unchanged:
a missing code hash on either side means the digest is not compared, so
the component is re-applied rather than wrongly skipped.

The comparison is config-side only and never touches the machine, so it
is safe in a plain `status`. Reality drift still needs the live probe
that `status --live` does. The two are deliberately separate: "you edited
the config" and "something changed the host behind your back" are
different problems with different fixes.

The lockfile is written as soon as the components finish, BEFORE the
clients link. A client link is a separate concern from what is on the
host, so a failed link must not deny that the components installed. A
component failure returns before that point, so the lockfile never claims
a component that did not install.

The write is atomic (temp file, then rename): a crashed apply cannot
leave a half-written lockfile that reads as "something was applied".

`delete --uninstall-only` empties the lockfile but keeps the file (the
machine still exists). `delete` removes it (the machine does not).

To keep one implementation of the merge, `componentConfig` moved to the
config package as `Doc.ComponentConfig`. The installer, the plan and the
drift check all need the same merged result, and only one implementation
can stop them from disagreeing.

## Consequences

- `plan` can get cheaper and more accurate.
- `status` can tell "config changed" apart from "host drifted".
- Updates and repairs have a concrete baseline.

