#!/usr/bin/env bash
# Usage: scripts/bench.sh <base> <tip> [benchtime]
#
# Runs BenchmarkGame (engine/bench_test.go) at <base> and at <tip>, each in a throwaway worktree
# under $TMPDIR (removed on exit), with -benchtime 8x (or [benchtime]) and -cpu 1, and prints
# for each variant and side: allocs/op, B/op, ns/op, acts/game and turns/game. Equal acts/game
# and turns/game show both sides played the same games, so their allocs/op compare.
# Run it from any worktree of the repo, at low load when the times matter.
set -uo pipefail

[ $# -ge 2 ] && [ $# -le 3 ] || { echo "usage: scripts/bench.sh <base> <tip> [benchtime]" >&2; exit 2; }
benchtime=${3:-8x}
base=$(git rev-parse --verify -q "$1^{commit}") || { echo "unknown commit: $1" >&2; exit 2; }
tip=$(git rev-parse --verify -q "$2^{commit}") || { echo "unknown commit: $2" >&2; exit 2; }

ulimit -v 8000000
tmp=$(mktemp -d "${TMPDIR:-/tmp}/bench.XXXXXX")
wt=$tmp/tree
trap 'git worktree remove --force "$wt" 2>/dev/null; rm -rf "$tmp"; git worktree prune' EXIT
git worktree add -q --detach "$wt" "$base" >/dev/null 2>&1 || { echo "cannot create $wt" >&2; exit 2; }

for side in base tip; do
	sha=$base
	[ "$side" = tip ] && sha=$tip
	git -C "$wt" checkout -q --detach "$sha"
	if ! (cd "$wt" && go test -run '^$' -bench '^BenchmarkGame$' -benchmem -benchtime "$benchtime" -cpu 1 ./engine) >"$tmp/$side" 2>&1; then
		echo "BenchmarkGame failed at $side ${sha:0:7}:" >&2
		tail -15 "$tmp/$side" >&2
		exit 1
	fi
done

# One line per variant and side, the metrics picked by unit from the benchmark's lines.
for side in base tip; do
	awk -v side="$side" '/^BenchmarkGame\// {
		delete m
		for (i = 3; i < NF; i += 2) m[$(i + 1)] = $i
		printf "%-37s %-4s allocs/op %10s  B/op %12s  ns/op %13s  acts/game %8s  turns/game %6s\n",
			$1, side, m["allocs/op"], m["B/op"], m["ns/op"], m["acts/game"], m["turns/game"]
	}' "$tmp/$side"
done | sort -s -k1,1
