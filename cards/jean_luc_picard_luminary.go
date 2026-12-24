package cards

import "mtg-engine/model"

func jeanLucPicardLuminary() *model.OracleCard {
	historicOfThree := where(another(youControl(model.ObjectFilter{})), func(_ model.View, o model.Object) bool {
		return historic(o) && o.ManaValue() >= 3
	})
	spacecraft := model.ObjectFilter{Subtypes: model.ListOf("Spacecraft")}
	return creatureCard(face("Jean-Luc Picard, Luminary", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(historicOfThree)), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(1),
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.OnTwo(
				model.UpTo(1, model.TargetPermanent(another(creature()))), model.UpTo(1, model.TargetPermanent(spacecraft)),
				func(ctx model.Ctx, creatures, ships []model.ObjectID) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, creatures...)
					ctx.PutCounters(model.CounterKindCharge, 2, ships...)
				})).Paragraph(2),
		},
	}))
}
