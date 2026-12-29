package cards

import "mtg-engine/model"

func angelOfTheRuins() *model.OracleCard {
	targets := model.UpTo(2, model.TargetPermanent(artifactOrEnchantment()))
	return creatureCard(face("Angel of the Ruins", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(targets, func(ctx model.Ctx, ids []model.ObjectID) { ctx.Exile(ids...) })).Paragraph(2),
			model.Typecycling(model.Cost{Mana: cost(2)}, landOfType("Plains")),
		},
	}))
}
