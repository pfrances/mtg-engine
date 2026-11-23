package engine

import "slices"

// leave has player p leave the game (800.4), as soon as they lose it (104.3): every object they own leaves the game with them (800.4a),
// wherever it is, then every permanent they still control is exiled; a permanent that leaves the battlefield leaves combat too (506.4).
// The engine has no control-changing effects to end (800.4a), and no player can cast a card they don't own yet, so every spell's controller is its owner.
func (g *Game) leave(p int) {
	pl := &g.players[p]
	pl.lost = true
	pl.library, pl.hand, pl.graveyard, pl.commandZone = nil, nil, nil, nil
	for q := range g.players {
		g.players[q].battlefield = slices.DeleteFunc(g.players[q].battlefield, func(perm Permanent) bool {
			if perm.owner != p && q != p {
				return false
			}
			if perm.owner != p {
				g.exile = append(g.exile, exiledCard{name: perm.Name, owner: perm.owner})
			}
			g.combat.removeFromCombat(perm.ID)
			return true
		})
	}
	g.stack = slices.DeleteFunc(g.stack, func(s spell) bool { return s.owner == p })
	g.exile = slices.DeleteFunc(g.exile, func(c exiledCard) bool { return c.owner == p })
}
