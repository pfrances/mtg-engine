package cards

import "mtg-engine/model"

func soltariFootSoldier() *model.OracleCard {
	return creatureCard(face("Soltari Foot Soldier", model.CopiableValues{
		Keywords: keywords(model.KeywordShadow),
	}))
}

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
