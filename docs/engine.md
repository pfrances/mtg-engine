# Changing the engine

## Three slots

A mechanic lives in one of three slots; generic code (`object`, `zoneMove`, function parameters, cache keys) stays the same for every mechanic.

- **The object state** (`objectState`): what the layers need, which is zone, visible face or form, controller, and what casting made it. Characteristics are always computed by `characteristicsIn(id, state)`, for the real object or for one "as it would exist" (601.3e, 614.12). Tapped status, counters and attachments are fields of `object`, outside the state.
- **The cast record**: the choices made when casting. The permanent keeps only what was paid (400.7d, 107.3m).
- **The card's data**: carries the mechanic itself. For example, bestow is `model.Bestow`, the alternative cost whose `Becomes` makes the spell an Aura.

A designation (goad 701.15; monarch 726 and initiative 727 are to come, #110) is none of these: it lives in `Game.designations`, one entry for the holder, who gave it and how long it lasts, and `Game.endAt` ends it, like an effect.

Phasing (702.26) is a status of `object`, but a phased-out permanent's zone is `zonePhasedOut`, and it is out of `Game.battlefield`: every reader of the battlefield, of its list or of an object's zone, leaves it out without a check of its own (702.26b). Only the rules that mention phased-out permanents, the game's state (clone, fingerprint) and the referee's reads (`Game.IsPhasedOut`, `Game.Object`) name it.

## Rules

- **Each part says what it means.** A constructor uses the parts it receives as they are; a part that needs different behavior carries it itself.
- **Rule effects are effects.** A permission created by a resolution, such as warp (702.185b) or an Adventure (716.3d), is an effect that the resolution creates, like any other effect.
- **One path per rule.** Whether a cost can be paid, whether a permanent is destroyed: each such decision has one code path, because two paths drift apart.
- **Speed is measured on whole games.** The engine will simulate thousands of games: judge a cost by what it adds to a game, cloning and replay included, with a benchmark before a cache. A cache or fast path is added only on a hot path (below), and only when `scripts/bench.sh` shows it gains more than the gate's 1%; under that, the simpler code wins. Every cache or fast path ships with its comparison to the full computation, which `Checks.RecomputeEvery` samples (`engine/checks.go`).

## Hot paths

`BenchmarkGame` (`engine/bench_test.go`) plays whole simulated games; nearly all it spends goes through these paths, run at every act or more often:

- **The layers and their caches**: `Game.characteristics` and `characteristicsIn`, `battlefieldLayers`, `summary` and `layersChanged` (`object.go`); `recomputes` (`checks.go`), which every cached read calls; `applyLayers`, `settle` and what they call (`continuous.go`, `mod.go`).
- **State-based actions and triggers**: `beforePriority` (`sba.go`) with `commandersToReturn` (`commander.go`); `triggered`, `possibleSources` and `putTriggersOnStack` (`trigger.go`).
- **Zone changes and replacement effects**: `move`, `moveAll`, `proposeMove` and `performMove` (`object.go`); `replacements`, `replace` and `replaceAll` (`replace.go`); the batch closing, `endSimultaneous` (`event.go`).
- **The priority loop and the turn**: `passPriority`, `beginStep`, `turnBasedActions` and `untap` (`game.go`); `declareAttackers` (`combat.go`).
- **What a player can do**: `Actions`, `castable` and `canAfford` (`actions.go`); the casting rules, `canBegin`, `castCandidates` and `castingRulesFor` (`pipeline.go`); the mana sources (`mana.go`); `activateAbility` (`activate.go`).
- **Casting and resolving**: `castSpell` and `resolveTop` (`stack.go`).
- **Cloning and replay**: `Clone` and `copyTo` (`game.go`), the journal of acts (`replay.go`); `checkAct` (`checks.go`), which ends every act.
- **The benchmark's agent**: `simulation_test.go` and `bench_test.go`, whose changes change the games played.

A diff touches a hot path when `git diff --name-only origin/main...HEAD` lists one of these files of `engine/`, or the diff adds a field to `Game`, `object` or `player`, which every clone copies. Allocations within the gate of `scripts/bench.sh` are no finding. When the games differ, its numbers are information for the main agent, not a gate.

The weekly benchmark on main (`.github/workflows/simulation.yml`) opens an issue when allocations rise past the gate from one week to the next, once: that run's numbers are the next week's base. A creep under 1% a week passes it, and so does a week whose merges changed the games.
