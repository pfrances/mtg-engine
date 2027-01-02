# 0005. What the game waits on, and how a player replies

Status: accepted (#722).

## Context

The outside plays a game by reading what it waits on and replying. Three waits are between acts: priority (117.1), the declaration of attackers (508.1) and of blockers (509.1, 802.4). The fourth, a choice, is inside an act that is under way (601.2b-d, 608.2d) and that the rules may still reverse (601.2e).

The public type was `Question`, and `Answer` replied to one kind of the four and named no player. `PassPriority()` named none either, and did nothing, silently, when nobody had priority.

A choice the game's `Chooser` makes at once costs a call. One the game waits on costs the acts done again: in whole Commander games, about 395 allocations and 2.7 ms for each, where an act costs 90 and 0.29 ms.

## Decision

- What the game waits on is a flat value, `Wait{Kind, Player, Choice}`, read by `Game.WaitsOn()` and, for one player, `PlayerView.WaitsOn()`. Besides the `Choice` of a choice, with its options, it carries no legal replies: they are read on demand (`Actions`, `AttackOptions`, `BlockOptions`). Whether it waits at all is its own read, `Waits()`: `WaitsOn` returns the zero `Wait`, of no kind, once the game is over (104.1).
- Each kind keeps its own reply, a method that names the player: `Perform` and the methods that give its choices at once, `PassPriority(p)`, `DeclareAttackers`, `DeclareBlockers`, `Choose(p, chosen)`. `Concede(p)` needs no wait of the player's own, and is refused while an act is under way until #445.
- Every act of a player names the player, the pass included, so that a game written down (#576) stops at the act that diverged. The two acts that start a game are no player's.
- Each kind has one refusal for "the game does not wait on this from you", whether it waits on nobody or on another: `ErrNoPriority`, a land played included, `ErrCantDeclareNow` and `ErrNoChoice`. `ErrGameOver`, `ErrUnknownPlayer` and `ErrLeftGame` tell of the game or the player first. An act begun while one is under way returns `ErrActUnderWay` whatever player it names, or `ErrGameOver` once the game is over (104.1). `Choose` returns none of the four: it returns `ErrNoChoice` to anyone the game waits on for no choice.
- A choice has one protocol with two speeds: the game asks its `Chooser`, and waits on what the `Chooser` declines. A game that can't wait, being unreplayable or over, makes the choice as `DefaultChooser` would.
- The error of `Choose` can be the refusal of the whole act under way, whose player may be another than the one who chose.

## Rejected

- **A second result, a kind for nothing, or an iterator, to say the game is over.** The first is `IsOver` again and half its callers discard it; the second is a fifth case in every switch; the third leaves the single read to exist beside it.
- **One method taking an act value.** About 2,000 test call sites would get longer. The reply to a choice is no act of the journal, so it would be the one value of the type that is not one. A relay of several clients is a five-case switch, and nothing asks for one yet.
- **A wait that carries its legal replies.** Listing the actions walks the rules in force and every card, and what the game waits on is read at every step passed.
- **A declaration as a choice among the options.** A declaration is legal as a whole (508.1d, 508.1h, 702.111b), and its refusals say why.
- **No `Chooser`, every choice waited on.** Twice the time of every game.
- **No wait, every choice made by the `Chooser`.** A clone made during a choice could not go on, so a search could not branch on one.
- **The act parked in a coroutine while the game waits.** A parked stack is not cloned, so the journal stays, and every game left waiting would have to be closed.
- **A sentinel for the wrong player, or one the three would wrap.** No caller tells them apart, and the cure is the same: read what the game waits on again.

## Consequences

- A consumer's loop runs while the game `Waits` and, until #723, has no `Fault`; it reads `WaitsOn`, switches on the kind and replies. After it, `Fault` and `IsOver` say why it stopped. A refusal tells it that it was wrong about the state of the game.
- A pass with nobody to pass returns an error, which a test fails on.
- A consumer that waits on choices pays for the acts done again. One that only plays games out installs a `Chooser`, and `Config.Unreplayable` if it never waits.
- Some refusals name, or tell of, a card the player doesn't see (400.2, 402.3). Until #741, a server that relays a game must not forward errors to its players.
- A reply sent twice can apply to the same player's next wait of the same kind. The engine counts no waits: a relay numbers the ones it serves.
- A server or an interface with several clients may come one day. The record of #576 is then to serve as the message a client sends.
