# Rules, names and tests

## Comprehensive Rules

`docs/rules/MagicCompRules.txt` is gitignored. The post-checkout hook (`task hooks`, once per clone) puts it in each new worktree; in a fresh clone, or if it is missing, run `task rules`, which downloads it once per machine into the user's cache. Cite a rule number after reading its text there with grep.

## Names

Name each concept with its Comprehensive Rules or Oracle term, from the glossary or the rule text: `left` the game (800.4), `front face` (712.2a). One concept, one name.

## Tests

- Test-driven development: one rule per red → green cycle, with real cards in a real game (see `docs/cards.md`).
- A rule test is named after its rule: `TestRule704_5c_…`. A test of API behavior with no rule behind it gets a plain name and a comment citing the ADR, PR or issue that decided the behavior.
- How to reach the code under test: `docs/go-style-guide/tests.md`.
- A new rule test begins from an `engine.Start`, as a card test does (in `engine`: `startAt` or `startInMainPhase`, with `mustStartAt`), and states its position there or reaches it by playing; a test of a rule of how a game begins (103) begins from `NewGame`. The position builders of the test bridge (`engine/export_test.go`) gain no uses: `engine/bridge_test.go` fails when their uses rise above its constant. It counts direct uses only: a helper that uses a builder counts once however often it is called, and review holds a new test that lays its position through such a helper. What a start refuses, such as mana in a pool (500.5), is still given through the bridge.
- Test games run the checks of `engine.Checks` (`testChecks`): each act, as it ends, is done again from the game last kept and must come to the same game, as the fingerprint of each tells (`engine/fingerprint.go`); the cards' data is checked as their abilities create it; every cache and fast path is computed again at each read; and an act must end with the game settled. `engine`'s test games leave out `Checks.Choices`, as some of its tests answer a choice illegally to see what is played instead; those of `cards` and `sim` have it.
- Targeted runs use `go test -short`, which skips the whole-game simulation (`task check` runs it), on the packages whose tests reach the changed code: `./engine ./sim` for an engine change, `./cards ./engine ./sim` for a card, `./model ./engine ./sim` for a model change: `sim`'s tests play the engine with real cards, and `TestChecksDontChangeTheGame` is there. A package's tests reach a changed package when `go list -deps -test ./<package>` lists it.

## Test files

A test lives with what it tests, and its name tells its kind (#180):

| Kind | What it claims | Where | Name |
|---|---|---|---|
| rule | what a rule of the Comprehensive Rules says happens, whichever cards show it | `engine`, in a file named after the rule's subject, the mechanic or the source file: `phasing_test.go` | `TestRule704_5c_…` |
| card | a card of `cards/` does what its Oracle text says | `cards`, package `cards_test`, through `engine`'s public API, in `<card>_test.go` beside `<card>.go` | `Test<Card>…`, the behavior in the card's words |
| API | a promise of the API or its infrastructure with no rule behind it: replay, fingerprint, catalog | the package that makes it, in a file named after the source file or the subject | a plain name (Tests, above) |

- A card test starts its game at the state it needs (`engine.NewGameAt`), with the checks of `engine.Checks` as every test game.
- A table over several cards is allowed for one rule that each of their texts must follow, such as which cards an opponent knows afterwards (`cards/reveal_test.go`): it is named after the rule, and each card's own behavior stays in its `<card>_test.go`.
- A card with a test has a `<card>.go` of its own: one written in a file that several cards share moves out when it gets its test.
- A test written before this layout stays where it is until a change rewrites it, which moves it to its place.

## Fixtures

A test of `engine` plays with fixtures: the cards of `internal/testcards`, real printed cards the tests own, so a change to a card of `cards/` leaves a test of a rule as it was. `mustCatalog` gives them, with the test's own cards. A test that needs a card adds it to `testcards`, or, when one file alone needs it, builds it there (`mustCatalog(t, card)`). A fixture of `testcards` is a card `cards/` holds too: `TestFixturesAreAsPrinted` compares the two whole, abilities included, but for what their functions do.

The tests written before the fixtures still play with the cards of `cards/`: `engine/testdata/cards-allowlist.txt` names them, and it only shrinks. A test comes off it once `testcards` has its cards: move it to a `Start` in the same change, unless it is a test of how a game begins (Tests, above), delete its line and lower `cardsAllowlistLen` (`engine/cards_allowlist_test.go`), which fails on any other count. In the same way, the depguard rule `engine tests play fixtures` (`.golangci.yml`) names the files that import `cards`.

These checks cover `mustCatalog` and the import of `cards`. Review refuses a new test that gets those cards another way: through `packageCards`, through an internal helper such as `mustCorpusGame`, `mustCloningGame`, `mustFingerprintedGame` or `mustAllCardsCatalog`, from a file the depguard rule excludes, or by taking the place of a name removed from the allowlist.

## Mutation runs

A change to a rule in `engine/`, `internal/` or `model/` ships with a mutation table of at most 12 rows, each breaking a decision that a red-then-green test leaves unshown: a condition, an order, a "whose". Cards on existing mechanics, moves, docs, tooling and small fixes ship without one. A card whose text says "you control", "an opponent" or "another" has a test of the case left out.

Run the table once, when the code and tests are final: `scripts/mutate.sh <table.tsv> -short <package>` (its header gives the format), on the package that tests the row, then a survivor again on `./cards`. A survivor gets a test, or one sentence saying why no game reaches it. The run stands through rebases and fixes to comments, names or tests.

Games to try when writing a rule's tests or reviewing it, the adversaries:

- `copy`: a copy (Chameleon, Master of Disguise), of a permanent that lost its abilities (Turn to Frog: the copy has them, 707.2);
- `control`: a change of control (Control Magic, Act of Treason, Hostage Taker);
- `leaving`: a player leaving the game;
- `simultaneous`: simultaneous entry (Open the Vaults);
- `phasing`: phasing (Brokers Confluence);
- `zones`: the other zones and the stack;
- `batch`: a batch of events against a lone one.

## Simulated games

- `TestSimulatedGameComesToItsEnd` plays the regression game, one seeded game between two decks of its own, in every run, twice: alone, the game the other must come to, checked for the cards' data, the Chooser's answers and an act left unsettled, and with clones played ahead, with every check but `Replay`. The play alone leaves out the caches and fast paths, which the play with clones reads at the same counts; a play alone that a panic or an error stops is played again with them checked, so that a stale read behind the stop is reported as such.
- The agent's tests (`sim/agent_test.go`) play each position under 40 seeds, or the first 16 under the race detector, as the CI runs, and under `-short`: a test's case must come up among the first 16.
- `TestSimulatedGames` plays four-player games of random seeds, one in `simulationFixedEvery` with the decks of `BenchmarkGame` and the others with decks the seed draws from the catalog (`sim/deck_pool_test.go`), and is skipped unless `MTG_SIMULATION_SEEDS` is set. The daily simulation (`.github/workflows/simulation.yml`) runs it and opens an issue labeled `simulation` per fault, or comments on the open one. A game still going after turn `simulationTurnLimit`, or with more permanents than `simulationPermanentLimit` (a board that grows without end makes each act slower than the last), is left as it is: a draw by a limit, not a fault; too many of them in a run are a fault of the run (`limitFault`), reported as one issue. Its games check the Chooser's answers (`engine.Checks.Choices`) and the cards' data (`engine.Checks.Cards`), of which an unchecked game leaves out what can't be created without a word, and, played with clones, one read in 64 from each cache and fast path (`engine.Checks.RecomputeEvery`), where the other tests check every read.
- To play the game of seed N again, at the commit its issue names, as a card added to the catalog changes the decks the seeds draw, and with a timeout past go test's 10 minutes as a game of four players may take minutes: `MTG_SIMULATION_SEEDS=1 MTG_SIMULATION_FIRST_SEED=N go test -timeout 30m -run 'TestSimulatedGames/seed=N$' ./sim -v`.
