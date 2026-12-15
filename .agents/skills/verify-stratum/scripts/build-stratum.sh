#!/usr/bin/env bash
# build-stratum.sh - build stratum, or reuse a build whose inputs match.
#
# Usage: scripts/build-stratum.sh <repo-root> <out-binary>
#
# The harness is sourced dozens of times in one gate pass (every feature
# script, every probe case, and the portability suite that re-runs the
# probe suite), and each source used to run `go build`. That is ~60
# identical builds of the same working tree.
#
# A build is reused only when its key matches. The key covers:
#
#   - the PATH and the CONTENT of every build input in the repo (not
#     mtime or size): every .go file, plus go.mod, go.sum, go.work,
#     and any C/assembly/header source a cgo package pulls in
#   - the toolchain and platform: GOVERSION, GOOS, GOARCH, CGO_ENABLED,
#     GOFLAGS, GOEXPERIMENT
#   - the build flags used below
#
# The PATH matters as much as the content. Hashing only the content
# meant that MOVING a .go file to another package produced the same
# key, so a binary built for one package layout was reused for
# another - and the reuse is silent, because the key matched.
#
# The toolchain is read from INSIDE the repo. `go env` run from the
# caller's directory can report the GOVERSION of a different module -
# under GOTOOLCHAIN=auto the toolchain is chosen per module - so a key
# computed outside the repo could describe a toolchain that did not
# build the binary.
#
# So a source change always changes the key and rebuilds, and a
# different toolchain never reuses a binary it did not produce.
# `-buildvcs=false` keeps the binary a pure function of those inputs:
# otherwise a new commit or a dirty tree changes the bytes without
# changing the code under test.
#
# If the key cannot be computed (no git, no go, unusable cache), the
# script falls back to a plain build: slower, never stale.
#
# Environment:
#   STRATUM_VERIFY_BUILD_CACHE  cache dir (default: <repo>/.pi/verify-build-cache)

set -uo pipefail

repo="${1:?usage: build-stratum.sh <repo-root> <out-binary>}"
out="${2:?usage: build-stratum.sh <repo-root> <out-binary>}"

cache="${STRATUM_VERIFY_BUILD_CACHE:-$repo/.pi/verify-build-cache}"

build_fresh() {
  bf_tmp="$out.tmp.$$"
  if ! ( cd "$repo" && go build -buildvcs=false -o "$bf_tmp" ./cmd/stratum ); then
    rm -f "$bf_tmp"
    return 1
  fi
  mv -f "$bf_tmp" "$out"
}

build_key() {
  bk_files="$(
    cd "$repo" || exit 1
    find . -path ./.git -prune -o -path ./.pi -prune -o -type f \
      \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' -o -name 'go.work' \
         -o -name '*.c' -o -name '*.h' -o -name '*.s' -o -name '*.S' \) -print 2>/dev/null \
      | LC_ALL=C sort
  )" || return 1
  [ -n "$bk_files" ] || return 1
  # The PATH is hashed WITH the content, not instead of it: the same
  # bytes at a different path are a different package layout.
  bk_content="$(
    cd "$repo" || exit 1
    {
      printf '%s\n' "$bk_files" | LC_ALL=C sort
      printf '%s\n' "$bk_files" | git hash-object --stdin-paths 2>/dev/null
    } | git hash-object --stdin 2>/dev/null
  )" || return 1
  [ -n "$bk_content" ] || return 1
  # The toolchain is read from INSIDE the repo, because `go env` from
  # the caller's directory can report the GOVERSION of a DIFFERENT
  # module - under GOTOOLCHAIN=auto the toolchain is chosen per module
  # - and then the key would describe a toolchain that never built the
  # binary.
  bk_env="$( cd "$repo" && go env GOVERSION GOOS GOARCH CGO_ENABLED GOFLAGS GOEXPERIMENT 2>/dev/null )" || return 1
  printf 'content %s\nflags -buildvcs=false ./cmd/stratum\n%s\n' "$bk_content" "$bk_env" \
    | git hash-object --stdin 2>/dev/null
}

key="$(build_key)" || key=""

if [ -n "$key" ]; then
  cached="$cache/stratum-$key"
  if [ -x "$cached" ]; then
    printf 'reusing cached stratum build %s\n' "$key"
    if cp "$cached" "$out"; then
      exit 0
    fi
  fi
fi

printf 'building stratum from %s\n' "$repo"
build_fresh || exit 1
[ -x "$out" ] || exit 1

# Store the build for the next source with the same key. The cache is
# best effort: a failed mkdir/cp does not fail the run, it only costs a
# rebuild next time.
if [ -n "$key" ]; then
  if mkdir -p -- "$cache" 2>/dev/null; then
    cp "$out" "$cache/.stratum-$key.tmp.$$" 2>/dev/null \
      && mv -f "$cache/.stratum-$key.tmp.$$" "$cache/stratum-$key" 2>/dev/null \
      || rm -f "$cache/.stratum-$key.tmp.$$" 2>/dev/null || true
  fi
fi
exit 0
