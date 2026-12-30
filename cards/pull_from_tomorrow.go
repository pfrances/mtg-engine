package cards

import "mtg-engine/model"

func pullFromTomorrow() *model.OracleCard {
	return model.Instant(face("Pull from Tomorrow", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(ctx.X(), ctx.You())
			ctx.Discard(model.Discarding{N: 1}, ctx.You())
		})}},
	}))
}
