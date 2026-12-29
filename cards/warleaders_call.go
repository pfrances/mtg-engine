package cards

import "mtg-engine/model"

func warleadersCall() *model.OracleCard {
	return model.Permanent(face("Warleader's Call", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(creatureYouControl()),
			model.Whenever(model.Enters(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(2),
		},
	}))
}
