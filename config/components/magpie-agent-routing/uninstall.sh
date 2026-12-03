#!/usr/bin/env bash
# components/magpie-agent-routing/uninstall.sh - stop pointing agents at the hub.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.
#
# magpie's own verb takes an agent back to whatever it used before
# magpie took it over: `magpie <agent> default` removes the provider
# from the agent's config and restores its own model. An agent that was
# never routed (or that has no magpie config) is left alone.
#
# This component keeps no state of its own beyond the agents' model
# pointers, so STRATUM_PURGE changes nothing here: the borrowed Library
# and the MCP bridge belong to magpie-hub-provider, and the agent config
# directories belong to the agent components (pi, claude, ...).

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"

if ! command -v magpie >/dev/null 2>&1; then
  echo "    [skip] magpie CLI missing; nothing to unroute"
  exit 0
fi

group="${STRATUM_COMPONENT_GROUP:-hub/group/router-coding}"
agents="${STRATUM_COMPONENT_AGENTS:-pi,claude,codex,opencode,dsh,hermes}"
IFS=',' read -ra agent_list <<< "$agents"

# The model magpie set on the agent is "magpie/<group>"; the tail of the
# group is enough to recognise it without depending on magpie's output
# format beyond the model name.
group_tail="${group##*/}"

unrouted=0
skipped=0
for agent in "${agent_list[@]}"; do
  agent="$(printf '%s' "$agent" | sed 's/^ *//;s/ *$//')"
  [ -n "$agent" ] || continue

  # magpie knows the agent even when its CLI is not installed here, so
  # ask magpie rather than the shell.
  if ! state="$(magpie "$agent" 2>&1)"; then
    echo "    [skip] $agent is not an agent magpie manages"
    skipped=$((skipped + 1))
    continue
  fi

  # Only an agent actually pointed at this group is changed: taking an
  # unrouted agent to its default would discard a model the user set
  # themselves.
  if ! printf '%s' "$state" | grep -q "$group_tail"; then
    echo "    [skip] $agent is not pointed at $group"
    skipped=$((skipped + 1))
    continue
  fi

  if out="$(magpie "$agent" default 2>&1)"; then
    echo "    [OK] $agent taken off $group and back to its own model"
    unrouted=$((unrouted + 1))
  else
    echo "    [FAIL] could not take $agent off $group: $out" >&2
    fail "unrouting $agent failed"
  fi
done

echo "    [OK] magpie-agent-routing uninstalled ($unrouted unrouted, $skipped left alone)"
