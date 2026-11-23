package engine

// resolveAbility has the ability on the stack follow its instructions, in order (608.2c), for its controller (109.5).
func (g *Game) resolveAbility(id ObjectID) {
	controller := g.controller(id)
	for _, e := range g.objects[id].ability.Effects {
		switch e.Kind {
		case EffectKindEachOpponentLosesLife:
			for p := range g.playerCount() {
				if p != controller && !g.players[p].lost { // 102.3, 800.4a: a player who left is no longer an opponent
					g.players[p].life -= e.Amount
				}
			}
		case EffectKindGainLife:
			g.players[controller].life += e.Amount
		case EffectKindProliferate:
			g.proliferate(controller)
		}
	}
}

// proliferate has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a).
func (g *Game) proliferate(p PlayerID) {
	permanents, players := g.chooser.Proliferate(g, p)
	for _, id := range permanents {
		g.objects[id].counters.proliferate()
	}
	for _, q := range players {
		g.players[q].counters.proliferate()
	}
}
