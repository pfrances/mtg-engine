package engine

import "slices"

// leave has player p leave the game (800.4), as soon as they lose it (104.3). Following 800.4a:
//   - every object they own leaves the game with them, wherever it is, even a permanent another player controls;
//   - then every object they still control is exiled: the permanents they control but don't own.
//
// A permanent that leaves the battlefield leaves combat too (506.4).
// The engine has no control-changing effects to end (800.4a), and no player can cast a card they don't own yet, so every spell's controller is its owner.
func (g *Game) leave(p PlayerID) {
	pl := &g.players[p]
	pl.lost = true

	for _, z := range []zone{zoneLibrary, zoneHand, zoneGraveyard, zoneCommand} {
		for _, id := range *g.zoneList(z, p) {
			g.objects[id].gone = true
		}
		*g.zoneList(z, p) = nil
	}
	for _, id := range slices.Concat(g.battlefield, g.stack, g.exile) {
		if g.owner(id) == p {
			g.removeObject(id)
		}
	}

	for _, id := range g.permanentsControlledBy(p) { // only permanents they don't own are left
		g.removeObject(id)
		g.putCard(g.objects[id].card, zoneExile, g.owner(id))
	}
}
