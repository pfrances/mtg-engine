#!/usr/bin/env bash
# Usage: scripts/wt-clean.sh [-f] [agent-<id>...]
#
# Lists the agent worktrees (.claude/worktrees/agent-*) that are done: clean, and either on a
# branch merged into origin/main, or detached at a commit origin/main contains, or detached with
# only checkouts in their HEAD reflog (a reviewer's worktree, where no commit was made).
# A lock whose claude process is dead counts as stale. A live lock keeps the worktree, unless
# the worktree is named on the command line: Claude Code locks agent worktrees with the pid of
# the main session, alive as long as it runs. Local changes or unmerged commits always keep it.
# Dry run by default; -f unlocks, removes them and deletes their merged branches.
# Run it from any worktree of the repo; it skips the one it runs in.
set -uo pipefail

force=0
if [ "${1-}" = -f ]; then
	force=1
	shift
fi
named=" "
for a in "$@"; do
	[[ $a == agent-* ]] || { echo "usage: scripts/wt-clean.sh [-f] [agent-<id>...]" >&2; exit 2; }
	named+="$a "
done

git fetch -q origin main || exit 2
here=$(git rev-parse --show-toplevel)

# alive <pid> <start>: the process exists and is the one that took the lock (same start time).
alive() {
	[ -r "/proc/$1/stat" ] && [ "$(awk '{print $22}' "/proc/$1/stat" 2>/dev/null)" = "$2" ]
}

# checkouts-only <path>: the worktree's HEAD only ever moved by checkouts, so no commit was made there.
checkouts_only() {
	! git -C "$1" reflog HEAD --format=%gs 2>/dev/null | grep -qvE '^$|^checkout: |^reset: moving to HEAD$'
}

# consider <path> <head> <branch> <lock reason>
consider() {
	local w=$1 head=$2 branch=$3 lock=$4 name=${1##*/} pid start
	[[ $w == */.claude/worktrees/agent-* ]] && [ "$w" != "$here" ] || return 0
	if [ "$named" != " " ] && [[ $named != *" $name "* ]]; then
		return 0
	fi
	if [[ $lock =~ \(pid\ ([0-9]+)\ start\ ([0-9]+)\) ]]; then
		pid=${BASH_REMATCH[1]} start=${BASH_REMATCH[2]}
		if [[ $named != *" $name "* ]] && alive "$pid" "$start"; then
			echo "keep    $w (locked by live pid $pid; name it to remove it)"
			return 0
		fi
	elif [ -n "$lock" ]; then
		echo "keep    $w (locked: $lock)"
		return 0
	fi
	if [ -d "$w" ] && [ -n "$(git -C "$w" status --porcelain 2>/dev/null)" ]; then
		echo "keep    $w (local changes)"
		return 0
	fi
	if ! git merge-base --is-ancestor "$head" origin/main &&
		! { [ -z "$branch" ] && checkouts_only "$w"; }; then
		echo "keep    $w (${branch:-detached} not in origin/main)"
		return 0
	fi
	if [ "$force" = 0 ]; then
		echo "remove  $w ${branch:+($branch)}"
		return 0
	fi
	[ -z "$lock" ] || git worktree unlock "$w"
	git worktree remove --force "$w" && echo "removed $w"
	# The branch is merged: its head is in origin/main, as checked above.
	[ -z "$branch" ] || git branch -q -D "$branch"
}

w='' head='' branch='' lock=''
while IFS= read -r line; do
	case "$line" in
	"worktree "*) w=${line#worktree } head='' branch='' lock='' ;;
	"HEAD "*) head=${line#HEAD } ;;
	"branch refs/heads/"*) branch=${line#branch refs/heads/} ;;
	locked*) lock=${line#locked}; lock=${lock# }; lock=${lock:-locked} ;;
	"") [ -z "$w" ] || consider "$w" "$head" "$branch" "$lock"; w='' ;;
	esac
done < <(git worktree list --porcelain; echo)
[ "$force" = 1 ] && git worktree prune
exit 0
