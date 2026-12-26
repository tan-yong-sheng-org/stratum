# Feature map

This is the list of what stratum must do. Goals and checks refer to these
IDs. Agents may update "Today", with evidence. Only the owner changes "Done
when".

"Today" is as of 26 Dec 2026, from PRs #182 and #184 (both unmerged).
"Recorded" means the repo's docs say it ran; it was not re-run for this file.

| ID | I want to | Surfaces | Done when | Today |
|----|-----------|----------|-----------|-------|
| DEP-1 | Deploy what a machine should have | CLI; web shows the command | `plan` then `apply` succeeds and `status --live` agrees | CLI exists. Web edits config only |
| DEP-2 | See, start, stop and delete machines | CLI; MCP start/stop; web view | State matches the provider's own list. MCP cannot create or delete | CLI and MCP exist. Web does not start, stop or delete |
| AGT-1 | Use a cloud agent on a remote machine | CLI, web | Send a message, the agent on that machine replies | Reply recorded on the local machine only |
| BRW-1 | Use a remote browser | CLI, MCP, web view | In a web view, see the browser screen, click, type and see the change; CLI and MCP can do the same actions | CLI/exec run recorded locally. Web view code exists, not tried live |
| DEV-1 | Use a remote Android device | CLI, MCP, web | See the screen, tap, swipe, type, see the change | CLI run recorded on InstaBox. Web not built |
| DSK-1 | Use a remote Linux desktop | CLI opens or links it, web view | In a web view, see the whole desktop, use mouse and keyboard, see the change; Stop ends access | Not found in the plans or UI I checked |
| BOX-1 | Run a throwaway bash sandbox | CLI, web | One action creates it, runs a command, shows expiry; it is gone after the TTL | TTL run recorded on Sandscale. No one-step command, no web |
| GUI-1 | Let an MCP agent see screens (needed by BRW-1, DEV-1) | MCP | A screenshot returns as image content | Not built |
| UX-1 | Learn the web UI without docs | Web | A junior developer finishes AGT-1, BRW-1, DEV-1, DSK-1 and BOX-1 unaided | Not tested |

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
