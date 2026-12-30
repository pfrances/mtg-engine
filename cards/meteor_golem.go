package cards

import "mtg-engine/model"

func meteorGolem() *model.OracleCard {
	return creatureCard(face("Meteor Golem", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(nonland())),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })).Paragraph(1),
		},
	}))
}
