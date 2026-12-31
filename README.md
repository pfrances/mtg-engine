# mtg-engine

A rules engine for Magic: The Gathering, written in Go, that simulates games for deckbuilding: Commander and other formats, from 2 players up. Archenemy, Planechase and Two-Headed Giant are out of scope.

mtg-engine is unofficial Fan Content permitted under the Fan Content Policy. Not approved/endorsed by Wizards. Portions of the materials used are property of Wizards of the Coast. ©Wizards of the Coast LLC.

## Simulating decks

Write each deck as a text file, a line `N Card Name` under a `Commander`, `Deck` or `Sideboard` header:

```
Commander
1 Lavinia, Azorius Renegade

Deck
1 Counterspell
18 Island
```

Then, with [Task](https://taskfile.dev), play games between two or more of them:

```
task simulate -- -format commander -games 200 -seed 1 a.txt b.txt c.txt d.txt
```

The report gives each deck's wins and the turns they came on, and for each card how often it was drawn, cast and left in hand. `-json` writes it for a program, and `-h` lists the other flags. The same command plays the same games.

The players are a small agent whose choices are random (`sim`), so the figures compare decks and cards under the same weak play; they don't say how a deck does in people's hands. A deck with a card the engine doesn't have is refused, and a card it plays without some of its text is named in the report.

## License

The code and documentation written for this project are under the [MIT License](LICENSE). That license grants no right to anything below.

- **Wizards of the Coast's material.** Card names, Oracle text, mana costs and symbols, types and other card characteristics, game terms, and Magic: The Gathering itself belong to Wizards of the Coast, wherever they appear in this repository: in code, comments, tests and data. Their use here follows the [Fan Content Policy](https://company.wizards.com/en/legal/fancontentpolicy), which among other things requires Fan Content to be free. The Comprehensive Rules are not part of this repository; `task rules` downloads them from Wizards.
- **Scryfall data.** `cards/printed_gen.go` and `legality/legalities.json` are generated from [Scryfall](https://scryfall.com)'s card data, and their use is subject to [Scryfall's data guidelines](https://scryfall.com/docs/api). This project is not affiliated with or endorsed by Scryfall.
- **Dependencies.** [go-cmp](https://github.com/google/go-cmp), used by the tests, is downloaded by Go rather than copied here, and is under its own BSD 3-Clause license.
