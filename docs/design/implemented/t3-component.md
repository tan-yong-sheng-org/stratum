# What is implemented: the T3 component

The `t3` component: the service unit upstream owns, and the project a
provisioned host serves.

## T3 service unit is upstream-owned (2026-12)

`config/components/t3/install.sh` used to write `~/.config/systemd/user/t3code.service`
by hand. Upstream T3 owns that exact path: `t3 service install`, `t3 up` and
`t3 update` all render and write the same unit from `apps/server/src/cloud/bootService.ts`.
Two writers, two different templates, and `t3 service status` reported
"needs an update or repair" forever because the on-disk unit never matched
upstream's template.

The component now lets upstream install the service. The bind address and
port go in `{T3CODE_HOME}/service.env` (`T3CODE_HOST=127.0.0.1`,
`T3CODE_PORT=3773`), which upstream's `readServiceEnvironment` reads. That
path is the BASE directory, not the state directory: upstream joins its
base dir with `SERVICE_ENV_FILE`, and the base dir is `T3CODE_HOME` when
the operator set it, else `~/.t3`. `~/.t3/userdata` is a different thing -
it holds `settings.json` and the database - and upstream never looks for
`service.env` there. PATH cannot go into `service.env` either (it is a
managed name upstream refuses), so provider CLI visibility comes from a
systemd drop-in at `~/.config/systemd/user/t3code.service.d/stratum.conf`.

A host provisioned before the path was corrected has stratum's keys in the
old `~/.t3/userdata/service.env`, where upstream ignored them while the
apply log printed `[OK] ... in service.env`. The next deploy migrates
them: only the keys on the ownership list move, because only those are
stratum's, and a key the operator wrote by hand stays in the old file
where upstream will not read it. The migration runs before the
ownership-list consistency check, because that check drops the list when
the new file is absent - and on a legacy host the new file is exactly
what is absent.

The uninstall script removes the drop-in and the stratum keys from
`service.env`, in both the current and the legacy location. Which keys
are stratum's is decided by an ownership list
(`~/.rb-t3-service-env`), not by the value: install.sh appends a key to
that list only when it wrote the key itself, so a host that already had
`T3CODE_HOST=127.0.0.1` keeps it through the uninstall even though the
value is identical to the one stratum would write. A key on the list is
updated in place on a later deploy, and the list is removed with it.

## T3 project declaration (2026-12)

Issue #65: a provisioned T3 host served no project. Upstream `t3 serve`
forces auto-bootstrap off for headless startup
(`apps/server/src/cli/config.ts`, PR #34227), so the server never picks
a project by itself - and with no project, the linked-environment MCP
surface stratum's `clients/t3` relies on has nothing to launch against.

The t3 component now declares a project per machine through `per_machine`
keys, set under `[machines.<m>.overrides.t3]`:

- `project_path` - the workspace root the server serves as a project
  (required to enable; `~` expands).
- `project_title` - optional title passed as `--title`.
- `project_tracks` - optional comma-separated folders passed as
  `--track`, for folders outside the workspace root the project also
  works in.

`install.sh` ends by running `project.sh`, which no-ops without
`project_path`. A declared path that does not exist fails the install -
a silently skipped declaration reproduces the bug this fixes. Tracked
folders get the same check.

Idempotency: upstream has no `t3 project list`, and `t3 project add`
fails with ProjectAlreadyExistsError ("An active project already exists
for '<root>'") for a path that is already an active project. The script
treats that specific failure as success - it IS the desired end state -
and any other failure is fatal. An archived project at the same path is
restored by the same command. A changed declaration re-runs install.sh
because the merged config feeds the component's config hash.

Two limits of that idempotency are handled rather than hidden:

- The already-exists failure has to name the DECLARED path. An
  "already exists" that names a different path means the server still
  serves the old project, so the script fails instead of reporting
  success for a declaration that did not take effect. The comparison is
  against the RESOLVED path, because upstream reports the resolved
  root - a declaration with a trailing slash, or a $HOME that is a
  symlink, would otherwise miss and fail a converged host. The
  resolution is portable: `realpath -m` is a GNU flag that BSD realpath
  (macOS) does not have, so the script resolves the path with `realpath`
  when the host has one, and folds it in the shell when it does not -
  a `cd -P`/`pwd -P` pair for a directory that is there, and a
  path-segment walk for one that is not. No external tool decides the
  split, so the `--` operand separator that strict BSD `dirname` and
  `basename` do not share is never needed.
- Upstream does not apply a new `project_title` or a new `project_track`
  to a project that is already registered. The script cannot make that
  happen, so it warns that the declaration was not applied instead of
  letting the operator believe it was.

No restart is needed: `t3 project add` goes through
`RunningServer.changeState`, which prefers the live server (the mutation
is applied and visible to clients immediately) and only writes the
server's own state directly when no server answers - the same state the
server reads at next boot.

Removing the declaration does not remove the project: the server's
project list is upstream state, and `t3 project remove` stays a manual
action. `project_title` applies at creation; renaming an existing
project is `t3 project rename` by hand.

The override table for "t3" feeds both the t3 component and the t3
client, because a name can be both. Both sides therefore declare the
same key set: the component's `per_machine` list carries the three
project keys, and the client's list carries them too, or the client
linker would reject a table that config.toml accepts.

The client then drops them again, in its `ignored_overrides` list. The
link hash is made of the merged config, so a component-only change - a
new project_path - would otherwise move the hash and force the
environment to pair again for a value the client never reads.
