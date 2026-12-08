# Rules, names and tests

## Comprehensive Rules

`docs/rules/MagicCompRules.txt` is gitignored; in a fresh clone, run `task rules`. Cite a rule number after reading its text there with grep.

## Names

Name each concept with its Comprehensive Rules or Oracle term, from the glossary or the rule text: `left` the game (800.4), `front face` (712.2a). One concept, one name.

## Tests

- Test-driven development: one rule per red → green cycle, with real cards in a real game (see `docs/cards.md`).
- A rule test is named after its rule: `TestRule704_5c_…`. A test of API behavior with no rule behind it gets a plain name and a comment citing the ADR, PR or issue that decided the behavior.
- How to reach the code under test: `docs/go-style-guide/tests.md`.
- Test games verify their acts once, as the test ends and as the engine forgets acts it kept (every 8): they are done again and must come to the same game. A divergence that converges again within those acts isn't told.
- `-verify-each-act` checks after every act, to locate a failing one.
- Targeted and mutation runs use `go test -short`, which skips the whole-game simulation; `task check` runs it.
