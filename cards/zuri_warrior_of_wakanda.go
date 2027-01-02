package cards

import "mtg-engine/model"

func zuriWarriorOfWakanda() *model.OracleCard {
	return creatureCard(face("Zuri, Warrior of Wakanda", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(withManaValue(artifact(), model.AtLeast(4)))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(creatureYouControl())...)
			})).Paragraph(2),
		},
	}))
}
