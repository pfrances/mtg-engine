package engine

import "slices"

// checkStateBasedActions runs whenever a player would receive priority (704.3); it reports whether a player left the game.
// Once no more state-based actions are performed, the game ends if one player or none is left in it (104.2a, 104.4a).
func (g *Game) checkStateBasedActions() (left bool) {
	// 704.3: if any state-based actions are performed as a result of a check, the check is repeated.
	for {
		performed, playerLeft := g.performStateBasedActions()
		left = left || playerLeft
		if !performed {
			break
		}
	}
	switch g.playersInGame() {
	case 0: // 104.4a: everyone left lost at once
		g.over, g.winner = true, -1
	case 1: // 104.2a
		g.over = true
		for p := range g.playerCount() {
			if !g.players[p].lost {
				g.winner = p
			}
		}
	}
	return left
}

// performStateBasedActions performs every applicable state-based action simultaneously, as a single event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (g *Game) performStateBasedActions() (performed, left bool) {
	performed = g.returnCommanders()
	for p := range g.playerCount() {
		pl := &g.players[p]
		if pl.lost {
			continue
		}
		// A player loses through 704.5a, 704.5b, 704.5c or 704.6c.
		if pl.life <= 0 || pl.drewFromEmpty || pl.poison >= poisonToLose || slices.ContainsFunc(pl.commanderDamage, func(n int) bool { return n >= commanderDamageToLose }) {
			g.leave(p)
			left = true
		}
		pl.drewFromEmpty = false
		n := len(pl.battlefield)
		pl.battlefield = slices.DeleteFunc(pl.battlefield, func(perm Permanent) bool {
			if !perm.dies() {
				return false
			}
			// 704.5f, or 704.5g and 701.8a: destroyed; either way it goes to its owner's graveyard (404.2).
			owner := &g.players[perm.owner]
			owner.graveyard = append(owner.graveyard, perm.Name)
			g.combat.removeFromCombat(perm.ID) // 506.4
			return true
		})
		performed = performed || len(pl.battlefield) < n
	}
	return performed || left, left
}

// dies reports whether the permanent is a creature that state-based actions put into its owner's graveyard:
// one with toughness 0 or less (704.5f), or with lethal damage marked on it (704.5g).
func (perm Permanent) dies() bool {
	return perm.isCreature() && (perm.toughness() <= 0 || perm.Damage >= perm.toughness())
}
