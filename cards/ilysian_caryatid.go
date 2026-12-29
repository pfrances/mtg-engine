package cards

import "mtg-engine/model"

func ilysianCaryatid() *model.OracleCard {
	howMany := func(v model.View) int {
		if len(v.Permanents(withPowerAtLeast(creatureYouControl(), 4))) > 0 {
			return 2
		}
		return 1
	}
	return creatureCard(face("Ilysian Caryatid", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: howMany},
		},
	}))
}
