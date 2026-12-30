package cards

import "mtg-engine/model"

func chiefOfTheFoundry() *model.OracleCard {
	return creatureCard(face("Chief of the Foundry", model.CopiableValues{
		Abilities: []model.Ability{getsPlusOnePlusOne(another(artifactCreatureYouControl()))},
	}))
}
