package engine

func (g *asks) Resolving() bool { return g.stackResolving.InProgress() }

func (g *asks) ResolveTop() { g.stackResolving.ResolveTop(&g.world, g) }
