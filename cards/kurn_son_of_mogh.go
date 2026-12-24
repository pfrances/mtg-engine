package cards

import "mtg-engine/model"

func kurnSonOfMogh() *model.OracleCard {
	return model.Permanent(face("Kurn, Son of Mogh", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				x := opponentsAttacked(ctx)
				ctx.Draw(x, ctx.You())
				ctx.LoseLife(x, ctx.You())
			})).Paragraph(2),
		},
	}))
}
