package cards

import "mtg-engine/model"

func lethalScheme() *model.OracleCard {
	return model.Instant(face("Lethal Scheme", model.CopiableValues{
		Keywords: keywords(model.KeywordConvoke),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				ctx.Connive(1, ctx.Convoked()...)
			})},
		},
	}))
}
