# CLAUDE.md

Rules engine for Magic: The Gathering, built to simulate games for deckbuilding in every format from 2 players up (Commander and others; Archenemy, Planechase, Two-Headed Giant are out of scope).

State and next steps: issue #45, "Roadmap and handoff"; the backlog is the open issues. `gh issue view` fails on this repo: read an issue with `gh api repos/pfrances/mtg-engine/issues/N --jq .body`.

Talk with the user in French. Code, commits, PRs and issues are in English. A commit message is one sentence describing the behavior, rule numbers in parentheses. No attribution lines in commits or PRs.

## What to read

| You are… | Read |
|---|---|
| writing code or tests | `docs/testing.md`, `docs/go-style-guide/README.md` |
| writing or changing a card | also `docs/cards.md` |
| changing `engine/` or `model/` | also `docs/engine.md` |
| reviewing standards | `docs/go-style-guide/README.md` |
| reviewing rules | `docs/testing.md`, `docs/cards.md`, `docs/engine.md` |
| the main agent (plans, PRs, merges, subagents) | `docs/workflow.md` |

`docs/adr/` holds the decisions behind the style guide.

## Checks

`task check` before calling a change done.
