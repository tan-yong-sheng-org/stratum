# What is implemented: origin snapshots

A snapshot is a captured machine image held by the provider. The origin
plugins already implemented the `snapshot` verb, and the schema already
listed it, but nothing in the kit called it: the only way to get a
snapshot id was to run the vendor CLI by hand and paste the id into
`origin_settings.snapshot`. This entry records the verb surface the kit
added on top of the origin plugins.

## Snapshot verbs reach the origin (2026-12-08)

`stratum snapshot save|list --host NAME` dispatches the origin's snapshot
verb the way `start` and `stop` dispatch theirs, and prints the origin's
answer as it wrote it - an id, or the account's snapshot list.

`restore` is absent on purpose: creating a machine from a snapshot stays
declarative through `origin_settings.snapshot`, so the kit keeps one way
to create a machine.

The vendors disagree about what a restore is, and that is the reason.
`sandscale` restores a snapshot into a *new* sandbox, so its restore is
really a second way to create a machine. `altare` restores a snapshot
onto a *running* server, so its restore replaces what is there. One
kit-level verb over those two would mean one thing to the operator and
another to the vendor, so the kit leaves restore to the origin and keeps
create as the single door into a machine.

The origin's declared capabilities are now visible without running
anything: the plan's origin step says whether the origin can snapshot
(`origin fake (snapshots)`), and `status --wide` adds an `origin_caps`
line, so a fleet mixing snapshot-capable and plain origins shows up in one
report.

Verified against a stub origin: `snapshot save` calls `snapshot save
<name>` (and `snapshot save <name> <snap-name>` with a name), `snapshot
list` calls `snapshot list`, an origin without the verb is refused before
anything runs, and an unknown machine is named in the refusal.

## A machine from a snapshot (2026-12-23)

`origin_settings.snapshot` is not a field the kit stores and forgets: the
apply flow merges it into the origin's create call as `--snapshot <id>`
(`internal/apply/machine.go`), and the machine's own setting wins over
the origin instance's, as it does for every other origin setting.

What the shipped origins do with the flag differs, and so does whether
`stratum apply` can reach that origin's create at all: apply needs the
origin to declare `exists`, `exec` and `push` before it creates anything
(`internal/apply/machine.go`).

| Origin | apply can reach its create | The create takes the snapshot |
|---|---|---|
| `instabox` | yes | yes - it becomes the provider's `snapshotId` (`config/origins/instabox/verbs/lifecycle.sh`) |
| `sandscale` | yes | yes - it becomes the provider's `snapshot_id` (`config/origins/sandscale/verbs/lifecycle.sh`) |
| `altare` | no - it declares no `push` verb | no - its create accepts only `--template`, `--location`, `--cpu`, `--memory` and `--disk`, and refuses the rest (`config/origins/altare/origin.sh`) |
| `local`, `ssh` | no - they declare no `create` verb | n/a - no create |

So "create a machine from a snapshot" is true for both origins apply can
create through, and the kit says so rather than pretending otherwise.

Verified by `internal/apply/origin_create_settings_test.go` (the kit hands
the snapshot to the origin's create, and hands over nothing when no
snapshot is asked for) and by the create tests in
`internal/plugin/origin_script_test.go` (the `instabox` create body
carries `snapshotId` to the provider, and carries none when no snapshot
is asked for). The `sandscale` half is pinned by
`TestSandscaleCreateSendsTheSnapshotID` in
`internal/plugin/origin_script_sandscale_test.go`.
