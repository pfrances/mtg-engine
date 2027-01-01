package cards

import "mtg-engine/model"

func shikoParagonOfTheWay() *model.OracleCard {
	target := withManaValue(youOwn(nonland()), model.AtMost(3))
	return model.Permanent(face("Shiko, Paragon of the Way", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, target), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, exiled := range model.Became(ctx.Exile(targets...)) {
					ctx.MayCastWithoutPaying(ctx.CopyCard(exiled), model.AtLeast(0)) // "Copy it, then you may cast the copy" (707.12)
				}
			})).Paragraph(2),
		},
	}))
}
