package cards

import "mtg-engine/model"

func yevaNaturesHerald() *model.OracleCard {
	return creatureCard(face("Yeva, Nature's Herald", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: creatureSpellYouCast(green)}}}}},
		},
	}))
}
