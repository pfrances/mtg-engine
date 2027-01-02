package cards

import "mtg-engine/model"

func infernalGrasp() *model.OracleCard {
	return model.Instant(face("Infernal Grasp", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				ctx.LoseLife(2, ctx.You())
			})},
		},
	}))
}
