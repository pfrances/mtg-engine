#!/usr/bin/env bash
# Usage: scripts/mutate.sh <table.tsv> [go test args]
#
# Runs a mutation table against HEAD. Each row of the table is
#   name<TAB>file<TAB>old<TAB>new[<TAB>tried<TAB>probe]
# with file relative to the repo root and \n, \t, \\ standing for a newline, a tab and a
# backslash in old and new (so a Go "\n" is written "\\n"). Each tab separates two cells, so
# an empty cell keeps its column. Blank lines and lines starting with # are skipped. For each
# row, in a throwaway worktree of HEAD under $TMPDIR (removed on exit), old is replaced by new
# when it occurs exactly once in the file, then `go test [go test args]` runs (default:
# -short ./...).
#
# tried and probe make the case that a survivor is reached by no game: tried names each key of
# adversaries below, notes allowed around them; probe is <pkg>:<absolute path of a _test.go
# file>, pkg a directory of the repo, the test of a game written against the mutant. The probe
# runs alone in pkg (-run its own tests), first on HEAD, where it must pass, then on the mutant,
# where its coverage must reach the changed text: new less the prefix and suffix it shares
# with old, or the point where a deletion was made.
#
# Prints one line per row:
#   KILLED <name>: <failing tests>        the tests catch the mutation
#   UNREACHED <name>: <probe tests> reaches <file>:<lines>
#                                         no test fails, tried names every adversary, and the
#                                         probe passes on the mutant and runs the changed text
#   KILLED BY PROBE <name>: <failing tests>
#                                         the probe catches the mutation: a game reaches it, the
#                                         probe belongs in the tests
#   SURVIVED <name>[: <why not unreached>]
#                                         no test fails: a gap, or a mutation the probe and tried
#                                         don't show unreached
#   PATCH FAILED <name>: <why>            the row isn't 4 to 6 cells, old isn't in the file exactly
#                                         once, the mutant doesn't build, or the probe isn't one
#                                         (no such file or package, no test of its own, doesn't
#                                         build, or fails on HEAD)
# Exits 1 when a row is neither KILLED nor UNREACHED.
set -uo pipefail

# A hook exports GIT_DIR and the like, naming the repository it runs for: unset as git unsets
# them to run a command in another repository, they leave git -C to find each worktree's own.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

[ $# -ge 1 ] || { echo "usage: scripts/mutate.sh <table.tsv> [go test args]" >&2; exit 2; }
table=$(realpath "$1") || exit 2
shift
args=("$@")
[ ${#args[@]} -gt 0 ] || args=(-short ./...)

# The adversary keys of docs/testing.md's mutation runs, in its order.
adversaries=(copy control leaving simultaneous phasing zones batch)

ulimit -v 8000000
tmp=$(mktemp -d "${TMPDIR:-/tmp}/mutate.XXXXXX")
wt=$tmp/tree
trap 'git worktree remove --force "$wt" 2>/dev/null; rm -rf "$tmp"; git worktree prune' EXIT
git worktree add -q --detach "$wt" HEAD >/dev/null 2>&1 || { echo "cannot create $wt" >&2; exit 2; }

# apply <file> <old> <new>: the exact single-occurrence replace, with the table's escapes decoded.
# Prints the first and last bytes of the changed text in the mutant as <line>.<column> (1-based,
# columns in bytes as a cover profile counts them), the same point twice for a deletion.
apply() {
	python3 -I -c '
import re, sys
unesc = lambda s: re.sub(r"\\([nt\\])", lambda m: {"n": "\n", "t": "\t", "\\": "\\"}[m.group(1)], s)
path = sys.argv[1]
old, new = (unesc(a).encode() for a in sys.argv[2:4])
try:
    src = open(path, "rb").read()
except OSError as e:
    sys.exit(e.strerror)
if not old:
    sys.exit("old is empty")
if src.count(old) != 1:
    sys.exit(f"old occurs {src.count(old)} times")
open(path, "wb").write(src.replace(old, new))
at = src.index(old)
shortest = min(len(old), len(new))
prefix = 0
while prefix < shortest and old[prefix] == new[prefix]:
    prefix += 1
suffix = 0
while suffix < shortest - prefix and old[-1 - suffix] == new[-1 - suffix]:
    suffix += 1
mutant, nl = src[:at] + new, b"\n"
pos = lambda i: f"{mutant.count(nl, 0, i) + 1}.{i - mutant.rfind(nl, 0, i)}"
first = at + prefix
print(pos(first), pos(max(first, at + len(new) - suffix - 1)))
' "$@"
}

# failing_tests: the top-level tests go test's output on stdin reports failed, at most five.
failing_tests() {
	grep -oE -- '--- FAIL: [^ ]+' | cut -d' ' -f3 | cut -d/ -f1 | sort -u | head -5 | paste -sd' '
}

# builds: whether go test's output on stdin shows every package built and set up.
builds() {
	! grep -qE '\[(build|setup) failed\]'
}

# build_error: the first compiler error of go test's output on stdin, else its first line.
build_error() {
	local out
	out=$(cat)
	grep -m1 -E '\.go:[0-9]+' <<<"$out" || head -1 <<<"$out"
}

# survivor <name> <file> <first> <last> <tried> <probe>: the verdict on a mutant no test kills,
# the mutant tree as the row left it, first and last the changed text as apply printed it;
# succeeds only when it prints UNREACHED.
survivor() {
	local name=$1 file=$2 first=$3 last=$4 tried=$5 probe=$6
	local lines=$file:${first%.*}
	[ "${last%.*}" = "${first%.*}" ] || lines+=-${last%.*}
	if [ -z "$tried$probe" ]; then
		echo "SURVIVED $name"
		return 1
	fi
	if [ -z "$probe" ]; then
		echo "SURVIVED $name: no probe"
		return 1
	fi
	local pkg=${probe%%:*} path=${probe#*:}
	if [[ $probe != *:/* ]] || [ ! -f "$path" ]; then
		echo "PATCH FAILED $name: no probe file at $probe, want <pkg>:<absolute path>"
		return 1
	fi
	if [[ /$pkg/ == */../* ]] || [ ! -d "$wt/$pkg" ]; then
		echo "PATCH FAILED $name: no package directory $pkg in the repo"
		return 1
	fi
	local tests
	tests=$(grep -oE '^func Test[A-Za-z0-9_]*' "$path" | cut -d' ' -f2 | paste -sd'|')
	if [ -z "$tests" ]; then
		echo "PATCH FAILED $name: the probe holds no test"
		return 1
	fi
	# The probe runs alone only if no test of the package, internal or external, shares a name.
	local taken
	taken=$(cat "$wt/$pkg"/*_test.go 2>/dev/null | grep -oE "^func ($tests)\\(" | head -1 | cut -c6-)
	if [ -n "$taken" ]; then
		echo "PATCH FAILED $name: the probe's ${taken%(} is already a test of $pkg"
		return 1
	fi
	cp "$path" "$wt/$pkg/mutate_probe_test.go"

	local out rc
	cp "$wt/$file" "$tmp/mutant"
	git -C "$wt" checkout -q -- "$file"
	out=$(cd "$wt" && go test -count=1 -run "^($tests)\$" "./$pkg" 2>&1)
	rc=$?
	cp "$tmp/mutant" "$wt/$file"
	if ! builds <<<"$out"; then
		echo "PATCH FAILED $name: the probe doesn't build: $(build_error <<<"$out")"
		return 1
	fi
	if [ $rc -ne 0 ]; then
		echo "PATCH FAILED $name: the probe fails on HEAD: $(failing_tests <<<"$out")"
		return 1
	fi

	out=$(cd "$wt" && go test -count=1 -v -run "^($tests)\$" -coverpkg="./$(dirname "$file")" \
		-coverprofile="$tmp/cover.out" "./$pkg" 2>&1)
	rc=$?
	if [ $rc -ne 0 ]; then
		echo "KILLED BY PROBE $name: $(failing_tests <<<"$out")"
		return 1
	fi
	local skipped
	skipped=$(grep -oE '^--- SKIP: [^ ]+' <<<"$out" | cut -d' ' -f3 | paste -sd' ')
	if [ -n "$skipped" ]; then
		echo "SURVIVED $name: $skipped skipped"
		return 1
	fi
	if ! grep -qE '^--- PASS: ' <<<"$out"; then
		echo "SURVIVED $name: the probe ran no test"
		return 1
	fi
	local key missing=()
	for key in "${adversaries[@]}"; do
		grep -qw -- "$key" <<<"$tried" || missing+=("$key")
	done
	if [ ${#missing[@]} -gt 0 ]; then
		echo "SURVIVED $name: tried lacks ${missing[*]}"
		return 1
	fi
	# A block of the profile reads <import path>/<file>:<line>.<col>,<line>.<col> <statements>
	# <count>, its end column past its last byte; a position <line>.<col> compares as one number.
	local module
	module=$(cd "$wt" && go list -m)
	if ! awk -v f="$module/$file" -v first="$first" -v last="$last" '
		function at(p,  lc) { split(p, lc, "."); return lc[1] * 100000 + lc[2] }
		{ split($1, loc, ":") }
		loc[1] == f && $3 > 0 {
			split(loc[2], span, ",")
			if (at(span[1]) <= at(last) && at(span[2]) > at(first)) hit = 1
		}
		END { exit !hit }' "$tmp/cover.out"; then
		echo "SURVIVED $name: ${tests//|/ } doesn't reach $lines"
		return 1
	fi
	echo "UNREACHED $name: ${tests//|/ } reaches $lines"
}

status=0
while IFS= read -r row || [ -n "$row" ]; do
	[ -z "$row" ] || [[ $row == \#* ]] && continue
	# Split on each tab: read's IFS would merge adjacent tabs and fold extra cells into the last.
	cells=()
	while [[ $row == *$'\t'* ]]; do
		cells+=("${row%%$'\t'*}")
		row=${row#*$'\t'}
	done
	cells+=("$row")
	name=${cells[0]}
	if [ ${#cells[@]} -lt 4 ] || [ ${#cells[@]} -gt 6 ]; then
		echo "PATCH FAILED $name: the row has ${#cells[@]} cells, want 4 to 6"
		status=1
		continue
	fi
	file=${cells[1]} old=${cells[2]} new=${cells[3]} tried=${cells[4]-} probe=${cells[5]-}
	git -C "$wt" checkout -q -- .
	git -C "$wt" clean -fdq
	if ! span=$(cd "$wt" && apply "$file" "$old" "$new" 2>&1); then
		echo "PATCH FAILED $name: $span"
		status=1
		continue
	fi
	out=$(cd "$wt" && go test "${args[@]}" 2>&1)
	rc=$?
	if [ $rc -eq 0 ]; then
		# shellcheck disable=SC2086 # span is the two positions apply printed.
		survivor "$name" "$file" $span "$tried" "$probe" || status=1
	elif ! builds <<<"$out"; then
		echo "PATCH FAILED $name: mutant doesn't build: $(build_error <<<"$out")"
		status=1
	else
		echo "KILLED $name: $(failing_tests <<<"$out")"
	fi
done <"$table"
exit "$status"
