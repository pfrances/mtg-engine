package cards

import "mtg-engine/model"

func secludedSteppe() *model.OracleCard {
	return model.Permanent(face("Secluded Steppe", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(white)),
			model.Cycling(model.Cost{Mana: cost(0, white)}),
		},
	}))
}
