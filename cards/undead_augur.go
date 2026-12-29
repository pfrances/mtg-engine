package cards

import "mtg-engine/model"

func undeadAugur() *model.OracleCard {
	return creatureCard(face("Undead Augur", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(thisOr(youControl(zombie())))), model.Do(func(ctx model.Ctx) {
				drawACard(ctx)
				ctx.LoseLife(1, ctx.You())
			})).Paragraph(1),
		},
	}))
}
