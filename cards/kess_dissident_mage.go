package cards

import "mtg-engine/model"

func kessDissidentMage() *model.OracleCard {
	return model.Permanent(face("Kess, Dissident Mage", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true, ExileInstead: true,
				Spells: func(_ model.View, c model.Casting) bool {
					return c.Spell.Types.Has(model.CardTypeInstant) || c.Spell.Types.Has(model.CardTypeSorcery)
				},
			}}}}},
		},
	}))
}
