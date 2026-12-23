# Component update path

Status: built. `stratum update` upgrades a component in place through the
component's own `update.sh`. The shipped decision and the script contract
live in `internal/apply/update.go` and
`config/schema/component.schema.json`; seven components ship an
`update.sh`.

What the design decided, and why it is still worth writing down:

- The kit does not reimplement upgrade logic. Each `update.sh` delegates to
  the vendor's own updater, or re-runs the component's own idempotent
  installer, and decides for itself whether there is anything to do, so
  stratum carries no version table. Three of the seven (`codex`,
  `herdr-core`, `t3-transport`) re-run `install.sh`; the other four call
  the vendor updater.
- `update.sh` runs only when the component is already present (its probe
  passes), and the probe runs again afterwards. A probe failure after a
  successful update is the real failure signal.
- A component with no `probe` is not updatable: the kit cannot tell that it
  is installed, so `stratum update` fails on it with `component <name> has
  no probe`. `pi-packages` ships without one, so `stratum update` fails on
  it.
- `update` is one optional manifest field. It is allowed for `install`,
  `agent` and `package` components and forbidden for `configure` and
  `sync`, whose "update" is re-running `install.sh`.
- `pi` and `pi-packages` are two components sharing one binary, so their
  update scopes have to stay disjoint: `pi` runs `pi update --self`, and
  the `pi-packages` script runs `pi update --extension` against the
  package source the kit passes in `STRATUM_COMPONENT_SOURCE`. The plural
  `pi update --extensions` would update every package on the host.

The one open half - recording which version a component is at, so a dry run
can report "0.1.5538 -> latest" instead of "magpie: would update" - moved to
[open-questions.md](open-questions.md).
