# Rules and tests

For anyone who writes code or tests in this repo.

## Comprehensive Rules

`docs/rules/MagicCompRules.txt` is gitignored. In a fresh clone, download the current TXT from https://magic.wizards.com/en/rules into that path. Grep it and cite rule numbers. Never cite a rule from memory.

## Tests

- Test-driven development: one rule per red → green cycle, with real cards in a real game (see `docs/cards.md`).
- Name rule tests after the rule they cover: `TestRule704_5c_…`. Tests that check API behaviour without a rule behind it get a plain name and cite `docs/adr/` in a comment.
- How to reach the code under test (black-box `package engine_test` by default): `docs/go-style-guide/tests.md`.
