# Writing cards

## Real cards

Every card, in `cards/` and in tests, is a real printed card, from Edge of Eternities or another recent set when one has the mechanic. The cards a test of `engine` plays with are its fixtures, not those of `cards/` (`docs/testing.md`, Fixtures). When the engine plays a card only in part, the card says what is missing: `model.PartlyWired(card, "the Knight token, which the engine can't create yet (701.7)")`. The catalog tells it by name (`Catalog.Missing`), and a simulated deck holds such a card only where a list names it: `simulationPartlyWired` for the fixed decks, `drawnPartlyWired` for those drawn from the catalog.

The tests of a card of `cards/` go beside it (`docs/testing.md`, Test files).

## Printed data

What is printed on a card comes from Scryfall, generated into `cards/printed_gen.go`: name, mana cost, types, power, toughness, loyalty, color indicator and Oracle text of each face, and the card's mana value, color identity and keywords. A card of `cards/` writes only what it does, and takes the rest by name: `face("Sol Ring", model.CopiableValues{Abilities: …})`.

To add a card:

1. Add its name to `cards/names.txt`, in order: the front face's name, or `Left // Right` for a split card.
2. Run `task cards-data`, which rewrites `cards/all_gen.go`, the `cards.All()` that calls one constructor for each name of `names.txt`, and `cards/printed_gen.go`, from Scryfall's Oracle cards (downloaded once per Scryfall update into the user's cache, `mtg-engine/scryfall` under `~/.cache` on Linux, which every clone and worktree shares).
3. Write its behavior with `face`, in the constructor `All` calls, which is named after the card: the words of its name in mixed caps, the first one in lower case, as `ussEnterpriseCTimeTossed` for U.S.S. Enterprise-C, Time-Tossed. Apostrophes and periods don't separate words (`kvortClassRaider`). An accented letter is written without its accent only if `unaccented` (`cmd/cards-data/all.go`) has it, as it has the "õ" of `voxChildOfTheCollective`: another one stops `task cards-data` until it is added there. Until it is written, `cards` doesn't compile.
4. Run `task legality`, which rewrites `legality/legalities.json` with Scryfall's legalities of every card of the catalog, the new one included.

The tests of `cards` fail if the catalog isn't the cards of `names.txt` in its order, if `printed_gen.go` wasn't generated from `names.txt` as it is, if a card writes printed data by hand, or if a face's data differs from the generated one. Printed data the model can't hold (a monocolored hybrid mana symbol) is an error of `task cards-data`, as is a name no constructor name can be made of.

## Oracle text

Each ability points at its own paragraph of the Oracle text with `.Paragraph(n)` (113.2c), so the text shown is always the Oracle text. An ability an anchor word marks (614.12c) needs no `.Paragraph`: `Anchored` gives a triggered one the line of its word.

## Composition

- Card code reads like its Oracle text: `Whenever(Dies(OneOrMore(creatureYouControl())), …)`. Cards import `model` only.
- A trigger is a quantifier, an event and a recipient, each its own function. "A" triggers once per occurrence (603.2c); "one or more" triggers once per event. A card says what it needs by nesting these parts. A state trigger (603.8) has no event: it is `State` of what the game must be.
- Each meaning has one spelling.
- A static ability's "as long as [condition]" or "during your turn" is its `Condition` (611.3a). A filter's `Where` is only about the object it is given.
- A predefined token (111.10) is a function of `model`, such as `model.FoodToken()`: a card never writes its own.
- A token created by a card's name alone (111.11) is `ctx.CreateTokensByName` of that card.
- Any other token an effect creates is a `model.Token`, built with `model.CreatureToken` or `model.NewToken` and their methods from what the effect defines (111.3), never as a card.
