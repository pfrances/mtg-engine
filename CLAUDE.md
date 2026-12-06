# CLAUDE.md

Rules engine for Magic: The Gathering, built to simulate games for deckbuilding, in every format: multiplayer and duel Commander (one or two commanders, partner and the like), and formats without commanders, from 2 players up. Special variants such as Archenemy, Planechase or Two-Headed Giant are out of scope.

Current state and next steps: issue #45 (roadmap and handoff); keep it up to date. The backlog is the open issues.

The target deck, its variants, the opponents' decks and the Forge results used for calibration are in the private repo `pfrances/mtg-deck`. Its `atraxa-poison-b3.txt` is the reference deck list.

## How we work

- Talk with the user in French. Code, commits, PRs and issues are in English.
- Test-driven: one rule per red → green cycle, then cards one by one (most-played Commander cards first), adjusting the engine as cards require it.
- Rule tests are named after the Comprehensive Rules number they cover, e.g. `TestRule704_5c_TenPoisonCountersLose`.
- Tests go through the public API of `engine` (`package engine_test`).
- One branch and one PR per feature. Each commit message is one sentence that describes the behaviour, with the rule numbers in parentheses. No attribution lines in commits or PRs.
- After each feature, run two reviews in parallel: standards (style guide, idioms, API) and rules (Comprehensive Rules, Oracle text). Fix only what matters, not nits.
- Then open the PR. Once a feature is reviewed and fixed, Claude merges it into `main` itself, as a merge commit. The PR body describes the architecture: the bodies of #21, #28, #36, #37, #39 and #43 are the design record.
- Track deferred work as GitHub issues, and close the issues a PR finishes (`Closes #N`).
- Surface real design decisions to the user, with a recommendation. Make the simplest sound choice for everything else.
- Keep the main context small: delegate to subagents (builder → two reviewers in parallel → fixer). The main agent coordinates, verifies and merges.
- No new ADRs: decisions go in PR bodies and issues.

## Tooling notes

- `task` may not be installed. Then run `golangci-lint run ./...` and `go test -race ./...` directly.
- `gh issue view` and `gh pr edit --base` fail on this repo (Projects classic GraphQL deprecation). Use `gh api repos/pfrances/mtg-engine/issues/N --jq .body`, and `gh api -X PATCH repos/pfrances/mtg-engine/pulls/N -f base=main` to retarget a PR.
- gopls "undefined: Game" diagnostics are workspace noise. Trust `go test` and the linter.

## Working rules for cards and the engine

Read `docs/working-rules.md` before changing cards or the engine: real cards only, Oracle text from Scryfall, names from the Comprehensive Rules, composable vocabulary, no per-mechanic flags in generic code, and where the Comprehensive Rules file comes from (it is gitignored).

The current integration branch is `explore/cast-pipeline`; `main` is behind it. A readable state of affairs of the code is kept (in French) on the user's claude.ai page, when that tool is available.

## Go style guide

Conventions for every line of Go written in this repo. See `docs/go-style-guide/README.md`. Decisions it relies on live in `docs/adr/`.

## Checks

`task check` (golangci-lint with `.golangci.yml`, then `go test -race ./...`). Run it before considering a change done.
