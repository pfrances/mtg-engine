package engine

import "slices"

// beforePriority does what the game does each time a player would receive priority (117.5):
// it performs state-based actions until none applies (704.3), then puts triggered abilities on the stack (603.3), repeating both until neither happens.
// It reports whether it performed any state-based action or put any ability on the stack, and whether the passes so far no longer tell
// whether everyone has passed in succession: a player left the game, or an ability went on the stack.
// Once that is done, the game ends if one player or none is left in it (104.2a, 104.4a).
func (g *Game) beforePriority() (acted, restart bool) {
	for {
		g.settle()
		performed, playerLeft := g.performStateBasedActions()
		acted = acted || performed
		restart = restart || playerLeft
		if performed {
			continue // 704.3: the check is repeated
		}
		if g.putTriggersOnStack() {
			acted, restart = true, true
			continue // 603.3b: the game checks state-based actions again
		}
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
	return acted, restart
}

// performStateBasedActions finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (g *Game) performStateBasedActions() (performed, left bool) {
	commanders := g.commandersToReturn()
	var dying, annihilating []ObjectID
	for _, id := range g.battlefield {
		if g.dies(id) {
			dying = append(dying, id) // the counters 704.5q would remove from it at the same time are those it last had
		} else if c := &g.objects[id].counters; c[CounterKindPlusOnePlusOne] > 0 && c[CounterKindMinusOneMinusOne] > 0 {
			annihilating = append(annihilating, id)
		}
		g.objects[id].deathtouched = false // 704.5h: only damage since this check counts at the next one
	}
	tokens := g.tokensOffBattlefield()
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
	g.keepBefore()
	for _, id := range annihilating {
		c := &g.objects[id].counters // 704.5q
		n := min(c[CounterKindPlusOnePlusOne], c[CounterKindMinusOneMinusOne])
		g.addCounters(id, CounterKindPlusOnePlusOne, -n)
		g.addCounters(id, CounterKindMinusOneMinusOne, -n)
	}
	for _, id := range tokens {
		g.removeObject(id) // 704.5d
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
	g.endSimultaneous()
	left = len(losing) > 0
	return len(commanders) > 0 || len(dying) > 0 || len(annihilating) > 0 || len(tokens) > 0 || left, left
}

// tokensOffBattlefield returns the tokens in a zone other than the battlefield, which cease to exist (704.5d).
func (g *Game) tokensOffBattlefield() []ObjectID {
	if !g.hasTokens {
		return nil
	}
	var tokens []ObjectID
	for id := range ObjectID(len(g.objects)) {
		if o := &g.objects[id]; !o.gone && o.zone != zoneBattlefield && g.cards[o.card].token {
			tokens = append(tokens, id)
		}
	}
	return tokens
}
