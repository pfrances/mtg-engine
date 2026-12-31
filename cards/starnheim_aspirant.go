package cards

import "mtg-engine/model"

func starnheimAspirant() *model.OracleCard {
	return creatureCard(face("Starnheim Aspirant", model.CopiableValues{
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(2, model.CostFilterOf(youCastSpellOf(subtypeAngel)))}}}}},
	}))
}
