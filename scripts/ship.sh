#!/usr/bin/env bash
# Usage: scripts/ship.sh <branch> <tip> <body-file> <title>
#        scripts/ship.sh --check-body <tip> <body-file>
#
# Ships <tip> as a pull request and merges it once the CI is green:
#   1. checks the body: no attribution lines outside backticks (inline code and fenced blocks,
#      so the body may quote what the check looks for), each `Closes #N` names an open issue,
#      each test function the body names in backticks exists at <tip> (a line saying a test is
#      removed, renamed, replaced or dropped isn't checked);
#   2. pushes <tip> to <branch> and opens the PR, or reuses the branch's open PR, whose head is
#      the push's lease: a branch with no open PR must not exist yet on origin;
#   3. watches the checks, stopping at the first red one with the PR left open;
#   4. merges with a merge commit and deletes the branch.
# It never requires the head to be up to date with main. Run it from any worktree of the repo.
# With --check-body it runs step 1 alone: exit 0 when the body passes, 1 when it doesn't.
set -euo pipefail

repo=pfrances/mtg-engine

# outside_code <file>: the file with its fenced blocks blanked and its inline code removed, one
# line out per line in, so grep's line numbers stay those of the file.
outside_code() {
	awk '/^[ \t]*```+[^`]*$/ { fenced = !fenced; print ""; next }
		fenced { print ""; next }
		{ gsub(/`[^`]*`/, ""); print }' "$1"
}

# check_body <tip> <body-file>: the pre-flight on the body; exits 1 when a check fails.
check_body() {
	local tip=$1 body=$2 bad=0 n t state
	if outside_code "$body" | grep -inE '^co-authored-by:|generated with \[claude'; then
		echo "body: remove the attribution lines above" >&2
		bad=1
	fi
	while read -r n; do
		state=$(gh api "repos/$repo/issues/$n" --jq 'if .pull_request then "pr" else .state end' 2>/dev/null || echo missing)
		if [ "$state" != open ]; then
			echo "body: #$n is $state, not an open issue" >&2
			bad=1
		fi
	done < <(grep -ioE '\b(close[sd]?|fix(e[sd])?|resolve[sd]?):? #[0-9]+\b' "$body" | grep -oE '[0-9]+$' | sort -u)
	while read -r t; do
		if ! git grep -qE "^func $t\(" "$tip" -- '*_test.go'; then
			echo "body: $t is not a test function at $tip" >&2
			bad=1
		fi
	done < <(grep -viE 'remov|renam|replac|drop' "$body" | grep -oE '`Test[A-Z0-9_][A-Za-z0-9_]*' | tr -d '`' | sort -u)
	[ "$bad" = 0 ] || exit 1
}

if [ "${1-}" = --check-body ]; then
	[ $# -eq 3 ] || { echo "usage: scripts/ship.sh --check-body <tip> <body-file>" >&2; exit 2; }
	[ -f "$3" ] || { echo "no body file: $3" >&2; exit 2; }
	tip=$(git rev-parse --verify -q "$2^{commit}") || { echo "unknown commit: $2" >&2; exit 2; }
	check_body "$tip" "$3"
	exit 0
fi

[ $# -eq 4 ] || { echo "usage: scripts/ship.sh <branch> <tip> <body-file> <title>" >&2; exit 2; }
branch=$1 tip=$2 body=$3 title=$4

[[ $branch == */* ]] || { echo "branch $branch: ship a feature branch, named <kind>/<topic>" >&2; exit 2; }
[ -f "$body" ] || { echo "no body file: $body" >&2; exit 2; }
tip=$(git rev-parse --verify -q "$tip^{commit}") || { echo "unknown commit: $2" >&2; exit 2; }
check_body "$tip" "$body"

# Push and open the PR; a rerun after a rewrite of the branch replaces what its open PR shows.
pr=$(gh pr list -R "$repo" --head "$branch" --state open --json number,headRefOid --jq '.[0] // empty | "\(.number) \(.headRefOid)"')
num=${pr% *} old=${pr#* }
git push --force-with-lease="refs/heads/$branch:$old" origin "$tip:refs/heads/$branch"
if [ -z "$num" ]; then
	url=$(gh pr create -R "$repo" --base main --head "$branch" --title "$title" --body-file "$body")
	num=${url##*/}
else
	gh api -X PATCH "repos/$repo/pulls/$num" -f title="$title" -F body=@"$body" >/dev/null
fi
echo "PR #$num: https://github.com/$repo/pull/$num"

# Wait for the checks of the tip to register, then watch them.
registered=0
for _ in $(seq 40); do
	if [ "$(gh pr view -R "$repo" "$num" --json headRefOid,statusCheckRollup \
		--jq "if .headRefOid == \"$tip\" then (.statusCheckRollup | length) else 0 end")" -gt 0 ]; then
		registered=1
		break
	fi
	sleep 3
done
if [ "$registered" = 0 ]; then
	echo "no checks registered on #$num for $tip after 2 minutes; not merging. The PR's state:" >&2
	gh pr view -R "$repo" "$num" --json mergeable,mergeStateStatus --jq '"mergeable \(.mergeable), \(.mergeStateStatus)"' >&2
	exit 1
fi
if ! gh pr checks -R "$repo" "$num" --watch --fail-fast -i 15; then
	echo "checks red on #$num; not merging" >&2
	exit 1
fi

gh pr merge -R "$repo" "$num" --merge --delete-branch --match-head-commit "$tip"
echo "merged #$num"
