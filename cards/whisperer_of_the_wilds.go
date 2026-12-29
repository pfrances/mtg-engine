package cards

import "mtg-engine/model"

func whispererOfTheWilds() *model.OracleCard {
	return creatureCard(face("Whisperer of the Wilds", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(green)),
			model.ManaAbility{
				Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{green: 2},
				Condition: youControlA(withPowerAtLeast(creature(), 4)), // ferocious, an ability word (207.2c)
			},
		},
	}))
}
