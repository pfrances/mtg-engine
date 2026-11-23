package engine

// resolveAbility has the ability on the stack follow its instructions, in order (608.2c), for its controller (109.5).
func (g *Game) resolveAbility(id ObjectID) {
	controller := g.controller(id)
	for _, e := range g.objects[id].ability.Effects {
		switch e.Kind {
		case EffectKindEachOpponentLosesLife:
			for p := range g.playerCount() {
				if p != controller && !g.players[p].lost { // 102.3, 800.4a: a player who left is no longer an opponent
					g.loseLife(p, e.Amount)
				}
			}
		case EffectKindGainLife:
			g.gainLife(controller, e.Amount)
		case EffectKindProliferate:
			g.proliferate(controller)
		}
	}
}

// proliferate has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a).
// It skips a chosen object that isn't a permanent, and a chosen player who isn't in the game.
func (g *Game) proliferate(p PlayerID) {
	permanents, players := g.chooser.Proliferate(g, p)
	for _, id := range permanents {
		if !g.inZone(id, zoneBattlefield, p) {
			continue
		}
		for _, kind := range g.objects[id].counters.kinds() {
			g.addCounters(id, kind, 1)
		}
	}
	for _, q := range players {
		if !g.isPlayer(q) || g.players[q].lost {
			continue
		}
		for _, kind := range g.players[q].counters.kinds() {
			g.addPlayerCounters(q, kind, 1)
		}
	}
}
