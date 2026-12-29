package cards

import "mtg-engine/model"

func inspiringOverseer() *model.OracleCard {
	return creatureCard(face("Inspiring Overseer", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.GainLife(1, ctx.You())
				drawACard(ctx)
			})).Paragraph(2),
		},
	}))
}
