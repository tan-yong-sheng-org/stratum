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

Read-only:

```
stratum config validate [dir]
stratum config show    [dir]
stratum plan           [dir] [--host NAME] [--json] [-q]
stratum graph          [dir] [--host NAME] [--json] [-q]
stratum status         [dir] [--host NAME] [--live] [--wide] [--json] [-q]
stratum inventory      [dir] [--host NAME] [--orphans] [--json] [-q]
stratum doctor         [dir] [--host NAME] [--json] [-q]
stratum version
```

Mutating:

```
stratum apply  [dir] [--host NAME] [--component NAME] [--dry-run] [--force]
stratum update [dir] [--host NAME] [--component NAME] [--dry-run]
stratum delete [dir] --host NAME [--yes] [--uninstall-first] [--uninstall-only] [--purge] [--force]
stratum start  [dir] --host NAME | --all
stratum stop   [dir] --host NAME | --all [--yes]
```

`apply` and `delete` arrived on 2026-12-02 (live-tested on one host); see
section 9.

> Status update (2026-12-08): the read-only verbs now share one structured
> report (`internal/status/report.go`) rendered once in
> `cmd/stratum/report.go`. Output is machine-grouped and deduplicated, with
> a per-machine STATE column, a summary line and one `next:` command.
> `--json` prints the report as data; `-q` prints only the summary; `--wide`
> adds clients, capabilities, env and secret env; colour is TTY-only and
> honours `NO_COLOR`. `inventory` is new: it asks each origin account for
> its `list` and compares that with `config.toml`, reporting declared
> machines as ok/missing and undeclared provider machines as orphans.
> `start`/`stop` expose the origin `start`/`stop` verbs; they never create,
> and a machine the origin does not know is refused with "run stratum apply
> first". Origins without the verb are skipped under `--all` and refused
> under `--host`. Exit codes still follow the report: any failed probe,
> missing machine or failed doctor check is nonzero.
>
> Client links are part of that report (2026-12-08). A machine that declares
> a `t3` client gets a LINKS column (`linked`, `missing`, `not linked`,
> `unknown`) and a detail line describing the link. Plain `status` asks
> `t3 environment list --json` whether the environment still exists;
> `--live` adds its `status` and `lastError` (credential-shaped text
> redacted, including a pairing code that travels in a URL path). The
> recorded environment id is read from the link record to match it against
> that list, but it is kept out of the report: neither the table, the
> detail line nor `--json` carries it. No verb links, unlinks or mints
> anything.
>
> `snapshot` is new (2026-12-08): `save` captures a prepared machine
> through the origin's snapshot verb and prints the origin's answer (the id
> to put in `origin_settings.snapshot`), `list` lists the account's
> snapshots. `restore` is deliberately absent - creating a machine from a
> snapshot stays declarative through `origin_settings.snapshot`, so the kit
> grows no second way to create a machine. The origin's declared
> capabilities are visible in `plan` (the origin step says whether it can
> snapshot) and in `status --wide` (an `origin_caps` line).

### What v2 should do

Grow the CLI along the same axes the config already has, one verb at a
time, each backed by the dry-run `plan` output:

| Verb | Backed by | Mutates? |
|---|---|---|
| `config validate` / `show` | loader + validator | no |
| `plan [--host]` | `internal/plan` | no |
| `apply [--host] [--component] [--force] [--dry-run]` | plan + origin/component executors; unchanged components are skipped (ADR-010) | yes |
| `status [--host]` | origin `info`/`exec` probes, `t3 environment list --json` for recorded client links | no |
| `uninstall --host <m> [--component]` | component `uninstall.sh` | yes |
| `doctor` | validate + origin `exists`/`reach` + CLI presence + `t3 environment list --json` for recorded client links + agent-home isolation gaps | no |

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
