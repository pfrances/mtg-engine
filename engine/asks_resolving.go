package engine

func (g *asks) Resolving() bool { return g.stackResolving.InProgress() }
