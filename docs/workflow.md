# Workflow

For the main agent, which plans the work, coordinates subagents, opens and merges PRs. Subagents doing one task don't need it.

## Branches, commits, PRs

- Work from `main`, one branch and one PR per feature.
- Commit message: one sentence describing the behaviour, rule numbers in parentheses. No attribution lines in commits or PRs.
- After a feature, run two reviews in parallel: standards (`docs/go-style-guide/`) and rules (Comprehensive Rules, Oracle text). Fix what matters, not nits.
- Then open the PR. Once reviewed and fixed, Claude merges it itself as a merge commit. The PR body describes the architecture: merged PR bodies are the design record. No new ADRs: decisions go in PR bodies and issues.
- Deferred work goes in issues; a PR closes what it finishes (`Closes #N`). Keep the roadmap issue up to date.

## Decisions

Surface real design decisions to the user, with a recommendation. Make the simplest sound choice for the rest.

## Subagents

Keep the main context small: builder → two reviewers in parallel → fixer. Point each one at the docs its role needs, as listed in `CLAUDE.md`. The main agent coordinates, verifies and merges.

## GitHub CLI

`gh issue view` and `gh pr edit --base` fail on this repo (Projects classic GraphQL deprecation). Use `gh api repos/pfrances/mtg-engine/issues/N --jq .body`, and `gh api -X PATCH repos/pfrances/mtg-engine/pulls/N -f base=main` to retarget a PR.
