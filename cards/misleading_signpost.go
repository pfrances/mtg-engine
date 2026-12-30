package cards

import "mtg-engine/model"

func misleadingSignpost() *model.OracleCard {
	return model.Permanent(face("Misleading Signpost", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.DuringStep(model.StepDeclareAttackers, model.Enters(model.This())), model.On(model.TargetPermanent(attackingCreature()),
				func(ctx model.Ctx, targets []model.ObjectID) {
					for _, id := range targets {
						ctx.ReselectAttack(id)
					}
				})).Paragraph(2),
			model.AddsMana(one(blue)),
		},
	}))
}
