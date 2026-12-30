package cards

import "mtg-engine/model"

func exemplarOfLight() *model.OracleCard {
	return creatureCard(face("Exemplar of Light", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.GainsLife(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
			model.Whenever(model.PutsCounters(model.You(), model.CounterKindPlusOnePlusOne, model.This()), model.Do(drawACard)).TriggersOnceEachTurn().Paragraph(3),
		},
	}))
}
