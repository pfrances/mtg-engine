package cards

import "mtg-engine/model"

func midnightReaper() *model.OracleCard {
	return creatureCard(face("Midnight Reaper", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(nontoken(creatureYouControl()))), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayer(ctx.You()))
				drawACard(ctx)
			})).Paragraph(1),
		},
	}))
}
