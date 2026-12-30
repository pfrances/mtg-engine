package cards

import "mtg-engine/model"

func spitFlame() *model.OracleCard {
	return model.Instant(face("Spit Flame", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Damage(ctx.Source(), 4, model.RecipientObjects(targets...)...)
			})},
			model.Whenever(model.Enters(model.A(youControl(dragon()))), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), cost(0, red)) {
					ctx.ReturnToHand(ctx.Source())
				}
			})).FunctioningIn(model.ZoneGraveyard).Paragraph(2),
		},
	}))
}
