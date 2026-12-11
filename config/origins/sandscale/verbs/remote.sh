# verbs/remote.sh - verb implementations for origins/sandscale/origin.sh.
# Sourced by origin.sh; not executable on its own.

# api_exec ID CMD... - run a command in a sandbox and return.
#
# It prints the command's stdout, its stderr and its exit code on one
# line, so a caller can read the code without running a process. The
# kit's exec verb wants the exit code as the adapter's exit code, so
# verb_exec runs this in a subshell and exits with what it says.
api_exec() {
  need_py
  local id="$1"; shift
  [ $# -gt 0 ] || fail "api_exec needs a command"
  local timeout="${STRATUM_ORIGIN_EXEC_TIMEOUT:-600}"
  local body
  body="$(python3 - "$timeout" "$@" <<'PY'
import json, sys
timeout = int(sys.argv[1])
d = {"command": sys.argv[2:], "timeout_seconds": timeout}
print(json.dumps(d))
PY
)" || fail "cannot build the exec request"
  api POST "/sandbox/instances/$id/exec" -H 'Content-Type: application/json' --data "$body"
  [ "$API_CODE" = "200" ] || api_fail "exec on sandbox $id"
  local rc=0
  python3 - "$API_BODY_FILE" <<'PY' || rc=$?
import json, sys
with open(sys.argv[1]) as f: d = json.load(f)
out = d.get("stdout") or ""
err = d.get("stderr") or ""
if out: sys.stdout.write(out)
if err: sys.stderr.write(err)
if d.get("timed_out"):
    sys.stderr.write("\n[sandscale] the command timed out in the sandbox\n")
code = d.get("exit_code")
sys.exit(code if isinstance(code, int) and 0 <= code <= 255 else 1)
PY
  rm -f "$API_BODY_FILE"
  return "$rc"
}

# verb_exec - run a command in a sandbox.
#
# The kit expects the command's exit code as the adapter's exit code,
# its stdout on stdout and its stderr on stderr. The API answers with
# all three in one JSON object, so the adapter splits them apart.
verb_exec() {
  need_py
  local name="${1:?usage: exec <name> -- <cmd...>}"; shift
  [ "${1:-}" = "--" ] && shift
  [ $# -gt 0 ] || fail "exec needs a command after --"
  local id
  id="$(sandbox_id "$name")" || exit $?
  # The API takes the command as an argv array, so the arguments are
  # passed as they are and not joined into a shell string: the kit
  # quotes them, and the sandbox must run what was asked for.
  api_exec "$id" "$@"
  exit $?
}
