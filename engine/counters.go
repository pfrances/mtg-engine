package engine

import (
	"mtg-engine/engine/internal/counters"
	"mtg-engine/model"
)

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id model.ObjectID, kind model.CounterKind) int {
	return counters.On((*countersPort)(g), id, kind)
}

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p model.PlayerID) int { return counters.Poison((*countersPort)(g), p) }
