package cards

import "mtg-engine/model"

func shangChiAndTheTenRings() *model.OracleCard {
	return creatureCard(face("Shang-Chi and the Ten Rings", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.Whenever(model.Draws(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
			model.Whenever(model.NthCounterPutOnThis(10, model.CounterKindPlusOnePlusOne), model.Do(func(ctx model.Ctx) {
				ctx.Draw(5, ctx.You())
				ctx.GainLife(5, ctx.You())
			})).Paragraph(3),
		},
	}))
}
