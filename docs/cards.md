# Writing cards

## Real cards

Every card, in `cards/` and in tests, is a real printed card, from Edge of Eternities or another recent set when one has the mechanic. When a real card is only partly wired, a comment on it says what is missing.

## Oracle text

Copy it exactly from Scryfall (`https://api.scryfall.com/cards/named?exact=<name>`) into the card's `Oracle` field. Each ability points at its own paragraph with `.Paragraph(n)` (113.2c), so the text shown is always the Oracle text.

## Composition

- Card code reads like its Oracle text: `Whenever(Dies(OneOrMore(creatureYouControl())), …)`. Cards import `model` only.
- A trigger is a quantifier, an event and a recipient, each its own function. "A" triggers once per occurrence (603.2c); "one or more" triggers once per event. A card says what it needs by nesting these parts.
- Each meaning has one spelling.
