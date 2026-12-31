package cards

import "mtg-engine/model"

func methodsOfTheMighty() *model.OracleCard {
	tappedCreature := where(creature(), func(_ model.View, o model.Object) bool { return o.Tapped })
	return model.Instant(face("Methods of the Mighty", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(1, 3,
				model.NewMode("Destroy target artifact.",
					model.On(model.TargetPermanent(artifact()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Destroy target tapped creature.",
					model.On(model.TargetPermanent(tappedCreature), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Put a +1/+1 counter on each creature you control.", model.Do(func(ctx model.Ctx) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(creatureYouControl())...)
				})),
			)},
		},
	}))
}
