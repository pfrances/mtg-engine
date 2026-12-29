package cards

import "mtg-engine/model"

func kangTemporalTyrant() *model.OracleCard {
	return creatureCard(face("Kang, Temporal Tyrant", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(thisConnives)).Paragraph(1),
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.Opponents()...)
				ctx.GainLife(1, ctx.You())
			})).Paragraph(2),
		},
	}))
}
