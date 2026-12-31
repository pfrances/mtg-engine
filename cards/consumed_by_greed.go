package cards

import "mtg-engine/model"

func consumedByGreed() *model.OracleCard {
	return model.Instant(face("Consumed by Greed", model.CopiableValues{
		OptionalCosts: []model.OptionalCost{model.GiftACard.Cost()},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetOpponent(), model.IfGiftPromised(model.TargetCardIn(model.ZoneGraveyard, youOwn(creature()))),
				func(ctx model.Ctx, opponents []model.PlayerID, returned []model.ObjectID) {
					ctx.SacrificeChosen(1, withTheGreatestPowerAmongTheirs(creature()), opponents...)
					ctx.ReturnToHand(returned...)
				})},
		},
	}))
}
