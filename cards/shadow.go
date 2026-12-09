package cards

import "mtg-engine/model"

// Shadow (This creature can block or be blocked by only creatures with shadow.)
func soltariFootSoldier() *model.OracleCard {
	return creatureCard(face("Soltari Foot Soldier", model.CopiableValues{
		Keywords: keywords(model.KeywordShadow),
	}))
}

// Shadow (This creature can block or be blocked by only creatures with shadow.)
// This creature can't be blocked by white creatures.
func dauthiHorror() *model.OracleCard {
	return creatureCard(face("Dauthi Horror", model.CopiableValues{
		Keywords: keywords(model.KeywordShadow),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(white)}}}},
			}},
		},
	}))
}
