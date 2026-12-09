package cards

import "mtg-engine/model"

// Shadow (This creature can block or be blocked by only creatures with shadow.)
func soltariFootSoldier() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Soltari Foot Soldier", ManaCost: cost(0, white), Subtypes: model.ListOf("Soltari", "Soldier"),
		Oracle:   "Shadow (This creature can block or be blocked by only creatures with shadow.)",
		Keywords: keywords(model.KeywordShadow), Power: 1, Toughness: 1,
	})
}

// Shadow (This creature can block or be blocked by only creatures with shadow.)
// This creature can't be blocked by white creatures.
func dauthiHorror() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Dauthi Horror", ManaCost: cost(1, black), Subtypes: model.ListOf("Dauthi", "Horror"),
		Oracle:   "Shadow (This creature can block or be blocked by only creatures with shadow.)\nThis creature can't be blocked by white creatures.",
		Keywords: keywords(model.KeywordShadow), Power: 2, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(white)}}}},
			}},
		},
	})
}
