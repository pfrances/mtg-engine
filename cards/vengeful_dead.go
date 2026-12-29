package cards

import "mtg-engine/model"

func vengefulDead() *model.OracleCard {
	return creatureCard(face("Vengeful Dead", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(thisOr(zombie()))), model.Do(func(ctx model.Ctx) { ctx.LoseLife(1, ctx.Opponents()...) })).Paragraph(1),
		},
	}))
}
