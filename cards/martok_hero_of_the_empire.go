package cards

import "mtg-engine/model"

func martokHeroOfTheEmpire() *model.OracleCard {
	return creatureCard(face("Martok, Hero of the Empire", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()), model.On(model.UpTo(opponentsAttacked, model.TargetPermanent(creatureYouControl())),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
				})).Paragraph(1),
		},
	}))
}
