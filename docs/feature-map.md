# Feature map

This is the list of what stratum must do. Goals and checks refer to these
IDs. Agents may update "Today", with evidence. Only the owner changes "Done
when".

"Today" is as of 27 Dec 2026. The verify-stratum feature-map checks ran in
fake mode on 26 Dec 2026; "pass" and "fail" below are those check results,
not live provider runs, unless a row says that it ran live.

| ID | I want to | Surfaces | Done when | Today |
|----|-----------|----------|-----------|-------|
| DEP-1 | Deploy what a machine should have | CLI; web shows the command | `plan` then `apply` succeeds and `status --live` agrees | Pass on the fake origin (26 Dec): plan, apply and status --live agree on CLI; the web page shows the deploy command and does not deploy |
| DEP-2 | See, start, stop and delete machines | CLI; MCP start/stop; web view | State matches the provider's own list. MCP cannot create or delete | Pass on the fake origin (26 Dec): CLI start, stop and delete match the provider's own list; MCP start/stop work and create/delete are refused; the web view offers Open only |
| AGT-1 | Use a cloud agent on a remote machine | CLI, web | Send a message, the agent on that machine replies | Pass on the fake origin (26 Dec): the CLI session and the web chat both show the agent's reply; the reply is recorded on the local machine only |
| BRW-1 | Use a remote browser | CLI, MCP, web view | In a web view, see the browser screen, click, type and see the change; CLI and MCP can do the same actions | CLI passes on the fake origin (26 Dec) and on a real browser (27 Dec): agent-device opened a page, took a snapshot, clicked, typed and screenshotted on a real browser on this laptop, then the session was closed and the machine left with no session open. MCP fails: no browser tool. Web fails: the view shows the screen but no transcript, so typed text never appears |
| DEV-1 | Use a remote Android device | CLI, MCP, web | See the screen, tap, swipe, type, see the change | CLI passes on the fake device (26 Dec). MCP fails: no device tool. Web fails: POST /api/sessions kind=device answers 501, the device screen is not built |
| DSK-1 | Use a remote Linux desktop | CLI opens or links it, web view | In a web view, see the whole desktop, use mouse and keyboard, see the change; Stop ends access | Fail (26 Dec): no desktop verb in the CLI and no desktop view in the web UI |
| BOX-1 | Run a throwaway bash sandbox | CLI, web | One action creates it, runs a command, shows expiry; it is gone after the TTL | Fail (26 Dec): no one-step sandbox command in the CLI and no sandbox action in the web UI |
| GUI-1 | Let an MCP agent see screens (needed by BRW-1, DEV-1) | MCP | A screenshot returns as image content | Fail (26 Dec): the MCP server returns text only; no tool offers a screenshot and no answer carries image content |
| UX-1 | Learn the web UI without docs | Web | A junior developer finishes AGT-1, BRW-1, DEV-1, DSK-1 and BOX-1 unaided | BLOCKED (26 Dec): needs a person; an unaided junior run cannot be automated |

## Not decided

- Should the web UI deploy, or only show the command? ADR-021 says show only.
- How is the desktop streamed (for example VNC in the browser, or TailRemote)?
- Are Daytona and Upstash wanted as stratum origins?
- May MCP gain a screenshot tool? This extends the tool set agreed in issue #146.

## How this is checked (agent-maintained)

The checks that test each ID live in the `verify-stratum` skill, not here.
This section is written by agents and is the only part of this file they
own; "Done when" is the owner's.

- `.agents/skills/verify-stratum/features/README.md` - the index: how a
  check is driven, and which script proves which ID on which surface.
- `.agents/skills/verify-stratum/scripts/verify-feature-map.sh` - runs every
  ID check and prints the table: ID, surface, PASS / FAIL / BLOCKED, and
  whether the check ran live or against a fake.
- `.agents/skills/verify-stratum/scripts/run-all.sh` - runs every feature
  script and the map, and prints the same table.

A check that could not run is reported as BLOCKED and never as PASS.

Live mode is opt-in (`STRATUM_VERIFY_MODE=live` with
`STRATUM_LIVE_FLEET` and `STRATUM_LIVE_HOST`, plus the per-row
`STRATUM_LIVE_HOST_*` overrides documented in the skill) and drives the
rows that can reach a real provider; WEB rows stay BLOCKED and rows
whose capability is not built yet FAIL, same as in fake mode. Sandscale
credentials are configured for stratum (origins sandscale1-7 in
auth.json, matching origin entries in config.toml), and stratum CLI live
runs on Sandscale were recorded on 26 Dec 2026
(docs/verification/cli-mcp.md, docs/design/proposals/ephemeral-bash.md,
docs/quickstart/ephemeral-bash.md): apply, exec and an inventory check
confirming the machine was gone after its TTL. No machine is currently
provisioned on a Sandscale origin in config.toml.

What also happened on 26 Dec 2026 is an MCP-level live pass, which is MCP
setup and not a stratum pass: machines named goal-test-* were created
through the instabox MCP servers and deleted again the same day. instabox3
(agent-browser template) proved the cloud-agent host (Debian 13, python3,
node, go, docker, ssh) and the remote browser (Chromium 154 headless
rendered a page); instabox4 (omarchy) proved the remote desktop (hyprland,
Xorg, chromium, an active seat0 session); instabox5 (agent-browser)
proved the ephemeral terminal (bash 5.2 shell over MCP exec, 30-minute
auto-suspend); instabox6 (android) proved the remote device (Android 14
emulator booted, adb-connected). All four were deleted afterwards; no
goal-test-* machine is left on any server. Stratum itself still cannot
authenticate to those orgs: the instabox CLI is signed in to the personal
org only, the MCP servers expose no key-minting tool, and SSH to an
instabox machine needs a per-machine certificate the API mints. Sandscale
has a stratum origin but its API key can only be minted in the Sandscale
console by a person.

### The accounts behind the MCP servers (27 Dec 2026)

Read again on 27 Dec 2026 with list calls only, one per server:

| MCP server | machine it holds | state | template |
|------------|------------------|-------|----------|
| instabox | dev-box | suspended | agent-browser |
| instabox2 | ephemeral-term | running | android |
| instabox3 | leg-device | suspended | android |
| instabox4 | work4 | running | agent-browser |
| instabox5 | leg-terminal | running | agent-browser |
| instabox6 | leg-browser | suspended | agent-browser |
| instabox7 | leg-agent | suspended | agent-browser |
| sandscale | none | - | - |
| sandscale2 | none | - | - |

This corrects the 26 Dec paragraph above. The goal-test-* machines it
describes were deleted the same day, and instabox3 to instabox7 hold leg-*
machines now; the templates named there are not the templates these
accounts hold. The plain instabox server holds the personal org, the only
one the instabox CLI is signed into, and it holds dev-box, which is not to
be deleted or repurposed.

Three corrections to the origin names:

- leg-terminal carries the probe metadata
  "stratum_origin_probe": "work5-or-work6", because the two auth names
  work5 and work6 reach the same account. One account is listed twice.
- The accounts behind instabox3, instabox6 and instabox7 are not reached by
  any stratum origin, so stratum cannot drive leg-device, leg-browser or
  leg-agent. The accounts behind instabox2, instabox4 and instabox5 are
  reached, as work2, work4 and work5.
- The origins personal2 and personal3 are stale: their keys answer 401, so
  they reach no account.

The Sandscale claim in the 26 Dec paragraph is the one that was wrong.
`docs/verification/cli-mcp.md` records a Sandscale CLI live run on 26 Dec
against a working Sandscale origin (work8, free tier): a machine was
created, applied, started, stopped and deleted, and the TTL probe was
confirmed gone afterwards. The key was not minted in the console by a
person that day.
