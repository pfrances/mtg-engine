package cards

import "mtg-engine/model"

func shimmerMyr() *model.OracleCard {
	return creatureCard(face("Shimmer Myr", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: yourArtifactSpells}}}}},
		},
	}))
}
