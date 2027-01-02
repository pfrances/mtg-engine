package cards

import "mtg-engine/model"

func voidWinnower() *model.OracleCard {
	return model.Permanent(face("Void Winnower", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells:    yourOpponentCasts,
				ManaValue: model.Always(model.Even()),
				Text:      "Your opponents can't cast spells with even mana values.",
			}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: anOpponentControls(withManaValue(creature(), model.Even()))},
				Mod:   model.CantBlock{},
			}}}},
		},
	}))
}
