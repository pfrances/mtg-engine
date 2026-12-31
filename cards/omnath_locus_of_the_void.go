package cards

import "mtg-engine/model"

func omnathLocusOfTheVoid() *model.OracleCard {
	return creatureCard(face("Omnath, Locus of the Void", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.UnspentManaBecomesColorless{Players: model.You()}}}}},
		},
	}))
}
