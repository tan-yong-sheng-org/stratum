# What is implemented: component declarations

What a component declares: the capabilities it brings, and the paths it
writes per target agent.

## Component capabilities (2026-12)

ADR-013: a component can say what it brings. The manifest carries a
top-level `capabilities` array, free-form like the agent contract's
capabilities (ADR-009):

```toml
name = "agent-device"
kind = "install"
capabilities = ["device"]
```

`config/schema/component.schema.json` holds the property, because the
manifest schema is `additionalProperties: false` and a new key needs
one.

Validation in `internal/config/validate_component.go` checks only what a
free-form set can get wrong: a name that is empty after trimming, and
two names that differ only in case. The kit carries an unknown name
through unchanged, so a plugin can add a capability without a kit
change.

The report is its own field. `internal/config/componentcapabilities.go`
resolves, per machine, which components offer which capability, and
`internal/status` prints them as `component_caps`
(`device:agent-device`) next to the agent `capabilities` line; the
report JSON carries `component_capabilities`. The agent field is
unchanged and still means only what the machine's agents can be asked to
do.

## Sync paths per target agent (2026-12)

A sync component that reaches several agents gives each agent its own
destination, receipt and backup. Before this change only `destination`
could name a target field, so a wildcard component shared one receipt
across the agents: the first uninstall deleted the receipt and the
other agents' files were left behind with nothing naming them.

`receipt` and `backup` now resolve `{target.<field>}` the same way
`destination` does, and the fields come from the agent contract
(`config_dir`, `config_path`, `dotfiles_dir`, `extensions_dir`,
`route`, `route_probe`, `skills_dir`). The kit resolves them per target
before it builds the remote script's environment, so the script that
writes to the destination also writes to that agent's receipt.

An agent that cannot host the component is skipped, not failed. With
`targets = "*"`, an agent whose contract does not declare a directory
the component needs (a skill bundle that needs `skills_dir`, for
instance) is skipped with a line naming the missing field, and the
component still lands in the agents that can host it. A *named* target
that cannot host the component is an error: the operator asked for the
files to land there. A field name outside the agent contract is a typo
and stays an error for a wildcard target too, because skipping it would
hide the mistake.

Uninstall mirrors the rule: an agent that was never synced into has
nothing to remove, so it is skipped instead of failing.

The uninstall script expands a leading `~` at run time, the same way the
apply script does. It used to expand it in Go and then quote the result,
which turned `~/.pi/agent` into a literal `$HOME/...` string that could
never match the receipt the apply script had written.

None of the three paths may name `{target.config_path}`, the agent's own
configuration file. The destination is a directory, so naming the file
would have the sync treat it as a directory. The receipt is a file the
kit owns: the copy overwrites it with the list of files it wrote, and
the uninstall deletes it, so a receipt on the agent's configuration file
would take that file with it. The backup is a directory the copy fills
with the operator's displaced files, and it could not be created on a
file. The refusal happens at validation time as well as at apply time,
because the advice has to be followable: the operator is pointed at
`config_dir` instead. A sync with no target agent uses its paths
literally, so a path that happens to be named `{target.config_path}` is
accepted there.

Files: `internal/apply/sync.go` (path resolution, the skip rule, the
environment), `internal/apply/sync_uninstall.go` (the per-target
uninstall and the `~` expansion), `internal/config/validate_component.go`
(the validation-time refusal).

Verified: `internal/apply/sync_test.go` and `internal/apply/sync_uninstall_test.go`
drive the kit against a fake origin with two agents on one machine - one
that declares a skills directory, one that does not - and check that the
first agent gets the bundle, the second is skipped, and that each
agent's uninstall removes only its own files.
