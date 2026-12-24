package cards

import "mtg-engine/model"

func ussEnterpriseESovereign() *model.OracleCard {
	return model.Permanent(face("U.S.S. Enterprise-E, Sovereign", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(tapped(creature()))...) })).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 8, Keywords: keywords(model.KeywordFlying, model.KeywordVigilance), PT: ptBox("U.S.S. Enterprise-E, Sovereign")})...),
	}))
}
