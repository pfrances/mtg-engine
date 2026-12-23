package cards

import "mtg-engine/model"

func omniscience() *model.OracleCard {
	return model.Permanent(face("Omniscience", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(),
			}}}}},
		},
	}))
}
