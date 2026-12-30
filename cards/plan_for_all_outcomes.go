package cards

import "mtg-engine/model"

func planForAllOutcomes() *model.OracleCard {
	return model.Permanent(face("Plan for All Outcomes", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(1, model.TargetPermanent(another(nonland()))), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					ownerPutsOnTopOrBottom(ctx, target)
				}
			})).Paragraph(1),
			model.Whenever(model.CastNth(model.You(), 1, noncreature()), model.Do(func(ctx model.Ctx) { empowerJace(ctx, 1) })).Paragraph(2),
		},
	}))
}
