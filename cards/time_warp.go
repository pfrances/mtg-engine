package cards

import "mtg-engine/model"

func timeWarp() *model.OracleCard {
	return model.Sorcery(face("Time Warp", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) {
				for _, p := range targets {
					ctx.TakeExtraTurn(p)
				}
			})},
		},
	}))
}
