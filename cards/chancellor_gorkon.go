package cards

import "mtg-engine/model"

func chancellorGorkon() *model.OracleCard {
	return creatureCard(face("Chancellor Gorkon", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.This()), model.On(model.UpTo(2, model.TargetPermanent(creature())), func(ctx model.Ctx, creatures []model.ObjectID) {
				ctx.Exile(creatures...)
			})).Paragraph(2),
		},
	}))
}
