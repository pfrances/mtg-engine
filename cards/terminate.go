package cards

import "mtg-engine/model"

func terminate() *model.OracleCard {
	return model.Instant(face("Terminate", model.CopiableValues{
		Abilities: []model.Ability{
			// "It can't be regenerated.": no card regenerates yet (701.19).
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, creatures []model.ObjectID) { ctx.Destroy(creatures...) })},
		},
	}))
}
