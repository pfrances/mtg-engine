package cards

import "mtg-engine/model"

func utvaraHellkite() *model.OracleCard {
	return creatureCard(face("Utvara Hellkite", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.A(youControl(dragon()))),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(dragonToken(6), 1) })).Paragraph(2),
		},
	}))
}
