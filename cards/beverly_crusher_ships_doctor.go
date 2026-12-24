package cards

import "mtg-engine/model"

func beverlyCrusherShipsDoctor() *model.OracleCard {
	return creatureCard(face("Beverly Crusher, Ship's Doctor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.On(model.UpTo(3, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
			})).Paragraph(1),
		},
	}))
}
