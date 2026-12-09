package cards

import "mtg-engine/model"

// Hexproof
// This creature can't be blocked except by creatures with flying.
func silhanaLedgewalker() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Silhana Ledgewalker", ManaCost: cost(1, green), Subtypes: model.ListOf(elf, rogue),
		Oracle:   "Hexproof (This creature can't be the target of spells or abilities your opponents control.)\nThis creature can't be blocked except by creatures with flying.",
		Keywords: keywords(model.KeywordHexproof), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{By: model.ObjectFilter{ExcludedKeywords: keywords(model.KeywordFlying)}}}},
			}},
		},
	})
}
