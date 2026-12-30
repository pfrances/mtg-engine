package cards

import "mtg-engine/model"

func garruksHorde() *model.OracleCard {
	return model.Permanent(face("Garruk's Horde", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.TopCardRevealed{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From:   model.ZoneLibrary,
				Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) },
			}}}}},
		},
	}))
}
