package cards

import "mtg-engine/model"

func obNixilisTheAscended() *model.OracleCard {
	gainedLife := func(v model.View, _ model.StepBegan) bool { return v.LifeGained(v.You()) > 0 }
	return creatureCard(face("Ob Nixilis, the Ascended", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				destroyed := ctx.Destroy(ctx.Permanents(tapped(anOpponentControls(creature())))...)
				ctx.GainLife(len(destroyed), ctx.You())
			})).Paragraph(2),
			model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd).If(gainedLife),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(angelToken(4), 1) })).Paragraph(3),
		},
	}))
}
