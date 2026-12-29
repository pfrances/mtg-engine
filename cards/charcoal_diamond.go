package cards

import "mtg-engine/model"

func charcoalDiamond() *model.OracleCard {
	return model.Permanent(face("Charcoal Diamond", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(black)),
		},
	}))
}
