package cards

import "mtg-engine/model"

func collectiveResistance() *model.OracleCard {
	return model.Instant(face("Collective Resistance", model.CopiableValues{
		Escalate: model.Cost{Mana: cost(0, green)},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(1, 3,
				model.NewMode("Destroy target artifact.",
					model.On(model.TargetPermanent(artifact()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Destroy target enchantment.",
					model.On(model.TargetPermanent(enchantment()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Target creature gains hexproof and indestructible until end of turn.",
					model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
						gainUntilEndOfTurn(ctx, model.KeywordHexproof, targets...)
						gainUntilEndOfTurn(ctx, model.KeywordIndestructible, targets...)
					})),
			)},
		},
	}))
}
