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

	pl.library, pl.hand, pl.graveyard, pl.commandZone = nil, nil, nil, nil
	ownedByLeaver := func(perm Permanent) bool { return perm.owner == p }
	for q := range g.playerCount() {
		g.removePermanents(q, ownedByLeaver)
	}
	g.stack = slices.DeleteFunc(g.stack, func(s spell) bool { return s.owner == p })
	g.exile = slices.DeleteFunc(g.exile, func(c exiledCard) bool { return c.owner == p })

	for _, perm := range pl.battlefield { // only permanents they don't own are left
		g.exile = append(g.exile, exiledCard{name: perm.Name, owner: perm.owner})
	}
	g.removePermanents(p, func(Permanent) bool { return true })
}

// removePermanents removes the permanents player p controls that match from the battlefield; they leave combat too (506.4).
func (g *Game) removePermanents(p PlayerID, match func(Permanent) bool) {
	pl := &g.players[p]
	for _, perm := range pl.battlefield {
		if match(perm) {
			g.combat.removeFromCombat(perm.ID)
		}
	}
	pl.battlefield = slices.DeleteFunc(pl.battlefield, match)
}
