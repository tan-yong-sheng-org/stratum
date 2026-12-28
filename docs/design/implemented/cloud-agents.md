# What is implemented: cloud agents

A cloud agent is a coding agent running on a machine stratum manages. The
path from a machine the operator declares to an agent that answers on that
machine has four legs: the config declares the machine and the
agent-kind component on it, `stratum apply` installs that component on the
host, `stratum exec` runs a command on the host and hands back what the
command produced, and `stratum status --live` probes the component on the
host and reports it healthy. This document walks that path leg by leg,
names the file and the function behind every step, and says plainly where
the path stops.

## The path

1. **The machine is declared.** `[machines.box]` in `config.toml` is read
   by `config.Load` (`internal/config/config.go:387`) into the `Machine`
   struct (`internal/config/config.go:199`): the origin instance it comes
   from, the components on it, and the runtime it runs.

2. **The origin plugin behind the machine is resolved.**
   `PluginDir` (`internal/config/config.go:367`) points at the plugin
   directory for the instance's `type`. `ensureOrigin`
   (`internal/apply/machine.go:402`) checks the plugin declares the verbs
   apply needs (`exists`, `exec`, `push`), `originScript`
   (`internal/apply/origin.go:62`) finds the plugin's `origin.sh`, and
   `originEnv` (`internal/apply/origin.go:73`) builds the adapter's
   environment from `auth.json` and the instance's settings.

3. **The components on the machine are ordered into steps.**
   `plan.Build` (`internal/plan/plan.go:41`) turns the machine's component
   list into an ordered plan, and `plan.OrderComponents`
   (`internal/plan/plan.go:156`) resolves the `after` and `requires`
   edges between the components.

4. **apply runs the machine's steps.** `Run`
   (`internal/apply/apply.go:49`) -> `applyMachines`
   (`internal/apply/apply.go:82`) -> `applyMachine`
   (`internal/apply/machine.go:19`). One machine is one run.

5. **The agent's files are pushed to the host and its installer runs.**
   The component loop in `applyMachine` calls `applyComponent`
   (`internal/apply/component.go:18`): `pushComponent`
   (`internal/apply/component.go:289`) copies the component's directory to
   the host through the origin's `push` verb (`ctx.push`,
   `internal/apply/context.go:75`), `buildRemoteScript`
   (`internal/apply/component.go:275`) writes the script that runs
   `install.sh` on the host, and `ctx.exec`
   (`internal/apply/context.go:134`) runs it through the origin's `exec`
   verb. The installer is the kit's own file: `config/components/pi/install.sh`
   puts the `pi` CLI on the host's PATH.

6. **The kit records what the host got.** `recordApplied`
   (`internal/apply/machine.go:275`) writes the component's code digest
   into `locks/<machine>.toml`, so the next apply skips an unchanged
   component and `status` can report drift against the host.

7. **A command runs on the host and its result comes back.**
   `stratum exec` -> `runExec` (`cmd/stratum/exec.go:28`) -> `Exec`
   (`internal/apply/exec.go:58`). `Exec` builds the argv with
   `remoteexec.Argv` (`internal/remoteexec/remoteexec.go:83`), hands it to
   the origin's `exec` verb, and returns `ExecResult`
   (`internal/apply/exec.go:47`): the remote stdout, the remote stderr and
   the remote exit code, as data. A non-zero remote exit code is not an
   error; the CLI passes it through as its own exit code.

8. **The live status probes the agent on the host.**
   `stratum status --live` -> `runStatus` (`cmd/stratum/report.go:44`) ->
   `Live` (`internal/status/live.go:33`) -> `probeMachine`
   (`internal/status/live.go:155`). The probe is the component's own
   `probe` string, run through the origin's `exec` verb with
   `remoteexec.LoginArgv` (`internal/remoteexec/remoteexec.go:94`) so the
   install script's PATH is in effect.

The whole path is proved by one test:
`internal/apply/cloudagent_test.go`,
`TestCloudAgentPathFromDeclaredMachineToRunningAgent`. It builds a scratch
config directory and a scratch kit directory in a temp dir - a fake origin
plugin and an agent-kind component whose `install.sh` writes a marker file
on the target - applies the machine, asserts the marker is there, runs a
command through `Exec` and asserts the remote stdout and the remote exit
code come back, and asserts the live status reports the component's probe
as ok.

## The config

Three files describe a cloud agent: the fleet config, the origin plugin
and the agent component.

The example below uses the `local` origin, so the machine is the operator's
own host and the whole path can be walked without a vendor account.

```
# config.toml - the fleet intent.

[kit]
version = 1
default_runtime = "bare"

# One origin instance. `type` names the plugin under origins/.
[origins.here]
type = "local"

# The machine. It names the origin instance and the components on it.
[machines.box]
origin = "here"
components = ["pi"]

# Every shipped component's secret bindings must be registered in the
# fleet's [secrets] registry, whether or not this machine uses them.
[secrets.gateway-key]
source = "auth.json://secrets.gateway-key"

[secrets.hub-key]
source = "auth.json://secrets.hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets.tailscale-auth-key"
```

```
# origins/local/origin.toml - the origin plugin. It declares the verbs the
# kit may call; an origin without `exec` cannot run a command on a host.
name = "local"
version = "1.0.0"
min_kit_version = 1
verbs = ["exists", "list", "exec", "push", "pull", "info"]
```

```
# components/pi/component.toml - the agent component.
# kind = "agent": an install that also declares an agent contract, so the
# per-agent knowledge lives in the manifest instead of in shell.
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
probe = "pi --version"
install = "install.sh"

[agent]
cli = "pi"
```

The commands, against a scratch config directory and the repo's own kit:

```
mkdir -p /tmp/stratum-cloud
cat > /tmp/stratum-cloud/config.toml <<'EOF'
[kit]
version = 1
default_runtime = "bare"

[origins.here]
type = "local"

[machines.box]
origin = "here"
components = ["pi"]

[secrets.gateway-key]
source = "auth.json://secrets.gateway-key"

[secrets.hub-key]
source = "auth.json://secrets.hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets.tailscale-auth-key"
EOF

# The kit reads origin credentials and secret values from auth.json. The
# local origin needs none, but the file has to be there.
printf '{}\n' > /tmp/stratum-cloud/auth.json

export STRATUM_CONFIG_DIR=/tmp/stratum-cloud
export STRATUM_KIT_DIR=$PWD/config

go run ./cmd/stratum config validate
go run ./cmd/stratum plan
go run ./cmd/stratum apply
go run ./cmd/stratum exec --host box -- pi --version
go run ./cmd/stratum status --live --host box
```

`STRATUM_CONFIG_DIR` is the fleet config directory and `STRATUM_KIT_DIR`
is the kit directory the plugin axes resolve from; there is no `--config`
flag. `stratum exec` writes the remote stdout to stdout, the remote
stderr to stderr, and exits with the remote exit code. `stratum status
--live` prints the component's probe next to the agent config drift it
found; a drift note is not a failed probe.

The `local` origin means `apply` installs the agent on the machine this
command runs on. A remote host is reached through an origin instance of
another plugin type, and the address-only machine form
(`[machines.box] address = "user@host"`) cannot carry an agent: `config
validate` rejects a machine that names both an origin and an address, and
`apply`, `exec` and the live probe all skip a machine with no origin.

## Boundary

What works today:

- One-shot `stratum exec` on a declared machine: the command runs on the
  host through the origin's `exec` verb, and the remote stdout, stderr and
  exit code come back.
- `stratum status --live` probing a component on the host and reporting it
  healthy.

What does not work today on `develop`:

- **No stdin forwarding.** `ExecOptions` (`internal/apply/exec.go:31`) has
  no stdin field, and `ExecResult` (`internal/apply/exec.go:47`) says so
  in its own doc comment: no stdin is forwarded, and a command that needs
  input has to get it from the command line, a file, or a here-doc. A
  command that reads its input from stdin cannot be driven by `stratum
  exec` today.
- **No interactive terminal.** There is no way to open a shell on a
  machine and type at it. `stratum exec` runs one command and returns.

What would close the gap, all of it still open and none of it on
`develop`:

- PR #170 (`feat/exec-stdin`, "forward a command's input to the origins
  that can carry it") is the stdin forwarding.
- PR #166 (`feat/stratum-ssh`, "open an interactive terminal on a machine
  with the operator's own ssh client") is the interactive terminal.
- PR #175 (`feat/agent-surface`, "bound the MCP server to its hosts and
  record sessions another process can watch") is the session and MCP layer
  the agent surface needs.

None of them has landed, so nothing above is a promise: today the path
ends at the one-shot command and the probe.

## Where each step lives

| Step | Where |
|---|---|
| 1. The machine is declared | `internal/config/config.go:199`, `internal/config/config.go:387` |
| 2. The origin plugin is resolved | `internal/config/config.go:367`, `internal/apply/machine.go:402`, `internal/apply/origin.go:62`, `internal/apply/origin.go:73` |
| 3. The components are ordered | `internal/plan/plan.go:41`, `internal/plan/plan.go:156` |
| 4. apply runs the steps | `internal/apply/apply.go:49`, `internal/apply/apply.go:82`, `internal/apply/machine.go:19` |
| 5. The agent is installed on the host | `internal/apply/machine.go:194`, `internal/apply/component.go:18`, `internal/apply/component.go:289`, `internal/apply/context.go:75`, `internal/apply/component.go:275`, `internal/apply/context.go:134` |
| 6. What the host got is recorded | `internal/apply/machine.go:275` |
| 7. A command runs on the host | `cmd/stratum/exec.go:28`, `internal/apply/exec.go:58`, `internal/remoteexec/remoteexec.go:83` |
| 8. The agent is probed on the host | `cmd/stratum/report.go:44`, `internal/status/live.go:33`, `internal/status/live.go:155`, `internal/remoteexec/remoteexec.go:94` |
