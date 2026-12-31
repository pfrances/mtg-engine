# 0003. A consumer is told the game's events once per act

Status: accepted (#245).

## Context

A deckbuilding consumer measures the turn a commander was first cast, what a player held as they lost, how often a card was drawn or cast. The state after an act can't give them: in 12 seeded Commander games, each of the 36 players who lost had an empty hand after the act, as what they own leaves with them (800.4a), where they held up to 7 cards as they lost.

The engine already has the events: `model.Event`, which the triggered abilities read (603.2) and `engine.Object.Causes` shows, recorded through `world.State.Record` into the batch (`eventbatch.Batch`), about 1,800 to 3,700 a game.

A game that waits for a choice unwinds its act and does again up to 8 acts from a kept copy (`engine/replay.go`), and an act refused with an error is dropped from what is done again.

## Decision

- The stream is `model.Event`, each with the turn it happened in and its batch: `engine.Observed{Turn, Batch, Event}`. No second event type.
- Events of one batch happened at once (603.2c, 704.3); the numbers order the batches of one telling.
- A player's loss (603.10f) is a batch of its own, numbered before the other events of the state-based check that made it, which happen at once with it (704.3).
- `Config.Observer` is told the events of an act once the act is done, if it was not refused and the game does not wait for a choice: `Observe(g *Game, happened []Observed)`. It reads the objects the events name through `g`, as they are once the act is done, not as of each event, or as they last were (608.2h). An act from inside `Observe` returns `ErrWaiting`.
- The events of an action the game reverses are forgotten with what it triggered (734.1). What stands inside an act that is done, such as a Treasure sacrificed for the cost of a declaration of attackers, is told. It is not for a cast or activation made with priority whose payment is stopped after an act that can't be reversed: the driver takes that act as refused (#625).
- The buffer is the driver's, with the chooser and the journal. A clone, the game the journal keeps and the game a check replays observe nothing.
- The batch tells its events as it closes, through one more entry of `eventbatch.Closing`.
- An event recorded in no batch, a player's loss, is told from the mechanic that makes it.
- The observer is the referee's: nothing is hidden from it (400.2).
- The journal holds what goes into a game and the stream what comes out; neither is kept in the other. A replay (#576) given an observer tells the recorded game's events.

## Rejected

- **A second public event type.** It restates the 28 types of `model.Event`.
- **Telling each event as it is recorded.** A redo would tell the events of up to 8 acts again at each of a game's 265 to 351 answers, and a cast refused after its choices would have told events that did not happen.
- **Telling at once, skipping what was told.** It still tells the events of a refused act.
- **A pull after each act.** A replay runs its acts in one call; a missed pull loses events silently.
- **A log of the whole game in the game.** The state it is read against is no longer the event's, and every copy would carry it.
- **A sink in `world.State`.** An eighth field (ADR 0002), of what is no state of the game.

## Consequences

- A consumer sees nothing of an act while the game waits for a choice in it. Telling earlier needs a count of what was told per act, and an answer to the refused act.
- Four ways of playing a seeded game (choices at once, waited for, with clones, unreplayable) tell the same stream, which a test of `sim` holds.
- Without an observer nothing is kept.
- An event the engine does not have yet (a resolution, mana spent) is a new type of `model.Event`, told the same way; one no ability triggers on has no kind.
