package cards

import "mtg-engine/model"

func exsanguinate() *model.OracleCard {
	return model.Sorcery(face("Exsanguinate", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.GainLife(ctx.LoseLife(ctx.X(), ctx.Opponents()...), ctx.You())
			})},
		},
	}))
}
