package cards

import "mtg-engine/model"

// affinityFor is "Affinity for [permanents]" (702.41a): this spell costs {1} less to cast for each of them you control.
func affinityFor(f model.ObjectFilter) model.CastFunc {
	return func(v model.View, _ model.AnnouncedCasting, cost model.Cost) model.Cost {
		return cost.Less(model.Generic(len(v.Permanents(youControl(f)))))
	}
}
