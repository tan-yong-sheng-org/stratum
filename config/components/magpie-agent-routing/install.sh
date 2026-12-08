#!/usr/bin/env bash
# components/magpie-agent-routing/install.sh - point the coding agents at the hub.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent: routing the same agent twice is a no-op.
#
# Two things are wired here, both "the agents talk to the hub":
#   1. model routing - `magpie <agent> <group>` points each agent at the
#      gateway's routing group.
#   2. MCP bridge    - magpie adopts the hub's MCP servers as a library
#      "bridge" server, but on a fresh install it does so with NO agents
#      attached (library.hubAgents() is empty until something else is in
#      the hub). Without this step every fresh `stratum apply` needs a
#      manual `magpie library mcp agents <bridge> <agents>` +
#      `magpie library sync`. We tick the installed agents onto every
#      bridge server and sync, so the agents get the hub's MCP servers.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. Scripts that do not pin it may
# ignore it.
version="${1:-latest}"
fail() { echo "    [FAIL] $*" >&2; exit 1; }

export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"

if ! command -v magpie >/dev/null 2>&1; then
  fail "magpie CLI missing - the magpie service must install first"
fi

group="${STRATUM_COMPONENT_GROUP:-hub/group/router-coding}"

# The agent list arrives as a comma-separated value.
agents="${STRATUM_COMPONENT_AGENTS:-pi,claude,codex,opencode,dsh,hermes}"
IFS=',' read -ra agent_list <<< "$agents"

routed=0
failed=0
routing_changed=false
for agent in "${agent_list[@]}"; do
  agent="$(printf '%s' "$agent" | sed 's/^ *//;s/ *$//')"
  [ -n "$agent" ] || continue
  # What the agent is pointed at now, so the run can tell whether the
  # routing actually changed anything. A no-op routing must not invalidate
  # the components that cache the provider's state.
  before="$(magpie "$agent" 2>/dev/null || true)"
  if out="$(magpie "$agent" "$group" 2>&1)"; then
    echo "    [OK] routed $agent -> $group"
    routed=$((routed + 1))
    after="$(magpie "$agent" 2>/dev/null || true)"
    if [ "$before" != "$after" ]; then
      routing_changed=true
    fi
  else
    # A missing CLI is not a failure of this service: the agent is
    # simply not installed on this machine.
    if command -v "$agent" >/dev/null 2>&1; then
      echo "    [FAIL] routing $agent failed: $out" >&2
      failed=$((failed + 1))
    else
      echo "    [skip] $agent is not installed here"
    fi
  fi
done

if [ "$routed" -eq 0 ] && [ "$failed" -gt 0 ]; then
  fail "no agent was routed to $group"
fi
echo "    [OK] routed $routed agent(s) to $group ($failed failed)"

# --- MCP bridge ------------------------------------------------------------
# Discover bridge servers (library entries with a "bridge" field) and give
# each one the agents installed here, then sync so each agent's own MCP
# config (pi: ~/.pi/agent/mcp.json) is written. Idempotent: we only set the
# agents when the set actually changes, and we never remove an agent that
# was ticked by hand.

LIBRARY_JSON="$HOME/.config/magpie/library.json"

if [ ! -f "$LIBRARY_JSON" ]; then
  echo "    [skip] no magpie library yet; MCP bridge not ticked"
  exit 0
fi

# The agents this component manages that are actually installed here.
bridge_agents=()
for agent in "${agent_list[@]}"; do
  agent="$(printf '%s' "$agent" | sed 's/^ *//;s/ *$//')"
  [ -n "$agent" ] || continue
  command -v "$agent" >/dev/null 2>&1 && bridge_agents+=("$agent")
done

if [ "${#bridge_agents[@]}" -eq 0 ]; then
  echo "    [skip] no configured agents installed; MCP bridge not ticked"
  exit 0
fi

# For each bridge server, compute the union of its current agents and our
# agents. Print "<name>\t<comma-joined-union>" for servers that need a
# change. python3 does the JSON work; it is already a fleet dependency
# (magpie-hub-provider, t3 link scripts).
bridge_plan="$(python3 - "$LIBRARY_JSON" "${bridge_agents[@]}" <<'PY' 2>/dev/null || true
import json, sys

path = sys.argv[1]
ours = set(sys.argv[2:])
try:
    with open(path) as f:
        lib = json.load(f)
except Exception:
    sys.exit(0)

mcp = lib.get("mcp", [])
for s in mcp:
    if not s.get("bridge"):
        continue
    name = s.get("name", "")
    if not name:
        continue
    current = set(s.get("agents", []) or [])
    union = sorted(current | ours)
    if set(union) != current:
        print(name + "\t" + ",".join(union))
PY
)"

if [ -z "$bridge_plan" ]; then
  echo "    [OK] MCP bridge already has the installed agents"
else
  bridge_changed=0
  while IFS=$'\t' read -r bname bagents; do
    [ -n "$bname" ] || continue
    if magpie library mcp agents "$bname" "$bagents" >>/dev/null 2>&1; then
      echo "    [OK] MCP bridge '$bname' -> ${bagents//,/ }"
      bridge_changed=$((bridge_changed + 1))
    else
      echo "    [warn] could not tick MCP bridge '$bname' (magpie library mcp agents failed)" >&2
    fi
  done <<< "$bridge_plan"

  if [ "$bridge_changed" -gt 0 ]; then
    if magpie library sync >>/dev/null 2>&1; then
      echo "    [OK] magpie library sync wrote agent MCP configs"
      routing_changed=true
    else
      echo "    [warn] magpie library sync failed; agents may need a manual sync" >&2
    fi
  fi
fi

# --- tell the kit whether anything changed ---------------------------------
#
# The kit uses this to decide whether to invalidate the components that
# cache the provider's state (the T3 server caches what it read at boot).
# A run that changed nothing must not bounce them.
if [ -n "${STRATUM_CHANGE_MARKER:-}" ]; then
  if [ "$routing_changed" = true ]; then
    : > "$STRATUM_CHANGE_MARKER"
    echo "    [OK] routing changed; marked for invalidation"
  else
    echo "    [OK] routing unchanged; nothing to invalidate"
  fi
fi
