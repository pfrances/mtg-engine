package cards

import "mtg-engine/model"

func bloodrockCyclops() *model.OracleCard {
	return creatureCard(face("Bloodrock Cyclops", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.AttacksIfAble{}}}}},
		},
	}))
}
