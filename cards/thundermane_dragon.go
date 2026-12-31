package cards

import "mtg-engine/model"

func thundermaneDragon() *model.OracleCard {
	return creatureCard(face("Thundermane Dragon", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.MayLookAtTopCard{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneLibrary,
				Spells: func(_ model.View, c model.Casting) bool {
					return c.Spell.Types.Has(model.CardTypeCreature) && c.Spell.Power >= 4
				},
				Gains: keywords(model.KeywordHaste),
			}}}}},
		},
	}))
}
