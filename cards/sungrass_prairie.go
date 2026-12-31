package cards

import "mtg-engine/model"

func sungrassPrairie() *model.OracleCard {
	mana := one(green)
	mana.Add(one(white))
	return model.Permanent(face("Sungrass Prairie", model.CopiableValues{
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Mana: cost(1), Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: mana}},
	}))
}
