#!/usr/bin/env bash
# Usage: scripts/wt-clean.sh [-f] [agent-<id>...]
#        scripts/wt-clean.sh --status
#        scripts/wt-clean.sh --show agent-<id>
#
# With --status, prints one line per agent worktree, the one it runs in included: ACTIVE or idle
# (gone when its directory is), name, branch, tip, commits ahead of and behind origin/main,
# changed files, lock (live, dead, held or none), time since the last activity (the newest of
# its files, its gitdir's logs/HEAD and index) and the pids of the processes working in it.
# A worktree is ACTIVE when its last activity is under 30 minutes old or a process works in it.
# Then a RUNNING line per throwaway worktree of scripts/mutate.sh, percommit.sh or bench.sh
# (<dir>/<script>.XXXXXX/tree) a process works in: an agent running those leaves its own
# unchanged.
#
# With --show, prints the worktree's status line, its commits since origin/main, its changed and
# new files and its diff against its tip, to salvage the work of an agent that stopped. A name
# with no worktree, or one whose directory is gone, exits 2.
#
# Otherwise it lists the agent worktrees (.claude/worktrees/agent-*) that are done: clean, and
# either on a branch merged into origin/main, or detached at a commit origin/main contains, or
# detached with only checkouts in their HEAD reflog (a reviewer's worktree, where no commit was
# made).
# A lock whose claude process is dead counts as stale. A live lock or a process working in the
# worktree keeps it, unless the worktree is named on the command line: Claude Code locks agent
# worktrees with the pid of the main session, alive as long as it runs. Local changes or
# unmerged commits always keep it.
# Then it lists the local branches checked out nowhere, main aside, whose work origin/main
# holds: their tip, or each of their commits as a patch git cherry finds there with merging the
# branch into origin/main changing nothing (a rebased branch; one holding a merge commit is
# never proved). A branch's reflog goes with it. Named worktrees limit this to their branches.
# A worktree-agent-<id> branch is Claude Code's, kept while its worktree exists. Every other
# branch is listed with the number and state of the PRs of its name, from one gh call, then a
# git branch -D line of those whose tip is the head of one of their merged or closed PRs, so
# that GitHub keeps it, for a deliberate run: a PR never deletes a branch, its name may be reused.
# It also lists, and -f removes, the temporary directories of scripts/percommit.sh and mutate.sh
# (<dir>/<script>.XXXXXX, under $TMPDIR or registered as a worktree) that a killed run left, its
# worktree with it: those a run made, as its marker says or, for a run of before the marker, its
# holding nothing but what the script makes, its tree a worktree of this repo; whose worktree is
# not locked; that no process works in, whose run holds them no longer (scripts/run-lock.sh) and
# unchanged for 30 minutes, as a run of before that lock shows no other sign between two
# commands.
# Last, a go build cache past 80 GB ($MTG_GOCACHE_MAX_KB to change the limit) is trimmed of its
# entries unused for two days, go dating each entry it uses: go's own trim, at five days, with a
# shorter limit, safe beside running builds, which go clean -cache is not.
# Dry run by default; -f unlocks and removes those worktrees, deletes those branches, removes
# those directories and trims the cache.
# Run it from any worktree of the repo; it never removes the one it runs in.
set -uo pipefail

# A hook exports GIT_DIR and the like, naming the repository it runs for: unset as git unsets
# them to run a command in another repository, they leave git -C to find each worktree's own.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

usage() {
	echo "usage: scripts/wt-clean.sh [-f] [agent-<id>...] | --status | --show agent-<id>" >&2
	exit 2
}

force=0 mode=clean shown=''
case "${1-}" in
--status) [ $# -eq 1 ] || usage; mode=status; shift ;;
--show) [ $# -eq 2 ] && [[ $2 == agent-* ]] || usage; mode=show shown=$2; shift 2 ;;
-f) force=1; shift ;;
esac
named=" "
for a in "$@"; do
	[[ $a == agent-* ]] || usage
	named+="$a "
done

# The status reads the origin/main it has when the fetch fails (offline, or a concurrent fetch
# holding the ref); the removal needs it fresh.
if ! git fetch -q origin main 2>/dev/null; then
	[ "$mode" != clean ] || { echo "cannot fetch origin main" >&2; exit 2; }
	echo "origin/main not refreshed" >&2
fi
here=$(git rev-parse --show-toplevel)

# alive <pid> <start>: the process exists and is the one that took the lock (same start time).
alive() {
	[ -r "/proc/$1/stat" ] && [ "$(awk '{print $22}' "/proc/$1/stat" 2>/dev/null)" = "$2" ]
}

# lock_state <lock reason>: "live <pid>" or "dead <pid>" for a lock naming the process that took
# it, "held" for another lock, "none" without one.
lock_state() {
	if [[ $1 =~ \(pid\ ([0-9]+)\ start\ ([0-9]+)\) ]]; then
		if alive "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}"; then
			echo "live ${BASH_REMATCH[1]}"
		else
			echo "dead ${BASH_REMATCH[1]}"
		fi
	elif [ -n "$1" ]; then
		echo held
	else
		echo none
	fi
}

# checkouts-only <path>: the worktree's HEAD only ever moved by checkouts, so no commit was made there.
checkouts_only() {
	! git -C "$1" reflog HEAD --format=%gs 2>/dev/null | grep -qvE '^$|^checkout: |^reset: moving to HEAD$'
}

# last_activity <path>: the epoch second of the newest of the worktree's files, its gitdir's
# logs/HEAD and index.
last_activity() {
	local gitdir
	gitdir=$(git -C "$1" rev-parse --absolute-git-dir)
	{
		find "$1" -type f -printf '%T@\n'
		stat -c %Y "$gitdir/logs/HEAD" "$gitdir/index"
	} 2>/dev/null | sort -n | tail -1 | cut -d. -f1
}

# ago <seconds>: the duration in minutes, hours or days.
ago() {
	if (($1 < 3600)); then
		echo "$(($1 / 60))m"
	elif (($1 < 86400)); then
		echo "$(($1 / 3600))h"
	else
		echo "$(($1 / 86400))d"
	fi
}

# pids_in <path>: the processes whose working directory is in the tree, comma-separated.
pids_in() {
	awk -F'\t' -v w="$1" '$2 == w || index($2, w "/") == 1 {
		sub("/proc/", "", $1); printf "%s%s", sep, $1; sep = ","
	}' <<<"$procs"
}

# status_line <path> <head> <branch> <lock reason>: the state of an agent worktree, ACTIVE when
# it changed in the last 30 minutes or a process runs in it. The activity is read before git
# runs, and git takes no optional lock, so that the status itself never refreshes the index.
status_line() {
	local w=$1 head=$2 branch=$3 lock=$4 name=${1##*/} last pids dirty behind ahead lstate state=idle
	[[ $w == */.claude/worktrees/agent-* ]] || return 0
	if [ ! -d "$w" ]; then
		printf 'gone\t%s\t%s\t%s\n' "$name" "${branch:-detached}" "${head:0:7}"
		return 0
	fi
	last=$(last_activity "$w")
	pids=$(pids_in "$w")
	dirty=$(git --no-optional-locks -C "$w" status --porcelain | wc -l)
	read -r behind ahead < <(git rev-list --left-right --count "origin/main...$head")
	read -r lstate _ < <(lock_state "$lock")
	if ((now - last < 1800)) || [ -n "$pids" ]; then
		state=ACTIVE
	fi
	printf '%s\t%s\t%s\t%s\t+%s/-%s\tdirty %s\tlock %s\t%s ago%s\n' "$state" "$name" "${branch:-detached}" \
		"${head:0:7}" "$ahead" "$behind" "$dirty" "$lstate" "$(ago $((now - last)))" "${pids:+$'\t'pids $pids}"
}

# running_line <path> <head>: for a throwaway worktree of scripts/mutate.sh, percommit.sh or
# bench.sh (<dir>/<script>.XXXXXX/tree) a process works in, the run, its commit and processes.
running_line() {
	local pids
	[[ $1 =~ /((mutate|percommit|bench)\.[^/]+)/tree$ ]] || return 0
	pids=$(pids_in "$1")
	[ -z "$pids" ] || printf 'RUNNING\t%s\t%s\tpids %s\n' "${BASH_REMATCH[1]}" "${2:0:7}" "$pids"
}

# free <name> <branch>: the run removes the worktree, or would in a dry run, which frees its
# branch for the branch pass.
removed=" " freed=" "
free() {
	removed+="$1 "
	[ -z "$2" ] || freed+="$2 "
}

# consider <path> <head> <branch> <lock reason>
consider() {
	local w=$1 head=$2 branch=$3 lock=$4 name=${1##*/} lstate pid pids
	[[ $w == */.claude/worktrees/agent-* ]] && [ "$w" != "$here" ] || return 0
	if [ "$named" != " " ] && [[ $named != *" $name "* ]]; then
		return 0
	fi
	read -r lstate pid < <(lock_state "$lock")
	pids=$(pids_in "$w")
	if [ "$lstate" = live ] && [[ $named != *" $name "* ]]; then
		echo "keep    $w (locked by live pid $pid; name it to remove it)"
		return 0
	elif [ -n "$pids" ] && [[ $named != *" $name "* ]]; then
		echo "keep    $w (pids $pids work in it; name it to remove it)"
		return 0
	elif [ "$lstate" = held ]; then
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
		# Unlocked with its directory gone, git worktree prune drops it.
		[ -d "$w" ] || [ -n "$lock" ] || free "$name" "$branch"
		return 0
	fi
	free "$name" "$branch"
	if [ "$force" = 0 ]; then
		echo "remove  $w ${branch:+($branch)}"
		return 0
	fi
	[ -z "$lock" ] || git worktree unlock "$w"
	git worktree remove --force "$w" && echo "removed $w"
}

# in_main <tip>: origin/main holds the branch's work: its tip, or each of its commits as a patch
# git cherry finds there (a branch rebased or cherry-picked into main) with merging the branch
# into origin/main changing nothing, since a patch-id ignores whitespace and a patch main took
# may have been reverted since. A merge commit is never proved there: git cherry skips it, and
# it may carry a resolution.
in_main() {
	git merge-base --is-ancestor "$1" origin/main ||
		{ [ -z "$(git rev-list --merges "origin/main..$1")" ] && ! git cherry origin/main "$1" | grep -q '^+' &&
			[ "$(git merge-tree --write-tree origin/main "$1" 2>/dev/null)" = "$(git rev-parse 'origin/main^{tree}')" ]; }
}

# branches: deletes the local branches checked out nowhere whose work origin/main holds, never
# main, only the named worktrees' when some are named, and in a dry run counting the worktrees
# the run would remove as gone. A worktree-agent-<id> branch is Claude Code's, kept while the
# worktree agent-<id> exists. Lists every other branch with the PRs of its name, and a git
# branch -D line of those whose tip is the head of one of their merged or closed PRs, which
# GitHub keeps: a PR's state alone never deletes a branch, its name may have been reused.
branches() {
	local agents=" " w b tip wt prs states kept=() ready=()
	while IFS=$sep read -r w _; do
		[[ $w == */.claude/worktrees/agent-* ]] || continue
		[ "$force" = 1 ] || [[ $removed != *" ${w##*/} "* ]] || continue
		agents+="${w##*/} "
	done < <(worktrees)
	while read -r b tip wt; do
		if [ "$b" = main ] || { [ "$named" != " " ] && [[ $freed != *" $b "* ]]; } ||
			{ [ -n "$wt" ] && ! { [ "$force" = 0 ] && [[ $freed == *" $b "* ]]; }; } ||
			{ [[ $b =~ ^worktree-(agent-.+)$ ]] && [[ $agents == *" ${BASH_REMATCH[1]} "* ]]; }; then
			continue
		elif ! in_main "$tip"; then
			kept+=("$b $tip")
		elif [ "$force" = 0 ]; then
			echo "delete  $b ${tip:0:7} (in origin/main)"
		else
			git branch -q -D "$b" && echo "deleted $b ${tip:0:7} (in origin/main)"
		fi
	done < <(git for-each-ref --format='%(refname:lstrip=2) %(objectname) %(worktreepath)' refs/heads)
	[ ${#kept[@]} -gt 0 ] || return 0
	prs=$(gh pr list -R pfrances/mtg-engine --state all --limit 1000 --json number,headRefName,headRefOid,state \
		--jq '.[] | "\(.headRefName) \(.headRefOid) #\(.number) \(.state)"') || prs=unknown
	for b in "${kept[@]}"; do
		tip=${b#* } b=${b% *}
		if [ "$prs" = unknown ]; then
			states="PRs unknown (gh failed)"
		else
			states=$(awk -v b="$b" '$1 == b { printf "%s%s %s", sep, $3, $4; sep = ", " }' <<<"$prs")
			if awk -v b="$b" -v t="$tip" '$1 == b && $2 == t && ($4 == "MERGED" || $4 == "CLOSED") { f = 1 }
				END { exit !f }' <<<"$prs"; then
				ready+=("$b")
			elif [ -z "$states" ]; then
				states="no PR (unpushed)"
			elif [[ $states != *OPEN* ]]; then
				states+=", tip differs"
			fi
		fi
		echo "branch  $b ${tip:0:7} $states"
	done
	[ ${#ready[@]} -eq 0 ] || echo "git branch -D ${ready[*]}"
}

# show <path> <head> <branch> <lock reason>: the worktree's status line, its commits, its changed
# and new files and its diff against its tip, the work to salvage.
show() {
	status_line "$@"
	echo
	git -C "$1" log --format='%h %s' "origin/main..$2"
	echo
	git --no-optional-locks -C "$1" status --short
	echo
	git --no-optional-locks -C "$1" diff --stat HEAD
	echo
	git --no-optional-locks -C "$1" diff HEAD
}

# made_by_run <dir>: the proof a run of percommit.sh or mutate.sh made the directory, its name
# alone being none: the marker hold_dir leaves or, for a run of before the marker, nothing in it
# but what the script makes, a tree being then a worktree.
made_by_run() {
	local files
	[ ! -f "$1/.mtg-run" ] || return 0
	[ ! -e "$1/tree" ] || [ -f "$1/tree/.git" ] || return 1
	case ${1##*/} in
	percommit.*) files=(-name log) ;;
	*) files=(-name mutant -o -name cover.out) ;;
	esac
	[ -z "$(find "$1" -mindepth 1 -maxdepth 1 ! \( -name tree -type d \) ! \( -type f \( "${files[@]}" \) \) -print -quit)" ]
}

# leftovers: removes the temporary directories percommit.sh and mutate.sh left, those under
# $TMPDIR and those git registers a worktree in, but for one no run made, one in use or locked
# and one whose worktree is of another repository.
leftovers() {
	local common tmp dir pids w lock locked
	common=$(git rev-parse --path-format=absolute --git-common-dir) || return 0
	tmp=$(realpath "${TMPDIR:-/tmp}") || return 0
	while IFS= read -r dir; do
		[ -d "$dir" ] && [ ! -L "$dir" ] && [ -O "$dir" ] || continue
		[ ! -e "$dir/tree/.git" ] || [[ $(cat "$dir/tree/.git" 2>/dev/null) == "gitdir: $common/worktrees/"* ]] || continue
		locked=''
		while IFS=$sep read -r w _ _ lock; do
			[ "$w" != "$dir/tree" ] || locked=$lock
		done < <(worktrees)
		pids=$(pids_in "$dir")
		if ! made_by_run "$dir"; then
			echo "keep    $dir (nothing proves a run made it)"
		elif [ -n "$locked" ]; then
			echo "keep    $dir (locked: $locked)"
		elif [ -n "$pids" ]; then
			echo "keep    $dir (pids $pids work in it)"
		elif ! flock -n "$dir" true; then
			echo "keep    $dir (its run holds it)"
		elif [ -n "$(find "$dir" -mmin -30 -print -quit 2>/dev/null)" ]; then
			echo "keep    $dir (changed in the last 30 minutes)"
		elif [ "$force" = 0 ]; then
			echo "remove  $dir (left by a run)"
		else
			git worktree remove --force "$dir/tree" 2>/dev/null
			rm -rf "$dir" && echo "removed $dir"
		fi
	done < <({
		git worktree list --porcelain | sed -nE 's#^worktree (.*/(percommit|mutate)\.[^/]{6})/tree$#\1#p'
		printf '%s\n' "$tmp"/{percommit,mutate}.??????
	} | sort -u)
}

# cache_size <dir>: the KiB the directory takes on disk.
cache_size() {
	du -sk "$1" 2>/dev/null | cut -f1
}

# trim_cache: past the limit, removes the entries of go's build cache unused for two days: the
# files of its 256 subdirectories named <hash>-a or -d, and the -d directories of cached
# executables, what go itself trims.
trim_cache() {
	local dir size after limit=${MTG_GOCACHE_MAX_KB:-$((80 * 1024 * 1024))}
	dir=$(go env GOCACHE 2>/dev/null) && [ -d "$dir" ] || return 0
	size=$(cache_size "$dir")
	((size > limit)) || return 0
	if [ "$force" = 0 ]; then
		echo "cache   $dir $((size >> 20))G, past $((limit >> 20))G: -f removes its entries unused for 2 days"
		return 0
	fi
	find "$dir" -mindepth 2 -maxdepth 2 -regex '.*/[0-9a-f][0-9a-f]/[^/]*-[ad]' -mmin +2880 -exec rm -rf {} + 2>/dev/null
	after=$(cache_size "$dir")
	local still=''
	((after <= limit)) || still=", still past $((limit >> 20))G: the rest was used in the last 2 days"
	echo "trimmed $dir $((size >> 20))G to $((after >> 20))G of its entries unused for 2 days$still"
}

# worktrees: a line per worktree: its path, head, branch and lock reason, separated by $sep.
sep=$'\x1f'
worktrees() {
	local line w='' head='' branch='' lock=''
	while IFS= read -r line; do
		case "$line" in
		"worktree "*) w=${line#worktree } head='' branch='' lock='' ;;
		"HEAD "*) head=${line#HEAD } ;;
		"branch refs/heads/"*) branch=${line#branch refs/heads/} ;;
		locked*) lock=${line#locked}; lock=${lock# }; lock=${lock:-locked} ;;
		"") [ -z "$w" ] || printf '%s\n' "$w$sep$head$sep$branch$sep$lock"; w='' ;;
		esac
	done < <(git worktree list --porcelain; echo)
}

now=$(date +%s)
# Each process's working directory: /proc/<pid><TAB><path>.
procs=$(find /proc -mindepth 2 -maxdepth 2 -path '/proc/[0-9]*/cwd' -printf '%h\t%l\n' 2>/dev/null)
case $mode in
status)
	while IFS=$sep read -r w head branch lock; do
		status_line "$w" "$head" "$branch" "$lock"
	done < <(worktrees) | column -t -s $'\t'
	while IFS=$sep read -r w head _; do
		running_line "$w" "$head"
	done < <(worktrees) | column -t -s $'\t'
	;;
show)
	while IFS=$sep read -r w head branch lock; do
		[[ $w != */.claude/worktrees/"$shown" ]] || break
	done < <(worktrees)
	[[ $w == */.claude/worktrees/"$shown" ]] || { echo "no agent worktree $shown" >&2; exit 2; }
	[ -d "$w" ] || { echo "$w: directory gone; its commits: git log origin/main..${head:0:7}" >&2; exit 2; }
	show "$w" "$head" "$branch" "$lock"
	;;
clean)
	while IFS=$sep read -r w head branch lock; do
		consider "$w" "$head" "$branch" "$lock"
	done < <(worktrees)
	leftovers
	[ "$force" = 0 ] || git worktree prune
	branches
	trim_cache
	;;
esac
exit 0
