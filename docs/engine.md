# Changing the engine

## Three slots

A mechanic lives in one of three slots; generic code (`objects.Object`, `objects.ZoneMove`, function parameters, cache keys) stays the same for every mechanic.

- **The object state** (`layers.ObjectState`): what the layers need, which is zone, visible face or form, controller, and what casting made it. Characteristics are always computed by `characteristicsIn(id, state)`, for the real object or for one "as it would exist" (601.3e, 614.12). Tapped status, counters and attachments are fields of `objects.Object`, outside the state.
- **The cast record**: the choices made when casting. The permanent keeps only what was paid (400.7d, 107.3m).
- **The card's data**: carries the mechanic itself. For example, bestow is `model.Bestow`, the alternative cost whose `Becomes` makes the spell an Aura.

A designation (goad 701.15; monarch 726 and initiative 727 are to come, #110) is none of these: it is kept with the continuous effects (`continuousEffects`), one entry for the holder, who gave it and how long it lasts, and `continuousEffects.endAt` ends it, like an effect.

Phasing (702.26) is a status of `objects.Object`, but a phased-out permanent's zone is `objects.ZonePhasedOut`, and it is out of `objects.Table.Battlefield`: every reader of the battlefield, of its list or of an object's zone, leaves it out without a check of its own (702.26b). Only the rules that mention phased-out permanents, the game's state (clone, fingerprint) and the referee's reads (`Game.IsPhasedOut`, `Game.Object`) name it.

## Rules

- **Each part says what it means.** A constructor uses the parts it receives as they are; a part that needs different behavior carries it itself.
- **Rule effects are effects.** A permission created by a resolution, such as warp (702.185b) or an Adventure (716.3d), is an effect that the resolution creates, like any other effect.
- **One path per rule.** Whether a cost can be paid, whether a permanent is destroyed: each such decision has one code path, because two paths drift apart.
- **Structure before speed.** Module boundaries, cohesion and the size of types and packages weigh above allocations: clean code performs, and an optimization waits for a whole-game measurement that shows the need. A field or method lands on `Game` only when it is the game's own state or act; any other concern is its own type in its own file, owning its state, which `Game` holds as one field (a free function taking `*Game` still reaches every field). Code that needs no engine internals lives outside `engine/`.
- **A mechanic is a type with its own API**, which `Game` holds in an unexported field (`players players.Players`). A method takes what it needs from outside the mechanic's state as parameters: a value the caller holds (`InAPNAPOrder(active)`), or, to ask the game or act on it, an interface the mechanic declares, as its first parameter, named for what is asked (`lifeRules`). An interface that grows is split into roles, small ones, of which a method takes those it uses. The game implements it through a port, `type xPort Game` (`engine/ports.go`), whose methods each make one call, or one read of the game's own state, with no branch, loop or write: a rule belongs to a mechanic. The fingerprint's writer has a port of the same kind, `mechanicWriter`, which every mechanic with state writes through. A mechanic never takes or holds `*Game`. One with state also copies it for a clone (`CopyInto`, needed only for state that holds memory, as `*c = *g` copies the rest) and writes it for the fingerprint in an interface it declares, so the clone test and the fingerprint tests walk its fields too.
- **A mechanic moves out of `Game` in three steps: expand, switch, contract.** Expand adds the new code beside the old, both on the same state: the state's field takes the mechanic's type, or the mechanic is embedded in `Game` until the switch. An embedded mechanic keeps its methods unexported until the switch names its field, as exported ones would join `Game`'s public API. An equality test calls the old and the new code on each state of a corpus (`mustCompare`, on `mustCorpus`). Switch moves every caller to the new code, and its PR shows that a test runs each call site it switches and catches it switched wrongly. A golden test of the corpus' games (`engine/testdata/corpus-golden.txt`) catches some of those, not all. Contract deletes the old code and the equality test; the corpus, its golden test and `TestCorpusClonesPlayOnAlike` stay. A `dupl` report on the two copies gets an exception, which the contract removes. The mechanic then moves to its own package under `engine/internal/`, a move that changes no behavior.
- **An optimization ships with its measurement.** A cache or fast path is a change whose purpose is speed: it says, from a profile, what it targets, and ships with the whole-game measurement of `scripts/bench.sh` that justifies it, a gain worth the code it adds. It also ships with its comparison to the full computation, which `Checks.RecomputeEvery` samples (`engine/checks.go`).

## Packages

`engine` is the public API. `internal/cardtext` compiles a card's rules text, as `model` writes it, into what the engine plays: a card's faces and their abilities, a continuous effect's modifications by layer, and the costs the engine pays (118.1). It imports only `model`, and only `engine` and the packages under it import it (depguard, `.golangci.yml`). Nothing it returns is modified once made, so every copy of a card and every clone of a game share it. `engine.Cost` and `engine.Amount` are aliases of cardtext's, so the public API is unchanged (#265 redesigns it).

`engine/internal/` holds the mechanics moved out of `engine`, a package each (`combat`, `layers`, `players`, `turn`). Each imports only `model`, plus `layers` `internal/cardtext`, whose abilities an object has, and `combat` the shared packages `rules` and `choosing` (below), so never `engine` or another mechanic (a depguard rule per package), and only `engine` and the packages under it can import them. `engine.Attack`, `engine.Block` and `engine.DamageStep` are aliases of combat's, and its errors are `engine`'s too. A mechanic declares what it asks as unexported interfaces with exported methods, which `engine`'s ports implement.

`engine/internal/rules` is no mechanic: it holds what a rule of the game in force is (613.11), which several mechanics apply, so each names it: who holds it, the objects it is about and what it says, and the rules of one kind among the continuous effects in force, which the engine collects. It imports only `model`, `internal/cardtext` and `layers`, whose timestamp order a rule has. `ErrNoSuchPermanent` is there too, as mechanics that can't import each other return it.

`engine/internal/replacement` is shared too: the replacement of an event that would happen (614-616), which zone changes, counters and damage each ask. It holds the replacement effects in force, what collects them from the game's permanents and effects, the battlefield before an event (614.4) and the one process that applies them in the order of 616.1. It imports only `model`, `internal/cardtext`, `layers` and `choosing`.

`engine/internal/objects` is shared too: what is in the game and where (400.1), the cards, the objects with their status, marks and cast records, the lists of the zones, and the zone move to make, which the zone changes and what builds moves name. Its `Table` puts an object into a list, takes one out and writes what an object has besides its characteristics, and an `Object` is read through its getters; it applies no rule of its own, and copies and writes itself for a clone and the fingerprint. It imports only `model`, `internal/cardtext`, `layers` and `replacement`.

`engine/internal/choosing` is no mechanic: it holds what a choice is (`Choice`, `Option`, `OptionKind`) and what reads or builds one without the game. It too imports only `model`, and `engine` aliases its types in its public API.

`sim` plays whole games through `engine`'s public API alone, by a seeded agent: the daily simulation and `BenchmarkGame` are its tests. The engine's tests don't import it (depguard), so they don't depend on a consumer of the engine.

## Benchmark

`scripts/bench.sh origin/main HEAD` plays `BenchmarkGame` (`sim/bench_test.go`), whole simulated games, on both sides and prints a verdict per variant. It runs for a change whose purpose is speed.

`task bench-stat` plays the same run in this checkout and compares it to the baseline, `sim/bench-baseline.txt`, with `benchstat`; paste its table in the PR. `task bench-baseline` refreshes the baseline, and the commit that says "the numbers restart" is the one that does. Neither is a CI gate: whole games are too slow and noisy, and ns/op differs between machines, so read allocs/op and the games, and rerun the baseline's commit for time. A baseline from another CPU gives meaningless sec/op deltas, and `-count 3` is too few runs for `benchstat` to print a significance.

The weekly benchmark on main (`.github/workflows/simulation.yml`) watches the trend: it opens an issue when allocations rise past the gate of `scripts/bench.sh` from one week to the next, and each run's numbers are the next week's base, so a rise is reported once. A creep under 1% a week passes it, and so does a week whose merges changed the games.
