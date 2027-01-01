package cards

import "mtg-engine/model"

func quicksilverSpeedster() *model.OracleCard {
	// The condition of the static ability is part of what the rule covers, as a rule modification has none of its own.
	whileTapped := func(v model.View, _ model.Casting) bool { return len(v.Permanents(tapped(this()))) > 0 }
	return creatureCard(face("Quicksilver, Speedster", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash, model.KeywordDoubleStrike, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: whileTapped}}}}},
		},
	}))
}
