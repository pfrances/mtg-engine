package cards

import "mtg-engine/model"

func ruleOfLaw() *model.OracleCard {
	return model.Permanent(face("Rule of Law", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool {
					return v.SpellsCast(controlledBy(c.Player, model.ObjectFilter{})) >= 1
				},
				Text: "Each player can't cast more than one spell each turn.",
			}}}}},
		},
	}))
}
