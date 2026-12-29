#!/usr/bin/env bash
# Usage: scripts/fmt-unlinted.sh
#
# Fails if a Go file that `golangci-lint run` doesn't read isn't formatted: those go lists in no
# package, such as one a build constraint leaves out (a //go:build line or a _windows name), a
# _ prefixed one or one under testdata. It reports the format faults of every other file itself,
# so this run beside it is the whole format check.
set -uo pipefail

# A hook exports GIT_DIR and the like, naming the repository it runs for: unset as git unsets
# them to run a command in another repository, they leave git to find the one of this directory.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

cd "$(git rev-parse --show-toplevel)" || exit 2
root=$(pwd -P)
linted=$(go list -e -f '{{range .GoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{range .CgoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}' ./...) || exit 2
files=$(git -c core.quotePath=false ls-files --cached --others --exclude-standard -- '*.go') || exit 2
deleted=$(git -c core.quotePath=false ls-files --deleted -- '*.go') || exit 2
LC_ALL=C comm -23 <(LC_ALL=C sort -u <<<"$files") <(LC_ALL=C sort -u <<<"${linted//"$root/"/}"$'\n'"$deleted") |
	sed '/^$/d' | xargs -r -d '\n' golangci-lint fmt --diff
