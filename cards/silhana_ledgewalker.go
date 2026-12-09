package cards

import "mtg-engine/model"

// Hexproof
// This creature can't be blocked except by creatures with flying.
func silhanaLedgewalker() *model.OracleCard {
	return creatureCard(face("Silhana Ledgewalker", model.CopiableValues{
		Keywords: keywords(model.KeywordHexproof),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{By: model.ObjectFilter{ExcludedKeywords: keywords(model.KeywordFlying)}}}},
			}},
		},
	}))
}
