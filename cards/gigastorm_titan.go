package cards

import "mtg-engine/model"

// This spell costs {3} less to cast if you've cast another spell this turn.
func gigastormTitan() *model.OracleCard {
	return model.Permanent(face("Gigastorm Titan", model.CopiableValues{
		Cast: model.CostsLessIf(3, func(v model.View, _ model.Casting) bool { return v.SpellsCast(v.You()) > 0 }),
	}))
}
