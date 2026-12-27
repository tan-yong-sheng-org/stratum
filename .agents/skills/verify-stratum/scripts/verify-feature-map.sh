#!/usr/bin/env bash
# verify-feature-map.sh - one check per ID in docs/feature-map.md, per surface.
#
# The feature map is the owner's list of what stratum should do. Every row
# of it names an ID, the surfaces that ID is used from, and the end state
# that proves it. This script turns each of those into a check that runs
# here and prints one line per ID and surface:
#
#   ID     SURFACE  VERDICT  MODE  NOTE
#   DEP-1  CLI      PASS      fake  plan, apply and status --live agree
#
# MODE says what the check ran against: a real provider (live) or a
# stand-in on this host (fake). VERDICT is PASS, FAIL or BLOCKED, and a
# BLOCKED row never counts as a PASS: the case did not run.
#
# A FAIL here is a finding about stratum, not a broken check, so this
# script exits 0 whenever every row produced a verdict. It exits
# non-zero only when the harness itself could not run.
#
# STRATUM_MAP_ONLY selects a subset of the rows: an ID on its own, or an
# ID and a surface ("DEP-2 MCP"). A filtered run owes a verdict only for
# the rows it selected, and it exits 0 when it produced all of them.
#
# How the rows are driven:
#
#   - the CLI rows run the binary against disposable fleets whose origin
#     is a stand-in provider (scripts/fake/fakebox). The stand-in answers
#     the way a real provider does, so a check reads the provider's own
#     fleet file rather than stratum's own bookkeeping.
#   - the MCP rows speak JSON-RPC 2.0 over stdio to `stratum mcp`, the
#     way a client would, with no client library.
#   - the web rows are driven by scripts/web-map-checks.mjs, which opens a
#     real browser against the real web surface and saves a screenshot
#     for every row it drives.
#
# The stand-ins stand in for a provider, not for the product: the checks
# drive the real CLI, the real MCP server and the real web surface, and
# only the far side of the wire is a stand-in.
#
# Live mode is opt-in: STRATUM_VERIFY_MODE=live with STRATUM_LIVE_FLEET
# and STRATUM_LIVE_HOST names a dedicated test fleet (never the
# production config directory, which is refused). The CLI and MCP rows
# then run against the real providers. DEP-2's CLI row deletes its host,
# so it needs STRATUM_LIVE_HOST_DEP2: a disposable machine declared on
# an owned origin, and never the same machine as STRATUM_LIVE_HOST.
# Each row's host defaults to STRATUM_LIVE_HOST and can be overridden
# with STRATUM_LIVE_HOST_DEP1, _DEP2, _AGENT, _BROWSER, _DEVICE or
# _MCP; STRATUM_LIVE_AGENT_COMMAND overrides the agent session's
# command (for example to run codex instead of pi). WEB rows stay
# BLOCKED: the browser driver applies the fleet it is given, which a
# live fleet must not do implicitly. CI runs the fake mode only.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

MAP=feature-map

# fake (the default) or live. Live is opt-in and never runs in CI.
MODE="${STRATUM_VERIFY_MODE:-fake}"
LIVE_FLEET="${STRATUM_LIVE_FLEET:-}"
LIVE_HOST="${STRATUM_LIVE_HOST:-}"

# Per-row live hosts. DEP-2's CLI row deletes its host, so DEP2 has no
# default: it must be named on purpose, and it must differ from
# LIVE_HOST.
LIVE_HOST_DEP1="${STRATUM_LIVE_HOST_DEP1:-$LIVE_HOST}"
LIVE_HOST_DEP2="${STRATUM_LIVE_HOST_DEP2:-}"
LIVE_HOST_AGENT="${STRATUM_LIVE_HOST_AGENT:-$LIVE_HOST}"
LIVE_HOST_BROWSER="${STRATUM_LIVE_HOST_BROWSER:-$LIVE_HOST}"
LIVE_HOST_DEVICE="${STRATUM_LIVE_HOST_DEVICE:-$LIVE_HOST}"
LIVE_HOST_MCP="${STRATUM_LIVE_HOST_MCP:-$LIVE_HOST}"
LIVE_AGENT_COMMAND="${STRATUM_LIVE_AGENT_COMMAND:-}"

# The three disposable fleets and the stand-in provider's fleet file for
# each. The provider keeps one fleet per file, so each fleet here gets
# its own: the checks must not see each other's machines.
MAP_ROOT="$RUN_DIR/map"
CLI_FLEET="$MAP_ROOT/cli"
LIFE_FLEET="$MAP_ROOT/life"
WEB_FLEET="$MAP_ROOT/web"
CLI_STATE="$MAP_ROOT/cli.state"
LIFE_STATE="$MAP_ROOT/life.state"
WEB_STATE="$MAP_ROOT/web.state"
CLI_HOST=mapbox
LIFE_HOST=othernode
MARKER_DIR="$MAP_ROOT/marker"

# STRATUM_MAP_ONLY limits the run to the named rows ("ID" or "ID SURFACE"),
# for a mutation check that needs one row's verdict. With no filter every
# row runs.
MAP_ONLY="${STRATUM_MAP_ONLY:-}"
map_wanted() {
  [ -z "$MAP_ONLY" ] && return 0
  local id="$1" surface="${2:-}" m=" $MAP_ONLY "
  # An "ID SURFACE" entry selects exactly that surface.
  if [ -n "$surface" ]; then
    case "$m" in
      *" $id $surface "*) return 0 ;;
    esac
  fi
  # An ID followed by a surface word was qualified, so the surfaces it
  # did not name stay out; a bare ID selects every surface.
  case "$m" in
    *" $id CLI "*|*" $id MCP "*|*" $id WEB "*)
      return 1 ;;
    *" $id "*)
      return 0 ;;
  esac
  return 1
}

VERDICT=""
NOTE=""
MAP_OUT=""
MAP_CODE=0
STEP_N=0

# What the row that is running opened, so it can be closed again. A
# row can fail at any point, and a live run drives a real machine, so
# the cleanup happens where every row passes through, not at the end of
# a row body.
MAP_SESSION_ID=""
MAP_SESSION_HOLDER=""
MAP_SESSION_KIND=""

# The rows, collected as they are decided and printed at the end.
ROWS_ID=()
ROWS_SURFACE=()
ROWS_VERDICT=()
ROWS_MODE=()
ROWS_NOTE=()

verdict_pass() { VERDICT=PASS; NOTE="$1"; }
verdict_fail() { VERDICT=FAIL; NOTE="$1"; }
verdict_blocked() { VERDICT=BLOCKED; NOTE="$1"; }

# row <id> <surface> - finish the row that is being decided. A row the
# filter leaves out is not recorded at all, so the table only holds the
# rows that ran.
row() {
  map_wanted "$1" "$2" || { VERDICT=""; NOTE=""; return 0; }
  ROWS_ID+=("$1")
  ROWS_SURFACE+=("$2")
  ROWS_VERDICT+=("$VERDICT")
  ROWS_MODE+=("$MODE")
  ROWS_NOTE+=("$NOTE")
  VERDICT=""
  NOTE=""
  # The cleanup runs here, where every row passes through, so a row
  # that failed half way still closes what it opened. It runs after the
  # verdict is recorded, so closing the session cannot change it.
  map_session_cleanup
}

# map_out_is <text> - true when the last command's stdout holds the text.
map_out_is() { case "$MAP_OUT" in *"$1"*) return 0 ;; *) return 1 ;; esac; }

# map_run <step> -- <cmd...> - run a command and keep its stdout in
# MAP_OUT and its exit code in MAP_CODE. The command, its stdout, its
# stderr and its exit code all land in the evidence directory.
map_run() {
  local step="$1"; shift
  [ "${1:-}" = "--" ] && shift
  MAP_CODE=0
  MAP_OUT="$(run "$MAP" "$step" -- "$@" 2>/dev/null)" || MAP_CODE=$?
  return 0
}

# map_provider_state <state-file> <name> - the state the stand-in
# provider holds for one machine, or "absent".
map_provider_state() {
  local file="$1" name="$2" line
  if [ ! -f "$file" ]; then
    printf 'absent'
    return 0
  fi
  line="$(grep -E "^${name} " "$file" | tail -1 || true)"
  if [ -z "$line" ]; then
    printf 'absent'
  else
    printf '%s' "${line#* }"
  fi
}

# map_live_remote <host> - the remote state stratum's inventory reports
# for one machine on the live fleet, read through `inventory --json`
# from the provider's own list. Prints running, stopped, present or
# missing; prints error when the inventory itself failed.
map_live_remote() {
  local host="$1"
  map_run live-inventory-remote -- "$STRATUM_BIN" inventory "$CLI_FLEET" \
    --host "$host" --json
  if [ "$MAP_CODE" != 0 ]; then
    printf 'error'
    return 0
  fi
  printf '%s\n' "$MAP_OUT" | grep -oE '"remote": *"[a-z]+"' | head -1 |
    sed -E 's/.*"([a-z]+)"$/\1/'
}

# map_live_state <host> - the state stratum's own status report gives one
# machine on the live fleet, from `status --live --json`.
map_live_state() {
  local host="$1"
  map_run live-status-state -- "$STRATUM_BIN" status "$CLI_FLEET" \
    --live --host "$host" --json
  if [ "$MAP_CODE" != 0 ]; then
    printf 'error'
    return 0
  fi
  printf '%s\n' "$MAP_OUT" | grep -oE '"state": *"[a-z]+"' | head -1 |
    sed -E 's/.*"([a-z]+)"$/\1/'
}

# map_live_ref <pattern> - the first @eN ref on a snapshot line matching
# the pattern, from the last command's output. Refs are re-issued on
# each mutation, so this is read live before every action.
map_live_ref() {
  printf '%s\n' "$MAP_OUT" | grep -E "$1" | grep -oE '@e[0-9]+' | head -1
}

# map_live_ensure_running <host> - make sure the named machine is up and
# print the state it is in. A machine the provider has suspended is
# resumed; one that is already running, or the operator's own host, is
# left alone. Prints the state it ended in, so a caller can say which.
map_live_ensure_running() {
  local host="$1" state
  state="$(map_live_remote "$host")"
  case "$state" in
    running|local)
      printf '%s' "$state"
      return 0
      ;;
    stopped|present)
      ;;
    *)
      printf '%s' "$state"
      return 1
      ;;
  esac
  map_run live-ensure-running -- "$STRATUM_BIN" start "$CLI_FLEET" --host "$host"
  if [ "$MAP_CODE" != 0 ]; then
    printf 'start-failed'
    return 1
  fi
  state="$(map_live_remote "$host")"
  printf '%s' "$state"
  [ "$state" = running ]
}

# map_write_agentdevice <dir> - the stand-in for the agent-device
# component.
#
# The real component installs an npm package, which a check cannot do
# offline and does not need to: the web rows check the web surface, not
# the installer. This one is named agent-device because that is the name
# the web surface looks for, and its install script leaves a file behind
# so a check can see that it ran.
map_write_agentdevice() {
  local dir="$1"
  mkdir -p "$dir/components/agent-device"
  cat > "$dir/components/agent-device/component.toml" <<'EOF' || return 1
name = "agent-device"
description = "Verification fixture component: the stand-in for the agent-device installer."
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
uninstall = "uninstall.sh"
probe = "true"
EOF
  cat > "$dir/components/agent-device/install.sh" <<'EOF' || return 1
#!/usr/bin/env bash
set -euo pipefail
echo "agent-device installed" > "$STRATUM_MARKER_DIR/agent-device.txt"
EOF
  cat > "$dir/components/agent-device/uninstall.sh" <<'EOF' || return 1
#!/usr/bin/env bash
set -euo pipefail
rm -f "$STRATUM_MARKER_DIR/agent-device.txt"
EOF
  chmod +x "$dir/components/agent-device/install.sh" "$dir/components/agent-device/uninstall.sh" || return 1
}

# map_build_fleet <dir> <machine> <component> - a fleet config directory
# whose one machine sits on the stand-in origin.
#
# The component is "marker" for a fleet that only has to install
# something offline, and "agent-device" for the fleet the web surface
# reads: the web surface offers a browser session only for a machine
# that declares agent-device.
map_build_fleet() {
  local dir="$1" machine="$2" component="$3"
  mkdir -p "$dir"/{origins,components,clients,schema} || return 1
  cp -R "$STRATUM_REPO/config/schema/." "$dir/schema/" || return 1
  cp -R "$SCRIPT_DIR/fake/fakebox" "$dir/origins/" || return 1
  if [ "$component" = "agent-device" ]; then
    map_write_agentdevice "$dir" || return 1
  else
    cp -R "$FIXTURE/components/marker" "$dir/components/" || return 1
  fi
  cat > "$dir/config.toml" <<EOF || return 1
[kit]
version = 1
default_runtime = "bare"

[origins.lab]
type = "fakebox"

[machines.$machine]
origin = "lab"
components = ["$component"]

[secrets]
EOF
  echo '{}' > "$dir/auth.json" || return 1
}

# map_fake_path <state-dir> - put the stand-ins for pi and agent-device on
# the PATH that the binary, the origin plugin and the machine inherit.
# The stand-ins keep their own state, so it gets a directory of its own
# that no other fleet reads.
map_fake_path() {
  local bin="$RUN_DIR/fakebin" state="$1"
  mkdir -p "$bin" "$state" || return 1
  cp "$SCRIPT_DIR/fake/pi" "$bin/pi" || return 1
  cp "$SCRIPT_DIR/fake/agent-device" "$bin/agent-device" || return 1
  chmod +x "$bin/pi" "$bin/agent-device" || return 1
  export PATH="$bin:$PATH"
  export STRATUM_FAKE_DEVICE_STATE="$state/device.state"
}

# map_use <fleet> <state-file> - point the CLI at a fleet and at the
# stand-in provider's fleet file for it.
map_use() {
  export STRATUM_CONFIG_DIR="$1"
  export STRATUM_FAKE_FLEET_STATE="$2"
  export STRATUM_MARKER_DIR="$MARKER_DIR"
}

# map_session_open <kind> <name> [extra args...] - open a session and
# print "<id> <holder>". The holder is what lets the caller feed the
# session: the input is ignored for a caller that does not hold it.
map_session_open() {
  local kind="$1" name="$2"; shift 2
  STEP_N=$((STEP_N + 1))
  map_run "session-open-$kind-$STEP_N" -- "$STRATUM_BIN" session open \
    --host "${MAP_SESSION_HOST:-$CLI_HOST}" --kind "$kind" --name "$name" "$@"
  if [ "$MAP_CODE" != 0 ]; then
    return 1
  fi
  printf '%s %s' "$(printf '%s\n' "$MAP_OUT" | sed -n 1p)" "$(printf '%s\n' "$MAP_OUT" | sed -n 2p)"
}

# map_session_input <id> <holder> <words...> - feed a session and leave
# what the command printed in MAP_OUT.
map_session_input() {
  local id="$1" holder="$2"; shift 2
  STEP_N=$((STEP_N + 1))
  map_run "session-input-$STEP_N" -- "$STRATUM_BIN" session input "$id" \
    --holder "$holder" -- "$@"
}

# map_session_remember <id> <holder> <kind> - keep what a row opened.
# map_session_open runs in a command substitution, so the ids it prints
# have to be kept by the caller that read them.
map_session_remember() {
  MAP_SESSION_ID="$1"
  MAP_SESSION_HOLDER="$2"
  MAP_SESSION_KIND="$3"
}

# map_session_cleanup - close what the row that just ran left open.
#
# A browser or device session holds a real session on a real machine, so
# that one is ended there first; then the stratum session itself is
# closed. Nothing is left running on the machine the check drove.
map_session_cleanup() {
  [ -n "$MAP_SESSION_ID" ] || return 0
  case "$MAP_SESSION_KIND" in
    browser|device)
      map_session_input "$MAP_SESSION_ID" "$MAP_SESSION_HOLDER" close
      ;;
  esac
  map_run session-close -- "$STRATUM_BIN" session close "$MAP_SESSION_ID" \
    --holder "$MAP_SESSION_HOLDER"
  MAP_SESSION_ID=""
  MAP_SESSION_HOLDER=""
  MAP_SESSION_KIND=""
}

# map_mcp <step> <fleet> [extra args...] - feed JSON-RPC requests (on
# stdin) to the MCP server and keep the answers in MAP_OUT, one JSON
# object per line. Extra args reach `stratum mcp` (for example --host).
map_mcp() {
  local step="$1" fleet="$2"; shift 2
  local req="$RUN_DIR/mcp-$step.req.jsonl"
  cat > "$req"
  map_run "$step" -- "$STRATUM_BIN" mcp "$fleet" "$@" < "$req"
}

# mcp_answer <id> - the answer to request <id> from the last MCP run.
mcp_answer() {
  local id="$1" line
  line="$(printf '%s\n' "$MAP_OUT" | sed -n "${id}p")"
  case "$line" in
    *"\"id\":$id"*) printf '%s' "$line" ;;
    *) printf '%s\n' "$MAP_OUT" | grep -F "\"id\":$id" | tail -1 ;;
  esac
}

# mcp_tool_names <answer> - the tool names in a tools/list answer, one per
# line. The name is read from the tool definition itself: the answer also
# holds the schema properties, and a property called "name" is not a tool.
mcp_tool_names() {
  printf '%s\n' "$1" |
    grep -o '"name":"[a-z0-9_]*","description"' |
    sed 's/"name":"//; s/","description"//'
}

# mcp_ok <answer> - the answer is a tool call that worked: it is there, it
# is not an error, and it carries the tool's typed answer.
mcp_ok() {
  case "$1" in
    '') return 1 ;;
    *'"isError":true'*) return 1 ;;
    *'"structuredContent"'*) return 0 ;;
  esac
  return 1
}

# mcp_refused <answer> <tool> - the answer is a refusal that names the
# tool it refused. A refusal that names no tool says nothing about that
# tool, so it does not count as one.
mcp_refused() {
  case "$1" in
    *'"isError":true'*) ;;
    *) return 1 ;;
  esac
  case "$1" in
    *"unknown tool"*"$2"*) return 0 ;;
  esac
  return 1
}

# mcp_dep2_check <tools> <started> <stopped> <created> <deleted> - the
# DEP-2 MCP row's judgement, shared by the fake row and the live row.
#
# The tools are read from the tool definitions, not from a word somewhere
# in the answer: the schema properties and the descriptions are in there
# too, and a word in a description is not a tool. A call that worked
# carries its typed answer; a call that was refused says which tool it
# refused. Anything else is not evidence either way.
mcp_dep2_check() {
  local tools="$1" started="$2" stopped="$3" created="$4" deleted="$5" names
  names="$(mcp_tool_names "$tools")"
  case "$names" in
    *start_machine*) ;;
    *) verdict_fail "the MCP server does not offer start_machine"; return 1 ;;
  esac
  case "$names" in
    *stop_machine*) ;;
    *) verdict_fail "the MCP server does not offer stop_machine"; return 1 ;;
  esac
  case "$names" in
    *create_machine*|*delete_machine*)
      verdict_fail "the MCP server offers a tool that creates or deletes a machine"
      return 1
      ;;
  esac
  if ! mcp_ok "$started"; then
    verdict_fail "start_machine did not come back as a result"
    return 1
  fi
  if ! mcp_ok "$stopped"; then
    verdict_fail "stop_machine did not come back as a result"
    return 1
  fi
  if ! mcp_refused "$created" create_machine; then
    verdict_fail "the MCP server answered create_machine instead of refusing it"
    return 1
  fi
  if ! mcp_refused "$deleted" delete_machine; then
    verdict_fail "the MCP server answered delete_machine instead of refusing it"
    return 1
  fi
  return 0
}

# mcp_browser_tool <name> - the tool name is a browser tool: it names a
# browser and it does not name a device.
#
# The browser row and the device row must not cross: a tool that takes a
# screenshot of a phone's screen is a device tool, and a tool that drives
# a browser is not one. Each row therefore refuses a name that the other
# row would accept.
mcp_browser_tool() {
  case "$1" in
    *browser*|*playwright*|*chromium*|*chrome*) ;;
    *) return 1 ;;
  esac
  case "$1" in
    *device*|*adb*|*android*|*emulator*|*phone*) return 1 ;;
  esac
  return 0
}

# mcp_device_tool <name> - the tool name is a device tool: it names a
# device and it does not name a browser.
mcp_device_tool() {
  case "$1" in
    *device*|*adb*|*android*|*emulator*|*phone*) ;;
    *) return 1 ;;
  esac
  case "$1" in
    *browser*|*playwright*|*chromium*|*chrome*) return 1 ;;
  esac
  return 0
}

# map_live_or_blocked <what> - in live mode a row that needs the
# stand-in says so and stops. It never counts as a pass.
map_live_or_blocked() {
  if [ "$MODE" = live ]; then
    verdict_blocked "$1"
    return 1
  fi
  return 0
}

# map_pairs - every ID and surface the map has a row for, one per line.
# The live rows and the expected row count both come from here, so a
# filter cannot leave the two out of step.
map_pairs() {
  cat <<'MAPPAIRS'
DEP-1 CLI
DEP-1 WEB
DEP-2 CLI
DEP-2 MCP
DEP-2 WEB
AGT-1 CLI
AGT-1 WEB
BRW-1 CLI
BRW-1 MCP
BRW-1 WEB
DEV-1 CLI
DEV-1 MCP
DEV-1 WEB
DSK-1 CLI
DSK-1 WEB
BOX-1 CLI
BOX-1 WEB
GUI-1 MCP
UX-1 WEB
MAPPAIRS
}

# map_expected_rows - how many rows this run owes a verdict for.
map_expected_rows() {
  local id surface n=0
  while read -r id surface; do
    if map_wanted "$id" "$surface"; then
      n=$((n + 1))
    fi
  done < <(map_pairs)
  printf '%s\n' "$n"
}

# ---------------------------------------------------------------------
# The rows.
# ---------------------------------------------------------------------

# DEP-1, CLI, live: plan, apply and status --live agree on one host of
# the live fleet. The state is read from `status --live --json`, not
# from a summary string shaped like the fake fleet's.
row_dep1_cli_live() {
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_run dep1-plan -- "$STRATUM_BIN" plan "$CLI_FLEET" --host "$LIVE_HOST_DEP1"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "plan exited $MAP_CODE"
    return
  fi
  if ! map_out_is "$LIVE_HOST_DEP1"; then
    verdict_fail "plan did not name $LIVE_HOST_DEP1"
    return
  fi

  map_run dep1-apply -- "$STRATUM_BIN" apply "$CLI_FLEET" --host "$LIVE_HOST_DEP1"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "apply exited $MAP_CODE"
    return
  fi

  if [ "$(map_live_state "$LIVE_HOST_DEP1")" != ok ]; then
    verdict_fail "status --live does not report $LIVE_HOST_DEP1 as ok after apply"
    return
  fi
  verdict_pass "plan, apply and status --live agree on $LIVE_HOST_DEP1"
}

# DEP-1, CLI: plan then apply succeeds and status --live agrees.
row_dep1_cli() {
  if [ "$MODE" = live ]; then
    row_dep1_cli_live
    return
  fi
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_run dep1-plan -- "$STRATUM_BIN" plan "$CLI_FLEET"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "plan exited $MAP_CODE"
    return
  fi
  if ! map_out_is "$CLI_HOST"; then
    verdict_fail "plan did not name $CLI_HOST"
    return
  fi

  map_run dep1-apply -- "$STRATUM_BIN" apply "$CLI_FLEET"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "apply exited $MAP_CODE"
    return
  fi
  if [ ! -f "$MARKER_DIR/marker.txt" ]; then
    verdict_fail "apply exited 0 but the marker component left no file"
    return
  fi

  map_run dep1-status -- "$STRATUM_BIN" status --live
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "status --live exited $MAP_CODE"
    return
  fi
  if ! map_out_is "1 machine(s), 1 ok."; then
    verdict_fail "status --live did not agree with the applied fleet"
    return
  fi
  verdict_pass "plan, apply and status --live agree on $CLI_HOST"
}

# DEP-2, CLI, live: start, stop and delete, against the provider's own
# list. The host is deleted, so it must be named on purpose
# (STRATUM_LIVE_HOST_DEP2), be a different machine from the shared live
# host, and sit on an owned origin; stratum itself refuses an adopted
# machine, and that refusal is the verdict.
row_dep2_cli_live() {
  if [ -z "$LIVE_HOST_DEP2" ]; then
    verdict_blocked "DEP-2 CLI needs STRATUM_LIVE_HOST_DEP2: a disposable machine on an owned origin, which the check deletes"
    return
  fi
  if [ "$LIVE_HOST_DEP2" = "$LIVE_HOST" ]; then
    verdict_blocked "STRATUM_LIVE_HOST_DEP2 must differ from STRATUM_LIVE_HOST: the check deletes it"
    return
  fi
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_run dep2-apply -- "$STRATUM_BIN" apply "$CLI_FLEET" --host "$LIVE_HOST_DEP2"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "apply exited $MAP_CODE"
    return
  fi

  map_run dep2-start -- "$STRATUM_BIN" start "$CLI_FLEET" --host "$LIVE_HOST_DEP2"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "start exited $MAP_CODE"
    return
  fi
  if [ "$(map_live_remote "$LIVE_HOST_DEP2")" != running ]; then
    verdict_fail "the provider does not hold $LIVE_HOST_DEP2 as running after start"
    return
  fi

  map_run dep2-stop -- "$STRATUM_BIN" stop "$CLI_FLEET" --host "$LIVE_HOST_DEP2" --yes
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "stop exited $MAP_CODE"
    return
  fi
  if [ "$(map_live_remote "$LIVE_HOST_DEP2")" != stopped ]; then
    verdict_fail "the provider does not hold $LIVE_HOST_DEP2 as stopped after stop"
    return
  fi

  map_run dep2-inventory -- "$STRATUM_BIN" inventory "$CLI_FLEET" --host "$LIVE_HOST_DEP2"
  if ! map_out_is "1 machine(s)" || ! map_out_is "1 present"; then
    verdict_fail "stratum's own inventory does not hold $LIVE_HOST_DEP2 as present"
    return
  fi

  map_run dep2-delete -- "$STRATUM_BIN" delete "$CLI_FLEET" --host "$LIVE_HOST_DEP2" --yes
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "delete exited $MAP_CODE"
    return
  fi
  map_run dep2-inventory-after -- "$STRATUM_BIN" inventory "$CLI_FLEET" --host "$LIVE_HOST_DEP2"
  if ! map_out_is "1 machine(s), 1 missing."; then
    verdict_fail "stratum's own inventory does not report $LIVE_HOST_DEP2 as missing"
    return
  fi
  verdict_pass "start, stop and delete agree with the provider's own list on $LIVE_HOST_DEP2"
}

# DEP-2, CLI: start, stop and delete, against the provider's own list.
row_dep2_cli() {
  if [ "$MODE" = live ]; then
    row_dep2_cli_live
    return
  fi
  map_use "$LIFE_FLEET" "$LIFE_STATE"
  map_run dep2-apply -- "$STRATUM_BIN" apply "$LIFE_FLEET"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "apply exited $MAP_CODE"
    return
  fi

  map_run dep2-start -- "$STRATUM_BIN" start "$LIFE_FLEET" --host "$LIFE_HOST"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "start exited $MAP_CODE"
    return
  fi
  if [ "$(map_provider_state "$LIFE_STATE" "$LIFE_HOST")" != running ]; then
    verdict_fail "the provider does not hold $LIFE_HOST as running after start"
    return
  fi

  map_run dep2-stop -- "$STRATUM_BIN" stop "$LIFE_FLEET" --host "$LIFE_HOST" --yes
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "stop exited $MAP_CODE"
    return
  fi
  if [ "$(map_provider_state "$LIFE_STATE" "$LIFE_HOST")" != stopped ]; then
    verdict_fail "the provider does not hold $LIFE_HOST as stopped after stop"
    return
  fi

  map_run dep2-inventory -- "$STRATUM_BIN" inventory "$LIFE_FLEET" --host "$LIFE_HOST"
  # The summary names the machine and says how many are present. The two
  # are read apart: a provider that also counts running or stopped
  # machines adds a third part, and the row is about the presence of
  # this one, not about the shape of the whole line.
  if ! map_out_is "1 machine(s)" || ! map_out_is "1 present"; then
    verdict_fail "stratum's own inventory does not hold $LIFE_HOST as present"
    return
  fi

  map_run dep2-delete -- "$STRATUM_BIN" delete "$LIFE_FLEET" --host "$LIFE_HOST" --yes
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "delete exited $MAP_CODE"
    return
  fi
  if [ "$(map_provider_state "$LIFE_STATE" "$LIFE_HOST")" != absent ]; then
    verdict_fail "the provider still holds $LIFE_HOST after delete"
    return
  fi
  map_run dep2-inventory-after -- "$STRATUM_BIN" inventory "$LIFE_FLEET" --host "$LIFE_HOST"
  if ! map_out_is "1 machine(s), 1 missing."; then
    verdict_fail "stratum's own inventory does not report $LIFE_HOST as missing"
    return
  fi
  verdict_pass "start, stop and delete agree with the provider's own list"
}

# DEP-2, MCP, live: start and stop work, create and delete are refused,
# and the host is put back the way it was found. The host's remote state
# is read before the run and restored after it, so a host that was
# stopped stays stopped.
row_dep2_mcp_live() {
  local tools started stopped created deleted restored before
  map_use "$CLI_FLEET" "$CLI_STATE"
  before="$(map_live_remote "$LIVE_HOST_MCP")"
  # Unquoted heredoc: LIVE_HOST_MCP expands into the request bodies.
  map_mcp dep2-mcp-live "$CLI_FLEET" --host "$LIVE_HOST_MCP" <<EOF
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"start_machine","arguments":{"host":"$LIVE_HOST_MCP"}}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"stop_machine","arguments":{"host":"$LIVE_HOST_MCP"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"create_machine","arguments":{"host":"$LIVE_HOST_MCP"}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"delete_machine","arguments":{"host":"$LIVE_HOST_MCP"}}}
EOF
  tools="$(mcp_answer 2)"
  started="$(mcp_answer 3)"
  stopped="$(mcp_answer 4)"
  created="$(mcp_answer 5)"
  deleted="$(mcp_answer 6)"

  if ! mcp_dep2_check "$tools" "$started" "$stopped" "$created" "$deleted"; then
    return
  fi

  # Restore the state the host was found in. A host that was running or
  # present is started again; one that was stopped is stopped again. A
  # host in any other state is left alone and the row says so.
  restored=""
  case "$before" in
    running|present)
      map_mcp dep2-mcp-live-restore "$CLI_FLEET" --host "$LIVE_HOST_MCP" <<EOF
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{"host":"$LIVE_HOST_MCP"}}}
EOF
      restored="$(mcp_answer 1)"
      case "$restored" in
        *'"isError":true'*)
          verdict_fail "the host was running before the check and start_machine could not restore it"
          return
          ;;
      esac
      ;;
    stopped)
      map_mcp dep2-mcp-live-restore "$CLI_FLEET" --host "$LIVE_HOST_MCP" <<EOF
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"stop_machine","arguments":{"host":"$LIVE_HOST_MCP"}}}
EOF
      restored="$(mcp_answer 1)"
      case "$restored" in
        *'"isError":true'*)
          verdict_fail "the host was stopped before the check and stop_machine could not restore it"
          return
          ;;
      esac
      ;;
  esac
  verdict_pass "start and stop work, create and delete are refused, and $LIVE_HOST_MCP is restored"
}

# DEP-2, MCP: start and stop work, create and delete are refused.
row_dep2_mcp() {
  if [ "$MODE" = live ]; then
    row_dep2_mcp_live
    return
  fi
  local tools started stopped created deleted
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_mcp dep2-mcp "$CLI_FLEET" <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"start_machine","arguments":{"host":"mapbox"}}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"stop_machine","arguments":{"host":"mapbox"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"create_machine","arguments":{"host":"mapbox"}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"delete_machine","arguments":{"host":"mapbox"}}}
EOF
  tools="$(mcp_answer 2)"
  started="$(mcp_answer 3)"
  stopped="$(mcp_answer 4)"
  created="$(mcp_answer 5)"
  deleted="$(mcp_answer 6)"

  if ! mcp_dep2_check "$tools" "$started" "$stopped" "$created" "$deleted"; then
    return
  fi
  verdict_pass "start and stop work, and create and delete are refused"
}

# AGT-1, CLI, live: send a message, the agent on that machine replies.
# The proof is a unique token in the prompt that must come back in the
# session's recorded event stream, so the check can only pass when the
# round trip really happened.
row_agt1_cli_live() {
  local pair id holder token state extra=()
  map_use "$CLI_FLEET" "$CLI_STATE"
  MAP_SESSION_HOST="$LIVE_HOST_AGENT"
  state="$(map_live_ensure_running "$LIVE_HOST_AGENT")"
  if [ "$state" != running ] && [ "$state" != local ]; then
    verdict_fail "the agent machine $LIVE_HOST_AGENT is $state, not running"
    return
  fi
  token="STRATUM-LIVE-AGT-$(date +%s)"
  if [ -n "$LIVE_AGENT_COMMAND" ]; then
    extra=(--command "$LIVE_AGENT_COMMAND")
  fi
  pair="$(map_session_open agent "liveagt-$(date +%s)" "${extra[@]}")" || {
    verdict_fail "the CLI refused to open an agent session"
    return
  }
  id="${pair%% *}"
  holder="${pair#* }"
  map_session_remember "$id" "$holder" agent

  map_session_input "$id" "$holder" "Reply with exactly the token $token and nothing else."
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the agent session's input exited $MAP_CODE"
    return
  fi

  map_run agt1-show -- "$STRATUM_BIN" session show "$id" --json
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "session show exited $MAP_CODE"
    return
  fi
  if ! map_out_is "$token"; then
    verdict_fail "the agent did not reply with the token it was sent"
    return
  fi
  verdict_pass "the agent on $LIVE_HOST_AGENT replied with the token, recorded in the session"
}

# AGT-1, CLI: send a message, the agent on that machine replies.
row_agt1_cli() {
  if [ "$MODE" = live ]; then
    row_agt1_cli_live
    return
  fi
  local pair id holder
  map_use "$CLI_FLEET" "$CLI_STATE"
  pair="$(map_session_open agent mapagent)" || {
    verdict_fail "the CLI refused to open an agent session"
    return
  }
  id="${pair%% *}"
  holder="${pair#* }"
  map_session_remember "$id" "$holder" agent

  map_session_input "$id" "$holder" "hello from the map check"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the agent session's input exited $MAP_CODE"
    return
  fi
  if ! map_out_is "AGENT-REPLY: hello from the map check"; then
    verdict_fail "the agent did not reply with the message it was sent"
    return
  fi

  map_run agt1-show -- "$STRATUM_BIN" session show "$id" --json
  if ! map_out_is "AGENT-REPLY: hello from the map check"; then
    verdict_fail "the reply is not recorded in the session's event stream"
    return
  fi
  verdict_pass "the agent replied and the reply is recorded in the session"
}

# BRW-1, CLI, live: drive a real browser session on the named machine.
# The proof is a data: URL whose button rewrites its heading to
# "clicked:<typed text>", so the pass needs open, snapshot, click, type
# and a re-read all to work against the real agent-device.
row_brw1_cli_live() {
  local pair id holder page token shot field btn ref state
  map_use "$CLI_FLEET" "$CLI_STATE"
  MAP_SESSION_HOST="$LIVE_HOST_BROWSER"
  state="$(map_live_ensure_running "$LIVE_HOST_BROWSER")"
  if [ "$state" != running ] && [ "$state" != local ]; then
    verdict_fail "the browser machine $LIVE_HOST_BROWSER is $state, not running"
    return
  fi
  page='data:text/html,<html><body><h1 id=t>stratum-web-proof</h1><label for=f>msg</label><input id=f type=text><button id=b onclick="document.getElementById(%27t%27).textContent=%27clicked:%27+document.getElementById(%27f%27).value">Go</button></body></html>'
  token="stratum-live-web-$(date +%s)"
  pair="$(map_session_open browser "livebrw-$(date +%s)")" || {
    verdict_fail "the CLI refused to open a browser session on $LIVE_HOST_BROWSER"
    return
  }
  id="${pair%% *}"
  holder="${pair#* }"
  map_session_remember "$id" "$holder" browser

  map_session_input "$id" "$holder" open "$page"
  if ! map_out_is "Opened"; then
    verdict_fail "the browser did not open the proof page"
    return
  fi

  map_session_input "$id" "$holder" snapshot
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the browser snapshot exited $MAP_CODE"
    return
  fi
  field="$(map_live_ref 'text-field')"
  if [ -z "$field" ]; then
    verdict_fail "the snapshot named no editable field on the proof page"
    return
  fi

  map_session_input "$id" "$holder" click "$field"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the click on the text field exited $MAP_CODE"
    return
  fi
  map_session_input "$id" "$holder" type "$token"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "typing the proof text exited $MAP_CODE"
    return
  fi

  map_session_input "$id" "$holder" snapshot
  btn="$(map_live_ref '\[button\]')"
  if [ -z "$btn" ]; then
    verdict_fail "the snapshot after typing named no button on the proof page"
    return
  fi
  map_session_input "$id" "$holder" click "$btn"
  map_session_input "$id" "$holder" snapshot
  if ! map_out_is "clicked:$token"; then
    verdict_fail "the page's own heading did not read back clicked:$token, so the click or the typed text did not land"
    return
  fi

  shot="/tmp/stratum-map-brw1-$$.png"
  map_session_input "$id" "$holder" screenshot "$shot"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the screenshot command exited $MAP_CODE"
    return
  fi
  map_run brw1-shot -- "$STRATUM_BIN" exec "$CLI_FLEET" --host "$LIVE_HOST_BROWSER" -- sh -c "test -s $shot && echo SHOT-OK"
  if ! map_out_is "SHOT-OK"; then
    verdict_fail "the screenshot did not land on $LIVE_HOST_BROWSER at $shot"
    return
  fi
  verdict_pass "open, click, type and screenshot all worked on $LIVE_HOST_BROWSER's real browser"
}

# BRW-1, CLI: see the screen, click, type and see the change.
row_brw1_cli() {
  if [ "$MODE" = live ]; then
    row_brw1_cli_live
    return
  fi
  local pair id holder shot
  map_use "$CLI_FLEET" "$CLI_STATE"
  pair="$(map_session_open browser mapbrowse)" || {
    verdict_fail "the CLI refused to open a browser session"
    return
  }
  id="${pair%% *}"
  holder="${pair#* }"
  map_session_remember "$id" "$holder" browser

  map_session_input "$id" "$holder" snapshot
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the browser session's snapshot exited $MAP_CODE"
    return
  fi
  if ! map_out_is "SNAPSHOT fake browser page"; then
    verdict_fail "the browser session did not report the screen"
    return
  fi

  map_session_input "$id" "$holder" click "@e2"
  if ! map_out_is "CLICKED @e2"; then
    verdict_fail "the click did not report the element it hit"
    return
  fi

  map_session_input "$id" "$holder" type "hello browser"
  map_session_input "$id" "$holder" "get text"
  if ! map_out_is "TEXT hello browser"; then
    verdict_fail "the typed text did not come back"
    return
  fi

  map_session_input "$id" "$holder" snapshot
  if ! map_out_is "click @e2"; then
    verdict_fail "the click is not visible in the screen the session reads back"
    return
  fi

  shot="$RUN_DIR/brw1-screen.png"
  map_session_input "$id" "$holder" screenshot "$shot"
  if [ ! -s "$shot" ]; then
    verdict_fail "the screen was not captured to a file"
    return
  fi
  verdict_pass "the screen is readable, a click and a typed text both change it"
}

# BRW-1, MCP: the same actions, over MCP.
row_brw1_mcp() {
  local tools names name
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_mcp brw1-mcp "$CLI_FLEET" <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
EOF
  tools="$(mcp_answer 2)"
  names="$(mcp_tool_names "$tools")"
  for name in $names; do
    if mcp_browser_tool "$name"; then
      verdict_pass "the MCP server offers the tool $name, which drives the browser"
      return
    fi
  done
  verdict_fail "the MCP server has no browser tool, so it cannot show or drive a screen"
}

# DEV-1, CLI, live: drive a real device session on the named machine.
# The proof needs a booted Android target on the remote host, an app the
# agent-device can open, and a snapshot ref that survives a tap and a
# typed token read back from the screen's own text.
row_dev1_cli_live() {
  local pair id holder token ref shot state
  map_use "$CLI_FLEET" "$CLI_STATE"
  MAP_SESSION_HOST="$LIVE_HOST_DEVICE"
  state="$(map_live_ensure_running "$LIVE_HOST_DEVICE")"
  if [ "$state" != running ] && [ "$state" != local ]; then
    verdict_fail "the device machine $LIVE_HOST_DEVICE is $state, not running"
    return
  fi
  token="stratum-live-device-$(date +%s)"
  pair="$(map_session_open device "lifedev-$(date +%s)" --command agent-device)" || {
    verdict_fail "the CLI refused to open a device session on $LIVE_HOST_DEVICE"
    return
  }
  id="${pair%% *}"
  holder="${pair#* }"
  map_session_remember "$id" "$holder" device

  map_session_input "$id" "$holder" devices
  if [ "$MAP_CODE" != 0 ] || ! map_out_is "booted=true" && ! printf '%s\n' "$MAP_OUT" | grep -qiE 'android|redroid'; then
    verdict_fail "no booted Android device is visible on $LIVE_HOST_DEVICE"
    return
  fi

  map_session_input "$id" "$holder" open com.android.settings
  if ! map_out_is "Opened"; then
    verdict_fail "the device did not open com.android.settings"
    return
  fi

  map_session_input "$id" "$holder" snapshot
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the device snapshot exited $MAP_CODE"
    return
  fi
  ref="$(map_live_ref 'editable|text-field')"
  if [ -z "$ref" ]; then
    verdict_fail "the snapshot named no editable field on the device screen"
    return
  fi

  map_session_input "$id" "$holder" click "$ref"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the tap on $ref exited $MAP_CODE"
    return
  fi
  map_session_input "$id" "$holder" type "$token"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "typing on the device exited $MAP_CODE"
    return
  fi

  map_session_input "$id" "$holder" snapshot
  if ! map_out_is "$token"; then
    verdict_fail "the typed token did not come back on the device screen"
    return
  fi

  map_session_input "$id" "$holder" "gesture pan 360 900 0 -500"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the swipe exited $MAP_CODE"
    return
  fi

  shot="/tmp/stratum-map-dev1-$$.png"
  map_session_input "$id" "$holder" screenshot "$shot"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the screenshot command exited $MAP_CODE"
    return
  fi
  map_run dev1-shot -- "$STRATUM_BIN" exec "$CLI_FLEET" --host "$LIVE_HOST_DEVICE" -- sh -c "test -s $shot && echo SHOT-OK"
  if ! map_out_is "SHOT-OK"; then
    verdict_fail "the screenshot did not land on $LIVE_HOST_DEVICE at $shot"
    return
  fi
  verdict_pass "device list, open, tap, type, swipe and screenshot all worked on $LIVE_HOST_DEVICE"
}

# DEV-1, CLI: see the screen, tap, swipe, type and see the change.
row_dev1_cli() {
  if [ "$MODE" = live ]; then
    row_dev1_cli_live
    return
  fi
  local pair id holder shot
  map_use "$CLI_FLEET" "$CLI_STATE"
  # The device surface drives the device with the same CLI as the browser
  # one, without the browser platform: the verb is the first word.
  pair="$(map_session_open device mapdev --command agent-device)" || {
    verdict_fail "the CLI refused to open a device session"
    return
  }
  id="${pair%% *}"
  holder="${pair#* }"
  map_session_remember "$id" "$holder" device

  map_session_input "$id" "$holder" snapshot
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the device session's snapshot exited $MAP_CODE"
    return
  fi
  if ! map_out_is "SNAPSHOT fake device screen"; then
    verdict_fail "the device session did not report the screen"
    return
  fi

  map_session_input "$id" "$holder" click "@e30"
  if ! map_out_is "CLICKED @e30"; then
    verdict_fail "the tap did not report the element it hit"
    return
  fi

  map_session_input "$id" "$holder" gesture pan 360 900 0 -500
  if ! map_out_is "GESTURE pan 360 900 0 -500"; then
    verdict_fail "the swipe did not report the gesture it made"
    return
  fi

  map_session_input "$id" "$holder" type "hello device"
  map_session_input "$id" "$holder" "get text"
  if ! map_out_is "TEXT hello device"; then
    verdict_fail "the typed text did not come back"
    return
  fi

  map_session_input "$id" "$holder" snapshot
  if ! map_out_is "gesture pan 360 900 0 -500"; then
    verdict_fail "the swipe is not visible in the screen the session reads back"
    return
  fi

  shot="$RUN_DIR/dev1-screen.png"
  map_session_input "$id" "$holder" screenshot "$shot"
  if [ ! -s "$shot" ]; then
    verdict_fail "the screen was not captured to a file"
    return
  fi
  verdict_pass "the screen is readable, a tap, a swipe and a typed text all change it"
}

# DEV-1, MCP: the same actions, over MCP.
row_dev1_mcp() {
  local tools names name
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_mcp dev1-mcp "$CLI_FLEET" <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
EOF
  tools="$(mcp_answer 2)"
  names="$(mcp_tool_names "$tools")"
  for name in $names; do
    if mcp_device_tool "$name"; then
      verdict_pass "the MCP server offers the tool $name, which drives a device"
      return
    fi
  done
  verdict_fail "the MCP server has no device tool, so it cannot show or drive a device screen"
}

# DSK-1, CLI: open or link a remote Linux desktop.
row_dsk1_cli() {
  local usage
  map_run dsk1-usage -- "$STRATUM_BIN"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the CLI printed no usage, so the verbs could not be read"
    return
  fi
  usage="$MAP_OUT"
  if printf '%s' "$usage" | grep -qiE 'desktop|vnc'; then
    verdict_pass "the CLI has a verb that opens a remote desktop"
    return
  fi
  verdict_fail "there is no desktop verb in the CLI: the instabox origin plugin has one below the CLI, but nothing opens or links it"
}

# BOX-1, CLI: a throwaway bash sandbox, one action.
row_box1_cli() {
  local usage
  map_run box1-usage -- "$STRATUM_BIN"
  if [ "$MAP_CODE" != 0 ]; then
    verdict_fail "the CLI printed no usage, so the verbs could not be read"
    return
  fi
  usage="$MAP_OUT"
  if printf '%s' "$usage" | grep -qiE 'sandbox'; then
    verdict_pass "the CLI has a verb that runs a throwaway sandbox"
    return
  fi
  verdict_fail "there is no sandbox verb in the CLI: plan, apply and exec all run on a machine that already exists"
}

# GUI-1, MCP: a screenshot returns as image content.
row_gui1_mcp() {
  local tools answer
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_mcp gui1-mcp "$CLI_FLEET" <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"mapbox","command":["echo","hello"]}}}
EOF
  tools="$(mcp_answer 2)"
  case "$tools" in
    *screenshot*|*image*|*screen*)
      verdict_pass "the MCP server offers a tool that returns a screenshot"
      return
      ;;
  esac
  answer="$(mcp_answer 3)"
  case "$answer" in
    *'"type":"image"'*) verdict_pass "the MCP server returns image content"; return ;;
  esac
  verdict_fail "the MCP server returns text only: no tool offers a screenshot and no answer carries image content"
}

# UX-1, WEB: a junior developer finishes the flows unaided. This one
# needs a person, so it is never a pass here.
row_ux1_web() {
  verdict_blocked "needs a person: an unaided junior run cannot be automated"
}

# ---------------------------------------------------------------------
# The web rows, driven by a real browser.
# ---------------------------------------------------------------------

WEB_TSV=""

# web_run - drive the web surface in a real browser and keep the report
# as a TSV of "id ok detail", one line per row.
web_run() {
  local driver="$SCRIPT_DIR/web-map-checks.mjs"
  local json="$EVIDENCE_DIR/$MAP/web.json"
  WEB_TSV="$EVIDENCE_DIR/$MAP/web.tsv"
  : > "$WEB_TSV"
  if [ ! -f "$driver" ]; then
    return 1
  fi
  if ! command -v node > /dev/null 2>&1; then
    return 1
  fi
  map_use "$WEB_FLEET" "$WEB_STATE"
  map_run web-driver -- node "$driver" \
    --repo "$STRATUM_REPO" \
    --fleet "$WEB_FLEET" \
    --kit "$WEB_FLEET" \
    --bin "$STRATUM_BIN" \
    --out "$json" \
    --shots "$EVIDENCE_DIR/$MAP/screenshots" > /dev/null
  if [ "$MAP_CODE" != 0 ]; then
    return 1
  fi
  node -e '
    const fs = require("fs");
    const report = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
    for (const c of report.checks || []) {
      const detail = String(c.detail || "").replace(/[\t\n\r]+/g, " ").trim();
      process.stdout.write([c.id, c.ok ? "ok" : "no", detail].join("\t") + "\n");
    }
  ' "$json" > "$WEB_TSV"
  [ -s "$WEB_TSV" ]
}

# web_line <id> - the driver's line for one row. The report is
# "id<TAB>ok<TAB>detail", so the id is read from the first field alone:
# a detail that names another id must not answer for this one.
web_line() {
  awk -F'\t' -v id="$1" '$1==id { print; exit }' "$WEB_TSV" 2>/dev/null || true
}

# web_detail <id> - what the browser driver saw for one row.
web_detail() {
  local id="$1" line
  line="$(web_line "$id")"
  if [ -z "$line" ]; then
    printf 'the browser driver did not report this row'
    return
  fi
  printf '%s' "${line#*	}" | cut -f3-
}

# web_row <id> <surface> - a row the browser drove. The surface is the
# second argument the caller already names in the table, so the check
# only needs the id and the driver report.
web_row() {
  local id="$1" line ok detail
  line="$(web_line "$id")"
  if [ -z "$line" ]; then
    verdict_fail "the browser driver did not reach this row"
    return
  fi
  ok="$(printf '%s' "$line" | cut -f2)"
  detail="$(printf '%s' "$line" | cut -f3-)"
  if [ "$ok" = ok ]; then
    verdict_pass "$detail"
  else
    verdict_fail "$detail"
  fi
}

# ---------------------------------------------------------------------
# The run.
# ---------------------------------------------------------------------

printf 'feature map: %s mode\n' "$MODE"

mkdir -p "$MARKER_DIR"

if [ "$MODE" = live ]; then
  if [ -z "$LIVE_FLEET" ] || [ -z "$LIVE_HOST" ]; then
    printf 'live mode needs STRATUM_LIVE_FLEET and STRATUM_LIVE_HOST\n'
    exit 2
  fi
  # The operator's own home, back. The harness moved HOME to the
  # fixture so a fake run never touches the operator's ~/.stratum, but a
  # live run drives the operator's real tools on this host, and those
  # keep their state under the real home: agent-device holds its
  # installed plugins there, and the agent CLIs hold their credentials
  # there. Stratum itself still looks nowhere near it - the fleet, the
  # kit and the user plugin home are all pointed elsewhere.
  if [ -n "${VERIFY_HARNESS_HOME:-}" ]; then
    export HOME="$VERIFY_HARNESS_HOME"
  fi
  # A live run never points at the operator's own config dir: DEP-2's CLI
  # row deletes the machine it is given, and live sessions and records
  # accumulate under the fleet it is given.
  default_fleet="${XDG_CONFIG_HOME:-$HOME/.config}/stratum"
  if [ "$LIVE_FLEET" = "$default_fleet" ]; then
    printf 'live mode refuses the default config dir %s: name a dedicated test fleet\n' "$default_fleet"
    exit 2
  fi
  CLI_FLEET="$LIVE_FLEET"
  CLI_STATE="$MAP_ROOT/live.state"
  CLI_HOST="$LIVE_HOST"
  LIFE_FLEET="$LIVE_FLEET"
  LIFE_STATE="$CLI_STATE"
  LIFE_HOST="$LIVE_HOST_DEP2"
  WEB_FLEET="$LIVE_FLEET"
  # The kit the live run loads. The harness moves HOME away from the
  # operator's, so the installed kit home is not there and the plugins
  # would resolve to the fleet dir, which carries no plugin directories:
  # every origin would report "origin plugin <type> manifest missing". The
  # repo's own config/ is the kit of the tree under test, and pointing at
  # it exercises that kit rather than whatever was installed earlier.
  if [ -z "${STRATUM_KIT_DIR:-}" ]; then
    export STRATUM_KIT_DIR="$STRATUM_REPO/config"
  fi
else
  map_fake_path "$MAP_ROOT/cli"
  map_build_fleet "$CLI_FLEET" "$CLI_HOST" marker || exit 2
  map_build_fleet "$LIFE_FLEET" "$LIFE_HOST" marker || exit 2
  map_build_fleet "$WEB_FLEET" "$CLI_HOST" agent-device || exit 2
  # The CLI fleet is applied once up front so the session and MCP rows
  # find their machine however the filter selects them. DEP-1 still runs
  # its own plan, apply and status as the check.
  map_use "$CLI_FLEET" "$CLI_STATE"
  map_run map-setup-apply -- "$STRATUM_BIN" apply "$CLI_FLEET" >/dev/null
fi
# The browser driver runs once, before the rows, and only when a WEB row
# is wanted. Its report is read by every WEB row.
WEB_RAN=0
WEB_WANTED=0
for map_id in DEP-1 DEP-2 AGT-1 BRW-1 DEV-1 DSK-1 BOX-1; do
  if map_wanted "$map_id" WEB; then
    WEB_WANTED=1
    break
  fi
done
if [ "$MODE" != live ] && [ "$WEB_WANTED" = 1 ]; then
  WEB_RAN=1
  if ! web_run; then
    WEB_RAN=2
  fi
fi

# The rows, in the order of the map. Each surface gets its own row call:
# a check that runs is recorded once, under the surface it ran on. The
# filter is applied by `map_wanted`, so a row that is not wanted does not
# run at all.
map_wanted DEP-1 CLI && { row_dep1_cli; row DEP-1 CLI; }
map_wanted DEP-1 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row DEP-1 WEB
  fi
  row DEP-1 WEB
}

map_wanted DEP-2 CLI && { row_dep2_cli; row DEP-2 CLI; }
map_wanted DEP-2 MCP && { row_dep2_mcp; row DEP-2 MCP; }
map_wanted DEP-2 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row DEP-2 WEB
  fi
  row DEP-2 WEB
}

map_wanted AGT-1 CLI && { row_agt1_cli; row AGT-1 CLI; }
map_wanted AGT-1 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row AGT-1 WEB
  fi
  row AGT-1 WEB
}

map_wanted BRW-1 CLI && { row_brw1_cli; row BRW-1 CLI; }
map_wanted BRW-1 MCP && { row_brw1_mcp; row BRW-1 MCP; }
map_wanted BRW-1 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row BRW-1 WEB
  fi
  row BRW-1 WEB
}

map_wanted DEV-1 CLI && { row_dev1_cli; row DEV-1 CLI; }
map_wanted DEV-1 MCP && { row_dev1_mcp; row DEV-1 MCP; }
map_wanted DEV-1 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row DEV-1 WEB
  fi
  row DEV-1 WEB
}

map_wanted DSK-1 CLI && { row_dsk1_cli; row DSK-1 CLI; }
map_wanted DSK-1 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row DSK-1 WEB
  fi
  row DSK-1 WEB
}

map_wanted BOX-1 CLI && { row_box1_cli; row BOX-1 CLI; }
map_wanted BOX-1 WEB && {
  if [ "$MODE" = live ]; then
    verdict_blocked "live mode does not drive a browser against a real fleet yet"
  elif [ "$WEB_RAN" = 2 ]; then
    verdict_fail "the browser driver could not run"
  else
    web_row BOX-1 WEB
  fi
  row BOX-1 WEB
}

map_wanted GUI-1 MCP && { row_gui1_mcp; row GUI-1 MCP; }
map_wanted UX-1 WEB && { row_ux1_web; row UX-1 WEB; }

# The last row's session is still open: the cleanup runs when a row ends,
# and no row follows it. Nothing is left running on the machine.
map_session_cleanup

# The table.
printf '\n%-7s %-8s %-8s %-6s %s\n' ID SURFACE VERDICT MODE NOTE
for i in "${!ROWS_ID[@]}"; do
  printf '%-7s %-8s %-8s %-6s %s\n' \
    "${ROWS_ID[$i]}" "${ROWS_SURFACE[$i]}" "${ROWS_VERDICT[$i]}" \
    "${ROWS_MODE[$i]}" "${ROWS_NOTE[$i]}"
done

pass=0
fail=0
blocked=0
for v in "${ROWS_VERDICT[@]}"; do
  case "$v" in
    PASS) pass=$((pass + 1)) ;;
    FAIL) fail=$((fail + 1)) ;;
    BLOCKED) blocked=$((blocked + 1)) ;;
  esac
done

printf '\n%s: %s passed, %s failed, %s blocked\n' "$MAP" "$pass" "$fail" "$blocked"

# A FAIL here is a finding about stratum, so it does not fail the run.
# Only a row that produced no verdict at all would mean the harness
# itself did not run. The count is the rows this run owes a verdict
# for, so a filter that selects a subset is still a complete run.
EXPECTED_ROWS="$(map_expected_rows)"
if [ "${#ROWS_VERDICT[@]}" -ne "$EXPECTED_ROWS" ]; then
  printf 'feature map: %s rows for this run, %s verdicts\n' \
    "$EXPECTED_ROWS" "${#ROWS_VERDICT[@]}"
  exit 2
fi
