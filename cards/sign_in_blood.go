package cards

import "mtg-engine/model"

func signInBlood() *model.OracleCard {
	return model.Sorcery(face("Sign in Blood", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
			ctx.Draw(2, players...)
			ctx.LoseLife(2, players...)
		})}},
	}))
}
