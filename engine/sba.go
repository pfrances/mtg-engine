package engine

import "slices"

// beforePriority does what the game does each time a player would receive priority (117.5), and reports whether a player left the game meanwhile:
// it performs state-based actions until none applies (704.3), then would put triggered abilities on the stack, repeating both until neither happens.
// Once that is done, the game ends if one player or none is left in it (104.2a, 104.4a).
func (g *Game) beforePriority() (left bool) {
	for {
		performed, playerLeft := g.performStateBasedActions()
		left = left || playerLeft
		if performed {
			continue // 704.3: the check is repeated
		}
		// 117.5: triggered abilities waiting to be put on the stack go here, once the engine has any; if one was, the loop repeats.
		break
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

// performStateBasedActions finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (g *Game) performStateBasedActions() (performed, left bool) {
	commanders := g.commandersToReturn()
	var dying []ObjectID
	for _, id := range g.battlefield {
		if g.dies(id) {
			dying = append(dying, id)
		}
	}
	var losing []PlayerID
	for p := range g.playerCount() {
		pl := &g.players[p]
		if pl.lost {
			continue
		}
		// A player loses through 704.5a, 704.5b, 704.5c or 704.6c.
		if pl.life <= 0 || pl.drewFromEmpty || pl.counters[CounterKindPoison] >= poisonToLose || slices.ContainsFunc(pl.commanderDamage, func(d commanderDamage) bool { return d.amount >= commanderDamageToLose }) {
			losing = append(losing, p)
		}
		pl.drewFromEmpty = false
	}

	for _, id := range commanders {
		g.moveObject(id, zoneCommand, g.owner(id)) // 903.9a
	}
	for _, id := range dying {
		// 704.5f, or 704.5g and 701.8a: destroyed; either way it goes to its owner's graveyard (404.2).
		g.moveObject(id, zoneGraveyard, g.owner(id))
	}
	// Players leave last: a permanent destroyed in the same event is no longer theirs to take along or have exiled (800.4a).
	for _, p := range losing {
		g.leave(p)
	}
	left = len(losing) > 0
	return len(commanders) > 0 || len(dying) > 0 || left, left
}
