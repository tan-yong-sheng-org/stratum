#!/usr/bin/env bash
# fakebox/origin.sh - a fake provider that keeps its fleet in a file.
#
# The contract is the kit's, and it is the same for every origin:
#   $1 = verb, remaining args are verb-specific
#   STRATUM_ORIGIN_<KEY> env  instance settings from [origins.<name>]
#   stdout = result, stderr = diagnostics, exit 0 = ok
#
# The kit calls this as: origins/<plugin>/origin.sh <verb> [args...]
#
# The fleet is a text file, one machine per line, in the form
# "<name> <state>", where the state is created, running or stopped. The
# file is $STRATUM_FAKE_FLEET_STATE when that is set, and
# $HOME/.stratum-fake-fleet.state otherwise. It is created if it is
# missing and read fresh on every verb, so a check can look at the fleet
# after the fact and see exactly what the plugin did.
#
# The machines are local, so exec runs the command here and push and
# pull copy files here: the local origin's approach, reused. There is no
# transport, so there is nothing to configure.
#
# Exit codes: 0 ok, 1 "no" (exists, and a lifecycle verb naming a
# machine that is not in the fleet), 2 error/unknown.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 2; }
missing() { echo "    [FAIL] $*" >&2; exit 1; }

# The fleet file. The env var is honoured exactly: a check that points
# it at a scratch file gets its own fleet, and nothing else is touched.
FLEET="${STRATUM_FAKE_FLEET_STATE:-}"
if [ -z "$FLEET" ]; then
  FLEET="${HOME:-/tmp}/.stratum-fake-fleet.state"
fi

mkdir -p "$(dirname "$FLEET")"
[ -f "$FLEET" ] || : > "$FLEET"

# fleet_has exits 0 when the fleet holds a machine with that name.
fleet_has() {
  FLEET_NAME="$1" awk '
    BEGIN { name = ENVIRON["FLEET_NAME"] }
    $1 == name { found = 1 }
    END { exit(found ? 0 : 1) }
  ' "$FLEET"
}

# fleet_state prints the state of a machine, or nothing if there is none.
fleet_state() {
  FLEET_NAME="$1" awk '
    BEGIN { name = ENVIRON["FLEET_NAME"] }
    $1 == name { state = $2 }
    END { print state }
  ' "$FLEET"
}

# fleet_set rewrites the line of one machine with a new state. The
# rewrite goes through a temp file and a rename, so a fleet file that
# cannot be read leaves the old one alone.
fleet_set() {
  local name="$1" state="$2" tmp
  tmp="$(mktemp "${FLEET}.XXXXXX")"
  FLEET_NAME="$name" FLEET_STATE="$state" awk '
    BEGIN { name = ENVIRON["FLEET_NAME"]; state = ENVIRON["FLEET_STATE"]; done = 0 }
    { if (!done && $1 == name) { print name, state; done = 1 } else { print } }
  ' "$FLEET" > "$tmp" || { rm -f "$tmp"; fail "cannot read the fleet file: $FLEET"; }
  mv "$tmp" "$FLEET"
}

# fleet_delete removes the line of one machine.
fleet_delete() {
  local name="$1" tmp
  tmp="$(mktemp "${FLEET}.XXXXXX")"
  FLEET_NAME="$name" awk '
    BEGIN { name = ENVIRON["FLEET_NAME"] }
    $1 != name { print }
  ' "$FLEET" > "$tmp" || { rm -f "$tmp"; fail "cannot read the fleet file: $FLEET"; }
  mv "$tmp" "$FLEET"
}

verb="${1:-}"
shift || true

case "$verb" in

  exists)
    name="${1:-}"
    [ -n "$name" ] || fail "usage: exists <name>"
    if fleet_has "$name"; then exit 0; fi
    exit 1
    ;;

  list)
    # The kit reads a plain list of names, one per line. An empty fleet
    # prints "[]" and nothing else: the kit reads empty output as a
    # broken plugin, not as an empty fleet.
    names="$(awk 'NF { print $1 }' "$FLEET")"
    if [ -z "$names" ]; then
      printf '[]\n'
    else
      printf '%s\n' "$names"
    fi
    ;;

  create)
    name="${1:-}"
    [ -n "$name" ] || fail "usage: create <name>"
    # A machine that is already there is left alone: the kit guards
    # duplicates itself, and the plugin must not fail an apply over it.
    if ! fleet_has "$name"; then
      printf '%s created\n' "$name" >> "$FLEET"
    fi
    printf '%s\n' "$name"
    ;;

  start)
    name="${1:-}"
    [ -n "$name" ] || fail "usage: start <name>"
    fleet_has "$name" || missing "no machine named $name in the fleet"
    fleet_set "$name" running
    printf '%s running\n' "$name"
    ;;

  stop)
    name="${1:-}"
    [ -n "$name" ] || fail "usage: stop <name>"
    fleet_has "$name" || missing "no machine named $name in the fleet"
    fleet_set "$name" stopped
    printf '%s stopped\n' "$name"
    ;;

  delete)
    name="${1:-}"
    [ -n "$name" ] || fail "usage: delete <name>"
    fleet_has "$name" || missing "no machine named $name in the fleet"
    fleet_delete "$name"
    printf '%s deleted\n' "$name"
    ;;

  info)
    name="${1:-}"
    [ -n "$name" ] || fail "usage: info <name>"
    fleet_has "$name" || missing "no machine named $name in the fleet"
    printf '%s %s\n' "$name" "$(fleet_state "$name")"
    ;;

  url)
    # The kit calls: url <name> <port>. The URL never resolves: it is
    # a name under a domain that does not exist.
    name="${1:-}"
    port="${2:-}"
    [ -n "$name" ] || fail "usage: url <name> <port>"
    [ -n "$port" ] || fail "usage: url <name> <port>"
    printf 'https://%s.%s.fakebox.test\n' "$name" "$port"
    ;;

  exec)
    # The kit calls: exec <name> -- <argv...>. Strip the name and the
    # "--". A leading @program@ means the argument after it is already
    # a complete shell program, and it is run as it is; anything else
    # is the argv to run.
    [ "${1:-}" = "--" ] && shift
    machine="${1:-}"
    [ -n "$machine" ] || fail "usage: exec <name> -- <cmd...>"
    shift || true
    [ "${1:-}" = "$machine" ] && shift
    [ "${1:-}" = "--" ] && shift
    [ $# -gt 0 ] || fail "exec needs a command"
    if [ "$1" = "@program@" ]; then
      [ $# -eq 2 ] || fail "@program@ takes exactly one program argument"
      exec bash -c "$2"
    fi
    exec "$@"
    ;;

  push)
    # The kit calls: push <name> <local> <remote>. The file is copied
    # into place rather than moved, so a retried push keeps the source.
    [ "${1:-}" = "--" ] && shift
    machine="${1:-}"
    [ -n "$machine" ] || fail "usage: push <name> <local> <remote>"
    shift || true
    src="${1:?usage: push <name> <local> <remote>}"; shift
    dst="${1:?usage: push <name> <local> <remote>}"
    mkdir -p "$(dirname "$dst")"
    cp -f "$src" "$dst"
    ;;

  pull)
    # The kit calls: pull <name> <remote> <local>.
    [ "${1:-}" = "--" ] && shift
    machine="${1:-}"
    [ -n "$machine" ] || fail "usage: pull <name> <remote> <local>"
    shift || true
    src="${1:?usage: pull <name> <remote> <local>}"; shift
    dst="${1:?usage: pull <name> <remote> <local>}"
    mkdir -p "$(dirname "$dst")"
    cp -f "$src" "$dst"
    ;;

  *)
    fail "unknown verb: $verb"
    ;;

esac

exit 0
