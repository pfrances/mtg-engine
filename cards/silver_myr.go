package cards

import "mtg-engine/model"

func silverMyr() *model.OracleCard {
	return creatureCard(face("Silver Myr", model.CopiableValues{Abilities: []model.Ability{model.AddsMana(one(blue))}}))
}
