package cards

import "mtg-engine/model"

func ornithopterOfParadise() *model.OracleCard {
	return creatureCard(face("Ornithopter of Paradise", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor}},
	}))
}
