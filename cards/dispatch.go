package cards

import "mtg-engine/model"

func dispatch() *model.OracleCard {
	return model.Instant(face("Dispatch", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Tap(targets...)
				if len(ctx.Permanents(youControl(artifact()))) >= 3 {
					ctx.Exile(targets...)
				}
			})},
		},
	}))
}
