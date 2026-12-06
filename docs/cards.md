# Writing cards

For anyone who adds or changes a card in `cards/`. Also read `docs/testing.md`.

## Oracle text

Take it from Scryfall (`https://api.scryfall.com/cards/named?exact=<name>`) and copy it exactly into the card's `Oracle` field. Each ability names its paragraph with `.Paragraph(n)` (113.2c). Never generate English wording from the parts of an ability, because it drifts from the Oracle text.

## Rules

- **Real cards only.** When a mechanic or a test needs a card, wire a real printed card, from Edge of Eternities or another recent set if possible. Never invent a test card or a test-only effect. If the real card is only partly wired, say what is missing in a comment.
- **Card code reads like its Oracle text.** For example, `Whenever(Dies(OneOrMore(creatureYouControl())), …)`. Cards import `model` only.
- **Build vocabulary by composition, not combination.** A trigger is a quantifier, an event and a recipient, as the rules split it (603.2c: "a" triggers once per occurrence, "one or more" once). Each event is one function that takes its quantified parts.
  - Don't add a constructor that bakes several parts together, such as `OneOrMoreCreaturesYouControlDealCombatDamageToPlayers`.
  - Keep one way to say one thing: two spellings that behave differently are a trap.
  - Don't add "modifier" types.
- **Name things with Comprehensive Rules and Oracle terms.** Use the glossary and the rule text, such as `Form` (601.3e, 712) or `left` the game (800.4). Don't invent synonyms or give one concept two names.
