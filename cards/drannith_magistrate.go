package cards

import "mtg-engine/model"

func drannithMagistrate() *model.OracleCard {
	return model.Permanent(face("Drannith Magistrate", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && c.From != model.ZoneHand },
				Text:   "Your opponents can't cast spells from anywhere other than their hands.",
			}}}}},
		},
	}))
}
