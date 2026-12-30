package cards

import "mtg-engine/model"

func breachingDragonstorm() *model.OracleCard {
	return model.Permanent(face("Breaching Dragonstorm", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				_, found := exileFromTopUntil(ctx, ctx.You(), func(o model.Object) bool { return !o.Types.Has(model.CardTypeLand) })
				if found != 0 && !ctx.MayCastWithoutPaying(found, model.AtMost(8)) {
					ctx.PutIntoHand(found)
				}
			})).Paragraph(1),
			model.Whenever(model.Enters(model.A(youControl(dragon()))), model.Do(func(ctx model.Ctx) {
				ctx.ReturnToHand(ctx.Source())
			})).Paragraph(2),
		},
	}))
}
