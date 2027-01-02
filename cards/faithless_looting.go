package cards

import "mtg-engine/model"

func faithlessLooting() *model.OracleCard {
	return model.Sorcery(face("Faithless Looting", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(2, red)})}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.Discard(model.Discarding{N: 2}, ctx.You())
			})},
		},
	}))
}
