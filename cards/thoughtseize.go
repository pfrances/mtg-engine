package cards

import "mtg-engine/model"

// thoughtseize reveals nothing, as the engine has no hidden information to show.
func thoughtseize() *model.OracleCard {
	return model.Sorcery(face("Thoughtseize", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
			ctx.Discard(model.Discarding{N: 1, Filter: nonland(), YouChoose: true}, players...)
			ctx.LoseLife(2, ctx.You())
		})}},
	}))
}
