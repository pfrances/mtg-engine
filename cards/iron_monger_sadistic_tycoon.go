package cards

import "mtg-engine/model"

func ironMongerSadisticTycoon() *model.OracleCard {
	return creatureCard(face("Iron Monger, Sadistic Tycoon", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Connives(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(youControl(villain()))...)
			})).Paragraph(2),
		},
	}))
}
