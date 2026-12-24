package cards

import "mtg-engine/model"

func galvanizingTenor() *model.OracleCard {
	return creatureCard(face("Galvanizing Tenor", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.On(model.UpTo(opponentsAttacked, model.TargetPermanent(creature())),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Goad(targets...) })).Paragraph(2),
		},
	}))
}
