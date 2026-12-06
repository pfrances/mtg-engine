# Workflow

The target deck, opponents' decks and Forge calibration results are in the private repo `pfrances/mtg-deck` (`atraxa-poison-b3.txt` is the reference list).

## Branches and PRs

- Work from `main`, one branch and one PR per feature.
- After a feature, run two reviews in parallel: standards and rules. Fix rule violations, bugs and style-guide breaches; leave wording and taste remarks as they are.
- Then open the PR. Once `task check` passes and the review fixes are in, merge it yourself as a merge commit.
- The PR body describes the architecture: merged PR bodies and issues are the design record.
- Deferred work goes in issues; a PR closes what it finishes (`Closes #N`). Update the roadmap issue after each merge.

## Decisions

Bring real design decisions to the user, with a recommendation. Make the simplest sound choice for the rest.

## Subagents

Keep the main context small: builder → the two reviewers → fixer. Point each one at the docs its role needs, as listed in `CLAUDE.md`.

## GitHub CLI

Retarget a PR with `gh api -X PATCH repos/pfrances/mtg-engine/pulls/N -f base=main` (`gh pr edit --base` fails on this repo).
