# The `stratum web` section skeleton

Proposed 2026-12-29, not built. This is part of the `stratum web` plan; the
plan of record is `docs/plan/web-ui.md`.

The four screens in that plan stay the source of truth. This is how the
agreed skeleton lands on them, not a second set of screens: Home and
Sessions are not touched.

| Section | Subsection | Lands on | Status |
| --- | --- | --- | --- |
| Apps | the screen itself | the Apps screen, three views: Apps, Setup, Code | built on this branch |
| Apps | wizard | the Apps and Machines forms | the proposal flow is built; a guided step wizard is not |
| Apps | update | a component's version | `internal/apply/update.go` has `RunUpdate`; the page does not surface it |
| Apps | rollback | - | not built; snapshot restore is deliberately absent |
| Machines | the screen itself | the Machines screen | built on this branch |
| Machines | Resources | a subsection of Machines | proposed; origin and account usage only |
| Machines | Backups | a subsection of Machines | snapshot save and list exist in the CLI; restore does not |
| Machines | Terminal | a subsection of Machines | in flight on this branch, via `internal/session` and the WebSocket route |
| Machines | Security check | a subsection of Machines | `stratum doctor` exists in the CLI; there is no page route for it |
| Panel | Settings | the config editor | built on this branch |
| Panel | Private access | client links | `internal/clientcheck` and `ssh-config` exist in the CLI; there is no page route for them |

The two forms on the Apps and Machines screens are a proposal flow, not a
wizard. Each asks the server for the text it would write, shows the line
diff and the CLI command, and saves through `POST /api/config/save`. A
guided wizard is a different thing: it asks its questions in a fixed order
and composes the text from the answers, and none of that is built.

## What the skeleton leaves out

Sites, Firewall and the VPN mesh are not part of this. None of the three
has a backend verb, a capability or a config field: stratum has no DNS or
ACME surface, no host network control, and no user or role model to hang a
VPN mesh on. The capability matrix records "access control beyond the
vendor's" as unsupported. Adding any of the three is a product decision
about turning stratum into a PaaS, not a section on a page, and each one
would need new origin verbs and a public-exposure boundary before it could
be drawn at all.

## Resources is origin and account usage

Resources answers one question: is there headroom on this origin or this
account? It does not answer "is this machine idle", and the section is not
named as if it did. The numbers come from the `usage` verb's JSON, the same
path the create preflight already reads: `internal/apply/quota.go` parses
`machines`, `snapshots`, `storedBytes` and `allocatedDiskGiB` against the
limits `maxMachines`, `maxSnapshots`, `maxStoredGiB` and `maxRunning`. The
page shows the counts against the limits, so the operator can see where a
new machine would fit on this origin and which other origin or account to
move to when this one is full. That is the question this section answers;
the idle half of it is the note below.

Only instabox declares the `usage` verb. The other origins have no usage
call, so their Resources subsection says "not reported" and never zero: a
zero would read as "this account is empty" when the truth is "nobody asked".
A usage call that fails is a warning with the command to retry, the same
way the create preflight treats it, because a quota that cannot be read is
not a refusal.

The MCP side of the same question belongs to `docs/plan/cli-mcp.md` or to a
follow-up. The `list_machines` tool in `internal/mcp/tools.go` returns the
name, the origin, the address and the verbs; it carries no usage today.

## Out of scope: per-machine telemetry

Per-machine telemetry - CPU, memory, disk, and an idle signal per machine -
is out of scope for this section, and nothing in the kit produces it. The
`info` verb returns the vendor's raw body
(`config/origins/instabox/verbs/lifecycle.sh`), and no CPU, memory or disk
field is parsed or normalized anywhere in Go, so there is nothing stable to
draw a meter from. Instabox declares a `metrics` capability, but no Go code
reads it: it is a label in the schema, not a feature. The `local` and `ssh`
origins have no vendor API at all, so any per-machine number would exist
for one origin and be missing for the rest. Stratum does have an idle
notion today, but it is not a measurement: the MACHINE scope in
`internal/cooldown` means one sandbox is asleep or idle. A real per-machine
idle signal is a separate proposal, and it needs three things this section
does not have - a normalized verb every origin can answer the same way, a
staleness model that says how old a reading may be, and a polling design
that does not turn the web surface into a monitoring daemon.
