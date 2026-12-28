#!/usr/bin/env bash
#
# Fails when a file is over the repository's token budget.
#
# The budget: a file may not exceed 5000 tokens, and 4000 tokens is the
# warning line. Tokens are estimated at 4 bytes each, the same ratio
# internal/kit/budget.go uses for the shipped plugin files.
# internal/kit/budget_hook_test.go pins the two together so the repo
# never answers "how big may a file be" two different ways.
#
# A file that is already over the limit may shrink, but it may not grow.
# That ratchet is what lets the gate start today: the repository already
# holds files over the limit, so the gate stops new ones and stops growth
# instead of demanding that every legacy file be split first.
#
# Usage:
#   check-file-budget.sh staged             # the files in the index
#   check-file-budget.sh range BASE HEAD    # the files changed between two commits
#
# Binary files are not measured. They are build output or images, and a
# byte count says nothing about how much context they cost.

set -euo pipefail

# The budget. Keep these three lines in the shape the pin test reads:
#   ^MAX_TOKENS=(\d+)$
#   ^WARN_TOKENS=(\d+)$
#   ^BYTES_PER_TOKEN=(\d+)$
MAX_TOKENS=5000
WARN_TOKENS=4000
BYTES_PER_TOKEN=4

MAX_BYTES=$((MAX_TOKENS * BYTES_PER_TOKEN))
WARN_BYTES=$((WARN_TOKENS * BYTES_PER_TOKEN))

usage() {
	echo "usage: $0 staged | range BASE HEAD" >&2
	exit 2
}

# size_at REF PATH prints the size of PATH in REF, or 0 when REF does not
# have it. A file that is not in the base has a base size of 0, so it
# counts as new.
size_at() {
	local size
	size=$(git cat-file -s "$1:$2" 2>/dev/null) || size=0
	echo "${size:-0}"
}

# is_binary SHA reports whether the blob holds a NUL byte. A blob whose
# size shrinks when the NUL bytes are stripped holds one.
is_binary() {
	local size text
	size=$(git cat-file -s "$1" 2>/dev/null) || return 1
	text=$(git cat-file blob "$1" 2>/dev/null | LC_ALL=C tr -d '\000' | wc -c)
	[ "$size" -ne "$text" ]
}

# is_generated PATH reports whether the file is one no agent authors. A
# lockfile is a generated index of other people's packages, and splitting
# one means nothing. Generated code is build output: the generator owns
# its size, not the author. The names below are the conventions the Go,
# JavaScript and Python ecosystems use, so a file has to be named as
# generated to be treated as generated.
is_generated() {
	case "$1" in
	*go.sum | *package-lock.json | *pnpm-lock.yaml | *.lock) return 0 ;;
	*_generated.go | *zz_generated*.go | *.pb.go | *.g.dart | *.pb.cc | *.pb.h) return 0 ;;
	*.pyc | *.pyo) return 0 ;;
	dist/* | */dist/* | vendor/* | */vendor/*) return 0 ;;
	esac
	return 1
}

# Each collector prints one "PATH<TAB>BASE_BYTES" line per file under
# consideration. PATH is the file after the change and BASE_BYTES is its
# size before the change.
collect_staged() {
	local status first second path base
	while IFS= read -r -d '' status; do
		IFS= read -r -d '' first
		case "$status" in
		R* | C*)
			IFS= read -r -d '' second
			path=$second
			if [ "${status#R}" != "$status" ]; then
				base=$(size_at HEAD "$first")
			else
				# A copy is a new file: the copy has no history.
				base=0
			fi
			;;
		*)
			path=$first
			base=$(size_at HEAD "$first")
			;;
		esac
		printf '%s\t%s\n' "$path" "$base"
	done < <(git diff --cached --name-status -z)
}

collect_range() {
	local base=$1 head=$2 status first second path base_size
	while IFS= read -r -d '' status; do
		IFS= read -r -d '' first
		case "$status" in
		R* | C*)
			IFS= read -r -d '' second
			path=$second
			if [ "${status#R}" != "$status" ]; then
				base_size=$(size_at "$base" "$first")
			else
				base_size=0
			fi
			;;
		*)
			path=$first
			base_size=$(size_at "$base" "$first")
			;;
		esac
		printf '%s\t%s\n' "$path" "$base_size"
	done < <(git diff --name-status -z "$base" "$head")
}

mode=${1:-}
case "$mode" in
staged)
	collect=collect_staged
	new_size() { git cat-file -s ":$1" 2>/dev/null || echo 0; }
	;;
range)
	[ $# -eq 3 ] || usage
	base=$2
	head=$3
	# A base or head that does not resolve must fail loudly. A script
	# that finds no files to measure and reports success is worse than no
	# check at all: it looks like the gate ran.
	git cat-file -e "$base" 2>/dev/null || {
		echo "check-file-budget: unknown base: $base" >&2
		exit 2
	}
	git cat-file -e "$head^{commit}" 2>/dev/null || {
		echo "check-file-budget: unknown head: $head" >&2
		exit 2
	}
	collect=collect_range
	new_size() { git cat-file -s "$head:$1" 2>/dev/null || echo 0; }
	;;
*)
	usage
	;;
esac

failed=""
warned=""

while IFS=$'\t' read -r path base_bytes; do
	[ -n "$path" ] || continue

	# A file no agent authors is not measured at all.
	if is_generated "$path"; then
		continue
	fi

	size=$(new_size "$path")
	[ "$size" -gt 0 ] || continue

	# A file under the warning line produces no message, so it is not worth
	# a binary check. Above it, a binary file is not measured: it is build
	# output or an image, and a byte count says nothing about the context
	# it costs.
	if [ "$size" -gt "$WARN_BYTES" ]; then
		sha=$(git rev-parse ":$path" 2>/dev/null || true)
		if [ "$mode" = "range" ]; then
			sha=$(git rev-parse "$head:$path" 2>/dev/null || true)
		fi
		[ -n "$sha" ] || continue
		if is_binary "$sha"; then
			continue
		fi
	fi

	if [ "$size" -le "$MAX_BYTES" ]; then
		if [ "$size" -gt "$WARN_BYTES" ]; then
			warned="$warned$path
"
		fi
		continue
	fi

	if [ "$size" -gt "$base_bytes" ]; then
		failed="$failed$path
"
	else
		# Already over the limit and not growing. It has to be split
		# eventually, but it does not block this change.
		warned="$warned$path
"
	fi
done < <("$collect" "${2:-}" "${3:-}")

if [ -n "$warned" ]; then
	echo "token budget: these files are at or over ${WARN_TOKENS} tokens and should be split:"
	printf '%s' "$warned" | sed 's/^/  /'
fi

if [ -n "$failed" ]; then
	echo ""
	echo "token budget: these files are over ${MAX_TOKENS} tokens (${MAX_BYTES} bytes) and grew:"
	printf '%s' "$failed" | sed 's/^/  /'
	echo ""
	echo "Split the file at a module boundary rather than trimming it."
	echo "The pieces have to be usable on their own: a split that leaves"
	echo "them changing together has only moved the cost around."
	exit 1
fi

exit 0
