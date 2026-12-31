package engine

import (
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

func (g *asks) CountersItEntersWith(id model.ObjectID, st layers.ObjectState, lifeSymbols int, c model.Counters) model.Counters {
	return counters.EnteringWith(&g.world, g, id, st, lifeSymbols, c)
}

func (g *asks) PutEntersWith(putter model.PlayerID, id model.ObjectID, c model.Counters) {
	counters.PutEntering(&g.world, g, putter, id, c)
}

func (g *asks) GiveCounters(putter, p model.PlayerID, c model.Counters) {
	counters.Give(&g.world, g, putter, p, c)
}

func (g *asks) PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters) {
	counters.PutOn(&g.world, g, putter, id, c)
}

func (g *asks) PutCounters(ps []model.ProposedCounters) {
	counters.PutAll(&g.world, g, ps)
}

func (g *asks) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove(&g.world, g, id, kind, n)
}
