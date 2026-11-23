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
	for _, id := range slices.Clone(g.battlefield) {
		if g.objects[id].owner == p {
			g.removeFromBattlefield(id)
		}
	}
	g.stack = slices.DeleteFunc(g.stack, func(s spell) bool { return s.owner == p })
	g.exile = slices.DeleteFunc(g.exile, func(c exiledCard) bool { return c.owner == p })

	for _, id := range g.permanentsControlledBy(p) { // only permanents they don't own are left
		perm := &g.objects[id]
		g.exile = append(g.exile, exiledCard{name: perm.name, owner: perm.owner})
		g.removeFromBattlefield(id)
	}
}
