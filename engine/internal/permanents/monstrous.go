package permanents

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Monstrosity has the putter put n +1/+1 counters on the permanent and it becomes monstrous, if it isn't, as one event (701.37a). It keeps the designation until it leaves
// the battlefield (701.37b). It does nothing for an object that isn't a permanent.
func Monstrosity(w *world.State, g Asks, putter model.PlayerID, n int, id model.ObjectID) {
	if w.Objects.Permanent(id) == nil || w.Objects.Monstrous(id) {
		return
	}
	w.Batch.Begin()
	defer w.End(g)
	g.PutCountersOn(putter, id, model.CountersOf(model.CounterKindPlusOnePlusOne, n))
	w.Objects.SetMonstrous(id)
	w.Layers.Changed() // static abilities read the designation
}
