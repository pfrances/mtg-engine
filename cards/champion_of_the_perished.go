package cards

import "mtg-engine/model"

// Whenever another Zombie you control enters, put a +1/+1 counter on this creature.
func championOfThePerished() *model.OracleCard {
	return creatureCard(face("Champion of the Perished", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Zombie")})))),
				model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })).Paragraph(1),
		},
	}))
}
