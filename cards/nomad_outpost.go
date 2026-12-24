package cards

import "mtg-engine/model"

func nomadOutpost() *model.OracleCard {
	return model.Permanent(face("Nomad Outpost", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(red)),
			model.AddsMana(one(white)),
			model.AddsMana(one(black)),
		},
	}))
}
