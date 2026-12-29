package cards

import "mtg-engine/model"

func destroyEvil() *model.OracleCard {
	destroyTarget := func(t model.Targets[model.ObjectID]) model.Effect {
		return model.On(t, func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
	}
	return model.Instant(face("Destroy Evil", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Destroy target creature with toughness 4 or greater.", destroyTarget(model.TargetPermanent(withToughnessAtLeast(creature(), 4)))),
				model.NewMode("Destroy target enchantment.", destroyTarget(model.TargetPermanent(enchantment()))),
			)},
		},
	}))
}
