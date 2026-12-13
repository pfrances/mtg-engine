package engine

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id ObjectID, kind CounterKind) int {
	return g.counters.onObject((*countersPort)(g), id, kind)
}

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p PlayerID) int { return g.counters.poison((*countersPort)(g), p) }

// stamped returns the timestamps with the one given in place of its kind's, by increasing kind as the counters are.
// It returns a new slice, since the clones of a game share the objects' slices with it.
func stamped(stamps []layers.CounterStamp, s layers.CounterStamp) []layers.CounterStamp {
	i, ok := slices.BinarySearchFunc(stamps, s.Kind, byKind)
	if ok {
		stamps = slices.Clone(stamps)
		stamps[i] = s
		return stamps
	}
	return slices.Concat(stamps[:i], []layers.CounterStamp{s}, stamps[i:])
}

// unstamped returns the timestamps without the kind's, nil if none is left; a new slice, as [stamped]'s is.
func unstamped(stamps []layers.CounterStamp, kind CounterKind) []layers.CounterStamp {
	i, ok := slices.BinarySearchFunc(stamps, kind, byKind)
	switch {
	case !ok:
		return stamps
	case len(stamps) == 1:
		return nil
	}
	return slices.Concat(stamps[:i], stamps[i+1:])
}

func byKind(s layers.CounterStamp, kind CounterKind) int { return cmp.Compare(s.Kind, kind) }

func isCounterKind(kind CounterKind) bool { return kind > 0 && kind <= model.CounterKindSlime }
