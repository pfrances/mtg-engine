#!/usr/bin/env bash
# Usage: scripts/verified-record.sh <tree> <check file>...
#
# Prints the path of the file that records that the checks of the check files passed on the
# tree: a check skips the tree when the file is there, and makes it once it passes. Records are
# kept in $MTG_VERIFIED_DIR, by default mtg-engine/verified in the user's cache directory;
# removing them has every tree checked again.
#
# The file's name is a hash of all that a pass depends on: the tree; the content of the check
# files and of this script, so that a changed or weaker check reads none of the records; the
# versions of go, golangci-lint and task, as run from the current directory; go's settings that
# change what is built or run; and the environment variables of go, task and the tests.
# Exits 1, naming no file, when a version can't be told or code from outside the tree may be
# built (a go.work, -overlay or -modfile): nothing is then skipped or recorded.
set -uo pipefail

[ $# -ge 2 ] || { echo "usage: scripts/verified-record.sh <tree> <check file>..." >&2; exit 2; }
tree=$1
shift

go_version=$(go version) && [ -n "$go_version" ] || exit 1
lint_version=$(golangci-lint --version) && [ -n "$lint_version" ] || exit 1
task_version=$(task --version 2>/dev/null)
work=$(go env GOWORK) || exit 1
[ -z "$work" ] || [ "$work" = off ] || exit 1
flags=$(go env GOFLAGS) || exit 1
case $flags in *-overlay* | *-modfile*) exit 1 ;; esac
settings=$(go env GOFLAGS GOOS GOARCH CGO_ENABLED GOEXPERIMENT GODEBUG) || exit 1
checks=$(sha256sum -- "${BASH_SOURCE[0]}" "$@" | cut -d' ' -f1) || exit 1
variables=$(env | grep -E '^(GO|CGO_|TASK_|MTG_|UPDATE_GOLDEN=)' | grep -vE '^MTG_(VERIFIED_DIR|PERCOMMIT_LOG|SLOT_DIR|SLOT_HELD)=' | LC_ALL=C sort)
key=$(printf '%s\n' "$tree" "$checks" "$go_version" "$lint_version" "$task_version" "$settings" "$variables" |
	sha256sum | cut -d' ' -f1)

dir=${MTG_VERIFIED_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/mtg-engine/verified}
mkdir -p "$dir" || exit 1
printf '%s\n' "$dir/$key"
