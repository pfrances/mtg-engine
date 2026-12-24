package cards

import "mtg-engine/model"

func maraudingMako() *model.OracleCard {
	return creatureCard(face("Marauding Mako", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Discards(model.You(), model.OneOrMore(model.ObjectFilter{})), model.DoThat(func(ctx model.Ctx, discarded model.List[model.Discarded]) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, discarded.Len(), ctx.Source())
			})).Paragraph(1),
			model.Cycling(model.Cost{Mana: cost(2)}),
		},
	}))
}
