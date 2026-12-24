package cards

import "mtg-engine/model"

func deliverFromChaos() *model.OracleCard {
	return model.Instant(face("Deliver from Chaos", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(artifactOrCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
				manaValue := 0
				for _, id := range targets {
					manaValue += ctx.Object(id).ManaValue()
				}
				ctx.Exile(targets...)
				ctx.CreateTokens(borgToken(), manaValue)
			})},
		},
	}))
}
