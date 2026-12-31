package cards

import "mtg-engine/model"

func drakusethMawOfFlames() *model.OracleCard {
	return creatureCard(face("Drakuseth, Maw of Flames", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.OnTwo(model.AnyTarget(), model.Other(model.UpTo(2, model.AnyTarget())),
				func(ctx model.Ctx, first, others []model.Recipient) {
					ctx.Damage(ctx.Source(), 4, first...)
					ctx.Damage(ctx.Source(), 3, others...)
				})).Paragraph(2),
		},
	}))
}
