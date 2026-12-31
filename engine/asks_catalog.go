package engine

import "mtg-engine/internal/cardtext"

func (g *asks) Lookup(name string) (*cardtext.Entry, bool) { return g.catalog.lookup(name) }
