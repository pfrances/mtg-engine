# CLAUDE.md

Rules engine for Magic: The Gathering, built to simulate games for deckbuilding in every format from 2 players up (Commander and others; Archenemy, Planechase, Two-Headed Giant are out of scope).

State and next steps: issue "Roadmap and handoff"; the backlog is the open issues. The target deck, opponents' decks and Forge calibration results are in the private repo `pfrances/mtg-deck` (`atraxa-poison-b3.txt` is the reference list).

Talk with the user in French. Code, commits, PRs and issues are in English.

## What to read

| You are… | Read |
|---|---|
| any agent writing code or tests | `docs/testing.md`, `docs/go-style-guide/README.md` |
| writing or changing a card | `docs/cards.md` |
| changing `engine/` or `model/` | `docs/engine.md` |
| the main agent (plans, PRs, merges, subagents) | `docs/workflow.md` |

## Checks

`task check` before calling a change done (or `golangci-lint run ./...` then `go test -race ./...` if `task` is missing).
