package cards

import "mtg-engine/model"

func mindRot() *model.OracleCard {
	return model.Sorcery(face("Mind Rot", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
			ctx.Discard(model.Discarding{N: 2}, players...)
		})}},
	}))
}
