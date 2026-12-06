# Changing the engine

For anyone who changes `engine/` or `model/`. Also read `docs/testing.md`, and `docs/cards.md` for the naming rules, which apply to engine vocabulary too.

- **No per-mechanic flags threaded through generic code.** A mechanic is not a `bool` field on `object` or `zoneMove`, a positional argument such as `bestowed` used to be, or a part of a cache key. The engine has three slots:
  - **The object state** (`objectState`): what the layers need, which is zone, visible face or form, controller, and what casting made it. Characteristics are always computed by `characteristicsIn(id, state)`, for the real object or for one "as it would exist" (601.3d-e, 614.12). Tapped status, counters and attachments are not part of the state.
  - **The cast record**: the choices made when casting. The permanent keeps only what was paid (400.7d, 107.3m).
  - **The card's data**: carries the mechanic itself. For example, bestow is `AlternativeCost.Becomes`.
- **Don't change a parameter's type based on what the caller passes in.** A constructor must not look inside the concrete type of another part to change what it does. Let the part say what it means.
- **Rule effects are effects.** A permission created by a resolution, such as warp (702.185b) or an Adventure (716.3d), is an effect that the resolution creates. It is not a game-level rule with a special case.
- **One path per rule.** When two code paths decide the same thing, such as whether a cost can be paid or whether a permanent is destroyed, they drift apart. Merge them.
