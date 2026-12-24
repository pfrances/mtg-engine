package cards

import "mtg-engine/model"

func tirelessTracker() *model.OracleCard {
	return creatureCard(face("Tireless Tracker", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(investigate)).Paragraph(1),
			model.Whenever(model.Sacrifices(model.You(), model.A(model.ObjectFilter{Subtypes: model.ListOf("Clue")})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
