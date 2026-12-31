# Subagents

Standing rules for every subagent of the dev cycle (`.claude/agents/`); `docs/workflow.md` describes the cycle.

## Worktree and machine

- Work in your own worktree, with paths inside it; the scripts in `scripts/` run from any worktree.
- A stacked step's brief gives its base, the tip of the step below: read the base wherever these docs and your definition say `origin/main`.
- Run `task rules` once, first, if `docs/rules/MagicCompRules.txt` is missing.
- Run `go test` and benchmarks under `ulimit -v 8000000`; the scripts set it themselves.
- Check `df -h /tmp` before a long run; under 5 GB free, stop and report it.
- Start a long run (`scripts/mutate.sh`, `scripts/percommit.sh`) in the background and write the design file, the PR body or the report while it runs, and report once it has finished. Wait in calls of at most 4 minutes each: a subagent's prompt cache lasts 5, and a longer pause rewrites its whole context.
- `percommit.sh`, `bench.sh` and `mutate.sh` share two slots on the machine (`scripts/run-lock.sh`): a third run says it waits for one, and goes on by itself; leave it waiting.
- Scratch goes under `/tmp/claude/mtg-engine/<topic>/`; a design or review file takes the path the brief gives. Before reporting, delete what you built there: test binaries, profiles, tree copies.

## Commits

- One commit per rule, its message one sentence describing the behavior, as `CLAUDE.md` says.
- The branch passes `scripts/percommit.sh origin/main..HEAD`, its full check, once, before its builder's first report: each commit is linted and the tip is tested in full, so neither `task test` nor `task lint` follows it. The pre-push hook runs it on the commit each pushed ref points at, not on those below it, and finds what passed.
- A change to an earlier commit of the branch goes into that commit: `git commit --fixup=<sha>`, then `git rebase --autosquash --keep-base origin/main`. The branch reads as if each commit had been right the first time.
- A doc, comment or test name the change makes false is fixed in the same commit.

## Reviews

- Check out the tip in your worktree (`git checkout --detach <tip>`). Read the diff (`git diff origin/main...<tip>`) and form your own view of it before reading the author's design or PR body; then compare the two.
- The author's check and the CI cover the suite: run the targeted tests, probes and mutations your findings need.
- Write the findings to the file the brief names, each one a **Blocker** or a **Should-fix**, something you would hold the merge for, with `file:line`, the scenario that shows it (a game, a card, a test) and the fix.
- A finding where the rules leave the answer open goes under **Needs decision**, with the options and your recommendation.
- The report gives the file's path, the count of each kind, and the needs-decision items.
- A design review, called before any code, takes the design file's path from its brief and reads that file in place of the diff, against the rules it cites and `docs/engine.md`: it skips the checkout and the checks, and shows each finding with the game (cards, rule text) the design gets wrong. It is done when every rule and every seam the design file names has been read and attacked.

## Fixes

- A decided `fixes.md` is applied fix by fix, each into the commit it belongs to (Commits above), with the tests it calls for.
- A fix that states a game outcome or a style choice rests on a rule or style-guide section: read the one it cites, or find it when it cites none, before applying the fix. A fix the text contradicts is not applied; it is the report's first line, with the text.
- Check the fixes with the targeted tests; the CI checks the whole tip. Run new mutation rows only for a fix that changes a rule's code.
- The report gives the new tip and one line per fix: applied, with its commit, or not applied, with why.

## Report

The final message is at most 15 lines: branch, tip, what changed or was found, what is left open. Details go in files under your scratch directory, named in the report. End with one line on what slowed the work, if anything did.
