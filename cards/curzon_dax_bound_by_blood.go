package cards

import "mtg-engine/model"

func curzonDaxBoundByBlood() *model.OracleCard {
	return creatureCard(face("Curzon Dax, Bound by Blood", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(another(klingonOrWarrior(youControl(model.ObjectFilter{}))))), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(1),
			model.Whenever(model.Dies(model.This()), model.Do(func(ctx model.Ctx) {
				cheap := where(creature(), func(_ model.View, o model.Object) bool { return o.ManaValue() <= 3 })
				if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), cheap)); ok {
					ctx.PutOntoBattlefield(model.Entering{}, chosen)
				}
			})).Paragraph(2),
		},
	}))
}
