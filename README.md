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

- The journal of a game holds what players do as plain values, and casting with priority or during a resolution asks for a spell's choices in one place: the first two steps towards one decision loop (#579, #581).
- 22 cards of the Reign of Dragons precon are in the catalog (#582), and 43 of Keen Engineering's (#574, #577).
- A triggered ability can be limited to once each turn, in the wordings of Exemplar of Light, Vanguard Seraph and Nykthos Paragon (#578).
- A static ability can read a life total, a hand, the spells cast this turn, the step or where a commander is, and applies as soon as that changes (#572).
- A spell cast as another resolves has its caster choose X for its additional or alternative cost (#571), and an alternative cost can have every part a cost has, as Fireblast's and Sephara's do (#568).

## License

The code and documentation written for this project are under the [MIT License](LICENSE). That license grants no right to anything below.

- **Wizards of the Coast's material.** Card names, Oracle text, mana costs and symbols, types and other card characteristics, game terms, and Magic: The Gathering itself belong to Wizards of the Coast, wherever they appear in this repository: in code, comments, tests and data. Their use here follows the [Fan Content Policy](https://company.wizards.com/en/legal/fancontentpolicy), which among other things requires Fan Content to be free. The Comprehensive Rules are not part of this repository; `task rules` downloads them from Wizards.
- **Scryfall data.** `cards/printed_gen.go` and `legality/legalities.json` are generated from [Scryfall](https://scryfall.com)'s card data, and their use is subject to [Scryfall's data guidelines](https://scryfall.com/docs/api). This project is not affiliated with or endorsed by Scryfall.
- **Dependencies.** [go-cmp](https://github.com/google/go-cmp), used by the tests, is downloaded by Go rather than copied here, and is under its own BSD 3-Clause license.
