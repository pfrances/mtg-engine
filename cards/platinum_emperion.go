package cards

import "mtg-engine/model"

func platinumEmperion() *model.OracleCard {
	return creatureCard(face("Platinum Emperion", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: model.LifeTotalCantChange(model.You())}},
		},
	}))
}
