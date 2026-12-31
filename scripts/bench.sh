#!/usr/bin/env bash
# Usage: scripts/bench.sh <base> <tip> [benchtime]
#        scripts/bench.sh --compare <base.out> <tip.out>
#        scripts/bench.sh --run <out> [benchtime]
#
# Runs BenchmarkGame (sim/bench_test.go) at <base> and at <tip>, each in a throwaway worktree
# under $TMPDIR (removed on exit), with -count 3, -benchtime 8x (or [benchtime]) and -cpu 1, then
# compares them. --compare compares two outputs of that go test command; --run plays it in this
# checkout and writes its output to <out>.
#
# For each variant it prints a line per side (allocs/op as the min-max of its runs, the largest B/op,
# the smallest ns/op, acts/game and turns/game), then the verdict:
#   ok             the tip's largest allocs/op is at most the base's largest plus the tolerance:
#                  the base's spread (max - min), or 1% of its largest if that is more;
#   ABOVE +N (+x%) the tip's largest allocs/op exceeds the base's largest by N, past the tolerance;
#   GAMES DIFFER   a run played other games (acts/game or turns/game), or one side lacks the variant
#                  or acts/game, so allocs/op don't compare. When both sides have acts/game, the change
#                  of the largest allocs/op per act follows, as "(per act +x%)": information, no gate,
#                  as a change of games alone moves it by more than 10%.
# Exits 3 when a variant is ABOVE, else 0; 1 when the benchmark fails, 2 on bad arguments.
# Run it from any worktree of the repo; ns/op means something only at low load.
# A run that plays waits for one of the machine's two slots for heavy runs (scripts/run-lock.sh).
set -uo pipefail

# A hook exports GIT_DIR and the like, naming the repository it runs for: unset as git unsets
# them to run a command in another repository, they leave git -C to find each worktree's own.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

# -trimpath leaves the directory out of what go builds, so that every worktree, the throwaway
# ones included, shares one build cache.
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-trimpath"

# shellcheck source=scripts/run-lock.sh
. "$(dirname "${BASH_SOURCE[0]}")/run-lock.sh"

usage() {
	echo "usage: scripts/bench.sh <base> <tip> [benchtime] | --compare <base.out> <tip.out> | --run <out> [benchtime]" >&2
	exit 2
}

# play runs BenchmarkGame in the directory, writing go's output to the file; it exits 1 when the benchmark fails, naming it by the label.
play() {
	local dir=$1 out=$2 benchtime=$3 label=$4
	# The first play takes the slot, and both sides of a comparison run under it.
	take_slot
	if ! (ulimit -v 8000000 && cd "$dir" && go test -run '^$' -bench '^BenchmarkGame$' -benchmem -benchtime "$benchtime" -cpu 1 -count 3 ./sim) >"$out" 2>&1; then
		echo "BenchmarkGame failed at $label:" >&2
		tail -15 "$out" >&2
		exit 1
	fi
}

# compare prints the lines and verdicts of the outputs base and tip, and exits 3 unless every variant is ok.
compare() {
	local f
	for f in "$1" "$2"; do
		grep -q '^BenchmarkGame/' "$f" 2>/dev/null || { echo "no run of BenchmarkGame in $f" >&2; exit 2; }
	done
	awk '
		# listed appends v to the comma-separated list of the distinct values of what for k, unless there already.
		function listed(list, k, what, v) {
			if ((k, what, v) in seen) return list
			seen[k, what, v] = 1
			return list == "" ? v : list "," v
		}
		# past tells whether tip exceeds hi, the largest of the base lo-hi, by more than its spread, or 1% of hi if that is more.
		function past(lo, hi, tip,    tolerance) {
			tolerance = hi - lo
			if (hi * 0.01 > tolerance) tolerance = hi * 0.01
			return tip - hi > tolerance
		}
		FNR == 1 { side = (++file == 1) ? "base" : "tip" }
		/^BenchmarkGame\// {
			delete m
			for (i = 3; i < NF; i += 2) m[$(i + 1)] = $i
			if (!("allocs/op" in m)) next # the bare name go prints before a benchmark output of its own
			name = $1; sub(/-[0-9]+$/, "", name) # the GOMAXPROCS suffix of a -cpu other than 1
			k = name SUBSEP side; a = m["allocs/op"] + 0
			# Read as strings once: gawk 5.2 frees twice a missing element passed to a function, then deleted.
			act = m["acts/game"] ""; turn = m["turns/game"] ""
			names[name] = 1
			if (act + 0 > 0) {
				pa = a / act
				if (!(k in pahi) || pa > pahi[k]) pahi[k] = pa
			} else {
				noacts[name] = 1
			}
			if (!(k in runs) || a < lo[k]) lo[k] = a
			if (!(k in runs) || a > hi[k]) hi[k] = a
			if (!(k in runs) || m["B/op"] + 0 > bytes[k]) bytes[k] = m["B/op"] + 0
			if (!(k in runs) || m["ns/op"] + 0 < ns[k]) ns[k] = m["ns/op"] + 0
			acts[k] = listed(acts[k], k, "acts", act)
			turns[k] = listed(turns[k], k, "turns", turn)
			before = played[name]
			played[name] = listed(played[name], name, "games", act " " turn)
			if (played[name] != before && before != "") differ[name] = 1
			runs[k]++
		}
		END {
			failed = 0
			for (name in names) {
				for (s = 0; s < 2; s++) {
					side = s ? "tip" : "base"; k = name SUBSEP side
					if (k in runs)
						printf "%-37s %-4s allocs/op %15s  B/op %12.0f  ns/op %13.0f  acts/game %8s  turns/game %6s\n",
							name, side, lo[k] "-" hi[k], bytes[k], ns[k], acts[k], turns[k]
					else
						printf "%-37s %-4s no run\n", name, side
				}
				b = name SUBSEP "base"; t = name SUBSEP "tip"
				if (!(b in runs) || !(t in runs) || (name in noacts)) {
					verdict = "GAMES DIFFER"
				} else if (name in differ) {
					verdict = sprintf("GAMES DIFFER (per act %+.2f%%)", 100 * (pahi[t] - pahi[b]) / pahi[b])
				} else if (past(lo[b], hi[b], hi[t])) {
					verdict = sprintf("ABOVE +%d (+%.2f%%)", hi[t] - hi[b], 100 * (hi[t] - hi[b]) / hi[b])
					failed = 1
				} else {
					verdict = "ok"
				}
				printf "%-37s %s\n", name, verdict
			}
			exit failed ? 3 : 0
		}' "$1" "$2" | sort -s -k1,1
}

case ${1:-} in
--compare)
	[ $# -eq 3 ] || usage
	compare "$2" "$3"
	exit
	;;
--run)
	[ $# -ge 2 ] && [ $# -le 3 ] || usage
	play "$(cd "$(dirname "$0")/.." && pwd)" "$2" "${3:-8x}" "$(git rev-parse --short HEAD 2>/dev/null)"
	exit
	;;
esac

[ $# -ge 2 ] && [ $# -le 3 ] || usage
benchtime=${3:-8x}
base=$(git rev-parse --verify -q "$1^{commit}") || { echo "unknown commit: $1" >&2; exit 2; }
tip=$(git rev-parse --verify -q "$2^{commit}") || { echo "unknown commit: $2" >&2; exit 2; }

tmp=$(mktemp -d "${TMPDIR:-/tmp}/bench.XXXXXX")
wt=$tmp/tree
trap 'git worktree remove --force "$wt" 2>/dev/null; rm -rf "$tmp"; git worktree prune' EXIT
git worktree add -q --detach "$wt" "$base" >/dev/null 2>&1 || { echo "cannot create $wt" >&2; exit 2; }

for side in base tip; do
	sha=$base
	[ "$side" = tip ] && sha=$tip
	git -C "$wt" checkout -q --detach "$sha"
	play "$wt" "$tmp/$side" "$benchtime" "$side ${sha:0:7}"
done
compare "$tmp/base" "$tmp/tip"
