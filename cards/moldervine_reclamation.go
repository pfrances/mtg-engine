package cards

import "mtg-engine/model"

func moldervineReclamation() *model.OracleCard {
	return model.Permanent(face("Moldervine Reclamation", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				ctx.GainLife(1, ctx.You())
				ctx.Draw(1, ctx.You())
			})).Paragraph(1),
		},
	}))
}
