package cards

import "mtg-engine/model"

func gaddockTeeg() *model.OracleCard {
	return model.Permanent(face("Gaddock Teeg", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells:    noncreatureSpell,
				ManaValue: model.Always(model.AtLeast(4)),
				Text:      "Noncreature spells with mana value 4 or greater can't be cast.",
			}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return noncreatureSpell(v, c) && c.Spell.ManaCost.X > 0 },
				Text:   "Noncreature spells with {X} in their mana costs can't be cast.",
			}}}}},
		},
	}))
}
