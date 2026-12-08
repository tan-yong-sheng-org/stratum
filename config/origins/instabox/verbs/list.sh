# verbs/list.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.

verb_list() {
    need_py
    # Every page, so the guard sees the whole fleet. The create guard
    # trusts this output to decide whether the account already holds a
    # machine, so a machine on a later page must not be invisible.
    #
    # The API's pagination contract was verified live on 2026-12-07:
    # {"machines": [...], "nextCursor": null|string}. nextCursor is the
    # only continuation signal the API sends; a null or empty cursor is
    # the end of the fleet.
    ALL="$(mktemp)"
    SEEN="$(mktemp)"
    LIST_PATH="/machines"
    # EXIT, not RETURN: a top-level script's RETURN trap never fires, so
    # the temp files would leak on every list call.
    trap 'rm -f "$ALL" "$SEEN" "$ALL.cursor" "${API_BODY_FILE:-}" 2>/dev/null || true' EXIT
    pages=0
    while :; do
      pages=$((pages + 1))
      # A repeated cursor is the real non-termination signal: a server
      # that ignores the cursor parameter and echoes the same one must
      # fail fast, not after a page cap. The cap is only a safety net
      # for a fleet that legitimately needs many pages; the guard's
      # wall-clock timeout is the practical bound.
      [ "$pages" -le 500 ] || { echo "    [FAIL] list machines: pagination did not terminate after 500 pages" >&2; exit 2; }
      api GET "$LIST_PATH"
      [ "$API_CODE" = "200" ] || api_fail "list machines"
      # Parse the page into the accumulated array and the next cursor.
      # Anything unexpected is an error, never an empty fleet - "[]"
      # would let the guard create a second machine.
      rc=0
      python3 - "$API_BODY_FILE" "$ALL" "$pages" <<'PY' || rc=$?
import json, sys
try:
    with open(sys.argv[1]) as f:
        # object_pairs_hook rejects duplicate keys: json.load keeps the
        # last one, so a page could hide machines or end pagination
        # early behind an ambiguous envelope.
        def _no_dupes(pairs):
            out = {}
            for k, v in pairs:
                if k in out:
                    raise ValueError("duplicate key %r" % k)
                out[k] = v
            return out
        d = json.load(f, object_pairs_hook=_no_dupes)
except Exception as e:
    sys.stderr.write("list: response is not JSON (%s); refusing to report an empty fleet\n" % e)
    sys.exit(2)
if not isinstance(d, dict) or not isinstance(d.get("machines"), list):
    sys.stderr.write("list: response has no machines array; refusing to report an empty fleet\n")
    sys.exit(2)
try:
    with open(sys.argv[2]) as f: acc_raw = f.read()
except FileNotFoundError:
    if len(sys.argv) > 3 and sys.argv[3] != "1":
        # Page 1 is the only iteration where a missing accumulator is
        # legitimate (mktemp creates it empty; an external cleanup could
        # remove it). On later pages the file held earlier machines, and
        # starting over would report a truncated fleet.
        sys.stderr.write("list: accumulated page state vanished after earlier pages; refusing to report a partial fleet\n")
        sys.exit(2)
    acc_raw = ""
except Exception as e:
    # The accumulator exists but is unreadable: starting over from
    # empty would hide the machines earlier pages collected, and the
    # guard would trust a truncated fleet.
    sys.stderr.write("list: cannot read the accumulated page state (%s); refusing to report a partial fleet\n" % e)
    sys.exit(2)
if acc_raw.strip() == "":
    # mktemp created the file but no page has been appended yet. On a
    # later page an empty accumulator means the earlier machines were
    # lost (external cleanup, a failed write), and continuing would
    # report a truncated fleet.
    if len(sys.argv) > 3 and sys.argv[3] != "1":
        sys.stderr.write("list: accumulated page state is empty after earlier pages; refusing to report a partial fleet\n")
        sys.exit(2)
    all_machines = []
else:
    try:
        all_machines = json.loads(acc_raw)
    except Exception as e:
        sys.stderr.write("list: accumulated page state is not valid JSON (%s); refusing to report a partial fleet\n" % e)
        sys.exit(2)
    if not isinstance(all_machines, list):
        sys.stderr.write("list: accumulated page state is not a list; refusing to report a partial fleet\n")
        sys.exit(2)
all_machines.extend(d["machines"])
with open(sys.argv[2], "w") as f: json.dump(all_machines, f)
# Pagination contract, verified live on 2026-12-07: every page carries
# nextCursor as null|string, and nextCursor is authoritative. Only an
# ABSENT field falls back to the legacy next_cursor spelling; a present
# null or empty string is the end of the fleet and must not fall
# through. A page with machines but no pagination field at all is
# malformed - treating it as the end would truncate the inventory and
# hide an unlisted machine - so it is an error, like every other
# malformed page. Any non-string, non-null value is an error too.
_MISSING = object()
raw = d.get("nextCursor", _MISSING)
if raw is _MISSING:
    raw = d.get("next_cursor", _MISSING)
if raw is _MISSING:
    sys.stderr.write("list: response has no nextCursor field; refusing to guess the pagination\n")
    sys.exit(2)
if raw is None or raw == "":
    cursor = ""
elif isinstance(raw, str):
    cursor = raw
else:
    sys.stderr.write("list: nextCursor is %s, not a string; refusing to guess the pagination\n" % type(raw).__name__)
    sys.exit(2)
# A NUL byte cannot round-trip through `read -d ''` (it is the
# delimiter), so it would read back as an empty cursor and end
# pagination early. Reject it here, where the value is still exact.
if "\x00" in cursor:
    sys.stderr.write("list: nextCursor contains a NUL byte; refusing to guess the pagination\n")
    sys.exit(2)
with open(sys.argv[2] + ".cursor", "w") as f: f.write(cursor)
PY
      rm -f "$API_BODY_FILE"
      [ "$rc" -eq 0 ] || exit 2
      # Read the cursor without stripping bytes: command substitution
      # drops trailing newlines, which would turn a newline-bearing
      # cursor into the empty string and end pagination early. A cursor
      # file that is missing or unreadable is not end-of-fleet: Python
      # writes it on every successful page, so its absence means
      # external interference, and guessing would truncate the fleet.
      if [ ! -r "$ALL.cursor" ]; then
        echo "    [FAIL] list machines: the cursor file is missing or unreadable; refusing to report a partial fleet" >&2
        exit 2
      fi
      # A non-empty cursor file that reads back empty is a read failure
      # (e.g. the path was replaced by a directory, which -r accepts),
      # not end-of-fleet: Python writes a real cursor on every
      # non-final page.
      CURSOR_NONEMPTY=0
      [ -s "$ALL.cursor" ] && CURSOR_NONEMPTY=1
      CURSOR=""
      IFS= read -r -d '' CURSOR < "$ALL.cursor" || true
      rm -f "$ALL.cursor"
      if [ "$CURSOR_NONEMPTY" = 1 ] && [ -z "$CURSOR" ]; then
        echo "    [FAIL] list machines: the cursor file could not be read; refusing to report a partial fleet" >&2
        exit 2
      fi
      [ -n "$CURSOR" ] || break
      # URL-encode once and remember it: the encoded form has no
      # newlines, so a line-based seen-set is exact even for cursors
      # that carry them. A repeat means the API is not advancing.
      ENC_CURSOR="$(python3 -c 'import sys, urllib.parse; print(urllib.parse.quote(sys.argv[1]))' "$CURSOR")"
      # -- before the pattern: a cursor beginning with '-' (the
      # base64url alphabet includes it) would otherwise be parsed as
      # grep options and the seen-set check silently skipped.
      if grep -qxF -- "$ENC_CURSOR" "$SEEN"; then
        echo "    [FAIL] list machines: the cursor repeated; the API is not advancing pagination" >&2
        exit 2
      fi
      printf '%s\n' "$ENC_CURSOR" >> "$SEEN"
      LIST_PATH="/machines?cursor=$ENC_CURSOR"
    done
    cat "$ALL"
}
