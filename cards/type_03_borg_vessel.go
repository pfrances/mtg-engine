package cards

import "mtg-engine/model"

func type03BorgVessel() *model.OracleCard {
	yourArtifactSpells := func(v model.View, c model.Casting) bool {
		return c.Player == v.You() && c.Spell.Types.Has(model.CardTypeArtifact)
	}
	return model.Permanent(face("Type-03 Borg Vessel", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, yourArtifactSpells)}}}},
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 7, Keywords: keywords(model.KeywordFlying), PT: ptBox("Type-03 Borg Vessel"), Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(borgToken(), 1) })).Paragraph(4),
		}})...),
	}))
}
