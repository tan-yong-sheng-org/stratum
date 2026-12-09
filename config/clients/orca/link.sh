#!/usr/bin/env bash
# link.sh - link a deployed host into the Orca app on THIS machine.
#
# Run on the CONTROL PLANE by the kit. It reads the pairing offer the
# remote half minted (PAIRING_URL<TAB>ENDPOINT on stdin) and registers it
# with the operator's local Orca.
#
# What it does here:
#   1. checks the orca-ide CLI is installed
#   2. removes any environment already holding this name, so a re-link
#      replaces the old pairing instead of piling up
#   3. registers the pairing code with `orca-ide environment add`
#   4. records what it linked, so unlink.sh can find it later
#
# The record lives at $STRATUM_STATE_DIR/client-links/orca/<machine>.json
# and holds the environment id, the name it was registered under, and the
# endpoint it answers on.
set -uo pipefail

# The kit passes: access, label, ssh_config, machine_name.
# Orca has no access level: a pairing either works or it does not. The
# first argument is therefore ignored, and the label is what names the
# environment.
ACCESS="${1:-}"
LABEL="${2:-}"
SSH_CONFIG="${3:-}"
MACHINE="${4:-}"

export PATH="$HOME/.local/bin:$PATH"

if ! command -v orca-ide >/dev/null 2>&1; then
  echo "LINK_FAIL: orca-ide is not installed on this machine" >&2
  exit 6
fi

# --- 1. read the pairing offer ---------------------------------------------
#
# The remote half prints one line: the pairing URL, a tab, the endpoint.
IFS="$(printf '\t')" read -r PAIR_URL ENDPOINT <<EOF
$(cat)
EOF

if [ -z "$PAIR_URL" ]; then
  echo "LINK_FAIL: could not read the pairing URL from the remote link" >&2
  exit 6
fi

# The name the environment is registered under. An empty label means "name
# it after the machine", and a machine with no name cannot be registered:
# Orca needs a name, and an unnamed environment would be impossible to
# unlink later.
if [ -z "$LABEL" ]; then
  LABEL="$MACHINE"
fi
if [ -z "$LABEL" ]; then
  echo "LINK_FAIL: no name to register the environment under" >&2
  exit 6
fi

# --- 2. drop an environment already holding this name ------------------------
#
# Orca keeps a flat namespace of environment names, and `environment add`
# refuses a name that is taken. A re-link (a machine that moved to a new
# address) must therefore drop the old pairing first.
#
# Only an environment with THIS name is dropped. One that was made outside
# stratum under a different name is left alone: this script cannot know
# which one it replaced.
existing="$(orca-ide environment list --json 2>/dev/null)"
if [ -n "$existing" ]; then
  EXISTING_ID="$(printf '%s' "$existing" | python3 -c '
import json, sys
try:
    doc = json.load(sys.stdin)
except ValueError:
    sys.exit(0)
envs = (doc.get("result") or {}).get("environments") or []
name = sys.argv[1]
for e in envs:
    if isinstance(e, dict) and e.get("name") == name and e.get("id"):
        print(e["id"])
        break
' "$LABEL" 2>/dev/null)"
  if [ -n "$EXISTING_ID" ]; then
    echo "    [note] removing the environment '$LABEL' that this link replaces"
    orca-ide environment rm --environment "$EXISTING_ID" --json >/dev/null 2>&1 \
      || echo "    [warn] could not remove the existing environment '$LABEL'"
  fi
fi

# --- 3. register the pairing ------------------------------------------------
#
# The pairing code is the WHOLE pairing URL, not the bare code: verified
# against orca-ide 1.4.277, `environment add --pairing-code` rejects the
# bare code with "Flag --pairing-code requires a value".
ADD_OUT="$(orca-ide environment add --name "$LABEL" --pairing-code "$PAIR_URL" --json 2>&1)"
ADD_CODE=$?
if [ "$ADD_CODE" -ne 0 ]; then
  # The JSON envelope carries the reason. The pairing URL is not echoed
  # back: it is a credential.
  REASON="$(printf '%s' "$ADD_OUT" | grep -o '"message":"[^"]*"' | head -1 | cut -d'"' -f4)"
  echo "LINK_FAIL: could not register the environment${REASON:+: $REASON}" >&2
  exit 6
fi

ENV_ID="$(printf '%s' "$ADD_OUT" | python3 -c '
import json, sys
try:
    doc = json.load(sys.stdin)
except ValueError:
    sys.exit(0)
env = ((doc.get("result") or {}).get("environment")) or {}
print(env.get("id") or "")
' 2>/dev/null)"

if [ -z "$ENV_ID" ]; then
  echo "LINK_FAIL: the environment was registered but no id was returned" >&2
  exit 6
fi

echo "    [ok] registered Orca environment '$LABEL' ($ENV_ID)"

# --- 4. record the link ----------------------------------------------------
#
# The record is written by the client's own script, because only the client
# knows the shape of what it linked. The record path is built from the
# machine name, so the name must be a plain name: a separator or a ".."
# component would read outside the links dir. The kit validates config
# names, but this script is also runnable standalone.
case "$MACHINE" in
  */*|*\\*|.|..)
    echo "    [warn] machine name '$MACHINE' is not a plain name; no link record written"
    MACHINE=""
    ;;
esac

if [ -n "$MACHINE" ]; then
  STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
  LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/orca}"
  if mkdir -p "$LINKS_DIR" 2>/dev/null; then
    # Write-then-rename: a crash mid-write must not leave a truncated
    # record behind.
    TMP="$(mktemp "$LINKS_DIR/.$MACHINE.XXXXXX" 2>/dev/null)"
    if [ -n "$TMP" ]; then
      if python3 - "$TMP" "$ENV_ID" "$LABEL" "$ENDPOINT" <<'PY'
import json, os, sys

path, env_id, label, endpoint = sys.argv[1:5]
doc = {
    "environment_id": env_id,
    "name": label,
    "endpoint": endpoint,
}
with open(path, "w") as fh:
    json.dump(doc, fh, indent=2)
    fh.write("\n")
os.chmod(path, 0o600)
PY
      then
        mv "$TMP" "$LINKS_DIR/$MACHINE.json"
        echo "    [ok] recorded Orca environment id for $MACHINE in $LINKS_DIR/$MACHINE.json"
      else
        rm -f "$TMP"
        echo "    [warn] could not write the link record; unlink will match by name"
      fi
    fi
  else
    echo "    [warn] could not create $LINKS_DIR; no link record written, unlink will match by name"
  fi
fi

exit 0
