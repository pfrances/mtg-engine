package cards

import "mtg-engine/model"

func hatutZerazeStrikeForce() *model.OracleCard {
	copyForEachCommanderCast := func(ctx model.Ctx) {
		casts := 0
		for _, commander := range ctx.Commanders(ctx.You()) {
			casts += ctx.Object(commander).CommandZoneCasts
		}
		for range casts {
			ctx.CopySpell(ctx.Source())
		}
	}
	return creatureCard(face("Hatut Zeraze Strike Force", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.This()), model.Do(copyForEachCommanderCast)).Paragraph(1),
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(1, model.TargetPermanent(artifactOrEnchantment())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})).Paragraph(2),
		},
	}))
}
