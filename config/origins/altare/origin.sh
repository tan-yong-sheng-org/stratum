#!/usr/bin/env bash
# origins/altare/origin.sh - adapter from the kit's canonical
# provider verbs to the official `altr` CLI (Altare).
#
# Contract: identical to origins/instabox/origin.sh - see that file.
#
# Verified against altr 0.8.1 (`altr --help`, `altr server --help`,
# `altr go --help`). Altare has TWO machine kinds:
#   server - persistent, team resources, what this adapter manages
#   go     - ephemeral, 12h max, warm pool; NOT managed here
# If you need ephemeral boxes, that is a separate plugin (altare-go).

set -euo pipefail

cli="${STRATUM_ORIGIN_CLI:-altr}"
fail() { echo "    [FAIL] $*" >&2; exit 1; }
need() { command -v "$cli" >/dev/null 2>&1 || fail "$cli is not on PATH (see origin.toml)"; }

# sh_quote prints one argv word so a POSIX sh on the far side re-parses it
# as the same word. printf %q is not portable: for control characters it
# emits bash's $'...' ANSI-C quoting, which dash and other POSIX shells
# pass through literally, so the remote shell would hand bash a different
# word. Words made only of safe characters stay bare and anything else is
# single-quoted with the '\'' escape. The stream form keeps a trailing
# newline: command substitution would strip it from inside the quotes.
sh_quote() {
  case "$1" in
    ''|*[!A-Za-z0-9_./:@%+=,-]*)
      printf "'"; printf '%s' "$1" | sed "s/'/'\\\\''/g"; printf "'"
      ;;
    *) printf '%s' "$1" ;;
  esac
}

verb="${1:-}"; shift || true
need

# Altare scopes everything to a team; the kit passes it through.
team_arg=()
[ -n "${STRATUM_ORIGIN_TEAM:-}" ] && team_arg=(--team "$STRATUM_ORIGIN_TEAM")

case "$verb" in

  exists)
    name="${1:?usage: exists <name>}"
    if out="$("$cli" server info "$name" --json "${team_arg[@]}" 2>/dev/null)"; then
      printf '%s\n' "$out"; exit 0
    fi
    case "$out" in *"not found"*|*"Not Found"*|*"404"*|*"no such"*) exit 1 ;; esac
    exit 2
    ;;

  list)
    "$cli" servers --json "${team_arg[@]}"
    ;;

  create)
    name="${1:?usage: create <name> [opts]}"; shift
    template="${STRATUM_ORIGIN_TEMPLATE:?set template in [origins.<name>] or pass --template}"
    args=(server create "$name" --template "$template" --json "${team_arg[@]}")
    while [ $# -gt 0 ]; do
      case "$1" in
        --template) template="$2"; args=(server create "$name" --template "$template" --json "${team_arg[@]}"); shift 2 ;;
        --location) args+=(--location "$2"); shift 2 ;;
        --cpu)      args+=(--cpu "$2"); shift 2 ;;
        --memory)   args+=(--memory "$2"); shift 2 ;;
        --disk)     args+=(--disk "$2"); shift 2 ;;
        *)          fail "unknown create opt '$1'" ;;
      esac
    done
    "$cli" "${args[@]}"
    ;;

  start|stop)
    name="${1:?usage: $verb <name>}"
    "$cli" server "$verb" "$name" --json "${team_arg[@]}"
    ;;

  delete)
    name="${1:?usage: delete <name>}"
    "$cli" server delete "$name" --yes --json "${team_arg[@]}"
    ;;

  info)
    name="${1:?usage: info <name>}"
    "$cli" server info "$name" --json "${team_arg[@]}"
    ;;

  exec)
    name="${1:?usage: exec <name> -- <cmd...>}"; shift
    [ "${1:-}" = "--" ] && shift
    [ $# -gt 0 ] || fail "exec needs a command"
    # altr has no server-side exec; `ssh` runs a command and returns its
    # status. This needs an SSH key registered with the team (altr keys).
    # A leading @program@ is the issue #109 loader-clearing shape: the
    # program is already a complete shell command, so it goes as one
    # argument instead of being joined with the rest of argv. Every other
    # argv is joined into one quoted command, like the ssh origin, so the
    # remote shell re-parses each word unchanged.
    if [ "$1" = "@program@" ]; then
      [ $# -eq 2 ] || fail "@program@ takes exactly one program argument"
      "$cli" ssh "$name" "$2" "${team_arg[@]}"
    else
      joined=""
      for a in "$@"; do joined="$joined $(sh_quote "$a")"; done
      joined="${joined# }"
      "$cli" ssh "$name" "$joined" "${team_arg[@]}"
    fi
    ;;

  ssh-config)
    # altr has no ssh-config verb. Emit a block that uses `altr ssh` as
    # the ProxyCommand, which is the supported path.
    name="${1:?usage: ssh-config <name>}"
    cat <<EOF
Host altare-$name
  ProxyCommand $cli ssh $name --stdio ${STRATUM_ORIGIN_TEAM:+--team $STRATUM_ORIGIN_TEAM}
  User root
  StrictHostKeyChecking accept-new
EOF
    ;;

  snapshot)
    # Canonical vocabulary is save|list|restore (see origin.toml); take and
    # ls stay as aliases for the vendor CLI's own words.
    sub="${1:?usage: snapshot save|list|restore}"
    case "$sub" in
      save|take)  name="${2:?usage: snapshot save <name> [snap-name]}"; shift 2
                  "$cli" snapshots take "$name" "$@" --json "${team_arg[@]}" ;;
      restore)    name="${2:?usage: snapshot restore <name> <snap>}"; snap="${3:?}"
                  "$cli" snapshots restore "$name" "$snap" --json "${team_arg[@]}" ;;
      list|ls)    "$cli" snapshots ls --json "${team_arg[@]}" ;;
      *) fail "unknown snapshot verb '$sub'" ;;
    esac
    ;;

  *)
    fail "unknown verb '$verb' (see origins/altare/origin.toml)"
    ;;
esac
