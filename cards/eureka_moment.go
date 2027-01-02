package cards

import "mtg-engine/model"

func eurekaMoment() *model.OracleCard {
	return model.Instant(face("Eureka Moment", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				mayPutALandFromHand(ctx, false)
			})},
		},
	}))
}
