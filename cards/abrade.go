package cards

import "mtg-engine/model"

func abrade() *model.OracleCard {
	return model.Instant(face("Abrade", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Abrade deals 3 damage to target creature.",
					model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
						for _, t := range targets {
							ctx.Damage(ctx.Source(), 3, model.RecipientObject(t))
						}
					})),
				model.NewMode("Destroy target artifact.",
					model.On(model.TargetPermanent(artifact()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
			)},
		},
	}))
}
