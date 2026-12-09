package cards

import "mtg-engine/model"

// Whenever another Zombie you control enters, put a +1/+1 counter on this creature.
func championOfThePerished() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Champion of the Perished", ManaCost: cost(0, black), Subtypes: model.ListOf("Zombie"),
		Oracle: "Whenever another Zombie you control enters, put a +1/+1 counter on this creature.",
		Power:  1, Toughness: 1,
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Zombie")})))),
				model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })).Paragraph(1),
		},
	})
}
