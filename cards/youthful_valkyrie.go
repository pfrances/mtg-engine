package cards

import "mtg-engine/model"

func youthfulValkyrie() *model.OracleCard {
	return creatureCard(face("Youthful Valkyrie", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(youControl(angel())))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
