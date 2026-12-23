package cards

import "mtg-engine/model"

func vedalkenOrrery() *model.OracleCard {
	return model.Permanent(face("Vedalken Orrery", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: model.AnySpell}}}}},
		},
	}))
}
