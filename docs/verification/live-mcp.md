# Live MCP verification

Commit tested: `3d617ba` (`git rev-parse --short HEAD`)

No `goal-test-*` machines were created, touched, or deleted. No machine inputs were sent on any vendor, so there are no marker-file, message, click, or terminal-output witnesses from a vendor machine. No web server was started and no web token or viewer link was produced.

Two of the four routes were blocked before a Stratum session could be started at
all. The other two are blocked on the path the goal names: the browser route
needs `agent-device --platform web`, and the agent route needs a provider
credential on the remote machine. One browser session was driven earlier
against the pre-existing InstaBox `dev-box` through the older `agent-browser`
route, which the goal does not ask for; its transcript is in
`docs/verification/web-ui.md`.

This file records the vendor routes only. The local origin and the web surface
were driven separately; see `docs/verification/web-ui.md`. One word needs
reading in both files: the cloud agent row below says "blocked", and that
means "no provider credential on the remote vendor machines". The agent
conversation on the local origin was live-verified and did answer.

## Cloud agent session

Status: blocked on the remote vendor machines

Stratum commands run:

```sh
stratum --help
stratum config show
stratum plugin list
```

Credential-name check run without printing values:

```sh
python3 -I -c 'import json,os; paths=[os.path.expanduser("~/.config/stratum/auth.json"),os.path.expanduser("~/.pi/agent/auth.json")]; print("provider env names:", sorted(k for k in ("OPENAI_API_KEY","ANTHROPIC_API_KEY","GEMINI_API_KEY","GOOGLE_API_KEY","OPENROUTER_API_KEY") if k in os.environ)); ...'
```

Observed output, trimmed:

```text
provider env names: []
~/.config/stratum/auth.json exists=yes
~/.config/stratum/auth.json provider-key-names=[]
~/.pi/agent/auth.json exists=yes
~/.pi/agent/auth.json provider-key-names=[]
stratum plugin list: no user plugins
```

The Sandscale origin credential exists in `auth.json` under `origins.work8.api_key`, but the active fleet config does not include `work8`. This credential only authenticates Stratum to Sandscale; no Pi/model provider credential is configured. No Sandscale machine was created because the web agent runner needs a configured provider to produce an answer.

Correction, added after a later live check on the local origin: the `pi` agent
there did answer. A message sent through the web surface came back as a
`reply` event with the text `PONG`. The block above is about the remote
vendor machines, where no provider credential is configured; it is not a
statement that the agent runner or the conversation view is broken. The
transcript is in `docs/verification/web-ui.md`.

Vendor witnesses:

- `mcp__magpie__sandscale__sandscale_capabilities()` reported free room, up to 3 concurrent boxes, max 2 vCPU per box, max 4096 MiB memory, max 5120 MiB disk, and max TTL 14400 seconds. It listed `none` and `allowlist` network modes. The vendor agent plugin flags do not establish that Stratum's Pi web runner has model credentials.
- `mcp__magpie__sandscale__sandbox_list(status="all")` listed only pre-existing terminated sandbox `f1722526-ed1d-4bae-b5c3-16c073eef8c2` (`builtin:minimal`).

No agent session, message, tool call, or agent output was observed through Stratum or a vendor witness.

## Remote browser session

Status: blocked

Commands run:

```sh
node --version
agent-device web setup
agent-device web doctor
```

Observed output:

```text
v24.18.1
setup exit 1
Error (UNSUPPORTED_PLATFORM): Web platform requires the @agent-device/web plugin.
Next: Install: agent-device plugins add @agent-device/web
 doctor exit 1
Error (UNSUPPORTED_PLATFORM): Web platform requires the @agent-device/web plugin.
Next: Install: agent-device plugins add @agent-device/web
```

The required setup and doctor checks failed before a browser session could be started. The plugin was not installed.

Vendor witness: no browser machine was created or acted on, so there is no live screen or vendor screen witness. Sandscale's template inventory includes `builtin:browser`, but the updated browser path requires the missing local `@agent-device/web` plugin.

## Remote device session

Status: blocked

Commands and read-only checks run:

```sh
mcp__magpie__instabox__list_machines()
mcp__magpie__instabox__get_usage()
mcp__magpie__sandscale__sandscale_read(operation="sandbox_templates_list", args={})
```

Observed InstaBox output, trimmed:

```text
org tier: free
limits.maxMachines: 1
machines: 1
machine: dev-box, suspended, template agent-browser
```

Observed Sandscale template inventory:

```text
18 built-in templates; no Android template
builtin:base, builtin:browser, builtin:datascience, builtin:desktop,
builtin:docker, builtin:dotnet, builtin:go, builtin:go-postgres,
builtin:java, builtin:minimal, builtin:mysql, builtin:node,
builtin:php, builtin:postgres, builtin:python, builtin:redis,
builtin:ruby, builtin:rust
```

The requested InstaBox `android` image on `instabox-medium` could not be exercised: the free plan permits one machine and that slot is occupied by the pre-existing `dev-box`. No attempt was made to create, start, modify, or delete it. The connected InstaBox list and usage results did not expose a template catalog, so compatibility of the requested Android image with `instabox-medium` was not observed. Sandscale's catalog has no Android image.

Vendor witnesses: `mcp__magpie__instabox__list_machines()` continued to show only `dev-box`; `mcp__magpie__sandscale__sandscale_read(operation="sandbox_templates_list", args={})` showed no Android template. No device session was started and there was no device input to witness.

## Ephemeral bash terminal

Status: blocked

Stratum origin inventory command:

```sh
find config/origins -maxdepth 3 -type f -print | sort
```

Observed origin plugins:

```text
instabox
local
sandscale
ssh
```

There is no Daytona or Upstash Box origin plugin in this repo. Sandscale capabilities report `terminal: false`. The updated brief specifies Daytona or Upstash Box origins for this capability, so no alternative terminal was started and no command was typed into a remote terminal.

Vendor witness: the final Sandscale list remained unchanged and contained only the pre-existing terminated `builtin:minimal` sandbox. There is no Daytona or Upstash Box machine available through a built-in Stratum origin to witness.

## Build and final inventories

Build and branch SHA command:

```sh
task_tmp="${TMPDIR:-/tmp/stratum-web-ui-verify}"; mkdir -p "$task_tmp/go-build"; GOCACHE="$task_tmp/go-build" go build -o "$task_tmp/stratum-webui" ./cmd/stratum && "$task_tmp/stratum-webui" --help && printf 'commit=' && git rev-parse --short HEAD
```

Observed: build succeeded, CLI help printed, commit `3d617ba`.

Final machine checks:

```text
mcp__magpie__instabox__list_machines(): only dev-box (pre-existing, suspended, agent-browser)
mcp__magpie__sandscale__sandbox_list(status="all"): only f1722526-ed1d-4bae-b5c3-16c073eef8c2 (pre-existing, terminated, builtin:minimal)
mcp__magpie__stratum__list_machines(): laptop, work1, work2, work3, work4, work5, work6, work7
```

No `goal-test-*` machine exists in any final inventory. Created: none. Deleted: none.
