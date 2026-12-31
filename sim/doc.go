// Package sim plays whole games of Magic through package engine's public API, as a simulator that judges decks does (#106): a small agent plays every player,
// deciding from what that player may see ([engine.PlayerView]), its choices random but those of its seed, so that a game played again with the same seed
// is the same game, and clones of the game can be played ahead of it. A [Series] plays a number of them between decks and reports each deck's wins and cards,
// which a [Tally] counts in each game (#608).
package sim
