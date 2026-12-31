package cards

import "mtg-engine/model"

func medusaInhumanQueen() *model.OracleCard {
	return creatureCard(face("Medusa, Inhuman Queen", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.APlayer(), model.A(noncreature())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
