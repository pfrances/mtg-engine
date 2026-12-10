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
- Targeted and mutation runs use `go test -short`, which skips the whole-game simulation (`task check` runs it), on the packages whose tests reach the changed code: `scripts/mutate.sh t.tsv -short ./engine` for an engine change, `./cards ./engine` for a card, `./model ./engine` for a model change. A package's tests reach a changed package when `go list -deps -test ./<package>` lists it.

## Mutation runs

A change ships with a mutation table: one row per decision the change makes, breaking it, run by `scripts/mutate.sh <table.tsv> [go test args]` (its header gives the format). Each row is killed by a test, or reached by none of the adversaries below, tried and listed beside the survivor:

- a copy (Chameleon, Master of Disguise);
- a change of control (Control Magic, Act of Treason, Hostage Taker);
- a player leaving the game;
- simultaneous entry (Open the Vaults);
- phasing (Brokers Confluence);
- the other zones and the stack;
- a batch of events against a lone one.

## Simulated games

- `TestSimulatedGameComesToItsEnd` plays the regression game, one seeded game between two decks of its own, in every run.
- `TestSimulatedGames` plays four-player games of random seeds and is skipped unless `MTG_SIMULATION_SEEDS` is set. The daily simulation (`.github/workflows/simulation.yml`) runs it and opens an issue labeled `simulation` per fault, or comments on the open one. Its games check one read in 64 from the layer cache (`engine.CheckLayerCacheEvery`), the other tests every read.
- To play the game of seed N again, with a timeout past go test's 10 minutes as a game of four players may take minutes: `MTG_SIMULATION_SEEDS=1 MTG_SIMULATION_FIRST_SEED=N go test -timeout 30m -run 'TestSimulatedGames/seed=N$' ./engine -v`.
