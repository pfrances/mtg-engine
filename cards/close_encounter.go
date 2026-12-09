package cards

import "mtg-engine/model"

func closeEncounter() *model.OracleCard {
	chosen := aCreatureYouControlOrAWarpedCardYouOwn()
	return model.Instant(face("Close Encounter", model.CopiableValues{
		AdditionalCost: model.Cost{Choose: &chosen},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Damage(ctx.Source(), ctx.Object(ctx.Paid()[0]).Power, model.RecipientObject(targets[0])) // its power as it last was, if it has left (608.2h)
			})},
		},
	}))
}
