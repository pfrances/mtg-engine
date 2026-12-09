package cards

import "mtg-engine/model"

func spectacleMage() *model.OracleCard {
	return model.Permanent(face("Spectacle Mage", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.Casting) bool {
				return c.Player == v.You() && (c.Spell.Types.Has(model.CardTypeInstant) || c.Spell.Types.Has(model.CardTypeSorcery)) && c.Spell.ManaValue() >= 5 // X counts (202.3e)
			})}}}},
		},
	}))
}
