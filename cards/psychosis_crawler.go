package cards

import "mtg-engine/model"

func psychosisCrawler() *model.OracleCard {
	return creatureCard(face("Psychosis Crawler", model.CopiableValues{
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Hand(v.You(), model.ObjectFilter{})) }),
			model.Whenever(model.Draws(model.You()), model.Do(func(ctx model.Ctx) { ctx.LoseLife(1, ctx.Opponents()...) })).Paragraph(2),
		},
	}))
}
