package cards

import "mtg-engine/model"

func palladiumMyr() *model.OracleCard {
	return creatureCard(face("Palladium Myr", model.CopiableValues{Abilities: []model.Ability{model.AddsMana(model.Mana{model.ColorColorless: 2})}}))
}
