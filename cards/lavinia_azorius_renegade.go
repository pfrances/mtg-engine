package cards

import "mtg-engine/model"

func laviniaAzoriusRenegade() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Lavinia, Azorius Renegade", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && noncreatureSpell(v, c) },
				ManaValue: func(v model.View, c model.Casting) model.Numbers {
					lands := 0
					for _, id := range v.Permanents(land()) {
						if v.Object(id).Controller == c.Player {
							lands++
						}
					}
					return model.AtLeast(lands + 1)
				},
				Text: "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls.",
			}}}}},
		},
	})), "its triggered ability that counters an opponent's spell if no mana was spent to cast it")
}
