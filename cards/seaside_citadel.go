package cards

import "mtg-engine/model"

func seasideCitadel() *model.OracleCard {
	return model.Permanent(face("Seaside Citadel", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(green)),
			model.AddsMana(one(white)),
			model.AddsMana(one(blue)),
		},
	}))
}
