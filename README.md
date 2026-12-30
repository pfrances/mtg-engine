# mtg-engine

A rules engine for Magic: The Gathering, written in Go, that simulates games for deckbuilding: Commander and other formats, from 2 players up. Archenemy, Planechase and Two-Headed Giant are out of scope.

mtg-engine is unofficial Fan Content permitted under the Fan Content Policy. Not approved/endorsed by Wizards. Portions of the materials used are property of Wizards of the Coast. ©Wizards of the Coast LLC.

## Roadmap

1. Hide from each player what they can't see ([#113](https://github.com/pfrances/mtg-engine/issues/113)).
2. Play the newest Commander precons: the four Star Trek decks are in the catalog, Foundations and Reality Fracture are in progress, and Marvel comes next ([#491](https://github.com/pfrances/mtg-engine/issues/491)).
3. Let a consumer observe game events, for deckbuilding metrics ([#245](https://github.com/pfrances/mtg-engine/issues/245)).

The [open issues](https://github.com/pfrances/mtg-engine/issues) are the full backlog.

## Recent progress

As of 2026-12-30:

- An effect can make an object another color or add one to its colors, in layer 5 (#595).
- A player's view of the game: `Game.ViewOf` hides the cards that player can't see and shows the top card of a library when an effect does, and the simulation's agent decides from its own view (#591, #593).
- Multiverse Reforged, the first Reality Fracture precon, lacks 21 cards (#592, #594, #595).
- One decision loop: `Game.Question` tells what the game waits on and whom it asks (#585), and an action names its ability by an id that stays the same, so it can be kept and performed later (#589). The journal of a game holds what players do as plain values (#579, #581).
- A card's color identity counts every part of the card, its rules text included (#588).
- The Foundations precons are nearly whole: of about 69 different cards each, Wretched Ranks lacks 3, Calling All Angels and Keen Engineering 4, Tramplesaurus Rex 8 and Reign of Dragons 17 (#574, #577, #582, #584, #586).
- An activated ability can cost less for each thing its player controls, and a cost can return permanents to their owners' hands (#586).

## License

The code and documentation written for this project are under the [MIT License](LICENSE). That license grants no right to anything below.

- **Wizards of the Coast's material.** Card names, Oracle text, mana costs and symbols, types and other card characteristics, game terms, and Magic: The Gathering itself belong to Wizards of the Coast, wherever they appear in this repository: in code, comments, tests and data. Their use here follows the [Fan Content Policy](https://company.wizards.com/en/legal/fancontentpolicy), which among other things requires Fan Content to be free. The Comprehensive Rules are not part of this repository; `task rules` downloads them from Wizards.
- **Scryfall data.** `cards/printed_gen.go` and `legality/legalities.json` are generated from [Scryfall](https://scryfall.com)'s card data, and their use is subject to [Scryfall's data guidelines](https://scryfall.com/docs/api). This project is not affiliated with or endorsed by Scryfall.
- **Dependencies.** [go-cmp](https://github.com/google/go-cmp), used by the tests, is downloaded by Go rather than copied here, and is under its own BSD 3-Clause license.
