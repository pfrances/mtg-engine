package cards

import "mtg-engine/model"

func reflectingPool() *model.OracleCard {
	return model.Permanent(face("Reflecting Pool", model.CopiableValues{
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindYourLandType}},
	}))
}
