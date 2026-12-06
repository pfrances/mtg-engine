# Working rules for cards and the engine

Rules the user set while exploring how cards and rules are written (on the `explore/cast-pipeline` branch, now merged). They apply to every change, by a person or an agent. `CLAUDE.md` covers the general workflow, and `docs/go-style-guide/` covers Go style.

## Sources

- **Comprehensive Rules:** `docs/rules/MagicCompRules.txt`, which is gitignored. In a fresh clone, download the current TXT from https://magic.wizards.com/en/rules into that path. Grep it and cite rule numbers. Never cite a rule from memory.
- **Oracle text:** take it from Scryfall (`https://api.scryfall.com/cards/named?exact=<name>`) and copy it exactly into the card's `Oracle` field. Each ability names its paragraph with `.Paragraph(n)` (113.2c). Never generate English wording from the parts of an ability, because it drifts from the Oracle text.

## Cards

- **Real cards only.** When a mechanic or a test needs a card, wire a real printed card, from Edge of Eternities or another recent set if possible. Never invent a test card or a test-only effect. If the real card is only partly wired, say what is missing in a comment.
- **Card code reads like its Oracle text.** For example, `Whenever(Dies(OneOrMore(creatureYouControl())), …)`. Cards import `model` only.
- **Build vocabulary by composition, not combination.** A trigger is a quantifier, an event and a recipient, as the rules split it (603.2c: "a" triggers once per occurrence, "one or more" once). Each event is one function that takes its quantified parts.
  - Don't add a constructor that bakes several parts together, such as `OneOrMoreCreaturesYouControlDealCombatDamageToPlayers`.
  - Keep one way to say one thing: two spellings that behave differently are a trap.
  - Don't add "modifier" types.
- **Name things with Comprehensive Rules and Oracle terms.** Use the glossary and the rule text, such as `Form` (601.3e, 712) or `left` the game (800.4). Don't invent synonyms or give one concept two names.

## Engine

- **No per-mechanic flags threaded through generic code.** A mechanic is not a `bool` field on `object` or `zoneMove`, a positional argument such as `bestowed` used to be, or a part of a cache key. The engine has three slots:
  - **The object state** (`objectState`): what the layers need, which is zone, visible face or form, controller, and what casting made it. Characteristics are always computed by `characteristicsIn(id, state)`, for the real object or for one "as it would exist" (601.3d-e, 614.12). Tapped status, counters and attachments are not part of the state.
  - **The cast record**: the choices made when casting. The permanent keeps only what was paid (400.7d, 107.3m).
  - **The card's data**: carries the mechanic itself. For example, bestow is `AlternativeCost.Becomes`.
- **Don't change a parameter's type based on what the caller passes in.** A constructor must not look inside the concrete type of another part to change what it does. Let the part say what it means.
- **Rule effects are effects.** A permission created by a resolution, such as warp (702.185b) or an Adventure (716.3d), is an effect that the resolution creates. It is not a game-level rule with a special case.
- **One path per rule.** When two code paths decide the same thing, such as whether a cost can be paid or whether a permanent is destroyed, they drift apart. Merge them.

## Tests

- Name rule tests after the rule they cover: `TestRule704_5c_…`. Tests that check API behaviour without a rule behind it get a plain name and cite `docs/adr/` in a comment.
- Test-driven development: one rule per red → green cycle, with real cards in a real game.
