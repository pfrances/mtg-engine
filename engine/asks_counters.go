package engine

import (
	"mtg-engine/engine/choices"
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

func (g *asks) PutCountersOnEach(putter model.PlayerID, kind model.CounterKind, n int, ids []model.ObjectID) {
	by := func(model.ObjectID) model.PlayerID { return putter }
	counters.PutAll(&g.world, g, counters.OnPermanents(&g.world, by, kind, n, ids))
}

func (g *asks) RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Remove(&g.world, g, id, kind, n)
}

func (g *asks) Puttable(p model.ProposedCounters) model.Counters {
	return counters.Puttable(&g.world, p)
}

func (g *asks) PuttableEntering(as *layers.Row, c model.Counters) model.Counters {
	return counters.PuttableEntering(&g.world, g, as, c)
}

func (g *asks) CounterOptions(ids ...model.ObjectID) []choices.Option {
	return counters.Options(&g.world, ids...)
}

func (g *asks) RemoveChosenCounters(chosen []choices.Option) {
	counters.RemoveChosen(&g.world, g, chosen)
}

func (g *asks) PutCountersInExile(id model.ObjectID, kind model.CounterKind, n int) {
	counters.Add(&g.world, g, id, kind, n)
}
