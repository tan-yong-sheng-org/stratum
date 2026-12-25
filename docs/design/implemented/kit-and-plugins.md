# What is implemented: kit and plugin management

The kit is the built-in plugin bundle (origins, components, clients,
schemas) a config directory carries. It can drift from its source when a
config dir is edited in place, and an operator may want to edit a plugin
without forking the project. These entries record the verbs that cover
both.

## kit budget: a token budget for shipped plugin files (2026-12-15)

- **`stratum kit budget [dir]`** (`internal/kit/budget.go`). Every file the
  kit ships - the plugin directories under `origins/`, `components/` and
  `clients/`, plus everything under `schema/` - is measured against a
  token budget: **5000 tokens** (20000 bytes) is the limit, **4000 tokens**
  (16000 bytes) is the warning line, and bytes convert to tokens at 4
  bytes per token, rounded up. A file over the limit fails the command and
  names the file; a file over the warning line is reported but does not
  fail. The shipped set is the plugin directories, not the loose files
  that sit directly in an axis directory: the kit copies plugin
  directories, so a loose `config/origins/README.md` never reaches a host
  and is not measured.

  There is one exemption inside the measured set: **generated Python
  bytecode** (`.pyc`/`.pyo`) is not measured. Python writes a compiled
  copy of every module it imports next to the module, and a `__pycache__`
  directory is skipped whole; a loose `.pyc` is caught by its suffix. Such
  a file is build output rather than source - it is regenerated on the
  host, and its size is an accident of the Python version that ran last.
  Every other shipped file is measured.

- **The gate is enforced in CI-by-test, not by a human reading a number.**
  `TestShippedPluginFilesStayWithinBudget` measures this repo's own
  `config/` directory and fails when any shipped file is over the limit.
  That test is the gate: a file that grows past 5000 tokens cannot be
  merged, and the fix is to **split the file into a sibling module, not to
  trim it**. Trimming trades away behaviour to buy headroom; splitting
  keeps it. `config/components/agent-context/` is the worked example:
  `agent_context.py` was split into `agent_context.py`,
  `agent_context_lib.py`, `agent_context_io.py` and `agent_context_block.py`,
  and the kit copies them together because the axis copy is recursive.

- **Why the budget is on the shipped set and not on every file.** The
  budget exists because a plugin file is read into an agent's context
  window. A file that is never installed on a host costs nothing. The
  repository also runs a separate file-size gate over *changed* files at
  5000 tokens; this gate covers the whole shipped set, so a file that was
  already over the limit cannot hide there.

## kit status / kit sync, plugin eject/diff/reset, capabilities in status (2026-12-05)

Three additions landed in one session, all verified live:

- **`stratum kit status` / `stratum kit sync`** (`internal/kit`). The kit
  (built-in plugins + schemas) can drift from its source when a config dir
  is edited in place. `status` compares the installed kit against its
  source by SHA-256 content hash per plugin and reports same/added/changed/
  removed; `sync` mirrors the source into the kit home (removing plugins
  absent from the source). `schema/` travels with the kit but is not a
  plugin axis. `[kit].kit_source` in config.toml names the source; the
  resolver order is config -> `$STRATUM_KIT_SOURCE` -> a self-contained
  config dir -> `~/.stratum/kit`. Self-sync is refused. Live config sets
  `kit_source` to the repo `config/`; 17 plugins synced, drift none.

- **`stratum plugin list|eject|diff|reset`** (`internal/plugin`, ADR-004
  Accepted for these verbs). `eject <axis>/<name>` copies a built-in
  plugin's whole bundle into the user plugin home as `user/<key>` so the
  operator can edit it; `diff` compares an installed plugin against its
  built-in source file by file (empty for a non-ejected plugin, not an
  error); `reset` restores the built-in and removes the ejected copy,
  pruning the axis dir when it empties. `list` shows built-in and ejected
  plugins. Verified live with a marker-script proof: an ejected
  `components/pi/install.sh` ran on `apply`, and `reset` restored the
  built-in. `plugin new`/`validate`/`source` stay deferred (ADR-004).

- **`stratum status` shows agent capabilities** (`cap:route,packages,mcp`
  per machine, from `config.Doc.AgentCapabilities`). Resolves ADR-009's two
  open questions: the status surface is yes, capability parameters are no.

- **`default_agent` accepts an agent CLI name** (not only a component
  key). An agent's identity is its executable name
  (`AgentContract.EffectiveCLI`), so a namespaced `user/pi` plugin keeps
  `default_agent = "pi"` valid. The CLI-name check runs first; the
  component-key check is the fallback. Bug found by the eject work: a
  machine installing `user/pi` failed validation on `default_agent = "pi"`.
  The apply path resolves the name the same way
  (`Doc.ResolveAgent` maps either form to the component key that installs
  the agent), so a package lands in the agent the operator named.

- **auth.json placeholder root cause**: the committed template was named
  `config/auth.json` with `REPLACE_ME` placeholders, and a whole-directory
  copy of `config/` into `~/.config/stratum/` (the documented path, and
  what `/tmp/deploy-stratum-config.sh` did) overwrote live secrets. The Go
  binary never writes auth.json. Fix: `git mv config/auth.json
  config/auth.example.json`; the repo template is now an example, and
  live `auth.json` lives only at `~/.config/stratum/auth.json` (mode 600).

- **t3 client records the linked environment id**: the kit passes the
  machine name as a 4th arg to client `link.sh`; t3's `link.sh` records
  the environment id from `t3 environment list --json` in
  `<state>/client-links/t3/<machine>.json`, and `unlink.sh` prefers that
  id, falling back to matching the machine name. A stale record is dropped
  after a successful unlink; a record for a still-linked id survives.
  Closes the "record linked environment id for delete unlink" item from
  docs/design/proposals/headless-pairing.md. `--from` batch linking stays deferred (it does not
  fit the per-machine pairing-token flow).

- **client record directories are per client source**: the record
  directory was named after the plugin's own directory, so two clients
  with the same plugin name from different sources (`user/t3` and
  `fleet/t3`) shared `client-links/t3` and one link overwrote the
  other's record. A source-qualified client now keeps its records in
  `client-links/<source>-<client>`. The record is written by the
  client's own script, so `apply` and `delete` pass the directory as
  `STRATUM_CLIENT_RECORD_DIR` and the kit's scripts read it, falling back
  to the old hardcoded path when the variable is absent. A bundle ejected
  before this change hardcodes the old path: it keeps the bare directory,
  and the config check reports the collision so the operator can
  re-eject it. See `implemented/client-links.md`.

## plugin versions in the kit report, an origin signup URL (2026-12-22)

`stratum kit status` now shows the version each plugin's manifest
declares, next to its state. The report reads the manifest file in the
plugin's own directory (`origin.toml`, `component.toml` or `client.toml`)
and prints the version in its own column, or `-` when the manifest
declares none. The version shown is the one that is current: the source
side for a plugin that is added or changed, and the installed side for a
plugin the source has dropped. A plugin that is unchanged is not listed
at all - the report names only what a sync would change, and a kit that
differs nowhere ends with "kit is in sync with its source". An operator
reading a kit diff can now see which adapter version a sync would
install.

An origin manifest may declare `auth.signup_url`: the page where an
operator creates the account the origin's credentials belong to. When
`stratum apply` finds a missing origin credential, the error names that
URL, so the operator has the fix in front of them instead of a guess. No
shipped origin sets the URL yet. The field is there for partner and
vendor adapters, which know their own signup page.

The wide machine report prints the origin's version as `origin_version`,
so a fleet that mixes adapter versions is visible in one report.

`docs/process/partners.md` records who may add a partner address, what a
partner may claim about compatibility, where the support boundary sits
and what upkeep a partner agreement carries.

## origin verb counters (2026-12-22)

The kit counts the origin verbs the fleet invoked, per origin instance.
The count is the number of invocations, not the number of sessions: a
counter moves whenever the origin script ran, whatever its exit code,
because the provider metered the call either way.

The counted verbs are the ones that consume provider resources: create,
start, stop, delete, exec, push, pull and snapshot (its save form). The
read-only queries - exists, list, info, usage, ssh-config, url and secrets
- are not counted, because they do not move the provider's meter.

The counters live under the config directory, in `locks/usage/`, one file
per origin instance. The file name is a hash of the instance name, so an
instance name with a path separator in it cannot escape the directory, and
the instance name itself is kept inside the file. Each count takes an
exclusive lock on a sidecar lock file, reads the tally, increments it and
writes it back through a temporary file, so two applies at once do not
lose a count. A missing or corrupt file reads as zero counts rather than
an error: the tally is a number to read, and a number that cannot be read
is zero.

The tally is best-effort. A write error is dropped on purpose, because a
counter must never fail an apply.

A remote client preflight runs on the target through the origin script, so
it is one exec invocation the provider metered and the tally carries it too.

`stratum status` carries the counters as `origin_usage` in its JSON and
prints them as an "origin usage" section, one line per origin instance.
`stratum status --live` carries them the same way. The orphan report
(`stratum inventory --orphans`) drops them: an orphan scan is about
stray machines, and the tally is fleet-wide.

`docs/process/partners.md` now also records how a vendor submits an
adapter, and names these counters as the basis an upkeep arrangement is
priced on.

A call that was cut short after its script had started still counts: the
provider metered that invocation. A call that failed before its script
started does not count, because nothing reached the provider.

1597 tests pass in 15 packages; gofmt, go vet and go test -race clean.
