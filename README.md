# mtg-engine

A rules engine for Magic: The Gathering, written in Go, that simulates games for deckbuilding: Commander and other formats, from 2 players up. Archenemy, Planechase and Two-Headed Giant are out of scope.

mtg-engine is unofficial Fan Content permitted under the Fan Content Policy. Not approved/endorsed by Wizards. Portions of the materials used are property of Wizards of the Coast. ©Wizards of the Coast LLC.

## Roadmap

1. Redesign the engine's public API: reads are snapshots now, its public types come next ([#265](https://github.com/pfrances/mtg-engine/issues/265)).
2. Play the newest Commander precons: the four Star Trek decks are in the catalog, so Foundations and Reality Fracture come next, then Marvel ([#491](https://github.com/pfrances/mtg-engine/issues/491)).
3. Let a consumer observe game events, for deckbuilding metrics ([#245](https://github.com/pfrances/mtg-engine/issues/245)).

The [open issues](https://github.com/pfrances/mtg-engine/issues) are the full backlog.

## Recent progress

As of 2026-12-30:

- Players and objects are read as one snapshot each, and `Game` goes from 70 to 49 exported methods (#551, #552).
- 47 cards of the Tramplesaurus Rex precon are in the catalog (#549, #550).
- Permanents connive and attackers get exalted, for the precon cards that connive or investigate (#547).
- A player may become the monarch, and Palace Jailer and other precon cards read it (#544).
- Reality Shift manifests, and a manifested creature card can be turned face up (#541).

## License

The code and documentation written for this project are under the [MIT License](LICENSE). That license grants no right to anything below.

- **Wizards of the Coast's material.** Card names, Oracle text, mana costs and symbols, types and other card characteristics, game terms, and Magic: The Gathering itself belong to Wizards of the Coast, wherever they appear in this repository: in code, comments, tests and data. Their use here follows the [Fan Content Policy](https://company.wizards.com/en/legal/fancontentpolicy), which among other things requires Fan Content to be free. The Comprehensive Rules are not part of this repository; `task rules` downloads them from Wizards.
- **Scryfall data.** `cards/printed_gen.go` and `legality/legalities.json` are generated from [Scryfall](https://scryfall.com)'s card data, and their use is subject to [Scryfall's data guidelines](https://scryfall.com/docs/api). This project is not affiliated with or endorsed by Scryfall.
- **Dependencies.** [go-cmp](https://github.com/google/go-cmp), used by the tests, is downloaded by Go rather than copied here, and is under its own BSD 3-Clause license.
