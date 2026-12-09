package cards

import "mtg-engine/model"

func zulaportCutthroat() *model.OracleCard {
	return model.Permanent(face("Zulaport Cutthroat", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.Opponents()...)
				ctx.GainLife(1, ctx.You())
			})).Paragraph(1),
		},
	}))
}
