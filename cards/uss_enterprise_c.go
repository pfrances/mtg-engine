package cards

import "mtg-engine/model"

func ussEnterpriseCTimeTossed() *model.OracleCard {
	// "Enters or dies" is two trigger events, so two abilities of one paragraph (603.2).
	renew := model.Do(func(ctx model.Ctx) {
		if !ctx.May(ctx.You(), model.Purpose{Action: model.ActionDiscard}) {
			return
		}
		discarded := ctx.Discard(model.Discarding{Hand: true}, ctx.You())
		ctx.Draw(len(discarded), ctx.You())
	})
	return model.Permanent(face("U.S.S. Enterprise-C, Time-Tossed", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), renew).Paragraph(1),
			model.Whenever(model.Dies(model.This()), renew).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 3, Keywords: keywords(model.KeywordFlying), PT: ptBox("U.S.S. Enterprise-C, Time-Tossed")})...),
	}))
}
