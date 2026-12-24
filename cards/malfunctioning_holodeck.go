package cards

import "mtg-engine/model"

func malfunctioningHolodeck() *model.OracleCard {
	return model.Permanent(face("Malfunctioning Holodeck", model.CopiableValues{
		Abilities: []model.Ability{
			model.Ward(cost(2)).Paragraph(1),
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(nonland())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ExileUntilSourceLeaves(targets...)
			})).Paragraph(2),
		},
	}))
}
