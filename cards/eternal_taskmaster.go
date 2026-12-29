package cards

import "mtg-engine/model"

func eternalTaskmaster() *model.OracleCard {
	return creatureCard(face("Eternal Taskmaster", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.Whenever(model.Attacks(model.This()), model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) {
				if ctx.MayPayMana(ctx.You(), cost(2, black)) { // "If you do" (118.12)
					ctx.ReturnToHand(cards...)
				}
			})).Paragraph(2),
		},
	}))
}
