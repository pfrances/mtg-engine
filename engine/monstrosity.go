package engine

import (
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/model"
)

// Monstrosity has the permanent, if it isn't monstrous, get n +1/+1 counters and become monstrous (701.37a).
func (r *resolution) Monstrosity(n int, id model.ObjectID) {
	if r.over {
		return
	}
	permanents.Monstrosity(&r.g.world, (*asks)(r.g), r.you, n, id)
}
