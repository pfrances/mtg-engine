package cards

import "mtg-engine/model"

func gnatMiser() *model.OracleCard {
	return creatureCard(face("Gnat Miser", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ModifyMaximumHandSize{Players: model.AnOpponent(), By: -1}}}}},
		},
	}))
}
