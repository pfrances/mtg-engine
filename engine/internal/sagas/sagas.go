// Package sagas performs the turn-based action of Sagas, which puts a lore counter on each as its controller's precombat main phase begins (505.4, 715.3c).
// It keeps nothing: the counters are their object's. It asks the game for each thing that is another's, through the interfaces it declares.
package sagas

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// permanents is what finding a player's Sagas asks.
type permanents interface {
	Battlefield() []model.ObjectID // in the order they entered it
	Controller(id model.ObjectID) model.PlayerID
	Characteristics(id model.ObjectID) layers.Characteristics
}

// advancing is what the turn-based action asks.
type advancing interface {
	permanents
	PutCounters(ps []model.ProposedCounters) // on all of them at once
}

// AddLoreCounters has player p put a lore counter on each Saga they control with one or more chapter abilities, all at once (505.4, 715.3c).
func AddLoreCounters(g advancing, p model.PlayerID) {
	var counters []model.ProposedCounters
	for _, id := range g.Battlefield() {
		if g.Controller(id) != p {
			continue
		}
		if c := g.Characteristics(id); c.Subtypes.Has(model.SubtypeSaga) && cardtext.FinalChapter(c.Abilities) > 0 {
			counters = append(counters, model.ProposedCounters{Putter: p, Object: id, Counters: model.CountersOf(model.CounterKindLore, 1)})
		}
	}
	if len(counters) > 0 {
		g.PutCounters(counters)
	}
}
