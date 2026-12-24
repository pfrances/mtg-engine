package cards

import "mtg-engine/model"

func faithfulMending() *model.OracleCard {
	return model.Instant(face("Faithful Mending", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(1, model.ColorWhite, model.ColorBlue)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.GainLife(2, ctx.You())
			ctx.Draw(2, ctx.You())
			ctx.Discard(model.Discarding{N: 2}, ctx.You())
		})}},
	}))
}
