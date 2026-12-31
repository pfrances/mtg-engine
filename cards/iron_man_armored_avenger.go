package cards

import "mtg-engine/model"

func ironManArmoredAvenger() *model.OracleCard {
	return creatureCard(face("Iron Man, Armored Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Draws(model.You()), model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
			})).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				gainUntilEndOfTurn(ctx, model.KeywordFlying, ctx.Permanents(another(modified(attackingCreature())))...)
			})).Paragraph(3),
		},
	}))
}
