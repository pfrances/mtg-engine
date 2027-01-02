package cards

import "mtg-engine/model"

func collectiveEffort() *model.OracleCard {
	untapped := youControl(creature())

	return model.Sorcery(face("Collective Effort", model.CopiableValues{
		Escalate: model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &untapped}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(1, 3,
				model.NewMode("Destroy target creature with power 4 or greater.",
					model.On(model.TargetPermanent(withPowerAtLeast(creature(), 4)), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Destroy target enchantment.",
					model.On(model.TargetPermanent(enchantment()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Put a +1/+1 counter on each creature target player controls.",
					model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
						for _, p := range players {
							ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(controlledBy(p, creature()))...)
						}
					})),
			)},
		},
	}))
}
