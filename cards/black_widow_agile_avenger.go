package cards

import "mtg-engine/model"

func blackWidowAgileAvenger() *model.OracleCard {
	return creatureCard(face("Black Widow, Agile Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.AnOpponent(), 2), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				ctx.Draw(1, ctx.You())
			})).Paragraph(2),
		},
	}))
}
