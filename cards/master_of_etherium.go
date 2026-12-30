package cards

import "mtg-engine/model"

func masterOfEtherium() *model.OracleCard {
	return creatureCard(face("Master of Etherium", model.CopiableValues{
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(artifactsYouControl),
			getsPlusOnePlusOne(another(artifactCreatureYouControl())),
		},
	}))
}
