#!/usr/bin/env bash
# Usage: scripts/percommit.sh <base>..<tip>
#        scripts/percommit.sh <commit>^!
#
# Checks each commit of the range, oldest first, in a throwaway worktree under $TMPDIR
# (removed on exit): golangci-lint and scripts/fmt-unlinted.sh, which together check the format,
# on every commit, and `go test ./...`, the full suite, on the tip alone, which is what main's
# first-parent history holds. <commit>^! is the range of that commit alone.
# Prints one line per commit, with the tail of the failing check under a red one. A commit
# whose tree passed these checks before, with the same tools (scripts/verified-record.sh), is
# not checked again, and its line says so. The pre-push hook runs this script on the commit each
# pushed ref points at, so it finds what was checked here.
# Two heavy runs at most run at once on the machine (scripts/run-lock.sh): before its first
# check, it waits for a free slot, saying so.
# Each run adds a line to $MTG_PERCOMMIT_LOG, by default mtg-engine/percommit.log in the user's
# cache directory: its range, commits, wall time, the part of it spent waiting for a slot, the
# load average at its end and its outcome.
# Exits non-zero when a commit fails. Run it from any worktree of the repo.
set -uo pipefail

# A hook exports GIT_DIR and the like, naming the repository it runs for: unset as git unsets
# them to run a command in another repository, they leave git -C to find each worktree's own.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

# -trimpath leaves the directory out of what go builds, so that every worktree, the throwaway
# ones included, shares one build cache.
[[ " ${GOFLAGS-} " == *" -trimpath "* ]] || export GOFLAGS="${GOFLAGS:+$GOFLAGS }-trimpath"
# mise sets these two for go in what its shims run, task among them: unset, go finds its own,
# and a tree passed here is found passed by a run from a plain shell, and the other way round.
unset GOROOT GOBIN

[ $# -eq 1 ] && [[ $1 == *..* || $1 == *'^!' ]] || { echo "usage: scripts/percommit.sh <base>..<tip>" >&2; exit 2; }
shas=$(git rev-list --topo-order --reverse "$1") || exit 2
[ -n "$shas" ] || { echo "no commits in $1" >&2; exit 2; }

ulimit -v 8000000
scripts=$(cd "$(dirname "$0")" && pwd) || exit 2
# shellcheck source=scripts/run-lock.sh
. "$scripts/run-lock.sh"
tmp=$(mktemp -d "${TMPDIR:-/tmp}/percommit.XXXXXX")
hold_dir "$tmp"
wt=$tmp/tree
trap 'git worktree remove --force "$wt" 2>/dev/null; rm -rf "$tmp"; git worktree prune' EXIT
git worktree add -q --detach "$wt" "${shas%%$'\n'*}" >/dev/null 2>&1 || { echo "cannot create $wt" >&2; exit 2; }

failed=0
log=$tmp/log
tip=${shas##*$'\n'}

# red <line>: the line of a commit that failed, over the tail of what it failed on.
red() {
	echo "FAIL $1"
	tail -15 "$log" | sed 's/^/     /'
	failed=1
}

for sha in $shas; do
	line=$(git log -1 --format='%h %<(60,trunc)%s' "$sha")
	# Nothing an earlier commit's checks changed or left may make this one pass, or stand in its
	# way: a commit that cannot be checked out clean fails, as no check of it can run.
	if ! { git -C "$wt" checkout -q --force --detach "$sha" && git -C "$wt" clean -qfdx; } >"$log" 2>&1; then
		red "$line"
		continue
	fi
	record=$(cd "$wt" && "$scripts/verified-record.sh" "$(git rev-parse "$sha^{tree}")" \
		"$scripts/percommit.sh" "$scripts/fmt-unlinted.sh") || record=
	# A tree has a record of its whole check and, below a tip, one of its lint alone.
	kind=
	[ "$sha" = "$tip" ] || kind=.lint
	if [ -n "$record" ] && { [ -e "$record" ] || [ -e "$record$kind" ]; }; then
		echo "ok   $line (its tree passed before)"
		continue
	fi
	# Taken at the first check to run: a range whose trees all passed never waits.
	take_slot
	if (
		cd "$wt" &&
			golangci-lint run --allow-parallel-runners >"$log" 2>&1 &&
			"$scripts/fmt-unlinted.sh" >>"$log" 2>&1 &&
			{ [ "$sha" != "$tip" ] || go test ./... >>"$log" 2>&1; }
	); then
		echo "ok   $line"
		[ -z "$record" ] || : >"$record$kind"
	else
		red "$line"
	fi
done
history=${MTG_PERCOMMIT_LOG:-${XDG_CACHE_HOME:-$HOME/.cache}/mtg-engine/percommit.log}
outcome=ok
[ "$failed" = 0 ] || outcome=FAIL
read -r load _ </proc/loadavg || load=0
mkdir -p "$(dirname "$history")" &&
	echo "$(date -u +%FT%TZ) range=$1 commits=$(wc -w <<<"$shas") wall=${SECONDS}s waited=${slot_waited}s load=$load $outcome" >>"$history"
exit "$failed"
