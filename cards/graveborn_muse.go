package cards

import "mtg-engine/model"

func gravebornMuse() *model.OracleCard {
	return creatureCard(face("Graveborn Muse", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				x := len(ctx.Permanents(youControl(zombie())))
				ctx.Draw(x, ctx.You())
				ctx.LoseLife(x, ctx.You())
			})).Paragraph(1),
		},
	}))
}
