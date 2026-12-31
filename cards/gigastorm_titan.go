package cards

import "mtg-engine/model"

func gigastormTitan() *model.OracleCard {
	return model.Permanent(face("Gigastorm Titan", model.CopiableValues{
		Cast: model.CostsLessIf(3, func(v model.View, _ model.AnnouncedCasting) bool {
			return v.SpellsCast(youControl(model.ObjectFilter{})) > 0
		}),
	}))
}
