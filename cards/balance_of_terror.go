package cards

import "mtg-engine/model"

func balanceOfTerror() *model.OracleCard {
	destroy := model.On(model.UpTo(1, model.TargetPermanent(another(artifactOrEnchantment()))),
		func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
	exile := model.On(model.UpTo(1, model.TargetPermanent(another(youControl(model.ObjectFilter{})))), exileUntilNextEndStep)
	return model.Permanent(face("Balance of Terror", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, destroy).Paragraph(2),
			model.Chapter(2, exile).Paragraph(3),
			model.Chapter(3, exile).Paragraph(3),
		},
	}))
}
