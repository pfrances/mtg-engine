package cards

import "mtg-engine/model"

func graspOfFate() *model.OracleCard {
	return model.Permanent(face("Grasp of Fate", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpToOneForEachOpponent(model.TargetPermanent(anOpponentControls(nonland()))),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.ExileUntilSourceLeaves(targets...) })).Paragraph(1),
		},
	}))
}
