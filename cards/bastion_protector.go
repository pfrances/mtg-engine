package cards

import "mtg-engine/model"

func bastionProtector() *model.OracleCard {
	return creatureCard(face("Bastion Protector", model.CopiableValues{
		Abilities: []model.Ability{commanderCreaturesYouControlGet(2, model.KeywordIndestructible)},
	}))
}
