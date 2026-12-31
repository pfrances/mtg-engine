// Package sagas performs the turn-based action of Sagas, which puts a lore counter on each as its controller's precombat main phase begins (505.4, 715.3c).
// It keeps nothing: the counters are their object's. It reads the state the mechanics share ([world.State]) and asks for what is another's through [Asks].
package sagas

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Asks is what Sagas ask of the others: the counters, put on all of them at once.
type Asks interface {
	PutCounters(ps []model.ProposedCounters)
}

// AddLoreCounters has player p put a lore counter on each Saga they control with one or more chapter abilities, all at once (505.4, 715.3c).
func AddLoreCounters(w *world.State, g Asks, p model.PlayerID) {
	var counters []model.ProposedCounters
	for _, id := range w.Battlefield() {
		if w.Controller(id) != p {
			continue
		}
		if c := w.Characteristics(id); c.Subtypes.Has(model.SubtypeSaga) && cardtext.FinalChapter(c.Abilities) > 0 {
			counters = append(counters, model.ProposedCounters{Putter: p, Object: id, Counters: model.CountersOf(model.CounterKindLore, 1)})
		}
	}
	if len(counters) > 0 {
		g.PutCounters(counters)
	}
}
