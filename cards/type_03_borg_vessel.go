package cards

import "mtg-engine/model"

func type03BorgVessel() *model.OracleCard {
	return model.Permanent(face("Type-03 Borg Vessel", model.CopiableValues{
		Abilities: append([]model.Ability{
			artifactSpellsCostOneLess(),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 7, Keywords: keywords(model.KeywordFlying), PT: ptBox("Type-03 Borg Vessel"), Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(borgToken(), 1) })).Paragraph(4),
		}})...),
	}))
}
