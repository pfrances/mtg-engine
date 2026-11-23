# CLAUDE.md

Rules engine for Magic: The Gathering, built to simulate games for deckbuilding, in every format: multiplayer and duel Commander (one or two commanders, partner and the like), and formats without commanders, from 2 players up. Special variants such as Archenemy, Planechase or Two-Headed Giant are out of scope.

## How we work

- Test-driven: one rule per red → green cycle, then cards one by one (most-played Commander cards first), adjusting the engine as cards require it.
- Rule tests are named after the Comprehensive Rules number they cover, e.g. `TestRule704_5c_TenPoisonCountersLose`.
- Tests go through the public API of `engine` (`package engine_test`).

## Go style guide

Conventions for every line of Go written in this repo. See `docs/go-style-guide/README.md`. Decisions it relies on live in `docs/adr/`.

## Checks

`task check` (golangci-lint with `.golangci.yml`, then `go test -race ./...`). Run it before considering a change done.
