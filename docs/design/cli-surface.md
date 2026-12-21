# The stratum CLI

One binary, verbs that mutate.

Raised as: "should stratum become a magpie-style single CLI that manages all
the things?" Yes for the shape, no for the size. One binary, one
subcommand per file, declarative config, a dry-run on every mutating verb -
but not magpie's scale. stratum's surface stays small because the fleet
config is small, and a verb is added only when a real deploy needs it.

`stratum help` prints the shipped surface. The usage text is a separate
hard-coded string in `cmd/stratum/main.go`, not generated from the
dispatcher; `cmd/stratum/usage_test.go` checks it against the dispatcher, so
it cannot drift without the test failing.

## What v2 should do

Grow the CLI along the same axes the config already has, one verb at a time,
each backed by the dry-run `plan` output. One proposal is still open:

| Verb | Backed by | Mutates? |
|---|---|---|
| `uninstall --host <m> [--component]` | component `uninstall.sh` | yes |

`delete` covers the machine today and takes `--uninstall-first` or
`--uninstall-only`; a standalone `uninstall` would remove a component
without touching the machine.

Rules carried over from magpie's shape:

- One binary, one subcommand per file under `cmd/stratum/` (or
  `internal/cli/` once the file count justifies it).
- Config stays declarative files (`config.toml` + `auth.json`); the CLI
  never becomes a second source of truth. `doctor` and `status` read,
  they do not write.
- Every mutating verb prints the plan steps it will run first and takes
  `--dry-run` (which is just `plan`).
- Secrets never appear in argv or output; the existing staged-file
  contract already enforces this - the CLI must not add a code path that
  bypasses it.

## Snapshot restore stays declarative

`snapshot save` captures a prepared machine through the origin's snapshot
verb and prints the origin's answer (the id to put in
`origin_settings.snapshot`); `snapshot list` lists the account's snapshots.

There is deliberately no `snapshot restore`: creating a machine from a
snapshot stays a declarative field, so the kit grows no second way to
create a machine. The origin's declared capabilities show up in `plan` (the
origin step says whether it can snapshot) and in `status --wide` (an
`origin_caps` line).
