# 0002. The shared state is a type below the mechanics

Status: accepted. A prototype on `permanents` and `zonechange` passed its limits, so the other mechanics follow, a PR for each group of them (#613).

## Context

`Game` was split into mechanics under `engine/internal/`, each seeing the game through interfaces that `engine` implements on one port per mechanic. Measured at `4bc22987`: 30 port files, 764 forwarding methods for 420 names, 466 interfaces. About 530 of the forwarders are one read or write of state that already lives in a lower package (`objects`, `layers`, `players`, `turn`, the batch) or a read derived from it; 187 names are calls into another mechanic, the driver or the cards. The shared state had no type of its own, so each mechanic restated it as interfaces and each port as methods, and a read of the table looked like a call upward.

## Decision

- `engine/internal/world` holds `State`: the table of objects, the players, the turn, the layers, the batch, the store of continuous effects and the checks. A field enters it only if it is state no mechanic owns, or a package below must read it to compute a derived read; that several mechanics read something is no reason. An eighth field needs a new decision. `CanActAtSorcerySpeed` (117.1a, 307.1) is one of its derived reads, as casting, activating and the special actions ask it and it reads the turn and the stack alone. The derived reads count reads only, the methods a mechanic calls that answer from more than one use of the state, under 10: 8 today, `Record` and `End` being writes.
- `turn.Turn` is state alone. What acts on it is above `world`, in two mechanics that keep nothing: `priority`, who has priority and what follows once all pass, and `turnbased`, what the game does by itself as a step begins or ends (703). A package whose state `State` holds makes no call upward unless a package below `world` needs it to (`eventbatch`, `replacement`, `continuous`).
- A package below `world` never imports it: it takes its reads as an interface `*world.State` satisfies, and what it calls upward as an exported interface of its own: `eventbatch.Closing`, `replacement.Asks` and `continuous.Asks`.
- A mechanic takes `*world.State` for the shared state, and declares one exported `Asks` for what it calls in other mechanics, in state `Game` holds, or of the driver. `permanents` and `zonechange` were the first. A function that takes no `Asks` asks no other mechanic to act.
- `engine` implements every `Asks` on one type, `asks`, each method once. A mechanic never takes `*Game`.
- `State` keeps one port up to the cards, of two methods (`View`, `ViewOfTable`), which `engine` binds and `Clone` rebinds; `CopyInto` leaves it out.
- `TestOneWriterPerMutator` (`scripts/`) holds each mutator of the objects, the players and the turn to one writing package, its exceptions listed with their rule (603.2: a tap that skips the permanents records no event).
- `TestSplitNumbers` (`scripts/`) stops the move at three limits: a field more in `State`, a tenth derived read, and a mechanic calling more than 20 methods of its `Asks`. The limit of 20 calls is a trigger: a mechanic over it is split where the rules give a seam (116 from activating, into `special`); one the rules make one mechanic is listed in `TestSplitNumbers` with its count and rules (`paying`, 24). It also fails on a method of `asks` that is a bare read or write of `State`, which whoever asks does itself: so the batch reads how many changes there were from the state, and `eventbatch.Closing` asks 12 things of the 13 it did.

## Order

A package below the mechanics that they all ask moves first, then the mechanics, then the ports' checks go with the last port; a mechanic that keeps a port meanwhile reads the shared state through it.

## Rejected

- **One port for all mechanics.** Removes the repeats, keeps the 466 interfaces.
- **Narrow read interfaces that the shared type satisfies.** Needs 234 read methods on it; without the concrete parameter the choice is the ports as they were.
- **The closing stored in the shared type.** Hides the one call that reaches every mechanic.
- **A pair of state and cards passed in place of the stored port.** The stored one costs nothing measured and a missing rebinding fails the corpus' clone test.
- **Fake ports to test a mechanic alone.** Rules are tested through the public API with real cards (`docs/testing.md`).
- **A limit of 25.** No rule gives the number, and it would have hidden the seam of 116.
- **Reads moved below `world` to lower a count.** `Controls`, `Puttable` and the like take the state, so they would become methods of `State` or the read interfaces rejected above.
- **The turn's machine below `world`, asked with an `Asks` of 20.** It would need what it reads and writes of the players, the objects, the layers and the batch as an interface or more parameters, which is its port under another name.
- **Priority apart from the steps.** The mechanic holding the steps would call more than 20 methods, and 514.3a, one algorithm over both, would be cut across an ask in its middle.

Open: direct calls between mechanics are step 11 of #613, outside this move.

## Consequences

- The compiler no longer lists which parts of the shared state a mechanic reads or writes; each mechanic's calls outward are one interface.
- `asks` will be a twin of `Game` of about 190 methods once the other mechanics follow, each a call between mechanics.
- `Game`'s own methods, the free functions taking `*Game`, and the reach of the settling do not change: this removes forwarding and prepares the next cuts, it does not make them.
- `TestPortsAgree`, `portClashes` and the port rule of "Rules" in `docs/engine.md` will go with the last port.
