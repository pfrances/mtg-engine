# mtg-engine

A rules engine for Magic: The Gathering, written in Go, that simulates games for deckbuilding: Commander and other formats, from 2 players up. Archenemy, Planechase and Two-Headed Giant are out of scope.

mtg-engine is unofficial Fan Content permitted under the Fan Content Policy. Not approved/endorsed by Wizards. Portions of the materials used are property of Wizards of the Coast. ©Wizards of the Coast LLC.

## License

The code and documentation written for this project are under the [MIT License](LICENSE). That license grants no right to anything below.

- **Wizards of the Coast's material.** Card names, Oracle text, mana costs and symbols, types and other card characteristics, game terms, and Magic: The Gathering itself belong to Wizards of the Coast, wherever they appear in this repository: in code, comments, tests and data. Their use here follows the [Fan Content Policy](https://company.wizards.com/en/legal/fancontentpolicy), which among other things requires Fan Content to be free. The Comprehensive Rules are not part of this repository; `task rules` downloads them from Wizards.
- **Scryfall data.** `cards/printed_gen.go` and `legality/legalities.json` are generated from [Scryfall](https://scryfall.com)'s card data, and their use is subject to [Scryfall's data guidelines](https://scryfall.com/docs/api). This project is not affiliated with or endorsed by Scryfall.
- **Dependencies.** [go-cmp](https://github.com/google/go-cmp), used by the tests, is downloaded by Go rather than copied here, and is under its own BSD 3-Clause license.
