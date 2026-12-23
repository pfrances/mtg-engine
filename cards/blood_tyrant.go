package cards

import "mtg-engine/model"

func bloodTyrant() *model.OracleCard {
	return creatureCard(face("Blood Tyrant", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				lost := ctx.LoseLife(1, ctx.Players()...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, lost, ctx.Source())
			})).Paragraph(2),
			model.Whenever(model.LoseTheGame(model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 5, ctx.Source())
			})).Paragraph(3),
		},
	}))
}
