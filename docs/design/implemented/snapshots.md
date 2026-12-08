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

The origin's declared capabilities are now visible without running
anything: the plan's origin step says whether the origin can snapshot
(`origin fake (snapshots)`), and `status --wide` adds an `origin_caps`
line, so a fleet mixing snapshot-capable and plain origins shows up in one
report.

Verified against a stub origin: `snapshot save` calls `snapshot save
<name>` (and `snapshot save <name> <snap-name>` with a name), `snapshot
list` calls `snapshot list`, an origin without the verb is refused before
anything runs, and an unknown machine is named in the refusal.
