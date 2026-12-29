package cards

import "mtg-engine/model"

func barrenMoor() *model.OracleCard {
	return model.Permanent(face("Barren Moor", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(black)),
			model.Cycling(model.Cost{Mana: cost(0, black)}),
		},
	}))
}
