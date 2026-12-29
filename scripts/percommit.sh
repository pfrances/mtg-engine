#!/usr/bin/env bash
# Usage: scripts/percommit.sh <base>..<tip>
#
# Checks each commit of the range, oldest first, in a throwaway worktree under $TMPDIR
# (removed on exit): golangci-lint and scripts/fmt-unlinted.sh, which together check the format,
# `go vet ./...`, `go test -short ./...`.
# Prints one line per commit, with the tail of the failing check under a red one. A commit
# whose tree passed these checks before, with the same tools (scripts/verified-record.sh), is
# not checked again, and its line says so.
# Exits non-zero when a commit fails. Run it from any worktree of the repo.
set -uo pipefail

# A hook exports GIT_DIR and the like, naming the repository it runs for: unset as git unsets
# them to run a command in another repository, they leave git -C to find each worktree's own.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

# -trimpath leaves the directory out of what go builds, so that every worktree, the throwaway
# ones included, shares one build cache.
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-trimpath"

[ $# -eq 1 ] && [[ $1 == *..* ]] || { echo "usage: scripts/percommit.sh <base>..<tip>" >&2; exit 2; }
shas=$(git rev-list --reverse "$1") || exit 2
[ -n "$shas" ] || { echo "no commits in $1" >&2; exit 2; }

ulimit -v 8000000
scripts=$(cd "$(dirname "$0")" && pwd) || exit 2
tmp=$(mktemp -d "${TMPDIR:-/tmp}/percommit.XXXXXX")
wt=$tmp/tree
trap 'git worktree remove --force "$wt" 2>/dev/null; rm -rf "$tmp"; git worktree prune' EXIT
git worktree add -q --detach "$wt" "${shas%%$'\n'*}" >/dev/null 2>&1 || { echo "cannot create $wt" >&2; exit 2; }

failed=0
for sha in $shas; do
	git -C "$wt" checkout -q --detach "$sha"
	git -C "$wt" clean -qfdx # nothing an earlier commit's checks left may make this one pass
	line=$(git log -1 --format='%h %<(60,trunc)%s' "$sha")
	record=$(cd "$wt" && "$scripts/verified-record.sh" "$(git rev-parse "$sha^{tree}")" \
		"$scripts/percommit.sh" "$scripts/fmt-unlinted.sh") || record=
	if [ -n "$record" ] && [ -e "$record" ]; then
		echo "ok   $line (its tree passed before)"
		continue
	fi
	log=$tmp/log
	if (
		cd "$wt" &&
			golangci-lint run --allow-parallel-runners >"$log" 2>&1 &&
			"$scripts/fmt-unlinted.sh" >>"$log" 2>&1 &&
			go vet ./... >>"$log" 2>&1 &&
			go test -short ./... >>"$log" 2>&1
	); then
		echo "ok   $line"
		[ -z "$record" ] || : >"$record"
	else
		echo "FAIL $line"
		tail -15 "$log" | sed 's/^/     /'
		failed=1
	fi
done
exit "$failed"
