#!/usr/bin/env bash
# record.sh - shared helpers for the orca client scripts.
#
# Sourced by link.sh and unlink.sh. Holds the parts both need: reading
# the pairing offer the remote half prints, and reading the link record
# a previous link wrote.
#
# The record helpers need the JSON helpers, which live in a sibling
# file: ORCA_JSON must be set before this file is sourced.
#
# Usage: . record.sh
#
# Functions:
#   read_pairing_offer        - read the offer line from stdin; sets
#                                PAIR_URL, PAIR_CODE, ENDPOINT. Returns 1
#                                with a message on stderr when the offer
#                                is missing or malformed.
#   read_link_record <machine> - read the record for a machine; sets
#                                RECORDED_ID, RECORDED_NAME and
#                                RECORDED_ENDPOINT.

# read_pairing_offer reads the pairing offer from stdin.
#
# The remote half prints diagnostics plus one tab-separated line: the
# pairing URL, a tab, the endpoint. Scan for the line that has a tab, the
# way the t3 client does, so a diagnostic is never mistaken for the offer.
read_pairing_offer() {
  local line="" input="" l
  while IFS= read -r l || [ -n "$l" ]; do
    case "$l" in
      *"$(printf '\t')"*) line="$l"; break ;;
    esac
    input="$input$l
"
  done
  [ -n "$line" ] || line="$input"

  if [ -z "$line" ]; then
    echo "LINK_FAIL: the remote half produced no pairing line" >&2
    return 1
  fi

  IFS="$(printf '\t')" read -r PAIR_URL ENDPOINT <<EOF
$line
EOF

  if [ -z "$PAIR_URL" ]; then
    echo "LINK_FAIL: could not read the pairing URL" >&2
    return 1
  fi

  case "$PAIR_URL" in
    orca://pair\?code=*)
      # The code is everything after "code=". It is what the CLI quotes
      # when it rejects a code, so it is what has to be kept out of any
      # message. It is never printed.
      PAIR_CODE="${PAIR_URL#orca://pair?code=}"
      if [ -z "$PAIR_CODE" ]; then
        echo "LINK_FAIL: the pairing URL carries no pairing code" >&2
        return 1
      fi
      ;;
    *)
      echo "LINK_FAIL: the pairing URL is not an Orca pairing code" >&2
      return 1
      ;;
  esac
  return 0
}

# decide_link reads the local Orca environment list and sets ACTION,
# EXISTING_ID and EXISTING_NAME. It needs ORCA_BIN, LABEL, LINKS_DIR and
# the RECORDED_* fields, and it installs the cleanup trap for the list
# file it creates. LOCK_DIRS, when the caller has taken link locks, is
# swept by the same trap.
#
# The decision is three fields: the action, the environment id, and the
# environment name. The separator is a US character (0x1f), not a tab:
# tab is an IFS whitespace character, so bash collapses a run of tabs and
# drops the leading and trailing ones. A decision with an empty id would
# then read as id=<the name>, and the link record would carry the name as
# if it were the id.
decide_link() {
  local list_json list_rc list_ok decision sep
  # DECIDE_LIST_FILE and BEFORE_IDS are global, not local: the EXIT trap
  # reads the first after this function has returned, and a local would be
  # unset under set -u.
  DECIDE_LIST_FILE=""
  BEFORE_IDS=""
  list_json="$("$ORCA_BIN" 9>&- environment list --json 2>/dev/null)"
  list_rc=$?
  if [ "$list_rc" -ne 0 ] || ! printf '%s' "$list_json" | python3 "$ORCA_JSON" list-ok 2>/dev/null; then
    echo "LINK_FAIL: could not read the local Orca environment list; the pairing code was not used" >&2
    return 1
  fi

  # The ids the list carried before this run. A suspect is an environment
  # that appeared since, so the ids are read from the list as it was.
  BEFORE_IDS="$(printf '%s' "$list_json" | python3 "$ORCA_JSON" env-ids 2>/dev/null)"

  # The list is passed to python as a FILE, not on stdin and not through
  # the environment. A heredoc would replace stdin, so the python would
  # read the script instead of the list; and an environment variable has
  # a size limit that a long environment list could exceed. A file has
  # neither problem.
  #
  # The file holds the operator's environment names, ids and endpoints,
  # so it is created with a restrictive mode and an unpredictable name:
  # the record written next to it is deliberately 0600, and this copy of
  # the list must not be more exposed than the record it is derived from.
  DECIDE_LIST_FILE="$(umask 077; mktemp "$LINKS_DIR/.list.XXXXXX" 2>/dev/null)"
  list_ok=0
  if [ -n "$DECIDE_LIST_FILE" ] && (umask 077; printf '%s' "$list_json" > "$DECIDE_LIST_FILE") 2>/dev/null; then
    list_ok=1
  else
    # mktemp is not on every host, and the previous code needed no
    # external tool for this step. A $$-suffixed name under the same
    # restrictive umask keeps the decision running instead of blaming
    # the Orca list for a missing tool.
    rm -f "$DECIDE_LIST_FILE" 2>/dev/null
    DECIDE_LIST_FILE="$LINKS_DIR/.list.$$"
    if (umask 077; printf '%s' "$list_json" > "$DECIDE_LIST_FILE") 2>/dev/null; then
      list_ok=1
    else
      rm -f "$DECIDE_LIST_FILE" 2>/dev/null
      DECIDE_LIST_FILE=""
    fi
  fi
  if [ "$list_ok" -eq 1 ]; then
    trap 'rm -f "$DECIDE_LIST_FILE" 2>/dev/null; for d in "${LOCK_DIRS[@]:-}"; do rm -rf "$d" 2>/dev/null; done' EXIT
  fi

  # Decide, in one place, what the environment list says. Prints:
  #   <action> <existing-id> <existing-name>
  # where action is one of:
  #   add       - no matching saved environment; register the offer
  #   already   - this host is already linked; keep it and record it
  #   conflict  - the requested label belongs to another host; change nothing
  decision=""
  sep="$(printf '\037')"
  if [ "$list_ok" -eq 1 ]; then
    decision="$(LABEL="$LABEL" RECORDED_ID="$RECORDED_ID" \
                RECORDED_NAME="$RECORDED_NAME" RECORDED_ENDPOINT="$RECORDED_ENDPOINT" \
                python3 "$ORCA_JSON" decide "$DECIDE_LIST_FILE")"
  fi
  rm -f "$DECIDE_LIST_FILE" 2>/dev/null
  DECIDE_LIST_FILE=""

  IFS="$sep" read -r ACTION EXISTING_ID EXISTING_NAME <<EOF
$decision
EOF
  return 0
}

# read_link_record reads the record of a machine into RECORDED_ID,
# RECORDED_NAME and RECORDED_ENDPOINT. A machine with no record leaves
# them empty.
read_link_record() {
  local machine="$1" path
  RECORDED_ID=""
  RECORDED_NAME=""
  RECORDED_ENDPOINT=""
  [ -n "$machine" ] || return 0
  path="$LINKS_DIR/$machine.json"
  [ -f "$path" ] || return 0
  # The record path is keyed by the machine name, but on a case
  # insensitive filesystem "Web-01" and "web-01" share one file. The
  # record therefore also carries the machine name it was written for,
  # and a record written for a different machine is not trusted.
  RECORDED_ID="$(python3 "$ORCA_JSON" record-field "$path" "$machine" environment_id 2>/dev/null)"
  RECORDED_NAME="$(python3 "$ORCA_JSON" record-field "$path" "$machine" name 2>/dev/null)"
  RECORDED_ENDPOINT="$(python3 "$ORCA_JSON" record-field "$path" "$machine" endpoint 2>/dev/null)"
  return 0
}
