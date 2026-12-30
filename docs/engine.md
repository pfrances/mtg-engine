# Changing the engine

## Three slots

A mechanic lives in one of three slots; generic code (`objects.Object`, `objects.ZoneChange`, function parameters, cache keys) stays the same for every mechanic.

- **The object state** (`layers.ObjectState`): what the layers need, which is zone, visible face or form, controller, and what casting made it. Characteristics are always computed by `characteristicsIn(id, state)`, for the real object or for one "as it would exist" (601.3e, 614.12). Tapped status, counters and attachments are fields of `objects.Object`, outside the state.
- **The cast record**: the choices made when casting. The permanent keeps only what was paid (400.7d, 107.3m).
- **The card's data**: carries the mechanic itself. For example, bestow is `model.Bestow`, the alternative cost whose `Becomes` makes the spell an Aura.

Goad (701.15) is a rule in force (`model.Goaded`), of a static ability or of the continuous effect a resolution creates, so how long it lasts is how long that effect does. A permanent is goaded while such a rule covers it, and combat adds its requirements to attack once for each player whose rules do (701.15c, 701.15d). The monarch (726) is a designation a player holds, kept by `monarch.Monarch` with the triggered abilities that come with it and have no source (726.2) and when an opponent last became it, which returns what was exiled until then (610.3); the initiative (727) is to come (#110).

Phasing (702.26) is a status of `objects.Object`, but a phased-out permanent's zone is `objects.ZonePhasedOut`, and it is out of `objects.Table.Battlefield`: every reader of the battlefield, of its list or of an object's zone, leaves it out without a check of its own (702.26b). Only the rules that mention phased-out permanents, the game's state (clone, fingerprint), the layers, as its characteristics are still a permanent's (702.26d, 208.3), and the referee's read (`Game.Object`) name it.

## Rules

- **Each part says what it means.** A constructor uses the parts it receives as they are; a part that needs different behavior carries it itself.
- **Rule effects are effects.** A permission created by a resolution, such as warp (702.185b) or an Adventure (716.3d), is an effect that the resolution creates, like any other effect.
- **One path per rule.** Whether a cost can be paid, whether a permanent is destroyed: each such decision has one code path, because two paths drift apart.
- **Structure before speed.** Module boundaries, cohesion and the size of types and packages weigh above allocations: clean code performs, and an optimization waits for a whole-game measurement that shows the need. A field or method lands on `Game` only when it is the game's own state or act; any other concern is its own type in its own file, owning its state, which `Game` holds as one field, or, once in its own package and keeping no state, that package's functions (a free function taking `*Game` still reaches every field). Code that needs no engine internals lives outside `engine/`.
- **A mechanic has its own API.** In `engine` it is a type, which `Game` holds in an unexported field, a type with no field if it keeps no state. In its own package under `engine/internal/`, a mechanic that keeps state is an exported type `Game` holds in a field (`combat combat.Combat`), whose methods stay methods, those that read none of its state included; one that keeps none is the package's exported functions, called as `pkg.Op(port, …)`, as the package already names it. A method or function takes what it needs from outside the mechanic's state as parameters: a value the caller holds (`InAPNAPOrder(active)`), or, to ask the game or act on it, an interface the mechanic declares, as its first parameter, named for what is asked (`lifeRules`). Every interface a mechanic declares has at most 9 entries, a method or an embedded interface (`interfacebloat`, `.golangci.yml`); a method using more takes one interface nesting them. The game implements a mechanic's interfaces through one port, `type xPort Game` in its own file (`engine/x_port.go`), passed to that mechanic alone, whose methods each make one call (a closure around one call, the conversion of its result, or the conversion to a port it passes on, included) or one read of the game's own state, with no branch, loop or write: a rule belongs to a mechanic. A port grows with what its mechanic reaches of the game; a port that seems too large asks whether its mechanic is one mechanic. The fingerprint's writer has a port of the same kind, `mechanicWriter`, which every mechanic with state writes through. A mechanic never takes or holds `*Game`. One with state also copies it for a clone (`CopyInto`, needed only for state that holds memory, as `*c = *g` copies the rest) and writes it for the fingerprint in an interface it declares, so the clone test and the fingerprint tests walk its fields too.
- **A mechanic moves out of `Game` in three steps: expand, switch, contract.** Expand adds the new code beside the old, both on the same state: the state's field takes the mechanic's type, a mechanic without state is a field of its own at once, or the mechanic is embedded in `Game` until the switch. An embedded mechanic keeps its methods unexported until the switch names its field, as exported ones would join `Game`'s public API. An equality test calls the old and the new code on each state of a corpus (`mustCompare`, on `mustCorpus`). Switch moves every caller to the new code, and its PR shows that a test runs each call site it switches and catches it switched wrongly. A golden test of the corpus' games (`engine/testdata/corpus-golden.txt`) catches some of those, not all. Contract deletes the old code and the equality test; the corpus, its golden test and `TestCorpusClonesPlayOnAlike` stay. Code no game can reach is deleted; code only the catalog leaves unreached is correct by the rules, stays, and is named in the PR body. A `dupl` report on the two copies gets an exception, which the contract removes. The three steps may be one PR when the mechanic is small, the expand a commit of its own: what it adds for the comparison alone (the equality test, a `dupl` exception) is the one thing a later commit of the branch deletes. The mechanic then moves to its own package under `engine/internal/`, a move that changes no behavior (Moving a mechanic to its package, below). Two mechanics that need each other's code are one mechanic, shown from the rules, and move as one package; otherwise each call between them goes through the port. The paying of costs and the activation of mana abilities are one mechanic, the package `paying`, as each calls the other (601.2g-h, 605.3). So are what may be cast (601.3) and the casting of it (601.2), the package `casting`: they call each other and share what a call reads of a card once.
- **An optimization ships with its measurement.** A cache or fast path is a change whose purpose is speed: it says, from a profile, what it targets, and ships with the whole-game measurement of `scripts/bench.sh` that justifies it, a gain worth the code it adds. It also ships with its comparison to the full computation, which `Checks.RecomputeEvery` samples (`engine/checks.go`).

## Packages

`engine` is the public API, with `engine/spellcast` and `engine/choices` beside it. `internal/cardtext` compiles a card's rules text, as `model` writes it, into what the engine plays: a card's faces and their abilities, and a continuous effect's modifications by layer. It imports only `model`, and only `engine` and the packages under it import it (depguard, `.golangci.yml`). Nothing it returns is modified once made, so every copy of a card and every clone of a game share it. A cost (118.1) is `model.Cost`, as a card writes it, in the engine and in its public API. `Game`'s reads are the referee's; `PlayerView` (`player_view.go`) is what one player may see of them, which a `Chooser` is given of whom it chooses for, and the one place that decides who sees a card in a hidden zone (400.2) or under a face-down object: it asks `knowing.Knowledge`, which keeps the cards each player looked at, was shown or saw go to a hidden zone, and forgets one they can't follow.

`engine/spellcast` is public and holds types alone, those the public API shows about casting a spell (601.2, 601.3) and what a player announces as they cast one or activate an ability (602.2b); `engine` and the packages under it name them directly, with no alias in `engine`. It imports neither `engine` nor a mechanic (depguard), and a type about casting that the API shows and a moved mechanic names goes there, never behind a new alias.

`engine/choices` is public and holds types alone, those of a choice a player makes while the game does something (608.2d) and of what can be chosen as a spell or ability is put on the stack (601.2b-d); `engine` and the packages under it name them directly. It imports only `model`. What reads or builds one of them without the game stays in `engine/internal/choosing`.

`engine/internal/` holds the mechanics moved out of `engine`, a package each. Each imports `model` and what its line below names, so never `engine` or another mechanic (a depguard rule per package), and only `engine` and the packages under it can import them. `engine` re-exports the errors, and makes no alias for a type its public API shows. A type the API shows that one mechanic also names, such as a deck, `engine` defines: the mechanic declares a twin whose doc points to it, and `engine` converts between the two where it passes it in, as `NewGame` does, or out. A mechanic declares what it asks as unexported interfaces with exported methods (exported when a method of its port returns one, as `targeting.Sight`), which its one port in `engine` implements.

- `activating` (113.6, 116.2a, 116.2b, 116.2f, 305, 602, 606.3, 608.2g, 701.40b, 702.62a): activates non-mana abilities, plays lands, as a resolving spell or ability has a player do too (305.3), turns a manifested permanent face up, and suspends cards; imports `internal/cardtext`, `choices`, `layers`, `objects`, `payment`, `pricing`, `rules`, `spellcast`; `engine` re-exports its errors.
- `attaching` (301.5, 303.4, 701.3, 702.16c-d, 702.103): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `objects`, `replacement`.
- `casting` (116.2a, 305.1, 601, 608.2g, 712.9): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `objects`, `payment`, `pricing`, `replacement`, `rules`, `spellcast`; `engine` re-exports its errors.
- `combat` (506-511): imports `choices`, `choosing`, `rules`; `engine` re-exports its errors.
- `continuous` (402.2, 611.2, 613.10, 615.7): imports `internal/cardtext`, `choosing`, `layers`, `replacement`, `rules`.
- `counters` (122, 701.34): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `replacement`, `rules`.
- `damage` (120, 615): imports `layers`, `replacement`, `rules`.
- `discarding` (514.1, 701.9): imports `choices`, `choosing`, `layers`, `objects`.
- `doublefaced` (701.27, 712): imports `internal/cardtext`, `layers`.
- `ending` (104): imports `model` alone.
- `eventbatch` (603.2, 603.8, 611.2b, 701.3d, 704.3): imports `objects`, `replacement`.
- `knowing` (400.2, 401.4, 401.5, 406.3, 701.20, 701.24a, 708.9): imports `model` alone.
- `leaving` (603.10a, 603.10f, 800.4a, 800.4c): imports `layers`, `objects`.
- `libraries` (121, 401.4, 401.7, 614.11, 701.20, 701.23-24): imports `choices`, `choosing`, `layers`, `objects`, `replacement`.
- `monarch` (726): imports `internal/cardtext`.
- `opening` (103): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `objects`; `engine` re-exports `ErrUnknownCard`.
- `paying` (106, 118, 601.2g-h, 605): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `payment`, `rules`; `engine` re-exports its errors.
- `permanents` (110.2, 122.1d, 302.6, 502.3, 608.2h, 608.2i, 611.3c, 701.8, 701.21, 701.26, 701.43): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `objects`, `rules`.
- `phasing` (502.1, 702.26): imports `objects`.
- `players` (102, 104.2a, 104.2b, 104.4a, 104.4c, 119): imports `model` alone.
- `resolving` (405.5, 603.2h, 603.4, 608, 701.6a, 702.88, 702.103e, 702.185a, 716.3): imports `layers`, `objects`, `rules`.
- `sagas` (505.4, 715.3c): imports `internal/cardtext`, `layers`.
- `statebased` (104.2a, 104.4a, 117.5, 704, 903.9a): imports `internal/cardtext`, `choices`, `choosing`, `layers`, `objects`.
- `targeting` (115, 601.2b-d, 603.3c-d, 702.11, 702.16b, 702.18, 707.10c): imports `choices`, `choosing`, `layers`, `objects`; `engine` re-exports its errors.
- `triggering` (603): imports `internal/cardtext`, `choices`, `layers`, `objects`, `rules`.
- `turn` (117, 500-514, 725.2): imports `model` alone.
- `zonechange` (111, 114, 400.7, 608.2h, 610.3, 707.10, 707.12): imports `internal/cardtext`, `layers`, `objects`, `replacement`.

`engine/internal/layers` is shared, the lowest of the shared packages: it computes the characteristics and controller of the game's objects in layers (613), keeps the order of timestamps they apply in (613.7) and counts the changes to what it reads, by which the game tells whether something is left to settle, in a type `Game` holds in a field. A change of a fact that moves often, such as a life total (`layers.Fact`), is counted only once a static ability has read it, so its writer tells them with `ChangedIfRead`, and the view notes the read. The mechanics name what it computes, an object's state, characteristics and rows, and the other shared packages import it. It imports only `model` and `internal/cardtext`, whose abilities an object has.

`engine/internal/rules` is no mechanic: it holds what a rule of the game in force is (613.11), which several mechanics apply, so each names it: who holds it, the objects it is about and what it says. It collects the continuous effects in force that affect the rules from the game's permanents, emblems and effects, and tells the rules of one kind among them, as it tells how a player may spend mana by those about it (609.4b). It imports only `model`, `internal/cardtext` and `layers`, whose timestamp order a rule has. The errors that several mechanics return, which can't import each other, are there too: `ErrNoSuchPermanent`, `ErrNoPriority`, `ErrCantActivate` and `ErrIllegalX`.

`engine/internal/replacement` is shared too: the replacement of an event that would happen (614-616), which zone changes, counters, damage, life gain and loss, draws and a turn's steps each ask. It holds the replacement effects in force, what collects them from the game's permanents, emblems and effects, the battlefield and graveyards before an event (614.4, 614.12a), the copiable values a permanent entering as a copy acquires (614.1c, 707.5) and the one process that applies them in the order of 616.1, which has a player choose which damage their shield prevents as it applies (615.7). It imports only `model`, `internal/cardtext`, `layers`, `choices` and `choosing`.

`engine/internal/objects` is shared too: what is in the game and where (400.1), the cards, the objects with their status, marks and cast records, the lists of the zones, what the objects' abilities limited to once each turn have done in it, what the cards' abilities can trigger on in each zone (113.6), the zone change to make, which the zone changes and what builds moves name, and a permanent with the player who controlled it, which the permanents tell the batch and leaving. Its `Table` puts an object into a list, takes one out and writes what an object has besides its characteristics, and an `Object` is read through its getters; it applies no rule of its own, and copies and writes itself for a clone and the fingerprint. It imports only `model`, `internal/cardtext`, `layers` and `replacement`.

`engine/internal/choosing` is no mechanic: it holds what reads or builds a choice of `engine/choices` without the game, such as which answers the choice itself allows. It imports only `model` and `choices`.

`engine/internal/payment` is no mechanic: it holds a cost as its controller pays it (601.2h, 602.2b), which casting and activation build, and the paying of costs checks and pays, and the stage a refusal to pay it is at, which casting and activation report alike (107.3, 601.2g-h). It imports only `model`, `choices`, whose options name the counters to remove, `rules`, whose error a value of X is refused with, and `spellcast`.

`engine/internal/pricing` is no mechanic: it holds what casting and activation work out of a cost alike, the cost changes in force and how they apply to it (601.2f, 613.11), and the values of X that may be announced and paid (107.3, 601.2b, 601.3a). It imports only `model`.

`sim` plays whole games through `engine`'s public API alone, by a seeded agent: the daily simulation and `BenchmarkGame` are its tests. The engine's tests don't import it (depguard), so they don't depend on a consumer of the engine.

`internal/testcards` holds the fixture cards of the tests (`docs/testing.md`, Fixtures). It imports only `model`, and only tests import it (depguard).

## Moving a mechanic to its package

A move is one commit, "The <mechanic> is a package of its own, `engine/internal/<pkg>` (rules)", as combat's was, after one commit for each type or helper it moves below the mechanics. Its designer meets, and its reviewers check, each of these.

The behavior:

1. `task check` passes, `engine/testdata/corpus-golden.txt` is unchanged, and the tests change only in the calls they make, apart from the tests the next sentence rewrites; the `fingerprinted` table's field lists change by exactly the deleted field or the moved type's name. A test in `engine` that calls a method no production code outside the mechanic calls is rewritten to reach it through the game, with real cards (`docs/testing.md`); the method stays unexported in its package, and the PR body names the test.
2. A port method's body changes only in its callee's qualification and case (`g.x.op((*xPort)(g), …)` becomes `pkg.Op((*xPort)(g), …)`), or is deleted (criterion 13); its callee stays the same.

The package:

3. One package holds the mechanic's code and roles, with a `// Package <pkg>` comment citing its rules, as combat's does.
4. Its name resists shadowing by a local (`docs/go-style-guide/naming.md`, Package names); the PR body gives the reason for a name that differs from the mechanic's.
5. It imports `model`, `internal/cardtext` and the shared packages (`layers`, `rules`, `choosing`, `replacement`, `objects`, `payment`, `pricing`), `engine/spellcast` and `engine/choices` as it needs. The same commit adds its depguard rule to `.golangci.yml` and its line to Packages above.
6. A type named in a role, the public API or another mechanic stays in the one package that alone names it, or moves below the mechanics: into a shared package, keeping its fields unexported, built by its one constructor and read through getters (`payment.Payment`, built by `payment.Of`, with `LifeSymbols()`), or into `model` when it is a word of the rules and keeps no state (`model.Format`), where the methods `engine` calls are exported and so join its public API; a type the public API shows goes in a public package of types (`spellcast.Error`), with no new alias in `engine`. A helper function or constant another package also uses moves below, or stays in one package and the other reaches it through its port. A mechanic's sentinel error is declared once and re-exported by `engine` (`var ErrX = pkg.ErrX`), as combat's are; one of a public package of types is named there.
7. A mechanic with state is an exported type held in a `Game` field, with `CopyInto` if its state holds memory, writing its fingerprint through an interface it declares. A mechanic without state is the package's exported functions; its `Game` field and the field's comment go.
8. Each exported identifier has a production caller in `engine`, and each decision the rules name, such as whether a player pays mana as a spell resolves (`MayPayMana`), is one exported function of its mechanic, named without its package's name (`docs/go-style-guide/naming.md`, Don't restate the package name): `opening.DrawHands`.

The roles:

9. Each interface the package declares has at most 9 entries, a method or an embedded interface.
10. A role drops the mechanic prefix it carried in `engine` (`countersObjects` becomes `objects`), keeping it where the shorter name would clash with an import in any file of the package or with another merged role's name.
11. The moved files' `//nolint:iface` comments go, and `task lint` passes: an `identical` report in the package is one role written twice, merged into one; a `nolintlint` report in `engine` is a comment whose last partner moved, deleted in the same commit.

The port:

12. One port in its own file, passed to this package alone, as the conversion `(*payingPort)(g)` at each call site, on `Game` and on another port alike; the mechanic's own port passes itself, `g`.
13. Each port method is one a role of the package declares, and makes one call (a closure around one call, the conversion of its result, or the conversion to a port it passes on, included) or one read of the game's own state, with no branch, loop or write; a method no role declares is deleted. A grep of each method name in the package's roles is the first pass; the reviewer confirms each name it reports.
14. Port methods with the same name and signature have the same body on every port, except the clashes `portClashes` declares, each with its reason (`scripts/ports_test.go`). `TestPortsAgree` checks it.
15. The PR body gives `Game`'s field and method counts and the port's method count, before and after.

## Benchmark

`scripts/bench.sh origin/main HEAD` plays `BenchmarkGame` (`sim/bench_test.go`), whole simulated games, on both sides and prints a verdict per variant. It runs for a change whose purpose is speed.

`task bench-stat` plays the same run in this checkout and compares it to the baseline, `sim/bench-baseline.txt`, with `benchstat`; paste its table in the PR. `task bench-baseline` refreshes the baseline, and the commit that says "the numbers restart" is the one that does. Neither is a CI gate: whole games are too slow and noisy, and ns/op differs between machines, so read allocs/op and the games, and rerun the baseline's commit for time. A baseline from another CPU gives meaningless sec/op deltas, and `-count 3` is too few runs for `benchstat` to print a significance.

The weekly benchmark on main (`.github/workflows/simulation.yml`) watches the trend: it opens an issue when allocations rise past the gate of `scripts/bench.sh` from one week to the next, and each run's numbers are the next week's base, so a rise is reported once. A creep under 1% a week passes it, and so does a week whose merges changed the games.
