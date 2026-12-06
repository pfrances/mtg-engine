package engine

import "slices"

// beforePriority does what the game does each time a player would receive priority (117.5):
// it performs state-based actions until none applies (704.3), then puts triggered abilities on the stack (603.3), repeating both until neither happens.
// Once that is done, the game ends if one player or none is left in it (104.2a, 104.4a).
// It returns whether any state-based action was performed or any ability put on the stack, and whether the passes so far no longer tell
// whether everyone has passed in succession: a player left the game, or an ability went on the stack.
func (g *Game) beforePriority() (acted, restart bool) {
	for {
		performed, playerLeft := g.performStateBasedActions()
		acted = acted || performed
		restart = restart || playerLeft
		if performed {
			continue // 704.3: the check is repeated
		}
		if !g.putTriggersOnStack() {
			break
		}
		acted, restart = true, true // 603.3b: the game checks state-based actions again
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
	return acted, restart
}

// performStateBasedActions finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (g *Game) performStateBasedActions() (performed, left bool) {
	commanders := g.commandersToReturn()
	var zeroToughness, destroyed, annihilating []ObjectID
	for _, id := range g.battlefield {
		if g.hasZeroToughness(id) {
			zeroToughness = append(zeroToughness, id)
		} else if g.isLethallyDamaged(id) {
			destroyed = append(destroyed, id)
		}
		if c := &g.objects[id].counters; c[CounterKindPlusOnePlusOne] > 0 && c[CounterKindMinusOneMinusOne] > 0 {
			annihilating = append(annihilating, id)
		}
		g.objects[id].deathtouched = false // 704.5h: only damage since this check counts at the next one
	}
	ceasing := g.tokensOffBattlefield()
	auras, unattached := g.illegalAttachments()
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

	g.beginSimultaneous()
	for _, id := range annihilating {
		c := &g.objects[id].counters // 704.5q
		n := min(c[CounterKindPlusOnePlusOne], c[CounterKindMinusOneMinusOne])
		g.addCounters(id, CounterKindPlusOnePlusOne, -n)
		g.addCounters(id, CounterKindMinusOneMinusOne, -n)
	}
	for _, id := range ceasing {
		g.removeObject(id) // 704.5d
	}
	for _, id := range commanders {
		g.move(zoneMove{id: id, enters: objectState{zone: zoneCommand}}) // 903.9a
	}
	for _, id := range auras {
		g.move(zoneMove{id: id, enters: objectState{zone: zoneGraveyard}}) // 704.5m
	}
	for _, id := range unattached {
		g.unattach(id) // 704.5n, 702.103f
	}
	for _, id := range zeroToughness {
		g.move(zoneMove{id: id, enters: objectState{zone: zoneGraveyard}}) // 704.5f: put into the graveyard, not destroyed (701.8b)
	}
	g.destroy(destroyed...) // 704.5g, 704.5h
	// Players leave last: a permanent destroyed in the same event is no longer theirs to take along or have exiled (800.4a).
	for _, p := range losing {
		g.leave(p)
	}
	g.endSimultaneous()
	left = len(losing) > 0
	return len(ceasing) > 0 || len(commanders) > 0 || len(zeroToughness) > 0 || len(destroyed) > 0 || len(auras) > 0 || len(unattached) > 0 || len(annihilating) > 0 || left, left
}

// tokensOffBattlefield returns the tokens in a zone other than the battlefield (704.5d, 111.7), and the copies of a card in one other than the stack and the battlefield (704.5e, 707.10a):
// they cease to exist the next time state-based actions are checked, after the triggered abilities that saw them change zones have triggered (603.10a).
func (g *Game) tokensOffBattlefield() []ObjectID {
	var tokens []ObjectID
	zones := slices.Concat(g.exile, g.Stack())
	for p := range g.playerCount() {
		pl := &g.players[p]
		zones = slices.Concat(zones, pl.library, pl.hand, pl.graveyard, pl.commandZone)
	}
	for _, id := range zones {
		c := g.cards[g.objects[id].card]
		if (c.token || c.copy && g.objects[id].zone != zoneStack) && !g.isAbility(id) {
			tokens = append(tokens, id)
		}
	}
	return tokens
}
