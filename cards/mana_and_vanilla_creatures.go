package cards

import "mtg-engine/model"

func elvishMystic() *model.OracleCard {
	return creatureCard(face("Elvish Mystic", model.CopiableValues{Abilities: []model.Ability{model.AddsMana(one(green))}}))
}

func fyndhornElves() *model.OracleCard {
	return creatureCard(face("Fyndhorn Elves", model.CopiableValues{Abilities: []model.Ability{model.AddsMana(one(green))}}))
}

func llanowarTribe() *model.OracleCard {
	return creatureCard(face("Llanowar Tribe", model.CopiableValues{Abilities: []model.Ability{model.AddsMana(model.Mana{green: 3})}}))
}

func gigantosaurus() *model.OracleCard {
	return creatureCard(face("Gigantosaurus", model.CopiableValues{}))
}

func terrianWorldTyrant() *model.OracleCard {
	return creatureCard(face("Terrian, World Tyrant", model.CopiableValues{}))
}
