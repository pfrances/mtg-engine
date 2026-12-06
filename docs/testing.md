# Rules, names and tests

## Comprehensive Rules

`docs/rules/MagicCompRules.txt` is gitignored; in a fresh clone, run `task rules`. Grep it and cite rule numbers. Never cite a rule from memory.

## Names

Name things with Comprehensive Rules and Oracle terms: the glossary and the rule text, such as `left` the game (800.4) or `front face` (712.2a). Don't invent synonyms or give one concept two names.

## Tests

- Test-driven development: one rule per red → green cycle, with real cards in a real game (see `docs/cards.md`).
- Name rule tests after the rule they cover: `TestRule704_5c_…`. Tests that check API behavior without a rule behind it get a plain name and cite, in a comment, the ADR, PR or issue that decided the behavior.
- How to reach the code under test: `docs/go-style-guide/tests.md`.
