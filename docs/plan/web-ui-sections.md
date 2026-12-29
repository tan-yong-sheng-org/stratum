# The `stratum web` section skeleton

Proposed 2026-12-29, not built. This is part of the `stratum web` plan; the
plan of record is `docs/plan/web-ui.md`.

The four screens in that plan stay the source of truth. This is how the
agreed skeleton lands on them, not a second set of screens: Home and
Sessions are not touched.

| Section | Subsection | From gocker | Lands on | Call | Status |
| --- | --- | --- | --- | --- | --- |
| Apps | the screen itself | Apps, Code | the Apps screen, three views: Apps, Setup, Code | ADAPT | built on this branch |
| Apps | wizard | Apps, the new app flow | the Apps and Machines forms | ADAPT | the proposal flow is built; a guided step wizard is not |
| Apps | update | Apps, the versions tab | a component's version | ADOPT | `internal/apply/update.go` has `RunUpdate`; the page does not surface it |
| Apps | rollback | Apps, the versions tab | - | ADOPT | not built; snapshot restore is deliberately absent |
| Machines | the screen itself | Machine, Servers | the Machines screen | ADAPT | built on this branch |
| Machines | Resources | Machine, Resources | a subsection of Machines | PIVOT | proposed; origin and account usage only |
| Machines | Backups | Machine, Backups | a subsection of Machines | ADAPT | snapshot save and list exist in the CLI; restore does not |
| Machines | Terminal | Machine, Terminal | a subsection of Machines | ADOPT | in flight on this branch, via `internal/session` and the WebSocket route |
| Machines | Security check | Machine, Security check | a subsection of Machines | ADOPT | `stratum doctor` exists in the CLI; there is no page route for it |
| Panel | Settings | Panel, Settings | the config editor | ADOPT | built on this branch |
| Panel | Private access | Panel, Private access | client links | PIVOT | `internal/clientcheck` and `ssh-config` exist in the CLI; there is no page route for them |

## Where the skeleton comes from

The section list is read off gocker (https://github.com/boracomet/gocker), a
self-hosted PaaS panel: Overview, Apps and Code, then a Machine group with
Resources, Servers, Sites, Security check, Firewall, Backups, Logs, Terminal
and Files, then a Panel group with Private access, People and roles, Mail
and alerts, Extensions and Settings. Gocker is a reference implementation
of the stack stratum already runs - one Go binary serving a zero-build
vanilla-JS panel - so its patterns port. Its information architecture does
not, because gocker's pages are about domains, TLS and firewall rules, and
stratum has no such surface. The section names transfer; the pages behind
them do not.

`Call` says what happens to the pattern:

- **ADOPT** - take the pattern as it is. The version and rollback flow,
  Terminal, Security check and Settings are gocker patterns that stratum's
  own verbs already back.
- **ADAPT** - take the pattern, change the shape. The Apps screen and its
  Code view, the wizard, the Machine screen and Backups are the four:
  gocker catalogues 38 apps and schedules offsite backups, stratum installs
  the kinds it has and snapshots a machine.
- **PIVOT** - keep the name, answer a different question. Resources answers
  "is there headroom on this origin or account", where gocker's Resources
  are CPU, memory and disk charts; Private access answers "how does the
  operator's own client reach this host", which is client links and
  `ssh-config`.
- **SKIP** - nothing to take. Sites, Firewall and the VPN mesh have no
  backend verb, a capability or a config field in stratum, which is in "What
  the skeleton leaves out" below. Gocker's Logs, Files, People and roles,
  Mail and alerts and Extensions are not in the skeleton either.

One word does not carry over. Gocker's "app" is a container deployed from a
git repository, and stratum's app is one of the things stratum puts on a
machine. Gocker's catalogue of 38 apps has no counterpart here: installs
come from config.

Gocker ships no journey map, no usability test and no acceptance-criteria
doc, so there is nothing to port from those dimensions: stratum owns them.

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
