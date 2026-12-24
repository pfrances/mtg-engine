package cards

import "mtg-engine/model"

func growthSpiral() *model.OracleCard {
	return model.Instant(face("Growth Spiral", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), land())); ok {
					ctx.PutOntoBattlefield(model.Entering{}, chosen)
				}
			})},
		},
	}))
}
