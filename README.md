# mtg-engine

A rules engine for Magic: The Gathering, written in Go, that simulates games for deckbuilding: Commander and other formats, from 2 players up. Archenemy, Planechase and Two-Headed Giant are out of scope.

mtg-engine is unofficial Fan Content permitted under the Fan Content Policy. Not approved/endorsed by Wizards. Portions of the materials used are property of Wizards of the Coast. ©Wizards of the Coast LLC.

## Roadmap

1. Give the engine one decision loop, then hide from each player what they can't see ([#112](https://github.com/pfrances/mtg-engine/issues/112), [#113](https://github.com/pfrances/mtg-engine/issues/113)).
2. Play the newest Commander precons: the four Star Trek decks are in the catalog, so Foundations is in progress and Reality Fracture comes next, then Marvel ([#491](https://github.com/pfrances/mtg-engine/issues/491)).
3. Let a consumer observe game events, for deckbuilding metrics ([#245](https://github.com/pfrances/mtg-engine/issues/245)).

The [open issues](https://github.com/pfrances/mtg-engine/issues) are the full backlog.

## Recent progress

As of 2026-12-30:

- 21 cards of the Calling All Angels precon are in the catalog (#566).
- The public API is redesigned: attacks, choices, decks and triggered abilities have public types, and a cost is one type everywhere (#559, #563).
- Abilities granted by a static ability are worked out only where they reach, and 2 more cards of the Wretched Ranks precon are in the catalog (#560).
- 52 cards of the Wretched Ranks precon are in the catalog (#555, #556).
- Cards in graveyards whose values read one another no longer overflow the stack (#557).

## License

The code and documentation written for this project are under the [MIT License](LICENSE). That license grants no right to anything below.

- **Wizards of the Coast's material.** Card names, Oracle text, mana costs and symbols, types and other card characteristics, game terms, and Magic: The Gathering itself belong to Wizards of the Coast, wherever they appear in this repository: in code, comments, tests and data. Their use here follows the [Fan Content Policy](https://company.wizards.com/en/legal/fancontentpolicy), which among other things requires Fan Content to be free. The Comprehensive Rules are not part of this repository; `task rules` downloads them from Wizards.
- **Scryfall data.** `cards/printed_gen.go` and `legality/legalities.json` are generated from [Scryfall](https://scryfall.com)'s card data, and their use is subject to [Scryfall's data guidelines](https://scryfall.com/docs/api). This project is not affiliated with or endorsed by Scryfall.
- **Dependencies.** [go-cmp](https://github.com/google/go-cmp), used by the tests, is downloaded by Go rather than copied here, and is under its own BSD 3-Clause license.
