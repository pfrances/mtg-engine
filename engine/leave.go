package engine

import "slices"

// leave has player p leave the game (800.4), as soon as they lose it (104.3). Following 800.4a:
//   - every object they own leaves the game with them, wherever it is, even a permanent another player controls;
//   - then every object on the stack they control that isn't a card, an ability, ceases to exist;
//   - then every object they still control is exiled: the permanents they control but don't own.
//
// A permanent that leaves the battlefield leaves combat too (506.4).
// The engine has no control-changing effects to end (800.4a), and no player can cast a card they don't own yet, so every spell's controller is its owner.
func (g *Game) leave(p PlayerID) {
	pl := &g.players[p]
	pl.lost = true
	g.layersChanged() // a view of another player's no longer counts them among its opponents

	for _, id := range slices.Concat(pl.library, pl.hand, pl.graveyard, pl.commandZone, g.battlefield, g.Stack(), g.exile) {
		if !g.isAbility(id) && g.owner(id) == p {
			g.removeObject(id)
		}
	}
	for _, id := range g.Stack() {
		if g.isAbility(id) && g.controller(id) == p {
			g.removeObject(id)
		}
	}

	for _, id := range g.permanentsControlledBy(p) { // only permanents they don't own are left
		g.moveObject(id, zoneExile, g.owner(id))
	}
}
