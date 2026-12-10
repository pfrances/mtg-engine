# Changing the engine

## Three slots

A mechanic lives in one of three slots; generic code (`object`, `zoneMove`, function parameters, cache keys) stays the same for every mechanic.

- **The object state** (`objectState`): what the layers need, which is zone, visible face or form, controller, and what casting made it. Characteristics are always computed by `characteristicsIn(id, state)`, for the real object or for one "as it would exist" (601.3e, 614.12). Tapped status, counters and attachments are fields of `object`, outside the state.
- **The cast record**: the choices made when casting. The permanent keeps only what was paid (400.7d, 107.3m).
- **The card's data**: carries the mechanic itself. For example, bestow is `model.Bestow`, the alternative cost whose `Becomes` makes the spell an Aura.

A designation (goad 701.15; monarch 726 and initiative 727 are to come, #110) is none of these: it lives in `Game.designations`, one entry for the holder, who gave it and how long it lasts, and `Game.endAt` ends it, like an effect.

Phasing (702.26) is a status of `object`, but a phased-out permanent's zone is `zonePhasedOut`, and it is out of `Game.battlefield`: every reader of the battlefield, of its list or of an object's zone, leaves it out without a check of its own (702.26b). Only the rules that mention phased-out permanents, and the game's state (clone, fingerprint), name it.

## Rules

- **Each part says what it means.** A constructor uses the parts it receives as they are; a part that needs different behavior carries it itself.
- **Rule effects are effects.** A permission created by a resolution, such as warp (702.185b) or an Adventure (716.3d), is an effect that the resolution creates, like any other effect.
- **One path per rule.** Whether a cost can be paid, whether a permanent is destroyed: each such decision has one code path, because two paths drift apart.
- **Speed is measured on whole games.** The engine will simulate thousands of games: judge a cost by what it adds to a game, cloning and replay included, with a benchmark before a cache. Every cache or fast path ships with a test hook that compares it to the full computation, as `engine.CheckLayerCacheEvery` does for the layers.
