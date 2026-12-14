package engine

import (
	"mtg-engine/model"
)

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id ObjectID, kind CounterKind) int {
	return g.counters.onObject((*countersPort)(g), id, kind)
}

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p PlayerID) int { return g.counters.poison((*countersPort)(g), p) }

func isCounterKind(kind CounterKind) bool { return kind > 0 && kind <= model.CounterKindSlime }
