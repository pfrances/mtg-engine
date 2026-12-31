package engine

func (g *asks) Over() bool { return g.outcome.Over() }

func (g *asks) EndIfDecided() bool { return g.outcome.Decide(g.world.Players) }
