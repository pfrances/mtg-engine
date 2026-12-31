package cards

import "mtg-engine/model"

func captainMarVellSpaceBorn() *model.OracleCard {
	// The condition of the static ability is part of what the rule covers, as a rule modification has none of its own.
	onceAnOpponentHasCast := func(v model.View, _ model.Casting) bool {
		return v.SpellsCast(anOpponentControls(model.ObjectFilter{})) > 0
	}
	return creatureCard(face("Captain Mar-Vell, Space-Born", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: onceAnOpponentHasCast}}}}},
		},
	}))
}
