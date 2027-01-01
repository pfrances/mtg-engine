package cards

import "mtg-engine/model"

func heartlessAct() *model.OracleCard {
	noCounters := creature()
	noCounters.NoCounters = true
	return model.Instant(face("Heartless Act", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Destroy target creature with no counters on it.",
					model.On(model.TargetPermanent(noCounters), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Remove up to three counters from target creature.",
					model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
						for _, target := range targets {
							ctx.RemoveUpTo(3, target)
						}
					})),
			)},
		},
	}))
}
