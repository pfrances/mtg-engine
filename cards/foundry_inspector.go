package cards

import "mtg-engine/model"

func foundryInspector() *model.OracleCard {
	return creatureCard(face("Foundry Inspector", model.CopiableValues{Abilities: []model.Ability{artifactSpellsCostOneLess()}}))
}
