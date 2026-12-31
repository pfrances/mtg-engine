package engine

func (g *asks) AfterResolving() { g.world.Turn.AfterResolving((*turnPort)(g)) }
