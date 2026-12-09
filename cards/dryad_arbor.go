package cards

import "mtg-engine/model"

func dryadArbor() *model.OracleCard {
	return model.Permanent(face("Dryad Arbor", model.CopiableValues{
		// the intrinsic ability of its Forest land type (305.6).
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorGreen)),
		},
	}))
}
