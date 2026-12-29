package cards

import "mtg-engine/model"

func invokeTheDivine() *model.OracleCard {
	return model.Instant(face("Invoke the Divine", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(artifactOrEnchantment()), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
			ctx.GainLife(4, ctx.You())
		})}},
	}))
}
