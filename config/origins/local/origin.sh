#!/usr/bin/env bash
# origins/local/origin.sh - the operator's own machine.
#
# The laptop is not just the control plane: it is also an environment that
# can carry coding agents, and stratum can manage it like any other
# machine. This origin makes that possible.
#
# Contract: identical to origins/instabox/origin.sh.
#
# The verbs run on THIS machine. There is no transport, no ssh, no vendor
# CLI: the kit calls the same verbs it always calls, and the difference is
# entirely inside this adapter. Components must not branch on target type,
# so they cannot.
#
# The laptop is a PET, not cattle. It is adopted by construction:
#
#   exists   always true - the operator's machine is always there
#   exec     run a command here
#   push     copy a file here
#   delete   refused: stratum does not destroy the machine it runs on
#
# A local machine is reached with no configuration at all, which is the
# point: `origin = "here"` in config.toml is enough.
#
# Exit codes: 0 ok, 1 "no" (exists only), 2 error/unknown.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 2; }

verb="${1:-}"; shift || true

# The name of the machine this origin speaks for. A local origin has
# exactly one machine, but the kit still passes the name, so it is
# accepted and otherwise ignored.
name="${1:-local}"

case "$verb" in

  exists)
    # The operator's machine is always there. Exit 0 so the kit proceeds
    # to install; there is nothing to create.
    exit 0
    ;;

  list)
    echo "$name"
    ;;

  create)
    # There is no "create this machine": it already exists, and it is not
    # the kit's to create. Saying so is better than pretending.
    fail "the local origin cannot create machines: $name already exists"
    ;;

  start|stop|info)
    # A local machine is always running, and its "info" is what the kit
    # can see of it.
    case "$verb" in
      info)
        echo "name: $name"
        echo "type: local"
        echo "host: $(hostname 2>/dev/null || echo unknown)"
        echo "user: $(id -un 2>/dev/null || echo unknown)"
        echo "home: ${HOME:-unknown}"
        ;;
    esac
    exit 0
    ;;

  delete)
    # Deleting the machine stratum is running on would delete the
    # operator's laptop. Refused at the source, so no caller can get
    # around it by accident.
    fail "the local origin cannot delete a machine: $name is the operator's own"
    ;;

  exec)
    # The kit calls: exec <name> -- <argv...>
    [ "${1:-}" = "--" ] && shift
    [ "${1:-}" = "$name" ] && shift
    [ "${1:-}" = "--" ] && shift
    [ $# -gt 0 ] || fail "exec needs a command"
    exec "$@"
    ;;

  push)
    # The kit calls: push <name> <local> <remote>
    [ "${1:-}" = "$name" ] && shift
    src="${1:?usage: push <name> <local> <remote>}"; shift
    dst="${1:?usage: push <name> <local> <remote>}"
    # The kit pushes a file, then expects it at the destination path.
    # Copying into place (rather than moving) keeps the source usable
    # when a push is retried.
    mkdir -p "$(dirname "$dst")"
    cp -f "$src" "$dst"
    ;;

  pull)
    # The kit calls: pull <name> <remote> <local>
    [ "${1:-}" = "$name" ] && shift
    src="${1:?usage: pull <name> <remote> <local>}"; shift
    dst="${1:?usage: pull <name> <remote> <local>}"
    mkdir -p "$(dirname "$dst")"
    cp -f "$src" "$dst"
    ;;

  ssh-config)
    # A local machine is reached without ssh, so there is nothing to
    # configure. Printing an empty block would produce a broken Host
    # entry; printing nothing is the honest answer.
    exit 0
    ;;

  url)
    # No published port: the machine is already reachable where it is.
    exit 0
    ;;

  *)
    fail "unknown verb '$verb'"
    ;;
esac
