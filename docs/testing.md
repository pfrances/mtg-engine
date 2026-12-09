# Rules, names and tests

## Comprehensive Rules

`docs/rules/MagicCompRules.txt` is gitignored. The post-checkout hook (`task hooks`, once per clone) puts it in each new worktree; in a fresh clone, or if it is missing, run `task rules`, which downloads it once per machine into the user's cache. Cite a rule number after reading its text there with grep.

## Names

Name each concept with its Comprehensive Rules or Oracle term, from the glossary or the rule text: `left` the game (800.4), `front face` (712.2a). One concept, one name.

## Tests

- Test-driven development: one rule per red → green cycle, with real cards in a real game (see `docs/cards.md`).
- A rule test is named after its rule: `TestRule704_5c_…`. A test of API behavior with no rule behind it gets a plain name and a comment citing the ADR, PR or issue that decided the behavior.
- How to reach the code under test: `docs/go-style-guide/tests.md`.
- Test games verify each act as it ends: the acts since the game was last kept are done again and must come to the same game, as the fingerprint of each tells (`engine/fingerprint.go`).
- Targeted and mutation runs use `go test -short`, which skips the whole-game simulation; `task check` runs it.
