# The locks of the scripts whose runs take the machine for minutes: percommit.sh, bench.sh and
# mutate.sh source it.

# take_slot: takes one of the machine's two slots for heavy runs, waiting while both are held,
# so that no third run slows the two others and itself. The slots are locks on files of
# $MTG_SLOT_DIR, by default mtg-engine/slots in the user's cache directory, held until the run
# and the processes it started end, a killed run's included. A run that holds one exports
# MTG_SLOT_HELD, and the runs it nests, such as those of the tests of scripts/, take none: they
# would wait for their own caller. Sets slot_waited to the seconds it waited.
slot_waited=0
take_slot() {
	[ -z "${MTG_SLOT_HELD-}" ] || return 0
	local dir=${MTG_SLOT_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/mtg-engine/slots}
	local since=$SECONDS said='' n fd
	mkdir -p "$dir" || exit 2
	while :; do
		for n in 1 2; do
			exec {fd}>>"$dir/slot-$n" || exit 2
			if flock -n "$fd"; then
				echo "${0##*/} (pid $$)" >"$dir/slot-$n"
				export MTG_SLOT_HELD=$n
				slot_waited=$((SECONDS - since))
				[ -z "$said" ] || echo "got a slot after ${slot_waited}s" >&2
				return 0
			fi
			exec {fd}>&-
		done
		if [ -z "$said" ]; then
			said=1
			echo "waiting for a slot: both are held, by $(cat "$dir/slot-1") and $(cat "$dir/slot-2")" >&2
		fi
		sleep 1
	done
}

# hold_dir <dir>: locks the run's temporary directory until the run and the processes it
# started end, and marks it with .mtg-run as made by a run: wt-clean.sh removes such a
# directory, left by a killed run, only unlocked and on that proof.
hold_dir() {
	local fd
	exec {fd}<"$1" && flock -n "$fd" || { echo "cannot lock $1" >&2; exit 2; }
	: >"$1/.mtg-run" || exit 2
}
