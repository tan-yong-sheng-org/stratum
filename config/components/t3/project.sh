#!/usr/bin/env bash
# components/t3/project.sh - register the declared workspace root as a
# project on the T3 server this machine runs.
#
# Contract: run on the target by install.sh, from the component
# directory. Reads STRATUM_COMPONENT_PROJECT_PATH (the workspace root;
# empty means no project is declared and this script does nothing),
# STRATUM_COMPONENT_PROJECT_TITLE (optional) and
# STRATUM_COMPONENT_PROJECT_TRACKS (comma-separated folders the project
# also works in). Exit 0 when the project is registered - added now or
# already present; non-zero on any real failure.
#
# Why this exists: upstream `t3 serve` forces auto-bootstrap off
# (cli/config.ts: isHeadlessStartup -> autoBootstrapProjectFromCwd=false,
# PR #34227), so a headless server never picks a project by itself. A
# stratum-provisioned host would otherwise serve nothing: no repository,
# no thread, and the linked-environment MCP surface has no project to
# launch against.
#
# Idempotency: there is no `t3 project list`, so detection rides on
# upstream's own error - `t3 project add` fails with ProjectAlreadyExists
# ("An active project already exists for '<root>'") for a path that is
# already an active project, and that failure IS the desired end state.
# An archived project at the same path is restored by the same command.
# A changed declaration re-runs install.sh (the merged config feeds the
# component's config hash), and this script converges again.
#
# The project lives in the server's own state. `t3 project add` talks to
# the running server when one answers (the mutation is live) and writes
# the same state directly when none does, so no restart is needed here.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

project_path="${STRATUM_COMPONENT_PROJECT_PATH:-}"
if [ -z "$project_path" ]; then
  echo "    [..] no project_path declared; the server keeps its existing projects"
  exit 0
fi

# `~` is expanded by t3 itself, but the existence check below needs it
# expanded here, and one canonical path keeps the already-exists match
# exact. A bare `~` is the home directory itself.
case "$project_path" in
  "~") project_path="$HOME" ;;
  "~/"*) project_path="$HOME/${project_path#"~/"}" ;;
esac

# Upstream reports the project's RESOLVED root, so the comparison below
# has to be against a resolved path too. A declaration with a trailing
# slash, or a $HOME that is a symlink, would otherwise produce a
# different string than upstream echoes - and the already-exists match
# would miss, failing the install on a host that already serves exactly
# the declared project.
project_path="$(realpath -m -- "$project_path")"
[ -d "$project_path" ] || fail "project path $project_path does not exist on this machine; create it or drop the project_path declaration"

add_args=(project add "$project_path")
if [ -n "${STRATUM_COMPONENT_PROJECT_TITLE:-}" ]; then
  add_args+=(--title "$STRATUM_COMPONENT_PROJECT_TITLE")
fi

# Tracked folders arrive comma-joined (the kit renders TOML arrays as
# comma-separated env values). Splitting on commas keeps spaces inside a
# path intact.
tracks="${STRATUM_COMPONENT_PROJECT_TRACKS:-}"
if [ -n "$tracks" ]; then
  while IFS= read -r track; do
    # A space after the comma belongs to the separator, not to the path.
    # Without the trim, "~/" is not at the start of the value any more,
    # so the expansion is skipped and the existence check fails on a
    # path that does exist.
    track="$(printf '%s' "$track" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')"
    [ -n "$track" ] || continue
    case "$track" in
      "~") track="$HOME" ;;
      "~/"*) track="$HOME/${track#"~/"}" ;;
    esac
    [ -d "$track" ] || fail "project track $track does not exist on this machine; create it or drop it from project_tracks"
    add_args+=(--track "$track")
  done < <(printf '%s\n' "$tracks" | tr ',' '\n')
fi

if add_out="$(t3 "${add_args[@]}" 2>&1)"; then
  echo "    [OK] project registered: $project_path"
elif printf '%s' "$add_out" | grep -qF "already exists for '$project_path'"; then
  # The project is already registered at exactly this path, which is the
  # state this script wants. The message has to name this path: an
  # "already exists" that names a DIFFERENT path means the server still
  # serves the old project, and reporting success there would hide a
  # declaration that did not take effect.
  echo "    [OK] project already registered: $project_path"
  if [ -n "${STRATUM_COMPONENT_PROJECT_TITLE:-}" ] || [ -n "$tracks" ]; then
    # Upstream `t3 project add` on an existing project does not apply a
    # new title or a new track. The declarations are then not in effect,
    # so say so instead of letting the operator believe they are.
    echo "    [warn] the project was already registered; a changed project_title or project_tracks is NOT applied to it" >&2
  fi
else
  printf '%s\n' "$add_out" >&2
  fail "t3 project add failed for $project_path"
fi
