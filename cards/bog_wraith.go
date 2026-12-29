package cards

import "mtg-engine/model"

func bogWraith() *model.OracleCard {
	return creatureCard(face("Bog Wraith", model.CopiableValues{
		Abilities: []model.Ability{model.Landwalk(landOfType("Swamp"))},
	}))
}
