package cards

import "mtg-engine/model"

func skinrender() *model.OracleCard {
	return creatureCard(face("Skinrender", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindMinusOneMinusOne, 3, targets...)
			})).Paragraph(1),
		},
	}))
}
