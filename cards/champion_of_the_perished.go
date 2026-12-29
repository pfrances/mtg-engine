package cards

import "mtg-engine/model"

func championOfThePerished() *model.OracleCard {
	return creatureCard(face("Champion of the Perished", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(youControl(zombie())))),
				model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })).Paragraph(1),
		},
	}))
}
