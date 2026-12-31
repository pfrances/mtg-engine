package cards

import "mtg-engine/model"

func taureanMauler() *model.OracleCard {
	return creatureCard(face("Taurean Mauler", model.CopiableValues{
		Abilities: []model.Ability{
			changeling(),
			model.Whenever(model.Cast(model.AnOpponent(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				}
			})).Paragraph(2),
		},
	}))
}
