package cards

import "mtg-engine/model"

func mireTriton() *model.OracleCard {
	return creatureCard(face("Mire Triton", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Mill(2, ctx.You())
				ctx.GainLife(2, ctx.You())
			})).Paragraph(2),
		},
	}))
}
