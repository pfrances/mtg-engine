package cards

import "mtg-engine/model"

func bitterTriumph() *model.OracleCard {
	return model.Instant(face("Bitter Triumph", model.CopiableValues{
		AdditionalCostChoice: []model.Cost{
			{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
			{Life: 3},
		},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
		})}},
	}))
}
