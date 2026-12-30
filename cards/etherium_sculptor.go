package cards

import "mtg-engine/model"

func etheriumSculptor() *model.OracleCard {
	return creatureCard(face("Etherium Sculptor", model.CopiableValues{Abilities: []model.Ability{artifactSpellsCostOneLess()}}))
}
