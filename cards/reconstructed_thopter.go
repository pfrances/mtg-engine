package cards

import "mtg-engine/model"

func reconstructedThopter() *model.OracleCard {
	return creatureCard(face("Reconstructed Thopter", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{model.Unearth(model.Cost{Mana: cost(2)})},
	}))
}
