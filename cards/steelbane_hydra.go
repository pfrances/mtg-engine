package cards

import "mtg-engine/model"

func steelbaneHydra() *model.OracleCard {
	return creatureCard(face("Steelbane Hydra", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithXCounters("This creature enters with X +1/+1 counters on it.", model.CounterKindPlusOnePlusOne),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2, green), RemoveCounters: model.CounterCost{Kind: model.CounterKindPlusOnePlusOne, N: 1}},
				Effect: model.On(model.TargetPermanent(artifactOrEnchantment()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Destroy(targets...)
				}),
			},
		},
	}))
}
