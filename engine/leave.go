package engine

import "slices"

// leave has player p leave the game (800.4), as soon as they lose it (104.3). Following 800.4a:
//   - the continuous effects that give them control of objects end, so a permanent they stole goes back to the player it was controlled by before;
//   - every object they own leaves the game with them, wherever it is, even a permanent another player controls;
//   - then every object on the stack they control that isn't a card, an ability, ceases to exist;
//   - then every object they still control is exiled: the permanents and spells they control but don't own (Hostage Taker's card, cast from exile),
//     phased-out ones too (702.26n, [Game.exilePhasedOutOf]).
//
// Phased-out permanents they own leave with them (702.26k); what phased out indirectly with one of them, and that another player owns, stays phased out (702.26g).
//
// A permanent that leaves the battlefield leaves combat too (506.4).
func (g *Game) leave(p PlayerID) {
	defer g.changingLayers()() // all of it is one batch: the game settles once every object is gone, not between the effects ending and the objects leaving (800.4a, "then")
	pl := &g.players[p]
	pl.left = true
	g.endAt(leftGame(p))
	g.layersChanged() // what follows reads the layers: a view of another player's no longer counts them among its opponents, and what they gave is gone

	for _, id := range slices.Concat(pl.library, pl.hand, pl.graveyard, pl.commandZone, g.battlefield, g.phasedOut, g.Stack(), g.exile) { // phased-out permanents too (702.26k)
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
		g.move(zoneMove{id: id, enters: objectState{zone: zoneExile}})
	}
	g.exilePhasedOutOf(p)                        // 702.26n
	for _, id := range slices.Clone(g.Stack()) { // only spells they don't own are left
		if g.controller(id) == p {
			g.move(zoneMove{id: id, enters: objectState{zone: zoneExile}})
		}
	}
}
