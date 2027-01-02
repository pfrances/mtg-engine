package cards

import "mtg-engine/model"

func livingLaser() *model.OracleCard {
	return creatureCard(face("Living Laser", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				how := model.Entering{Tapped: true, Attacking: true}
				tokens := ctx.CreateTokenCopiesAs(how, ctx.Source(), nonlegendary, ctx.CardsDiscarded(ctx.You()))
				ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.Exile(tokens...) })))
			})).Paragraph(2),
		},
	}))
}
