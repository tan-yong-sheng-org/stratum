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

# canonical_path folds a path with no external tool: trailing slashes
# gone, "." dropped, ".." resolved against the segments above it.
#
# It is the fallback for a host with no realpath. macOS did not ship one
# for a long time, and BSD realpath has no -m flag for a path that does
# not exist yet, so the folding is done here instead - the same way a
# reader of the path would do it by hand.
#
# The segments are walked one at a time rather than with a substitution
# loop, so a ".." that climbs above the root stops at the root instead
# of escaping it.
canonical_path() {
  local p="$1" seg res="" part abs=1
  local -a parts=() kept=()
  case "$p" in
    /*) ;;
    *) p="./$p"; abs=0 ;;
  esac
  local IFS="/"
  read -r -a parts <<< "$p"
  for seg in "${parts[@]}"; do
    case "$seg" in
      ""|".") continue ;;
      "..")
        if [ ${#kept[@]} -gt 0 ] && [ "${kept[${#kept[@]}-1]}" != ".." ]; then
          # The ".." climbs onto the segment below it. A segment that
          # is itself a ".." is not climbed onto: ".." cancels another
          # "..", it does not cancel it.
          kept=("${kept[@]:0:${#kept[@]}-1}")
        elif [ "$abs" -eq 1 ]; then
          # An absolute path stops at the root: a ".." above the root
          # climbs nowhere.
          :
        else
          # A relative path keeps the "..". Folding it away would move
          # the declaration onto a different directory - "../app"
          # would become "./app" - and the path is registered and
          # reported verbatim, so the wrong project would be named.
          kept+=("..")
        fi
        ;;
      *) kept+=("$seg") ;;
    esac
  done
  for part in "${kept[@]}"; do
    if [ -z "$res" ]; then
      res="$part"
    else
      res="$res/$part"
    fi
  done
  if [ -z "$res" ]; then
    # The root, when the path was absolute; the current directory, when
    # it was not. A relative path stays relative.
    if [ "$abs" -eq 1 ]; then
      res="/"
    else
      res="."
    fi
  elif [ "$abs" -eq 1 ]; then
    # An absolute path is written from the root.
    res="/$res"
  elif [ "${kept[0]:-}" != ".." ]; then
    # A relative path that does not start with ".." is written from the
    # current directory, so it says so. One that DOES start with ".."
    # is left alone: "./../app" and "../app" name the same place, and
    # the shorter one is the declared one.
    res="./$res"
  fi
  printf '%s\n' "$res"
}

# resolve_project_path prints the canonical form of a path: symlinks
# resolved, trailing slashes gone, "." and ".." folded.
#
# realpath does the whole job when the host has one. A host without it -
# macOS did not ship one for a long time - falls back to the shell: a
# subshell that changes into the directory and asks for the physical
# path resolves the symlinks the same way realpath does, and the folding
# above handles a path that is not there yet.
resolve_project_path() {
  local p="$1"
  if [ -d "$p" ]; then
    if command -v realpath >/dev/null 2>&1; then
      realpath "$p" 2>/dev/null && return 0
    fi
    # `cd -P` then `pwd -P` is the portable spelling of realpath: the
    # subshell changes into the directory and reports the physical path,
    # with the symlinks followed. The path is made relative-safe first,
    # so a name that starts with a dash is not read as an option.
    case "$p" in
      /*) (cd -P "$p" 2>/dev/null && pwd -P) && return 0 ;;
      *)  (cd -P "./$p" 2>/dev/null && pwd -P) && return 0 ;;
    esac
  fi
  canonical_path "$p"
}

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
#
# `realpath -m` is GNU-only; BSD realpath (macOS) has no such flag and
# fails on a path that does not exist. So the resolution has two forms:
# realpath when the host has it, and a pure-shell folding when it does
# not. Both give the same answer for a path that has no symlink in it,
# and the path is checked for existence right after - a project the
# machine does not have is refused before anything is registered.
# The path is checked for existence AS DECLARED, before the resolution
# below rewrites it. The resolution folds "." and ".." segments, and a
# declaration like "code/.." folds onto the directory the script was
# launched from - the component directory - which exists. The gate on
# the folded path would pass and the component directory would be
# registered as the project, in place of the declared one.
declared_project_path="$project_path"
project_path="$(resolve_project_path "$project_path")"
[ -d "$declared_project_path" ] || fail "project path $declared_project_path does not exist on this machine; create it or drop the project_path declaration"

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
