package cards

import "mtg-engine/model"

func cultivatorsCaravan() *model.OracleCard {
	return model.Permanent(face("Cultivator's Caravan", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
			model.Crew(3),
		},
	}))
}
