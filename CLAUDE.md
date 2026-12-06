# CLAUDE.md

Rules engine for Magic: The Gathering, built to simulate games for deckbuilding in every format from 2 players up (Commander and others; Archenemy, Planechase, Two-Headed Giant are out of scope).

State and next steps: issue "Roadmap and handoff" (keep it up to date); the backlog is the open issues. The target deck, opponents' decks and Forge calibration results are in the private repo `pfrances/mtg-deck` (`atraxa-poison-b3.txt` is the reference list).

## Read first

- `docs/working-rules.md`: rules for cards, the engine and tests (sources, real cards, vocabulary, TDD, test names).
- `docs/go-style-guide/README.md`: Go conventions; `docs/adr/` holds the decisions it relies on. No new ADRs: decisions go in PR bodies and issues.

## How we work

- Talk with the user in French. Code, commits, PRs and issues are in English.
- Work from `main`, one branch and one PR per feature. Commit message: one sentence describing the behaviour, rule numbers in parentheses. No attribution lines.
- After a feature, two reviews in parallel (standards, rules); fix what matters, not nits. Then open the PR; Claude merges it itself as a merge commit. The PR body describes the architecture: merged PR bodies are the design record.
- Deferred work goes in issues; a PR closes what it finishes (`Closes #N`).
- Surface real design decisions with a recommendation; make the simplest sound choice for the rest.
- Keep the main context small: builder → two reviewers → fixer as subagents; the main agent coordinates and merges.

## Checks and tooling

- `task check` before calling a change done (or `golangci-lint run ./...` and `go test -race ./...` if `task` is missing).
- `gh issue view` and `gh pr edit --base` fail here: use `gh api repos/pfrances/mtg-engine/issues/N --jq .body` and `gh api -X PATCH repos/pfrances/mtg-engine/pulls/N -f base=main`.
- gopls "undefined: Game" diagnostics are noise; trust `go test` and the linter.
