package engine

import (
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/model"
)

// PhaseOut has the permanents among the objects phase out at once (702.26b); see [phasing.PhaseOut].
func (r *resolution) PhaseOut(ids ...model.ObjectID) {
	if r.over {
		return
	}
	phasing.PhaseOut(&r.g.world, (*asks)(r.g), ids)
}
