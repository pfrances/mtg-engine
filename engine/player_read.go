package engine

import "mtg-engine/model"

// Player is a player of the game (102.1) as a consumer of the engine reads them, through [Game.Player]. Its values are the game's at the read, not followed afterwards.
// It is the referee's read, as [Game.Object] and the reads of the zones are, the hidden zones included (400.2); [PlayerView] is a player's.
type Player struct {
	ID model.PlayerID
	// Life is their life total (119.1).
	Life int
	// Counters are the counters they have, such as poison counters (122.1, 122.1f).
	Counters model.Counters
	// ManaPool is the unspent mana in their mana pool, by color (106.4).
	ManaPool model.Mana
	// Lost reports whether they have lost the game, so have left it (104.5, 800.4); they are still a player of it, with their other values still read.
	Lost bool
}

// Player returns the player as they are now; ok is false for an ID no player has.
func (g *Game) Player(p model.PlayerID) (pl Player, ok bool) {
	if !g.players.IsPlayer(p) {
		return Player{}, false
	}
	return Player{ID: p, Life: g.players.Life(p), Counters: g.players.Counters(p), ManaPool: g.players.Pool(p), Lost: g.players.HasLeft(p)}, true
}
