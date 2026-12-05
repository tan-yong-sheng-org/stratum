# The stratum CLI

One binary, verbs that mutate.

## 7. The stratum CLI: one binary, verbs that mutate

Raised as: "should stratum become a magpie-style single CLI that manages
all the things?" Research done against the magpie source
(`/tmp/magpie-src`, yetone/magpie).

### What magpie's CLI looks like

- Thin entry: `main.go` (28 lines) delegates to `cli.Main(version)`.
- ~200 command files in `internal/cli/`, ~51k lines total - one file per
  command group (`agent`, `models`, `groups`, `accounts`, `quota`,
  `usage`, `keys`, `backup`, `data`, `uninstall`, `mcp`, `plugins`, ...).
- Settings live in one declarative file (magpie's own config dir,
  mode 0600) behind `internal/settings/` (~8.6k lines) with `Load()` /
  `LoadChecked()` / `Save()` and typed `Set*` mutators per field.
- The CLI covers the whole product: app/tray/tui/web launchers, agent
  provisioning (`magpie agent config <agent> --gateway <url>` generates
  config files for remote machines), provider/account/quota management,
  backup/data/uninstall maintenance verbs.

It is a monolith, not a plugin architecture: one binary, subcommand per
file, one settings file. The pattern worth copying is the *shape*, not
the size.

### What stratum's CLI is today

Four verbs, all read-only:

```
stratum config validate [dir]
stratum config show    [dir]
stratum plan           [dir] [--host NAME]
stratum version
```

There is no `apply`/`deploy` yet - `plan` prints the ordered steps and
stops. The origin adapters and component scripts exist but nothing in
the CLI drives them end to end.

> Status update (2026-12-02): `apply` and `delete` now exist. See
> section 9 for the live test.

### What v2 should do

Grow the CLI along the same axes the config already has, one verb at a
time, each backed by the dry-run `plan` output:

| Verb | Backed by | Mutates? |
|---|---|---|
| `config validate` / `show` | loader + validator | no |
| `plan [--host]` | `internal/plan` | no |
| `apply [--host] [--component] [--force] [--dry-run]` | plan + origin/component executors; unchanged components are skipped (ADR-010) | yes |
| `status [--host]` | origin `info`/`exec` probes | no |
| `uninstall --host <m> [--component]` | component `uninstall.sh` | yes |
| `doctor` | validate + origin `exists`/`reach` + CLI presence | no |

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

Do not copy magpie's monolith scale. stratum's surface stays small
because the fleet config is small; add a verb only when a real deploy
needs it.

---
