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
SKIP=0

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

# skip <name> <reason>
#
# A case that CANNOT run on this machine is reported, not silently
# dropped and not counted as a pass. The tally carries the count so
# passed + failed + skipped always adds up to the number of checks: a
# case that did not run must never look like a case that ran and went
# clean.
skip() {
  SKIP=$((SKIP + 1))
  printf '  [SKIP] %s\n' "$1"
  printf '         %s\n' "$2"
}

# cgo_available
#
# Whether a cgo target can be compiled here at all. Asked of `go env`
# rather than of $CGO_ENABLED, because the default lives in the go env
# file and an unset variable does not mean cgo is on. Both reasons are
# properties of the MACHINE, not of the build cache, so a case that
# needs cgo says which one it hit instead of reporting a cache bug.
cgo_available() {
  cg_enabled="$(go env CGO_ENABLED 2>/dev/null)" || cg_enabled=""
  [ "$cg_enabled" = 1 ] || return 1
  cg_cc="$(go env CC 2>/dev/null)" || cg_cc=""
  [ -n "$cg_cc" ] || return 1
  command -v "$cg_cc" >/dev/null 2>&1 || return 1
  return 0
}

# cgo_unavailable_reason - why cgo_available said no, in one line.
cgo_unavailable_reason() {
  cg_enabled="$(go env CGO_ENABLED 2>/dev/null)" || cg_enabled=""
  if [ "$cg_enabled" != 1 ]; then
    printf 'go env says CGO_ENABLED=%s' "${cg_enabled:-<unset>}"
    return 0
  fi
  cg_cc="$(go env CC 2>/dev/null)" || cg_cc=""
  printf 'the C compiler %s is not on this machine' "${cg_cc:-<unset>}"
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
#
# The .c file has to belong to a package that ACTUALLY compiles it, or
# the case proves nothing: a .c file sitting at the module root is not
# part of any cgo target, so changing it would not change the binary
# even with a perfect cache key. So the module gets a real cgo package,
# the binary calls into it, and the case then CHANGES the C source of
# that package.
#
# The .c file lives in the package directory with a separate header
# that the cgo preamble includes. Two other shapes do not work: a .c
# file in a SUBDIRECTORY is not a tracked build input, so Go reuses the
# old object and the changed value never reaches the binary; and a .c
# file included from the preamble AND compiled as a package source is
# defined twice, and the link fails on the duplicate symbol.
mkdir -p "$MOD/cgolib"
cat > "$MOD/cgolib/helper.h" <<'EOF'
int helper_value(void);
EOF
cat > "$MOD/cgolib/helper.c" <<'EOF'
#include "helper.h"
int helper_value(void) { return 1; }
EOF
cat > "$MOD/cgolib/cgolib.go" <<'EOF'
package cgolib

// #include "helper.h"
import "C"

func Value() int { return int(C.helper_value()) }
EOF
cat > "$MOD/cmd/stratum/main.go" <<'EOF'
package main

import (
	"fmt"

	"example.com/cacheprobe/cgolib"
)

func main() { fmt.Println("build", cgolib.Value()) }
EOF

build "$WORK/seven" && rc=0 || rc=$?
if ! cgo_available; then
  # The case cannot run, so it is reported as skipped with the reason.
  # A silent pass here would claim coverage this machine never had.
  cgo_reason="$(cgo_unavailable_reason)"
  skip 'a cgo target builds' "$cgo_reason"
  skip 'an unchanged cgo target reuses the cached build' "$cgo_reason"
  skip 'a changed C source rebuilds instead of reusing' "$cgo_reason"
  skip 'the rebuilt binary carries the changed C value' "$cgo_reason"
elif [ "$rc" -eq 0 ]; then
  check 'a cgo target builds' 0 ''

  # The baseline for the change case: the cgo package is built once, so
  # the next change has something to reuse.
  build "$WORK/sevenb" && rc=0 || rc=$?
  if [ "$rc" -eq 0 ] && grep -q 'reusing cached stratum build' "$WORK/last.log"; then
    check 'an unchanged cgo target reuses the cached build' 0 ''
  else
    check 'an unchanged cgo target reuses the cached build' 1 "the build log said: $(cat "$WORK/last.log")"
  fi

  # Now CHANGE the C source of the cgo package. The binary's output
  # changes with it, so a stale binary would be visible, not just
  # differently keyed.
  cat > "$MOD/cgolib/helper.c" <<'EOF'
#include "helper.h"
int helper_value(void) { return 42; }
EOF

  build "$WORK/seven" && rc=0 || rc=$?
  if [ "$rc" -eq 0 ] && ! grep -q 'reusing cached stratum build' "$WORK/last.log"; then
    check 'a changed C source rebuilds instead of reusing' 0 ''
  else
    check 'a changed C source rebuilds instead of reusing' 1 "the build log said: $(cat "$WORK/last.log")"
  fi

  # And the rebuilt binary really carries the new C value. Without this
  # the case would pass on a rebuild that produced the old bytes.
  if "$WORK/seven" 2>/dev/null | grep -q 'build 42'; then
    check 'the rebuilt binary carries the changed C value' 0 ''
  else
    check 'the rebuilt binary carries the changed C value' 1 "the binary said: $("$WORK/seven" 2>&1)"
  fi
else
  check 'a cgo target builds' 1 "the build log said: $(cat "$WORK/last.log")"
  skip 'an unchanged cgo target reuses the cached build' 'the cgo build above failed, so there is nothing to reuse'
  skip 'a changed C source rebuilds instead of reusing' 'the cgo build above failed, so there is nothing to change'
  skip 'the rebuilt binary carries the changed C value' 'the cgo build above failed, so there is no binary to run'
fi

# 7b. An EMBEDDED asset is a build input: the compiler copies its
# bytes INTO the binary, so changing the asset changes the binary
# without changing any .go file.
#
# This case must not depend on cgo. It imports only the embed package:
# an embed asset is a build input on every machine, so coupling it to
# the cgo package above would have skipped a check that can run here.
#
# The asset has to be found by the //go:embed DIRECTIVE, not by
# extension: an embed pattern may name any file - a .json, a .tmpl, a
# file with no extension - so an extension allowlist would miss the
# ones that matter.
mkdir -p "$MOD/embedpkg"
cat > "$MOD/embedpkg/embedpkg.go" <<'EOF'
package embedpkg

import _ "embed"

//go:embed asset.json
var Asset string
EOF
cat > "$MOD/embedpkg/asset.json" <<'EOF'
{"value": "one"}
EOF
cat > "$MOD/cmd/stratum/main.go" <<'EOF'
package main

import (
	"fmt"

	"example.com/cacheprobe/embedpkg"
)

func main() { fmt.Println("build", embedpkg.Asset) }
EOF

build "$WORK/embedone" && rc=0 || rc=$?
if [ "$rc" -eq 0 ]; then
  check 'a package with an embedded asset builds' 0 ''
else
  check 'a package with an embedded asset builds' 1 "the build log said: $(cat "$WORK/last.log")"
fi

build "$WORK/embedone" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'an unchanged embedded asset reuses the cached build' 0 ''
else
  check 'an unchanged embedded asset reuses the cached build' 1 "the build log said: $(cat "$WORK/last.log")"
fi

cat > "$MOD/embedpkg/asset.json" <<'EOF'
{"value": "two"}
EOF

build "$WORK/embedone" && rc=0 || rc=$?
if [ "$rc" -eq 0 ] && ! grep -q 'reusing cached stratum build' "$WORK/last.log"; then
  check 'a changed embedded asset rebuilds instead of reusing' 0 ''
else
  check 'a changed embedded asset rebuilds instead of reusing' 1 "the build log said: $(cat "$WORK/last.log")"
fi

# And the rebuilt binary really carries the new asset value. Without
# this the case would pass on a rebuild that produced the old bytes.
if "$WORK/embedone" 2>/dev/null | grep -q 'two'; then
  check 'the rebuilt binary carries the changed embedded asset' 0 ''
else
  check 'the rebuilt binary carries the changed embedded asset' 1 "the binary said: $("$WORK/embedone" 2>&1)"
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

# The skip count is part of the tally, because a check that did not run
# is not a check that passed: passed + failed + skipped is the number of
# checks this script has, and the operator can always see how many were
# not exercised on this machine.
printf '\nbuild cache regression: %d passed, %d failed' "$PASS" "$FAIL"
[ "$SKIP" -gt 0 ] && printf ', %d skipped' "$SKIP"
printf '\n'
[ "$FAIL" -eq 0 ] || exit 1
exit 0
