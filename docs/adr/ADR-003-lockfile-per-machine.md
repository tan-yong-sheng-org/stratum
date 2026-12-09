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
install_code_hash = "9f2a1c7e..."
update_code_hash = "4b8d0e21..."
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

The code hashes are the digests of the kit's own code for the component,
split by the command that runs it: `install_code_hash` covers what
`stratum apply` runs, `update_code_hash` covers what `stratum update`
runs. The config hash says what the component was TOLD to do; the code
hashes say what the kit DOES. A kit release that fixes a component's
install script changes no config, so without the code hashes every host
reads "unchanged" and the fix never reaches anyone.

The two digests are separate because the commands are separate. A kit
release that fixes a component's `update.sh` does not change its
`install.sh`, and re-running the install would install the component
again rather than upgrade it. One digest over both scripts could not say
which command an operator has to run.

Each digest covers the DECLARED script path - the name the manifest
gives - not a fixed file name, because that is the file the kit runs. It
also covers the helper files beside the script, because a script that
calls them runs whatever they now say. The helpers are the files in the
declared script's own directory, so a manifest that names
`scripts/setup.sh` also covers `scripts/lib.sh`. The scripts of the other
command are left out: the kit pushes the whole component directory to the
host every time it runs any of that component's scripts, so a change to
one of them cannot leave a stale copy behind - but it also cannot be
carried by this command.

Both digests cover the component's DECLARED version. The version says
which component is installed, and both commands act on that same
component, so a version bump belongs to both sides.

The install digest also covers the container RECIPE - the image, the
command, the volumes, the ports and the environment - for a component
that runs as a container. All of them change what apply runs, and none
of them are in the merged config, so hashing only the image would let a
changed command or a changed mount read as unchanged.

An empty code hash is "unknown", and unknown never reads as unchanged:
a missing code hash on either side means the digest is not compared, so
the component is re-applied rather than wrongly skipped. A component with
no update script has no `update_code_hash`: there is nothing for
`stratum update` to run, so nothing for it to be behind on.

The two digests advance separately, because the two commands run
separately. `stratum apply` records the install digest it ran, and it
does NOT advance the update digest: apply did not run the update script,
so recording the current update digest would claim the host runs update
code it never ran. `stratum update` advances the update digest, and only
when the update script actually ran - a component the probe gate skipped
did not run any update code, so its digest stays where it was.

A FIRST apply is the one exception. There is no prior update digest to
carry over, and a component that was never applied is installed fresh, so
the host runs the kit's current code - the current update digest is the
honest one to record. Every later apply carries the prior digest over
instead.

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

A lockfile carries a format version. A reader that does not recognise the
version cannot know what the records MEAN, so it does not read them as
ordinary records: `load` returns an `UnknownVersionError` and the caller
fails closed rather than reporting a fleet as up to date when it has no
idea what the fleet runs. The file is left alone, so a newer kit can still
read it. The one exception is `delete --uninstall-only`: the components
are already uninstalled there, so the records are stale either way, and
the file is removed instead of failing a run whose work succeeded.

A host the origin has just created is the second exception. A newly
created host is empty by definition, so a lockfile this kit cannot read
has no usable record to keep; the fresh lockfile replaces it so the new
host can be applied to, instead of leaving it unapplyable. The replaced
file is the one the newer kit wrote, so a newer kit that comes back to
this host reads a lockfile this kit wrote rather than its own.

To keep one implementation of the merge, `componentConfig` moved to the
config package as `Doc.ComponentConfig`. The installer, the plan and the
drift check all need the same merged result, and only one implementation
can stop them from disagreeing.

## Consequences

- `plan` can get cheaper and more accurate.
- `status` can tell "config changed" apart from "host drifted".
- Updates and repairs have a concrete baseline.

