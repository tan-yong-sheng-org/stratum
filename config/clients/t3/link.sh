#!/usr/bin/env bash
# link.sh - link a deployed host into the T3 Code app on THIS machine.
#
# Run on the CONTROL PLANE by the kit. This is the control half of linking;
# the target half (minting the pairing token) lives in remote-link.sh and
# runs on the host.
#
# The kit runs remote-link.sh on the target and pipes its output here:
#
#   remote-link.sh | link.sh [access] [label]
#
# The remote half prints one tab-separated line: URL<TAB>TOKEN<TAB>EXPIRES.
#
# Linking needs the Labs gate "Linked environments" enabled, because a default
# install has it off and the CLI has no other way to turn it on. The gate
# lives in ~/.t3/userdata/settings.json.
#
# Exit 0 when the environment is linked.
set -uo pipefail

ACCESS="${1:-full-access}"
LABEL="${2:-stratum}"

export PATH="$HOME/.local/bin:$PATH"

# --- 1. read the token the target minted -------------------------------------
LINE=""
while IFS= read -r l; do
  case "$l" in
    *"$(printf '\t')"*) LINE="$l" ;;
  esac
done
[ -n "$LINE" ] || LINE="$(cat)"

if [ -z "$LINE" ]; then
  echo "LINK_FAIL: the remote half produced no pairing line" >&2
  exit 6
fi

IFS="$(printf '\t')" read -r PAIR_URL TOKEN EXPIRES <<EOF
$LINE
EOF

if [ -z "$TOKEN" ] || [ -z "$PAIR_URL" ]; then
  echo "LINK_FAIL: could not read the pairing URL and token" >&2
  exit 6
fi

# --- 2. find the local CLI ---------------------------------------------------
T3_BIN="$(command -v t3 2>/dev/null || true)"
if [ -z "$T3_BIN" ] && [ -x "$HOME/.local/bin/t3" ]; then
  T3_BIN="$HOME/.local/bin/t3"
fi
if [ -z "$T3_BIN" ]; then
  echo "LINK_FAIL: no usable local 't3' CLI (looked on PATH and in ~/.local/bin)" >&2
  exit 6
fi

# --- 3. enable the Labs gate -------------------------------------------------
#
# Write-then-rename: a crash mid-dump must not leave a truncated
# settings.json behind. The original mode is copied across before the rename.
SETTINGS_DIR="$HOME/.t3/userdata"
SETTINGS="$SETTINGS_DIR/settings.json"
if [ -d "$SETTINGS_DIR" ] || mkdir -p "$SETTINGS_DIR" 2>/dev/null; then
  python3 - "$SETTINGS" <<'PY'
import json, os, sys, tempfile

path = sys.argv[1]
try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        settings = {}
except (OSError, ValueError):
    settings = {}

was_off = not settings.get("linkedEnvironmentsEnabled")
settings["linkedEnvironmentsEnabled"] = True

try:
    mode = os.stat(path).st_mode & 0o777
except OSError:
    mode = 0o600

fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".settings-", suffix=".tmp")
try:
    with os.fdopen(fd, "w") as fh:
        json.dump(settings, fh, indent=2)
        fh.write("\n")
    try:
        os.chmod(tmp, mode)
    except OSError:
        pass
    os.replace(tmp, path)
    if was_off:
        print('    [note] Labs "Linked environments" was off; turned it on so the link can register.')
except BaseException:
    try:
        os.unlink(tmp)
    except OSError:
        pass
    raise
PY
else
  echo "    [note] no ~/.t3/userdata yet; skipping the Labs gate"
fi

# --- 4. link -----------------------------------------------------------------
# The token is single-use and printed by neither side. It is still scrubbed
# from the error path below, because the CLI echoes its arguments on failure.
if ! OUT="$("$T3_BIN" environment link "$PAIR_URL" --pairing-code "$TOKEN" --access "$ACCESS" 2>&1)"; then
  echo "LINK_FAIL: 't3 environment link' failed:" >&2
  printf '%s\n' "$OUT" | sed -E "s|$TOKEN|<redacted>|g" | sed 's/^/  /' >&2
  exit 7
fi

printf '%s\n' "$OUT"
echo "LINKED: $LABEL -> $PAIR_URL"

# --- 5. record the environment id --------------------------------------------
#
# `t3 environment unlink` takes an environment id, not a URL. The id is only
# knowable after the link registers, so it is looked up here and written to
# the fleet state dir, keyed by machine name (the kit passes it as $4).
# unlink.sh reads this file first and only falls back to matching the URL
# or label when it is absent.
#
# A lookup failure is not a link failure: the environment IS linked, and
# unlink can still find it by URL. The note says so rather than failing.
MACHINE="${4:-}"
if [ -n "$MACHINE" ]; then
  STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
  LINKS_DIR="$STATE_DIR/client-links/t3"
  LIST_JSON="$("$T3_BIN" environment list --json 2>/dev/null || true)"
  RECORD="$(printf '%s' "$LIST_JSON" | PAIR_URL="$PAIR_URL" LABEL="$LABEL" MACHINE="$MACHINE" python3 -c '
import json, os, sys
try:
    envs = json.load(sys.stdin)
except Exception:
    sys.exit(0)
url, label, machine = os.environ["PAIR_URL"], os.environ["LABEL"], os.environ["MACHINE"]
for e in envs:
    if not isinstance(e, dict):
        continue
    urls = e.get("urls") or []
    name = e.get("label") or ""
    if url in urls or name == label or (machine and machine in name):
        env_id = e.get("environmentId")
        if not env_id:
            # An entry without an id cannot be unlinked by id, and a
            # record naming none is not proof of a link: stratum would
            # skip the next apply on it. unlink.sh resolves the
            # environment from the live list by URL or label, so the
            # record is not needed.
            sys.exit(0)
        print(json.dumps({
            "environment_id": env_id,
            "url": url,
            "label": name,
            "linked_at": e.get("linkedAt"),
        }))
        break
' 2>/dev/null)"
  if [ -n "$RECORD" ]; then
    if mkdir -p "$LINKS_DIR" 2>/dev/null && printf '%s\n' "$RECORD" > "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null; then
      mv "$LINKS_DIR/$MACHINE.json.tmp" "$LINKS_DIR/$MACHINE.json" 2>/dev/null \
        && echo "    [note] recorded environment id for $MACHINE in $LINKS_DIR/$MACHINE.json"
    fi
  else
    # A record from a previous link names that link's environment, which
    # this run just replaced: leaving it lets the next apply skip on it.
    rm -f "$LINKS_DIR/$MACHINE.json" "$LINKS_DIR/$MACHINE.hash" "$LINKS_DIR/$MACHINE.prehash" 2>/dev/null
    echo "    [note] could not look up the environment id; no record written, unlink will match by URL"
  fi
fi
