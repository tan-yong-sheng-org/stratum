#!/usr/bin/env bash
# verify-build-cache.sh - regression cases for the stratum build cache.
#
# Usage: scripts/verify-build-cache.sh
#
# The harness is sourced many times in one gate pass, and each source
# used to run `go build`. These cases pin the contract of the build
# cache that replaced it:
#
#   - unchanged sources reuse the cached binary
#   - changed sources rebuild, and the new binary is not the old one
#   - a source that cannot be built fails loudly instead of caching
#
# The cases drive a tiny throwaway Go module instead of the real
# repository, so they are fast and they cannot touch the working tree.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
: "${REPO_ROOT:=$(cd "$SCRIPT_DIR/../../../.." && pwd)}"
BUILD="$SCRIPT_DIR/build-stratum.sh"

PASS=0
FAIL=0

WORK="$(mktemp -d "${TMPDIR:-/tmp}/stratum-build-cache.XXXXXX")" || {
  printf 'verify-build-cache: cannot create a scratch directory\n' >&2
  exit 1
}
[ -n "$WORK" ] && [ -d "$WORK" ] || {
  printf 'verify-build-cache: mktemp returned no usable directory\n' >&2
  exit 1
}
# The scratch directory is removed on the way out. Without this every
# run of this script left its throwaway module, its binaries and its
# build cache under /tmp, and they accumulated one set per run.
trap 'rm -rf -- "$WORK"' EXIT

MOD="$WORK/repo"
mkdir -p "$MOD/cmd/stratum"
CACHE="$WORK/cache"
# Keep the case's cache out of the repository's own cache.
export STRATUM_VERIFY_BUILD_CACHE="$CACHE"

cat > "$MOD/go.mod" <<'EOF'
module example.com/cacheprobe

go 1.24.0
EOF

cat > "$MOD/cmd/stratum/main.go" <<'EOF'
package main

import "fmt"

func main() { fmt.Println("build one") }
EOF

check() {
  if [ "$2" -eq 0 ]; then
    PASS=$((PASS + 1))
    printf '  [PASS] %s\n' "$1"
  else
    FAIL=$((FAIL + 1))
    printf '  [FAIL] %s\n' "$1"
    printf '         %s\n' "$3"
  fi
}

# build <out> -> writes the build log to $WORK/last.log
build() {
  "$BUILD" "$MOD" "$1" > "$WORK/last.log" 2>&1
}

if [ ! -x "$BUILD" ]; then
  printf 'verify-build-cache: %s is not executable\n' "$BUILD" >&2
  exit 1
fi

# 1. The first build has nothing to reuse.
build "$WORK/one" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && [ -x "$WORK/one" ]; then
  check 'a first build produces a binary' 0 ''
else
  check 'a first build produces a binary' 1 "the build failed: $(cat "$WORK/last.log")"
fi

if grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a first build does not claim to reuse a build' 1 'it reused a build with no cache'
else
  check 'a first build does not claim to reuse a build' 0 ''
fi

# 2. The second build, with nothing changed, reuses the cached binary.
build "$WORK/two" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'an unchanged tree reuses the cached build' 0 ''
else
  check 'an unchanged tree reuses the cached build' 1 "the build log said: $(cat "$WORK/last.log")"
fi

if [ -x "$WORK/one" ] && [ -x "$WORK/two" ] && cmp -s "$WORK/one" "$WORK/two"; then
  check 'the reused binary is byte for byte the cached one' 0 ''
else
  check 'the reused binary is byte for byte the cached one' 1 'the binaries differ'
fi

# 3. A changed source file rebuilds, and the new binary differs.
cat > "$MOD/cmd/stratum/main.go" <<'EOF'
package main

import "fmt"

func main() { fmt.Println("build two") }
EOF

build "$WORK/three" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a changed source file rebuilds instead of reusing' 1 'it reused a stale build'
else
  check 'a changed source file rebuilds instead of reusing' 0 ''
fi

if [ -x "$WORK/three" ] && [ -x "$WORK/one" ] && ! cmp -s "$WORK/one" "$WORK/three"; then
  check 'the rebuilt binary differs from the stale one' 0 ''
else
  check 'the rebuilt binary differs from the stale one' 1 'the binaries are identical'
fi

if [ -x "$WORK/three" ] && "$WORK/three" | grep -q 'build two'; then
  check 'the rebuilt binary contains the changed source' 0 ''
else
  check 'the rebuilt binary contains the changed source' 1 'the binary does not run the new code'
fi

# 4. A changed go.mod rebuilds: the module metadata is part of the key.
cat > "$MOD/go.mod" <<'EOF'
module example.com/cacheprobe

go 1.24.0

// a comment that changes the module file
EOF

build "$WORK/four" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && ! grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a changed go.mod rebuilds instead of reusing' 0 ''
else
  check 'a changed go.mod rebuilds instead of reusing' 1 "the build log said: $(cat "$WORK/last.log")"
fi

# 5. A new source file rebuilds: the key covers the file SET, not just
# the contents of the files that were there before.
cat > "$MOD/cmd/stratum/extra.go" <<'EOF'
package main

func extra() int { return 2 }
EOF

build "$WORK/five" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && ! grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a new source file rebuilds instead of reusing' 0 ''
else
  check 'a new source file rebuilds instead of reusing' 1 "the build log said: $(cat "$WORK/last.log")"
fi

# 6. A RENAMED source file rebuilds: the key covers the PATH of every
# file as well as its content.
#
# The rename keeps the CONTENT identical and changes only the path.
# That is exactly the case a content-only key cannot see: the list of
# content ids is the same before and after, so a key built from
# content alone is unchanged, and a binary built for the old layout is
# silently reused for the new one.
#
# The renamed file is excluded from the build by a build tag, so the
# rename does not change what compiles and the case fails ONLY if the
# key noticed the path. And the new name keeps the file in the same
# place in the sorted list, so the list of content ids is unchanged
# too - otherwise the case would pass for the wrong reason.
cat > "$MOD/cmd/stratum/aaa.go" <<'EOF'
//go:build ignore

package main

func ignored() int { return 1 }
EOF
build "$WORK/fiveb" && rc=0 || rc=$?
mv "$MOD/cmd/stratum/aaa.go" "$MOD/cmd/stratum/aaa2.go"

build "$WORK/six" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && ! grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a renamed source file rebuilds instead of reusing' 0 ''
else
  check 'a renamed source file rebuilds instead of reusing' 1 "the build log said: $(cat "$WORK/last.log")"
fi

# Put the file back, so the cases that follow start from a known tree.
mv "$MOD/cmd/stratum/aaa2.go" "$MOD/cmd/stratum/aaa.go"

# 7. A changed C source rebuilds: a cgo package compiles the .c
# files, so they are build inputs whether or not they are Go.
cat > "$MOD/helper.c" <<'EOF'
int helper_value(void) { return 1; }
EOF

build "$WORK/seven" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && ! grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a changed C source rebuilds instead of reusing' 0 ''
else
  check 'a changed C source rebuilds instead of reusing' 1 "the build log said: $(cat "$WORK/last.log")"
fi

# 8. A tree that cannot build fails loudly and caches nothing.
BROKEN="$WORK/broken"
mkdir -p "$BROKEN/cmd/stratum"
cat > "$BROKEN/go.mod" <<'EOF'
module example.com/broken

go 1.24.0
EOF
cat > "$BROKEN/cmd/stratum/main.go" <<'EOF'
package main

func main() { this is not go }
EOF

"$BUILD" "$BROKEN" "$WORK/broken-bin" > "$WORK/broken.log" 2>&1 && rc=0 || rc=$?
if [ "$rc" -ne 0 ] && [ ! -x "$WORK/broken-bin" ]; then
  check 'a broken tree fails the build and leaves no binary' 0 ''
else
  check 'a broken tree fails the build and leaves no binary' 1 "exit $rc, the build log said: $(cat "$WORK/broken.log")"
fi

printf '\nbuild cache regression: %d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
