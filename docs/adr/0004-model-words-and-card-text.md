# 0004. `model` has two layers: the words of the rules, and the card text above them

Status: accepted (#181). The layering is decided and held by a test; whether the card text becomes a package of its own is not decided here.

## Context

`model` is read by two audiences. A consumer of the engine (`sim`, `legality`, a deckbuilding tool) reads ids, zones, steps, colors, types, mana, counters and events. `cards/` writes what a card does, its rules text (207.1, "rules text defining the card's abilities", 113.1a), and `engine` plays it: abilities, effects, filters, durations, and the `View` and `Ctx` the card's functions are given.

"Text" alone is the wrong word for the second: the rules call every characteristic value of an object its text (111.3, 707.2), a name and a type line included. What sets the second layer apart is that it can't be said without a function of the game. This ADR calls it the **card text**.

Measured on `265961f2`, the commit this was built on, then with this step's three changes to `model`:

- 753 exported names. 419 reach neither `View` nor `Ctx` as defined below (273 constants, 111 types, 35 functions); before the three changes, 280.
- The public API shows 32 names of `model`, the consumers write 52, together 66; three of them are card text.
- Of the 16 sealed interfaces of `model`, `Event`, `comparableEvent` (a constraint, which the definition has since put in the card text) and `EnteringControl` are words with all their implementers; the 13 others (`Ability`, `Mod`, `RulesMod`, `Scope`, …) are card text with all of theirs.
- The card text reads 28 unexported names, fields and methods of the words.

## Decision

The definition, which `scripts/model_layers_test.go` computes with go/types and keeps no list for:

- A name is a package-level declaration of `model`. It **reaches** each name it writes: a type through its declaration, its type parameters and its methods, signatures and bodies; a function through its signature and body; a variable or constant through its type, as the checker gives it, and its value.
- A sealed interface, one with an unexported method, and the types of `model` that implement it reach each other: no other package can implement it, so they can't be parted. A constraint, as one that adds `comparable`, isn't one here: no value has it as its type, and another package can declare it.
- The **card text** is every name that reaches `View` or `Ctx`, and every unexported name that the card text names, directly or through such names, and that no word outside them names: no other package can name it, so it goes where its readers are, and names that name each other go together. A **word** is any other name.

A file of `model` holds one layer, which its name says: `X_words.go` declares words, and every other file but a test card text.

The rules the test holds:

1. **A consumer writes words only.** A consumer is a package of the repo other than `model`, `cards` and `engine` and under no `internal` directory: today `sim`, `legality`, `decklist`, the commands, `engine/choices` and `engine/spellcast`. No name of `model` its non-test files write is card text, and this rule has no exception.
2. **The public API shows words only, but for four names.** What the exported declarations of `engine`, `engine/choices` and `engine/spellcast` show, through exported fields, embedded fields, exported methods and the types of the repo's other packages, and what an exported type is declared over, is words, except:
   - `OracleCard`, which `NewCatalog` is given: a catalog is built from the cards' text.
   - `CopiableValues`, which `Catalog.Card` returns.
   - `Cost`, which `Action.Cost` and `TotalCost.Cost` show: a cost is `model.Cost` in the public API (`docs/engine.md`, Packages; 118.1), and it holds filters.
   - `Token`, which the `Permanent.Token` of a `Start` is: a start states a token as what an effect would create, and a token's definition holds its abilities (111.3).

   None has an end planned. An exception that the API no longer shows, or that has become a word, fails the test.
3. **The words type-check without the card text.** With every declaration of the card text taken out of `model`, what is left compiles. This checks the definition against the compiler, and is what a package of the words alone would need.
4. **The card text reads no unexported name, field or method of a word.** With rule 3, this is what lets each layer be written with the other's exported names only. It was added once the 28 names measured above, and `Event.kind`, which `kindsOf` read once it was card text, were settled: 17 are card text by the definition, which takes the unexported names only it names; 4 reads are gone; 6 methods of words that only the card text called are functions of the card text; and two are exported, `Batch.Seen` and `List.HasAny`.
5. **A sealed interface the test can't place fails it**: a generic one, of which there is none.
6. **A file holds the one layer its name says.** A word declared in a file of the card text, and card text declared in an `_words.go` file, fail the test, which names the file the declaration goes to.

A consumer that states a token in a start would write `Token` and its constructors, which the first rule refuses: none does.

Four methods tied words to the card text and belong to the card text from this step on: the rules a keyword changes (on `Keyword`), whether values fit a form (on `Form`), and what a gift gives and the ability a permanent with gift has (on `Gift`). `Gift` stays a word: it is what was promised, which the spell and the permanent keep (702.174k, 607.2i) and a player's choice of an optional cost shows.

## Not decided here

- **The move.** Whether the card text becomes a package above `model` is asked of the user, now that the count of exports it costs is known: two methods. The sealed interfaces of the definition and rules 3 and 4 are what the move needs of the words.
- **The packages under `engine`.** They read the card text as they read `model` today (ADR 0002 is unchanged), and the test holds none of them to the words: `players` names three types of the card text (`ManaTerms`, `ManaRider`, `ManaGrant`).

## Rejected

- **"Reaches `View` or `Ctx` through its declaration" without the sealed interfaces.** `Ability` is `interface{ isAbility() }` and names nothing: `sim` naming `model.Ability`, `engine` returning one, and a method of `Keyword` returning a `[]ScopedRulesMod` with an empty body all passed. It also left `AddKeywords` a word and `Mod` card text, a cut no two packages can hold.
- **A list of the words in the test.** A file every PR adding a name to `model` appends to. So is a count of them: the test reports 419 and gates on none.
- **"A word names no card text" as the gate.** A word is defined as what reaches none, so nothing can break it. The gate is what a consumer reads.
- **`Gift` as card text.** `choices.Choice` shows `OptionalCost`, which holds one: one more exception for a value that is a plain record.
- **`Cost` and `CopiableValues` among the words.** Each holds what reads a `View`.
- **An end written for each exception.** #247 asks for the abilities of an object in a game; it touches neither the catalog nor a cost. `Catalog.Card` could return `Characteristics`, which is all its four readers outside the tests use; no consumer asks for it, and one that shows a card would ask for its Oracle text too.
- **A words-level value of a token's characteristics, its abilities apart.** One definition split in two, and a Treasure still needs the card text.
- **Holding `players` and `turn` to the words.** False of `players` today, and neither is a consumer.
- **The move decided today.** Its cost to a card file, two imports and two vocabularies, is not yet measured against the exports the words would gain.

## Consequences

- A name a consumer reads can't gain a method that reads the game, or one that returns an ability, a modification or a rule: such a read is a function of the card text. The failure names the path, `KeywordSet -> Keyword -> method Attack -> ScopedRulesMod -> …`, as one method turns a dozen names red.
- A type that gains a method taking a `View` takes its sealed interface and every other implementer with it: an event that did would make every event card text.
- The boundary is a property of the code, not of what is printed: `OptionalCost`, `Kicker` and `PartnerAbility` are printed on cards and are words, `Numbers` is a word and `Duration` card text.
- The test does not type-check the card text as a second package, so what only such a check would find passes it, as a type constraint that writes a word's unexported method, or a read of an unexported field of an anonymous struct a word holds. The tool that will move the card text has to compile it over the words, and will hold these.
- What the test doesn't see: a word no consumer reads becomes card text in silence, moving only the count; an exception is a hole, as `Catalog.Card(n).Abilities` reaches abilities with no name written; the test files of a consumer write cards (`sim`'s do) and are not held; a public type defined over one of `model`'s through a type that is unexported or under `internal` loses the name the test reads.
- #247 can't show `model.Ability` on `engine.Object`: it needs a words-level shape of an ability, or a named exception.
