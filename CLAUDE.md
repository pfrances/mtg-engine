# CLAUDE.md

Rules engine for Magic: The Gathering, built to simulate games for deckbuilding: Commander and other formats, from 2 players up. Special variants (Archenemy, Planechase, Two-Headed Giant) are out of scope.

The open issues are the backlog. Read an issue with `gh api repos/pfrances/mtg-engine/issues/N --jq .body` (`gh issue view` fails on this repo).

Talk with the user in French, naming issues and PRs by their content; write code, commits, PRs and issues in English. A commit message is one sentence describing the behavior, rule numbers in parentheses. Commits and PR bodies end on their own text, with no attribution lines.

## What to read

| You are… | Read |
|---|---|
| writing code or tests | `docs/testing.md`, `docs/go-style-guide/README.md` |
| writing or changing a card | also `docs/cards.md` |
| changing `engine/`, `internal/` or `model/` | also `docs/engine.md` |
| reviewing standards | `docs/go-style-guide/README.md`, `docs/engine.md`, `docs/testing.md` |
| reviewing rules | `docs/testing.md`, `docs/cards.md`, `docs/engine.md` |
| the main agent (plans, PRs, merges, subagents) | `docs/workflow.md` |

`docs/adr/` holds the decisions behind the style guide and the engine's structure.

## Done

A change is done when `task test` passes.

- The pre-commit hook checks the format of the staged files; the pre-push hook runs `scripts/percommit.sh` (lint, format included, and full tests) on the commit each pushed ref points at, unless its tree already passed. `task hooks` installs them once per clone.
- The CI runs the linter, the format check included, and the tests under the race detector.
