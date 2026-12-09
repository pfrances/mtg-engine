package cards

import "mtg-engine/model"

func trueBeliever() *model.OracleCard {
	return creatureCard(face("True Believer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.PlayerKeywords{Players: model.You(), Keywords: keywords(model.KeywordShroud)}}}}},
		},
	}))
}
