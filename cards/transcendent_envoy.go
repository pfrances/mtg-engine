package cards

import "mtg-engine/model"

func transcendentEnvoy() *model.OracleCard {
	return creatureCard(face("Transcendent Envoy", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Mod: model.CostLess(1, model.CostFilterOf(youCastSpellOf(model.SubtypeAura)))},
			}}},
		},
	}))
}
