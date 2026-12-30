package cards

import "mtg-engine/model"

func despark() *model.OracleCard {
	atLeastFour := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.ManaValue() >= 4 })
	return model.Instant(face("Despark", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(atLeastFour), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
			})},
		},
	}))
}
