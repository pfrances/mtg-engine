package cards

import "mtg-engine/model"

func bishopOfWings() *model.OracleCard {
	return creatureCard(face("Bishop of Wings", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(angel()))), youGainLife(4)).Paragraph(1),
			model.Whenever(model.Dies(model.A(youControl(angel()))), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(spiritToken(), 1) })).Paragraph(2),
		},
	}))
}
