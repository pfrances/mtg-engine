package cards

import "mtg-engine/model"

func scrapshooter() *model.OracleCard {
	return creatureCard(face("Scrapshooter", model.CopiableValues{
		Keywords:      keywords(model.KeywordReach),
		OptionalCosts: []model.OptionalCost{model.GiftACard.Cost()},
		Abilities: []model.Ability{
			model.GiftEnters(model.GiftACard).Paragraph(1),
			model.Whenever(model.Enters(model.This()).If(model.GiftPromised),
				model.On(model.TargetPermanent(anOpponentControls(artifactOrEnchantment())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })).Paragraph(3),
		},
	}))
}
