package cards

import "mtg-engine/model"

func challengerTroll() *model.OracleCard {
	return creatureCard(face("Challenger Troll", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: youControl(withPowerAtLeast(creature(), 4))},
				Mod:   model.MaximumBlockers{N: 1},
			}}}},
		},
	}))
}
