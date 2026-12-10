#!/usr/bin/env bash
# Usage: scripts/mutate.sh <table.tsv> [go test args]
#
# Runs a mutation table against HEAD. Each row of the table is
#   name<TAB>file<TAB>old<TAB>new
# with file relative to the repo root and \n, \t, \\ standing for a newline, a tab and a
# backslash in old and new (so a Go "\n" is written "\\n"). Blank lines and lines starting
# with # are skipped. For each row, in a throwaway worktree of HEAD under $TMPDIR (removed
# on exit), old is replaced by new when it occurs exactly once in the file, then
# `go test [go test args]` runs (default: -short ./...). Prints one line per row:
#   KILLED <name>: <failing tests>    the tests catch the mutation
#   SURVIVED <name>                   no test fails: a gap, or a mutation no game can reach
#   PATCH FAILED <name>: <why>        old isn't in the file exactly once, or the mutant doesn't build
# Exits 1 when a row survives or fails to patch.
set -uo pipefail

[ $# -ge 1 ] || { echo "usage: scripts/mutate.sh <table.tsv> [go test args]" >&2; exit 2; }
table=$(realpath "$1") || exit 2
shift
args=("$@")
[ ${#args[@]} -gt 0 ] || args=(-short ./...)

ulimit -v 8000000
tmp=$(mktemp -d "${TMPDIR:-/tmp}/mutate.XXXXXX")
wt=$tmp/tree
trap 'git worktree remove --force "$wt" 2>/dev/null; rm -rf "$tmp"; git worktree prune' EXIT
git worktree add -q --detach "$wt" HEAD >/dev/null 2>&1 || { echo "cannot create $wt" >&2; exit 2; }

# apply <file> <old> <new>: the exact single-occurrence replace, with the table's escapes decoded.
apply() {
	python3 -I -c '
import re, sys
unesc = lambda s: re.sub(r"\\([nt\\])", lambda m: {"n": "\n", "t": "\t", "\\": "\\"}[m.group(1)], s)
path, old, new = sys.argv[1], unesc(sys.argv[2]), unesc(sys.argv[3])
try:
    src = open(path).read()
except OSError as e:
    sys.exit(e.strerror)
if src.count(old) != 1:
    sys.exit(f"old occurs {src.count(old)} times")
open(path, "w").write(src.replace(old, new))
' "$@"
}

status=0
while IFS=$'\t' read -r name file old new || [ -n "$name" ]; do
	[ -z "$name" ] || [[ $name == \#* ]] && continue
	git -C "$wt" checkout -q -- .
	if ! why=$(cd "$wt" && apply "$file" "$old" "$new" 2>&1); then
		echo "PATCH FAILED $name: $why"
		status=1
		continue
	fi
	out=$(cd "$wt" && go test "${args[@]}" 2>&1)
	rc=$?
	if [ $rc -eq 0 ]; then
		echo "SURVIVED $name"
		status=1
	elif grep -qE '\[build failed\]|\[setup failed\]|^# ' <<<"$out"; then
		echo "PATCH FAILED $name: mutant doesn't build: $(grep -m1 -E '\.go:[0-9]+' <<<"$out")"
		status=1
	else
		echo "KILLED $name: $(grep -oE -- '--- FAIL: [^ ]+' <<<"$out" | cut -d' ' -f3 | cut -d/ -f1 | sort -u | head -5 | tr '\n' ' ')"
	fi
done <"$table"
exit "$status"
