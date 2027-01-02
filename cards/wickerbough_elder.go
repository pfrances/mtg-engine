package cards

import "mtg-engine/model"

func wickerboughElder() *model.OracleCard {
	return model.Permanent(face("Wickerbough Elder", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithCounters("This creature enters with a -1/-1 counter on it.", model.CounterKindMinusOneMinusOne, 1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, green), RemoveCounters: model.CounterCost{Kind: model.CounterKindMinusOneMinusOne, N: 1}},
				Effect: model.On(model.TargetPermanent(artifactOrEnchantment()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Destroy(targets...)
				}),
			},
		},
	}))
}
