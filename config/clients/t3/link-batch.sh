#!/usr/bin/env bash
# link-batch.sh - link several deployed hosts into the T3 Code app in one call.
#
# Run on the CONTROL PLANE by the kit, once per apply run per access level.
# The kit has already minted a pairing token on each target (remote-link.sh)
# and written a batch file with one tab-separated line per machine:
#
#   machine<TAB>url<TAB>token<TAB>label
#
# This script enables the Labs gate, runs ONE `t3 environment link --from -`
# over every pairing line, then writes the per-machine link records from a
# single `t3 environment list --json`.
#
# link.sh stays the path for a single machine and for a re-link of an
# existing record: the batch link leaves an already-linked environment as it
# is, so it cannot refresh a link the way `environment link` does.
#
# It prints one machine-readable verdict per machine on stdout:
#
#   STRATUM_LINK_OK    <machine>
#   STRATUM_LINK_FAIL  <machine> <reason>
#
# Exit 0 when every machine is linked, 1 when any is not.
set -uo pipefail

ACCESS="${1:-full-access}"
BATCH_FILE="${2:--}"

export PATH="$HOME/.local/bin:$PATH"

STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/t3}"

# --- 1. read the batch file ---------------------------------------------------
# One line per machine: machine<TAB>url<TAB>token<TAB>label. A blank line or a
# '#' comment is skipped, the same way the kit writes it.
MACHINES=()
URLS=()
TOKENS=()
LABELS=()
while IFS="$(printf '\t')" read -r _machine _url _token _label; do
  case "$_machine" in
    ""|\#*) continue ;;
  esac
  [ -n "$_url" ] && [ -n "$_token" ] || continue
  MACHINES+=("$_machine")
  URLS+=("$_url")
  TOKENS+=("$_token")
  LABELS+=("${_label:-$_machine}")
done < <(if [ "$BATCH_FILE" = "-" ]; then cat; else cat "$BATCH_FILE"; fi)

if [ "${#MACHINES[@]}" -eq 0 ]; then
  echo "LINK_BATCH_FAIL: the batch file produced no pairing lines" >&2
  exit 2
fi

# _redact replaces every pairing token with <redacted> before any text that
# could carry one (t3's own output or a result reason) reaches the terminal.
_redact() {
  local _s="$1" _i
  for _i in "${!TOKENS[@]}"; do
    if [ -n "${TOKENS[$_i]}" ]; then
      _s="${_s//${TOKENS[$_i]}/<redacted>}"
    fi
  done
  printf '%s' "$_s"
}

# --- 2. find the local CLI -----------------------------------------------------
T3_BIN="$(command -v t3 2>/dev/null || true)"
if [ -z "$T3_BIN" ] && [ -x "$HOME/.local/bin/t3" ]; then
  T3_BIN="$HOME/.local/bin/t3"
fi
if [ -z "$T3_BIN" ]; then
  echo "LINK_BATCH_FAIL: no usable local 't3' CLI (looked on PATH and in ~/.local/bin)" >&2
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


# --- 4. link every machine in one call -----------------------------------------
FROM_LINES=""
for _i in "${!MACHINES[@]}"; do
  FROM_LINES+="${URLS[$_i]} ${TOKENS[$_i]}"$'\n'
done

# `t3 environment link --from -` prints one result line per entry, in the order
# the entries were given, then a blank line and "N of M linked.". A partial
# failure exits 1 but still prints every result, so the exit code is not the
# verdict: the per-machine verdicts below are. stderr (the batch error and its
# stack) is left on our stderr for the operator.
BATCH_OUT="$(printf '%s' "$FROM_LINES" | "$T3_BIN" environment link --from - --access "$ACCESS")"
BATCH_CODE=$?
printf '%s\n' "$(_redact "$BATCH_OUT")" >&2
if [ "$BATCH_CODE" -ne 0 ] && [ "$BATCH_CODE" -ne 1 ]; then
  echo "LINK_BATCH_FAIL: t3 environment link --from exited $BATCH_CODE" >&2
fi

# The result lines are everything before the first blank line.
RESULTS=()
while IFS= read -r _line; do
  [ -n "$_line" ] || break
  RESULTS+=("$_line")
done < <(printf '%s\n' "$BATCH_OUT")

# Match each machine's result by its pairing URL, not by position: a notice
# line t3 prints before the results would otherwise shift every outcome onto
# its neighbour and report a failed machine as linked. A result line is
# "<origin>: <outcome>" and the origin holds no ": ".
_URL_RESULTS=0
for _r in ${RESULTS[@]+"${RESULTS[@]}"}; do
  _origin="${_r%%: *}"
  for _u in "${URLS[@]}"; do
    if [ "$_origin" = "$_u" ]; then
      _URL_RESULTS=1
      break 2
    fi
  done
done

# _result_for_url prints the outcome of the result whose origin is the given
# pairing URL, or returns 1 when no result names it.
_result_for_url() {
  local _want="$1" _r _origin
  for _r in ${RESULTS[@]+"${RESULTS[@]}"}; do
    _origin="${_r%%: *}"
    if [ "$_origin" = "$_want" ]; then
      printf '%s' "${_r#*: }"
      return 0
    fi
  done
  return 1
}

# A t3 without `environment link --from` (or one that failed before printing
# any result) gives no per-line results at all. Fall back to one link.sh per
# machine so an older CLI still links; link.sh writes each record itself.
if [ "${#RESULTS[@]}" -eq 0 ]; then
  echo "    [note] 't3 environment link --from' produced no results; falling back to link.sh per machine" >&2
  SCRIPT_DIR="${0%/*}"
  [ "$SCRIPT_DIR" = "$0" ] && SCRIPT_DIR="."
  FAILED=0
  for _i in "${!MACHINES[@]}"; do
    MACHINE="${MACHINES[$_i]}"
    PAIR_URL="${URLS[$_i]}"
    TOKEN="${TOKENS[$_i]}"
    LABEL="${LABELS[$_i]}"
    case "$MACHINE" in
      */*|*\\*|.|..)
        echo "STRATUM_LINK_FAIL	$MACHINE	machine name is not a plain name"
        FAILED=1
        continue
        ;;
    esac
    if printf '%s\t%s\t\n' "$PAIR_URL" "$TOKEN" | bash "$SCRIPT_DIR/link.sh" "$ACCESS" "$LABEL" "" "$MACHINE"; then
      echo "STRATUM_LINK_OK	$MACHINE"
    else
      echo "STRATUM_LINK_FAIL	$MACHINE	link.sh failed"
      FAILED=1
    fi
  done
  [ "$FAILED" -ne 0 ] && exit 1
  exit 0
fi

# --- 5. records and verdicts ---------------------------------------------------
# Each machine's link record is written with the same lookup link.sh does,
# kept in sync with it: the record is what unlink.sh and the ADR-012 skip read,
# so a batch link must leave the same record a single link would.

HAVE_PY=0
if command -v python3 >/dev/null 2>&1; then
  HAVE_PY=1
  LIST_JSON="$("$T3_BIN" environment list --json 2>/dev/null || true)"
else
  echo "    [note] python3 is missing; no environment ids recorded, unlink will match by URL" >&2
fi

FAILED=0
for _i in "${!MACHINES[@]}"; do
  MACHINE="${MACHINES[$_i]}"
  PAIR_URL="${URLS[$_i]}"
  LABEL="${LABELS[$_i]}"
  _result="${RESULTS[$_i]:-}"
  # The result line is "<origin>: <outcome>"; the origin holds no ": ", so the
  # text after the first ": " is the outcome. Prefer the URL match; fall back
  # to the positional pairing only when no result names a URL (an older t3)
  # AND the counts agree, so a stray notice line cannot shift the outcomes.
  if [ "$_URL_RESULTS" = 1 ]; then
    _outcome="$(_result_for_url "$PAIR_URL")" || _outcome=""
  elif [ "${#RESULTS[@]}" -eq "${#MACHINES[@]}" ]; then
    _outcome="${_result#*: }"
  else
    _outcome=""
  fi
  case "$MACHINE" in
    */*|*\\*|.|..)
      echo "STRATUM_LINK_FAIL	$MACHINE	machine name is not a plain name"
      FAILED=1
      continue
      ;;
  esac
  case "$_outcome" in
    "linked "*|"already linked "*)
      ;;
    *)
      echo "STRATUM_LINK_FAIL	$MACHINE	$(_redact "${_outcome:-no result}")"
      FAILED=1
      continue
      ;;
  esac
  if [ "$HAVE_PY" = 1 ]; then
    RECORD=""
    RECORD="$(printf '%s' "$LIST_JSON" | PAIR_URL="$PAIR_URL" LABEL="$LABEL" MACHINE="$MACHINE" python3 -c '
import json, os, sys
raw = sys.stdin.read()
def looks_like_a_list(d):
    # The shape that says "this is the fleet": a list of objects. An
    # id-less entry is still a real environment, so an id is not
    # required here - whether the matching entry carries one is a
    # separate question, answered below.
    if not isinstance(d, list):
        return False
    if not all(isinstance(e, dict) for e in d):
        return False
    # An empty list is a valid "no environments" answer, so it is
    # accepted here. The scan below requires a non-empty list, so an
    # empty list is only used by the fast path (the whole output was
    # JSON).
    if not d:
        return True
    # A list of objects is not enough: a diagnostic payload (a help
    # array, an error detail list) is objects too. An environment entry
    # carries at least one of these fields, so require that of at least
    # one entry.
    return any(
        "environmentId" in e or "environment_id" in e or "urls" in e or "label" in e
        for e in d
    )
envs = None
try:
    cand = json.loads(raw)
except Exception:
    cand = None
if looks_like_a_list(cand):
    envs = cand
else:
    # The CLI prints notices of its own on stdout (an upgrade reminder,
    # for example), so the whole stream is not JSON. Scan for the first
    # complete array that looks like an environment list.
    dec = json.JSONDecoder()
    for i, ch in enumerate(raw):
        if ch != "[":
            continue
        try:
            cand, _ = dec.raw_decode(raw, i)
        except Exception:
            continue
        if looks_like_a_list(cand) and cand:
            envs = cand
            break
if envs is None:
    # The list was not read. That is not the same as "the environment
    # has no id": the caller must not delete a record it knows nothing
    # about.
    print("__PARSE_ERROR__")
    sys.exit(0)
url, label, machine = os.environ["PAIR_URL"], os.environ["LABEL"], os.environ["MACHINE"]
def matches(e):
    urls = e.get("urls") or []
    name = e.get("label") or ""
    return url in urls or name == label
def loose(e):
    name = e.get("label") or ""
    return bool(machine) and machine in name
entries = [e for e in envs if isinstance(e, dict)]
# The exact match wins. The loose one (the machine name inside the
# label) is only a fallback: a substring match can hit an unrelated
# environment listed first.
ordered = [e for e in entries if matches(e)] or [e for e in entries if loose(e)]
idless = None
for e in ordered:
    env_id = e.get("environmentId")
    if not isinstance(env_id, str) or not env_id:
        # An entry without an id cannot be unlinked by id, but the
        # link IS live: it is in the list. The record keeps the URL and
        # the label of that entry, which is what unlink.sh falls back
        # to - a custom label or URL that does not contain the machine
        # name is otherwise impossible to locate. Keep scanning: a
        # later entry may carry the id.
        if idless is None:
            idless = e
        continue
    print(json.dumps({
        "environment_id": env_id,
        "url": url,
        "label": e.get("label") or "",
        "linked_at": e.get("linkedAt"),
        "expires_at": e.get("expiresAt"),
    }))
    break
else:
    if idless is not None:
        # The list was read and the matching entry carries no id. The
        # record is written without an environment_id but keeps the
        # identifying data, so unlink.sh can still find the link.
        print("__NO_ID__ " + json.dumps({
            "environment_id": "",
            "url": url,
            "label": idless.get("label") or "",
            "linked_at": idless.get("linkedAt"),
            "expires_at": idless.get("expiresAt"),
        }))
    else:
        # The list was read but no entry matched this link at all:
        # the environment is not there, which is not an id-less match
        # either.
        print("__NO_MATCH__")
' 2>/dev/null)"
    case "$RECORD" in
      __PARSE_ERROR__)
        echo "    [$MACHINE] could not read the environment list; no record written, unlink will match by URL" >&2
        ;;
      __NO_ID__*)
        NOID_RECORD="${RECORD#__NO_ID__ }"
        rm -f "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null
        if mkdir -p "$LINKS_DIR" 2>/dev/null && printf '%s\n' "$NOID_RECORD" > "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null; then
          mv "$LINKS_DIR/$MACHINE.json.tmp" "$LINKS_DIR/$MACHINE.json" 2>/dev/null \
            && echo "    [$MACHINE] recorded the linked environment without an id; unlink will match by URL or label" >&2
        fi
        ;;
      __NO_MATCH__)
        rm -f "$LINKS_DIR/$MACHINE.json" "$LINKS_DIR/$MACHINE.hash" "$LINKS_DIR/$MACHINE.prehash" 2>/dev/null
        echo "    [$MACHINE] could not look up the environment id; no record written, unlink will match by URL" >&2
        ;;
      "")
        echo "    [$MACHINE] could not look up the environment id; unlink will match by URL" >&2
        ;;
      *)
        if mkdir -p "$LINKS_DIR" 2>/dev/null && printf '%s\n' "$RECORD" > "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null; then
          mv "$LINKS_DIR/$MACHINE.json.tmp" "$LINKS_DIR/$MACHINE.json" 2>/dev/null \
            && echo "    [$MACHINE] recorded environment id in $LINKS_DIR/$MACHINE.json" >&2
        fi
        ;;
    esac
  fi
  echo "STRATUM_LINK_OK	$MACHINE"
done

if [ "$FAILED" -ne 0 ]; then
  exit 1
fi
exit 0
