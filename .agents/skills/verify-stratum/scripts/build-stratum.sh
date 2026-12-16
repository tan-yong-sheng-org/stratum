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
#     any C/assembly/header source a cgo package pulls in, and every
#     EMBEDDED asset
#   - the toolchain and platform: the WHOLE `go env -json` output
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

# embed_assets
#
# Prints the path of every file a //go:embed directive pulls into the
# build. An embedded asset is a build input exactly like a .go file: the
# compiler copies its bytes INTO the binary, so changing the asset
# changes the binary without changing any .go file.
#
# The assets cannot be found by extension. A //go:embed directive may
# name any file - a .json, a .tmpl, a .sql, a file with no extension at
# all - so an extension allowlist would miss the ones that matter. The
# directives are read instead, and each pattern is resolved against the
# directory of the file that declares it.
#
# A pattern that resolves to nothing is skipped rather than failing the
# key: an embed pattern may legitimately match no file (the build
# already rejects that case), and a key that cannot be computed must
# fall back to a plain build, never to a stale one.
embed_assets() {
  ea_dirs=""
  for ea_go in $(grep -rlE '^\s*//\s*go:embed ' --include='*.go' . 2>/dev/null); do
    ea_dir="$(dirname "$ea_go")"
    ea_dirs="$ea_dirs $ea_dir"
  done
  [ -n "$ea_dirs" ] || return 0
  for ea_dir in $ea_dirs; do
    for ea_pat in $(grep -hoE '^\s*//\s*go:embed\s+.*$' --include='*.go' "$ea_dir"/*.go 2>/dev/null |
      sed -E 's@^\s*//\s*go:embed\s+@@'); do
      # The directive may name several patterns, and may use the "all:"
      # prefix, which means every file in the directory.
      for ea_one in $ea_pat; do
        case "$ea_one" in
          all:*)
            find "$ea_dir/${ea_one#all:}" -type f -print 2>/dev/null
            ;;
          *)
            # A single pattern: let the shell expand it relative to the
            # declaring directory.
            for ea_hit in "$ea_dir"/$ea_one; do
              [ -f "$ea_hit" ] && printf '%s\n' "$ea_hit"
            done
            ;;
        esac
      done
    done
  done
  return 0
}

build_key() {
  bk_files="$(
    cd "$repo" || exit 1
    {
      find . -path ./.git -prune -o -path ./.pi -prune -o -type f \
        \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' -o -name 'go.work' \
           -o -name '*.c' -o -name '*.h' -o -name '*.s' -o -name '*.S' \) -print 2>/dev/null
      embed_assets
    } | LC_ALL=C sort -u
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
  #
  # The WHOLE environment is hashed, not a hand-picked list. A list of
  # six settings misses GOAMD64, the cgo compiler and linker, and every
  # other setting that can change the bytes the compiler emits - so a
  # binary built under different build inputs would be reused under a key
  # that says it is the same. `go env -json` is the complete answer and
  # costs nothing extra.
  #
  # ONE field is normalised away: GOGCCFLAGS carries the build
  # directory's own path (-ffile-prefix-map=/tmp/go-buildNNNNN=...), and
  # that path is different on every invocation. Hashing it raw would
  # make every key unique and the cache would never hit at all.
  #
  # The pattern matches `file-prefix-map=` and not `-file-prefix-map=`:
  # the flag is spelled with TWO f's (-ffile-prefix-map=), so a pattern
  # that expects a single hyphen before "file" never matches, the
  # volatile path stays in the key, and the cache silently stops
  # hitting.
  bk_env="$( cd "$repo" && go env -json 2>/dev/null )" || return 1
  [ -n "$bk_env" ] || return 1
  bk_env="$( printf '%s\n' "$bk_env" | sed -E 's!(file-prefix-map=)[^"]*!\1!g' )" || return 1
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
