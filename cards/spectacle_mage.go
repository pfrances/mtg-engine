package cards

import "mtg-engine/model"

func spectacleMage() *model.OracleCard {
	return model.Permanent(face("Spectacle Mage", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.AnnouncedCasting) bool {
				return c.Player == v.You() && model.InstantOrSorcery(v, c.Casting) && c.Spell.ManaValue() >= 5 // X counts (202.3e)
			})}}}},
		},
	}))
}
