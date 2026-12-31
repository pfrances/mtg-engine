package engine

import (
	"slices"

	"mtg-engine/model"
)

func (r *resolution) Connive(n int, ids ...model.ObjectID) {
	if n <= 0 {
		return // 701.50e
	}
	for waiting := slices.Clone(ids); len(waiting) > 0 && !r.over; {
		id, ok := r.nextToConnive(waiting)
		if !ok {
			return
		}
		at := slices.Index(waiting, id)
		waiting = slices.Delete(waiting, at, at+1)
		r.connive(n, id)
	}
}

// nextToConnive returns which of the permanents waiting connives next (701.50c): the one the first player in APNAP order who controls,
// or last controlled, some of them chooses. ok is false if no player in the game controls any.
func (r *resolution) nextToConnive(waiting []model.ObjectID) (next model.ObjectID, ok bool) {
	for _, p := range r.g.world.Players.InAPNAPOrder(r.g.world.Turn.Active()) {
		var theirs []model.ObjectID
		for _, id := range waiting {
			if permanent, ok := r.g.Object(id); ok && permanent.Controller == p {
				theirs = append(theirs, id)
			}
		}
		switch len(theirs) {
		case 0:
		case 1:
			return theirs[0], true
		default:
			return r.Choose(p, model.Purpose{Action: model.ActionConnive}, theirs)
		}
	}
	return 0, false
}

// connive has the permanent connive n (701.50a, 701.50d), its controller being the one it has now, or had as it last existed (701.50b).
func (r *resolution) connive(n int, id model.ObjectID) {
	permanent, _ := r.g.Object(id)
	p := permanent.Controller
	r.Draw(n, p)
	nonland := 0
	for _, discarded := range r.Discard(model.Discarding{N: n}, p) {
		// A card discarded into a hidden zone has no characteristics to be a nonland card by (701.9c).
		if !discarded.To.IsHidden() && !r.Object(discarded.Became).Types.Has(model.CardTypeLand) {
			nonland++
		}
	}
	r.putCounters(putBy(p), model.CounterKindPlusOnePlusOne, nonland, id)
	r.g.world.Record(model.Connived{Object: id}, (*asks)(r.g)) // 701.50f
}
