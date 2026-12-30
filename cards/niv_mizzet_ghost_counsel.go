package cards

import "mtg-engine/model"

func nivMizzetGhostCounsel() *model.OracleCard {
	return creatureCard(face("Niv-Mizzet, Ghost Counsel", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.GainsLife(model.You()), mayPayThatLifeToDrawThatMany).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.LoseLife(1, ctx.Opponents()...)
					ctx.GainLife(1, ctx.You())
				}),
			},
		},
	}))
}

// mayPayThatLifeToDrawThatMany is "you may pay that much life. If you do, draw that many cards.".
func mayPayThatLifeToDrawThatMany(gained model.GainedLife) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		if ctx.MayPayLife(ctx.You(), gained.Amount) {
			ctx.Draw(gained.Amount, ctx.You())
		}
	})
}
