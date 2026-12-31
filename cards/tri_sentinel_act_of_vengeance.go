package cards

import "mtg-engine/model"

func triSentinelActOfVengeance() *model.OracleCard {
	return creatureCard(face("Tri-Sentinel, Act of Vengeance", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordMenace, model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpToOneForEachOpponent(model.TargetPermanent(anOpponentControls(creature()))),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Damage(ctx.Source(), 3, model.RecipientObjects(targets...)...)
				})).Paragraph(2),
			model.Unearth(model.Cost{Mana: cost(7)}),
		},
	}))
}
