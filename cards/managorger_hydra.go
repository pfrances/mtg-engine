package cards

import "mtg-engine/model"

func managorgerHydra() *model.OracleCard {
	return creatureCard(face("Managorger Hydra", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.APlayer(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
