#!/usr/bin/env bash
# origins/ssh/origin.sh - the "you already own this box" provider.
#
# No control plane, no lifecycle. The kit reaches the machine over SSH
# and nothing else. This exists so that EVERY machine in config.toml has
# a provider, and "traditional SSH host" stops being a special case in
# the transport layer.
#
# Contract: identical to origins/instabox/origin.sh.
#
# The target is the machine name the kit passes as the first argument
# (origin.sh <verb> <machine> ...), so SSH resolves it the way the
# operator's ssh config resolves any other host. STRATUM_MACHINE_ADDRESS
# overrides it, for a run of this script on its own.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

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
target="${STRATUM_MACHINE_ADDRESS:-${1:-}}"
[ -n "$target" ] || fail "no target: pass the machine name"

# Split user@host[:port] the way ssh does. Port may also come from
# STRATUM_ORIGIN_PORT / the provider settings.
ssh_port="${STRATUM_ORIGIN_PORT:-22}"
ssh_host="$target"
ssh_user=""
case "$target" in
  *@*) ssh_user="${target%%@*}"; ssh_host="${target#*@}" ;;
esac
case "$ssh_host" in
  *:*)
    # Only treat a trailing :NNN as a port when it is all digits.
    tail="${ssh_host##*:}"
    case "$tail" in
      ''|*[!0-9]*) : ;;
      *) ssh_port="$tail"; ssh_host="${ssh_host%:*}" ;;
    esac
    ;;
esac

# ssh and scp spell the port differently: ssh takes -p, scp takes -P.
# In scp, lowercase -p means "preserve times and modes", so handing scp
# an ssh flag list turns the port into an extra source operand and the
# transfer breaks on the default port while a custom port is silently
# dropped. Keep the two lists apart.
ssh_opts=(-o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new)
ssh_args=(-p "$ssh_port" "${ssh_opts[@]}")
scp_args=(-P "$ssh_port" "${ssh_opts[@]}")
if [ -n "$ssh_user" ]; then ssh_host="$ssh_user@$ssh_host"; fi
if [ -n "${STRATUM_ORIGIN_IDENTITY_FILE:-}" ]; then
  ssh_args+=(-i "$STRATUM_ORIGIN_IDENTITY_FILE")
  scp_args+=(-i "$STRATUM_ORIGIN_IDENTITY_FILE")
fi

case "$verb" in

  exists)
    # BatchMode: never prompt. A host that needs a password is "unknown"
    # to an automated kit, not "absent" - exit 2 so the kit does not
    # silently skip it.
    if ssh "${ssh_args[@]}" "$ssh_host" true 2>/dev/null; then exit 0; fi
    # Distinguish "unreachable" from "reachable but command failed".
    if ssh "${ssh_args[@]}" "$ssh_host" true 2>&1 | grep -qi "connection refused\|no route\|timed out\|name or service"; then
      exit 1
    fi
    exit 2
    ;;

  exec)
    # The kit calls: exec <name> -- <argv...>. Strip the name and the
    # "--". A leading @program@ means the next argument is already a
    # complete shell program (the issue #109 loader-clearing shape) and is
    # sent verbatim; anything else is joined into one quoted shell string
    # so the remote shell re-parses it into the same argv. Quoting
    # matters: an unquoted join would split a `bash -c <script>` argument
    # at its spaces, and the script would not run. sh_quote is POSIX-safe:
    # the remote shell may be dash, which does not understand bash's $'...'
    # quoting.
    name="${1:?usage: exec <name> -- <cmd...>}"; shift
    [ "${1:-}" = "--" ] && shift
    [ $# -gt 0 ] || fail "exec needs a command after --"
    if [ "$1" = "@program@" ]; then
      [ $# -eq 2 ] || fail "@program@ takes exactly one program argument"
      cmd="$2"
    else
      cmd=""
      for a in "$@"; do cmd="$cmd $(sh_quote "$a")"; done
      cmd="${cmd# }"
    fi
    # StdinNull=no: the input reaches the remote command because ssh
    # forwards it, and ssh only forwards it when it is not told to
    # replace it with the null device. A user ssh config that turns
    # StdinNull on would otherwise swallow the input the kit promised
    # to carry, so the command line says no. A command-line option wins
    # over the config file, which is what makes this a pin rather than
    # a request.
    #
    # The pin goes only to a client that knows the option. StdinNull
    # arrived in OpenSSH 8.7, and an older client refuses a command
    # line it cannot parse, which would turn the pin into "every exec
    # fails". An older client cannot carry StdinNull in its own config
    # either, so there is nothing there for the pin to overrule and
    # nothing is lost by leaving it off. ssh -G prints the effective
    # configuration and fails when it cannot parse an option, which is
    # how the client is asked whether it understands this one.
    #
    # -T: exec is one-shot command execution, not an interactive session,
    # and a pty on the remote would process the forwarded input as
    # terminal bytes (CR becomes NL, 0x03 raises SIGINT). The adapter's
    # own stdin is never a terminal, so the only way a pty appears is a
    # user ssh config that forces one; -T says no regardless. The
    # operator's own `stratum ssh` keeps the pty.
    if ssh -G -o StdinNull=no "$ssh_host" >/dev/null 2>&1; then
      ssh "${ssh_args[@]}" -T -o StdinNull=no "$ssh_host" "$cmd"
    else
      ssh "${ssh_args[@]}" -T "$ssh_host" "$cmd"
    fi
    ;;

  push)
    # The kit calls: push <name> <local> <remote>
    name="${1:?usage: push <name> <local> <remote>}"; shift
    src="${1:?usage: push <name> <local> <remote>}"; shift
    dst="${1:?usage: push <name> <local> <remote>}"
    scp "${scp_args[@]}" -r "$src" "$ssh_host:$dst"
    ;;

  pull)
    # The kit calls: pull <name> <remote> <local>
    name="${1:?usage: pull <name> <remote> <local>}"; shift
    src="${1:?usage: pull <name> <remote> <local>}"; shift
    dst="${1:?usage: pull <name> <remote> <local>}"
    scp "${scp_args[@]}" -r "$ssh_host:$src" "$dst"
    ;;

  ssh-config)
    name="${1:-machine}"
    cat <<EOF
Host $name
  HostName ${ssh_host%%@*}
  User ${ssh_user:-$USER}
  Port $ssh_port
  $( [ -n "${STRATUM_ORIGIN_IDENTITY_FILE:-}" ] && echo "IdentityFile $STRATUM_ORIGIN_IDENTITY_FILE" )
  StrictHostKeyChecking accept-new
EOF
    ;;

  *)
    fail "verb '$verb' is not supported by the ssh provider (no control plane)"
    ;;
esac
